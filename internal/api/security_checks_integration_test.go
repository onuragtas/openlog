//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/checksync"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/tenant"
	"github.com/onuragtas/openlog/libs/release/customcheck"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/migrations"
)

// A person writes a check in the console, a host that proves itself takes it, tries it and reports, and the finding is there.
func TestCustomChecksEndToEnd(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := t.Context()
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-checks-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, quietLog()); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	email, tenantID := uuid.NewString()+"@example.com", "chk-"+uuid.NewString()
	if _, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenantID, OrgName: "Checks", OwnerEmail: email, OwnerPassword: ownerPassword}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		p, err := postgres.Open(context.Background(), postgres.Options{DSN: dsn, MaxConns: 1})
		if err == nil {
			_, _ = p.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenantID)
			p.Close()
		}
	})
	store := security.NewStore(pool, "")
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	admin := &client{t: t, h: e.h, bearer: createKey(t, owner, "automation", "admin")}
	reader := &client{t: t, h: e.h, bearer: createKey(t, owner, "viewer", "viewer")}

	ok := func(c *client, method, path string, body any, want int, into any) {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		if into != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
				t.Fatal(err)
			}
		}
	}

	// The host's side.
	licenses, err := tenant.ParseStatic("lic=" + tenantID)
	if err != nil {
		t.Fatal(err)
	}
	ids := hostidentity.NewVerifier(hostidentity.NewPGStore(pool), hostidentity.Options{Log: quietLog()})
	mux := http.NewServeMux()
	checksync.New(licenses, ids, store, nil, quietLog()).Register(mux)
	key, _ := wire.NewKey("db-host")
	send := func(k *wire.Key, in customcheck.Request, want int) *customcheck.Response {
		t.Helper()
		in.HostID, in.HostName = "db-host", "db-1"
		if in.Databases == nil {
			in.Databases = []customcheck.Database{{Name: "shop", Engine: "postgresql", RemoteSQL: true, Values: "shown"}}
		}
		body, _ := json.Marshal(in)
		req := httptest.NewRequest("POST", customcheck.Path, bytes.NewReader(body))
		req.Header.Set("openlog-license-key", "lic")
		if k != nil {
			sig, err := k.Sign(wire.Request{Method: "POST", Path: customcheck.Path, LicenseKey: "lic", BodySHA256: wire.BodyDigest(body)}, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set(wire.Header, sig)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("host: %d %s", rec.Code, rec.Body)
		}
		var out customcheck.Response
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return &out
	}
	send(nil, customcheck.Request{}, 403)
	send(key, customcheck.Request{}, 403) // proven, and not approved
	if _, err := pool.Exec(ctx, `UPDATE host_identities SET secrets_allowed = true WHERE host_id = 'db-host' AND org_id = (SELECT id FROM organizations WHERE tenant_id = $1)`, tenantID); err != nil {
		t.Fatal(err)
	}
	ids = hostidentity.NewVerifier(hostidentity.NewPGStore(pool), hostidentity.Options{Log: quietLog()})
	mux = http.NewServeMux()
	checksync.New(licenses, ids, store, nil, quietLog()).Register(mux)
	send(key, customcheck.Request{}, 200)
	thief, _ := wire.NewKey("db-host")
	send(thief, customcheck.Request{}, 403)

	q := map[string]any{"kind": "rows", "database": "shop", "sql": "SELECT id FROM wallet", "columns": []any{map[string]any{"name": "id"}}}
	def := map[string]any{"name": "Balance", "severity": "critical", "host_id": "db-host", "query": q}
	create := map[string]any{"id": "balance", "definition": def}
	ok(admin, "POST", "/api/v1/security/checks", create, 403, nil) // an API key writes no SQL, not even an admin's
	ok(reader, "GET", "/api/v1/security/checks", nil, 403, nil)
	ok(admin, "POST", "/api/v1/security/checks/tests", map[string]any{"host_id": "db-host", "query": q}, 403, nil)

	var test checkTestJSON
	ok(owner, "POST", "/api/v1/security/checks/tests", map[string]any{"host_id": "db-host", "query": q}, 202, &test)
	got := send(key, customcheck.Request{}, 200)
	if len(got.Tests) != 1 {
		t.Fatalf("%+v", got)
	}
	send(key, customcheck.Request{Tests: []customcheck.Result{{Check: got.Tests[0].ID, StartedAt: time.Now(), Status: "violated", RowCount: 1, Rows: []customcheck.Row{{Key: "k", Values: []string{"17"}}}}}}, 200)
	ok(owner, "GET", "/api/v1/security/checks/tests/"+test.ID, nil, 200, &test)
	if test.Status != "done" || test.Result == nil || test.Result.Rows[0].Values[0] != "17" {
		t.Fatalf("%+v", test)
	}

	var detail checkDetailJSON
	ok(owner, "POST", "/api/v1/security/checks", create, 201, &detail)
	if detail.State.Status != "waiting" || len(detail.Versions) != 1 {
		t.Fatalf("%+v", detail)
	}
	send(key, customcheck.Request{Results: []customcheck.Result{{Check: "balance", Version: 1, StartedAt: time.Now(), Status: "violated", RowCount: 1, Rows: []customcheck.Row{{Key: "k", Values: []string{"17"}}}}}}, 200)
	var list struct {
		Checks    []checkJSON `json:"checks"`
		CanManage bool        `json:"can_manage"`
	}
	ok(admin, "GET", "/api/v1/security/checks", nil, 200, &list)
	if list.CanManage || len(list.Checks) != 1 || list.Checks[0].State.Status != "violated" || list.Checks[0].OpenFindings != 1 {
		t.Fatalf("%+v", list)
	}
	// Off from anywhere, on only by a person.
	ok(admin, "PUT", "/api/v1/security/checks/balance/enabled", map[string]any{"enabled": false}, 204, nil)
	ok(admin, "PUT", "/api/v1/security/checks/balance/enabled", map[string]any{"enabled": true}, 403, nil)
	if got := send(key, customcheck.Request{}, 200); len(got.Checks) != 0 {
		t.Fatalf("switched off and still sent: %+v", got.Checks)
	}
	ok(owner, "PUT", "/api/v1/security/checks/balance/enabled", map[string]any{"enabled": true}, 204, nil)
	def["name"] = "Balance 2"
	ok(owner, "PUT", "/api/v1/security/checks/balance", map[string]any{"version": 1, "definition": def}, 200, &detail)
	ok(owner, "PUT", "/api/v1/security/checks/balance", map[string]any{"version": 1, "definition": def}, 409, nil)
	ok(owner, "POST", "/api/v1/security/checks/balance/restore", map[string]any{"version": 1}, 200, &detail)
	if detail.Version != 3 || detail.Definition.Name != "Balance" {
		t.Fatalf("%+v", detail)
	}
	ok(owner, "GET", "/api/v1/security/checks/templates", nil, 200, nil)
	ok(owner, "GET", "/api/v1/security/checks/hosts", nil, 200, nil)
	ok(owner, "DELETE", "/api/v1/security/checks/balance", nil, 204, nil)
	ok(owner, "GET", "/api/v1/security/checks/balance", nil, 404, nil)
}
