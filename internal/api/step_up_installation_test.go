package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
)

// The settings of the installation and what its operators do, from a device (D-181): refused with step_up_required and then allowed, by the
// checks of this package. Which actions of the matrix a device may do at all is the matter of internal/auth.

func TestOperatorOnADevice(t *testing.T) {
	env, fd, _, fs, _ := newPrivacyEnv(t)
	phone, _ := deviceLogin(t, env, "Work phone")
	incident := map[string]any{"kind": "incident", "title": "Delayed logs", "status": "investigating", "impact": "major"}
	calls := []struct {
		method, path string
		body         any
		want         int
	}{
		{"GET", "/api/v1/admin/status/incidents", nil, 200},
		{"POST", "/api/v1/admin/status/incidents", incident, 201},
		{"DELETE", "/api/v1/admin/status/incidents/nope", nil, 404},
		{"GET", "/api/v1/admin/org-deletions", nil, 200},
		{"GET", "/api/v1/admin/deletion-certificates", nil, 200},
		{"POST", "/api/v1/admin/orgs/tenant-b/deletion", map[string]any{"reason": "phishing"}, 202},
	}
	for _, x := range calls {
		if rec := phone.do(x.method, x.path, x.body); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeStepUpRequired) {
			t.Errorf("before: %s %s: %d %s", x.method, x.path, rec.Code, rec.Body)
		}
	}
	if len(fd.scheduled) != 0 || len(fs.incidents) != 0 {
		t.Fatal("a refused request changed something")
	}
	elevateDevice(t, phone)
	for _, x := range calls {
		if rec := phone.do(x.method, x.path, x.body); rec.Code != x.want {
			t.Errorf("after: %s %s: %d, want %d: %s", x.method, x.path, rec.Code, x.want, rec.Body)
		}
	}

	// Who is no operator is not asked for a password in vain.
	s := &Server{usage: &UsageDeps{Superadmin: func(string) bool { return false }}}
	p := &auth.Principal{Kind: auth.KindDevice, UserID: "u", OrgID: "o", TenantID: "t", Role: auth.RoleOwner, Email: "x@example.com", EmailVerified: true}
	if ae := s.operatorAccess(p, "no"); ae == nil || ae.code != "permission_denied" || ae.message != "no" {
		t.Errorf("%+v", ae)
	}
}

func TestInstallationOnADevice(t *testing.T) {
	// Where anybody can sign up, it is for the operators alone.
	e, f := newInstallationEnv(t, auth.Config{SignupEnabled: true}, config.Server{}, true)
	e.server.SetUsage(UsageDeps{Superadmin: func(m string) bool { return m == "owner@example.com" }})
	e.h = e.server.srv.Handler
	phone, _ := deviceLogin(t, &accountEnv{h: e.h}, "Work phone")

	const path = "/api/v1/installation/settings"
	if got := decode[installationJSON](t, phone.do("GET", path, nil)); !got.CanManage {
		t.Error("the console does not offer what only needs a step-up")
	}
	body := map[string]any{"heartbeat_url": secretPing}
	if rec := phone.do("PATCH", path, body); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeStepUpRequired) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := phone.do("POST", "/api/v1/installation/backup/key", nil); rec.Code != 403 {
		t.Fatalf("key: %d", rec.Code)
	}
	elevateDevice(t, phone)
	if rec := phone.do("PATCH", path, body); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := phone.do("POST", "/api/v1/installation/backup/key", nil); rec.Code >= 300 {
		t.Fatalf("key: %d %s", rec.Code, rec.Body)
	}
	if a := f.actors[0]; a.Device != "Work phone" || !a.Elevated || !a.Superadmin {
		t.Errorf("actor = %+v", a)
	}
}

// The refusals with words of their own pass the step-up on, for whoever has the role and for nobody else.
func TestAuthorizeOrKeepsTheStepUp(t *testing.T) {
	device := func(r auth.Role) *auth.Principal {
		return &auth.Principal{Kind: auth.KindDevice, UserID: "u", OrgID: "o", TenantID: "t", Role: r}
	}
	s := &Server{usage: &UsageDeps{}, diskSpace: &DiskSpaceDeps{}}
	for act, check := range map[auth.Action]func(p *auth.Principal) *apiError{
		auth.ActManageDiskSpace:   s.canManageDiskSpace,
		auth.ActManageQueryLimits: s.canManageQueryLimits,
		auth.ActSetUpScanner:      func(p *auth.Principal) *apiError { return authorizeOr(p, auth.ActSetUpScanner, "no") },
	} {
		stepUp := errors.Is(auth.Authorize(device(auth.RoleOwner), act), auth.ErrStepUpRequired)
		if ae := check(device(auth.RoleOwner)); ae.needsStepUp() != stepUp || offered(ae) != stepUp {
			t.Errorf("%s: owner: %+v", act, ae)
		}
		if ae := check(device(auth.RoleViewer)); ae == nil || ae.status != http.StatusForbidden || offered(ae) {
			t.Errorf("%s: viewer: %+v", act, ae)
		}
		if ae := check(&auth.Principal{Kind: auth.KindSession, UserID: "u", OrgID: "o", TenantID: "t", Role: auth.RoleOwner}); ae != nil {
			t.Errorf("%s: browser: %+v", act, ae)
		}
	}
}

func elevateDevice(t *testing.T, c *client) {
	t.Helper()
	if rec := c.do("POST", "/api/v1/auth/device/elevation", map[string]any{"password": ownerPassword}); rec.Code != 200 {
		t.Fatalf("elevation: %d %s", rec.Code, rec.Body)
	}
}

func errorCodeOf(t *testing.T, b []byte) string {
	t.Helper()
	var v struct{ Error struct{ Code string } }
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v.Error.Code
}
