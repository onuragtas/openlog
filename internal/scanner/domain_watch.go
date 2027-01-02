package scanner

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/publicsuffix"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// What changes about a domain from one scan to the next, and names below it that somebody else could take over (docs/contracts/scanner.md §4.3, D-187).
// DNS is asked each time, which is every few hours. The certificate logs and the similar names are for once a day.

const (
	// dailyAfter leaves room for a scan that starts a little early.
	dailyAfter = 20 * time.Hour
	// unreadAfter is how long the certificate logs may be silent before that is a finding. Their public server is often busy for hours.
	unreadAfter = 72 * time.Hour
	// maxNames is how many names below a domain are looked at.
	maxNames = 300
)

// domainDNS is what is asked besides TXT records.
type domainDNS interface {
	LookupNS(ctx context.Context, name string) ([]*net.NS, error)
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupHost(ctx context.Context, name string) ([]string, error)
	// CNAME returns what a name points to, "" when it is no alias. Unlike net.Resolver it says so when the destination does not exist.
	CNAME(ctx context.Context, name string) (string, error)
	// Exists is false only when the DNS says that there is no such name. net.Resolver says the same of one that merely has no address.
	Exists(ctx context.Context, name string) (bool, error)
}

// domainMemory is what the engine remembers of a domain between two scans. It is gone after a restart, and everything is then read once more.
type domainMemory struct {
	names         []string // below the domain, by the certificate logs
	certificates  time.Time
	unreadSince   time.Time
	similar       time.Time
	everReadNames bool
}

func (d *Domain) memory(name string) *domainMemory {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.known == nil {
		d.known = map[string]*domainMemory{}
	}
	m := d.known[name]
	if m == nil {
		m = &domainMemory{}
		d.known[name] = m
	}
	return m
}

// certificateLogs reads the logs once a day. That their server does not answer is no fault of the domain: what they said before stays, and only a long
// silence is told.
func (s *domainScan) certificateLogs(ctx context.Context, j *Job) {
	m, now := s.d.memory(s.name), s.d.now()
	if s.d.ctURL == "" {
		return
	}
	if !j.Requested && now.Sub(m.certificates) < dailyAfter {
		s.notJudged = append(s.notJudged, "domain.certificate-issuer")
		return
	}
	before := len(s.list)
	if err := s.certificates(ctx, j.Options.ExpectedIssuers); err != nil {
		s.list = s.list[:before]
		s.notJudged = append(s.notJudged, "domain.certificate-issuer")
		if m.unreadSince.IsZero() {
			m.unreadSince = now
		}
		if now.Sub(m.unreadSince) >= unreadAfter {
			s.add("certificate-logs-unread", security.SeverityLow, "The certificate logs could not be read for days: "+s.name, "logs",
				"Check that the scanner reaches "+s.d.ctURL+", or enter another server or \"off\" in the scanner's settings. Until then nobody notices a certificate that somebody else gets for the domain.",
				"not since "+m.unreadSince.UTC().Format(time.DateOnly)+": "+err.Error())
		}
		return
	}
	m.certificates, m.unreadSince = now, time.Time{}
	m.names, m.everReadNames = s.certificateNames(s.names), true
}

// changes looks at what openlog compares with the last scan, and at names that somebody could take over. What did not answer is not concluded from.
func (s *domainScan) changes(ctx context.Context, j *Job, report func(string, int)) {
	report("reading name servers", 65)
	_ = s.servers(ctx)
	report("asking for an open DNS resolver", 68)
	s.openResolver(ctx)
	m, now := s.d.memory(s.name), s.d.now()
	report("looking for abandoned names", 70)
	names := m.names
	if !slices.Contains(names, s.name) {
		names = append([]string{s.name}, names...)
	}
	// Without the list of names nothing can be said about those that were found before.
	if err := s.takeovers(ctx, names); err != nil || s.d.ctURL != "" && !m.everReadNames {
		s.notJudged = append(s.notJudged, "domain.takeover", "domain.dangling-cname")
	}
	if j.Requested || now.Sub(m.similar) >= dailyAfter {
		report("looking for similar names", 80)
		if s.similar(ctx) == nil {
			m.similar = now
		}
	}
}

func dnsNotFound(err error) bool {
	var de *net.DNSError
	return errors.As(err, &de) && de.IsNotFound
}

func hostOf(s string) string { return strings.ToLower(strings.TrimSuffix(s, ".")) }

