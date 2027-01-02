package scanner

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/onuragtas/openlog/internal/security"
)

// fakeZone answers "NS name", "MX name", "CNAME name" and "A name"; a name without any entry does not exist, and "fail" is no answer.
type fakeZone struct {
	mu sync.Mutex
	m  map[string]string
}

var errNoName = &net.DNSError{Err: "no such host", IsNotFound: true}

func (z *fakeZone) get(kind, name string) (string, error) {
	z.mu.Lock()
	defer z.mu.Unlock()
	v, ok := z.m[kind+" "+strings.TrimSuffix(name, ".")]
	switch {
	case !ok:
		return "", errNoName
	case v == "fail":
		return "", &net.DNSError{Err: "server misbehaving", IsTemporary: true}
	}
	return v, nil
}

func (z *fakeZone) LookupNS(_ context.Context, name string) (out []*net.NS, err error) {
	v, err := z.get("NS", name)
	for _, h := range strings.Fields(v) {
		out = append(out, &net.NS{Host: h + "."})
	}
	return out, err
}

func (z *fakeZone) LookupMX(_ context.Context, name string) (out []*net.MX, err error) {
	v, err := z.get("MX", name)
	for _, h := range strings.Fields(v) {
		out = append(out, &net.MX{Host: h + ".", Pref: 10})
	}
	return out, err
}

func (z *fakeZone) LookupHost(_ context.Context, name string) ([]string, error) {
	v, err := z.get("A", name)
	return strings.Fields(v), err
}

func (z *fakeZone) CNAME(_ context.Context, name string) (string, error) {
	v, err := z.get("CNAME", name)
	if errors.Is(err, errNoName) {
		return "", nil
	}
	return v, err
}

func (z *fakeZone) Exists(_ context.Context, name string) (bool, error) {
	for _, kind := range []string{"A", "NS", "MX"} {
		if _, err := z.get(kind, name); !dnsNotFound(err) {
			return err == nil, err
		}
	}
	return false, nil
}

func watchedDomain(t *testing.T, zone *fakeZone, logs *string) (*Domain, func(requested bool) (string, *Job, error), *time.Time) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if *logs == "" {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(*logs))
	}))
	t.Cleanup(srv.Close)
	d := NewDomain(records{"example.com": {"v=spf1 -all"}, "_dmarc.example.com": {"v=DMARC1; p=reject"}}, srv.URL)
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	d.now = func() time.Time { return now }
	d.watch, d.pause = zone, time.Microsecond
	d.addrs = func(context.Context, string) ([]netip.Addr, error) { return nil, nil }
	d.page = func(_ context.Context, name string) string {
		if name == "blog.example.com" {
			return "<h1>404</h1> There isn't a GitHub Pages site here."
		}
		return "hello"
	}
	return d, func(requested bool) (string, *Job, error) {
		j := &Job{Ref: "example.com", Features: allFeatures, Requested: requested, Options: security.ScanOptions{ExpectedIssuers: []string{"Let's Encrypt"}}}
		list, err := d.Scan(t.Context(), j, func(string, int) {})
		var got []string
		for _, x := range list {
			got = append(got, x.RuleID+":"+x.Severity+":"+x.Item)
		}
		slices.Sort(got)
		return strings.Join(got, " "), j, err
	}, &now
}

const certificateLog = `[{"issuer_name":"O=Let's Encrypt","name_value":"example.com\n*.example.com\nwww.example.com\nblog.example.com\nold.example.com\nshop.example.com\nmail.example.com\nother.test","not_after":"2030-01-01T00:00:00"}]`

func factsOf(j *Job, kind string) (string, bool) {
	for _, f := range j.facts {
		if f.Kind == kind {
			var out []string
			for _, x := range f.Facts {
				out = append(out, x.Key+"="+x.Value)
			}
			slices.Sort(out)
			return strings.Join(out, " "), true
		}
	}
	return "", false
}

