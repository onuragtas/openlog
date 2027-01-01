//go:build integration

// Integration tests of the notices about openlog itself and of the settings they read, against PostgreSQL 16 (test/integration/run.sh
// shared):
//
//	OPENLOG_TEST_POSTGRES_DSN=... go test -tags integration -count=1 ./internal/sysnotice
package sysnotice

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

type env struct {
	t   *testing.T
	ctx context.Context
	p   *pgxpool.Pool
	n   *Notifier
}

var migrateOnce sync.Once

func newEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	p, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 10, Application: "sysnotice-test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	migrateOnce.Do(func() {
		ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
		if err != nil {
			t.Fatal(err)
		}
		if err := postgres.Migrate(ctx, p, ms, log); err != nil {
			t.Fatal(err)
		}
	})
	e := &env{t: t, ctx: ctx, p: p, n: &Notifier{Pool: p, Settings: serversettings.PGStore{Pool: p}.Get, PublicURL: "https://openlog.example.com/", Log: log}}
	e.exec("DELETE FROM system_notices")
	e.exec("DELETE FROM installation_settings")
	e.exec("DELETE FROM organizations")
	return e
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.p.Exec(e.ctx, sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

func (e *env) org(name string, created time.Time) string {
	id := uuid.NewString()
	e.exec("INSERT INTO organizations (id, tenant_id, name, created_at) VALUES ($1, $2, $3, $4)", id, "t-"+id[:8], name, created)
	return id
}

func (e *env) channel(org, typ string) string {
	id := uuid.NewString()
	e.exec("INSERT INTO alert_channels (id, org_id, name, type) VALUES ($1, $2, $3, $4)", id, org, typ+id[:4], typ)
	return id
}

type message struct {
	org, channel string
	ev           notify.Event
}

func (e *env) messages() []message {
	e.t.Helper()
	rows, err := e.p.Query(e.ctx, "SELECT org_id::text, channel_id::text, payload FROM alert_notifications WHERE kind = 'system' ORDER BY seq")
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []message
	for rows.Next() {
		var m message
		var raw []byte
		if err := rows.Scan(&m.org, &m.channel, &raw); err != nil {
			e.t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &m.ev); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func (e *env) set(level int, critical bool) {
	e.t.Helper()
	if err := e.n.Set(e.ctx, "disk:ch/default", Notice{Level: level, Critical: critical, Title: "The openlog disk is filling up", Summary: "82% full", Path: "/settings/storage"}); err != nil {
		e.t.Fatal(err)
	}
}

func TestOncePerCrossing(t *testing.T) {
	e := newEnv(t)
	now := time.Now()
	second := e.org("Second", now)
	first := e.org("First", now.Add(-time.Hour))
	e.channel(second, "slack")

	e.set(80, false) // the organization that is told has no channel yet
	if n := len(e.messages()); n != 0 {
		t.Fatalf("%d messages without a channel", n)
	}
	slack, pd := e.channel(first, "slack"), e.channel(first, "pagerduty")
	e.set(80, false)
	e.set(80, false)
	ms := e.messages()
	if len(ms) != 1 || ms[0].org != first || ms[0].channel != slack || ms[0].ev.Event != notify.EventSystem || ms[0].ev.Incident.URL != "https://openlog.example.com/settings/storage" {
		t.Fatalf("warning: %+v", ms)
	}
	e.set(90, true) // worse: again, and now it may page
	if ms = e.messages(); len(ms) != 3 || (ms[1].channel != pd && ms[2].channel != pd) {
		t.Fatalf("critical: %+v", ms)
	}
	e.set(80, false) // better but not over: nothing
	if n := len(e.messages()); n != 3 {
		t.Fatalf("%d messages", n)
	}
	// Two leaders for a moment.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := e.n.Set(e.ctx, "disk:ch/default", Notice{Level: 90, Critical: false, Title: "x", Summary: "y"}); err != nil {
				t.Errorf("concurrent: %v", err)
			}
		}()
	}
	wg.Wait()
	if n := len(e.messages()); n != 4 {
		t.Fatalf("%d messages after a concurrent rise, want 4", n)
	}
	if err := e.n.Set(e.ctx, "disk:ch/default", Notice{Critical: true, Title: "The openlog disk is filling up", Summary: "60% full"}); err != nil {
		t.Fatal(err)
	}
	e.set(0, false)
	ms = e.messages()
	last := ms[len(ms)-1].ev
	if len(ms) != 6 || last.Event != notify.EventSystemResolved || last.Incident.ID != ms[0].ev.Incident.ID || last.Incident.ResolvedAt == nil {
		t.Fatalf("recovery: %d messages, last %+v", len(ms), last)
	}
}

