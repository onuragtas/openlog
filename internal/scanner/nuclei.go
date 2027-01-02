package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Nuclei looks at the web site of a proven domain (website.go) and asks it the questions of the bundled templates. All of its connections go through Proxy.
type Nuclei struct {
	Path, Templates, WorkDir string
	Rate                     int
	// Updates keeps newer templates than those at Templates (templates.go); nil = only those.
	Updates *templateFeed

	resolver scantarget.Resolver // nil = the system's
	// Tests replace these.
	pin   func(ctx context.Context, name string) ([]netip.Addr, error)
	probe func(ctx context.Context, proxy *Proxy, name string) []string
	dial  func(ctx context.Context, address string) (net.Conn, error)

	once    sync.Once
	version string
	err     error
}

// excludedTags are templates that try passwords, break things or need a server of the vendor's.
const excludedTags = "dos,fuzz,fuzzing,bruteforce,brute-force,default-login,intrusive,oast,local,headless,token-spray,creds-stuffing,credential-stuffing,backup"

var versionNumber = regexp.MustCompile(`v?\d+\.\d+\.\d+`)

// Status implements Engine.
func (n *Nuclei) Status(ctx context.Context) security.ScannerEngine {
	n.once.Do(func() {
		dir, remove, err := tempDir(n.WorkDir)
		if err != nil {
			n.err = err
			return
		}
		defer remove()
		cmd := exec.CommandContext(ctx, n.Path, "-version", "-duc")
		cmd.Env = []string{"HOME=" + dir}
		out, err := cmd.CombinedOutput()
		n.err, n.version = err, versionNumber.FindString(string(out))
		if _, err := os.ReadFile(filepath.Join(n.Templates, "VERSION")); err != nil && n.err == nil {
			n.err = err
		}
	})
	_, feed := n.templates()
	if n.Updates != nil {
		if note := n.Updates.problem(); note != "" {
			feed += " (" + note + ")"
		}
	}
	e := security.ScannerEngine{Name: "Nuclei", Version: n.version, Feed: feed, Ready: n.err == nil}
	if n.err != nil {
		e.Error = n.err.Error()
	}
	return e
}

// templates returns the directory to take templates from, and their version.
func (n *Nuclei) templates() (dir, version string) {
	if n.Updates != nil {
		return n.Updates.current()
	}
	return n.Templates, templateVersion(n.Templates)
}

type nucleiResult struct {
	TemplateID string `json:"template-id"`
	Info       struct {
		Name, Severity, Description, Remediation string
		Reference                                any
	} `json:"info"`
	MatcherName string   `json:"matcher-name"`
	Extractor   string   `json:"extractor-name"`
	MatchedAt   string   `json:"matched-at"`
	Extracted   []string `json:"extracted-results"`
}

// resolvePinned resolves the name again, now that connections are about to be made, and returns the addresses this whole scan is held to.
// They can be others than the server saw, as those of a CDN are, but not private ones.
func (n *Nuclei) resolvePinned(ctx context.Context, j *Job) ([]netip.Addr, error) {
	pin := n.pin
	if pin == nil {
		r := n.resolver
		if r == nil {
			r = net.DefaultResolver
		}
		pin = func(ctx context.Context, name string) ([]netip.Addr, error) {
			return scantarget.ResolvePublic(ctx, r, name)
		}
	}
	return pin(ctx, j.Ref)
}

