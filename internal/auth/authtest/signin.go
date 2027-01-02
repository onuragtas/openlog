package authtest

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
)

func at(ip string) auth.ClientMeta { return auth.ClientMeta{IP: ip, UserAgent: "authtest"} }

// guess tries wrong passwords for email, each from the address ip returns, and counts those that were looked at.
func (e *Env) guess(email string, n int, ip func(i int) string) (looked int) {
	e.T.Helper()
	for i := range n {
		_, err := e.Svc.Login(ctx, email, "not the password", at(ip(i)))
		switch {
		case errors.Is(err, auth.ErrUnauthenticated):
			looked++
		case !errors.Is(err, auth.ErrResourceExhausted):
			e.T.Fatalf("guess %d: %v", i, err)
		}
	}
	return looked
}

func manyAddresses(i int) string { return fmt.Sprintf("203.0.113.%d", i+1) }

// Guessing one account from many addresses is slowed down for everybody except the owner's own places.
func accountLimit(t *testing.T, e *Env) {
	e.Bootstrap("al")
	email := e.Email("owner-al")
	if n := e.guess(email, 20, manyAddresses); n != 3 {
		t.Errorf("%d guesses at once from 20 addresses, want 3", n)
	}
	// The right password does not help somebody who has to wait, and the refusal is the one of any account.
	_, err := e.Svc.Login(ctx, email, Password, at("198.51.100.1"))
	expect(t, err, auth.ErrResourceExhausted, "right password from a new place while blocked")
	_, unknown := e.Svc.Login(ctx, e.Email("nobody-al"), Password, at("198.51.100.1"))
	expect(t, unknown, auth.ErrUnauthenticated, "unknown account, first attempt")
	e.guess(e.Email("nobody-al"), 10, manyAddresses)
	if _, unknown = e.Svc.Login(ctx, e.Email("nobody-al"), Password, at("198.51.100.1")); unknown == nil || unknown.Error() != err.Error() {
		t.Errorf("an unknown account is refused differently: %v, want %v", unknown, err)
	}
	// The owner comes through the usual door all the while.
	e.Login(email, Password)

	// The delays grow (TestThrottle has the numbers).
	total := 0
	for range 20 {
		e.Advance(time.Minute)
		total += e.guess(email, 2, func(i int) string { return manyAddresses(total + i) })
	}
	if total < 3 || total > 6 {
		t.Errorf("%d more guesses in 20 minutes", total)
	}
	e.Login(email, Password)
	// And when the guessing stops, a new place works again after the longest wait.
	e.Advance(16 * time.Minute)
	_, err = e.Svc.Login(ctx, email, Password, at("198.51.100.1"))
	ok(t, err, "new place after the attack")
}

