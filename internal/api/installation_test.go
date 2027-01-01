package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/heartbeat"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/sysnotice"
	"github.com/onuragtas/openlog/internal/updatereq"
)

const secretPing = "https://hc.example.com/ping/secret-id"

type fakeInstallation struct {
	stored  serversettings.Stored
	changes []map[string]any
	actors  []serversettings.Actor
	states  map[string]any
	pinged  []string
	pingErr error
	orgID   string
	shared  bool
}

func (f *fakeInstallation) Get(context.Context) (serversettings.Stored, error) { return f.stored, nil }
func (f *fakeInstallation) Update(_ context.Context, a serversettings.Actor, fn func(*serversettings.Stored) (map[string]any, error)) (serversettings.Stored, error) {
	next := f.stored
	changed, err := fn(&next)
	if err != nil {
		return f.stored, err
	}
	f.stored, f.changes, f.actors = next, append(f.changes, changed), append(f.actors, a)
	return next, nil
}
func (f *fakeInstallation) Organization(_ context.Context, s serversettings.Stored) (string, string, bool, error) {
	if s.NoticeOrgID != "" {
		return s.NoticeOrgID, "Chosen", true, nil
	}
	return f.orgID, "Org A", true, nil
}
func (f *fakeInstallation) Channels(context.Context, string) ([]sysnotice.Channel, error) {
	return []sysnotice.Channel{{ID: "ch-1", Name: "Ops", Type: "slack", Enabled: true}}, nil
}
func (f *fakeInstallation) state(_ context.Context, key string, dst any) (bool, error) {
	v, ok := f.states[key]
	if !ok {
		return false, nil
	}
	b, _ := json.Marshal(v)
	return true, json.Unmarshal(b, dst)
}

func newInstallationEnv(t *testing.T, cfg auth.Config, env config.Server, key bool) (*updatesEnv, *fakeInstallation) {
	t.Helper()
	e := newUpdatesEnv(t, sessionAuthn, cfg)
	kr := &secrets.Keyring{}
	if key {
		var err error
		if kr, err = secrets.NewKeyring(base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))), ""); err != nil {
			t.Fatal(err)
		}
	}
	f := &fakeInstallation{states: map[string]any{}}
	e.versions.info.Updater = json.RawMessage(`{"engine":"compose","mode":"auto","state":"up_to_date","schedule":{"interval":"1h0m0s","interval_fixed":false,"window_fixed":true},"maintenance_window":{"spec":"sun 02:00-03:00"}}`)
	e.server.SetInstallation(InstallationDeps{Env: env, Keys: kr, Store: f, Notices: f, Backups: e.queue, State: f.state,
		Ping:   func(_ context.Context, u string) error { f.pinged = append(f.pinged, u); return f.pingErr },
		Shared: func(context.Context) (bool, error) { return f.shared, nil }})
	e.h = e.server.srv.Handler
	return e, f
}

