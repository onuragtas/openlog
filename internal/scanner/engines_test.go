package scanner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

func byRule(list []security.ResultsFinding) map[string]security.ResultsFinding {
	out := map[string]security.ResultsFinding{}
	for _, f := range list {
		out[f.RuleID+" | "+f.Item] = f
	}
	return out
}

func TestTrivyFindings(t *testing.T) {
	const report = `{"Metadata":{"RepoDigests":["a/b@sha256:1"]},"Results":[
		{"Target":"a/b (debian 12.4)","Class":"os-pkgs","Type":"debian","Vulnerabilities":[
			{"VulnerabilityID":"CVE-1","PkgName":"libssl3","InstalledVersion":"3.0.11-1","FixedVersion":"3.0.13-1","Severity":"HIGH","Title":"bad","PrimaryURL":"https://avd.aquasec.com/nvd/cve-1"},
			{"VulnerabilityID":"CVE-2","PkgName":"libc6","InstalledVersion":"2.36","Severity":"HIGH","Status":"affected"},
			{"VulnerabilityID":"CVE-3","PkgName":"zlib1g","InstalledVersion":"1.2","Severity":"CRITICAL","Status":"will_not_fix"},
			{"VulnerabilityID":"CVE-6","PkgName":"linux-libc-dev","InstalledVersion":"4.19","FixedVersion":"4.20","Severity":"CRITICAL"},
			{"VulnerabilityID":"CVE-4","PkgName":"x","InstalledVersion":"1","FixedVersion":"2","Severity":"UNKNOWN"}]},
		{"Target":"app/package-lock.json","Class":"lang-pkgs","Type":"npm","Vulnerabilities":[{"VulnerabilityID":"CVE-5","PkgName":"lodash","InstalledVersion":"4.17.0","FixedVersion":"4.17.21","Severity":"MEDIUM"}]},
		{"Target":"Node.js","Class":"lang-pkgs","Type":"node-pkg","Vulnerabilities":[{"VulnerabilityID":"CVE-5","PkgName":"lodash","PkgPath":"srv/node_modules/lodash/package.json","InstalledVersion":"4.17.0","FixedVersion":"4.17.21","Severity":"MEDIUM"}]}]}`
	list, err := trivyFindings([]byte(report))
	if err != nil {
		t.Fatal(err)
	}
	got := byRule(list)
	want := map[string]string{"CVE-1 | libssl3": "high", "CVE-3 | zlib1g": "critical", "CVE-4 | x": "low", "CVE-5 | lodash (app/package-lock.json)": "medium", "CVE-5 | lodash (srv/node_modules/lodash/package.json)": "medium"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for k, sev := range want {
		if got[k].Severity != sev {
			t.Errorf("%s: %+v", k, got[k])
		}
	}
	after, err := trivyFindings([]byte(strings.ReplaceAll(strings.ReplaceAll(report, "3.0.11-1", "3.0.12-1"), "debian 12.4", "debian 12.5")))
	if err != nil || byRule(after)["CVE-1 | libssl3"].RuleID == "" {
		t.Errorf("another version made it another finding: %v", err)
	}
	var inc *Incomplete
	if _, err := trivyFindings([]byte(`{"Metadata":{}}`)); !errors.As(err, &inc) {
		t.Errorf("an image nothing is known about is complete: %v", err)
	}
	if _, err := trivyFindings([]byte(`<html>`)); err == nil {
		t.Error("no error")
	}
}

func TestNucleiFinding(t *testing.T) {
	line := func(path string) []byte {
		return []byte(`{"template-id":"git-config","info":{"name":"Git Configuration","severity":"medium","reference":["https://a.example/x"]},"matcher-name":"cfg","matched-at":"https://shop.example.com:8443` + path + `","extracted-results":["a"]}`)
	}
	a, ok := nucleiFinding(line("/.git/config?x=2vRandom1"))
	b, _ := nucleiFinding(line("/2vRandom2/.git/config"))
	if !ok || a.RuleID != "git-config" || a.Item != "https:8443 cfg" || a.Item != b.Item || a.Severity != "medium" || a.Evidence[0].Attributes["extracted"] != "a" {
		t.Fatalf("%+v %+v", a, b)
	}
	if f, ok := nucleiFinding([]byte(`{"template-id":"x","info":{"severity":"strange","reference":"https://one.example/"}}`)); !ok || f.Severity != "low" || f.Title != "x" || len(f.References) != 1 {
		t.Fatalf("%+v", f)
	}
	for _, bad := range []string{"", "text", "[]", `{"info":{}}`} {
		if _, ok := nucleiFinding([]byte(bad)); ok {
			t.Errorf("%q is a finding", bad)
		}
	}
}

// fakeNuclei is a program that prints a result and tells how it was called.
func fakeNuclei(t *testing.T, script string) (*Nuclei, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "nuclei")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho \"$@\" > "+dir+"/args\n"+script), 0o700); err != nil { //nolint:gosec // a script
		t.Fatal(err)
	}
	return &Nuclei{Path: path, Templates: "/templates", WorkDir: dir, Rate: 7, pin: func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}}, dir + "/args"
}

