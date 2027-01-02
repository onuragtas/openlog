package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const siteName = "shop.example-target.com"

type handler = func(w http.ResponseWriter, r *http.Request)

// site is a web site on the loopback interface; nil = nothing listens there.
func site(t *testing.T, secure, plain handler, oldest uint16) func(ctx context.Context, address string) (net.Conn, error) {
	t.Helper()
	at := map[string]string{}
	if secure != nil {
		s := httptest.NewUnstartedServer(http.HandlerFunc(secure))
		s.Config.ErrorLog = quietHTTP
		s.TLS = &tls.Config{MinVersion: oldest} //nolint:gosec // what is tested
		s.StartTLS()
		t.Cleanup(s.Close)
		at[siteName+":443"] = s.Listener.Addr().String()
	}
	if plain != nil {
		s := httptest.NewServer(http.HandlerFunc(plain))
		t.Cleanup(s.Close)
		at[siteName+":80"] = s.Listener.Addr().String()
	}
	return func(ctx context.Context, address string) (net.Conn, error) {
		if to := at[address]; to != "" {
			return (&net.Dialer{}).DialContext(ctx, "tcp", to)
		}
		if strings.HasPrefix(address, siteName+":") {
			return nil, errors.New("connection refused")
		}
		return nil, errRefused
	}
}

func set(h http.Header, list ...string) {
	for i := 0; i < len(list); i += 2 {
		h.Add(list[i], list[i+1])
	}
}

// careful is a site with nothing to report.
func careful(w http.ResponseWriter, _ *http.Request) {
	set(w.Header(), "Content-Type", "text/html; charset=utf-8", "Strict-Transport-Security", "max-age=31536000; includeSubDomains", "Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'",
		"X-Content-Type-Options", "nosniff", "Set-Cookie", "session=x; Secure; HttpOnly; SameSite=Lax")
}

func toHTTPS(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "https://"+siteName+r.URL.Path, http.StatusMovedPermanently)
}

// with is the careful site with other headers; "" takes one away.
func with(status int, list ...string) handler {
	return func(w http.ResponseWriter, r *http.Request) {
		careful(w, r)
		for i := 0; i < len(list); i += 2 {
			w.Header().Del(list[i])
		}
		for i := 0; i < len(list); i += 2 {
			if list[i+1] != "" {
				w.Header().Add(list[i], list[i+1])
			}
		}
		w.WriteHeader(status)
	}
}

func reflects(cookie string) handler {
	return func(w http.ResponseWriter, r *http.Request) {
		careful(w, r)
		if o := r.Header.Get("Origin"); o != "" {
			set(w.Header(), "Access-Control-Allow-Origin", o, "Access-Control-Allow-Credentials", "true")
		}
		w.Header().Set("Set-Cookie", cookie)
	}
}

