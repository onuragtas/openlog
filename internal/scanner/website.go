package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

// What openlog checks of a web site itself, before Nuclei runs its templates (docs/contracts/scanner.md §4.3, D-194). At most five requests and one TLS
// handshake. The start page only: no path is guessed, one redirect inside the same host is followed, and nothing is sent that a visitor's browser would not send.

const (
	ruleCORS    = "web.cors-any-origin"
	ruleCookie  = "web.session-cookie"
	rulePlain   = "web.no-https-redirect"
	ruleOldTLS  = "web.old-tls"
	ruleHygiene = "web.headers"

	// foreignOrigin cannot exist (RFC 2606), so no site trusts it on purpose.
	foreignOrigin = "https://openlog-scanner.invalid"
	maxPage       = 256 << 10
	maxCookies    = 10
)

type website struct {
	name   string
	client *http.Client
	dial   func(ctx context.Context, address string) (net.Conn, error)

	list      []security.ResultsFinding
	notJudged []string
}

// webPage is one answer.
type webPage struct {
	at     *url.URL
	status int
	header http.Header
	body   string
	next   *url.URL // where it redirects to; nil = nowhere
}

func (w *website) add(rule, severity, title, item, description, fix string, evidence ...string) {
	f := security.ResultsFinding{RuleID: rule, Severity: severity, Title: title, Item: item, Description: description, Remediation: fix}
	for _, e := range evidence {
		f.Evidence = append(f.Evidence, security.ResultsEvidence{Text: e})
	}
	w.list = append(w.list, f)
}

// unjudged keeps the findings of rules that this scan could not look at.
func (w *website) unjudged(rules ...string) {
	for _, r := range rules {
		if !slices.Contains(w.notJudged, r) {
			w.notJudged = append(w.notJudged, r)
		}
	}
}

// check looks at the site. targets are the addresses that answered a moment ago. An error means that the site stopped answering.
func (w *website) check(ctx context.Context, targets []string) error {
	secure, plain := slices.Contains(targets, "https://"+w.name), slices.Contains(targets, "http://"+w.name)
	w.oldTLS(ctx, secure)
	start := "https://"
	if !secure {
		start = "http://"
		w.unjudged(rulePlain)
	}
	hops, err := w.open(ctx, start+w.name+"/")
	if err != nil {
		w.unjudged(ruleCORS, ruleCookie, rulePlain, ruleHygiene)
		return fmt.Errorf("%s stopped answering: %w", start+w.name, err)
	}
	last := hops[len(hops)-1]
	// An error page, or one that was not followed to its end, can show a problem but not that there is none.
	hidden := last.status >= 400 || (last.next != nil && strings.EqualFold(last.next.Hostname(), w.name))
	w.cookies(hops, hidden)
	w.headers(last, hidden)
	if secure && plain {
		w.plain(ctx)
	}
	return w.cors(ctx, hops, hidden)
}

// open reads a page and follows one redirect, if that stays on the same host and scheme.
func (w *website) open(ctx context.Context, u string) ([]*webPage, error) {
	first, err := w.get(ctx, u, "")
	if err != nil {
		return nil, err
	}
	hops := []*webPage{first}
	if n := first.next; n != nil && n.Scheme == first.at.Scheme && strings.EqualFold(n.Host, first.at.Host) && n.String() != first.at.String() {
		second, err := w.get(ctx, n.String(), "")
		if err != nil {
			return nil, err
		}
		hops = append(hops, second)
	}
	return hops, nil
}

func (w *website) get(ctx context.Context, u, origin string) (*webPage, error) {
	req, err := newGet(ctx, u)
	if err != nil {
		return nil, err
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := w.client.Do(req)
	if err != nil {
		if res, err = w.client.Do(req); err != nil { // a GET without a body can be sent again
			return nil, err
		}
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, maxPage)) // the headers are there, and most of this is about them
	p := &webPage{at: req.URL, status: res.StatusCode, header: res.Header, body: string(body)}
	if loc := res.Header.Get("Location"); loc != "" && res.StatusCode/100 == 3 {
		if n, err := req.URL.Parse(loc); err == nil && (n.Scheme == "http" || n.Scheme == "https") {
			n.Fragment = ""
			p.next = n
		}
	}
	return p, nil
}