func TestInstallationSettings(t *testing.T) {
	const path = "/api/v1/installation/settings"
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	f.orgID = decode[orgJSON](t, owner.do(http.MethodGet, "/api/v1/orgs/current", nil)).ID

	got := decode[installationJSON](t, owner.do(http.MethodGet, path, nil))
	if !got.CanManage || got.Heartbeat.Set || !got.Backup.Enabled || got.Backup.At != "02:30" || got.Backup.Available || !got.Notices.Here ||
		got.Updater == nil || got.Updater.IntervalSource != "default" || got.Updater.WindowSource != "environment" || got.Updater.MaintenanceWindow != "sun 02:00-03:00" {
		t.Fatalf("defaults = %+v %+v", got, got.Updater)
	}

	rec := owner.do(http.MethodPatch, path, map[string]any{"heartbeat_url": secretPing, "notices": map[string]any{"channel_ids": []string{"ch-1"}},
		"backup":  map[string]any{"at": "04:15", "keep_days": 14, "s3": map[string]any{"url": "https://s3.example.com/b/", "access_key_id": "AK", "secret_access_key": "s3-secret"}},
		"updater": map[string]any{"interval": "30m"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body)
	}
	got = decode[installationJSON](t, rec)
	if !got.Heartbeat.Set || got.Heartbeat.Host != "hc.example.com" || got.Heartbeat.Source != "console" || got.Backup.At != "04:15" || got.Backup.KeepDays != 14 ||
		got.Backup.S3 == nil || !got.Backup.S3.SecretSet || got.Updater.Interval != "30m" || len(got.Notices.ChannelIDs) != 1 {
		t.Fatalf("after patch = %s", rec.Body)
	}
	stored, _ := json.Marshal(f.stored)
	change, _ := json.Marshal(f.changes)
	for what, s := range map[string]string{"response": rec.Body.String(), "stored document": string(stored), "audit entry": string(change)} {
		if strings.Contains(s, "secret-id") || strings.Contains(s, "s3-secret") {
			t.Errorf("a secret is in the %s: %s", what, s)
		}
	}
	if f.actors[0].Email != "owner@example.com" || f.actors[0].OrgID != f.orgID {
		t.Errorf("actor = %+v", f.actors[0])
	}

	// A new address asks for the secret again, and a refused change changes nothing.
	for name, body := range map[string]map[string]any{
		"secret key again": {"backup": map[string]any{"s3": map[string]any{"url": "https://evil.example.net/b/", "access_key_id": "AK"}}},
		"heartbeat_url":    {"heartbeat_url": "ftp://hc.example.com/x"},
		"channel":          {"notices": map[string]any{"channel_ids": []string{"somebody-elses"}}},
		"backup.at":        {"backup": map[string]any{"at": "25:00"}},
		"keep_days":        {"backup": map[string]any{"keep_days": 0}},
		"interval":         {"updater": map[string]any{"interval": "1s"}},
		"nothing":          {},
	} {
		if rec := owner.do(http.MethodPatch, path, body); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), name) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := owner.do(http.MethodPatch, path, map[string]any{"updater": map[string]any{"maintenance_window": ""}}); rec.Code != http.StatusConflict ||
		!strings.Contains(rec.Body.String(), "OPENLOG_UPDATER_MAINTENANCE_WINDOW") {
		t.Errorf("window fixed by the environment: %d %s", rec.Code, rec.Body)
	}
	if len(f.changes) != 1 {
		t.Errorf("%d changes", len(f.changes))
	}
	if rec := owner.do(http.MethodPatch, path, map[string]any{"backup": map[string]any{"s3": nil}, "heartbeat_url": ""}); rec.Code != http.StatusOK ||
		f.stored.BackupS3 != nil || f.stored.HeartbeatURL != "" {
		t.Errorf("remove: %d %s", rec.Code, rec.Body)
	}
}

func TestInstallationEnvironmentWins(t *testing.T) {
	days := 30
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{HeartbeatURL: "https://env.example.com/env-secret", Backup: config.Backup{KeepDays: &days}}, false)
	owner := e.login(t, "owner@example.com", ownerPassword)
	rec := owner.do(http.MethodGet, "/api/v1/installation/settings", nil)
	got := decode[installationJSON](t, rec)
	if got.Heartbeat.Source != "environment" || got.Heartbeat.Host != "env.example.com" || got.Backup.Sources["keep_days"] != "environment" || got.Backup.KeepDays != 30 ||
		strings.Contains(rec.Body.String(), "env-secret") {
		t.Fatalf("%s", rec.Body)
	}
	for name, body := range map[string]map[string]any{
		"OPENLOG_HEARTBEAT_URL":    {"heartbeat_url": secretPing},
		"OPENLOG_BACKUP_KEEP_DAYS": {"backup": map[string]any{"keep_days": 3}},
		"OPENLOG_SECRETS_KEY":      {"backup": map[string]any{"s3": map[string]any{"url": "https://s3.example.com/b/", "access_key_id": "AK", "secret_access_key": "x"}}},
	} {
		if rec := owner.do(http.MethodPatch, "/api/v1/installation/settings", body); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), name) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if len(f.changes) != 0 {
		t.Errorf("changes = %v", f.changes)
	}
}

