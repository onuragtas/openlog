package scantarget

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

type fakeDNS struct {
	txt map[string][]string
	ip  map[string][]string
	err error
}

func (f fakeDNS) LookupTXT(_ context.Context, name string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	if v, ok := f.txt[name]; ok {
		return v, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (f fakeDNS) LookupNetIP(_ context.Context, _, name string) ([]netip.Addr, error) {
	var out []netip.Addr
	for _, v := range f.ip[name] {
		out = append(out, netip.MustParseAddr(v))
	}
	return out, f.err
}

const token = "0123456789abcdef0123456789abcdef01234567"

type page struct {
	status int
	body   string
	header string
}

func (p page) RoundTrip(r *http.Request) (*http.Response, error) {
	if p.status == 0 {
		return nil, errors.New("connection refused")
	}
	rec := httptest.NewRecorder()
	if p.header != "" {
		rec.Header().Set("Location", p.header)
	}
	rec.WriteHeader(p.status)
	_, _ = rec.WriteString(p.body)
	res := rec.Result()
	res.Request = r
	return res, nil
}

func TestProve(t *testing.T) {
	const name = "_openlog-scan.example.com."
	for _, c := range []struct {
		name string
		dns  fakeDNS
		web  page
		want string
		err  error // ErrNoProof, or any other error when set to errOther
	}{
		{name: "dns", dns: fakeDNS{txt: map[string][]string{name: {"other", "openlog-scan=" + token}}}, want: ProofDNS},
		{name: "http", web: page{status: 200, body: "openlog-scan=" + token + "\n"}, want: ProofHTTP},
		{name: "http while dns is down", dns: fakeDNS{err: errors.New("timeout")}, web: page{status: 200, body: "openlog-scan=" + token}, want: ProofHTTP},
		{name: "nowhere", err: ErrNoProof},
		{name: "another token", dns: fakeDNS{txt: map[string][]string{name: {"openlog-scan=" + strings.Repeat("0", 40)}}}, err: ErrNoProof},
		{name: "the token without its prefix", dns: fakeDNS{txt: map[string][]string{name: {token}}}, err: ErrNoProof},
		{name: "a record of single sign-on", dns: fakeDNS{txt: map[string][]string{"_openlog-verification.example.com.": {"openlog-scan=" + token}}}, err: ErrNoProof},
		{name: "somewhere in a page", web: page{status: 200, body: "<html>openlog-scan=" + token + "</html>"}, err: ErrNoProof},
		{name: "an error page that repeats it", web: page{status: 404, body: "openlog-scan=" + token}, err: ErrNoProof},
		{name: "a redirect", web: page{status: 302, header: "https://elsewhere.example/", body: "openlog-scan=" + token}, err: ErrNoProof},
		{name: "dns is down", dns: fakeDNS{err: errors.New("timeout")}, err: errors.New("cannot look up")},
	} {
		p := NewProver(c.dns)
		p.client.Transport = c.web
		got, err := p.Prove(t.Context(), "example.com", token)
		if got != c.want || (err == nil) != (c.err == nil) || errors.Is(err, ErrNoProof) != errors.Is(c.err, ErrNoProof) {
			t.Errorf("%s: %q %v", c.name, got, err)
		}
	}
	if _, err := NewProver(fakeDNS{txt: map[string][]string{name: {"openlog-scan="}}}).Prove(t.Context(), "example.com", ""); err == nil {
		t.Error("an empty token proved something")
	}
}

// The proof page is fetched by the server, so its address is the administrator's way into the server's network.
func TestProofConnectsToPublicAddressesOnly(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits++; _, _ = w.Write([]byte("openlog-scan=" + token)) }))
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":"):]
	for _, url := range []string{srv.URL, "http://rebound.example.com" + port, "http://[::ffff:127.0.0.1]" + port} {
		res, err := (&http.Client{Transport: PublicTransport(fakeDNS{ip: map[string][]string{"rebound.example.com.": {"127.0.0.1"}}})}).Get(url)
		if err == nil {
			res.Body.Close()
		}
		if !errors.Is(err, ErrAddress) || hits != 0 {
			t.Fatalf("%s: %v, %d requests", url, err, hits)
		}
	}
}

func TestResolvePublic(t *testing.T) {
	for addrs, ok := range map[string]bool{"8.8.8.8": true, "8.8.8.8,2606:4700::1111": true, "8.8.8.8,10.0.0.1": false, "127.0.0.1": false, "::ffff:169.254.169.254": false, "": false} {
		f := fakeDNS{ip: map[string][]string{}}
		if addrs != "" {
			f.ip["example.com."] = strings.Split(addrs, ",")
		}
		if _, err := NewProver(f).Resolve(t.Context(), "example.com"); (err == nil) != ok {
			t.Errorf("%q: %v", addrs, err)
		}
	}
}
