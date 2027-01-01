package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// OpenVAS has the network services of one host looked at by openvasd, the HTTP service of Greenbone's scan engine, without Greenbone's
// management layer. The engine reports the id of a check and a text; severity, CVEs and the quality of detection come from the feed's
// metadata, which is read from the volume the engine reads its checks from.
//
// What a prototype found out the hard way is marked TRAP below.
type OpenVAS struct {
	base, key, feed string
	http            *http.Client
	poll            time.Duration
	check           func(netip.Addr) (netip.Addr, error)
}

// NewOpenVAS creates the engine.
func NewOpenVAS(base, key, feedDir string) *OpenVAS {
	return &OpenVAS{base: base, key: key, feed: feedDir, poll: 5 * time.Second, check: scantarget.CheckHostAddr,
		http: &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// call sends a request to openvasd and decodes the answer into out, when that is not nil.
func (o *OpenVAS) call(ctx context.Context, method, path string, in, out any, limit int64) (http.Header, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, o.base+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-KEY", o.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := o.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	switch {
	case err != nil:
		return nil, err
	case int64(len(data)) > limit:
		return nil, errors.New("openvasd: the answer is too large")
	case res.StatusCode/100 != 2:
		return nil, fmt.Errorf("openvasd answered %d to %s %s: %s", res.StatusCode, method, path, security.Clean(string(data), 300))
	case out == nil:
		return res.Header, nil
	}
	return res.Header, json.Unmarshal(data, out)
}

// Status implements Engine.
func (o *OpenVAS) Status(ctx context.Context) security.ScannerEngine {
	e := security.ScannerEngine{Name: "OpenVAS"}
	fail := func(err error) security.ScannerEngine { e.Error = err.Error(); return e }
	if o.key == "" {
		return fail(errors.New("OPENLOG_SCANNER_OPENVAS_API_KEY is not set"))
	}
	if _, err := o.call(ctx, http.MethodGet, "/health/ready", nil, nil, 1<<16); err != nil {
		return fail(fmt.Errorf("not ready (the first start loads the feed for a minute or more): %w", err))
	}
	// Answers only with the right key, which /health does not ask for.
	h, err := o.call(ctx, http.MethodHead, "/scans", nil, nil, 1<<16)
	if err != nil {
		return fail(err)
	}
	e.Version = "API " + h.Get("api-version")
	if _, err := os.Stat(filepath.Join(o.feed, metadataFile)); err != nil {
		return fail(err)
	}
	if b, err := os.ReadFile(filepath.Join(o.feed, "plugin_feed_info.inc")); err == nil {
		if m := pluginSet.FindSubmatch(b); m != nil {
			e.Feed = string(m[1])
		}
	}
	e.Ready = true
	return e
}

// ---- feed ----

const metadataFile = "vt-metadata.json"

// pluginSet is when the feed was made, such as 202612310547.
var pluginSet = regexp.MustCompile(`PLUGIN_SET\s*=\s*"(\d+)"`)

// vt is what is used of a check's metadata.
type vt struct {
	OID      string `json:"oid"`
	Name     string `json:"name"`
	Family   string `json:"family"`
	Category string `json:"category"`
	Tag      struct {
		Deprecated     bool   `json:"deprecated"`
		SeverityVector string `json:"severity_vector"`
		BaseVector     string `json:"cvss_base_vector"`
		QoDType        string `json:"qod_type"`
		QoD            int    `json:"qod"`
		Summary        string `json:"summary"`
		Insight        string `json:"insight"`
		Impact         string `json:"impact"`
		Solution       string `json:"solution"`
	} `json:"tag"`
	References []struct {
		Class string `json:"class"`
		ID    string `json:"id"`
	} `json:"references"`
}

// eachVT reads the metadata one check at a time: the file has 160 MB.
func (o *OpenVAS) eachVT(ctx context.Context, fn func(*vt)) error {
	f, err := os.Open(filepath.Join(o.feed, metadataFile))
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("%s: %w", metadataFile, err)
	}
	for n := 0; dec.More(); n++ {
		if n%1000 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		var v vt
		if err := dec.Decode(&v); err != nil {
			return fmt.Errorf("%s: %w", metadataFile, err)
		}
		fn(&v)
	}
	return nil
}

