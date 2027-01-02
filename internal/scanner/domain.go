package scanner

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Domain looks at what a domain says about its mail (SPF, DKIM, DMARC) and which certificates were issued for it (Certificate
// Transparency), and what changes about it (domain_watch.go, lookalike.go). It reads public records, and connects to a name below the domain only when that
// points to a service where somebody else could claim it; the addresses of the domain itself get one DNS question (open_resolver.go). Whether the domain's own certificate is valid is
// what the tls check of synthetic monitoring watches, every minute and not once a week.
type Domain struct {
	dns   txtResolver
	ctURL string
	http  *http.Client
	now   func() time.Time

	watch domainDNS
	page  func(ctx context.Context, name string) string
	pause time.Duration // between two lookups of similar names
	// addrs returns the addresses of a name, all of them public, and dnsPort is where a DNS server listens (open_resolver.go).
	addrs   func(ctx context.Context, name string) ([]netip.Addr, error)
	dnsPort uint16

	mu    sync.Mutex
	known map[string]*domainMemory
}

type txtResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

// NewDomain creates the engine; dns nil = the system's resolver.
func NewDomain(dns txtResolver, ctURL string) *Domain {
	if dns == nil {
		dns = net.DefaultResolver
	}
	return &Domain{dns: dns, ctURL: ctURL, http: &http.Client{Timeout: 90 * time.Second}, now: time.Now,
		watch: systemDNS{net.DefaultResolver}, page: fetchPage, pause: similarPause, dnsPort: 53,
		addrs: func(ctx context.Context, name string) ([]netip.Addr, error) {
			return scantarget.ResolvePublic(ctx, net.DefaultResolver, name)
		}}
}

// Status implements Engine.
func (d *Domain) Status(context.Context) security.ScannerEngine {
	return security.ScannerEngine{Name: "DNS and certificate logs", Ready: true}
}

// txt returns the records of a name; none when the name has none. A server that does not answer is an error, not an absence.
func (d *Domain) txt(ctx context.Context, name string) ([]string, error) {
	var err error
	for range 3 {
		var list []string
		tctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		list, err = d.dns.LookupTXT(tctx, name+".")
		cancel()
		var de *net.DNSError
		if err == nil || (errors.As(err, &de) && de.IsNotFound) {
			return list, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, fmt.Errorf("cannot look up %s: %w", name, err)
}

// domainScan is one look at a domain.
type domainScan struct {
	d    *Domain
	name string
	list []security.ResultsFinding

	facts     []security.ScanFacts
	notJudged []string
	names     map[string]bool // that certificates were issued for; nil = the logs were not read
}

func (s *domainScan) add(rule, severity, title, item, fix, evidence string) {
	s.list = append(s.list, security.ResultsFinding{RuleID: "domain." + rule, Severity: severity, Title: title, Item: item, Remediation: fix,
		Evidence: []security.ResultsEvidence{{Text: evidence}}})
}

// Scan implements Engine.
func (d *Domain) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	name, err := scantarget.Domain(j.Ref)
	if err != nil {
		return nil, err
	}
	s := &domainScan{d: d, name: name}
	defer func() { j.facts, j.notJudged = s.facts, s.notJudged }()
	var problems []string
	watch := j.knows(security.FeatureFacts) && j.knows(security.FeatureNotJudged)
	certificates := func() error { return s.certificates(ctx, j.Options.ExpectedIssuers) }
	if watch {
		certificates = func() error { s.certificateLogs(ctx, j); return nil }
	}
	for i, step := range []struct {
		name string
		run  func() error
	}{
		{"SPF", func() error { return s.spf(ctx) }},
		{"DMARC", func() error { return s.dmarc(ctx) }},
		{"DKIM", func() error { return s.dkim(ctx, j.Options.DKIMSelectors) }},
		{"certificate logs", certificates},
	} {
		report("reading "+step.name, 5+i*15)
		if err := step.run(); err != nil {
			problems = append(problems, step.name+": "+err.Error())
		}
	}
	if watch {
		s.changes(ctx, j, report)
	}
	if len(problems) > 0 {
		return s.list, incomplete("%s", strings.Join(problems, "; "))
	}
	return s.list, nil
}

// maxSPFLookups is RFC 7208 §4.6.4: a receiver gives up after ten.
const maxSPFLookups = 10

func spfRecords(list []string) []string {
	var out []string
	for _, r := range list {
		if l := strings.ToLower(strings.TrimSpace(r)); l == "v=spf1" || strings.HasPrefix(l, "v=spf1 ") {
			out = append(out, l)
		}
	}
	return out
}

func (s *domainScan) spf(ctx context.Context) error {
	list, err := s.d.txt(ctx, s.name)
	if err != nil {
		return err
	}
	const item = "SPF"
	records := spfRecords(list)
	switch {
	case len(records) == 0:
		s.add("spf-missing", security.SeverityMedium, "No SPF record: anybody can send mail as "+s.name, item,
			"Publish one that names your mail servers and ends with -all. A domain that sends no mail publishes \"v=spf1 -all\".", "no TXT record of "+s.name+" starts with v=spf1")
		return nil
	case len(records) > 1:
		s.add("spf-invalid", security.SeverityMedium, "Several SPF records, which counts as none: "+s.name, item, "Merge them into one.", strings.Join(records, " | "))
		return nil
	}
	record := records[0]
	all := ""
	for _, t := range strings.Fields(record)[1:] {
		if strings.HasSuffix(t, "all") && len(t) <= 4 {
			all = t
			break // what follows is ignored
		}
	}
	switch {
	case all == "+all" || all == "all":
		s.add("spf-allows-all", security.SeverityHigh, "The SPF record lets every server send mail as "+s.name, item, "End it with -all.", record)
	case all == "?all", all == "" && !strings.Contains(record, "redirect="):
		s.add("spf-neutral", security.SeverityMedium, "The SPF record says nothing about other servers: "+s.name, item, "End it with -all, or ~all while you are still testing.", record)
	}
	n, err := s.spfLookups(ctx, record, map[string]bool{s.name: true}, 0)
	if err != nil {
		return err
	}
	if n > maxSPFLookups {
		s.add("spf-too-many-lookups", security.SeverityMedium, "The SPF record needs more lookups than receivers make: "+s.name, item,
			"Remove servers you no longer use, or replace include: with addresses. Beyond 10 lookups receivers treat the record as broken.", record)
	}
	return nil
}

func (s *domainScan) spfLookups(ctx context.Context, record string, seen map[string]bool, n int) (int, error) {
	for _, t := range strings.Fields(record)[1:] {
		t = strings.TrimLeft(t, "+-~?")
		mechanism, rest, _ := strings.Cut(t, ":")
		next := ""
		switch {
		case mechanism == "include":
			next = rest
		case strings.HasPrefix(t, "redirect="):
			next = strings.TrimPrefix(t, "redirect=")
		case mechanism == "a", mechanism == "mx", mechanism == "ptr", mechanism == "exists", strings.HasPrefix(t, "a/"), strings.HasPrefix(t, "mx/"):
			n++
			continue
		default:
			continue
		}
		if n++; n > maxSPFLookups || next == "" || strings.Contains(next, "%") || seen[next] {
			continue // over the limit, a macro that depends on the mail, or a circle
		}
		seen[next] = true
		if _, err := scantarget.Domain(next); err != nil && !strings.Contains(next, "_") { // names such as _spf.example.com are common here
			continue
		}
		list, err := s.d.txt(ctx, next)
		if err != nil {
			return n, err
		}
		if r := spfRecords(list); len(r) == 1 {
			if n, err = s.spfLookups(ctx, r[0], seen, n); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

// tags reads "k=v; k=v" records.
func tags(record string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(record, ";") {
		if k, v, ok := strings.Cut(p, "="); ok {
			out[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	return out
}

func (s *domainScan) dmarc(ctx context.Context) error {
	find := func(name string) ([]string, error) {
		list, err := s.d.txt(ctx, "_dmarc."+name)
		var out []string
		for _, r := range list {
			if strings.HasPrefix(strings.ToLower(strings.ReplaceAll(r, " ", "")), "v=dmarc1") {
				out = append(out, r)
			}
		}
		return out, err
	}
	const item = "DMARC"
	records, err := find(s.name)
	if err != nil {
		return err
	}
	inherited := false
	if org := scantarget.OrganizationalDomain(s.name); len(records) == 0 && org != s.name {
		if records, err = find(org); err != nil {
			return err
		}
		inherited = true
	}
	switch {
	case len(records) == 0:
		s.add("dmarc-missing", security.SeverityMedium, "No DMARC record: receivers do not know what to do with forged mail from "+s.name, item,
			"Publish one at _dmarc."+s.name+", first with p=none and rua= to see who sends, then with p=quarantine or p=reject.", "no TXT record of _dmarc."+s.name+" starts with v=DMARC1")
		return nil
	case len(records) > 1:
		s.add("dmarc-invalid", security.SeverityMedium, "Several DMARC records, which counts as none: "+s.name, item, "Keep one.", strings.Join(records, " | "))
		return nil
	}
	t := tags(records[0])
	policy := strings.ToLower(t["p"])
	if sp := strings.ToLower(t["sp"]); inherited && sp != "" {
		policy = sp
	}
	switch policy {
	case "quarantine", "reject":
		if pct := t["pct"]; pct != "" && pct != "100" {
			s.add("dmarc-partial", security.SeverityLow, "The DMARC policy applies to a part of the mail only: "+s.name, item, "Remove pct= when the reports look right.", records[0])
		}
	case "none":
		s.add("dmarc-none", security.SeverityLow, "DMARC only watches forged mail from "+s.name, item, "Change to p=quarantine and then p=reject once the reports show that your own mail passes.", records[0])
	default:
		s.add("dmarc-invalid", security.SeverityMedium, "The DMARC record has no valid policy: "+s.name, item, "Set p= to none, quarantine or reject.", records[0])
	}
	return nil
}

// commonSelectors are those of widespread mail services. A domain's selectors cannot be listed: that none of these exists says nothing.
var commonSelectors = []string{"default", "google", "selector1", "selector2", "k1", "k2", "k3", "s1", "s2", "mail", "dkim", "smtp", "mandrill", "zoho", "fm1", "fm2", "fm3", "protonmail"}

func (s *domainScan) dkim(ctx context.Context, expected []string) error {
	names := append([]string{}, expected...)
	for _, c := range commonSelectors {
		if !containsFold(names, c) {
			names = append(names, c)
		}
	}
	for i, sel := range names {
		where := sel + "._domainkey." + s.name
		list, err := s.d.txt(ctx, where)
		if err != nil {
			return err
		}
		item := "DKIM " + strings.ToLower(sel)
		key, found := "", false
		for _, r := range list {
			t := tags(r)
			if p, ok := t["p"]; ok && (t["v"] == "" || strings.EqualFold(t["v"], "DKIM1")) {
				key, found = strings.Join(strings.Fields(p), ""), true
				if k := strings.ToLower(t["k"]); k != "" && k != "rsa" {
					key = "" // ed25519 keys have one length
				} else if key == "" {
					key = "revoked"
				}
				break
			}
		}
		switch {
		case !found:
			if i < len(expected) {
				s.add("dkim-missing", security.SeverityMedium, "A DKIM key is missing: "+where, item, "Publish the key again, or remove the selector from the target.", "no TXT record with a key at "+where)
			}
		case key == "revoked":
			if i < len(expected) {
				s.add("dkim-missing", security.SeverityMedium, "A DKIM key was revoked: "+where, item, "Publish a new key, or remove the selector from the target.", "the key at "+where+" is empty")
			}
		case key != "":
			if bits := rsaBits(key); bits > 0 && bits < 2048 {
				severity := security.SeverityLow
				if bits < 1024 {
					severity = security.SeverityHigh
				}
				s.add("dkim-weak-key", severity, fmt.Sprintf("A DKIM key has only %d bits: %s", bits, where), item, "Replace it with a key of 2048 bits.", where)
			}
		}
	}
	return nil
}

func containsFold(list []string, v string) bool {
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}

// rsaBits returns the length of a public key, 0 when it cannot be read.
func rsaBits(b64 string) int {
	der, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return 0
	}
	if k, err := x509.ParsePKIXPublicKey(der); err == nil {
		if r, ok := k.(*rsa.PublicKey); ok {
			return r.N.BitLen()
		}
		return 0
	}
	if k, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return k.N.BitLen()
	}
	return 0
}

// certificates compares the issuers of the certificates that are valid now with those the organization uses. Certificates of names below
// the domain count too: an attacker who can answer for one name gets one for that name.
func (s *domainScan) certificates(ctx context.Context, expected []string) error {
	if s.d.ctURL == "" {
		return nil
	}
	req, err := newGet(ctx, s.d.ctURL+"/?"+url.Values{"q": {s.name}, "output": {"json"}, "exclude": {"expired"}, "deduplicate": {"Y"}}.Encode())
	if err != nil {
		return err
	}
	res, err := s.d.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", s.d.ctURL, res.StatusCode)
	}
	var entries []struct {
		Issuer    string `json:"issuer_name"`
		Names     string `json:"name_value"`
		NotBefore string `json:"not_before"`
		NotAfter  string `json:"not_after"`
		Serial    string `json:"serial_number"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("unexpected answer: %w", err)
	}
	type group struct {
		names    map[string]bool
		evidence []security.ResultsEvidence
	}
	byIssuer := map[string]*group{}
	s.names = map[string]bool{}
	for _, e := range entries {
		end, err := time.Parse("2006-01-02T15:04:05", e.NotAfter)
		if err != nil || end.Before(s.d.now()) {
			continue
		}
		for _, n := range strings.Fields(e.Names) {
			s.names[strings.ToLower(n)] = true
		}
		issuer := organization(e.Issuer)
		if containsIssuer(expected, issuer) {
			continue
		}
		g := byIssuer[issuer]
		if g == nil {
			g = &group{names: map[string]bool{}}
			byIssuer[issuer] = g
		}
		names := strings.Fields(e.Names)
		for _, n := range names {
			g.names[strings.ToLower(n)] = true
		}
		if len(g.evidence) < security.MaxEvidence {
			g.evidence = append(g.evidence, security.ResultsEvidence{Text: strings.Join(names, ", "),
				Attributes: map[string]string{"issuer": e.Issuer, "serial": e.Serial, "not_before": e.NotBefore, "not_after": e.NotAfter}})
		}
	}
	issuers := make([]string, 0, len(byIssuer))
	for k := range byIssuer {
		issuers = append(issuers, k)
	}
	sort.Strings(issuers)
	for _, issuer := range issuers {
		g := byIssuer[issuer]
		f := security.ResultsFinding{RuleID: "domain.certificate-issuer", Severity: security.SeverityLow, Item: issuer, Evidence: g.evidence,
			Title:       fmt.Sprintf("Certificates of %s are issued by %s", s.name, issuer),
			Description: "The public certificate logs have valid certificates of this issuer for the domain or names below it.",
			Remediation: "If you use this issuer, add it to the expected issuers of the target; the next scan then closes this finding, and reports any other issuer as high. If not, find out who ordered the certificate, have it revoked, and publish a CAA record."}
		if len(expected) > 0 {
			f.Severity = security.SeverityHigh
			f.Title = fmt.Sprintf("Certificates of %s from an unexpected issuer: %s", s.name, issuer)
		}
		s.list = append(s.list, f)
	}
	return nil
}

// organization is the O= of a distinguished name such as "C=US, O=Let's Encrypt, CN=R3". The CN changes with every intermediate.
func organization(dn string) string {
	rest := dn
	for rest != "" {
		i := strings.Index(rest, "O=")
		if i < 0 {
			break
		}
		if i > 0 && rest[i-1] != ' ' && rest[i-1] != ',' { // the end of another attribute's name
			rest = rest[i+2:]
			continue
		}
		v := rest[i+2:]
		if strings.HasPrefix(v, `"`) {
			if end := strings.Index(v[1:], `"`); end >= 0 {
				return security.Clean(v[1:1+end], 200)
			}
		}
		v, _, _ = strings.Cut(v, ", ")
		return security.Clean(firstNonEmpty(strings.TrimSpace(v), dn), 200)
	}
	return security.Clean(firstNonEmpty(dn, "unknown"), 200)
}

func containsIssuer(expected []string, issuer string) bool {
	for _, e := range expected {
		if strings.Contains(strings.ToLower(issuer), strings.ToLower(e)) {
			return true
		}
	}
	return false
}

func newGet(ctx context.Context, u string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err == nil {
		req.Header.Set("User-Agent", "openlog-scanner")
	}
	return req, err
}