// Scan implements Engine.
func (n *Nuclei) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	if d, err := scantarget.Domain(j.Ref); err != nil || d != j.Ref {
		return nil, errors.New("the target is not a domain")
	}
	addrs, err := n.resolvePinned(ctx, j)
	if err != nil {
		return nil, err
	}
	dial := n.dial
	if dial == nil {
		dial = PinnedDial(j.Ref, addrs)
	}
	proxy, err := StartProxy(dial)
	if err != nil {
		return nil, err
	}
	defer proxy.Close()
	targets := n.answering(ctx, proxy, j.Ref)
	if len(targets) == 0 {
		return nil, fmt.Errorf("%s answers neither on port 443 nor on port 80", j.Ref)
	}
	var (
		list []security.ResultsFinding
		gone error
	)
	if j.knows(security.FeatureNotJudged) { // an older openlog would close what could not be looked at
		report("looking at the web site", 2)
		site := &website{name: j.Ref, client: proxy.Client(20 * time.Second), dial: proxy.connect}
		gone = site.check(ctx, targets)
		list, j.notJudged = site.list, site.notJudged
	}
	dir, remove, err := tempDir(n.WorkDir)
	if err != nil {
		return list, incomplete("%v", err)
	}
	defer remove()
	if n.Updates != nil {
		report("looking for newer templates", 3)
		n.Updates.update(ctx)
	}
	templates, _ := n.templates()
	report("asking "+strings.Join(targets, ", "), 5)

	var args []string
	for _, u := range targets {
		args = append(args, "-u", u)
	}
	args = append(args, "-t", filepath.Join(templates, "http"), "-pt", "http", "-s", "low,medium,high,critical,unknown", "-etags", excludedTags,
		"-proxy", proxy.URL(), "-no-interactsh", "-disable-update-check", "-disable-unsigned-templates", "-no-mhe", "-rate-limit", strconv.Itoa(n.Rate), "-concurrency", "10",
		"-bulk-size", "2", "-payload-concurrency", "5", "-timeout", "10", "-retries", "1", "-response-size-read", "2097152", "-jsonl", "-silent", "-no-color", "-omit-raw", "-omit-template", "-no-stdin")
	started := time.Now()
	done := make(chan struct{})
	go func() { // nobody knows how many requests are left, so time stands in for it
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				report("asking "+strings.Join(targets, ", "), min(95, 5+int(90*time.Since(started)/max(time.Until(j.DeadlineAt)+time.Since(started), 1))))
			}
		}
	}()
	stderr, err := program(ctx, dir, nil, n.Path, args, func(line []byte) error {
		if len(list) >= maxNucleiResults {
			return errors.New("more results than a real server gives")
		}
		if f, ok := nucleiFinding(line); ok {
			list = append(list, f)
		}
		return nil
	})
	close(done)
	if err != nil {
		return list, incomplete("nuclei: %v: %s", err, stderr)
	}
	if problem := proxy.Unreachable(); problem != "" {
		return list, incomplete("%s", problem)
	}
	if len(n.answering(ctx, proxy, j.Ref)) < len(targets) {
		return list, incomplete("the target stopped answering during the scan")
	}
	if gone != nil {
		return list, incomplete("%v", gone)
	}
	return list, nil
}

// maxNucleiResults is far more than a server has problems: one that answers every question with yes is playing.
const maxNucleiResults = 5000

// answering returns the addresses at which a web server answers.
func (n *Nuclei) answering(ctx context.Context, proxy *Proxy, name string) []string {
	if n.probe != nil {
		return n.probe(ctx, proxy, name)
	}
	client := proxy.Client(20 * time.Second)
	var out []string
	for _, u := range []string{"https://" + name, "http://" + name} {
		for range 2 {
			req, err := newGet(ctx, u+"/")
			if err != nil {
				break
			}
			res, err := client.Do(req)
			if err != nil {
				continue
			}
			res.Body.Close()
			out = append(out, u)
			break
		}
	}
	return out
}

func nucleiFinding(line []byte) (security.ResultsFinding, bool) {
	var r nucleiResult
	if json.Unmarshal(line, &r) != nil || r.TemplateID == "" {
		return security.ResultsFinding{}, false
	}
	sev := strings.ToLower(r.Info.Severity)
	if !security.ValidSeverity(sev) {
		sev = security.SeverityLow
	}
	// Path and query can have a random part, which would make every scan find something new.
	where := ""
	if u, err := url.Parse(r.MatchedAt); err == nil && u.Host != "" {
		where = u.Scheme
		if p := u.Port(); p != "" {
			where += ":" + p
		}
	}
	item := strings.TrimSpace(strings.Join([]string{where, firstNonEmpty(r.MatcherName, r.Extractor)}, " "))
	f := security.ResultsFinding{RuleID: r.TemplateID, Severity: sev, Title: firstNonEmpty(r.Info.Name, r.TemplateID), Description: r.Info.Description,
		Remediation: r.Info.Remediation, References: texts(r.Info.Reference), Item: item,
		Evidence: []security.ResultsEvidence{{Text: r.MatchedAt}}}
	if len(r.Extracted) > 0 {
		f.Evidence[0].Attributes = map[string]string{"extracted": strings.Join(r.Extracted[:min(len(r.Extracted), 5)], ", ")}
	}
	return f, true
}

// texts reads a field that is a text or a list of texts.
func texts(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func firstNonEmpty(list ...string) string {
	for _, v := range list {
		if v != "" {
			return v
		}
	}
	return ""
}
