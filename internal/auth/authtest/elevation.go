package authtest

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
)

// device signs in as a phone and returns a function that authenticates a request of it.
func (e *Env) device(email, name string) (string, func(...ReqOpt) *auth.Principal) {
	e.T.Helper()
	res, err := e.Svc.LoginDevice(ctx, email, Password, name, e.Meta)
	e.must(err)
	return res.Token, func(opts ...ReqOpt) *auth.Principal {
		e.T.Helper()
		p, err := e.Auth(http.MethodGet, nil, append([]ReqOpt{WithBearer(res.Token)}, opts...)...)
		e.must(err)
		return p
	}
}

// elevation: who gets one, where it holds, and everything that ends it.
func elevation(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("el")
	_, other := e.Bootstrap("el2")
	email := e.Email("owner-el")
	e.must(e.Store.AddMember(ctx, other.P.OrgID, owner.P.UserID, auth.RoleAdmin))
	_, phone := e.device(email, "phone")
	tabletToken, tablet := e.device(email, "tablet")
	elevate := func(p *auth.Principal, password, code string) error {
		got, err := e.Svc.Elevate(ctx, p, password, code, "", e.Meta)
		if err == nil && (!got.Until.Equal(e.now.Add(auth.ElevationTTL)) || got.Confirmation != "") {
			t.Errorf("%+v, now %v", got, e.now)
		}
		return err
	}
	elevated := func(what string, p *auth.Principal, want bool) {
		t.Helper()
		if p.Elevated() != want {
			t.Errorf("%s: elevated = %v, want %v", what, p.Elevated(), want)
		}
		if err := auth.Authorize(p, auth.ActBlockAddress); (err == nil) != want {
			t.Errorf("%s: %v", what, err)
		}
	}

	expect(t, auth.Authorize(phone(), auth.ActBlockAddress), auth.ErrStepUpRequired, "before")
	expect(t, elevate(phone(), "wrong", ""), auth.ErrWrongPassword, "wrong password")
	expect(t, elevate(phone(), "", ""), auth.ErrInvalidArgument, "no password")
	expect(t, elevate(owner.P, Password, ""), auth.ErrPermissionDenied, "a browser")
	expect(t, elevate(&auth.Principal{Kind: auth.KindAPIKey, APIKeyID: "k", OrgID: owner.P.OrgID, TenantID: owner.P.TenantID, Role: auth.RoleAdmin}, Password, ""),
		auth.ErrPermissionDenied, "an API key")
	elevated("after refusals", phone(), false)

	ok(t, elevate(phone(), Password, ""), "elevate")
	elevated("the phone", phone(), true)
	elevated("another device of the same person", tablet(), false)
	elevated("another organization", phone(WithOrg(other.P.OrgID)), false)
	expect(t, auth.Authorize(phone(), auth.ActCreateAPIKey), auth.ErrConfirmationRequired, "an action that is confirmed each time")
	if me, err := e.Svc.Me(ctx, phone()); err != nil || me.StepUp == nil || !me.StepUp.Available || me.StepUp.Until.IsZero() {
		t.Errorf("me: %+v %v", me.StepUp, err)
	}
	if me, err := e.Svc.Me(ctx, owner.P); err != nil || me.StepUp != nil {
		t.Errorf("me of a browser: %+v %v", me.StepUp, err)
	}

	// Only one organization at a time.
	ok(t, elevate(phone(WithOrg(other.P.OrgID)), Password, ""), "elevate in the other organization")
	elevated("the other organization", phone(WithOrg(other.P.OrgID)), true)
	elevated("the first one, afterwards", phone(), false)

	// Time, and using it does not prolong it.
	ok(t, elevate(phone(), Password, ""), "elevate again")
	e.Advance(auth.ElevationTTL - time.Second)
	elevated("a second before the end", phone(), true)
	e.Advance(time.Second)
	elevated("at the end", phone(), false)

	// The person ends it.
	ok(t, elevate(phone(), Password, ""), "elevate")
	ok(t, e.Svc.EndElevation(ctx, phone(), e.Meta), "end")
	elevated("ended", phone(), false)
	ok(t, e.Svc.EndElevation(ctx, phone(), e.Meta), "end twice")

	// A second factor is asked for, and turning one on ends what was given without it.
	ok(t, elevate(phone(), Password, ""), "elevate")
	e.Refresh(owner)
	f := e.EnableTwoFactor(owner)
	elevated("after a second factor was set up", phone(), false)
	expect(t, elevate(phone(), Password, ""), auth.ErrTwoFactorCodeRequired, "without a code")
	expect(t, elevate(phone(), Password, wrongOf(e.Code(f))), auth.ErrTwoFactorCodeWrong, "with a wrong code")
	elevated("after a wrong code", phone(), false)
	code := e.Code(f)
	ok(t, elevate(phone(), Password, code), "with a code")
	elevated("with a code", phone(), true)
	expect(t, elevate(tablet(), Password, code), auth.ErrTwoFactorCodeWrong, "the same code again")
	ok(t, elevate(tablet(), Password, f.Recovery[0]), "with a recovery code")

	// A password changed behind the session's back (openlog-admin does not end sessions).
	hash, err := auth.HashPassword("a brand new password")
	e.must(err)
	e.must(e.Store.SetUserPassword(ctx, owner.P.UserID, hash))
	elevated("after a new password", phone(), false)
	expect(t, elevate(phone(), Password, e.Code(f)), auth.ErrWrongPassword, "the old password")

	// Without a password there is nothing to prove oneself with here.
	e.must(e.Store.SetUserPassword(ctx, owner.P.UserID, ""))
	expect(t, elevate(phone(), Password, ""), auth.ErrFailedPrecondition, "an account without a password")
	if me, err := e.Svc.Me(ctx, phone()); err != nil || me.StepUp == nil || me.StepUp.Available {
		t.Errorf("me without a password: %+v %v", me.StepUp, err)
	}

	// Signing out and revoking end the session, and a request that was under way does not bring an elevation back.
	late := tablet()
	e.must(e.Store.SetUserPassword(ctx, owner.P.UserID, hash))
	ok(t, e.Svc.Logout(ctx, tablet(), e.Meta), "sign out")
	e.Advance(time.Minute)
	expect(t, elevate(late, "a brand new password", e.Code(f)), auth.ErrUnauthenticated, "elevate a session that was signed out")
	_, err = e.Auth(http.MethodGet, nil, WithBearer(tabletToken))
	expect(t, err, auth.ErrUnauthenticated, "signed out")
}