var (
	// unwantedFamilies try passwords, break services, or say what a policy thinks.
	unwantedFamilies = map[string]bool{"Brute force attacks": true, "Default Accounts": true, "Denial of Service": true, "Port scanners": true, "Useless services": true, "Credentials": true}
	// unwantedCategories are the engine's own words for checks that can take a service or a machine down.
	unwantedCategories = map[string]bool{"denial": true, "destructive_attack": true, "flood": true, "kill_host": true}
)

const (
	vtPingHost    = "1.3.6.1.4.1.25623.1.0.100315"
	vtPortScanner = "1.3.6.1.4.1.25623.1.0.14259"
	vtBruteForce  = "1.3.6.1.4.1.25623.1.0.103697"
	vtSSHBanner   = "1.3.6.1.4.1.25623.1.0.10267"
	vtSSHKex      = "1.3.6.1.4.1.25623.1.0.105565"
)

// wanted selects the checks of network services. Those of installed packages need a login, which the scanner does not have; openlog
// compares the packages itself.
func (v *vt) wanted() bool {
	return !v.Tag.Deprecated && !unwantedFamilies[v.Family] && !unwantedCategories[v.Category] && !strings.HasPrefix(v.Family, "IT-Grundschutz") &&
		!strings.Contains(v.Family, "Local Security Checks") && v.Family != "Windows : Microsoft Bulletins" && v.Family != "CISCO" && v.Family != "Huawei"
}

// qodTypes are the quality of detection of Greenbone's documentation: how sure a check of that kind is, in percent.
var qodTypes = map[string]int{"exploit": 100, "remote_vul": 99, "remote_app": 98, "package": 97, "registry": 97, "remote_active": 95, "remote_banner": 80,
	"executable_version": 80, "remote_analysis": 70, "remote_probe": 50, "remote_banner_unreliable": 30, "executable_version_unreliable": 30, "package_unreliable": 30, "general_note": 1}

// qod is the check's quality of detection; 75 when the feed does not say, as Greenbone counts it.
func (v *vt) qod() int {
	if v.Tag.QoD > 0 {
		return v.Tag.QoD
	}
	if q, ok := qodTypes[v.Tag.QoDType]; ok {
		return q
	}
	return 75
}

// score is the CVSS score of the newer vector, or of the older one.
func (v *vt) score() (float64, bool) {
	if s, ok := Score(v.Tag.SeverityVector); ok {
		return s, true
	}
	return Score(v.Tag.BaseVector)
}

// ---- scan ----

type vtRequest struct {
	OID        string        `json:"oid"`
	Parameters []vtParameter `json:"parameters,omitempty"`
}

type vtParameter struct {
	ID    int    `json:"id"`
	Value string `json:"value"`
}

type preference struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

func scanRequest(addr netip.Addr, vts []vtRequest) map[string]any {
	return map[string]any{
		"target": map[string]any{
			// TRAP: with a name the engine would look for virtual hosts, and a name with an underscore hides findings. It gets the address.
			"hosts": []string{addr.String()},
			"ports": []any{map[string]any{"protocol": "tcp", "range": []any{map[string]int{"start": 1, "end": 65535}}}},
			// That it does not answer a ping is no reason to call it dead; whether it has open ports is looked at afterwards.
			"alive_test_methods": []string{"consider_alive"},
		},
		"scan_preferences": []preference{{"safe_checks", "1"},
			// TRAP: the address is resolved back to a name by the engine; without these a name with an underscore hides findings.
			{"test_empty_vhost", "1"}, {"expand_vhosts", "0"},
			// TRAP: the engine accepts these and ignores them. What counts is its openvas.conf (deploy/compose, deploy/helm).
			{"max_hosts", "1"}, {"max_checks", "4"}},
		"vts": vts,
	}
}