// The browser is recognized wherever it is, and an attacker behind the same address cannot use up its attempts.
func knownBrowser(t *testing.T, e *Env) {
	e.Bootstrap("kb")
	email := e.Email("owner-kb")
	mine := at("198.51.100.20")
	mine.Browser = strings.Repeat("b", 43)
	_, err := e.Svc.Login(ctx, email, Password, mine)
	ok(t, err, "first sign-in of the browser")
	e.guess(email, 20, func(int) string { return "198.51.100.20" }) // the same address, without the cookie
	_, err = e.Svc.Login(ctx, email, Password, at("198.51.100.20"))
	expect(t, err, auth.ErrResourceExhausted, "the address is used up")
	_, err = e.Svc.Login(ctx, email, Password, mine)
	ok(t, err, "the browser at that address")
	moved := mine
	moved.IP = "192.0.2.77"
	e.guess(email, 10, manyAddresses)
	_, err = e.Svc.Login(ctx, email, Password, moved)
	ok(t, err, "the browser at another address")
	// A cookie is worth something only for the accounts that signed in with it, and it has its own limit.
	e.Bootstrap("kb2")
	e.guess(e.Email("owner-kb2"), 10, manyAddresses)
	_, err = e.Svc.Login(ctx, e.Email("owner-kb2"), Password, mine)
	expect(t, err, auth.ErrResourceExhausted, "the browser of somebody else")
	n := 0
	for range 10 {
		if _, err := e.Svc.Login(ctx, email, "not the password", moved); errors.Is(err, auth.ErrUnauthenticated) {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d guesses with a stolen cookie, want 3", n)
	}
	// A new password makes strangers of everybody who knew the old one.
	e.Advance(time.Hour)
	here := at("198.51.100.44")
	here.Browser = strings.Repeat("c", 43)
	res, err := e.Svc.Login(ctx, email, Password, here)
	ok(t, err, "another browser")
	ok(t, e.Svc.ChangePassword(ctx, e.session(res).P, Password, "a brand new password", "", here), "new password")
	e.guess(email, 10, manyAddresses)
	_, err = e.Svc.Login(ctx, email, "a brand new password", mine)
	expect(t, err, auth.ErrResourceExhausted, "the other browser after the change")
	_, err = e.Svc.Login(ctx, email, "a brand new password", here)
	ok(t, err, "the browser that changed it")
	mine = here
	// Known places are forgotten.
	e.Advance(91 * 24 * time.Hour)
	e.guess(email, 10, manyAddresses)
	_, err = e.Svc.Login(ctx, email, "a brand new password", mine)
	expect(t, err, auth.ErrResourceExhausted, "a place from long ago")
}

// One address that tries many accounts is stopped as well, unless the address says nothing.
func addressLimit(t *testing.T, e *Env) {
	e.Bootstrap("ad")
	try := func(ip string, shared bool) (looked int) {
		for i := range 20 {
			m := at(ip)
			m.SharedAddr = shared
			_, err := e.Svc.Login(ctx, e.Email(fmt.Sprintf("x%d-%s", i, ip)), "not the password", m)
			if errors.Is(err, auth.ErrUnauthenticated) {
				looked++
			}
		}
		return looked
	}
	net6 := "2001:db8:" + e.sfx[:4] + ":" + e.sfx[4:8]
	if n := try(net6+"::1", false); n != 15 {
		t.Errorf("%d accounts tried from one address, want 15", n)
	}
	if n := try(net6+":9999::2", false); n != 0 {
		t.Errorf("%d more from the same IPv6 network", n)
	}
	if n := try("10.1.2.3", true); n != 20 {
		t.Errorf("%d accounts tried through an unknown proxy, want all: one person must not be able to stop everybody", n)
	}
	// Somebody who signed in from that address before still can.
	known := at(net6 + "::1")
	e.Login(e.Email("owner-ad"), Password)
	_, err := e.Svc.Login(ctx, e.Email("owner-ad"), Password, e.Meta)
	ok(t, err, "known place")
	_, err = e.Svc.Login(ctx, e.Email("owner-ad"), Password, known)
	expect(t, err, auth.ErrResourceExhausted, "new place at a blocked address")
}

// Attempts at the same moment do not slip through together: each is counted before its password is looked at.
func parallelGuesses(t *testing.T, e *Env) {
	e.Bootstrap("pg")
	email := e.Email("owner-pg")
	var looked atomic.Int32
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.Svc.Login(ctx, email, "not the password", at(manyAddresses(i))); errors.Is(err, auth.ErrUnauthenticated) {
				looked.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := looked.Load(); n != 3 {
		t.Errorf("%d of 20 guesses at the same time were looked at, want 3", n)
	}
}

// Failed sign-ins are in the audit log of the organization, without what was typed, and never more than a bounded number.
func failureAudit(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("fa")
	email := e.Email("owner-fa")
	e.guess(email, 30, manyAddresses)
	e.guess(e.Email("my-password-typed-here"), 5, manyAddresses)
	e.Svc.Flush()
	evs, err := e.Svc.ListAuditEvents(ctx, owner.P, auth.AuditFilter{Action: "user.login_failed", Limit: 500})
	ok(t, err, "audit log")
	if len(evs) != 20 {
		t.Fatalf("%d events for 30 failures, want 20", len(evs))
	}
	marked := 0
	for _, ev := range evs {
		if ev.Details["reason"] != "password" || ev.Details["email"] != email || ev.IP == "" || strings.Contains(fmt.Sprint(ev), "not the password") {
			t.Errorf("%+v", ev)
		}
		if ev.Details["more_not_listed"] == true {
			marked++
		}
	}
	if marked != 1 {
		t.Errorf("%d events say that more are not listed", marked)
	}
}

// keyring is a fixed OPENLOG_SECRETS_KEY.
func keyring() *secrets.Keyring {
	kr, err := secrets.NewKeyring("MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=", "")
	if err != nil {
		panic(err)
	}
	return kr
}

func withSecrets(c *auth.Config) { c.Secrets, c.PublicURL = keyring(), "https://openlog.example.com" }

// Factor is a second factor as the authenticator app has it.
type Factor struct {
	Secret   string
	Recovery []string
}

// Code is the code the app shows now.
func (e *Env) Code(f Factor) string {
	c, err := auth.TOTPCode(f.Secret, e.now)
	e.must(err)
	return c
}

// EnableTwoFactor sets up a second factor for s. The clock moves on, so that the next code is a new one.
func (e *Env) EnableTwoFactor(s *Session) Factor {
	e.T.Helper()
	setup, err := e.Svc.StartTwoFactor(ctx, s.P, Password, e.Meta)
	e.must(err)
	f := Factor{Secret: setup.Secret}
	f.Recovery, err = e.Svc.ConfirmTwoFactor(ctx, s.P, e.Code(f), e.Meta)
	e.must(err)
	e.Advance(time.Minute)
	return f
}

// challenge signs in with the password and returns the token of the pending sign-in.
func (e *Env) challenge(email string, m auth.ClientMeta) string {
	e.T.Helper()
	res, err := e.Svc.Login(ctx, email, Password, m)
	var tf *auth.TwoFactorRequired
	if !errors.As(err, &tf) || !errors.Is(err, auth.ErrTwoFactorRequired) || res.Token != "" {
		e.T.Fatalf("password sign-in with a second factor: %v, session %q", err, res.Token)
	}
	return tf.Token
}

func wrongOf(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func twoFactor(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("tf")
	email := e.Email("owner-tf")
	old := e.Login(email, Password)

	// Setting up needs the password, and nothing is asked for before a code has worked.
	_, err := e.Svc.StartTwoFactor(ctx, owner.P, "wrong", e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "setup with a wrong password")
	_, err = e.Svc.ConfirmTwoFactor(ctx, owner.P, "123456", e.Meta)
	expect(t, err, auth.ErrFailedPrecondition, "confirm without a setup")
	setup, err := e.Svc.StartTwoFactor(ctx, owner.P, Password, e.Meta)
	ok(t, err, "start")
	u, err := url.Parse(setup.URI)
	if err != nil || u.Scheme != "otpauth" || u.Host != "totp" || u.Query().Get("secret") != setup.Secret || u.Path != "/openlog (openlog.example.com):"+email {
		t.Errorf("uri %q", setup.URI)
	}
	code, err := auth.TOTPCode(setup.Secret, e.Now())
	ok(t, err, "code")
	for range 3 {
		_, err = e.Svc.ConfirmTwoFactor(ctx, owner.P, wrongOf(code), e.Meta)
		expect(t, err, auth.ErrInvalidArgument, "confirm with a wrong code")
	}
	_, err = e.Svc.ConfirmTwoFactor(ctx, owner.P, code, e.Meta)
	expect(t, err, auth.ErrResourceExhausted, "guessing the code of a setup")
	e.Advance(16 * time.Minute)
	code, err = auth.TOTPCode(setup.Secret, e.Now())
	ok(t, err, "code")
	e.Login(email, Password)
	recovery, err := e.Svc.ConfirmTwoFactor(ctx, owner.P, " "+code[:3]+" "+code[3:], e.Meta)
	ok(t, err, "confirm")
	if len(recovery) != 10 {
		t.Fatalf("recovery codes %q", recovery)
	}
	f := Factor{setup.Secret, recovery}
	_, err = e.Svc.StartTwoFactor(ctx, owner.P, Password, e.Meta)
	expect(t, err, auth.ErrAlreadyExists, "second setup")
	stored, err := e.Store.GetTwoFactor(ctx, owner.P.UserID)
	ok(t, err, "stored")
	if strings.Contains(stored.Secret, f.Secret) || stored.CodesLeft != 10 {
		t.Errorf("stored %+v", stored)
	}
	// Sessions and API keys from before go on.
	_, err = e.Auth(http.MethodGet, old)
	ok(t, err, "session from before")

	// The code that confirmed the setup does not sign anybody in.
	token := e.challenge(email, e.Meta)
	_, err = e.Svc.CompleteLogin(ctx, token, code, auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeWrong, "replay of the setup code")
	e.Advance(time.Minute)
	code = e.Code(f)
	res, err := e.Svc.CompleteLogin(ctx, token, code, auth.SessionBrowser, e.Meta)
	ok(t, err, "sign-in with a code")
	e.session(res)
	// The token and the code are used up.
	_, err = e.Svc.CompleteLogin(ctx, token, code, auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrUnauthenticated, "the same token and code again")
	_, err = e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), code, auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeWrong, "the same code in another sign-in")
	e.Advance(time.Minute)
	// A little late is fine, later is not.
	prev, _ := auth.TOTPCode(f.Secret, e.Now().Add(-30*time.Second))
	_, err = e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), prev, auth.SessionBrowser, e.Meta)
	ok(t, err, "the code before this one")
	e.Advance(5 * time.Minute)
	stale, _ := auth.TOTPCode(f.Secret, e.Now().Add(-time.Minute))
	_, err = e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), stale, auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeWrong, "a code two steps old")

	evs, err := e.Svc.ListAuditEvents(ctx, owner.P, auth.AuditFilter{Action: "user."})
	ok(t, err, "audit")
	if len(evs) == 0 || evs[len(evs)-1].Action != "user.two_factor_enable" {
		t.Errorf("audit %+v", evs)
	}
	for _, ev := range evs {
		if s := fmt.Sprint(ev); strings.Contains(s, f.Secret) || strings.Contains(s, code) || strings.Contains(s, recovery[0]) {
			t.Errorf("a secret in the audit log: %s", s)
		}
	}
}

