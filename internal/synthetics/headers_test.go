package synthetics

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/alert/secrets"
)

func TestSecretHeader(t *testing.T) {
	for name, want := range map[string]bool{"Authorization": true, "cookie": true, "X-Api-Key": true, "Proxy-Authorization": true, "X-Anything-Else": true,
		"Accept": false, "content-TYPE": false, "User-Agent": false} {
		if SecretHeader(name) != want {
			t.Errorf("%s: %v", name, !want)
		}
	}
}

func TestMergeHeaders(t *testing.T) {
	const at = "https://shop.example.com/health"
	old := map[string]string{"Authorization": "old", "X-Key": "k"}
	list := func(s ...string) *[]string { return &s }
	for name, tc := range map[string]struct {
		headers map[string]string
		keep    *[]string
		url     string
		want    map[string]string
		err     string
	}{
		"omitted keeps":                  {nil, nil, at, old, ""},
		"another path keeps":             {nil, nil, "https://shop.example.com/v2?x=1", old, ""},
		"the default port is the same":   {nil, nil, "https://SHOP.example.com:443/", old, ""},
		"empty keeps":                    {map[string]string{"authorization": ""}, nil, at, old, ""},
		"a value replaces":               {map[string]string{"authorization": "new"}, nil, at, map[string]string{"authorization": "new", "X-Key": "k"}, ""},
		"listed are kept":                {nil, list("x-key"), at, map[string]string{"X-Key": "k"}, ""},
		"an empty list drops":            {map[string]string{"Accept": "a"}, list(), at, map[string]string{"Accept": "a"}, ""},
		"unknown name":                   {nil, list("X-Other"), at, nil, "X-Other has no stored value"},
		"another host":                   {nil, nil, "https://evil.example.net/health", nil, "Authorization, X-Key again"},
		"another host, one left":         {map[string]string{"Authorization": "new"}, nil, "https://evil.example.net/", nil, "X-Key again"},
		"another host, both entered":     {map[string]string{"Authorization": "new", "x-key": "n"}, nil, "https://evil.example.net/", map[string]string{"Authorization": "new", "x-key": "n"}, ""},
		"another host, dropped":          {nil, list(), "https://evil.example.net/", map[string]string{}, ""},
		"another port":                   {nil, nil, "https://shop.example.com:8443/health", nil, "again"},
		"a subdomain":                    {nil, nil, "https://a.shop.example.com/health", nil, "again"},
		"without TLS":                    {nil, nil, "http://shop.example.com/health", nil, "again"},
		"listed does not help elsewhere": {nil, list("Authorization"), "https://evil.example.net/", nil, "again"},
	} {
		in := Input{Name: "x", URL: tc.url, Headers: maps.Clone(tc.headers), SecretHeaders: tc.keep}
		if err := in.Validate(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		err := MergeHeaders(&in, old, at)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err != nil || !maps.Equal(in.Headers, tc.want) {
			t.Errorf("%s: %v %v, want %v", name, err, in.Headers, tc.want)
		}
	}
	tcp := Input{Name: "x", Type: TypeTCP, Target: "evil.example.net:80"}
	if err := MergeHeaders(&tcp, old, at); err != nil || len(tcp.Headers) != 0 {
		t.Errorf("another type keeps the headers: %v %v", err, tcp.Headers)
	}
	up := Input{Name: "x", Type: TypeHTTP, URL: "https://shop.example.com/"}
	if err := MergeHeaders(&up, old, "http://shop.example.com/"); err != nil {
		t.Errorf("the step to https: %v", err)
	}
}

func TestSealedHeadersOpenOnlyForTheirHost(t *testing.T) {
	kr, err := secrets.NewKeyring("MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=", "")
	if err != nil {
		t.Fatal(err)
	}
	h := map[string]string{"Authorization": "hunter2", "Accept": "x"}
	s, err := sealHeaders(kr, "org", "id", "https://a.example.com/x", h)
	if err != nil || strings.Contains(s.sealed, "hunter2") || len(s.plain) != 1 || s.names[0] != "Authorization" {
		t.Fatalf("%+v %v", s, err)
	}
	if got, err := s.open(kr, "org", "id", "https://a.example.com/other"); err != nil || !maps.Equal(got, h) {
		t.Errorf("%v %v", got, err)
	}
	for _, c := range [][3]string{{"org", "id", "https://b.example.com/x"}, {"org", "id2", "https://a.example.com/x"}, {"org2", "id", "https://a.example.com/x"}} {
		if _, err := s.open(kr, c[0], c[1], c[2]); err == nil {
			t.Errorf("opens for %v", c)
		}
	}
	if _, err := s.open(nil, "org", "id", "https://a.example.com/x"); err == nil {
		t.Error("opens without a key")
	}
	plain, err := sealHeaders(nil, "org", "id", "https://a.example.com/x", h)
	if err != nil || plain.sealed != "" || !maps.Equal(plain.plain, h) || len(plain.secretNames()) != 1 {
		t.Errorf("without a key: %+v %v", plain, err)
	}
}

// A target that redirects elsewhere does not get to pass the credential on.
func TestRedirectDropsSecretHeaders(t *testing.T) {
	var got http.Header
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header.Clone() }))
	defer other.Close()
	var same http.Header
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/away":
			http.Redirect(w, r, other.URL, http.StatusFound)
		case "/here":
			http.Redirect(w, r, "/end", http.StatusFound)
		default:
			same = r.Header.Clone()
		}
	}))
	defer first.Close()
	c := NewChecker(CheckerOptions{AllowPrivateNetworks: true, MaxRedirects: 3, MaxResponseBytes: 1000})
	run := func(path string) {
		t.Helper()
		in := Input{Name: "x", URL: first.URL + path, Headers: map[string]string{"Authorization": "a", "X-Key": "b", "Accept-Language": "tr"}}
		if err := in.Validate(); err != nil {
			t.Fatal(err)
		}
		if r := c.Run(context.Background(), Due{Check: Check{Input: in}}); !r.Success {
			t.Fatalf("%s: %+v", path, r)
		}
	}
	run("/away")
	if got.Get("Authorization") != "" || got.Get("X-Key") != "" || got.Get("Accept-Language") != "tr" {
		t.Errorf("the other server got %v", got)
	}
	run("/here")
	if same.Get("Authorization") != "a" || same.Get("X-Key") != "b" {
		t.Errorf("the same server got %v", same)
	}
}

func TestRunFailsWhenItsHeadersCannotBeRead(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	in := Input{Name: "x", URL: srv.URL}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	r := NewChecker(CheckerOptions{AllowPrivateNetworks: true}).Run(context.Background(), Due{Check: Check{Input: in, HeadersErr: errSecretHeaders}})
	if r.Success || hit || !strings.Contains(r.Error, "OPENLOG_SECRETS_KEY") {
		t.Errorf("%+v, sent %v", r, hit)
	}
}
