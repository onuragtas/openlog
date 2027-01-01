//go:build integration

// A feed, PostgreSQL and ClickHouse together (test/integration/run.sh shared).
package apps

import (
	"archive/zip"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/vuln"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

type localInserter struct{ conn clickhouse.Conn }

func (l localInserter) Insert(ctx context.Context, table string, _, columns []string, token string, rows [][]any) error {
	return clickhouse.Insert(ctx, l.conn, "openlog."+table+"_local", columns, token, rows)
}

func advisoryJSON(id, eco, pkg, fixed, cvss string, aliases string) [2]string {
	events := `{"introduced":"0"}`
	if fixed != "" {
		events += `,{"fixed":"` + fixed + `"}`
	}
	sev := ""
	if cvss != "" {
		sev = `"severity":[{"type":"CVSS_V3","score":"` + cvss + `"}],`
	}
	return [2]string{id + ".json", `{"id":"` + id + `","summary":"about ` + pkg + `",` + sev + `"aliases":[` + aliases + `],"affected":[{"package":{"ecosystem":"` + eco + `","name":"` + pkg +
		`"},"ranges":[{"type":"SEMVER","events":[` + events + `]}]}]}`}
}

func TestMatchRun(t *testing.T) {
	dsn, addr := os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN and OPENLOG_TEST_CLICKHOUSE_ADDR are not set")
	}
	ctx := t.Context()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, Application: "apps-test"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, pms, quiet); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"TRUNCATE vulnerability_app_packages", "TRUNCATE vulnerability_sync", "TRUNCATE vulnerabilities CASCADE"} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run(ctx, conn, cms, quiet); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"service_packages_local", "service_vulnerabilities_local"} { // the matcher reads every organization
		if err := conn.Exec(ctx, "TRUNCATE TABLE openlog."+table); err != nil {
			t.Fatal(err)
		}
	}

	const critical = "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"
	npm := [][2]string{advisoryJSON("GHSA-aaaa", "npm", "lodash", "4.17.21", critical, `"CVE-2021-23337"`), advisoryJSON("GHSA-unused", "npm", "nobody-uses-this", "2", critical, ""),
		advisoryJSON("GHSA-nofix", "npm", "left", "", "", "")}
	goFeed := [][2]string{advisoryJSON("GO-2024-1", "Go", "golang.org/x/net", "0.23.0", "", `"GHSA-net","CVE-2023-45288"`),
		advisoryJSON("GHSA-net", "Go", "golang.org/x/net", "0.23.0", critical, `"CVE-2023-45288"`), advisoryJSON("GO-2024-2", "Go", "stdlib", "1.22.3", "", "")}
	down, downloads := false, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		files := map[string][][2]string{"/npm/all.zip": npm, "/Go/all.zip": goFeed}[r.URL.Path]
		if down || files == nil {
			http.NotFound(w, r)
			return
		}
		downloads++
		_, _ = w.Write(archive(t, false, zip.Deflate, files...))
	}))
	defer srv.Close()

	now := time.Now().UTC().Truncate(time.Second)
	sfx := strconv.FormatInt(now.UnixNano(), 36)
	ta, tb := "apps-a-"+sfx, "apps-b-"+sfx
	report := func(tenant, service, host, eco string, at time.Time, pkgs ...string) {
		t.Helper()
		names, versions, loaded := []string{}, []string{}, []uint8{}
		for i := 0; i < len(pkgs); i += 2 {
			names, versions = append(names, pkgs[i]), append(versions, pkgs[i+1])
			loaded = append(loaded, uint8(b2i(pkgs[i] == "lodash")))
		}
		b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog.service_packages_local (tenant_id, service_name, service_namespace, deployment_environment, host_id, ecosystem, reported_at, names, versions, loaded)")
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Append(tenant, service, "", "prod", host, eco, at, names, versions, loaded); err != nil {
			t.Fatal(err)
		}
		if err := b.Send(); err != nil {
			t.Fatal(err)
		}
	}
	serves := func(tenant, service, host string, at time.Time) {
		t.Helper()
		for _, q := range []string{"INSERT INTO openlog.apm_services_local (tenant_id, service_name, deployment_environment, first_seen, last_seen) VALUES ('" + tenant + "', '" + service + "', 'prod', " + ts(at) + ", " + ts(at) + ")",
			"INSERT INTO openlog.apm_service_hosts_local (tenant_id, host_id, service_name, deployment_environment, first_seen, last_seen) VALUES ('" + tenant + "', '" + host + "', '" + service + "', 'prod', " + ts(at) + ", " + ts(at) + ")"} {
			if err := conn.Exec(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}
	report(ta, "shop", "h1", "npm", now.Add(-time.Hour), "lodash", "4.17.20", "left", "1.0.0", "express", "4.18.2")
	report(ta, "shop", "h2", "npm", now.Add(-time.Hour), "lodash", "4.17.15")
	report(ta, "shop", "gone", "npm", now.Add(-100*time.Hour), "lodash", "1.0.0") // a container that an earlier deployment replaced
	report(tb, "api", "", "Go", now.Add(-time.Hour), "golang.org/x/net", "v0.20.0", "stdlib", "1.22.2", "example.com/own", "(devel)")
	serves(ta, "shop", "h1", now)
	serves(ta, "shop", "h2", now)
	serves(ta, "shop", "gone", now.Add(-99*time.Hour))

	store := NewStore(pool)
	m := NewMatcher(conn, store, localInserter{conn}, Options{Database: "openlog", Feed: NewFeed(FeedOptions{BaseURL: srv.URL}), Log: quiet, Now: func() time.Time { return now }})
	type row struct {
		Tenant, Service, Package, Vuln, Severity, Fixed, Loaded string
		Versions                                                []string
		Hosts                                                   uint32
		Resolved                                                bool
	}
	read := func() []row {
		t.Helper()
		rows, err := conn.Query(ctx, `SELECT tenant_id, service_name, package, vuln_id, severity, fixed_in, loaded, versions, host_count, resolved_at != toDateTime(0)
			FROM openlog.service_vulnerabilities FINAL ORDER BY tenant_id, package, vuln_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.Tenant, &r.Service, &r.Package, &r.Vuln, &r.Severity, &r.Fixed, &r.Loaded, &r.Versions, &r.Hosts, &r.Resolved); err != nil {
				t.Fatal(err)
			}
			out = append(out, r)
		}
		return out
	}
	run := func() {
		t.Helper()
		if err := m.Once(ctx); err != nil {
			t.Fatal(err)
		}
	}
	run()
	lodash := row{ta, "shop", "lodash", "GHSA-aaaa", "critical", "4.17.21", "yes", []string{"4.17.15", "4.17.20"}, 2, false}
	left := row{ta, "shop", "left", "GHSA-nofix", "none", "", "unknown", []string{"1.0.0"}, 1, false}
	// The two entries about golang.org/x/net are one flaw, and the one with a severity stands for both.
	net := row{tb, "api", "golang.org/x/net", "GHSA-net", "critical", "0.23.0", "unknown", []string{"v0.20.0"}, 1, false}
	std := row{tb, "api", "stdlib", "GO-2024-2", "none", "1.22.3", "unknown", []string{"1.22.2"}, 1, false}
	if got := read(); !reflect.DeepEqual(got, []row{left, lodash, net, std}) {
		t.Fatalf("first run:\n%+v", got)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM vulnerabilities WHERE id = 'GHSA-unused'").Scan(&n); err != nil || n != 0 || downloads != 2 {
		t.Errorf("an advisory nobody needs is kept (%d), or %d downloads (%v)", n, downloads, err)
	}
	if checked, err := store.Checked(ctx, "npm"); err != nil || !checked["express"] || checked["nobody-uses-this"] {
		t.Errorf("checked %v %v", checked, err)
	}

	// Nothing is read again before it is due, a new library makes it due after some hours, and a feed that is down costs nothing.
	now = now.Add(2 * time.Hour)
	report(ta, "shop", "h3", "npm", now, "brand-new", "1.0.0")
	run()
	if downloads != 2 {
		t.Errorf("%d downloads after two hours", downloads)
	}
	down, now = true, now.Add(5*time.Hour)
	run()
	if got := read(); !reflect.DeepEqual(got, []row{left, lodash, net, std}) {
		t.Errorf("without the feed:\n%+v", got)
	}
	status, err := store.SyncStatus(ctx)
	if err != nil || status[1].Ecosystem != "npm" || status[1].Source != Source || status[1].Error == "" {
		t.Errorf("%+v %v", status, err)
	}

	// Deployed to one host: half fixed. Deployed to both: resolved. A service that stops reporting stays as it was.
	down, now = false, now.Add(13*time.Hour)
	serves(ta, "shop", "h1", now)
	serves(ta, "shop", "h2", now)
	report(ta, "shop", "h1", "npm", now, "lodash", "4.17.21")
	run()
	half := lodash
	half.Versions, half.Hosts = []string{"4.17.15"}, 1
	left.Resolved = true
	if got := read(); !reflect.DeepEqual(got, []row{left, half, net, std}) {
		t.Errorf("half deployed:\n%+v", got)
	}
	report(ta, "shop", "h2", "npm", now, "lodash", "4.17.21")
	// When not every list of an organization was read, what is missing is not fixed.
	m.maxEntries = 1
	run()
	if got := read(); !reflect.DeepEqual(got, []row{left, half, net, std}) {
		t.Errorf("with lists left out:\n%+v", got)
	}
	m.maxEntries = maxEntries
	run()
	half.Resolved = true
	if got := read(); !reflect.DeepEqual(got, []row{left, half, net, std}) {
		t.Errorf("deployed:\n%+v", got)
	}
	if downloads != 4 {
		t.Errorf("%d downloads, want both exports twice", downloads)
	}
	if _, err := store.Exploitation(ctx, []string{"GHSA-aaaa"}); err != nil {
		t.Error(err)
	}
	_ = vuln.Yes
}

func ts(t time.Time) string {
	return "fromUnixTimestamp64Nano(" + strconv.FormatInt(t.UnixNano(), 10) + ")"
}