func TestNucleiScan(t *testing.T) {
	const result = `echo '{"template-id":"a","info":{"name":"A","severity":"high"},"matched-at":"http://shop.example-target.com/"}'`
	j := &Job{Ref: "shop.example-target.com", DeadlineAt: time.Now().Add(time.Minute)}
	up := func(context.Context, *Proxy, string) []string {
		return []string{"https://shop.example-target.com", "http://shop.example-target.com"}
	}
	run := func(script string, probe func(context.Context, *Proxy, string) []string) ([]security.ResultsFinding, error, string) { //nolint:revive // a test
		n, args := fakeNuclei(t, script)
		n.probe = probe
		list, err := n.Scan(t.Context(), j, func(string, int) {})
		b, _ := os.ReadFile(args)
		return list, err, string(b)
	}
	var inc *Incomplete
	// Nothing was ever connected through the proxy, which is what a target that is down looks like.
	list, err, args := run(result, up)
	if !errors.As(err, &inc) || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	for _, want := range []string{"-u https://shop.example-target.com -u http://shop.example-target.com ", "-proxy http://127.0.0.1:", "-no-interactsh", "-disable-update-check", "-disable-unsigned-templates", "-rate-limit 7", "-pt http", "dos,", "default-login", "bruteforce"} {
		if !strings.Contains(args, want) {
			t.Errorf("%q is not in %s", want, args)
		}
	}
	if list, err, _ = run(result+"\nexit 3", up); !errors.As(err, &inc) || len(list) != 1 {
		t.Errorf("a program that failed: %v %v", list, err)
	}
	if _, err, _ = run(result, func(context.Context, *Proxy, string) []string { return nil }); err == nil || errors.As(err, &inc) {
		t.Errorf("a target that does not answer: %v", err)
	}
	for _, ref := range []string{"127.0.0.1", "localhost", "-config=x.com", "a.com,b.com", "a.com -t /etc"} {
		n, args := fakeNuclei(t, result)
		if _, err := n.Scan(t.Context(), &Job{Ref: ref}, func(string, int) {}); err == nil {
			t.Errorf("%q was scanned", ref)
		}
		if _, err := os.Stat(args); err == nil {
			t.Errorf("the program was started for %q", ref)
		}
	}
	// By now the name stands for something else.
	n, started := fakeNuclei(t, result)
	n.pin, n.resolver = nil, fakeDNS{"shop.example-target.com": "10.0.0.7"}
	if _, err := n.Scan(t.Context(), j, func(string, int) {}); err == nil {
		t.Error("a name that points into the private network was scanned")
	}
	if _, err := os.Stat(started); err == nil {
		t.Error("the program was started")
	}
}

// ---- domain ----

type records map[string][]string

func (r records) LookupTXT(_ context.Context, name string) ([]string, error) {
	if v, ok := r[strings.TrimSuffix(name, ".")]; ok {
		if v == nil {
			return nil, errors.New("server failure")
		}
		return v, nil
	}
	return nil, notFound(name)
}

