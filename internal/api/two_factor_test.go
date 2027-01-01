package api

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/auth/memstore"
	"github.com/onuragtas/openlog/internal/config"
)

func TestTwoFactorSignIn(t *testing.T) {
	kr, err := secrets.NewKeyring("MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=", "")
	if err != nil {
		t.Fatal(err)
	}
	st := memstore.New()
	svc := auth.NewService(st, auth.Config{CookieSecure: true, Secrets: kr}, quietLog())
	// The server also reads the clock in the background.
	var clock atomic.Int64
	clock.Store(time.Now().UnixNano())
	now := func() time.Time { return time.Unix(0, clock.Load()) }
	svc.SetClock(now)
	if _, err := svc.Bootstrap(context.Background(), auth.BootstrapSpec{TenantID: "tenant-a", OrgName: "Org A", OwnerEmail: "owner@example.com", OwnerPassword: ownerPassword}); err != nil {
		t.Fatal(err)
	}
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	e := &accountEnv{h: s.srv.Handler, svc: svc, st: st}
	owner := e.login(t, "owner@example.com", ownerPassword)
	anon := &client{t: t, h: e.h}

	rec := owner.do(http.MethodPost, "/api/v1/auth/two-factor", map[string]string{"password": ownerPassword})
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	secret := decode[map[string]string](t, rec)["secret"]
	code := func() string {
		clock.Add(int64(time.Minute)) // a code of its own each time
		c, err := auth.TOTPCode(secret, now())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	rec = owner.do(http.MethodPost, "/api/v1/auth/two-factor/confirm", map[string]string{"code": code()})
	if rec.Code != http.StatusOK || len(decode[map[string][]string](t, rec)["recovery_codes"]) != 10 {
		t.Fatalf("confirm: %d %s", rec.Code, rec.Body)
	}

	type challenge struct {
		Error struct {
			Code         string `json:"code"`
			PendingToken string `json:"pending_token"`
		} `json:"error"`
	}
	start := func(path string, body map[string]string) string {
		t.Helper()
		rec := anon.do(http.MethodPost, path, body)
		c := decode[challenge](t, rec)
		if rec.Code != http.StatusUnauthorized || c.Error.Code != "two_factor_required" || c.Error.PendingToken == "" || len(rec.Result().Cookies()) != 0 || strings.Contains(rec.Body.String(), "csrf") {
			t.Fatalf("%s: %d %s, cookies %v", path, rec.Code, rec.Body, rec.Result().Cookies())
		}
		return c.Error.PendingToken
	}
	creds := map[string]string{"email": "owner@example.com", "password": ownerPassword, "device_name": "phone"}

	token := start("/api/v1/auth/login", creds)
	if rec := anon.do(http.MethodPost, "/api/v1/auth/device/code", map[string]string{"pending_token": token, "code": code()}); rec.Code != http.StatusUnauthorized {
		t.Errorf("a browser sign-in finished as a device: %d", rec.Code)
	}
	if rec := anon.do(http.MethodPost, "/api/v1/auth/login/code", map[string]string{"pending_token": token, "code": "abcdef"}); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "two_factor_code_wrong") {
		t.Errorf("wrong code: %d %s", rec.Code, rec.Body)
	}
	rec = anon.do(http.MethodPost, "/api/v1/auth/login/code", map[string]string{"pending_token": token, "code": code()})
	names := map[string]*http.Cookie{}
	for _, c := range rec.Result().Cookies() {
		names[c.Name] = c
	}
	if rec.Code != http.StatusOK || names["openlog_session"] == nil || names["openlog_session_browser"] == nil {
		t.Fatalf("code: %d %s %v", rec.Code, rec.Body, names)
	}
	for _, c := range names {
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode {
			t.Errorf("cookie %+v", c)
		}
	}
	if me := decode[meJSON](t, rec); me.TwoFactor == nil || !me.TwoFactor.Enabled || me.TwoFactor.RecoveryCodesLeft != 10 || me.Organization == nil {
		t.Errorf("me %s", rec.Body)
	}

	rec = anon.do(http.MethodPost, "/api/v1/auth/device/code", map[string]string{"pending_token": start("/api/v1/auth/device", creds), "code": code()})
	if rec.Code != http.StatusCreated {
		t.Fatalf("device: %d %s", rec.Code, rec.Body)
	}
	phone := &client{t: t, h: e.h, bearer: decode[struct {
		Token string `json:"token"`
	}](t, rec).Token}
	for _, path := range []string{"/api/v1/auth/two-factor", "/api/v1/auth/two-factor/disable", "/api/v1/auth/two-factor/recovery-codes", "/api/v1/auth/password"} {
		body := map[string]string{"password": ownerPassword, "code": code(), "current_password": ownerPassword, "new_password": "another good password"}
		if rec := phone.do(http.MethodPost, path, body); rec.Code != http.StatusForbidden {
			t.Errorf("a phone at %s: %d", path, rec.Code)
		}
	}
	if rec := owner.do(http.MethodPost, "/api/v1/auth/password", map[string]string{"current_password": ownerPassword, "new_password": "another good password"}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "two_factor_code_required") {
		t.Errorf("new password without a code: %d %s", rec.Code, rec.Body)
	}

	// The organization's requirement, and who sees which member has a second factor.
	if rec := owner.do(http.MethodPatch, "/api/v1/orgs/current", map[string]bool{"two_factor_required": true}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"two_factor_required":true`) {
		t.Errorf("require: %d %s", rec.Code, rec.Body)
	}
	if rec := owner.do(http.MethodGet, "/api/v1/members", nil); !strings.Contains(rec.Body.String(), `"two_factor":true`) {
		t.Errorf("members for an owner: %s", rec.Body)
	}
	clock.Add(int64(time.Minute))
	viewer := e.addMember(t, owner, "viewer@example.com", "viewer")
	rec = viewer.do(http.MethodGet, "/api/v1/auth/me", nil)
	if me := decode[meJSON](t, rec); me.Organization != nil || !me.Organizations[0].TwoFactorSetupRequired {
		t.Errorf("a new member: %s", rec.Body)
	}
	if rec := viewer.do(http.MethodGet, "/api/v1/members", nil); rec.Code != http.StatusForbidden {
		t.Errorf("a new member without a second factor reads members: %d", rec.Code)
	}
	if rec := owner.do(http.MethodPatch, "/api/v1/orgs/current", map[string]bool{"two_factor_required": false}); rec.Code != http.StatusOK {
		t.Errorf("no longer required: %d %s", rec.Code, rec.Body)
	}
	if rec := viewer.do(http.MethodGet, "/api/v1/members", nil); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"two_factor"`) {
		t.Errorf("members for a viewer: %d %s", rec.Code, rec.Body)
	}
}