// What an attacker can do to the token between the two steps.
func pendingSignIn(t *testing.T, e *Env) {
	_, a := e.Bootstrap("pa")
	_, b := e.Bootstrap("pb")
	fa, fb := e.EnableTwoFactor(a), e.EnableTwoFactor(b)
	emailA, emailB := e.Email("owner-pa"), e.Email("owner-pb")
	complete := func(token, code string) error {
		_, err := e.Svc.CompleteLogin(ctx, token, code, auth.SessionBrowser, e.Meta)
		return err
	}
	token := e.challenge(emailA, e.Meta)
	expect(t, complete(token, e.Code(fb)), auth.ErrTwoFactorCodeWrong, "the code of another user")
	expect(t, complete(token, fb.Recovery[0]), auth.ErrTwoFactorCodeWrong, "the recovery code of another user")
	flipped := token[:len(token)-1] + map[bool]string{true: "0", false: "1"}[token[len(token)-1] != '0']
	for name, bad := range map[string]string{"changed": flipped, "empty": "", "another prefix": "ola_" + token[4:], "a session token": a.Token} {
		if err := complete(bad, e.Code(fa)); !errors.Is(err, auth.ErrUnauthenticated) {
			t.Errorf("token %s: %v", name, err)
		}
	}
	// A pending sign-in is not a session, in either place a session is looked for.
	_, err := e.Auth(http.MethodGet, &Session{Token: token})
	expect(t, err, auth.ErrUnauthenticated, "pending token as a cookie")
	_, err = e.Auth(http.MethodGet, nil, WithBearer(token))
	expect(t, err, auth.ErrUnauthenticated, "pending token as a bearer token")
	// Started in a browser, it does not become the session of a device, which lives for months.
	_, err = e.Svc.CompleteLogin(ctx, token, e.Code(fa), auth.SessionDevice, e.Meta)
	expect(t, err, auth.ErrUnauthenticated, "another kind of session")

	// Expired.
	token = e.challenge(emailB, e.Meta)
	e.Advance(6 * time.Minute)
	expect(t, complete(token, e.Code(fb)), auth.ErrUnauthenticated, "expired")

	// The password changed in between.
	token = e.challenge(emailB, e.Meta)
	hash, err := auth.HashPassword("a brand new password")
	ok(t, err, "hash")
	ok(t, e.Store.SetUserPassword(ctx, b.P.UserID, hash), "new password")
	expect(t, complete(token, e.Code(fb)), auth.ErrUnauthenticated, "after a change of the password")

	// Five tries per token, and then the limit per account, which starting over does not reset.
	e.Advance(time.Hour)
	token = e.challenge(emailA, e.Meta)
	for range 5 {
		expect(t, complete(token, wrongOf(e.Code(fa))), auth.ErrTwoFactorCodeWrong, "wrong code")
	}
	expect(t, complete(token, e.Code(fa)), auth.ErrUnauthenticated, "right code after too many tries")
	token = e.challenge(emailA, e.Meta)
	expect(t, complete(token, e.Code(fa)), auth.ErrResourceExhausted, "right code in a new sign-in")
	e.Advance(20 * time.Minute)
	expect(t, complete(e.challenge(emailA, e.Meta), e.Code(fa)), nil, "after the wait")

	// Two requests with the same code: one session.
	e.Advance(time.Minute)
	t1, t2, code := e.challenge(emailA, e.Meta), e.challenge(emailA, e.Meta), e.Code(fa)
	if n := race(func() error { return complete(t1, code) }, func() error { return complete(t2, code) }, func() error { return complete(t1, code) }); n != 1 {
		t.Errorf("one code signed in %d times", n)
	}
}

