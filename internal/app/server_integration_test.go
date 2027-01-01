//go:build integration

package app

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/admin"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate/phase"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/sysnotice"
	"github.com/onuragtas/openlog/migrations"
)

func TestAuditRetentionAndInstanceHealth(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	p, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 4, Application: "app-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, p, ms, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `DELETE FROM audit_log`); err != nil {
		t.Fatal(err)
	}
	// More than one batch of old entries, and recent ones on both sides of the limit.
	if _, err := p.Exec(ctx, `INSERT INTO audit_log (action, created_at) SELECT 'old', now() - interval '91 days' FROM generate_series(1, $1)`, auditPruneBatch+10); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO audit_log (action, created_at) VALUES ('kept', now() - interval '89 days'), ('kept', now())`); err != nil {
		t.Fatal(err)
	}
	if n, err := pruneAuditOnce(ctx, p, 90); err != nil || n != auditPruneBatch+10 {
		t.Fatalf("deleted %d, %v", n, err)
	}
	var old, kept, said int
	if err := p.QueryRow(ctx, `SELECT count(*) FILTER (WHERE action = 'old'), count(*) FILTER (WHERE action = 'kept'),
		count(*) FILTER (WHERE action = 'audit_log.pruned') FROM audit_log`).Scan(&old, &kept, &said); err != nil || old != 0 || kept != 2 || said != 1 {
		t.Fatalf("old %d, kept %d, said %d, %v", old, kept, said, err)
	}

	in := phase.Instance{Component: "openlog-processor", InstanceID: "p1", Version: "1.0.0"}
	if err := postgres.UpsertHeartbeat(ctx, p, in, "storage_writes: full"); err != nil {
		t.Fatal(err)
	}
	hs, err := postgres.InstancesHealth(ctx, p, healthWindow)
	if err != nil || len(hs) != 1 || hs[0].Problem == nil || *hs[0].Problem != "storage_writes: full" {
		t.Fatalf("%+v %v", hs, err)
	}
	// The binary is newer than the schema for a moment: it must still count as alive.
	if _, err := p.Exec(ctx, "ALTER TABLE component_heartbeats DROP COLUMN problem"); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = p.Exec(ctx, "ALTER TABLE component_heartbeats ADD COLUMN problem text") }()
	if err := postgres.UpsertHeartbeat(ctx, p, in, ""); err != nil {
		t.Fatalf("without the column: %v", err)
	}
}

// A process that takes data in and stores it is not enough for the outside service: somebody has to evaluate it.
func TestNoHeartbeatWhileTheProtectionStandsStill(t *testing.T) {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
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
	if _, err := p.Exec(ctx, `DELETE FROM component_heartbeats`); err != nil {
		t.Fatal(err)
	}
	if err := postgres.UpsertHeartbeat(ctx, p, phase.Instance{Component: "openlog-allinone", InstanceID: "a", Version: "1.0.0"}, ""); err != nil {
		t.Fatal(err)
	}
	var (
		pings int
		still string
	)
	w := &serverWatch{env: config.Server{HeartbeatURL: "https://hc.example.com/x"}, store: serversettings.PGStore{Pool: p}, pool: p, adm: admin.New("", log),
		notices: &sysnotice.Notifier{Pool: p, Settings: serversettings.PGStore{Pool: p}.Get, Log: log}, log: log,
		ping: func(context.Context, string) error { pings++; return nil }, stalled: func(context.Context) (string, error) { return still, nil }}
	w.register(prometheus.NewRegistry())
	w.once(ctx)
	if pings != 1 {
		t.Fatalf("%d requests while everything works: %+v", pings, w.beat)
	}
	still = "security rules are not evaluated"
	for range 3 {
		w.once(ctx)
	}
	if pings != 1 || w.beat.Problem != still {
		t.Fatalf("%d requests while the rules stand still: %+v", pings, w.beat)
	}
	still = ""
	w.once(ctx)
	if pings != 2 || w.beat.Problem != "" {
		t.Fatalf("%d requests after it was over: %+v", pings, w.beat)
	}
}