// servers records who answers for the domain and who takes its e-mail. An answer that did not come is not recorded: it is no change.
func (s *domainScan) servers(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	org := firstNonEmpty(scantarget.OrganizationalDomain(s.name), s.name)
	ns, err := s.d.watch.LookupNS(ctx, org+".")
	if err != nil || len(ns) == 0 {
		return fmt.Errorf("the name servers of %s could not be looked up: %w", org, errors.Join(err))
	}
	var names []string
	for _, n := range ns {
		names = append(names, hostOf(n.Host))
	}
	slices.Sort(names)
	s.fact(security.FactNameServers, true, security.ScanFact{Key: org, Name: org, Value: strings.Join(slices.Compact(names), ", ")})
	mx, err := s.d.watch.LookupMX(ctx, s.name+".")
	if err != nil && !dnsNotFound(err) {
		return fmt.Errorf("the mail servers of %s could not be looked up: %w", s.name, err)
	}
	names = nil
	for _, m := range mx {
		names = append(names, fmt.Sprintf("%d %s", m.Pref, firstNonEmpty(hostOf(m.Host), ".")))
	}
	slices.Sort(names)
	s.fact(security.FactMailServers, true, security.ScanFact{Key: s.name, Name: s.name, Value: firstNonEmpty(strings.Join(names, ", "), "none")})
	return nil
}

// fact adds entries to one list of this scan.
func (s *domainScan) fact(kind string, complete bool, list ...security.ScanFact) {
	s.facts = append(s.facts, security.ScanFacts{Kind: kind, Complete: complete, Facts: append([]security.ScanFact{}, list...)})
}

// inside reports whether a name is the domain or below it.
func inside(name, domain string) bool { return name == domain || strings.HasSuffix(name, "."+domain) }

// certificateNames records the names that certificates were issued for. They are never complete: a name whose certificate ended is not news when it gets
// another one.
func (s *domainScan) certificateNames(names map[string]bool) []string {
	var (
		facts []security.ScanFact
		hosts []string
	)
	for _, n := range sortedNames(names) {
		if bare := strings.TrimPrefix(n, "*."); inside(bare, s.name) && len(n) <= 253 {
			facts = append(facts, security.ScanFact{Key: n, Name: n})
			if bare == n {
				hosts = append(hosts, n)
			}
		}
	}
	s.fact(security.FactCertificateName, false, facts[:min(len(facts), 5000)]...)
	return hosts
}

func sortedNames(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// orphanPages are what hosting services answer for a name that points to them and that no customer of theirs has claimed: whoever claims it there has the
// name. Each is matched only behind the service's own addresses.
var orphanPages = []struct{ service, suffix, text string }{
	{"GitHub Pages", ".github.io", "There isn't a GitHub Pages site here"},
	{"Amazon S3", ".amazonaws.com", "<Code>NoSuchBucket</Code>"},
	{"Heroku", ".herokuapp.com", "no-such-app"},
	{"Heroku", ".herokudns.com", "no-such-app"},
	{"Shopify", ".myshopify.com", "Sorry, this shop is currently unavailable"},
	{"Netlify", ".netlify.app", "Not Found - Request ID"},
	{"Read the Docs", ".readthedocs.io", "unknown to Read the Docs"},
	{"Ghost", ".ghost.io", "Site unavailable"},
	{"Surge", ".surge.sh", "project not found"},
	{"Pantheon", ".pantheonsite.io", "The gods are wise, but do not know of the site which you seek"},
	{"Fastly", ".fastly.net", "Fastly error: unknown domain"},
	{"Bitbucket", ".bitbucket.io", "Repository not found"},
}

// takeovers looks for names that point to something which is gone. Whoever registers it there answers for the name from then on.
func (s *domainScan) takeovers(ctx context.Context, names []string) error {
	if len(names) > maxNames {
		names = names[:maxNames]
	}
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		failed int
		found  = make([]*security.ResultsFinding, len(names))
		slots  = make(chan struct{}, 8)
	)
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			nctx, cancel := context.WithTimeout(ctx, 40*time.Second)
			defer cancel()
			f, err := s.takeover(nctx, n)
			mu.Lock()
			defer mu.Unlock()
			if found[i] = f; err != nil {
				failed++
			}
		}()
	}
	wg.Wait()
	for _, f := range found {
		if f != nil {
			s.list = append(s.list, *f)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d names could not be looked up", failed, len(names))
	}
	return nil
}

func (s *domainScan) takeover(ctx context.Context, name string) (*security.ResultsFinding, error) {
	target, err := s.d.watch.CNAME(ctx, name)
	if err != nil || target == "" || inside(target, s.name) {
		return nil, err
	}
	const fix = "Remove the DNS record if the name is no longer used. Otherwise set up again what it points to, with your own account of that service."
	f := &security.ResultsFinding{RuleID: "domain.dangling-cname", Severity: security.SeverityHigh, Item: name, Remediation: fix,
		Title:       name + " points to something that does not exist",
		Description: "The name is an alias for a name that is gone. If that one can be had again, for example by creating a bucket, an app or an account with the same name, whoever does so answers for yours and can get certificates for it.",
		Evidence:    []security.ResultsEvidence{{Text: name + " is an alias for " + target + ", which does not exist"}}}
	exists, err := s.d.watch.Exists(ctx, target)
	switch {
	case err != nil:
		return nil, err
	case !exists:
		org := scantarget.OrganizationalDomain(target)
		if _, derr := scantarget.Domain(org); derr != nil {
			return nil, nil // not a name of the internet
		}
		// Names that a service gives to its customers, such as app.example.netlify.app, are not registered anywhere.
		if _, registry := publicsuffix.PublicSuffix(target); !registry {
			return f, nil
		}
		if there, err := s.d.watch.Exists(ctx, org); err == nil && !there {
			f.RuleID, f.Severity = "domain.takeover", security.SeverityCritical
			f.Title = name + " points to a domain that anybody can register"
			f.Evidence[0].Text = name + " is an alias for " + target + ", and nobody has registered " + org
		}
		return f, nil
	}
	for _, p := range orphanPages {
		if !strings.HasSuffix(target, p.suffix) {
			continue
		}
		if body := s.d.page(ctx, name); strings.Contains(body, p.text) {
			f.RuleID, f.Severity = "domain.takeover", security.SeverityCritical
			f.Title = name + " can be taken over at " + p.service
			f.Description = "The name points to " + p.service + ", where nobody has claimed it. Anybody with an account there can, and then shows pages under your name."
			f.Evidence[0].Text = fmt.Sprintf("%s is an alias for %s, which answers: %s", name, target, p.text)
			return f, nil
		}
	}
	return nil, nil
}

