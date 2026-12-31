//go:build integration

package api

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

// A scanner's results through HTTP to a finding that an owner reads, acknowledges, accepts and revokes, on a real PostgreSQL.
func TestSecurityEndToEnd(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := t.Context()
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-security-test"})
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
	email, tenant := uuid.NewString()+"@example.com", "sec-"+uuid.NewString()
	if _, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Sec", OwnerEmail: email, OwnerPassword: ownerPassword}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		p, err := postgres.Open(context.Background(), postgres.Options{DSN: dsn, MaxConns: 1})
		if err == nil {
			_, _ = p.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
			p.Close()
		}
	})
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(security.NewStore(pool, ""))
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	scanner := &client{t: t, h: e.h, bearer: createKey(t, owner, "scanner", "findings_writer")}

	ok := func(c *client, method, path string, body any, want int) string {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	started := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	ok(scanner, "POST", "/api/v1/security/results", map[string]any{
		"run": map[string]any{"id": "1", "scanner": "nuclei", "scope": []string{"domain:example.com"}, "status": "complete", "started_at": started},
		"findings": []any{map[string]any{"rule_id": "open-admin", "severity": "high", "title": "<b>Admin page</b>", "future_field": 1,
			"subject": map[string]any{"type": "domain", "id": "example.com"}, "item": "443"}}}, 200)
	q := "/api/v1/security/results/sarif?scanner=semgrep&run_id=7&scope=repository:acme/shop&status=complete&started_at=" + started
	ok(scanner, "POST", q, map[string]any{"version": "2.1.0", "runs": []any{map[string]any{"tool": map[string]any{"driver": map[string]any{"name": "semgrep"}},
		"results": []any{map[string]any{"ruleId": "r", "level": "note", "message": map[string]any{"text": "m"}}}}}}, 200)

	type list struct {
		Total    int           `json:"total"`
		Findings []findingJSON `json:"findings"`
	}
	l := decode[list](t, owner.do("GET", "/api/v1/security/findings?status=open&sort=severity&limit=1", nil))
	if l.Total != 2 || len(l.Findings) != 1 || l.Findings[0].Title != "<b>Admin page</b>" {
		t.Fatalf("%+v", l)
	}
	f := l.Findings[0]
	if body := ok(owner, "GET", "/api/v1/security/findings/"+f.ID, nil, 200); !strings.Contains(body, `"host_verified":null`) {
		t.Fatal(body)
	}
	if body := ok(owner, "POST", "/api/v1/security/findings/status", map[string]any{"ids": []string{f.ID}, "status": "acknowledged"}, 200); !strings.Contains(body, f.ID) {
		t.Fatal(body)
	}
	me := decode[meJSON](t, owner.do("GET", "/api/v1/auth/me", nil))
	ex := "/api/v1/security/findings/" + f.ID + "/exception"
	in := map[string]any{"reason": "behind the VPN", "owner_user_id": me.User.ID}
	ok(owner, "POST", ex, in, 400) // no expiry
	in["expires_at"] = time.Now().Add(100 * 24 * time.Hour).Format(time.RFC3339)
	ok(owner, "POST", ex, in, 400)
	in["expires_at"] = time.Now().Add(30 * 24 * time.Hour).Format(time.RFC3339)
	created := decode[securityExceptionJSON](t, owner.do("POST", ex, in))
	ok(owner, "DELETE", "/api/v1/security/exceptions/"+created.ID, nil, 204)
	ok(owner, "DELETE", "/api/v1/security/exceptions/"+created.ID, nil, 409)
	ok(owner, "GET", "/api/v1/security/findings/not-an-id", nil, 404)
	for _, p := range []string{"rules", "settings", "scans", "exceptions?state=ended"} {
		ok(owner, "GET", "/api/v1/security/"+p, nil, 200)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT action) FROM audit_log a JOIN organizations o ON o.id = a.org_id WHERE o.tenant_id = $1 AND action LIKE 'security.%'`, tenant).Scan(&n); err != nil || n != 5 {
		t.Fatalf("%d kinds of audit events (%v), want ingest, view, acknowledge, exception create and revoke", n, err)
	}
}
