package sso_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/sso"
)

// newVerifier is what the app does: a secret it keeps and the hash it sends.
func newVerifier() (verifier, challenge string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

func queryOf(t *testing.T, raw, key string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query().Get(key)
}

// deviceBrowser is the browser's part through OIDC: it opens the address the app got and comes back from the identity provider.
func deviceBrowser(t *testing.T, env *testEnv, idp *fakeIdP, address string) sso.Outcome {
	t.Helper()
	st, page := env.sso.BeginDevice(t.Context(), queryOf(t, address, "ticket"), testMeta())
	if page != nil {
		return sso.Outcome{Device: page}
	}
	cookie := env.sso.BindingCookie(st)
	return env.sso.OIDCCallback(t.Context(), idp.authorize(t, st.URL), func(name string) string {
		if name == cookie.Name {
			return cookie.Value
		}
		return ""
	}, testMeta())
}

// deviceCode runs a sign-in up to the page and returns the code in its link.
func deviceCode(t *testing.T, env *testEnv, idp *fakeIdP, challenge string) string {
	t.Helper()
	st, err := env.sso.StartDeviceLogin(t.Context(), "alice@example.com", challenge, "Work phone", testMeta())
	if err != nil {
		t.Fatal(err)
	}
	out := deviceBrowser(t, env, idp, st.URL)
	if out.Device == nil || out.Device.Error != "" {
		t.Fatalf("outcome = %+v %+v", out, out.Device)
	}
	return queryOf(t, out.Device.Link, "code")
}

func devicePrincipal(env *testEnv, token string) (*auth.Principal, error) {
	r := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	return env.auth.Authenticate(r)
}

func newDeviceEnv(t *testing.T) (*testEnv, *fakeIdP, sso.Connection) {
	idp := newFakeIdP(t)
	env := newTestEnv(t)
	c := env.oidcConnection(t, idp.srv.URL)
	env.verifyDomain(t, "example.com")
	return env, idp, c
}

func TestDeviceSignIn(t *testing.T) {
	env, idp, c := newDeviceEnv(t)
	ctx := t.Context()
	verifier, challenge := newVerifier()
	st, err := env.sso.StartDeviceLogin(ctx, "alice@example.com", challenge, " Work phone ", testMeta())
	if err != nil || !strings.HasPrefix(st.URL, "https://openlog.example/api/v1/sso/device/begin?ticket=") {
		t.Fatalf("%+v %v", st, err)
	}
	if strings.Contains(st.URL, "alice") || strings.Contains(st.URL, challenge) {
		t.Fatalf("the address tells who signs in: %s", st.URL)
	}
	out := deviceBrowser(t, env, idp, st.URL)
	p := out.Device
	if p == nil || out.Session != nil || out.Redirect != "" || p.DeviceName != "Work phone" || p.Email != "alice@example.com" || p.Organization != "Acme" {
		t.Fatalf("%+v %+v", out, p)
	}
	if !strings.HasPrefix(p.Link, sso.AppRedirect+"?code=") || p.Cancel != sso.AppRedirect+"?error=cancelled" || strings.Contains(p.Link, auth.PrefixDeviceSession) {
		t.Fatalf("%+v", p)
	}
	alice, err := env.users.GetUserByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if ss, _ := env.users.ListSessions(ctx, alice.ID, time.Now()); len(ss) != 0 {
		t.Fatalf("a session before the app has shown its secret: %+v", ss)
	}
	code := queryOf(t, p.Link, "code")
	res, err := env.sso.ExchangeDeviceCode(ctx, code, verifier, testMeta())
	if err != nil {
		t.Fatal(err)
	}
	s := res.Session
	if !strings.HasPrefix(res.Token, auth.PrefixDeviceSession) || s.Kind != auth.SessionDevice || s.DeviceName != "Work phone" || s.OrgID != env.org.ID ||
		s.ConnectionID != c.ID || s.AuthMethod != auth.MethodOIDC {
		t.Fatalf("%+v", res)
	}
	dp, err := devicePrincipal(env, res.Token)
	if err != nil || dp.Kind != auth.KindDevice || dp.OrgID != env.org.ID {
		t.Fatalf("%+v %v", dp, err)
	}
	// The session of the identity provider is known, so its logout reaches the phone.
	link, err := env.store.GetSSOSession(ctx, s.ID)
	if err != nil || link.Subject != "user-1" || len(link.IDTokenEnc) == 0 {
		t.Fatalf("%+v %v", link, err)
	}
	// It has no password to prove itself with, so nothing sensitive can be done from it.
	if _, err := env.auth.Elevate(ctx, dp, "x", "", testMeta()); !errors.Is(err, auth.ErrFailedPrecondition) {
		t.Fatal(err)
	}

	// Replay: the code, the ticket and the state of the identity provider work once.
	if _, err := env.sso.ExchangeDeviceCode(ctx, code, verifier, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("the code worked twice: %v", err)
	}
	if out := deviceBrowser(t, env, idp, st.URL); out.Device == nil || out.Device.Error != sso.ErrCodeExpired {
		t.Fatalf("the ticket worked twice: %+v", out.Device)
	}
}

// Another app reads the redirect: it registered the same scheme. It has the code and not the secret.
func TestStolenDeviceRedirect(t *testing.T) {
	env, idp, _ := newDeviceEnv(t)
	verifier, challenge := newVerifier()
	other, _ := newVerifier()
	for name, try := range map[string]string{"another secret": other, "the challenge itself": challenge, "nothing": "", "too short": verifier[:42]} {
		code := deviceCode(t, env, idp, challenge)
		if _, err := env.sso.ExchangeDeviceCode(t.Context(), code, try, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("%s: %v", name, err)
		}
		// One guess is all there is, for the thief and for anybody else.
		if _, err := env.sso.ExchangeDeviceCode(t.Context(), code, verifier, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("%s: the code outlived a wrong secret: %v", name, err)
		}
	}
	// A code of somebody else's sign-in does not sign this app in (login CSRF).
	_, theirs := newVerifier()
	if _, err := env.sso.ExchangeDeviceCode(t.Context(), deviceCode(t, env, idp, theirs), verifier, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatal(err)
	}
	// All at once: one wins.
	code := deviceCode(t, env, idp, challenge)
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for range 8 {
		wg.Go(func() {
			if _, err := env.sso.ExchangeDeviceCode(context.Background(), code, verifier, testMeta()); err == nil {
				mu.Lock()
				won++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if won != 1 {
		t.Fatalf("%d sessions for one code", won)
	}
}

func TestDeviceSignInIsBoundToTheBrowserAndTime(t *testing.T) {
	env, idp, _ := newDeviceEnv(t)
	ctx := t.Context()
	verifier, challenge := newVerifier()
	start := func() sso.DeviceStart {
		t.Helper()
		st, err := env.sso.StartDeviceLogin(ctx, "alice@example.com", challenge, "x", testMeta())
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	// The answer of the identity provider arrives in another browser.
	b, page := env.sso.BeginDevice(ctx, queryOf(t, start().URL, "ticket"), testMeta())
	if page != nil {
		t.Fatal(page)
	}
	out := env.sso.OIDCCallback(ctx, idp.authorize(t, b.URL), func(string) string { return "" }, testMeta())
	if out.Session != nil || out.Device == nil || out.Device.Error != sso.ErrCodeExpired || strings.Contains(out.Device.Link, "code=") {
		t.Fatalf("%+v %+v", out, out.Device)
	}

	now := time.Now()
	at := func(d time.Duration) { env.sso.SetClock(func() time.Time { return now.Add(d) }) }
	defer env.sso.SetClock(time.Now)
	st := start()
	at(3 * time.Minute)
	if out := deviceBrowser(t, env, idp, st.URL); out.Device == nil || out.Device.Error != sso.ErrCodeExpired {
		t.Fatalf("an old ticket: %+v", out.Device)
	}
	at(0)
	code := deviceCode(t, env, idp, challenge)
	at(3 * time.Minute)
	if _, err := env.sso.ExchangeDeviceCode(ctx, code, verifier, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("an old code: %v", err)
	}
}

// What changed between the identity provider's answer and the exchange counts.
func TestDeviceExchangeLooksAgain(t *testing.T) {
	env, idp, c := newDeviceEnv(t)
	ctx := t.Context()
	verifier, challenge := newVerifier()
	refused := func(what string, code string) {
		t.Helper()
		if _, err := env.sso.ExchangeDeviceCode(ctx, code, verifier, testMeta()); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	code := deviceCode(t, env, idp, challenge)
	alice, _ := env.users.GetUserByEmail(ctx, "alice@example.com")
	if err := env.users.RemoveMember(ctx, env.org.ID, alice.ID); err != nil {
		t.Fatal(err)
	}
	refused("removed from the organization", code)

	code = deviceCode(t, env, idp, challenge)
	input := sso.ConnectionInput{Protocol: sso.ProtocolOIDC, Issuer: idp.srv.URL, ClientID: "openlog", SessionMaxAge: time.Hour}
	if _, err := env.sso.UpdateConnection(ctx, env.ownerPrincipal(), c.ID, input, auth.ClientMeta{}); err != nil {
		t.Fatal(err)
	}
	refused("connection disabled", code)

	// The maximum age of the connection bounds the session of a phone too, and disabling the connection ends it.
	input.Enabled = true
	if _, err := env.sso.UpdateConnection(ctx, env.ownerPrincipal(), c.ID, input, auth.ClientMeta{}); err != nil {
		t.Fatal(err)
	}
	res, err := env.sso.ExchangeDeviceCode(ctx, deviceCode(t, env, idp, challenge), verifier, testMeta())
	if err != nil || time.Until(res.Session.ExpiresAt) > time.Hour {
		t.Fatalf("%v %v", res.Session.ExpiresAt, err)
	}
	if _, err := devicePrincipal(env, res.Token); err != nil {
		t.Fatal(err)
	}
	input.Enabled = false
	if _, err := env.sso.UpdateConnection(ctx, env.ownerPrincipal(), c.ID, input, auth.ClientMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := devicePrincipal(env, res.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("the session outlived the connection: %v", err)
	}
}

func TestDeviceStartInput(t *testing.T) {
	env, _, _ := newDeviceEnv(t)
	_, challenge := newVerifier()
	for name, x := range map[string]struct {
		email, challenge, device string
		want                     error
	}{
		"another domain":      {"a@other.example", challenge, "x", auth.ErrNotFound},
		"no challenge":        {"alice@example.com", "", "x", auth.ErrInvalidArgument},
		"plain challenge":     {"alice@example.com", "my secret in the clear", "x", auth.ErrInvalidArgument},
		"no name":             {"alice@example.com", challenge, " ", auth.ErrInvalidArgument},
		"no address":          {"alice", challenge, "x", auth.ErrInvalidArgument},
		"too long for a name": {"alice@example.com", challenge, strings.Repeat("x", 101), auth.ErrInvalidArgument},
	} {
		if _, err := env.sso.StartDeviceLogin(t.Context(), x.email, x.challenge, x.device, testMeta()); !errors.Is(err, x.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for range 60 {
		if _, err := env.sso.StartDeviceLogin(t.Context(), "alice@example.com", challenge, "x", auth.ClientMeta{IP: "203.0.113.9"}); errors.Is(err, auth.ErrResourceExhausted) {
			return
		}
	}
	t.Error("no limit on starts")
}

func TestDeviceSignInWithSAML(t *testing.T) {
	env := newTestEnv(t)
	env.verifyDomain(t, "example.com")
	idp := newTestIdP(t, idpEntityID)
	c := env.samlConnection(t, idp.metadataXML(t), false, nil)
	ctx := t.Context()
	verifier, challenge := newVerifier()
	st, err := env.sso.StartDeviceLogin(ctx, "alice@example.com", challenge, "Tablet", testMeta())
	if err != nil {
		t.Fatal(err)
	}
	b, page := env.sso.BeginDevice(ctx, queryOf(t, st.URL, "ticket"), testMeta())
	if page != nil {
		t.Fatal(page)
	}
	reqID, relay := authnRequestID(t, b.URL)
	resp := idp.makeResponse(t, respOpts{requestID: reqID, audience: env.sso.SAMLEntityID(c.ID), recipient: env.sso.SAMLACSURL(c.ID), email: "alice@example.com"})
	out := env.sso.SAMLACS(ctx, c.ID, base64.StdEncoding.EncodeToString(resp), relay, testMeta())
	cookie := env.sso.BindingCookie(b)
	out = env.sso.SAMLComplete(ctx, queryOf(t, out.Redirect, "state"), func(n string) string {
		if n == cookie.Name {
			return cookie.Value
		}
		return ""
	}, testMeta())
	if out.Device == nil || out.Session != nil {
		t.Fatalf("%+v", out)
	}
	res, err := env.sso.ExchangeDeviceCode(ctx, queryOf(t, out.Device.Link, "code"), verifier, testMeta())
	if err != nil || res.Session.AuthMethod != auth.MethodSAML || res.Session.Kind != auth.SessionDevice {
		t.Fatalf("%+v %v", res, err)
	}
}

// A test sign-in from a phone is recorded like one from a browser, and gives nobody a session.
func TestDeviceTestSignIn(t *testing.T) {
	env, idp, c := newDeviceEnv(t)
	p := env.ownerPrincipal()
	p.Kind, p.DeviceName = auth.KindDevice, "Work phone"
	if _, err := env.sso.StartTest(t.Context(), p, c.ID, testMeta()); !errors.Is(err, auth.ErrStepUpRequired) {
		t.Fatal(err)
	}
	p.ElevatedUntil = time.Now().Add(time.Minute)
	run := func() *sso.DevicePage {
		t.Helper()
		st, err := env.sso.StartTest(t.Context(), p, c.ID, testMeta())
		if err != nil || st.Binding != "" {
			t.Fatalf("%+v %v", st, err)
		}
		out := deviceBrowser(t, env, idp, st.URL)
		if out.Session != nil || out.Device == nil {
			t.Fatalf("%+v", out)
		}
		return out.Device
	}
	if d := run(); d.Link != sso.AppRedirect+"?test=ok" || !d.Test {
		t.Fatalf("%+v", d)
	}
	if got, _ := env.store.GetConnectionByID(t.Context(), c.ID); !got.Tested() {
		t.Fatalf("%+v", got)
	}
	idp.setClaims(map[string]any{"email_verified": false})
	if d := run(); d.Error != sso.ErrCodeEmailNotVerified || !d.Test {
		t.Fatalf("%+v", d)
	}
	if got, _ := env.store.GetConnectionByID(t.Context(), c.ID); got.LastTestOK || !strings.Contains(got.LastTestError, "email_not_verified") {
		t.Fatalf("%+v", got)
	}
}

func TestDeviceLogout(t *testing.T) {
	env, idp, _ := newDeviceEnv(t)
	verifier, challenge := newVerifier()
	res, err := env.sso.ExchangeDeviceCode(t.Context(), deviceCode(t, env, idp, challenge), verifier, testMeta())
	if err != nil {
		t.Fatal(err)
	}
	p, err := devicePrincipal(env, res.Token)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := env.sso.SessionInfo(t.Context(), p); err != nil || !info.SSO || !info.IdPLogout {
		t.Fatalf("%+v %v", info, err)
	}
	out, err := env.sso.Logout(t.Context(), p, "/goodbye", testMeta())
	if err != nil || !strings.HasPrefix(out.RedirectURL, idp.srv.URL+"/logout?") {
		t.Fatalf("%+v %v", out, err)
	}
	if _, err := devicePrincipal(env, res.Token); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatal(err)
	}
	if o := env.sso.OIDCLogoutCallback(t.Context(), queryOf(t, out.RedirectURL, "state")); o.Redirect != "/api/v1/sso/device/signed-out?sso_logout=ok" {
		t.Fatalf("%+v", o)
	}
}

// The name of a device and the address are somebody's input, and the page never leads anywhere but to the app.
func TestDevicePage(t *testing.T) {
	p := &sso.DevicePage{Link: sso.AppRedirect + "?code=abc", Cancel: sso.AppRedirect + "?error=cancelled", DeviceName: `<script>alert(1)</script>`,
		Email: `"><img src=x>@example.com`, Organization: "A&B"}
	for _, locale := range []string{"", "en", "tr", "xx"} {
		b, err := p.HTML(locale)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if strings.Contains(s, "<script") || strings.Contains(s, "<img") || !strings.Contains(s, `href="openlog://sso?code=abc"`) || strings.Contains(s, "ZgotmplZ") {
			t.Fatalf("%s", s)
		}
		if (locale == "tr") != strings.Contains(s, "Uygulamada devam et") {
			t.Fatalf("%q: %s", locale, s)
		}
	}
	for _, p := range []*sso.DevicePage{{Error: "expired", Link: "openlog://sso?error=expired"}, {Test: true, Link: "openlog://sso?test=ok"}, sso.DeviceSignedOutPage()} {
		if b, err := p.HTML("en"); err != nil || strings.Count(string(b), "<a ") != 1 {
			t.Fatalf("%s %v", b, err)
		}
	}
}

// A device reads the settings as the person may, changes them after a step-up, and an API key does neither.
func TestSettingsFromADevice(t *testing.T) {
	env, _, c := newDeviceEnv(t)
	ctx := t.Context()
	p := env.ownerPrincipal()
	p.Kind, p.DeviceName = auth.KindDevice, "x"
	reads := map[string]func(*auth.Principal) error{
		"connections": func(p *auth.Principal) error { _, err := env.sso.ListConnections(ctx, p); return err },
		"connection":  func(p *auth.Principal) error { _, err := env.sso.GetConnection(ctx, p, c.ID); return err },
		"mappings":    func(p *auth.Principal) error { _, err := env.sso.ListRoleMappings(ctx, p, c.ID); return err },
		"domains":     func(p *auth.Principal) error { _, err := env.sso.ListDomains(ctx, p); return err },
		"tokens":      func(p *auth.Principal) error { _, err := env.sso.ListSCIMTokens(ctx, p); return err },
	}
	changes := map[string]func(*auth.Principal) error{
		"create": func(p *auth.Principal) error {
			_, err := env.sso.CreateConnection(ctx, p, sso.ConnectionInput{}, testMeta())
			return err
		},
		"save": func(p *auth.Principal) error {
			_, err := env.sso.SaveConnection(ctx, p, sso.ConnectionInput{}, testMeta())
			return err
		},
		"update": func(p *auth.Principal) error {
			_, err := env.sso.UpdateConnection(ctx, p, c.ID, sso.ConnectionInput{}, testMeta())
			return err
		},
		"check":   func(p *auth.Principal) error { _, err := env.sso.TestConnection(ctx, p, c.ID, testMeta()); return err },
		"test":    func(p *auth.Principal) error { _, err := env.sso.StartTest(ctx, p, c.ID, testMeta()); return err },
		"refresh": func(p *auth.Principal) error { _, err := env.sso.RefreshNow(ctx, p, c.ID, testMeta()); return err },
		"accept": func(p *auth.Principal) error {
			_, err := env.sso.AcceptMetadata(ctx, p, c.ID, "x", testMeta())
			return err
		},
		"enforce": func(p *auth.Principal) error {
			_, err := env.sso.UpdateEnforcement(ctx, p, c.ID, false, nil, testMeta())
			return err
		},
		"mappings": func(p *auth.Principal) error {
			_, err := env.sso.ReplaceRoleMappings(ctx, p, "", nil, testMeta())
			return err
		},
		"domain": func(p *auth.Principal) error { _, err := env.sso.AddDomain(ctx, p, "x", testMeta()); return err },
		"assign": func(p *auth.Principal) error { _, err := env.sso.AssignDomain(ctx, p, "x", "", testMeta()); return err },
		"verify": func(p *auth.Principal) error { _, err := env.sso.VerifyDomainDNS(ctx, p, "x", testMeta()); return err },
		"mail": func(p *auth.Principal) error {
			_, err := env.sso.SendDomainVerificationEmail(ctx, p, "x", "admin", testMeta())
			return err
		},
		"undomain": func(p *auth.Principal) error { return env.sso.DeleteDomain(ctx, p, "x", testMeta()) },
		"token": func(p *auth.Principal) error {
			_, _, err := env.sso.CreateSCIMToken(ctx, p, "", nil, testMeta())
			return err
		},
		"untoken": func(p *auth.Principal) error { return env.sso.RevokeSCIMToken(ctx, p, "x", testMeta()) },
		"delete":  func(p *auth.Principal) error { return env.sso.DeleteConnection(ctx, p, "x", testMeta()) },
	}
	elevated := *p
	elevated.ElevatedUntil = time.Now().Add(time.Minute)
	member := *p
	member.Role = auth.RoleMember
	key := &auth.Principal{Kind: auth.KindAPIKey, OrgID: p.OrgID, TenantID: p.TenantID, Role: auth.RoleAdmin, APIKeyID: "k"}
	for name, f := range reads {
		if err := f(p); err != nil {
			t.Errorf("read %s: %v", name, err)
		}
		if err := f(&member); !errors.Is(err, auth.ErrPermissionDenied) {
			t.Errorf("read %s as a member: %v", name, err)
		}
		if err := f(key); !errors.Is(err, auth.ErrPermissionDenied) {
			t.Errorf("read %s with a key: %v", name, err)
		}
	}
	for name, f := range changes {
		if err := f(p); !errors.Is(err, auth.ErrStepUpRequired) {
			t.Errorf("%s without a step-up: %v", name, err)
		}
		if err := f(&member); !errors.Is(err, auth.ErrPermissionDenied) {
			t.Errorf("%s as a member: %v", name, err)
		}
		if err := f(key); !errors.Is(err, auth.ErrPermissionDenied) {
			t.Errorf("%s with a key: %v", name, err)
		}
		if err := f(&elevated); errors.Is(err, auth.ErrStepUpRequired) || errors.Is(err, auth.ErrPermissionDenied) {
			t.Errorf("%s after a step-up: %v", name, err)
		}
	}
}
