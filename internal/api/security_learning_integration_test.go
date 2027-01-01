//go:build integration

package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

type keepSender struct{ last notify.Event }

func (k *keepSender) Send(_ context.Context, _ notify.Target, ev notify.Event, _ string) notify.Result {
	k.last = ev
	return notify.Result{StatusCode: 200}
}

func TestLearningAPI(t *testing.T) {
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
	email, tenant := uuid.NewString()+"@example.com", "learn-"+uuid.NewString()
	if _, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Learn", OwnerEmail: email, OwnerPassword: ownerPassword}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM organizations WHERE tenant_id = $1`, tenant) })
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)), "")
	if err != nil {
		t.Fatal(err)
	}
	store, sender := security.NewStore(pool, ""), &keepSender{}
	s := New(config.API{QueryTimeout: time.Second, MaxRows: 1000}, query.New(&recordingConn{}, "openlog", time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	s.SetAlerts(alert.NewManager(alert.NewPGStore(pool), alert.ManagerOptions{Keys: kr, Sender: sender, TestNote: store.TestNote}))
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
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, tenant); err != nil {
			t.Fatal(err)
		}
	}
	// As the engine leaves it for a host that has logged for a day.
	exec(`INSERT INTO agent_hosts (org_id, host_id, host_name) SELECT id, 'h1', 'web-1' FROM organizations WHERE tenant_id = $1`)
	exec(`INSERT INTO security_learning (org_id, rule_id, host_id, since) SELECT id, r, h, now() - interval '1 day' FROM organizations,
		(VALUES ('', 'h1'), ('openlog.ssh-login-new-source', ''), ('openlog.sudo-new-user', '')) v(r, h) WHERE tenant_id = $1`)
	exec(`INSERT INTO security_baselines (org_id, rule_id, host_id, value, first_seen, last_seen) SELECT id, 'openlog.ssh-login-new-source', 'h1', '192.0.2.10', now(), now() FROM organizations WHERE tenant_id = $1`)
	exec(`INSERT INTO security_learned_items (org_id, rule_id, host_id, value, item, user_name, source, first_seen, last_seen, occurrences)
		SELECT id, 'openlog.ssh-login-new-source', 'h1', '192.0.2.10', 'ada from 192.0.2.10', 'ada', '192.0.2.10', now(), now(), 4 FROM organizations WHERE tenant_id = $1`)

	const base = "/api/v1/security/"
	ok(owner, "GET", base+"learning", nil, 200, `"hosts_learning":1`, `"host_name":"web-1"`, `"immediate":[{`, `"hosts_without_log":[]`)
	l := decode[struct{ Entries []learnedJSON }](t, owner.do("GET", base+"learned?rule_id=openlog.ssh-login-new-source&q=ADA", nil))
	if len(l.Entries) != 1 || l.Entries[0].Occurrences != 4 || l.Entries[0].Expected || l.Entries[0].HostName != "web-1" {
		t.Fatalf("%+v", l)
	}
	ok(owner, "GET", base+"learned", nil, 400)

	// The test message of a channel that findings go to says that openlog still learns; that of another one does not.
	channel := func(name string) string {
		return decode[struct {
			ID string `json:"id"`
		}](t, owner.do("POST", "/api/v1/alerts/channels", map[string]any{"name": name, "type": "telegram",
			"config": map[string]any{"telegram": map[string]any{"chat_id": "-100123"}}, "secrets": map[string]string{"bot_token": "123456:AAHxyzABCDEFGHIJKLMNOPQRSTUVWXYZabcd"}})).ID
	}
	used, other := channel("security"), channel("other")
	settings := map[string]any{"fix_days": map[string]int{"critical": 1, "high": 7, "medium": 30, "low": 90}, "channel_ids": []string{used}, "digest_enabled": true, "digest_hour": 8,
		"digest_timezone": "UTC", "notify_severity": "medium"}
	ok(owner, "PUT", base+"settings", settings, 200, `"notify_severity":"medium"`)
	delete(settings, "notify_severity")
	ok(owner, "PUT", base+"settings", settings, 200, `"notify_severity":"medium"`)
	settings["notify_severity"] = "info"
	ok(owner, "PUT", base+"settings", settings, 400)
	ok(owner, "POST", "/api/v1/alerts/channels/"+used+"/test", nil, 200)
	if !strings.Contains(sender.last.Incident.Summary, "on up to 1 hosts: SSH login from a new source, Unexpected use of sudo.") {
		t.Fatal(sender.last.Incident.Summary)
	}
	// What the chat shows has the sentence too, and the language is that of the channel's other messages.
	if x := notify.TelegramText(sender.last); !strings.Contains(x, "If you can read this, the channel works.") || !strings.Contains(x, "Unexpected use of sudo.") {
		t.Fatalf("%s", x)
	}
	settings["notify_severity"], settings["language"] = "medium", "tr"
	ok(owner, "PUT", base+"settings", settings, 200, `"language":"tr"`)
	ok(owner, "POST", "/api/v1/alerts/channels/"+used+"/test", nil, 200)
	if x := notify.TelegramText(sender.last); !strings.Contains(x, "Bunu okuyabiliyorsanız kanal çalışıyor.") || !strings.Contains(x, "deneme bildirimi") || strings.Contains(x, "Test notification") {
		t.Fatalf("%s", x)
	}
	settings["language"] = ""
	ok(owner, "PUT", base+"settings", settings, 200)
	ok(owner, "POST", "/api/v1/alerts/channels/"+other+"/test", nil, 200)
	if strings.Contains(sender.last.Incident.Summary, "learn") {
		t.Fatal(sender.last.Incident.Summary)
	}

	ok(owner, "PUT", base+"rules/openlog.sudo-new-user/mode", map[string]any{"strict": true, "severity": "high"}, 204)
	ok(owner, "PUT", base+"rules/openlog.sudo-refused/mode", map[string]any{"strict": true}, 400)
	ok(owner, "PUT", base+"rules/openlog.sudo-new-user/mode", map[string]any{"severity": "high"}, 400)
	ok(owner, "GET", base+"rules", nil, 200, `"expected_kind":"sudo","strict":true,"strict_severity":"high"`, `"expected_kind":"ssh_login","strict":false`)
	// A rule of the organization cannot claim it.
	ok(owner, "POST", base+"rules", map[string]any{"source": "title: X\nid: acme.x\nlevel: low\nlogsource: {service: sshd}\ndetection: {s: {message|contains: 'Accepted'}, condition: s}\n" +
		"openlog: {extract: ['for (?P<user>\\S+)'], learn: {value: '{user}'}, expected: {kind: sudo, finding: x}}\n"}, 400, "built-in")

	add := map[string]any{"kind": "ssh_login", "user": "ada", "network": "192.0.2.0/24", "host_id": "h1", "reason": "office", "expires_at": time.Now().Add(400 * 24 * time.Hour).Format(time.RFC3339)}
	added := decode[struct {
		Entries []expectedJSON
		Closed  int `json:"closed_findings"`
	}](t, owner.do("POST", base+"expected", add))
	if len(added.Entries) != 1 || added.Entries[0].CreatedByEmail != email || added.Entries[0].HostName != "web-1" || added.Entries[0].ExpiresAt == nil {
		t.Fatalf("%+v", added)
	}
	ok(owner, "GET", base+"learned?rule_id=openlog.ssh-login-new-source", nil, 200, `"expected":true`)
	ok(owner, "POST", base+"expected", map[string]any{"kind": "ssh_login", "user": "ada"}, 400)
	ok(owner, "POST", base+"expected", map[string]any{"kind": "ssh_login", "user": "ada", "reason": "x", "finding_id": uuid.NewString()}, 404)
	ok(owner, "POST", base+"expected/import", map[string]any{"text": "bob,198.51.100.0/24,web-1\nbob,nonsense,*", "reason": "list"}, 200, `"saved":false`, `"line":2`)
	ok(owner, "POST", base+"expected/import", map[string]any{"text": "bob,198.51.100.0/24,web-1", "reason": "list", "dry_run": true}, 200, `"saved":false`, `"user":"bob"`, `"errors":[]`)
	ok(owner, "POST", base+"expected/import", map[string]any{"text": "bob,198.51.100.0/24,web-1", "reason": "list"}, 200, `"saved":true`, `"origin":"import"`)
	ok(owner, "GET", base+"expected?kind=ssh_login", nil, 200, `"total":2`)
	ok(owner, "DELETE", base+"expected/"+added.Entries[0].ID, nil, 204)
	ok(owner, "DELETE", base+"expected/"+added.Entries[0].ID, nil, 404)
	ok(owner, "GET", base+"expected?state=ended", nil, 200, `"total":1`)
	ok(owner, "POST", base+"learned/remove", map[string]any{"ids": []string{l.Entries[0].ID}}, 200, `"removed":1`)
	ok(owner, "GET", base+"learned?rule_id=openlog.ssh-login-new-source", nil, 200, `"total":0`)
	ok(owner, "POST", base+"learning/end", map[string]any{"host_id": "nope"}, 404)
	ok(owner, "POST", base+"learning/end", map[string]any{}, 204)
	ok(owner, "GET", base+"learning?host_id=h1", nil, 200, `"ended_early":true`, `"hosts_learning":0`)

	// Reading needs security.read and every change security.write.
	member := &client{t: t, h: e.h, bearer: createKey(t, owner, "member", "member")}
	reader := &client{t: t, h: e.h, bearer: createKey(t, owner, "reader", "security_reader")}
	for _, p := range []string{"learning", "learned?rule_id=openlog.ssh-login-new-source", "expected"} {
		ok(member, "GET", base+p, nil, 403)
		ok(reader, "GET", base+p, nil, 200)
	}
	for _, p := range []string{"learning/end", "learned/remove", "expected", "expected/import"} {
		ok(reader, "POST", base+p, map[string]any{}, 403)
	}
	ok(reader, "PUT", base+"rules/openlog.sudo-new-user/mode", map[string]any{"strict": false}, 403)
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(DISTINCT action) FROM audit_log a JOIN organizations o ON o.id = a.org_id WHERE o.tenant_id = $1
		AND action IN ('security.rule.strict', 'security.expected.add', 'security.expected.remove', 'security.learned.remove', 'security.learning.end')`, tenant).Scan(&n); err != nil || n != 5 {
		t.Fatalf("%d kinds of audit events (%v), want 5", n, err)
	}
}