func TestInstallationAccess(t *testing.T) {
	const path = "/api/v1/installation/settings"
	// Where anybody can sign up, an organization's owner does not run the server.
	e, _ := newInstallationEnv(t, auth.Config{SignupEnabled: true}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	for _, c := range [][2]string{{http.MethodGet, path}, {http.MethodPatch, path}, {http.MethodPost, "/api/v1/installation/heartbeat/test"},
		{http.MethodPost, "/api/v1/installation/backup/run"}} {
		if rec := owner.do(c[0], c[1], map[string]any{}); rec.Code != http.StatusForbidden {
			t.Errorf("owner with sign-up enabled: %s %s = %d", c[0], c[1], rec.Code)
		}
	}
	e.server.SetUsage(UsageDeps{Superadmin: func(m string) bool { return m == "owner@example.com" }})
	e.h = e.server.srv.Handler
	if rec := owner.do(http.MethodGet, path, nil); rec.Code != http.StatusOK {
		t.Errorf("superadmin: %d %s", rec.Code, rec.Body)
	}

	s := e.server
	if s.installationReadable(&auth.Principal{Kind: auth.KindDevice, Email: "someone@example.com", EmailVerified: true, Role: auth.RoleOwner}) ||
		!s.installationReadable(&auth.Principal{Kind: auth.KindDevice, Email: "owner@example.com", EmailVerified: true, Role: auth.RoleViewer}) {
		t.Error("with sign-up enabled a device reads for superadmins only")
	}
	e, _ = newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	s = e.server
	if !s.installationReadable(&auth.Principal{Kind: auth.KindDevice, OrgID: "o", TenantID: "t", Role: auth.RoleAdmin}) || s.installationReadable(&auth.Principal{Kind: auth.KindDevice, OrgID: "o", TenantID: "t", Role: auth.RoleMember}) ||
		s.installationReadable(&auth.Principal{Kind: auth.KindAPIKey, OrgID: "o", TenantID: "t", Role: auth.RoleAdmin}) {
		t.Error("a device of an admin reads, a member's and an API key do not")
	}
}

// A backup holds the data of every organization, so on a server with more than one the admin of one does not decide where it goes.
func TestInstallationOfSeveralOrganizations(t *testing.T) {
	const path = "/api/v1/installation/settings"
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	body := map[string]any{"backup": map[string]any{"keep_days": 3}}
	if rec := owner.do(http.MethodPatch, path, body); rec.Code != http.StatusOK {
		t.Fatalf("one organization: %d %s", rec.Code, rec.Body)
	}
	f.shared = true
	for _, c := range [][2]string{{http.MethodGet, path}, {http.MethodPatch, path}, {http.MethodPost, "/api/v1/installation/heartbeat/test"},
		{http.MethodPost, "/api/v1/installation/backup/run"}} {
		if rec := owner.do(c[0], c[1], body); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "more than one organization") {
			t.Errorf("owner: %s %s = %d %s", c[0], c[1], rec.Code, rec.Body)
		}
	}
	e.server.SetUsage(UsageDeps{Superadmin: func(m string) bool { return m == "owner@example.com" }})
	owner.h = e.server.srv.Handler
	if rec := owner.do(http.MethodPatch, path, body); rec.Code != http.StatusOK {
		t.Errorf("superadmin: %d %s", rec.Code, rec.Body)
	}
	if got := decode[installationJSON](t, owner.do(http.MethodGet, path, nil)); !got.CanManage {
		t.Error("a superadmin cannot manage")
	}
}

