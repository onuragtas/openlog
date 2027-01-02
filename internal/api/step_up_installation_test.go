package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
		rec := phone.do(x.method, x.path, x.body)
		if strings.HasSuffix(x.path, "/deletion") { // asked for each time
			if rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeConfirmationRequired) {
				t.Errorf("deletion without a proof of its own: %d %s", rec.Code, rec.Body)
			}
			rec = confirmedDevice(t, phone, x.method, x.path, x.body)
		}
		if rec.Code != x.want {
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
	// Where the backups go is asked for each time.
	target := map[string]any{"backup": map[string]any{"s3": map[string]any{"url": "https://s3.example.com/b/"}}}
	if rec := phone.do("PATCH", path, target); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeConfirmationRequired) {
		t.Fatalf("target: %d %s", rec.Code, rec.Body)
	}
	if rec := phone.do("PATCH", path, map[string]any{"backup": map[string]any{"recipients": []string{}}}); rec.Code != 403 {
		t.Fatalf("recipients: %d %s", rec.Code, rec.Body)
	}
	if rec := confirmedDevice(t, phone, "PATCH", path, target); rec.Code != 200 {
		t.Fatalf("target: %d %s", rec.Code, rec.Body)
	}
	if a := f.actors[0]; a.Device != "Work phone" || !a.Elevated || !a.Superadmin {
		t.Errorf("actor = %+v", a)
	}
}

func TestOwnDataOnADevice(t *testing.T) {
	env, fd, _, _, m := newPrivacyEnv(t)
	phone, _ := deviceLogin(t, env, "Work phone")
	for _, path := range []string{"/api/v1/account/privacy", "/api/v1/account/data-exports"} {
		if rec := phone.do("GET", path, nil); rec.Code != 200 {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	for _, path := range []string{"/api/v1/data-exports", "/api/v1/data-exports/e-own/download", "/api/v1/data-exports/e-mine/download"} {
		if rec := phone.do("GET", path, nil); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeStepUpRequired) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	elevateDevice(t, phone)
	for path, want := range map[string]int{"/api/v1/data-exports": 200, "/api/v1/data-exports/e-own/download": 200,
		"/api/v1/data-exports/e-mine/download": 200, "/api/v1/data-exports/e-other/download": 404} {
		if rec := phone.do("GET", path, nil); rec.Code != want {
			t.Errorf("%s: %d, want %d", path, rec.Code, want)
		}
	}
	// The proof of the request stands for the password in the body.
	const del = "/api/v1/orgs/current/deletion"
	body := map[string]any{"confirm_name": "Org A"}
	if rec := phone.do("POST", del, body); rec.Code != 403 || errorCodeOf(t, rec.Body.Bytes()) != string(auth.CodeConfirmationRequired) {
		t.Errorf("deletion: %d %s", rec.Code, rec.Body)
	}
	if rec := confirmedDevice(t, phone, "POST", del, body); rec.Code != 202 || len(fd.scheduled) != 1 || fd.scheduled[0].OrgID != m.Org.ID {
		t.Errorf("deletion: %d %s", rec.Code, rec.Body)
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

// confirmedDevice sends a request with a proof for it alone.
func confirmedDevice(t *testing.T, c *client, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	rec := c.do("POST", "/api/v1/auth/device/elevation", map[string]any{"password": ownerPassword, "request": method + " " + path})
	if rec.Code != 200 {
		t.Fatalf("confirmation: %d %s", rec.Code, rec.Body)
	}
	proof := decode[map[string]any](t, rec)["confirmation"].(string)
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+c.bearer)
	r.Header.Set(auth.HeaderConfirmation, proof)
	out := httptest.NewRecorder()
	c.h.ServeHTTP(out, r)
	return out
}

func errorCodeOf(t *testing.T, b []byte) string {
	t.Helper()
	var v struct{ Error struct{ Code string } }
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v.Error.Code
}