// race runs the functions at the same time and counts those that succeed.
func race(fns ...func() error) int {
	var n atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if fn() == nil {
				n.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	return int(n.Load())
}

func recoveryCodes(t *testing.T, e *Env) {
	_, s := e.Bootstrap("rc")
	f := e.EnableTwoFactor(s)
	email := e.Email("owner-rc")
	use := func(code string) error {
		_, err := e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), code, auth.SessionBrowser, e.Meta)
		return err
	}
	ok(t, use(strings.ToUpper(strings.ReplaceAll(f.Recovery[0], "-", " "))), "recovery code, typed differently")
	expect(t, use(f.Recovery[0]), auth.ErrTwoFactorCodeWrong, "the same recovery code again")

	// Two uses at the same moment.
	t1, t2, t3 := e.challenge(email, e.Meta), e.challenge(email, e.Meta), e.challenge(email, e.Meta)
	with := func(token string) func() error {
		return func() error {
			_, err := e.Svc.CompleteLogin(ctx, token, f.Recovery[1], auth.SessionBrowser, e.Meta)
			return err
		}
	}
	if n := race(with(t1), with(t2), with(t3)); n != 1 {
		t.Errorf("one recovery code signed in %d times", n)
	}
	me, err := e.Svc.Me(ctx, s.P)
	ok(t, err, "me")
	if me.TwoFactor == nil || !me.TwoFactor.Enabled || me.TwoFactor.CodesLeft != 8 {
		t.Errorf("status %+v", me.TwoFactor)
	}

	// New codes need the password and a code, and end the old ones.
	e.Advance(time.Hour)
	_, err = e.Svc.RenewRecoveryCodes(ctx, s.P, Password, "", e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeRequired, "renew without a code")
	_, err = e.Svc.RenewRecoveryCodes(ctx, s.P, "wrong", e.Code(f), e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "renew with a wrong password")
	fresh, err := e.Svc.RenewRecoveryCodes(ctx, s.P, Password, e.Code(f), e.Meta)
	ok(t, err, "renew")
	expect(t, use(f.Recovery[2]), auth.ErrTwoFactorCodeWrong, "an old recovery code")
	ok(t, use(fresh[0]), "a new recovery code")
}