// fetchPage reads the first page of a name, at a public address only, without following it anywhere.
func fetchPage(ctx context.Context, name string) string {
	addrs, err := scantarget.ResolvePublic(ctx, net.DefaultResolver, name)
	if err != nil {
		return ""
	}
	dial := PinnedDial(name, addrs)
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // nothing secret is sent, and such a page has no certificate for the name
			DialContext: func(ctx context.Context, _, address string) (net.Conn, error) { return dial(ctx, address) }}}
	for _, scheme := range []string{"https://", "http://"} {
		req, err := newGet(ctx, scheme+name+"/")
		if err != nil {
			return ""
		}
		res, err := client.Do(req)
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		res.Body.Close()
		if len(b) > 0 && res.StatusCode/100 != 3 {
			return string(b)
		}
	}
	return ""
}

// systemDNS asks the system's resolver, and its servers directly for what it does not tell.
type systemDNS struct{ *net.Resolver }

// CNAME implements domainDNS.
func (r systemDNS) CNAME(ctx context.Context, name string) (string, error) {
	in, err := askServers(ctx, name, dnsmessage.TypeCNAME)
	if err != nil {
		return "", err
	}
	for _, a := range in.Answers {
		if x, ok := a.Body.(*dnsmessage.CNAMEResource); ok && strings.EqualFold(hostOf(a.Header.Name.String()), name) {
			return hostOf(x.CNAME.String()), nil
		}
	}
	return "", nil
}

// Exists implements domainDNS.
func (r systemDNS) Exists(ctx context.Context, name string) (bool, error) {
	in, err := askServers(ctx, name, dnsmessage.TypeA)
	return err == nil && in.RCode != dnsmessage.RCodeNameError, err
}

func askServers(ctx context.Context, name string, kind dnsmessage.Type) (*dnsmessage.Message, error) {
	var err error
	for range 2 {
		for _, server := range nameServers("/etc/resolv.conf") {
			var in *dnsmessage.Message
			if in, err = askDNS(ctx, server, name, kind); err == nil {
				return in, nil
			}
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, fmt.Errorf("cannot look up %s: %w", name, err)
}

func nameServers(file string) []string {
	b, _ := os.ReadFile(file)
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "nameserver" {
			if a, err := netip.ParseAddr(f[1]); err == nil {
				out = append(out, netip.AddrPortFrom(a, 53).String())
			}
		}
	}
	if len(out) == 0 {
		out = []string{"127.0.0.1:53"} // as in resolv.conf(5)
	}
	return out
}

// askDNS asks a server and returns its answer, which can be that there is no such name.
func askDNS(ctx context.Context, server, name string, kind dnsmessage.Type) (*dnsmessage.Message, error) {
	q, err := dnsmessage.NewName(name + ".")
	if err != nil {
		return nil, err
	}
	var id [2]byte
	_, _ = rand.Read(id[:])
	msg := dnsmessage.Message{Header: dnsmessage.Header{ID: binary.BigEndian.Uint16(id[:]), RecursionDesired: true},
		Questions: []dnsmessage.Question{{Name: q, Type: kind, Class: dnsmessage.ClassINET}}}
	out, err := msg.Pack()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	c, err := (&net.Dialer{}).DialContext(ctx, "udp", server)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	_ = c.SetDeadline(deadline)
	if _, err := c.Write(out); err != nil {
		return nil, err
	}
	buf := make([]byte, 4096)
	for {
		n, err := c.Read(buf)
		if err != nil {
			return nil, err
		}
		var in dnsmessage.Message
		if in.Unpack(buf[:n]) != nil || in.ID != msg.ID || !in.Response {
			continue // not the answer
		}
		switch in.RCode {
		case dnsmessage.RCodeSuccess, dnsmessage.RCodeNameError:
		default:
			return nil, fmt.Errorf("the DNS server answered %s", in.RCode)
		}
		return &in, nil
	}
}
