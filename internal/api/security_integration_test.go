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
	// The sensor of a host, as ingest and the engine leave it (D-163).
	if _, err := pool.Exec(ctx, `INSERT INTO security_sensors (org_id, host_id, host_name, first_contact_at, last_contact_at, status, status_at, learning_since)
		SELECT id, 'h1', 'web-1', now() - interval '8 days', now(), '{"version":"1.0.0","files":true,"processes":false,"connections":true,"reason":"<b>"}', now(), now() - interval '8 days'
		FROM organizations WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO security_outbound_seen (org_id, host_id, program, destination, port, first_seen, last_seen)
		SELECT id, 'h1', '/opt/app', '203.0.113.7', 443, now(), now() FROM organizations WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if body := ok(owner, "GET", "/api/v1/security/sensors?q=WEB", nil, 200); !strings.Contains(body, `"state":"degraded"`) || !strings.Contains(body, `"total":1`) {
		t.Fatal(body)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO security_posture (org_id, host_id, check_name, seen_at, reported_at, complete_at, error, notes)
		SELECT org_id, 'h1', 'ssh', now(), now(), NULL, 'no access', '["seen"]' FROM security_sensors WHERE host_id = 'h1'`); err != nil {
		t.Fatal(err)
	}
	if body := ok(owner, "GET", "/api/v1/security/sensors/h1", nil, 200); !strings.Contains(body, `"checks":[{"check":"ssh"`) || !strings.Contains(body, `"completed_at":null,"error":"no access","notes":["seen"],"open_findings":0`) {
		t.Fatal(body)
	}
	ok(owner, "GET", "/api/v1/security/sensors/h2", nil, 404)
	ok(scanner, "GET", "/api/v1/security/sensors", nil, 403)
	ok(scanner, "GET", "/api/v1/security/outbound", nil, 403)
	ok(owner, "GET", "/api/v1/security/events", nil, 400) // no host
	ok(owner, "GET", "/api/v1/security/events?host_id=h1&q=203.0.113.7", nil, 200)
	member := &client{t: t, h: e.h, bearer: createKey(t, owner, "member", "member")}
	ok(member, "GET", "/api/v1/security/events?host_id=h1", nil, 403)
	if body := ok(owner, "GET", "/api/v1/security/outbound", nil, 200); !strings.Contains(body, `"program":"/opt/app"`) || !strings.Contains(body, `"alerts_enabled":true,"hosts_learned":1,"hosts_learning":0,"hosts_learning_udp":0,"learned_counts":true`) {
		t.Fatal(body)
	}
	// A decision about UDP alone is one of its own, and leaves what was seen over TCP open.
	udp := map[string]any{"rules": []any{map[string]any{"host_id": "h1", "program": "/opt/app", "destination": "203.0.113.7", "port": 443, "protocol": "udp", "decision": "allow"}}}
	only := decode[struct {
		Rules     []outboundRuleJSON
		Proposals []any
	}](t, owner.do("POST", "/api/v1/security/outbound/rules", udp))
	if len(only.Rules) != 1 || only.Rules[0].Protocol != "udp" || only.Rules[0].Destination != "203.0.113.7" || len(only.Proposals) != 1 {
		t.Fatalf("%+v", only)
	}
	ok(owner, "DELETE", "/api/v1/security/outbound/rules/"+only.Rules[0].ID, nil, 204)
	udp["rules"].([]any)[0].(map[string]any)["protocol"] = "sctp"
	ok(owner, "POST", "/api/v1/security/outbound/rules", udp, 400)
	allow := map[string]any{"rules": []any{map[string]any{"host_id": "h1", "program": "/opt/app", "destination": "203.0.113.0/24", "port": 443, "decision": "allow"}}}
	out := decode[struct {
		Rules     []outboundRuleJSON
		Proposals []any
	}](t, owner.do("POST", "/api/v1/security/outbound/rules", allow))
	if len(out.Rules) != 1 || len(out.Proposals) != 0 || out.Rules[0].CreatedByEmail != email {
		t.Fatalf("%+v", out)
	}
	ok(owner, "POST", "/api/v1/security/outbound/rules", map[string]any{"rules": []any{map[string]any{"program": "/x", "destination": "example.com", "port": 1, "decision": "allow"}}}, 400)
	ok(owner, "PUT", "/api/v1/security/outbound/alerts", map[string]any{"enabled": true}, 204)
	ok(owner, "DELETE", "/api/v1/security/outbound/rules/"+out.Rules[0].ID, nil, 204)
	ok(owner, "DELETE", "/api/v1/security/outbound/rules/"+out.Rules[0].ID, nil, 404)
	ok(owner, "POST", "/api/v1/security/sensors/h1/baseline", nil, 204)
	ok(owner, "DELETE", "/api/v1/security/sensors/h1", nil, 204)
	ok(owner, "DELETE", "/api/v1/security/sensors/h1", nil, 404)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT action) FROM audit_log a JOIN organizations o ON o.id = a.org_id WHERE o.tenant_id = $1 AND action LIKE 'security.%'`, tenant).Scan(&n); err != nil || n != 10 {
		t.Fatalf("%d kinds of audit events (%v), want ingest, view, acknowledge, exception create and revoke, outbound allow, alerts and delete, baseline and forget", n, err)
	}
}