// Everything that changes how the account is protected asks for the second factor, and so does every other way in with a password.
func twoFactorGuards(t *testing.T, e *Env) {
	_, s := e.Bootstrap("tg")
	f := e.EnableTwoFactor(s)
	email := e.Email("owner-tg")
	next := "a brand new password"
	expect(t, e.Svc.ChangePassword(ctx, s.P, Password, next, "", e.Meta), auth.ErrTwoFactorCodeRequired, "new password without a code")
	expect(t, e.Svc.ChangePassword(ctx, s.P, Password, next, wrongOf(e.Code(f)), e.Meta), auth.ErrPermissionDenied, "new password with a wrong code")
	expect(t, e.Svc.ChangePassword(ctx, s.P, "wrong", next, e.Code(f), e.Meta), auth.ErrPermissionDenied, "new password with a wrong password")
	expect(t, e.Svc.DisableTwoFactor(ctx, s.P, Password, "", e.Meta), auth.ErrTwoFactorCodeRequired, "off without a code")
	expect(t, e.Svc.DisableTwoFactor(ctx, s.P, "wrong", e.Code(f), e.Meta), auth.ErrPermissionDenied, "off with a wrong password")
	e.challenge(email, e.Meta) // still on, still the old password

	// An invitation to another organization signs in as well.
	_, other := e.Bootstrap("tg2")
	_, token, err := e.Svc.CreateInvitation(ctx, other.P, email, auth.RoleViewer, e.Meta)
	ok(t, err, "invite")
	_, _, err = e.Svc.AcceptInvitation(ctx, token, Password, "", "", e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeRequired, "accept without a code")
	_, _, err = e.Svc.AcceptInvitation(ctx, token, Password, "", wrongOf(e.Code(f)), e.Meta)
	expect(t, err, auth.ErrTwoFactorCodeWrong, "accept with a wrong code")
	_, _, err = e.Svc.AcceptInvitation(ctx, token, Password, "", e.Code(f), e.Meta)
	ok(t, err, "accept with a code")

	// A device cannot touch any of it without a proof of its own (elevation.go), which a password in the request is not.
	e.Advance(time.Minute)
	_, err = e.Svc.LoginDevice(ctx, email, Password, "phone", e.Meta)
	var tf *auth.TwoFactorRequired
	if !errors.As(err, &tf) {
		t.Fatalf("device sign-in: %v", err)
	}
	res, err := e.Svc.CompleteLogin(ctx, tf.Token, e.Code(f), auth.SessionDevice, e.Meta)
	ok(t, err, "device sign-in with a code")
	if res.Session.Kind != auth.SessionDevice || res.Session.DeviceName != "phone" || !strings.HasPrefix(res.Token, auth.PrefixDeviceSession) {
		t.Errorf("session %+v", res.Session)
	}
	dp, err := e.Auth(http.MethodGet, nil, WithBearer(res.Token))
	ok(t, err, "device session")
	expect(t, e.Svc.DisableTwoFactor(ctx, dp, Password, f.Recovery[0], e.Meta), auth.ErrConfirmationRequired, "off from a device")

	e.Advance(time.Minute)
	ok(t, e.Svc.ChangePassword(ctx, s.P, Password, next, e.Code(f), e.Meta), "new password with a code")
	e.Advance(time.Minute)
	ok(t, e.Svc.DisableTwoFactor(ctx, s.P, next, e.Code(f), e.Meta), "off")
	e.Login(email, next)
	expect(t, e.Svc.DisableTwoFactor(ctx, s.P, next, "", e.Meta), auth.ErrFailedPrecondition, "off twice")
}