const rsa1024 = "MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDfl0chtL4siFYCrSPxw43fqc4zOo3N+Il220oK2Cp+NZw9Kuvg8iu2Ua3zfbUnZWvWK4aEeooliRd7SXIhKpXkgkwnAB3DGAQ6+/7UVXf9xOeupr1DqSwKt/EQrrmDwrZCuMSMwvBr6wvMCaPCL2rZ4LVuI9hKjSS3p4uhHRd+CQIDAQAB"

func TestDomain(t *testing.T) {
	good := records{"example.com": {"google-site=1", "v=spf1 ip4:198.51.100.1 include:_spf.example.net -all"}, "_spf.example.net": {"v=spf1 ip4:198.51.100.2 ~all"}, "_dmarc.example.com": {"v=DMARC1; p=reject; rua=mailto:a@example.com"}}
	with := func(changes records) records {
		out := records{}
		for k, v := range good {
			out[k] = v
		}
		for k, v := range changes {
			if len(v) == 1 && v[0] == "gone" {
				delete(out, k)
			} else {
				out[k] = v
			}
		}
		return out
	}
	circle := records{"example.com": {"v=spf1 include:a.example.net -all"}, "a.example.net": {"v=spf1 include:example.com include:a.example.net -all"}}
	many := records{"example.com": {"v=spf1 include:1.example.net include:2.example.net a mx -all"}}
	for i := range 2 {
		many[fmt.Sprintf("%d.example.net", i+1)] = []string{"v=spf1 a mx ptr exists:x.example.com -all"}
	}
	for _, c := range []struct {
		name     string
		dns      records
		options  security.ScanOptions
		ref      string
		want     string // rule:severity ...
		unfinish bool
	}{
		{name: "good", dns: good},
		{name: "nothing", dns: records{}, want: "spf-missing:medium dmarc-missing:medium"},
		{name: "everybody", dns: with(records{"example.com": {"v=spf1 +all"}}), want: "spf-allows-all:high"},
		{name: "everybody, short", dns: with(records{"example.com": {"v=spf1 all"}}), want: "spf-allows-all:high"},
		{name: "neutral", dns: with(records{"example.com": {"v=spf1 a ?all"}}), want: "spf-neutral:medium"},
		{name: "no end", dns: with(records{"example.com": {"v=spf1 a"}}), want: "spf-neutral:medium"},
		{name: "redirect", dns: with(records{"example.com": {"v=spf1 redirect=_spf.example.net"}})},
		{name: "two", dns: with(records{"example.com": {"v=spf1 -all", "v=spf1 a -all"}}), want: "spf-invalid:medium"},
		{name: "a record that only looks like one", dns: with(records{"example.com": {"v=spf10 -all"}}), want: "spf-missing:medium"},
		{name: "a circle", dns: with(circle)},
		{name: "too many lookups", dns: with(many), want: "spf-too-many-lookups:medium"},
		{name: "only watching", dns: with(records{"_dmarc.example.com": {"v=DMARC1; p=none"}}), want: "dmarc-none:low"},
		{name: "a part", dns: with(records{"_dmarc.example.com": {"v=DMARC1;p=reject;pct=10"}}), want: "dmarc-partial:low"},
		{name: "no policy", dns: with(records{"_dmarc.example.com": {"v=DMARC1; rua=mailto:a@b.c"}}), want: "dmarc-invalid:medium"},
		{name: "inherited", ref: "shop.example.com", dns: with(records{"shop.example.com": {"v=spf1 -all"}})},
		{name: "inherited, weaker below", ref: "shop.example.com", dns: with(records{"shop.example.com": {"v=spf1 -all"}, "_dmarc.example.com": {"v=DMARC1; p=reject; sp=none"}}), want: "dmarc-none:low"},
		{name: "a short key", dns: with(records{"google._domainkey.example.com": {"v=DKIM1; k=rsa; p=" + rsa1024}}), want: "dkim-weak-key:low"},
		{name: "an expected key", dns: good, options: security.ScanOptions{DKIMSelectors: []string{"corp"}}, want: "dkim-missing:medium"},
		{name: "a revoked key that is expected", dns: with(records{"corp._domainkey.example.com": {"v=DKIM1; p="}}), options: security.ScanOptions{DKIMSelectors: []string{"corp"}}, want: "dkim-missing:medium"},
		{name: "a revoked key that is not", dns: with(records{"google._domainkey.example.com": {"v=DKIM1; p="}})},
		{name: "an elliptic key", dns: with(records{"s1._domainkey.example.com": {"v=DKIM1; k=ed25519; p=11qYAYKxCrfVS/7TyWQHOg7hcvPapiMlrwIaaPcHURo="}})},
		{name: "a server that fails says nothing", dns: with(records{"example.com": nil, "_dmarc.example.com": nil}), unfinish: true},
	} {
		ref := c.ref
		if ref == "" {
			ref = "example.com"
		}
		list, err := NewDomain(c.dns, "").Scan(t.Context(), &Job{Ref: ref, Options: c.options}, func(string, int) {})
		var got []string
		for _, f := range list {
			got = append(got, strings.TrimPrefix(f.RuleID, "domain.")+":"+f.Severity)
		}
		var inc *Incomplete
		if strings.Join(got, " ") != c.want || errors.As(err, &inc) != c.unfinish || (err != nil) != c.unfinish {
			t.Errorf("%s: %v %v, want %q", c.name, got, err, c.want)
		}
	}
}