var (
	sessionCookie = regexp.MustCompile(`(?i)sess|(^|[._-])sid($|[._-])|auth([^o]|$)|token|jwt|remember`)
	// A page's own script has to read these.
	readableCookie = regexp.MustCompile(`(?i)csrf|xsrf`)
)

// sessionCookies returns the cookies of an answer that look like a login. One that is being deleted does not count.
func (p *webPage) sessionCookies() []*http.Cookie {
	var out []*http.Cookie
	for _, c := range (&http.Response{Header: p.header}).Cookies() {
		gone := c.Value == "" || c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(time.Now()))
		if !gone && sessionCookie.MatchString(c.Name) && !readableCookie.MatchString(c.Name) {
			out = append(out, c)
		}
	}
	return out
}

func (w *website) cookies(hops []*webPage, hidden bool) {
	if hidden {
		w.unjudged(ruleCookie)
	}
	seen := map[string]bool{}
	for _, p := range hops {
		for _, c := range p.sessionCookies() {
			var missing []string
			if !c.Secure && p.at.Scheme == "https" {
				missing = append(missing, "Secure")
			}
			if !c.HttpOnly {
				missing = append(missing, "HttpOnly")
			}
			if len(missing) == 0 || seen[c.Name] || len(seen) == maxCookies {
				continue
			}
			seen[c.Name] = true
			name, without := security.Clean(c.Name, 100), strings.Join(missing, " and ")
			// The value is a credential and is in no text.
			w.add(ruleCookie, security.SeverityMedium, fmt.Sprintf("The cookie %s of %s is sent without %s", name, w.name, without), "cookie "+name,
				"Without Secure the browser also sends the cookie over unencrypted HTTP. Without HttpOnly every script in the page can read it, one that an attacker slipped in included. By its name the cookie belongs to a login.",
				"Set Secure, HttpOnly and SameSite on it.", p.at.String()+" sets "+name+" without "+without)
		}
	}
}

// cors asks for the page as a script of another site would.
func (w *website) cors(ctx context.Context, hops []*webPage, hidden bool) error {
	last := hops[len(hops)-1]
	p, err := w.get(ctx, last.at.String(), foreignOrigin)
	if err != nil {
		w.unjudged(ruleCORS)
		return fmt.Errorf("%s stopped answering: %w", w.name, err)
	}
	if p.header.Get("Access-Control-Allow-Origin") != foreignOrigin || !strings.EqualFold(strings.TrimSpace(p.header.Get("Access-Control-Allow-Credentials")), "true") {
		// With a good page before it, a refusal of the foreign origin is an answer.
		if hidden || p.status >= 500 || p.status == http.StatusTooManyRequests {
			w.unjudged(ruleCORS)
		}
		return nil
	}
	severity, more := security.SeverityMedium, "Browsers send cookies along only when those allow it with SameSite=None, and none of that kind was seen on the start page."
	for _, h := range append(slices.Clone(hops), p) {
		if slices.ContainsFunc(h.sessionCookies(), func(c *http.Cookie) bool { return c.SameSite == http.SameSiteNoneMode }) {
			severity, more = security.SeverityHigh, "Its session cookie has SameSite=None, so browsers send it along."
		}
	}
	w.add(ruleCORS, severity, w.name+" lets every web site read its answers with the visitor's login", "CORS",
		"The site repeats whatever origin asks in Access-Control-Allow-Origin and allows credentials. A page of anybody can then read what the site shows a visitor who is logged in. "+more,
		"Compare the origin with a fixed list, and send Access-Control-Allow-Credentials only to those on it.",
		fmt.Sprintf("GET %s with Origin: %s is answered with Access-Control-Allow-Origin: %s and Access-Control-Allow-Credentials: true", p.at, foreignOrigin, foreignOrigin))
	return nil
}

// plain looks at what the site answers without encryption, when it has HTTPS too.
func (w *website) plain(ctx context.Context) {
	hops, err := w.open(ctx, "http://"+w.name+"/")
	if err != nil {
		w.unjudged(rulePlain)
		return
	}
	last := hops[len(hops)-1]
	switch {
	case last.next != nil && last.next.Scheme == "https":
	case last.status/100 == 2:
		w.add(rulePlain, security.SeverityMedium, w.name+" answers over HTTP without a redirect to HTTPS", "HTTP",
			"The site has HTTPS, but shows its pages without encryption too. Whoever is on the way, for example in the same Wi-Fi, can read and change them.",
			"Answer every request on port 80 with a redirect to https://, and send Strict-Transport-Security over HTTPS.", fmt.Sprintf("GET %s is answered with %d", last.at, last.status))
	case last.status >= 400 && last.status < 500 && last.status != http.StatusTooManyRequests: // it shows nothing there
	default:
		w.unjudged(rulePlain)
	}
}

