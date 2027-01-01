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
	"os"
	"reflect"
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

var quiet = quietLog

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

// clickhouseEnv is a migrated ClickHouse, a writer, and a tenant of this test alone.
func clickhouseEnv(t *testing.T) (clickhouse.Conn, *clickhouse.ShardedWriter, string) {
	t.Helper()
	addr := os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if addr == "" {
		t.Skip("OPENLOG_TEST_CLICKHOUSE_ADDR is not set")
	}
	conn, err := clickhouse.OpenRetry(t.Context(), clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	ms, err := migrate.Load(schema.ClickHouseFS(), "clickhouse", "openlog")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run(t.Context(), conn, ms, quiet); err != nil {
		t.Fatal(err)
	}
	w, err := clickhouse.NewShardedWriter(t.Context(), conn, clickhouse.ShardedOptions{Database: "openlog", Cluster: "openlog"}, quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	return conn, w, "vuln_" + strings.ToLower(rand.Text()[:10])
}

func TestMatcherPriority(t *testing.T) {
	pool := testPool(t)
	conn, w, tenant := clickhouseEnv(t)
	store := NewPGStore(pool)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	at := time.Now().UTC()
	items := [][2]string{
		{"os", `{"id":"debian","version_id":"12","kernel_release":"6.1.0-18-amd64"}`},
		{"package", `{"manager":"dpkg","name":"nginx","version":"1","source":"nginx"}`},
		{"package", `{"manager":"dpkg","name":"openssl","version":"1","hold":true,"candidate":"2"}`},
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
	// A second host of an old agent, one that nobody publishes advisories for, and one whose package list did not arrive.
	other := func(host string, items ...[2]string) {
		t.Helper()
		rows := make([][]any, len(items))
		for i, it := range items {
			rows[i] = []any{tenant, host, "s", at, it[0], it[0] + it[1], it[1]}
		}
		if err := w.Insert(ctx, "inventory_items", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "category", "item_key", "data"}, rand.Text(), rows); err != nil {
			t.Fatal(err)
		}
		if err := w.Insert(ctx, "inventory_snapshots", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "item_count"}, rand.Text(),
			[][]any{{tenant, host, "s", at, uint32(len(items))}}); err != nil {
			t.Fatal(err)
		}
	}
	bash := [2]string{"package", `{"manager":"dpkg","name":"bash","version":"5"}`}
	other("old", [2]string{"os", `{"id":"debian","version_id":"12"}`}, bash)
	other("mint", [2]string{"os", `{"id":"linuxmint","version_id":"21","pretty_name":"Linux Mint 21"}`}, bash)
	other("empty", [2]string{"os", `{"id":"debian","version_id":"12"}`})

	now := at
	written := 0
	m := NewMatcher(conn, store, nil, countingFindings{NewInsertWriter(w), &written}, MatcherOptions{Exploits: store, Log: quiet, Now: func() time.Time { return now }})
	check := func(id, exploited, running, exposed string) {
		t.Helper()
		var e, r, x, evidence, state string
		var packages []string
		var epss float32
		if err := conn.QueryRow(ctx, `SELECT exploited, running, exposed, evidence, epss, packages, fix_state FROM openlog.host_vulnerabilities FINAL
			WHERE tenant_id = $1 AND vuln_id = $2 AND resolved_at = toDateTime(0)`, tenant, id).Scan(&e, &r, &x, &evidence, &epss, &packages, &state); err != nil {
			t.Fatal(id, err)
		}
		if e != exploited || r != running || x != exposed || epss != -1 || state != FixAvailable || len(packages) != 1 {
			t.Errorf("%s: exploited %s, running %s, exposed %s (%s), epss %v, packages %q, fix %s", id, e, r, x, evidence, epss, packages, state)
		}
	}
	m.Once(ctx)
	check("DSA-N", Yes, Yes, Yes)
	check("DSA-O", No, Unknown, Unknown)
	var blocked map[string]string
	var offered string
	if err := conn.QueryRow(ctx, `SELECT fix_blocked, offered FROM openlog.host_vulnerabilities FINAL WHERE tenant_id = $1 AND vuln_id = 'DSA-O'`, tenant).Scan(&blocked, &offered); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(blocked, map[string]string{"openssl": BlockedHeld}) || offered != "2" {
		t.Errorf("blocked %v, offered %q", blocked, offered)
	}
	coverage := map[string]string{}
	crows, err := conn.Query(ctx, `SELECT host_id, status, reason FROM openlog.host_vulnerability_coverage FINAL WHERE tenant_id = $1`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	for crows.Next() {
		var host, status, reason string
		if err := crows.Scan(&host, &status, &reason); err != nil {
			t.Fatal(err)
		}
		coverage[host] = status + " " + reason
	}
	crows.Close()
	if want := map[string]string{"h": "covered ", "old": "partial old_agent", "mint": "not_covered unsupported_os", "empty": "not_covered no_packages"}; !reflect.DeepEqual(coverage, want) {
		t.Errorf("coverage %q", coverage)
	}

	// The feeds cannot be read: the findings keep what they had. Nothing changed, so nothing is written, until it is a day old.
	now, written = now.Add(time.Hour), 0
	m.o.Exploits = brokenExploits{store}
	m.Once(ctx)
	check("DSA-N", Yes, Yes, Yes)
	check("DSA-O", No, Unknown, Unknown)
	if written != 0 {
		t.Errorf("%d unchanged findings written again", written)
	}
	now = now.Add(24 * time.Hour)
	m.Once(ctx)
	if written != 2 {
		t.Errorf("%d findings confirmed after a day, want 2", written)
	}

	// The package list is missing: nothing is resolved. Then openssl was upgraded, and only that is.
	next := func(id string, items ...[2]string) {
		t.Helper()
		at = at.Add(time.Hour)
		rows := make([][]any, len(items))
		for i, it := range items {
			rows[i] = []any{tenant, "h", id, at, it[0], it[0] + it[1], it[1]}
		}
		if err := w.Insert(ctx, "inventory_items", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "category", "item_key", "data"}, rand.Text(), rows); err != nil {
			t.Fatal(err)
		}
		if err := w.Insert(ctx, "inventory_snapshots", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "item_count"}, rand.Text(),
			[][]any{{tenant, "h", id, at, uint32(len(items))}}); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Hour)
		m.Once(ctx)
	}
	open := func() (n uint64) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT count() FROM openlog.host_vulnerabilities FINAL WHERE tenant_id = $1 AND resolved_at = toDateTime(0)`, tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	next("s2", items[0])
	if n := open(); n != 2 {
		t.Errorf("%d open findings without a package list, want 2", n)
	}
	next("s3", items[0], items[1], [2]string{"package", `{"manager":"dpkg","name":"libssl3","version":"2","source":"openssl"}`})
	if n := open(); n != 1 {
		t.Errorf("%d open findings after the upgrade, want 1", n)
	}
}

type countingFindings struct {
	FindingWriter
	n *int
}

func (c countingFindings) WriteFindings(ctx context.Context, rows []Finding) error {
	*c.n += len(rows)
	return c.FindingWriter.WriteFindings(ctx, rows)
}

// The sync against the real store: what older versions left behind goes, and a second pass changes nothing.
func TestSyncStore(t *testing.T) {
	pool := testPool(t)
	s := NewPGStore(pool)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, "TRUNCATE vulnerability_feed_entries"); err != nil {
		t.Fatal(err)
	}
	if err := s.Upsert(ctx, SourceOSV, []Vulnerability{advisory("DSA-OLD", "x", 5), {ID: "MANUAL", Severity: SeverityNone, Affected: []Affected{{Ecosystem: "Alpine:v3.19", Package: "x"}}}}); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkSync(ctx, SourceOSV, "Debian:12", time.Now(), 1, nil) // the frozen export per release
	docs := map[string]string{"DEBIAN-CVE-2026-1": debianAdvisory("DEBIAN-CVE-2026-1", "Debian:12", "x", "2"), "DEBIAN-CVE-2026-2": debianAdvisory("DEBIAN-CVE-2026-2", "Debian:12", "y", "2")}
	srv := newFeedServer(t, archiveOf(t, docs))
	for range 2 {
		if err := Sync(ctx, NewFetcher(FetcherOptions{BaseURL: srv.URL}), s, Wanted{Releases: []string{"Debian:12"}}, quiet); err != nil {
			t.Fatal(err)
		}
		rows, err := s.Affected(ctx, "Debian:12", []string{"x", "y", "z"})
		if err != nil || len(rows) != 2 || rows[0].VulnID != "DEBIAN-CVE-2026-1" || !reflect.DeepEqual(rows[0].CVEs, []string{"CVE-2026-1"}) {
			t.Fatalf("%+v %v", rows, err)
		}
	}
	have, err := s.Releases(ctx, []string{"Debian:12", "Debian:13", "Alpine:v3.19"})
	if err != nil || !reflect.DeepEqual(have, map[string]bool{"Debian:12": true, "Alpine:v3.19": true}) {
		t.Errorf("releases %v %v", have, err)
	}
	st, err := s.SyncStatus(ctx)
	if err != nil || len(st) != 1 || st[0].Ecosystem != "Debian" || st[0].Count != 2 {
		t.Errorf("status %+v %v", st, err)
	}
}

type brokenExploits struct{ ExploitCatalog }

func (brokenExploits) Exploitation(context.Context, []string) (map[string]Exploitation, error) {
	return nil, errors.New("down")
}

// The packages in the images of containers are matched like those of a host, and the result is kept per image.
func TestMatcherImages(t *testing.T) {
	pool := testPool(t)
	conn, w, tenant := clickhouseEnv(t)
	store := NewPGStore(pool)
	ctx := t.Context()
	alpine := Vulnerability{ID: "ALPINE-CVE-2026-9", Aliases: []string{"CVE-2026-9"}, Severity: SeverityCritical, Score: 9.8, Affected: []Affected{{Ecosystem: "Alpine:v3.22", Package: "openssl", Introduced: "0", Fixed: "3.5.2-r0"}}}
	nofix := Vulnerability{ID: "CVE-2026-8", Severity: SeverityCritical, Score: 9.8, Affected: []Affected{{Ecosystem: "Debian:12", Package: "zlib", Introduced: "0"}}}
	used := Vulnerability{ID: "CVE-2024-6387", Severity: SeverityMedium, Score: 5, Affected: []Affected{{Ecosystem: "Debian:12", Package: "tar", Introduced: "0"}}}
	if err := store.Upsert(ctx, SourceOSV, []Vulnerability{alpine, nofix, used, advisory("DSA-9", "linux", 9)}); err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceExploited(ctx, []ExploitedCVE{{CVE: "CVE-2024-6387", DateAdded: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Truncate(time.Second)
	key := []string{"tenant_id", "host_id"}
	inventory := func(host string, items ...[3]string) {
		t.Helper()
		items = append(items, [3]string{"os", "os", `{"id":"linuxmint","version_id":"21"}`})
		rows := make([][]any, len(items))
		for i, it := range items {
			rows[i] = []any{tenant, host, "s", at, it[0], it[1], it[2]}
		}
		if err := w.Insert(ctx, "inventory_items", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "category", "item_key", "data"}, rand.Text(), rows); err != nil {
			t.Fatal(err)
		}
		if err := w.Insert(ctx, "inventory_snapshots", key, []string{"tenant_id", "host_id", "snapshot_id", "snapshot_time", "item_count"}, rand.Text(), [][]any{{tenant, host, "s", at, uint32(len(items))}}); err != nil {
			t.Fatal(err)
		}
	}
	const redis = `{"image_id":"sha256:r","references":["redis:7-alpine"],"containers":["cache"],"os_id":"alpine","os_version_id":"3.22.1","manager":"apk","packages":[["libssl3","3.5.1-r0","openssl"],["musl","1","musl"]],"versions":{"REDIS_VERSION":"7.4.1"}}`
	inventory("h1", [3]string{"container_image", "sha256:r", `{"image_id":"sha256:r","references":["redis:7-alpine"],"containers":["old"],"skipped":"not_read"}`})
	inventory("h2", [3]string{"container_image", "sha256:r", redis}, [3]string{"container_image", "sha256:d",
		`{"image_id":"sha256:d","references":["shop/api"],"containers":["api"],"os_id":"debian","os_version_id":"12","manager":"dpkg","go":"go1.21.1","packages":[["zlib1g","1","zlib"],["tar","1","tar"],["linux-image-amd64","1","linux"]]}`},
		[3]string{"container_image", "sha256:s", `{"image_id":"sha256:s","references":["scratch"],"containers":["s"],"skipped":"no_packages"}`})
	m := NewMatcher(conn, store, nil, NewInsertWriter(w), MatcherOptions{Exploits: store, Images: store, Log: quiet})
	if err := m.once(ctx); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	rows, err := pool.Query(ctx, `SELECT image_id, jsonb_array_length(hosts), coverage, reason, vulnerable::text FROM container_images WHERE tenant_id = $1`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id, coverage, reason, v string
		var hosts int
		if err := rows.Scan(&id, &hosts, &coverage, &reason, &v); err != nil {
			t.Fatal(err)
		}
		got[id] = strings.Join([]string{string(rune('0' + hosts)), coverage, reason, v}, "|")
	}
	rows.Close()
	want := map[string]string{
		"sha256:r": `2|covered||[{"cves": ["CVE-2026-9"], "package": "openssl", "version": "3.5.1-r0", "fixed_in": "3.5.2-r0", "severity": "critical"}]`,
		"sha256:d": `1|covered||[{"cves": ["CVE-2024-6387"], "package": "tar", "version": "1", "fixed_in": "", "severity": "medium", "exploited": ["CVE-2024-6387"]}]`,
		"sha256:s": `1|not_covered|no_packages|[]`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%q", got)
	}
}