// A disabled user does not finish a sign-in that was started before.
func disabledBetweenSteps(t *testing.T, e *Env, disable func(userID string)) {
	_, s := e.Bootstrap("db")
	f := e.EnableTwoFactor(s)
	token := e.challenge(e.Email("owner-db"), e.Meta)
	disable(s.P.UserID)
	_, err := e.Svc.CompleteLogin(ctx, token, e.Code(f), auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrUnauthenticated, "disabled between the steps")
	_, err = e.Svc.Login(ctx, e.Email("owner-db"), Password, e.Meta)
	expect(t, err, auth.ErrUnauthenticated, "disabled")
	if errors.Is(err, auth.ErrTwoFactorRequired) {
		t.Error("a disabled user learns that the password is right")
	}
}

// RunDisabled runs the scenarios that need a user to be disabled, which auth.Store has no method for.
func RunDisabled(t *testing.T, st auth.Store, disable func(userID string)) {
	cfg := auth.Config{}
	withSecrets(&cfg)
	disabledBetweenSteps(t, NewEnv(t, st, cfg), disable)
}

func twoFactorRequired(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("rq")
	member := e.AddUser(owner, "rqmember", auth.RoleMember)
	_, key, err := e.Svc.CreateAPIKey(ctx, member.P, "mine", auth.RoleViewer, nil, e.Meta)
	ok(t, err, "key")
	adminKey, adminSecret, err := e.Svc.CreateAPIKey(ctx, owner.P, "admin", auth.RoleAdmin, nil, e.Meta)
	ok(t, err, "admin key")
	_ = adminKey

	_, err = e.Svc.RequireTwoFactor(ctx, member.P, true, e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "a member requires it")
	kp, err := e.Auth(http.MethodGet, nil, WithBearer(adminSecret))
	ok(t, err, "admin key auth")
	_, err = e.Svc.RequireTwoFactor(ctx, kp, true, e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "an API key requires it")
	_, err = e.Svc.RequireTwoFactor(ctx, owner.P, true, e.Meta)
	expect(t, err, auth.ErrFailedPrecondition, "somebody without it requires it")
	e.EnableTwoFactor(owner)
	org, err := e.Svc.RequireTwoFactor(ctx, owner.P, true, e.Meta)
	ok(t, err, "require")
	if org.TwoFactorRequiredSince == nil {
		t.Fatal("not required")
	}

	// The session and the key from before go on.
	p, err := e.Auth(http.MethodGet, member, WithOrg(org.ID))
	ok(t, err, "session from before")
	if !p.HasOrg() {
		t.Error("session from before lost the organization")
	}
	_, err = e.Auth(http.MethodGet, nil, WithBearer(key))
	ok(t, err, "API key")

	// A new one can do nothing in the organization but set the second factor up.
	e.Advance(time.Minute)
	fresh := e.Login(member.P.Email, Password)
	if fresh.P.HasOrg() {
		t.Fatal("a new session acts in the organization without a second factor")
	}
	_, err = e.Auth(http.MethodGet, fresh, WithOrg(org.ID))
	expect(t, err, auth.ErrPermissionDenied, "asking for the organization")
	me, err := e.Svc.Me(ctx, fresh.P)
	ok(t, err, "me")
	if !me.SetupRequired[org.ID] || !me.TwoFactor.Available || me.TwoFactor.Enabled {
		t.Errorf("me %+v %+v", me.SetupRequired, me.TwoFactor)
	}
	f := e.EnableTwoFactor(fresh)
	e.Refresh(fresh)
	if fresh.P.OrgID != org.ID {
		t.Error("the organization does not open after the setup")
	}

	// An admin resets it, with limits.
	ms, err := e.Svc.ListMembers(ctx, owner.P)
	ok(t, err, "members")
	for _, m := range ms {
		if !m.TwoFactor {
			t.Errorf("%s has no second factor in the list", m.Email)
		}
	}
	admin := e.AddUser(owner, "rqadmin", auth.RoleAdmin)
	e.Refresh(admin)
	if admin.P.HasOrg() {
		t.Error("somebody who joined by invitation is in without a second factor")
	}
	e.EnableTwoFactor(admin)
	e.Refresh(admin)
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, fresh.P, owner.P.UserID, e.Meta), auth.ErrPermissionDenied, "a member resets")
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, admin.P, owner.P.UserID, e.Meta), auth.ErrPermissionDenied, "an admin resets an owner")
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, admin.P, admin.P.UserID, e.Meta), auth.ErrFailedPrecondition, "resetting one's own")
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, admin.P, uuid.NewString(), e.Meta), auth.ErrNotFound, "resetting a stranger")
	ok(t, e.Svc.ResetMemberTwoFactor(ctx, admin.P, member.P.UserID, e.Meta), "an admin resets a member")
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, admin.P, member.P.UserID, e.Meta), auth.ErrFailedPrecondition, "resetting twice")
	again := e.Login(member.P.Email, Password)
	if again.P.HasOrg() {
		t.Error("after the reset the organization is open without a second factor")
	}
	_ = f
	evs, err := e.Svc.ListAuditEvents(ctx, owner.P, auth.AuditFilter{Action: "member.two_factor_reset"})
	ok(t, err, "audit")
	if len(evs) != 1 || evs[0].ActorEmail != admin.P.Email || evs[0].TargetID != member.P.UserID {
		t.Errorf("audit %+v", evs)
	}

	// The account of somebody in two organizations is not one admin's to weaken.
	_, other := e.Bootstrap("rq2")
	e.EnableTwoFactor(again)
	_, token, err := e.Svc.CreateInvitation(ctx, other.P, member.P.Email, auth.RoleMember, e.Meta)
	ok(t, err, "invite")
	tf, err := e.Store.GetTwoFactor(ctx, member.P.UserID)
	ok(t, err, "factor")
	secret, err := keyring().Decrypt(tf.Secret, "two-factor/"+member.P.UserID)
	ok(t, err, "secret")
	_ = secret
	inv, err := e.Svc.LookupInvitation(ctx, token)
	ok(t, err, "invitation")
	u, err := e.Store.GetUser(ctx, member.P.UserID)
	ok(t, err, "user")
	ok(t, e.Store.AcceptInvitation(ctx, inv.Invitation.ID, &u, e.Now()), "join")
	expect(t, e.Svc.ResetMemberTwoFactor(ctx, other.P, member.P.UserID, e.Meta), auth.ErrFailedPrecondition, "the admin of a second organization resets")
	ok(t, e.Svc.ResetTwoFactor(ctx, member.P.Email), "the operator resets")

	_, err = e.Svc.RequireTwoFactor(ctx, owner.P, false, e.Meta)
	ok(t, err, "no longer required")
	if s := e.Login(member.P.Email, Password); !s.P.HasOrg() {
		t.Error("still required")
	}
}

