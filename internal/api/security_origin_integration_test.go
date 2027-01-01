//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

func TestDMARCAndOriginAPI(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, quietLog()); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	email, tenant := uuid.NewString()+"@example.com", "org-"+uuid.NewString()
	if _, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Origin", OwnerEmail: email, OwnerPassword: ownerPassword}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM organizations WHERE tenant_id = $1`, tenant) })
	store := security.NewStore(pool, "")
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "")
	if err != nil {
		t.Fatal(err)
	}
	store.SetKeys(kr)
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	ok := func(c *client, method, path string, body any, want int, contains ...string) string {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		for _, x := range contains {
			if !strings.Contains(rec.Body.String(), x) {
				t.Fatalf("%s %s: no %s in %s", method, path, x, rec.Body)
			}
		}
		return rec.Body.String()
	}

	writer := &client{t: t, h: e.h, bearer: createKey(t, owner, "w", "findings_writer")}
	send := func(report string, contains string) {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/security/dmarc/reports", strings.NewReader(report))
		req.Header.Set("Authorization", "Bearer "+writer.bearer)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), contains) {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}

	// ---- DMARC ----
	const d = "/api/v1/security/dmarc"
	ok(owner, "GET", d, nil, 200, `"mailbox":null`, `"min_messages":10`, `"secrets_configured":true`, `"domains":[]`)
	box := map[string]any{"host": "IMAP.example.com", "username": "dmarc@example.com", "password": "app-password-1"}
	if body := ok(owner, "PUT", d+"/settings", map[string]any{"min_messages": 5, "mailbox": box}, 200, `"host":"imap.example.com"`, `"password_set":true`, `"folder":"INBOX"`); strings.Contains(body, "app-password") {
		t.Fatal("the password is shown")
	}
	delete(box, "password")
	ok(owner, "PUT", d+"/settings", map[string]any{"min_messages": 6, "mailbox": box}, 200, `"min_messages":6`) // keeps it
	box["host"] = "imap.example.org"
	ok(owner, "PUT", d+"/settings", map[string]any{"min_messages": 6, "mailbox": box}, 400, "enter the password")
	for _, host := range []string{"192.0.2.1", "imap.example.org:143", "https://x", "a b"} {
		ok(owner, "PUT", d+"/settings", map[string]any{"min_messages": 6, "mailbox": map[string]any{"host": host, "username": "u", "password": "p"}}, 400)
	}
	ok(owner, "POST", d+"/read", map[string]any{"from_start": true}, 202)
	end := time.Now().Add(-time.Hour).Unix()
	report := fmt.Sprintf(`<feedback><report_metadata><org_name>r</org_name><report_id>1</report_id><date_range><begin>%d</begin><end>%d</end></date_range></report_metadata>
<policy_published><domain>example.com</domain><p>none</p></policy_published><record><row><source_ip>192.0.2.9</source_ip><count>40</count><policy_evaluated><dkim>fail</dkim><spf>fail</spf></policy_evaluated></row></record></feedback>`, end-86400, end)
	ok(owner, "POST", d+"/reports", map[string]any{"x": 1}, 400)
	send(report, `"unproven_domains":["example.com"]`)
	if _, err := pool.Exec(ctx, `INSERT INTO security_scan_targets (org_id, kind, ref, name, interval_days, verified_at, created_at, updated_at)
		SELECT id, 'domain', 'example.com', 'example.com', 7, now(), now(), now() FROM organizations WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	send(report, `"added":1`)
	send(report, `"duplicate":1`)
	ok(owner, "GET", d, nil, 200, `"domain":"example.com"`, `"unauthorized":1`, `"policy":"none"`, `"current":true`)
	ok(owner, "GET", d+"/domains/example.com", nil, 200, `"address":"192.0.2.9"`, `"name":""`, `"messages":40`)
	ok(owner, "GET", d+"/domains/example.org", nil, 404)
	ok(owner, "POST", d+"/domains/example.com/allowed", map[string]any{"network": "0.0.0.0/0"}, 400)
	ok(owner, "POST", d+"/domains/example.org/allowed", map[string]any{"network": "192.0.2.9"}, 400)
	ok(owner, "POST", d+"/domains/example.com/allowed", map[string]any{"network": "192.0.2.9", "note": "list"}, 200, `"network":"192.0.2.9/32"`, `"allowed":true`, email)
	ok(owner, "POST", d+"/domains/example.com/allowed", map[string]any{"network": "192.0.2.9"}, 400)
	ok(owner, "DELETE", d+"/allowed/x", nil, 404)
	ok(owner, "PUT", d+"/settings", map[string]any{"min_messages": 5, "mailbox": nil}, 200, `"mailbox":null`)

	// ---- origin ----
	const o = "/api/v1/security/origin"
	ci := &client{t: t, h: e.h, bearer: createKey(t, owner, "ci", "build_writer")}
	sum := strings.Repeat("a", 64)
	ok(owner, "GET", o, nil, 200, `"state":"off"`, `"last_build_at":null`, `"paths":[]`)
	ok(owner, "PUT", o+"/settings", map[string]any{"state": "on", "paths": []string{"/opt/*/*"}}, 400, "no build has arrived")
	build := map[string]any{"job": "shop", "build": 41, "commit": "ABCDEF1234", "artifacts": []any{map[string]any{"path": "api", "sha256": sum}}}
	ok(ci, "POST", "/api/v1/security/builds", build, 200, `"build":"41"`, `"commit":"abcdef1234"`, `"artifacts":1`, `"sent_by":"ci"`)
	build["artifacts"] = []any{map[string]any{"image": "registry.example.com/api", "digest": "sha256:" + strings.Repeat("b", 64)}}
	ok(ci, "POST", "/api/v1/security/builds", build, 200, `"artifacts":2`) // another job of the same build
	build["artifacts"] = []any{map[string]any{"path": "a", "sha256": sum}, map[string]any{"path": "b", "sha256": ""}}
	ok(ci, "POST", "/api/v1/security/builds", build, 400, "artifacts[1]")
	ok(owner, "GET", "/api/v1/security/builds", nil, 200, `"total":1`)
	ok(owner, "PUT", o+"/settings", map[string]any{"state": "on", "paths": []string{"/opt/*/*"}}, 200, `"state":"on"`, `"builds":1`, `"image_prefixes":[]`)
	ok(owner, "POST", o+"/accept", map[string]any{"reason": "x"}, 400, "preview")
	ok(owner, "GET", o+"/programs?verdict=unknown,changed&host_id=h1&q=api", nil, 200, `"programs":[]`)
	ok(owner, "GET", o+"/programs?verdict=odd", nil, 400)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT action) FROM audit_log a JOIN organizations o ON o.id = a.org_id WHERE o.tenant_id = $1 AND action LIKE 'security.%'`, tenant).Scan(&n); err != nil || n != 6 {
		t.Fatalf("%d kinds of audit events (%v), want dmarc settings, read, upload and allow, build add, origin settings", n, err)
	}
}
