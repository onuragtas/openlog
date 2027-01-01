package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// fakeDNS answers names with addresses.
type fakeDNS map[string]string

func notFound(name string) error {
	return &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (f fakeDNS) LookupTXT(context.Context, string) ([]string, error) {
	return nil, errors.New("unused")
}
func (f fakeDNS) LookupNetIP(_ context.Context, _, name string) ([]netip.Addr, error) {
	if v, ok := f[strings.TrimSuffix(name, ".")]; ok {
		return []netip.Addr{netip.MustParseAddr(v)}, nil
	}
	return nil, errors.New("no such host")
}

func through(p *Proxy) *http.Client {
	u, _ := url.Parse(p.URL())
	return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(u), TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} //nolint:gosec // a test
}

func TestTheProxyReachesTheTargetAndNothingElse(t *testing.T) {
	var bystander int
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { bystander++ }))
	defer other.Close()
	answer := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/away" {
			http.Redirect(w, r, other.URL, http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, "host "+r.Host)
	})
	plain, secure := httptest.NewServer(answer), httptest.NewTLSServer(answer)
	defer plain.Close()
	defer secure.Close()
	port := func(u string) string { return u[strings.LastIndex(u, ":"):] }

	p, err := StartProxy(PinnedDial("shop.example.com", []netip.Addr{netip.MustParseAddr("127.0.0.1")}))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c := through(p)
	for _, u := range []string{"http://shop.example.com" + port(plain.URL), "https://shop.example.com" + port(secure.URL), "http://SHOP.example.com." + port(plain.URL)} {
		res, err := c.Get(u)
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if !strings.HasPrefix(strings.ToLower(string(b)), "host shop.example.com") {
			t.Errorf("%s: %q", u, b)
		}
	}
	for _, u := range []string{other.URL, "http://localhost" + port(other.URL), "http://example.com/", "http://x.shop.example.com/", "http://shop.example.com.evil.com/", "http://169.254.169.254/latest/meta-data/",
		"http://shop.example.com" + port(plain.URL) + "/away"} {
		res, err := c.Get(u)
		if err == nil {
			res.Body.Close()
			if res.StatusCode != http.StatusForbidden {
				t.Errorf("%s: %d", u, res.StatusCode)
			}
		}
	}
	for _, u := range []string{"https://127.0.0.1" + port(other.URL), "https://evil.example.com/"} {
		if res, err := c.Get(u); err == nil {
			res.Body.Close()
			t.Errorf("%s was reached", u)
		}
	}
	if bystander != 0 {
		t.Fatalf("another server got %d requests", bystander)
	}
	if got := p.Unreachable(); got != "" {
		t.Error(got)
	}
	plain.Close()
	c2 := through(p)
	for range 30 {
		if res, err := c2.Get("http://shop.example.com" + port(plain.URL)); err == nil {
			if res.StatusCode != http.StatusBadGateway {
				t.Fatal(res.StatusCode)
			}
			res.Body.Close()
		}
	}
	if p.Unreachable() == "" {
		t.Error("a target that went away is not noticed")
	}
}

func TestTheRegistryRule(t *testing.T) {
	dial := RegistryDial("registry.internal:5000", fakeDNS{"registry.internal": "10.255.255.1", "cdn.example.com": "10.0.0.1", "rebound.example.com": "127.0.0.1", "meta.example.com": "169.254.169.254"})
	for _, a := range []string{"cdn.example.com:443", "rebound.example.com:443", "meta.example.com:80", "10.0.0.1:443", "127.0.0.1:5000", "[::1]:443", "169.254.169.254:80"} {
		if c, err := dial(t.Context(), a); !errors.Is(err, scantarget.ErrAddress) {
			t.Errorf("%s: %v %v", a, c, err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := dial(ctx, "registry.internal:5000"); err == nil || errors.Is(err, scantarget.ErrAddress) { // allowed, and nobody there
		t.Errorf("the registry itself: %v", err)
	}
	if _, err := RegistryDial("registry.example.com", fakeDNS{"registry.example.com": "169.254.169.254"})(t.Context(), "registry.example.com:443"); !errors.Is(err, scantarget.ErrAddress) {
		t.Errorf("a registry on a metadata address: %v", err)
	}
}

func TestClosingTheProxyEndsItsTunnels(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	p, err := StartProxy(PinnedDial("a.example.com", []netip.Addr{netip.MustParseAddr("127.0.0.1")}))
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", strings.TrimPrefix(p.URL(), "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	_, _ = io.WriteString(c, "CONNECT a.example.com:"+port+" HTTP/1.1\r\nHost: a.example.com:"+port+"\r\n\r\n")
	buf := make([]byte, 100)
	if n, err := c.Read(buf); err != nil || !strings.Contains(string(buf[:n]), " 200 ") || !strings.Contains(string(buf[:n]), "\r\nContent-Length: 0\r\n") {
		t.Fatalf("%q %v", buf[:n], err)
	}
	p.Close()
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Read(buf); err == nil || errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "timeout") {
		t.Fatalf("the tunnel is still open: %v", err)
	}
}