// Guessing from a stolen phone is slowed down, leaves traces, and does not keep the owner out of anything.
func elevationGuesses(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("eg")
	email := e.Email("owner-eg")
	_, phone := e.device(email, "stolen phone")
	_, tablet := e.device(email, "tablet")
	for range 3 { // Config.LoginMaxFailures
		_, err := e.Svc.Elevate(ctx, phone(), "guess", "", "", e.Meta)
		expect(t, err, auth.ErrWrongPassword, "a guess")
	}
	_, err := e.Svc.Elevate(ctx, phone(), Password, "", "", e.Meta)
	expect(t, err, auth.ErrResourceExhausted, "the right password after too many guesses")
	_, err = e.Svc.Elevate(ctx, tablet(), Password, "", "", e.Meta)
	ok(t, err, "another device meanwhile")
	e.Login(email, Password)
	next, before := "a brand new password", tablet()
	ok(t, e.Svc.ChangePassword(ctx, owner.P, Password, next, "", e.Meta), "the owner changes the password meanwhile")
	_, err = e.Svc.Elevate(ctx, before, next, "", "", e.Meta)
	expect(t, err, auth.ErrUnauthenticated, "a device after the password was changed in a browser")

	events, err := e.Store.ListAuditEvents(ctx, owner.P.OrgID, auth.AuditFilter{Limit: 100, Action: "device."})
	ok(t, err, "audit")
	count := map[string]int{}
	for _, x := range events {
		count[x.Action]++
		if x.Details["device_name"] == nil || x.ActorEmail != email {
			t.Errorf("%s does not name the device: %+v", x.Action, x)
		}
	}
	if count["device.elevation_failed"] != 3 || count["device.elevate"] != 1 {
		t.Errorf("audit events %v", count)
	}
}