func text(status int, body string) handler {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestWebsite(t *testing.T) {
	const all = "web.cors-any-origin web.headers web.no-https-redirect web.old-tls web.session-cookie"
	strict := "session=x; Secure; HttpOnly"
	for _, c := range []struct {
		name          string
		secure, plain handler
		oldest        uint16
		want          string // rule:severity:item, sorted
		unjudged      string
		problem       bool
	}{
		{name: "careful", secure: careful, plain: toHTTPS},
		{name: "nothing on port 80", secure: careful},
		{name: "port 80 refuses", secure: careful, plain: text(403, "no")},
		{name: "port 80 is broken", secure: careful, plain: text(503, "no"), unjudged: "web.no-https-redirect"},
		{name: "port 80 serves pages", secure: careful, plain: text(200, "hello"), want: "web.no-https-redirect:medium:HTTP"},
		{name: "port 80 redirects to itself", secure: careful, plain: func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.Redirect(w, r, "/home", http.StatusFound)
			}
		}, want: "web.no-https-redirect:medium:HTTP"},
		{name: "port 80 redirects to itself and then to HTTPS", secure: careful, plain: func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.Redirect(w, r, "/home", http.StatusFound)
				return
			}
			toHTTPS(w, r)
		}},
		{name: "port 80 redirects elsewhere", secure: careful, plain: func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://www."+siteName+"/", http.StatusFound)
		}, unjudged: "web.no-https-redirect"},
		{name: "TLS 1.0", secure: careful, oldest: tls.VersionTLS10, want: "web.old-tls:medium:TLS"},
		{name: "TLS 1.3 only", secure: careful, oldest: tls.VersionTLS13},
		{name: "any origin", secure: reflects(strict), want: "web.cors-any-origin:medium:CORS"},
		{name: "any origin, and a cookie that goes along", secure: reflects(strict + "; SameSite=None"), want: "web.cors-any-origin:high:CORS"},
		{name: "every origin without credentials", secure: with(200, "Access-Control-Allow-Origin", "*", "Access-Control-Allow-Credentials", "true")},
		{name: "one origin", secure: with(200, "Access-Control-Allow-Origin", "https://app.example.com", "Access-Control-Allow-Credentials", "true")},
		{name: "foreign origins are turned away", secure: func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Origin") != "" {
				w.WriteHeader(403)
				return
			}
			careful(w, r)
		}},
		{name: "cookies", secure: func(w http.ResponseWriter, r *http.Request) {
			careful(w, r)
			w.Header().Del("Set-Cookie")
			set(w.Header(), "Set-Cookie", "PHPSESSID=secret1; path=/", "Set-Cookie", "connect.sid=secret2; HttpOnly", "Set-Cookie", "theme=dark", "Set-Cookie", "csrf_token=a; Secure",
				"Set-Cookie", "auth_token=; Max-Age=0", "Set-Cookie", "author=b", "Set-Cookie", "old_session=c; Expires=Thu, 01 Jan 1970 00:00:00 GMT")
		}, want: "web.session-cookie:medium:cookie PHPSESSID web.session-cookie:medium:cookie connect.sid"},
		{name: "no headers", secure: text(200, "<html>"), want: "web.headers:low:headers"},
		{name: "HSTS that is off", secure: with(200, "Strict-Transport-Security", "max-age=0"), want: "web.headers:low:headers"},
		{name: "a policy in the page", secure: func(w http.ResponseWriter, _ *http.Request) {
			set(w.Header(), "Content-Type", "text/html", "Strict-Transport-Security", "max-age=1", "X-Content-Type-Options", "nosniff", "X-Frame-Options", "SAMEORIGIN")
			_, _ = w.Write([]byte(`<html><head><meta http-equiv="Content-Security-Policy" content="default-src 'self'">`))
		}},
		{name: "an API needs HSTS only", secure: func(w http.ResponseWriter, _ *http.Request) {
			set(w.Header(), "Content-Type", "application/json", "Strict-Transport-Security", "max-age=1")
		}},
		{name: "a redirect to a login page", secure: func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			text(200, "<html>")(w, r)
		}, want: "web.headers:low:headers"},
		{name: "a redirect to another host", secure: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Strict-Transport-Security", "max-age=1")
			http.Redirect(w, r, "https://www."+siteName+"/", http.StatusFound)
		}},
		{name: "redirects without an end", secure: func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
		}, unjudged: "web.cors-any-origin web.headers web.session-cookie"},
		{name: "an error page proves no absence", secure: text(403, "blocked"), unjudged: "web.cors-any-origin web.headers web.session-cookie"},
		{name: "but what it shows", secure: with(500, "Set-Cookie", "session=x"), want: "web.session-cookie:medium:cookie session", unjudged: "web.cors-any-origin web.headers web.session-cookie"},
		{name: "HTTP only", plain: text(200, "<html>"), want: "web.headers:low:headers", unjudged: "web.no-https-redirect web.old-tls"},
		{name: "HTTPS is down and HTTP points to it", plain: toHTTPS, unjudged: all},
		{name: "it hangs up", secure: func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }, unjudged: "web.cors-any-origin web.headers web.no-https-redirect web.session-cookie", problem: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			oldest := c.oldest
			if oldest == 0 {
				oldest = tls.VersionTLS12
			}
			p, err := StartProxy(site(t, c.secure, c.plain, oldest))
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			var targets []string
			if c.secure != nil {
				targets = append(targets, "https://"+siteName)
			}
			if c.plain != nil {
				targets = append(targets, "http://"+siteName)
			}
			w := &website{name: siteName, client: p.Client(5 * time.Second), dial: p.connect}
			err = w.check(t.Context(), targets)
			var got []string
			for _, f := range w.list {
				got = append(got, f.RuleID+":"+f.Severity+":"+f.Item)
				if len(f.Evidence) == 0 || f.Title == "" || f.Remediation == "" || strings.Contains(f.Evidence[0].Text+f.Title, "secret") {
					t.Errorf("%+v", f)
				}
			}
			slices.Sort(got)
			slices.Sort(w.notJudged)
			if strings.Join(got, " ") != c.want || strings.Join(w.notJudged, " ") != c.unjudged || (err != nil) != c.problem {
				t.Errorf("%v, not judged %v, %v", got, w.notJudged, err)
			}
			if p.refused.Load() != 0 {
				t.Error("it tried to reach another host")
			}
		})
	}
}

