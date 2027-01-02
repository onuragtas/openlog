package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/auth"
)

// The handlers of a sign-in from an app; the flow itself is tested in internal/sso/device_test.go.
func TestSSODeviceEndpoints(t *testing.T) {
	e := newSSOEnv(t)
	var idp *httptest.Server
	idp = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": idp.URL, "authorization_endpoint": idp.URL + "/auth", "token_endpoint": idp.URL + "/token",
			"jwks_uri": idp.URL + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"}})
	}))
	t.Cleanup(idp.Close)
	admin := e.login(t, "admin@example.com")
	if rec := admin.do("PUT", "/api/v1/sso/connection", map[string]any{"protocol": "oidc", "enabled": true, "default_role": "member",
		"oidc": map[string]any{"issuer": idp.URL, "client_id": "openlog"}}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	dom := decode[domainJSON](t, admin.do("POST", "/api/v1/sso/domains", map[string]string{"domain": "example.com"}))
	e.resolver[dom.DNSRecord["name"]] = []string{dom.DNSRecord["value"]}
	if rec := admin.do("POST", "/api/v1/sso/domains/"+dom.ID+"/verify", map[string]string{"method": "dns_txt"}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}

	anon := &client{t: t, h: e.h}
	start := map[string]string{"email": "someone@example.com", "device_name": "Work phone", "code_challenge": strings.Repeat("A", 43), "redirect": "https://evil.example/"}
	rec := anon.do("POST", "/api/v1/auth/sso/device/start", start)
	address, err := url.Parse(decode[map[string]string](t, rec)["url"])
	if rec.Code != 200 || err != nil || address.Host != "openlog.example" || rec.Header().Get("Set-Cookie") != "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = anon.do("GET", address.RequestURI(), nil)
	to, _ := url.Parse(rec.Header().Get("Location"))
	cookies := rec.Result().Cookies()
	if rec.Code != 303 || !strings.HasPrefix(to.String(), idp.URL+"/auth?") || len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("%d %v %v", rec.Code, rec.Header(), cookies)
	}
	page := func(rec *httptest.ResponseRecorder, want string) {
		t.Helper()
		h := rec.Header()
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) || strings.Contains(rec.Body.String(), "evil.example") || h.Get("Location") != "" ||
			h.Get("X-Frame-Options") != "DENY" || h.Get("Referrer-Policy") != "no-referrer" || h.Get("Cache-Control") != "no-store" ||
			!strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") {
			t.Fatalf("want %q: %d %v %s", want, rec.Code, h, rec.Body)
		}
	}
	// The person says no at the identity provider, and the app hears of it.
	req := httptest.NewRequest("GET", "/api/v1/sso/oidc/callback?error=access_denied&state="+url.QueryEscape(to.Query().Get("state")), nil)
	req.AddCookie(cookies[0])
	req.Header.Set("Accept-Language", "tr")
	back := httptest.NewRecorder()
	e.h.ServeHTTP(back, req)
	page(back, `href="openlog://sso?error=idp_error"`)
	page(back, "Uygulamaya dön")
	page(anon.do("GET", address.RequestURI(), nil), `href="openlog://sso?error=expired"`) // the ticket again
	page(anon.do("GET", "/api/v1/sso/device/signed-out?sso_logout=ok", nil), `href="openlog://sso?signed_out=1"`)

	if rec := anon.do("POST", "/api/v1/auth/sso/device", map[string]string{"code": "x", "code_verifier": strings.Repeat("a", 43)}); rec.Code != 401 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	start["email"] = "someone@elsewhere.example"
	if rec := anon.do("POST", "/api/v1/auth/sso/device/start", start); rec.Code != 404 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// Enforcement is for a password on a phone as it is in a browser.
func TestSSOEnforcementOnADevice(t *testing.T) {
	e := newSSOEnv(t)
	ctx := t.Context()
	admin := e.login(t, "admin@example.com")
	if rec := admin.do("PUT", "/api/v1/sso/connection", map[string]any{"protocol": "oidc", "enabled": true, "default_role": "member",
		"oidc": map[string]any{"issuer": "http://127.0.0.1:1", "client_id": "openlog"}}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	dom := decode[domainJSON](t, admin.do("POST", "/api/v1/sso/domains", map[string]string{"domain": "example.com"}))
	e.resolver[dom.DNSRecord["name"]] = []string{dom.DNSRecord["value"]}
	admin.do("POST", "/api/v1/sso/domains/"+dom.ID+"/verify", map[string]string{"method": "dns_txt"})

	device := func(email string) *httptest.ResponseRecorder {
		return (&client{t: t, h: e.h}).do("POST", "/api/v1/auth/device", map[string]string{"email": email, "password": ownerPassword, "device_name": "x"})
	}
	rec := device("member@example.com")
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	before := &client{t: t, h: e.h, bearer: decode[deviceLoginJSON](t, rec).Token}

	store := e.sso.Store()
	c, err := store.GetConnection(ctx, e.org.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	owner, _ := e.users.GetUserByEmail(ctx, "owner@example.com")
	c.Enforce, c.BreakGlassUserIDs = true, []string{owner.ID}
	if err := store.UpdateConnection(ctx, &c); err != nil {
		t.Fatal(err)
	}
	if rec := device("member@example.com"); rec.Code != 403 {
		t.Fatalf("a password where single sign-on is required: %d %s", rec.Code, rec.Body)
	}
	if me := decode[meJSON](t, before.do("GET", "/api/v1/auth/me", nil)); me.Organization != nil {
		t.Fatalf("an older password session still acts in the organization: %+v", me)
	}
	if rec := device("owner@example.com"); rec.Code != 201 {
		t.Fatalf("break-glass owner: %d %s", rec.Code, rec.Body)
	}
}

func TestAcceptInvitationOnADevice(t *testing.T) {
	e := newSSOEnv(t)
	owner := e.login(t, "owner@example.com")
	rec := owner.do("POST", "/api/v1/invitations", map[string]any{"email": "new@elsewhere.example", "role": "member"})
	token, _ := decode[map[string]any](t, rec)["token"].(string)
	if rec.Code != 201 || token == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	anon := &client{t: t, h: e.h}
	body := map[string]string{"token": token, "password": ownerPassword, "name": "New", "device_name": strings.Repeat("x", 101)}
	if rec := anon.do("POST", "/api/v1/invitations/accept", body); rec.Code != 400 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	body["device_name"] = "Work phone"
	rec = anon.do("POST", "/api/v1/invitations/accept", body)
	in := decode[deviceLoginJSON](t, rec)
	if rec.Code != 201 || !strings.HasPrefix(in.Token, auth.PrefixDeviceSession) || rec.Header().Get("Set-Cookie") != "" {
		t.Fatalf("%d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	phone := &client{t: t, h: e.h, bearer: in.Token}
	if me := decode[meJSON](t, phone.do("GET", "/api/v1/auth/me", nil)); me.Organization == nil || me.Organization.ID != e.org.ID || me.Auth != "device" {
		t.Fatalf("%+v", me)
	}
	if rec := anon.do("POST", "/api/v1/invitations/accept", body); rec.Code != 404 {
		t.Fatalf("the invitation worked twice: %d %s", rec.Code, rec.Body)
	}
}