// A device that signed in before the organization required a second factor goes on reading, and is not elevated with the password alone.
func elevationTwoFactorRequired(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("er")
	e.AddUser(owner, "admin-er", auth.RoleAdmin)
	_, phone := e.device(e.Email("admin-er"), "phone")
	e.EnableTwoFactor(owner)
	_, err := e.Svc.RequireTwoFactor(ctx, owner.P, true, e.Meta)
	ok(t, err, "require")
	e.Advance(time.Minute)
	_, err = e.Svc.Elevate(ctx, phone(), Password, "", "", e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "elevate without the second factor the organization requires")
	if phone().Elevated() {
		t.Error("elevated")
	}
	// But it can set one up, which is what the organization asks for.
	got, err := e.Svc.Elevate(ctx, phone(), Password, "", "POST /api/v1/auth/two-factor", e.Meta)
	ok(t, err, "confirm the setup")
	if got.Confirmation == "" || !got.Until.IsZero() || phone().Elevated() {
		t.Errorf("%+v", got)
	}
}

// confirmations: a proof for one request, which an elevation does not replace.
func confirmations(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("co")
	_, other := e.Bootstrap("co2")
	email := e.Email("owner-co")
	e.must(e.Store.AddMember(ctx, other.P.OrgID, owner.P.UserID, auth.RoleAdmin))
	token, phone := e.device(email, "phone")
	_, tablet := e.device(email, "tablet")
	const path = "/api/v1/test"
	confirm := func(p *auth.Principal, code, request string) string {
		t.Helper()
		got, err := e.Svc.Elevate(ctx, p, Password, code, request, e.Meta)
		ok(t, err, "confirm "+request)
		if got.Confirmation == "" {
			t.Fatalf("no confirmation: %+v", got)
		}
		return got.Confirmation
	}
	with := func(c string) ReqOpt { return func(r *http.Request) { r.Header.Set(auth.HeaderConfirmation, c) } }
	post := func(c string, opts ...ReqOpt) *auth.Principal {
		t.Helper()
		p, err := e.Auth(http.MethodPost, nil, append([]ReqOpt{WithBearer(token), with(c)}, opts...)...)
		e.must(err)
		return p
	}
	refused := func(what string, p *auth.Principal) {
		t.Helper()
		if _, _, err := e.Svc.CreateAPIKey(ctx, p, "k", auth.RoleAdmin, nil, e.Meta); !errors.Is(err, auth.ErrConfirmationRequired) {
			t.Errorf("%s: %v", what, err)
		}
	}

	refused("without a proof", phone())
	_, err := e.Svc.Elevate(ctx, phone(), Password, "", "", e.Meta)
	ok(t, err, "elevate")
	refused("elevated", phone())
	for _, bad := range []string{"POST", "POST /somewhere", "POST /api/v1/" + strings.Repeat("x", 600)} {
		_, err := e.Svc.Elevate(ctx, phone(), Password, "", bad, e.Meta)
		expect(t, err, auth.ErrInvalidArgument, "confirm "+bad)
	}

	c := confirm(phone(), "", "POST "+path)
	if p := phone(); p.ElevatedUntil.IsZero() || p.Confirmed {
		t.Errorf("a confirmation elevates as well, and does not confirm other requests: %+v", p)
	}
	p := post(c)
	if _, _, err := e.Svc.CreateAPIKey(ctx, p, "k", auth.RoleAdmin, nil, e.Meta); err != nil {
		t.Errorf("confirmed: %v", err)
	}
	refused("the same confirmation again", post(c))
	refused("another method", phone(with(confirm(phone(), "", "POST "+path))))
	refused("another path", post(confirm(phone(), "", "POST /api/v1/api-keys")))
	refused("another organization", post(confirm(phone(), "", "POST "+path), WithOrg(other.P.OrgID)))
	refused("another device", tablet(with(confirm(phone(), "", "GET "+path))))
	c = confirm(phone(), "", "POST "+path)
	e.Advance(2 * time.Minute)
	refused("too late", post(c))
	c = confirm(phone(), "", "POST "+path)
	e.Refresh(owner)
	f := e.EnableTwoFactor(owner)
	refused("after a second factor was set up", post(c))

	// It stands for the password and the code that a browser sends, and the setup is finished without another one.
	e.must(e.Svc.DisableTwoFactor(ctx, post(confirm(phone(), e.Code(f), "POST "+path)), "", "", e.Meta))
	setup, err := e.Svc.StartTwoFactor(ctx, post(confirm(phone(), "", "POST "+path)), "", e.Meta)
	ok(t, err, "start")
	_, err = e.Svc.StartTwoFactor(ctx, phone(), Password, e.Meta)
	expect(t, err, auth.ErrConfirmationRequired, "a password in the request does not stand for the proof")
	_, err = e.Svc.ConfirmTwoFactor(ctx, phone(), "000000", e.Meta)
	expect(t, err, auth.ErrInvalidArgument, "a wrong first code")
	_, err = e.Svc.ConfirmTwoFactor(ctx, phone(), e.Code(Factor{Secret: setup.Secret}), e.Meta)
	ok(t, err, "confirm")
	if phone().Elevated() {
		t.Error("still elevated after the second factor changed")
	}
}

