//go:build integration

// The feeds in PostgreSQL and a whole match run over ClickHouse (test/integration/run.sh shared):
//
//	OPENLOG_TEST_POSTGRES_DSN=... OPENLOG_TEST_CLICKHOUSE_ADDR=127.0.0.1:19010 go test -tags integration -count=1 ./internal/vuln
package vuln

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func testPool(t *testing.T) *pgxpool.Pool {
	dsn := os.Getenv("OPENLOG_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN is not set")
	}
	ctx := t.Context()
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, Application: "vuln-test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.WaitReady(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
	ms, err := postgres.LoadMigrations(migrations.Postgres, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, quiet); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"vulnerability_exploited", "vulnerability_epss", "vulnerability_sync", "vulnerabilities CASCADE"} {
		if _, err := pool.Exec(ctx, "TRUNCATE "+table); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

func advisory(id, pkg string, score float64, aliases ...string) Vulnerability {
	return Vulnerability{ID: id, Aliases: aliases, Severity: SeverityFor(score), Score: score,
		Affected: []Affected{{Ecosystem: "Debian:12", Package: pkg, Introduced: "0", Fixed: "2"}}}
}

func TestExploitStore(t *testing.T) {
	s := NewPGStore(testPool(t))
	ctx := t.Context()
	// DSA-1 covers two CVEs and only the second is exploited; DSA-3 names none.
	if err := s.Upsert(ctx, SourceOSV, []Vulnerability{advisory("DSA-1", "a", 5, "CVE-2024-6387", "CVE-2021-3156"),
		advisory("CVE-2024-6387", "b", 9), advisory("DSA-3", "c", 9)}); err != nil {
		t.Fatal(err)
	}
	ids := []string{"DSA-1", "CVE-2024-6387", "DSA-3"}
	got, err := s.Exploitation(ctx, ids)
	if err != nil || got["DSA-1"].Exploited != Unknown || got["DSA-1"].EPSS != -1 {
		t.Fatalf("before any sync nothing is known: %+v %v", got, err)
	}
	kev, _ := ParseKEV(sample(t, "kev_sample.json"))
	scores, date, _ := ParseEPSS(bytes.NewReader(sample(t, "epss_sample.csv")))
	for range 2 { // the second replaces the first
		if err := s.ReplaceExploited(ctx, kev); err != nil {
			t.Fatal(err)
		}
		if n, err := s.ReplaceEPSS(ctx, scores, date); err != nil || n != 2 {
			t.Fatalf("kept %d scores, want those of the 2 CVEs advisories name: %v", n, err)
		}
	}
	got, err = s.Exploitation(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	if x := got["DSA-1"]; x.Exploited != Yes || x.Since.Format(time.DateOnly) != "2022-04-06" || x.EPSS < 0.9996 {
		t.Errorf("DSA-1 = %+v", x)
	}
	if x := got["CVE-2024-6387"]; x.Exploited != No || x.EPSS < 0.99 {
		t.Errorf("CVE-2024-6387 = %+v", x)
	}
	if x, ok := got["DSA-3"]; ok {
		t.Errorf("an advisory without a CVE must stay unknown: %+v", x)
	}

	at := time.Now().UTC().Truncate(time.Second)
	_ = s.MarkSync(ctx, SourceKEV, "", at, 4, nil)
	_ = s.MarkSync(ctx, SourceKEV, "", at.Add(time.Hour), 0, errors.New("HTTP 403"))
	st, err := s.SyncStatus(ctx)
	if err != nil || len(st) != 1 || st[0].Count != 4 || st[0].Error == "" || st[0].SucceededAt == nil || !st[0].SucceededAt.Equal(at) || !st[0].SyncedAt.Equal(at.Add(time.Hour)) {
		t.Fatalf("a failure must keep what is known of the last success: %+v %v", st, err)
	}
	if stats, err := s.Stats(ctx); err != nil || stats.LastSyncedAt != nil {
		t.Errorf("the advisories' last sync is not the KEV feed's: %+v %v", stats, err)
	}
}

func TestMatcherPriority(t *testing.T) {
	addr := os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if addr == "" {
		t.Skip("OPENLOG_TEST_CLICKHOUSE_ADDR is not set")
	}
	store := NewPGStore(testPool(t))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ms, err := migrate.Load(schema.ClickHouseFS(), "clickhouse", "openlog")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run(ctx, conn, ms, quiet); err != nil {
		t.Fatal(err)
	}
	w, err := clickhouse.NewShardedWriter(ctx, conn, clickhouse.ShardedOptions{Database: "openlog", Cluster: "openlog"}, quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	tenant, at := "vuln_"+strings.ToLower(rand.Text()[:10]), time.Now().UTC()
	items := [][2]string{
		{"os", `{"id":"debian","version_id":"12","kernel_release":"6.1.0-18-amd64"}`},
		{"package", `{"manager":"dpkg","name":"nginx","version":"1"}`},
		{"package", `{"manager":"dpkg","name":"openssl","version":"1"}`},
		{"process", `{"exe":"/usr/sbin/nginx","pids":[1]}`},
		{"listening_port", `{"protocol":"tcp","address":"0.0.0.0","port":443,"process_exe":"/usr/sbin/nginx"}`},
	}
	rows := make([][]any, len(items))
	for i, it := range items {
		rows[i] = []any{tenant, "h", "s", at, it[0], it[0] + it[1], it[1]}
	}
	key := []string{"tenant_id", "host_id"}
	if err := w.Insert(ctx, "inventory_items", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "category", "item_key", "data"}, rand.Text(), rows); err != nil {
		t.Fatal(err)
	}
	if err := w.Insert(ctx, "inventory_snapshots", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "item_count"}, rand.Text(),
		[][]any{{tenant, "h", "s", at, uint32(len(items))}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Upsert(ctx, SourceOSV, []Vulnerability{advisory("DSA-N", "nginx", 5, "CVE-2021-3156"), advisory("DSA-O", "openssl", 9.8, "CVE-2024-6387")}); err != nil {
		t.Fatal(err)
	}
	kev, _ := ParseKEV(sample(t, "kev_sample.json"))
	if err := store.ReplaceExploited(ctx, kev); err != nil {
		t.Fatal(err)
	}
	now := at
	m := NewMatcher(conn, store, nil, NewInsertWriter(w), MatcherOptions{Exploits: store, Log: quiet, Now: func() time.Time { return now }})
	check := func(id, exploited, running, exposed string) {
		t.Helper()
		var e, r, x, evidence string
		var epss float32
		if err := conn.QueryRow(ctx, `SELECT exploited, running, exposed, evidence, epss FROM openlog.host_vulnerabilities FINAL
			WHERE tenant_id = $1 AND vuln_id = $2 AND resolved_at = toDateTime(0)`, tenant, id).Scan(&e, &r, &x, &evidence, &epss); err != nil {
			t.Fatal(id, err)
		}
		if e != exploited || r != running || x != exposed || epss != -1 {
			t.Errorf("%s: exploited %s, running %s, exposed %s (%s), epss %v", id, e, r, x, evidence, epss)
		}
	}
	m.Once(ctx)
	check("DSA-N", Yes, Yes, Yes)
	check("DSA-O", No, Unknown, Unknown)

	// The feeds cannot be read: the findings keep what they had.
	now = now.Add(time.Hour)
	m.o.Exploits = brokenExploits{store}
	m.Once(ctx)
	check("DSA-N", Yes, Yes, Yes)
	check("DSA-O", No, Unknown, Unknown)
}

type brokenExploits struct{ ExploitCatalog }

func (brokenExploits) Exploitation(context.Context, []string) (map[string]Exploitation, error) {
	return nil, errors.New("down")
}