type openvasResult struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Hostname string `json:"hostname"`
	OID      string `json:"oid"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Message  string `json:"message"`
}

type openvasStatus struct {
	Status   string `json:"status"`
	HostInfo struct {
		Scanning map[string]int `json:"scanning"` // host -> percent
	} `json:"host_info"`
}

const (
	maxOpenVASBody    = 64 << 20
	resultsPage       = 2000
	maxOpenVASResults = 200000
)

// Scan implements Engine.
func (o *OpenVAS) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	if len(j.Addresses) != 1 {
		return nil, errors.New("a host is scanned on exactly one address")
	}
	addr, err := netip.ParseAddr(j.Addresses[0])
	if err != nil {
		return nil, err
	}
	if addr, err = o.check(addr); err != nil { // openlog has checked it; the engine will connect to whatever it is told
		return nil, err
	}
	report("choosing checks", 1)
	vts := []vtRequest{{OID: vtPingHost}, {OID: vtPortScanner}}
	guarded := false
	if err := o.eachVT(ctx, func(v *vt) {
		switch {
		case v.OID == vtBruteForce:
			// Disable brute force checks, disable default account checks.
			vts = append(vts, vtRequest{v.OID, []vtParameter{{3, "yes"}, {4, "yes"}}})
			guarded = true
		case v.wanted():
			vts = append(vts, vtRequest{OID: v.OID})
		}
	}); err != nil {
		return nil, err
	}
	if !guarded || len(vts) < 1000 {
		// TRAP: unknown ids are accepted without a word. Without this one, other checks would try passwords.
		return nil, errors.New("the feed is incomplete or no longer has the switch that turns password guessing off; not scanning")
	}

	var id string
	if _, err := o.call(ctx, http.MethodPost, "/scans", scanRequest(addr, vts), &id, 1<<16); err != nil {
		return nil, err
	}
	path := "/scans/" + url.PathEscape(id)
	// Whatever happens below, the engine must not go on with a scan nobody waits for.
	defer o.discard(path) //nolint:contextcheck // ctx may be done
	if _, err := o.call(ctx, http.MethodPost, path, map[string]string{"action": "start"}, nil, 1<<16); err != nil {
		return nil, err
	}
	report("looking for open ports", 3)
	status, err := o.wait(ctx, path, report)
	if ctx.Err() != nil {
		o.stop(path) //nolint:contextcheck // ctx is done
	}
	// What was found until a stop is worth reporting, so the results do not depend on ctx.
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	results, rerr := o.results(rctx, path)
	if rerr != nil {
		return nil, errors.Join(err, rerr)
	}
	findings, ports, problem, ferr := o.findings(rctx, results, j.MinQoD)
	switch {
	case ferr != nil:
		return nil, ferr
	case err != nil:
		return findings, incomplete("%v", err)
	case status != "succeeded":
		return findings, incomplete("the scan engine ended the scan as %q", status)
	case ports == 0:
		return nil, errors.New("no open port was found: the host is down, or a firewall hides it from the scanner")
	case problem != "":
		return findings, incomplete("%s", problem)
	}
	return findings, nil
}

func (o *OpenVAS) wait(ctx context.Context, path string, report func(string, int)) (string, error) {
	t := time.NewTicker(o.poll)
	defer t.Stop()
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-t.C:
		}
		var st openvasStatus
		if _, err := o.call(ctx, http.MethodGet, path+"/status", nil, &st, 1<<20); err != nil {
			if failures++; failures >= 24 {
				return "", fmt.Errorf("the scan engine stopped answering: %w", err)
			}
			continue
		}
		failures = 0
		switch st.Status {
		case "succeeded", "failed", "stopped":
			return st.Status, nil
		}
		for _, percent := range st.HostInfo.Scanning {
			if percent > 0 {
				report("checking services", 5+min(percent, 100)*9/10)
			}
		}
	}
}

func (o *OpenVAS) stop(path string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = o.call(ctx, http.MethodPost, path, map[string]string{"action": "stop"}, nil, 1<<16)
	for ctx.Err() == nil {
		var st openvasStatus
		if _, err := o.call(ctx, http.MethodGet, path+"/status", nil, &st, 1<<20); err == nil && st.Status != "running" && st.Status != "requested" {
			return
		}
		time.Sleep(o.poll / 5)
	}
}

// discard deletes a scan, which the engine refuses while it runs.
func (o *OpenVAS) discard(path string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := o.call(ctx, http.MethodDelete, path, nil, nil, 1<<16); err != nil {
		o.stop(path)
		_, _ = o.call(ctx, http.MethodDelete, path, nil, nil, 1<<16)
	}
}

func (o *OpenVAS) results(ctx context.Context, path string) ([]openvasResult, error) {
	var out []openvasResult
	for from := 0; from < maxOpenVASResults; from += resultsPage {
		var page []openvasResult
		if _, err := o.call(ctx, http.MethodGet, fmt.Sprintf("%s/results?range=%d-%d", path, from, from+resultsPage-1), nil, &page, maxOpenVASBody); err != nil {
			return nil, err
		}
		for _, r := range page {
			// Notes about the host are for the engine itself, and they are most of the results.
			if r.Type == "alarm" || r.Type == "error" || r.Type == "log" {
				out = append(out, r)
			}
		}
		if len(page) < resultsPage {
			return out, nil
		}
	}
	return nil, errors.New("the scan engine has more results than a host can have")
}

var cveID = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)

// findings joins the results with the feed. ports is how many open ports were seen; problem says what was not checked.
func (o *OpenVAS) findings(ctx context.Context, results []openvasResult, minQoD int) (list []security.ResultsFinding, ports int, problem string, err error) {
	meta := map[string]*vt{}
	open, banner, kex := map[int]bool{}, map[int]bool{}, map[int]bool{}
	errs := 0
	for _, r := range results {
		if r.Port > 0 {
			open[r.Port] = true
		}
		switch r.OID {
		case vtSSHBanner:
			banner[r.Port] = true
		case vtSSHKex:
			kex[r.Port] = true
		}
		switch r.Type {
		case "alarm":
			meta[r.OID] = nil
		case "error":
			if errs++; problem == "" {
				problem = security.Clean(r.Message, 200)
			}
		}
	}
	if errs > 0 {
		problem = fmt.Sprintf("%d checks did not finish, the first with: %s", errs, problem)
	}
	for port := range banner {
		if !kex[port] {
			// TRAP: OpenSSH 9.8 and later turns away an address that connects often without logging in. The engine then reports success
			// and has seen nothing of the server but its name.
			problem = fmt.Sprintf("the SSH server on port %d stopped answering the scanner; add the scanner's address to PerSourcePenaltyExemptList in its sshd_config", port)
		}
	}
	if len(meta) > 0 {
		if err := o.eachVT(ctx, func(v *vt) {
			if m, want := meta[v.OID]; want && m == nil {
				meta[v.OID] = v
			}
		}); err != nil {
			return nil, 0, "", err
		}
	}
	for _, r := range results {
		if r.Type != "alarm" {
			continue
		}
		v := meta[r.OID]
		if v == nil { // the feed changed during the scan
			v = &vt{OID: r.OID, Name: "Check " + r.OID}
		}
		if v.qod() < minQoD {
			continue
		}
		score, scored := v.score()
		severity := Severity(score)
		if !scored {
			severity = security.SeverityMedium // somebody has to look at it
		} else if score == 0 {
			continue
		}
		list = append(list, v.finding(r, severity, score, scored))
	}
	return list, len(open), problem, nil
}

// finding builds the finding of a result. Its identity is the id of the check and the port: both stay when the feed changes a name, a
// text, a severity or a reference.
func (v *vt) finding(r openvasResult, severity string, score float64, scored bool) security.ResultsFinding {
	item := "general/" + firstNonEmpty(r.Protocol, "tcp")
	if r.Port > 0 {
		item = strconv.Itoa(r.Port) + "/" + firstNonEmpty(r.Protocol, "tcp")
	}
	var cves, refs []string
	for _, x := range v.References {
		switch {
		case cveID.MatchString(x.ID):
			cves = append(cves, x.ID)
			refs = append(refs, "https://nvd.nist.gov/vuln/detail/"+x.ID)
		case strings.HasPrefix(x.ID, "https://") || strings.HasPrefix(x.ID, "http://"):
			refs = append(refs, x.ID)
		}
	}
	attrs := map[string]string{"qod": strconv.Itoa(v.qod()) + "%"}
	if scored {
		attrs["cvss"] = strconv.FormatFloat(score, 'f', 1, 64)
	}
	if len(cves) > 0 {
		attrs["cve"] = strings.Join(cves, " ")
	}
	var text []string
	for _, p := range []string{v.Tag.Summary, v.Tag.Insight, v.Tag.Impact} {
		if p != "" {
			text = append(text, strings.Join(strings.Fields(p), " "))
		}
	}
	return security.ResultsFinding{RuleID: v.OID, Severity: severity, Title: v.Name, Description: strings.Join(text, "\n\n"), Remediation: strings.Join(strings.Fields(v.Tag.Solution), " "),
		References: refs, Item: item, Evidence: []security.ResultsEvidence{{Text: r.Message, Attributes: attrs}}}
}