func TestWebsiteNamesWhatIsMissing(t *testing.T) {
	p, err := StartProxy(site(t, with(200, "X-Content-Type-Options", "", "Content-Security-Policy", "default-src 'self'"), nil, tls.VersionTLS12))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	w := &website{name: siteName, client: p.Client(5 * time.Second), dial: p.connect}
	if err := w.check(t.Context(), []string{"https://" + siteName}); err != nil || len(w.list) != 1 {
		t.Fatalf("%+v %v", w.list, err)
	}
	if e := w.list[0].Evidence[0].Text; !strings.Contains(e, "X-Content-Type-Options") || !strings.Contains(e, "framing") || strings.Contains(e, "Transport") || strings.Contains(e, "Content-Security-Policy") {
		t.Error(e)
	}
}

// The whole scan: the site's own findings come with those of Nuclei, and it is asked little.
func TestNucleiScanWithTheWebsite(t *testing.T) {
	const result = `echo '{"template-id":"a","info":{"name":"A","severity":"high"},"matched-at":"https://shop.example-target.com/"}'`
	var asked atomic.Int64
	down := atomic.Bool{}
	secure := func(w http.ResponseWriter, _ *http.Request) {
		if asked.Add(1); down.Load() && asked.Load() > 1 {
			panic(http.ErrAbortHandler)
		}
		_, _ = w.Write([]byte("<html>"))
	}
	scan := func(features ...string) (string, *Job, error) {
		asked.Store(0)
		n, _ := fakeNuclei(t, result)
		n.dial = site(t, secure, nil, tls.VersionTLS12)
		j := &Job{Ref: siteName, Features: features, DeadlineAt: time.Now().Add(time.Minute)}
		list, err := n.Scan(t.Context(), j, func(string, int) {})
		var got []string
		for _, f := range list {
			got = append(got, f.RuleID)
		}
		return strings.Join(got, " "), j, err
	}
	if got, j, err := scan(allFeatures...); got != "web.headers a" || err != nil || len(j.notJudged) != 0 || asked.Load() > 4 {
		t.Errorf("%s %v %v, %d requests", got, j.notJudged, err, asked.Load())
	}
	if got, j, err := scan(); got != "a" || err != nil || len(j.notJudged) != 0 { // an older openlog
		t.Errorf("%s %v %v", got, j.notJudged, err)
	}
	down.Store(true)
	var inc *Incomplete
	if got, j, err := scan(allFeatures...); got != "a" || !errors.As(err, &inc) || !slices.Contains(j.notJudged, ruleHygiene) {
		t.Errorf("%s %v %v", got, j.notJudged, err)
	}
}
