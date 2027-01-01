//go:build integration

package app

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

// A backup that could not be restored is a message and a finding; both end when a test succeeds.
func TestFailedRestoreTestIsToldAndFound(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx, log := context.Background(), slog.New(slog.NewTextHandler(io.Discard, nil))
	p, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 4, Application: "app-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, p, ms, log); err != nil {
		t.Fatal(err)
	}
	var org string
	if err := p.QueryRow(ctx, `INSERT INTO organizations (name, tenant_id, created_at) VALUES ('Ops', 'ops-' || gen_random_uuid(), '2000-01-01') RETURNING id::text`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = p.Exec(ctx, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, org) }()
	if _, err := p.Exec(ctx, `INSERT INTO alert_channels (org_id, name, type) VALUES ($1, 'hook', 'webhook')`, org); err != nil {
		t.Fatal(err)
	}
	w := &serverWatch{store: serversettings.PGStore{Pool: p}, pool: p, notices: newNotifier(config.Config{}, p, log), findings: security.NewStore(p, ""), log: log}
	w.register(prometheus.NewRegistry())
	count := func(sql string) (n int) {
		t.Helper()
		if err := p.QueryRow(ctx, sql, org).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const open = `SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = 'openlog.installation-backup-untested' AND status <> 'resolved'`
	const told = `SELECT count(*) FROM alert_notifications WHERE org_id = $1 AND kind = 'system'`

	now := time.Now().UTC()
	s := backup.State{Enabled: true, TestEnabled: true, LastSuccessAt: &now, TestLastSuccessAt: &now, TestFile: "daily-x.dump"}
	put := func() {
		t.Helper()
		if err := postgres.PutSystemState(ctx, p, backup.StateKey, s); err != nil {
			t.Fatal(err)
		}
		w.backup(ctx)
	}
	put()
	if count(open) != 0 || count(told) != 0 {
		t.Fatal("a good backup was reported")
	}
	s.TestError = "pg_restore exited 1"
	put()
	put()
	if f, m := count(open), count(told); f != 1 || m != 1 {
		t.Fatalf("%d findings and %d messages", f, m)
	}
	s.TestError = ""
	put()
	if f, m := count(open), count(told); f != 0 || m != 2 {
		t.Fatalf("after a good test: %d findings and %d messages", f, m)
	}
}
