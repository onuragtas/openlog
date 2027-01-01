package authtest

import (
	"net/http"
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
		until, err := e.Svc.Elevate(ctx, p, password, code, e.Meta)
		if err == nil && !until.Equal(e.now.Add(auth.ElevationTTL)) {
			t.Errorf("elevated until %v, now %v", until, e.now)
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
	expect(t, auth.Authorize(phone(), auth.ActCreateAPIKey), auth.ErrPermissionDenied, "an action outside the list")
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
		_, err := e.Svc.Elevate(ctx, phone(), "guess", "", e.Meta)
		expect(t, err, auth.ErrWrongPassword, "a guess")
	}
	_, err := e.Svc.Elevate(ctx, phone(), Password, "", e.Meta)
	expect(t, err, auth.ErrResourceExhausted, "the right password after too many guesses")
	_, err = e.Svc.Elevate(ctx, tablet(), Password, "", e.Meta)
	ok(t, err, "another device meanwhile")
	e.Login(email, Password)
	next, before := "a brand new password", tablet()
	ok(t, e.Svc.ChangePassword(ctx, owner.P, Password, next, "", e.Meta), "the owner changes the password meanwhile")
	_, err = e.Svc.Elevate(ctx, before, next, "", e.Meta)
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
	_, err = e.Svc.Elevate(ctx, phone(), Password, "", e.Meta)
	expect(t, err, auth.ErrPermissionDenied, "elevate without the second factor the organization requires")
	if phone().Elevated() {
		t.Error("elevated")
	}
}