// Without OPENLOG_SECRETS_KEY there is no setup, and with the key gone the recovery codes still work.
func twoFactorWithoutKey(t *testing.T, e *Env) {
	_, s := e.Bootstrap("nk")
	_, err := e.Svc.StartTwoFactor(ctx, s.P, Password, e.Meta)
	expect(t, err, auth.ErrFailedPrecondition, "setup without a key")
	if err == nil || !strings.Contains(err.Error(), "OPENLOG_SECRETS_KEY") {
		t.Errorf("the refusal does not say what is missing: %v", err)
	}
	_, err = e.Svc.RequireTwoFactor(ctx, s.P, true, e.Meta)
	expect(t, err, auth.ErrFailedPrecondition, "require without a key")

	cfg := auth.Config{}
	withSecrets(&cfg)
	keyed := NewEnv(t, e.Store, cfg)
	keyed.sfx, keyed.now = e.sfx, e.now
	f := keyed.EnableTwoFactor(s)
	e.now = keyed.now
	email := e.Email("owner-nk")
	_, err = e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), e.Code(f), auth.SessionBrowser, e.Meta)
	expect(t, err, auth.ErrUnavailable, "a code without the key")
	_, err = e.Svc.CompleteLogin(ctx, e.challenge(email, e.Meta), f.Recovery[0], auth.SessionBrowser, e.Meta)
	ok(t, err, "a recovery code without the key")
}

// What a request says about where it comes from.
func requestOrigin(t *testing.T, e *Env) {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	if m := e.Svc.Meta(r); !m.SharedAddr || m.IP != "10.0.0.5" {
		t.Errorf("an unknown proxy: %+v", m)
	}
	r.RemoteAddr = "203.0.113.50:1234"
	if m := e.Svc.Meta(r); m.SharedAddr {
		t.Error("anybody on the internet can switch the limit per address off with a header")
	}
	m, cookie, err := e.Svc.BrowserMeta(r)
	ok(t, err, "browser")
	if m.Browser == "" || cookie.Value != m.Browser || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Name == auth.DefaultCookieName {
		t.Errorf("cookie %+v", cookie)
	}
	r.AddCookie(cookie)
	if again, _, _ := e.Svc.BrowserMeta(r); again.Browser != m.Browser {
		t.Error("the browser is not recognized")
	}
}