// oldTLS offers nothing newer than TLS 1.1.
func (w *website) oldTLS(ctx context.Context, secure bool) {
	c, err := w.dial(ctx, net.JoinHostPort(w.name, "443"))
	if err != nil {
		w.unjudged(ruleOldTLS)
		return
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(15 * time.Second))
	var suites []uint16
	for _, s := range append(tls.CipherSuites(), tls.InsecureCipherSuites()...) {
		suites = append(suites, s.ID)
	}
	t := tls.Client(c, &tls.Config{ServerName: w.name, InsecureSkipVerify: true, MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS11, CipherSuites: suites}) //nolint:gosec // whether the server takes it is the question
	if err := t.HandshakeContext(ctx); err != nil {
		var ne net.Error
		if !secure || ctx.Err() != nil || (errors.As(err, &ne) && ne.Timeout()) {
			w.unjudged(ruleOldTLS)
		}
		return // refused, as it should be
	}
	version := tls.VersionName(t.ConnectionState().Version)
	w.add(ruleOldTLS, security.SeverityMedium, w.name+" accepts connections with "+version, "TLS",
		"TLS 1.0 and 1.1 are obsolete (RFC 8996) and rest on broken hash functions. No browser of today needs them.",
		"Allow TLS 1.2 and 1.3 only, in the web server or at the CDN in front of it.", "a handshake that offered TLS 1.0 and 1.1 ended with "+version)
}

var metaPolicy = regexp.MustCompile(`(?is)<meta[^>]+http-equiv\s*=\s*["']?content-security-policy["'\s>]`)

// headers looks for what makes attacks on visitors harder. All of it is one finding: each alone says little.
func (w *website) headers(p *webPage, hidden bool) {
	if hidden {
		w.unjudged(ruleHygiene)
		return
	}
	var missing []string
	if p.at.Scheme == "https" && !keepsHTTPS(p.header.Get("Strict-Transport-Security")) {
		missing = append(missing, "Strict-Transport-Security")
	}
	if kind := strings.ToLower(p.header.Get("Content-Type")); p.status/100 == 2 && (strings.Contains(kind, "text/html") || strings.Contains(kind, "application/xhtml")) {
		policy := strings.ToLower(strings.Join(p.header.Values("Content-Security-Policy"), ","))
		if policy == "" && !metaPolicy.MatchString(p.body) {
			missing = append(missing, "Content-Security-Policy")
		}
		if !strings.Contains(strings.ToLower(p.header.Get("X-Content-Type-Options")), "nosniff") {
			missing = append(missing, "X-Content-Type-Options")
		}
		frame := strings.ToLower(p.header.Get("X-Frame-Options"))
		if !strings.Contains(policy, "frame-ancestors") && !strings.Contains(frame, "deny") && !strings.Contains(frame, "sameorigin") { // in a meta element frame-ancestors has no effect
			missing = append(missing, "protection against framing (frame-ancestors or X-Frame-Options)")
		}
	}
	if len(missing) == 0 {
		return
	}
	w.add(ruleHygiene, security.SeverityLow, w.name+" does not send headers that protect its visitors", "headers",
		"These headers are a second line of defense: they keep browsers on HTTPS, limit which scripts run, keep files from being taken for scripts, and keep the page out of frames of other sites. Missing: "+strings.Join(missing, ", ")+".",
		"Add them in the web server or the CDN. Try a Content-Security-Policy with Content-Security-Policy-Report-Only first, because it can break pages.",
		fmt.Sprintf("GET %s is answered without %s", p.at, strings.Join(missing, ", ")))
}

// keepsHTTPS reports whether an HSTS header has an effect; max-age=0 switches it off.
func keepsHTTPS(v string) bool {
	for _, d := range strings.Split(v, ";") {
		if k, age, ok := strings.Cut(d, "="); ok && strings.EqualFold(strings.TrimSpace(k), "max-age") {
			n, err := strconv.ParseUint(strings.Trim(strings.TrimSpace(age), `"`), 10, 63)
			return err == nil && n > 0
		}
	}
	return false
}