// The person is told about what a phone made, and only then.
func deviceChangeMails(t *testing.T, e *Env) {
	_, owner := e.Bootstrap("dm")
	token, phone := e.device(e.Email("owner-dm"), "my phone")
	box := e.Svc.Config().Mailer.(*Mailbox)
	_, _, err := e.Svc.CreateAPIKey(ctx, owner.P, "k", auth.RoleAdmin, nil, e.Meta)
	ok(t, err, "create in a browser")
	got, err := e.Svc.Elevate(ctx, phone(), Password, "", "POST /api/v1/test", e.Meta)
	ok(t, err, "confirm")
	p, err := e.Auth(http.MethodPost, nil, WithBearer(token), func(r *http.Request) { r.Header.Set(auth.HeaderConfirmation, got.Confirmation) })
	ok(t, err, "authenticate")
	k, _, err := e.Svc.CreateAPIKey(ctx, p, "k", auth.RoleAdmin, nil, e.Meta)
	ok(t, err, "create on a phone")
	_, err = e.Svc.RevokeAPIKey(ctx, phone(), k.ID, e.Meta) // elevated by the same proof
	ok(t, err, "revoke")
	e.Svc.Flush()
	if ms := box.Take(); len(ms) != 1 || ms[0].To != e.Email("owner-dm") || !strings.Contains(ms[0].Text, "my phone") || !strings.Contains(ms[0].Text, "API key") {
		t.Errorf("%+v", ms)
	}
	events, err := e.Store.ListAuditEvents(ctx, owner.P.OrgID, auth.AuditFilter{Limit: 100, Action: "api_key."})
	ok(t, err, "audit")
	devices := 0
	for _, x := range events {
		if x.Details["device_name"] == "my phone" && x.Details["elevated"] == true {
			devices++
		}
	}
	if len(events) != 3 || devices != 2 {
		t.Errorf("%+v", events)
	}
}

// Mailbox keeps what is sent.
type Mailbox struct {
	mu   sync.Mutex
	sent []auth.Mail
}

// Send implements auth.Mailer.
func (m *Mailbox) Send(_ context.Context, x auth.Mail) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, x)
	return nil
}

// Take returns what was sent since the last call.
func (m *Mailbox) Take() []auth.Mail {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := m.sent
	m.sent = nil
	return out
}
