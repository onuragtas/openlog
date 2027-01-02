//go:build integration

package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/operator"
	"github.com/onuragtas/openlog/internal/quota"
	"github.com/onuragtas/openlog/internal/security/aireview"
	"github.com/onuragtas/openlog/internal/telegrambot"
)

const noID = "00000000-0000-0000-0000-000000000000"

type operation struct {
	method, path string
	body         any
}

// stepUpOperations is every operation that a phone may do after a step-up. With a body that is not good, because only who may is asked here.
var stepUpOperations = []operation{
	{"POST", "/api/v1/security/blocks", map[string]any{"address": "x"}},
	{"POST", "/api/v1/security/blocks/check", map[string]any{"address": "x"}},
	{"POST", "/api/v1/security/firewalls", map[string]any{"kind": "x"}},
	{"PUT", "/api/v1/security/firewalls/protected", map[string]any{"protected": []string{"x"}}},
	{"PUT", "/api/v1/security/firewalls/" + noID, map[string]any{"kind": "x"}},
	{"DELETE", "/api/v1/security/firewalls/" + noID, nil},
	{"POST", "/api/v1/security/firewalls/" + noID + "/check", nil},
	{"POST", "/api/v1/security/firewalls/" + noID + "/token", nil},
	{"DELETE", "/api/v1/security/firewalls/" + noID + "/token", nil},
	{"PUT", "/api/v1/security/review-settings", map[string]any{"provider": "x"}},
	{"POST", "/api/v1/security/review-settings/test", map[string]any{"provider": "x"}},
	{"POST", "/api/v1/security/review-notes", map[string]any{}},
	{"PUT", "/api/v1/security/review-notes/" + noID, map[string]any{}},
	{"DELETE", "/api/v1/security/review-notes/" + noID, nil},
	{"POST", "/api/v1/security/scanner/codes", map[string]any{}},
	{"DELETE", "/api/v1/security/scanner/codes/" + noID, nil},
	{"DELETE", "/api/v1/security/scanner/scanners/" + noID, nil},
	{"PUT", "/api/v1/security/scanner/options", map[string]any{"nuclei_rate": -1}},
	{"POST", "/api/v1/security/telegram/code", map[string]any{"channel_id": noID}},
	{"POST", "/api/v1/security/checks", map[string]any{}},
	{"POST", "/api/v1/security/checks/tests", map[string]any{}},
	{"GET", "/api/v1/security/checks/tests/" + noID, nil},
	{"PUT", "/api/v1/security/checks/" + noID, map[string]any{}},
	{"DELETE", "/api/v1/security/checks/" + noID, nil},
	{"POST", "/api/v1/security/checks/" + noID + "/restore", map[string]any{}},
	{"PUT", "/api/v1/security/scanner/settings", map[string]any{"enabled": true}},
	{"GET", "/api/v1/security/scanner/candidates", nil},
	{"POST", "/api/v1/security/scanner/targets", map[string]any{}},
	{"PUT", "/api/v1/security/scanner/targets/" + noID, map[string]any{}},
	{"DELETE", "/api/v1/security/scanner/targets/" + noID, nil},
	{"POST", "/api/v1/security/scanner/targets/" + noID + "/verify", nil},
	{"POST", "/api/v1/security/scanner/targets/" + noID + "/run", nil},
	{"DELETE", "/api/v1/api-keys/" + noID, nil},
	{"DELETE", "/api/v1/license-keys/" + noID, nil},
	{"POST", "/api/v1/browser-keys", map[string]any{"name": "x", "service_name": "shop", "origins": []string{"https://shop.example.com"}}},
	{"PUT", "/api/v1/browser-keys/" + noID, map[string]any{"name": "x", "service_name": "shop", "origins": []string{"https://shop.example.com"}}},
	{"DELETE", "/api/v1/browser-keys/" + noID, nil},
	{"DELETE", "/api/v1/invitations/" + noID, nil},
	{"DELETE", "/api/v1/sessions/" + noID, nil},
	{"GET", "/api/v1/operator/orgs", nil},
	{"POST", "/api/v1/operator/orgs/" + noID + "/allow-scanner", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/deny-scanner", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/allow-reviewer", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/deny-reviewer", map[string]any{"reason": "asked for it"}},
	{"GET", "/api/v1/operator/orgs/" + noID, nil},
	{"POST", "/api/v1/operator/orgs/" + noID + "/suspend", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/unsuspend", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/trial", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/reset-quota-notifications", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/force-logout", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/resend-verification", map[string]any{"reason": "asked for it"}},
	{"POST", "/api/v1/operator/orgs/" + noID + "/support-sessions", map[string]any{"reason": "asked for it"}},
	{"GET", "/api/v1/operator/support-sessions", nil},
	{"DELETE", "/api/v1/operator/support-sessions/" + noID, nil},
	{"POST", "/api/v1/operator/support-sessions/" + noID + "/views", map[string]any{"path": "/hosts"}},
	{"GET", "/api/v1/operator/flags", nil},
	{"POST", "/api/v1/operator/flags/1/resolve", map[string]any{"status": "dismissed", "note": "asked for it"}},
}

// freshOperations is every operation here that takes a confirmation of its own each time.
var freshOperations = []operation{
	{"POST", "/api/v1/api-keys", map[string]any{}},
	{"POST", "/api/v1/api-keys", map[string]any{"role": "admin"}},
	{"POST", "/api/v1/license-keys", map[string]any{}},
	{"POST", "/api/v1/invitations", map[string]any{"email": "x"}},
	{"POST", "/api/v1/invitations/" + noID + "/resend", nil},
	{"PATCH", "/api/v1/members/" + noID, map[string]any{"role": "x"}},
	{"DELETE", "/api/v1/members/" + noID + "/two-factor", nil},
	{"POST", "/api/v1/auth/password", map[string]any{"new_password": "short"}},
	{"POST", "/api/v1/auth/two-factor", map[string]any{}},
	{"POST", "/api/v1/auth/two-factor/disable", map[string]any{}},
	{"POST", "/api/v1/auth/two-factor/recovery-codes", map[string]any{}},
}

func errorCode(b []byte) string {
	var v struct{ Error struct{ Code string } }
	_ = json.Unmarshal(b, &v)
	return v.Error.Code
}

type stepUpEnv struct{ *setupEnv }

func newStepUpEnv(t *testing.T) *stepUpEnv {
	e := &stepUpEnv{newBlockingEnv(t)}
	e.s.SetTelegram(telegrambot.NewStore(e.pool, nil))
	e.s.SetSecurityReviews(aireview.Options{BaseURL: "http://127.0.0.1:1"})
	catalog, err := quota.ParseCatalog("", "")
	e.must(err)
	e.s.SetUsage(UsageDeps{Reader: &fakeUsageReader{}, Superadmin: func(m string) bool { return m == e.aMail }})
	e.s.SetOperator(OperatorDeps{Store: operator.Store{Pool: e.pool}, Catalog: catalog})
	e.a.h, e.b.h = e.s.srv.Handler, e.s.srv.Handler
	return e
}

func (e *stepUpEnv) phone(name string) (*client, deviceLoginJSON) {
	e.Helper()
	c := e.anyone()
	in := read[deviceLoginJSON](e.setupEnv, e.call(c, "POST", "/api/v1/auth/device", map[string]string{"email": e.aMail, "password": ownerPassword, "device_name": name}, 201))
	c.bearer = in.Token
	return c, in
}

const elevationPath = "/api/v1/auth/device/elevation"

func (e *stepUpEnv) elevate(c *client) {
	e.Helper()
	if x := read[stepUpJSON](e.setupEnv, e.call(c, "POST", elevationPath, map[string]any{"password": ownerPassword}, 200)); x.ElevatedUntil == nil {
		e.Fatal("no end of the elevation")
	}
}

// confirmed sends one request after the proof for it.
func (e *stepUpEnv) confirmed(c *client, x operation) *httptest.ResponseRecorder {
	e.Helper()
	got := read[stepUpJSON](e.setupEnv, e.call(c, "POST", elevationPath, map[string]any{"password": ownerPassword, "request": x.method + " " + x.path}, 200))
	if got.Confirmation == "" {
		e.Fatal("no confirmation")
	}
	one := *c
	one.confirmation = got.Confirmation
	return one.do(x.method, x.path, x.body)
}

// refused checks that c is asked for a step-up for every operation.
func (e *stepUpEnv) refused(what string, c *client) {
	e.Helper()
	for _, x := range stepUpOperations {
		if rec := c.do(x.method, x.path, x.body); rec.Code != 403 || errorCode(rec.Body.Bytes()) != string(auth.CodeStepUpRequired) {
			e.Errorf("%s: %s %s: %d %s", what, x.method, x.path, rec.Code, rec.Body)
		}
	}
}

func TestStepUpOfADevice(t *testing.T) {
	e := newStepUpEnv(t)
	phone, in := e.phone("Work phone")
	if in.Me.StepUp == nil || !in.Me.StepUp.Available || in.Me.StepUp.ElevatedUntil != nil {
		t.Fatalf("%+v", in.Me.StepUp)
	}
	tablet, _ := e.phone("Tablet")
	e.refused("no elevation", phone)
	key := &client{t: t, h: phone.h, bearer: createKey(t, e.a, "admin", "admin")}
	e.call(key, "POST", elevationPath, map[string]any{"password": ownerPassword}, 403)
	e.call(e.a, "POST", elevationPath, map[string]any{"password": ownerPassword}, 403)

	// The same person is an admin of another organization.
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO memberships (org_id, user_id, role) SELECT $1, id, 'admin' FROM users WHERE email = $2`, e.bOrg, e.aMail); err != nil {
		t.Fatal(err)
	}
	elsewhere := *phone
	elsewhere.org = e.bOrg

	e.elevate(phone)
	for _, x := range stepUpOperations {
		if rec := phone.do(x.method, x.path, x.body); rec.Code == 401 || rec.Code == 403 || (rec.Code >= 500 && !strings.HasSuffix(x.path, "/candidates")) { // they come from ClickHouse, which is not there
			t.Errorf("elevated: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
	}
	for _, x := range freshOperations {
		if rec := phone.do(x.method, x.path, x.body); rec.Code != 403 || errorCode(rec.Body.Bytes()) != string(auth.CodeConfirmationRequired) {
			t.Errorf("elevated, but not confirmed: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
		if rec := e.confirmed(phone, x); rec.Code == 401 || rec.Code == 403 || rec.Code >= 500 {
			t.Errorf("confirmed: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
		if rec := key.do(x.method, x.path, x.body); rec.Code != 403 || errorCode(rec.Body.Bytes()) != "permission_denied" {
			t.Errorf("API key: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
	}
	e.refused("another device", tablet)
	e.refused("another organization", &elsewhere)
	for _, x := range stepUpOperations {
		if rec := key.do(x.method, x.path, x.body); rec.Code != 403 || errorCode(rec.Body.Bytes()) != "permission_denied" {
			t.Errorf("API key: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
	}
	if me := read[meJSON](e.setupEnv, e.call(phone, "GET", "/api/v1/auth/me", nil, 200)); me.StepUp == nil || me.StepUp.ElevatedUntil == nil {
		t.Fatalf("%+v", me.StepUp)
	}
	if b := e.call(e.a, "GET", "/api/v1/auth/me", nil, 200); strings.Contains(string(b), "step_up") {
		t.Fatalf("%s", b)
	}

	// The person ends it.
	e.call(phone, "DELETE", elevationPath, nil, 204)
	e.refused("ended", phone)

	// Its time is over.
	e.elevate(phone)
	if _, err := e.pool.Exec(t.Context(), `UPDATE device_elevations SET expires_at = now() - interval '1 minute' WHERE session_id = $1`, in.SessionID); err != nil {
		t.Fatal(err)
	}
	e.refused("expired", phone)

	// The device is revoked in a browser, and the other one signs out. A new sign-in starts without an elevation.
	e.elevate(phone)
	e.elevate(tablet)
	e.call(e.a, "DELETE", "/api/v1/sessions/"+in.SessionID, nil, 204)
	e.call(phone, "POST", "/api/v1/security/firewalls", map[string]any{"kind": "feed", "name": "x"}, 401)
	e.call(tablet, "POST", "/api/v1/auth/logout", nil, 204)
	e.call(tablet, "POST", "/api/v1/security/firewalls", map[string]any{"kind": "feed", "name": "x"}, 401)
	phone, _ = e.phone("Work phone")
	e.refused("after signing in again", phone)

	// A new password signs the devices out.
	e.elevate(phone)
	e.call(e.a, "POST", "/api/v1/auth/password", map[string]any{"current_password": ownerPassword, "new_password": "another long password"}, 204)
	e.call(phone, "POST", "/api/v1/security/firewalls", map[string]any{"kind": "feed", "name": "x"}, 401)
}

// A phone with an elevation sets up a firewall and blocks an address with it, and the audit log says so.
func TestBlockingFromAPhone(t *testing.T) {
	e := newStepUpEnv(t)
	phone, _ := e.phone("Work phone")
	e.elevate(phone)
	f := read[firewallJSON](e.setupEnv, e.call(phone, "POST", firewallsPath, map[string]any{"kind": "feed", "name": "Edge"}, 201))
	// The elevation stands for the password that a browser sends with every block.
	b := read[blockJSON](e.setupEnv, e.call(phone, "POST", blocksPath, blockBody(f.ID, map[string]any{"password": ""}), 201))
	e.call(phone, "DELETE", elevationPath, nil, 204)
	e.call(phone, "POST", blocksPath, blockBody(f.ID, map[string]any{"renew": true}), 403) // and a password in the request does not stand for it
	e.call(phone, "POST", blocksPath+"/"+b.ID+"/unblock", nil, 200)

	type event struct {
		Action  string         `json:"action"`
		Details map[string]any `json:"details"`
	}
	got := map[string]map[string]any{}
	for _, x := range read[struct{ Events []event }](e.setupEnv, e.call(e.a, "GET", "/api/v1/audit-log?limit=100", nil, 200)).Events {
		got[x.Action] = x.Details
	}
	for action, elevated := range map[string]any{"device.elevate": nil, "security.firewall.create": true, "security.block.create": true, "device.elevation_end": true, "security.block.end": nil} {
		d, ok := got[action]
		if !ok || d["device_name"] != "Work phone" || d["elevated"] != elevated {
			t.Errorf("%s: %v (found %v)", action, d, ok)
		}
	}
}

// A phone makes a key and an invitation: each with its own confirmation, which is good for one request and one organization.
func TestCredentialsFromAPhone(t *testing.T) {
	e := newStepUpEnv(t)
	phone, in := e.phone("Work phone")
	create := operation{"POST", "/api/v1/api-keys", map[string]any{"name": "from a phone", "role": "admin"}}
	got := read[stepUpJSON](e.setupEnv, e.call(phone, "POST", elevationPath, map[string]any{"password": ownerPassword, "request": "POST /api/v1/api-keys"}, 200))
	once := *phone
	once.confirmation = got.Confirmation
	if rec := once.do(create.method, create.path, create.body); rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if b := e.call(&once, create.method, create.path, create.body, 403); errorCode(b) != string(auth.CodeConfirmationRequired) {
		t.Fatalf("a second key with the same confirmation: %s", b)
	}
	if b := e.call(phone, "POST", "/api/v1/invitations", map[string]any{"email": "x@example.com", "role": "admin"}, 403); errorCode(b) != string(auth.CodeConfirmationRequired) {
		t.Fatalf("%s", b)
	}
	// Changing the password asks for nothing twice, and ends the elevation but not this session.
	if rec := e.confirmed(phone, operation{"POST", "/api/v1/auth/password", map[string]any{"new_password": "another long password"}}); rec.Code != 204 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	e.refused("after a new password", phone)
	e.call(e.a, "GET", "/api/v1/auth/me", nil, 401)

	var n int
	e.must(e.pool.QueryRow(t.Context(), `SELECT count(*) FROM audit_log WHERE action IN ('api_key.create', 'user.password_change')
		AND details->>'device_name' = 'Work phone' AND details->>'elevated' = 'true'`).Scan(&n))
	if n < 2 {
		t.Errorf("%d audit events name the device", n)
	}
	e.must(e.pool.QueryRow(t.Context(), `SELECT count(*) FROM device_confirmations WHERE session_id = $1`, in.SessionID).Scan(&n))
	if n != 0 {
		t.Errorf("%d confirmations left", n)
	}
}

func TestStepUpCountsWrongPasswords(t *testing.T) {
	e := newStepUpEnv(t)
	phone, _ := e.phone("Work phone")
	for range 10 { // OPENLOG_LOGIN_MAX_FAILURES
		if b := e.call(phone, "POST", elevationPath, map[string]any{"password": "wrong"}, 403); errorCode(b) != "wrong_password" {
			t.Fatalf("%s", b)
		}
	}
	e.call(phone, "POST", elevationPath, map[string]any{"password": ownerPassword}, 429)
	e.refused("after guessing", phone)
	e.call(phone, "GET", "/api/v1/auth/me", nil, 200) // it is still signed in, and the owner is not kept out
	e.call(e.a, "POST", "/api/v1/auth/password", map[string]any{"current_password": ownerPassword, "new_password": "another long password"}, 204)
}

// An operator's phone lets an organization use the scanner.
func TestScannerPermissionFromAPhone(t *testing.T) {
	e := newStepUpEnv(t)
	phone, _ := e.phone("Work phone")
	type meAnswer struct {
		Operator          bool `json:"operator"`
		ScannerPermission bool `json:"scanner_permission"`
	}
	if x := read[meAnswer](e.setupEnv, e.call(phone, "GET", "/api/v1/operator/me", nil, 200)); !x.Operator || !x.ScannerPermission {
		t.Fatalf("%+v", x)
	}
	if x := read[meAnswer](e.setupEnv, e.call(e.b, "GET", "/api/v1/operator/me", nil, 200)); x.Operator || x.ScannerPermission {
		t.Fatalf("%+v", x)
	}
	stranger := e.anyone()
	var bMail string
	e.must(e.pool.QueryRow(t.Context(), `SELECT u.email FROM users u JOIN memberships m ON m.user_id = u.id WHERE m.org_id = $1`, e.bOrg).Scan(&bMail))
	stranger.bearer = read[deviceLoginJSON](e.setupEnv, e.call(stranger, "POST", "/api/v1/auth/device",
		map[string]string{"email": bMail, "password": ownerPassword, "device_name": "x"}, 201)).Token
	e.elevate(stranger)
	e.call(stranger, "POST", "/api/v1/operator/orgs/"+e.bOrg+"/allow-scanner", map[string]any{"reason": "for myself"}, 403)

	e.elevate(phone)
	orgB := func() operator.OrgSummary {
		for _, o := range read[struct{ Organizations []operator.OrgSummary }](e.setupEnv, e.call(phone, "GET", "/api/v1/operator/orgs?limit=200", nil, 200)).Organizations {
			if o.OrgID == e.bOrg {
				return o
			}
		}
		t.Fatal("the organization is not in the list")
		return operator.OrgSummary{}
	}
	allowed := func() bool { return orgB().ScannerAllowed }
	if allowed() {
		t.Fatal("allowed already")
	}
	e.call(phone, "POST", "/api/v1/operator/orgs/"+e.bOrg+"/allow-scanner", map[string]any{"reason": "asked for it"}, 200)
	if !allowed() {
		t.Fatal("not allowed")
	}
	e.call(phone, "POST", "/api/v1/operator/orgs/"+e.bOrg+"/deny-scanner", map[string]any{"reason": "asked for it"}, 200)
	if allowed() {
		t.Fatal("still allowed")
	}
	// The reviewer is a permission of its own, and the list says it too.
	e.call(phone, "POST", "/api/v1/operator/orgs/"+e.bOrg+"/allow-reviewer", map[string]any{"reason": "asked for it"}, 200)
	if o := orgB(); !o.ReviewerAllowed || o.ScannerAllowed {
		t.Fatalf("%+v", o)
	}
	e.call(phone, "POST", "/api/v1/operator/orgs/"+e.bOrg+"/deny-reviewer", map[string]any{"reason": "asked for it"}, 200)
	if orgB().ReviewerAllowed {
		t.Fatal("still allowed")
	}
	var device string
	e.must(e.pool.QueryRow(t.Context(), `SELECT details->>'device_name' FROM audit_log WHERE org_id = $1 AND action = 'org.scanner.allow'`, e.bOrg).Scan(&device))
	if device != "Work phone" {
		t.Fatal(device)
	}
}

// The operator console from a phone: nothing without the step-up, not even the names of the organizations, and the support view of an
// organization ends with it.
func TestOperatorConsoleFromAPhone(t *testing.T) {
	e := newStepUpEnv(t)
	phone, in := e.phone("Work phone")
	org := "/api/v1/operator/orgs/" + e.bOrg
	reason := map[string]any{"reason": "asked for it"}

	// The owner of the other organization lets support in.
	e.call(e.b, "PUT", "/api/v1/orgs/current/support-access", map[string]any{"duration": "24h"}, 200)
	e.elevate(phone)
	type detail struct {
		Organization struct {
			Name  string
			State string
		}
	}
	if d := read[detail](e.setupEnv, e.call(phone, "GET", org, nil, 200)); d.Organization.Name == "" {
		t.Fatalf("%+v", d)
	}
	e.call(phone, "POST", org+"/suspend", map[string]any{"reason": "x"}, 400)
	e.call(phone, "POST", org+"/suspend", reason, 200)
	if d := read[detail](e.setupEnv, e.call(phone, "GET", org, nil, 200)); d.Organization.State != "suspended" {
		t.Fatalf("%+v", d)
	}
	e.call(phone, "POST", org+"/unsuspend", reason, 200)

	ss := read[struct{ ID string }](e.setupEnv, e.call(phone, "POST", org+"/support-sessions", reason, 201))
	view := *phone
	view.support = ss.ID
	if me := read[meJSON](e.setupEnv, e.call(&view, "GET", "/api/v1/auth/me", nil, 200)); me.Organization == nil || me.Organization.ID != e.bOrg || *me.Role != "viewer" {
		t.Fatalf("%+v", me)
	}
	e.call(&view, "PATCH", "/api/v1/orgs/current", map[string]any{"name": "taken"}, 403)
	e.call(phone, "POST", "/api/v1/operator/support-sessions/"+ss.ID+"/views", map[string]any{"path": "/hosts"}, 204)
	// It belongs to this phone.
	tablet, _ := e.phone("Tablet")
	e.elevate(tablet)
	other := *tablet
	other.support = ss.ID
	e.call(&other, "GET", "/api/v1/auth/me", nil, 403)

	// The phone is stolen after the ten minutes: the open support view is closed to it as well.
	if _, err := e.pool.Exec(t.Context(), `UPDATE device_elevations SET expires_at = now() - interval '1 minute' WHERE session_id = $1`, in.SessionID); err != nil {
		t.Fatal(err)
	}
	e.refused("expired", phone)
	if b := e.call(&view, "GET", "/api/v1/auth/me", nil, 403); errorCode(b) != string(auth.CodeStepUpRequired) {
		t.Fatalf("%s", b)
	}
	// Proving oneself again goes on with it.
	e.call(&view, "POST", elevationPath, map[string]any{"password": ownerPassword}, 200)
	e.call(&view, "GET", "/api/v1/auth/me", nil, 200)
	e.call(phone, "DELETE", "/api/v1/operator/support-sessions/"+ss.ID, nil, 200)
	e.call(&view, "GET", "/api/v1/auth/me", nil, 403)

	var device string
	e.must(e.pool.QueryRow(t.Context(), `SELECT details->>'device_name' FROM audit_log WHERE org_id = $1 AND action = 'org.suspend'`, e.bOrg).Scan(&device))
	if device != "Work phone" {
		t.Fatal(device)
	}

	// Somebody who is no operator gets nowhere, step-up or not.
	stranger := e.anyone()
	var bMail string
	e.must(e.pool.QueryRow(t.Context(), `SELECT u.email FROM users u JOIN memberships m ON m.user_id = u.id WHERE m.org_id = $1 AND m.role = 'owner'`, e.bOrg).Scan(&bMail))
	stranger.bearer = read[deviceLoginJSON](e.setupEnv, e.call(stranger, "POST", "/api/v1/auth/device",
		map[string]string{"email": bMail, "password": ownerPassword, "device_name": "x"}, 201)).Token
	e.elevate(stranger)
	e.call(stranger, "GET", org, nil, 403)
	e.call(stranger, "POST", org+"/suspend", reason, 403)
}