// Closing sign-up in the console on a server that the environment opened. Two instances share the store, as two api replicas do.
func TestCloseSignup(t *testing.T) {
	const path = "/api/v1/installation/settings"
	e, f := newInstallationEnv(t, auth.Config{SignupEnabled: true}, config.Server{}, true)
	mailer := &captureMailer{}
	second := auth.NewService(e.st, auth.Config{CookieSecure: true, SignupEnabled: true, RequireEmailVerification: true, Mailer: mailer, PublicURL: "https://ol.example"}, quietLog())
	gate := func(context.Context) (bool, error) { return f.stored.SignupClosed, nil }
	e.svc.SetSignupGate(gate)
	second.SetSignupGate(gate)
	s2 := New(config.API{QueryTimeout: time.Second, MaxRows: 10}, e.server.db, second, quietLog(), nil)
	s2.SetAccounts(second)
	one, two := &client{t: t, h: e.h}, &client{t: t, h: s2.srv.Handler}
	signup := func(c *client, mail string) int {
		return c.do(http.MethodPost, "/api/v1/auth/signup", map[string]string{"email": mail, "password": ownerPassword, "organization_name": "Org"}).Code
	}
	if code := signup(two, "before@example.net"); code != http.StatusCreated {
		t.Fatalf("open: %d", code)
	}
	owner := e.login(t, "owner@example.com", ownerPassword)
	if rec := owner.do(http.MethodPatch, path, map[string]any{"signup_open": false}); rec.Code != http.StatusForbidden || f.stored.SignupClosed {
		t.Fatalf("an organization owner who runs nothing closed sign-up: %d", rec.Code)
	}
	e.server.SetUsage(UsageDeps{Superadmin: func(m string) bool { return m == "owner@example.com" }})
	e.h = e.server.srv.Handler
	owner.h, one.h = e.h, e.h
	if rec := owner.do(http.MethodPatch, path, map[string]any{"signup_open": false}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"signup":{"open":false,"allowed":true}`) {
		t.Fatalf("close: %d %s", rec.Code, rec.Body)
	}
	for name, c := range map[string]*client{"first instance": one, "second instance": two} {
		if code := signup(c, "after@example.net"); code != http.StatusForbidden {
			t.Errorf("%s accepts a sign-up: %d", name, code)
		}
		if body := c.do(http.MethodGet, "/api/v1/auth/config", nil).Body.String(); !strings.Contains(body, `"signup_enabled":false`) {
			t.Errorf("%s still offers sign-up: %s", name, body)
		}
	}
	// Who signed up before may still confirm the address.
	if rec := two.do(http.MethodPost, "/api/v1/auth/verify-email", map[string]string{"token": mailer.token(t)}); rec.Code != http.StatusNoContent {
		t.Errorf("verification after closing: %d %s", rec.Code, rec.Body)
	}
	// Closing does not turn the strangers' organizations into operators.
	e.server.SetUsage(UsageDeps{})
	owner.h = e.server.srv.Handler
	if rec := owner.do(http.MethodGet, path, nil); rec.Code != http.StatusForbidden {
		t.Errorf("an organization owner reads the server settings after closing: %d", rec.Code)
	}
	f.stored.SignupClosed = false
	if code := signup(one, "again@example.net"); code != http.StatusCreated {
		t.Errorf("opened again: %d", code)
	}
	// A setting that cannot be read closes the door.
	second.SetSignupGate(func(context.Context) (bool, error) { return false, errors.New("down") })
	if code := signup(two, "blind@example.net"); code == http.StatusCreated {
		t.Error("signed up although nobody knows whether that is allowed")
	}
}

func TestOpenSignupNeedsTheEnvironment(t *testing.T) {
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	rec := owner.do(http.MethodPatch, "/api/v1/installation/settings", map[string]any{"signup_open": true})
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "OPENLOG_SIGNUP_ENABLED") || len(f.changes) != 0 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := owner.do(http.MethodPost, "/api/v1/auth/signup", map[string]string{"email": "x@example.net", "password": ownerPassword, "organization_name": "X"}); rec.Code != http.StatusForbidden {
		t.Fatalf("signup: %d", rec.Code)
	}
}

func TestBackupEncryptionSettings(t *testing.T) {
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	rec := owner.do(http.MethodPost, "/api/v1/installation/backup/key", nil)
	key := decode[map[string]string](t, rec)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(key["public_key"], "age1") || !strings.Contains(key["key_file"], key["private_key"]) {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	patch := func(v map[string]any) (int, string) {
		rec := owner.do(http.MethodPatch, "/api/v1/installation/settings", map[string]any{"backup": v})
		return rec.Code, rec.Body.String()
	}
	if code, body := patch(map[string]any{"recipients": []string{key["private_key"]}}); code != http.StatusBadRequest || strings.Contains(body, key["private_key"]) || !strings.Contains(body, "private key") {
		t.Errorf("the private key: %d %s", code, body)
	}
	// An updater from before encryption would go on writing plain files.
	f.states[backup.StateKey] = backup.State{Enabled: true}
	if code, body := patch(map[string]any{"recipients": []string{key["public_key"]}}); code != http.StatusConflict || !strings.Contains(body, "older") {
		t.Errorf("an old updater: %d %s", code, body)
	}
	f.states[backup.StateKey] = backup.State{Enabled: true, CanEncrypt: true, TestEnabled: true, TestError: "pg_restore exited 1", TestFile: "daily-x.dump"}
	if code, body := patch(map[string]any{"recipients": []string{key["public_key"]}, "restore_test": true}); code != http.StatusOK {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := patch(map[string]any{"security_logs": true}); code != http.StatusBadRequest || !strings.Contains(body, "S3") {
		t.Errorf("logs without a target: %d %s", code, body)
	}
	if code, body := patch(map[string]any{"security_logs": true, "s3": map[string]any{"url": "https://s3.example.com/b/"}}); code != http.StatusOK {
		t.Errorf("logs with a target: %d %s", code, body)
	}
	rec = owner.do(http.MethodGet, "/api/v1/installation/settings", nil)
	b := decode[installationJSON](t, rec).Backup
	if len(b.Recipients) != 1 || b.Recipients[0] != key["public_key"] || b.Sources["recipients"] != "console" || !b.SecurityLogs.Enabled || !strings.Contains(b.RestoreTest.Warning, "pg_restore exited 1") ||
		strings.Contains(rec.Body.String(), key["private_key"]) {
		t.Errorf("%s", rec.Body)
	}
	if code, _ := patch(map[string]any{"recipients": []string{}}); code != http.StatusOK {
		t.Error("encryption cannot be switched off")
	}
}

func TestInstallationActions(t *testing.T) {
	e, f := newInstallationEnv(t, auth.Config{}, config.Server{}, true)
	owner := e.login(t, "owner@example.com", ownerPassword)
	test := func() (int, string) {
		rec := owner.do(http.MethodPost, "/api/v1/installation/heartbeat/test", nil)
		return rec.Code, rec.Body.String()
	}
	if code, body := test(); code != http.StatusConflict || !strings.Contains(body, "no heartbeat address") {
		t.Errorf("without an address: %d %s", code, body)
	}
	owner.do(http.MethodPatch, "/api/v1/installation/settings", map[string]any{"heartbeat_url": secretPing})
	f.states[heartbeat.StateKey] = heartbeat.State{Problem: "writes fail"}
	if code, body := test(); code != http.StatusOK || !strings.Contains(body, `"ok":true`) || !strings.Contains(body, "writes fail") || f.pinged[0] != secretPing {
		t.Errorf("test: %d %s %v", code, body, f.pinged)
	}
	f.pingErr = errors.New("the service answered HTTP 404")
	if code, body := test(); code != http.StatusOK || !strings.Contains(body, `"ok":false`) || !strings.Contains(body, "404") || strings.Contains(body, "secret-id") {
		t.Errorf("failed test: %d %s", code, body)
	}

	run := func() (int, string) {
		rec := owner.do(http.MethodPost, "/api/v1/installation/backup/run", nil)
		return rec.Code, rec.Body.String()
	}
	if code, body := run(); code != http.StatusConflict || !strings.Contains(body, "does not run") {
		t.Errorf("without an updater: %d %s", code, body)
	}
	_ = e.queue.PutHeartbeat(context.Background(), updatereq.Heartbeat{Engine: "compose", PollSeconds: 10, PolledAt: time.Now()})
	if code, body := run(); code != http.StatusAccepted {
		t.Errorf("run: %d %s", code, body)
	}
	if code, _ := run(); code != http.StatusTooManyRequests {
		t.Errorf("second run: %d", code)
	}
	req, _ := e.queue.Claim(context.Background())
	_ = e.queue.Finish(context.Background(), req.ID, updatereq.StateDone, "daily-x.dump (10 bytes)")
	ago := time.Now().Add(-72 * time.Hour)
	f.states[backup.StateKey] = backup.State{Enabled: true, LastSuccessAt: &ago, LastFile: "daily-old.dump", Error: "pg_dump exited 1"}
	got := decode[installationJSON](t, owner.do(http.MethodGet, "/api/v1/installation/settings", nil)).Backup
	if !got.Available || got.LastRequest == nil || got.LastRequest.State != "done" || !strings.Contains(got.Warning, "pg_dump exited 1") || got.LastFile != "daily-old.dump" {
		t.Errorf("backup = %+v", got)
	}
}