func TestCertificateLogs(t *testing.T) {
	status := 200
	body := `[{"issuer_name":"C=US, O=Let's Encrypt, CN=R11","name_value":"example.com\nwww.example.com","not_before":"2026-12-01T00:00:00","not_after":"2027-03-01T00:00:00","serial_number":"01"},
		{"issuer_name":"C=US, O=Let's Encrypt, CN=E6","name_value":"api.example.com","not_before":"2026-12-01T00:00:00","not_after":"2027-03-01T00:00:00","serial_number":"02"},
		{"issuer_name":"C=GB, O=\"Evil, Inc\", CN=x","name_value":"login.example.com","not_before":"2026-12-01T00:00:00","not_after":"2027-03-01T00:00:00","serial_number":"03"},
		{"issuer_name":"C=US, O=Old CA, CN=x","name_value":"example.com","not_before":"2020-12-01T00:00:00","not_after":"2021-03-01T00:00:00","serial_number":"04"}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "example.com" || r.URL.Query().Get("output") != "json" {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	dns := records{"example.com": {"v=spf1 -all"}, "_dmarc.example.com": {"v=DMARC1; p=reject"}}
	scan := func(issuers ...string) (string, error) {
		d := NewDomain(dns, srv.URL)
		d.now = func() time.Time { return time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC) }
		list, err := d.Scan(t.Context(), &Job{Ref: "example.com", Options: security.ScanOptions{ExpectedIssuers: issuers}}, func(string, int) {})
		var out []string
		for _, f := range list {
			out = append(out, f.Item+":"+f.Severity)
		}
		return strings.Join(out, " "), err
	}
	// Two intermediates of one authority are one issuer; expired certificates do not count.
	if got, err := scan(); got != "Evil, Inc:low Let's Encrypt:low" || err != nil {
		t.Errorf("%q %v", got, err)
	}
	if got, err := scan("let's encrypt"); got != "Evil, Inc:high" || err != nil {
		t.Errorf("%q %v", got, err)
	}
	if got, err := scan("Let's Encrypt", "Evil, Inc"); got != "" || err != nil {
		t.Errorf("%q %v", got, err)
	}
	var inc *Incomplete
	status = 502
	if _, err := scan(); !errors.As(err, &inc) {
		t.Errorf("%v", err)
	}
	status, body = 200, "<html>busy</html>"
	if _, err := scan(); !errors.As(err, &inc) {
		t.Errorf("%v", err)
	}
}