func TestWhoIsTold(t *testing.T) {
	e := newEnv(t)
	now := time.Now()
	customer, operator := e.org("Customer", now.Add(-2*time.Hour)), e.org("Operator", now)
	e.channel(customer, "slack")
	a, b := e.channel(operator, "slack"), e.channel(operator, "email")

	// Sign-up is open: never the oldest organization just because it is the oldest.
	e.n.MultiTenant = true
	e.set(80, false)
	if n := len(e.messages()); n != 0 {
		t.Fatalf("a customer was told about the operator's disk: %+v", e.messages())
	}
	user := uuid.NewString()
	e.exec("DELETE FROM users WHERE email = 'ops@example.com'")
	e.exec("INSERT INTO users (id, email, password_hash) VALUES ($1, 'ops@example.com', 'x')", user)
	e.exec("INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, 'admin')", operator, user)
	e.n.Superadmins = []string{"ops@example.com"}
	e.set(80, false)
	if ms := e.messages(); len(ms) != 2 || ms[0].org != operator || ms[1].org != operator {
		t.Fatalf("operator: %+v", ms)
	}
	e.set(0, false)

	// The chosen channel.
	store := serversettings.PGStore{Pool: e.p}
	if _, err := store.Update(e.ctx, serversettings.Actor{OrgID: operator, UserID: user, Email: "ops@example.com"}, func(s *serversettings.Stored) (map[string]any, error) {
		s.NoticeOrgID, s.NoticeChannelIDs = operator, []string{b}
		return map[string]any{"notice_channel_ids": []string{b}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	e.exec("DELETE FROM alert_notifications")
	e.set(80, false)
	if ms := e.messages(); len(ms) != 1 || ms[0].channel != b {
		t.Fatalf("chosen channel: %+v", ms)
	}
	e.set(0, false)
	e.exec("DELETE FROM alert_notifications")
	e.exec("UPDATE alert_channels SET enabled = false WHERE id = $1", b)
	e.set(80, false)
	if ms := e.messages(); len(ms) != 1 || ms[0].channel != a {
		t.Fatalf("the chosen channel is off, the others must hear of it: %+v", ms)
	}
	var audits int
	if err := e.p.QueryRow(e.ctx, "SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'installation_settings.update' AND actor_email = 'ops@example.com'", operator).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("%d audit entries, %v", audits, err)
	}
}

func TestSettingsSecretRotation(t *testing.T) {
	e := newEnv(t)
	key := func(b string) string { return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(b, 32))) }
	ring := func(cur, prev string) *secrets.Keyring {
		kr, err := secrets.NewKeyring(cur, prev)
		if err != nil {
			t.Fatal(err)
		}
		return kr
	}
	old, store := ring(key("a"), ""), serversettings.PGStore{Pool: e.p}
	if r, f, p, err := store.RotateSecrets(e.ctx, old, false); err != nil || r+f+p != 0 {
		t.Fatalf("without settings: %d %d %d %v", r, f, p, err)
	}
	if _, err := store.Update(e.ctx, serversettings.Actor{}, func(s *serversettings.Stored) (map[string]any, error) {
		if err := s.SetHeartbeatURL(old, "https://hc.example.com/id"); err != nil {
			return nil, err
		}
		return map[string]any{}, s.SetBackupS3(old, config.BackupS3{URL: "https://s3.example.com/b/", AccessKeyID: "a", SecretAccessKey: "s"})
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, pending, err := store.RotateSecrets(e.ctx, ring(key("b"), key("a")), true); err != nil || pending != 2 {
		t.Fatalf("check: %d pending, %v", pending, err)
	}
	if rotated, failed, _, err := store.RotateSecrets(e.ctx, ring(key("b"), key("a")), false); err != nil || rotated != 2 || failed != 0 {
		t.Fatalf("rotated %d, failed %d, %v", rotated, failed, err)
	}
	s, err := store.Get(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	only := ring(key("b"), "")
	if h := serversettings.HeartbeatOf(config.Server{}, s, only); h.URL != "https://hc.example.com/id" {
		t.Errorf("heartbeat after the rotation: %+v", h)
	}
	if b := serversettings.BackupOf(config.Backup{}, s, only); b.S3.SecretAccessKey != "s" {
		t.Errorf("backup after the rotation: %+v", b)
	}
}