func TestDomainChanges(t *testing.T) {
	zone := &fakeZone{m: map[string]string{
		"NS example.com": "ns2.dns.example.net ns1.dns.example.net", "MX example.com": "mx.example.net", "A example.com": "198.51.100.1", "A www.example.com": "198.51.100.1",
		"CNAME www.example.com":  "example.com",
		"CNAME blog.example.com": "acme.github.io", "A acme.github.io": "198.51.100.2",
		"CNAME old.example.com": "acme-old.azurewebsites.net", "NS azurewebsites.net": "ns.example.net",
		"CNAME shop.example.com": "shops.gone-company.com",
		"CNAME mail.example.com": "ghs.example.net", "A ghs.example.net": "198.51.100.3",
		// Similar names: one in use, one that is for sale, one that does not answer.
		"NS examp1e.com": "ns.evil.example", "MX examp1e.com": "mx.evil.example", "NS example.net": "ns1.sedoparking.com", "MX example.net": "mx.sedoparking.com", "NS exmple.com": "fail",
		"NS example.org": "ns.example.org",
	}}
	logs := certificateLog
	_, scan, now := watchedDomain(t, zone, &logs)
	got, j, err := scan(false)
	if want := "domain.dangling-cname:high:old.example.com domain.takeover:critical:blog.example.com domain.takeover:critical:shop.example.com"; got != want || err != nil || len(j.notJudged) != 0 {
		t.Fatalf("%s %v %v", got, j.notJudged, err)
	}
	for kind, want := range map[string]string{security.FactNameServers: "example.com=ns1.dns.example.net, ns2.dns.example.net", security.FactMailServers: "example.com=10 mx.example.net",
		security.FactCertificateName: "*.example.com= blog.example.com= example.com= mail.example.com= old.example.com= shop.example.com= www.example.com="} {
		if got, _ := factsOf(j, kind); got != want {
			t.Errorf("%s: %s", kind, got)
		}
	}
	similar, _ := factsOf(j, security.FactLookalike)
	for name, want := range map[string]bool{"examp1e.com=active": true, "example.net=registered": true, "example.org=registered": true, "exmple.com=": false, "exampl.com=free": true} {
		if strings.Contains(similar, name) != want {
			t.Errorf("%s is %v", name, !want)
		}
	}

	// A few hours later only the DNS is asked. What was not looked at is said to be so.
	*now = now.Add(6 * time.Hour)
	zone.mu.Lock()
	zone.m["NS example.com"] = "fail"
	zone.mu.Unlock()
	got, j, err = scan(false)
	_, ns := factsOf(j, security.FactNameServers)
	_, cert := factsOf(j, security.FactCertificateName)
	_, sim := factsOf(j, security.FactLookalike)
	if err != nil || ns || cert || sim || strings.Join(j.notJudged, " ") != "domain.certificate-issuer" || !strings.Contains(got, "blog.example.com") {
		t.Fatalf("%s %v %v ns=%v cert=%v similar=%v", got, j.notJudged, err, ns, cert, sim)
	}
	if _, j, _ = scan(true); len(j.facts) < 2 { // somebody asked: everything is read
		t.Fatalf("%+v", j.facts)
	}

	// An alias that could not be looked up closes nothing.
	zone.mu.Lock()
	zone.m["CNAME old.example.com"] = "fail"
	zone.mu.Unlock()
	if _, j, err = scan(false); err != nil || !slices.Contains(j.notJudged, "domain.dangling-cname") {
		t.Fatalf("%v %v", j.notJudged, err)
	}
}

// The public server of the certificate logs is often down. That is no finding before it lasted for days, and never a scan that failed.
func TestCertificateLogsThatDoNotAnswer(t *testing.T) {
	logs := ""
	_, scan, now := watchedDomain(t, &fakeZone{m: map[string]string{"NS example.com": "ns.example.net"}}, &logs)
	for day := range 5 {
		got, j, err := scan(false)
		want := ""
		if day >= 3 {
			want = "domain.certificate-logs-unread:low:logs"
		}
		if got != want || err != nil || !slices.Contains(j.notJudged, "domain.certificate-issuer") || !slices.Contains(j.notJudged, "domain.takeover") {
			t.Errorf("day %d: %q %v %v", day, got, j.notJudged, err)
		}
		*now = now.Add(24 * time.Hour)
	}
	logs = certificateLog
	if got, j, _ := scan(false); strings.Contains(got, "unread") || slices.Contains(j.notJudged, "domain.certificate-issuer") {
		t.Errorf("%q %v", got, j.notJudged)
	}
}

func TestSimilarNames(t *testing.T) {
	list := similarNames("example.com")
	var names []string
	for _, n := range list {
		names = append(names, n.name)
	}
	for _, want := range []string{"examp1e.com", "example.net", "example.com.tr", "example-login.com", "exmaple.com", "exampel.com", "examplle.com", "xn--exmple-4nf.com", "exarnple.com"} {
		if !slices.Contains(names, want) {
			t.Errorf("%s is missing", want)
		}
	}
	if len(names) > maxSimilar || slices.Contains(names, "example.com") {
		t.Errorf("%d names", len(names))
	}
	if n := len(similarNames("ab.com")); n != 0 {
		t.Errorf("%d names for a short one", n)
	}
	if n := len(similarNames("a-very-long-company-name.com")); n < 200 || n > maxSimilar {
		t.Errorf("%d names for a long one", n)
	}
}

// The alias of a name whose destination is gone, as a DNS server really answers it.
func TestAskDNS(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var q dnsmessage.Message
			if q.Unpack(buf[:n]) != nil {
				continue
			}
			a := dnsmessage.Message{Header: dnsmessage.Header{ID: q.ID, Response: true, RCode: dnsmessage.RCodeNameError}, Questions: q.Questions}
			if q.Questions[0].Type == dnsmessage.TypeCNAME {
				a.RCode = dnsmessage.RCodeSuccess
				a.Answers = []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: q.Questions[0].Name, Type: dnsmessage.TypeCNAME, Class: dnsmessage.ClassINET},
					Body: &dnsmessage.CNAMEResource{CNAME: dnsmessage.MustNewName("Gone.example.net.")}}}
			}
			other := a
			other.ID++ // an answer to another question comes first
			for _, m := range []dnsmessage.Message{other, a} {
				b, _ := m.Pack()
				_, _ = pc.WriteTo(b, from)
			}
		}
	}()
	in, err := askDNS(t.Context(), pc.LocalAddr().String(), "old.example.com", dnsmessage.TypeCNAME)
	if err != nil || len(in.Answers) != 1 || hostOf(in.Answers[0].Body.(*dnsmessage.CNAMEResource).CNAME.String()) != "gone.example.net" {
		t.Fatalf("%+v %v", in, err)
	}
	if in, err = askDNS(t.Context(), pc.LocalAddr().String(), "gone.example.net", dnsmessage.TypeA); err != nil || in.RCode != dnsmessage.RCodeNameError {
		t.Fatalf("%+v %v", in, err)
	}
}
