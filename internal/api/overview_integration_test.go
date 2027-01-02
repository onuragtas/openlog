//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/jobs"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/overview"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/slo"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/internal/synthetics"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// TestOverviewOnTheDatabases reads the start page of a fleet of 40 hosts and 12 services with two weeks of data, over a real ClickHouse and
// PostgreSQL: the numbers, the roles, the tenants, the kept layout, and what an answer costs.
func TestOverviewOnTheDatabases(t *testing.T) {
	dsn, addr := os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN and OPENLOG_TEST_CLICKHOUSE_ADDR are not set")
	}
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	must(err)
	defer conn.Close()
	ms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	must(err)
	must(migrate.Run(ctx, conn, ms, quietLog()))
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 10, Application: "api-overview-test"})
	must(err)
	defer pool.Close()
	pms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	must(err)
	must(postgres.Migrate(ctx, pool, pms, quietLog()))

	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	s := New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 5000}, query.New(conn, "openlog", 20*time.Second), svc, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})), nil)
	s.SetAccounts(svc)
	s.SetOverview(overview.PGStore{Pool: pool})
	s.SetAlerts(alert.NewManager(alert.NewPGStore(pool), alert.ManagerOptions{}))
	s.SetSecurity(security.NewStore(pool, ""))
	s.SetSLOs(slo.NewPGStore(pool))
	s.SetJobs(jobs.NewPGStore(pool), nil, nil)
	s.SetSynthetics(synthetics.NewPGStore(pool, nil))
	env := &accountEnv{h: s.srv.Handler}
	org := func() (c *client, tenant, id string) {
		email := uuid.NewString() + "@example.com"
		tenant = "ov-" + uuid.NewString()
		_, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Overview", OwnerEmail: email, OwnerPassword: ownerPassword})
		must(err)
		must(pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE tenant_id = $1`, tenant).Scan(&id))
		t.Cleanup(func() { _, _ = postgresExec(dsn, `DELETE FROM organizations WHERE tenant_id = $1`, tenant) })
		return env.login(t, email, ownerPassword), tenant, id
	}
	a, tenant, orgID := org()
	b, tenantB, _ := org()

	ch := func(sql string, args ...any) {
		t.Helper()
		sql = strings.ReplaceAll(sql, "$T", "'"+tenant+"'")
		if err := conn.Exec(ctx, fmt.Sprintf(sql, args...)); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}
	// 40 hosts, one silent for an hour; a minute of metrics for 14 days.
	ch(`INSERT INTO openlog.hosts_local (tenant_id, host_id, host_name, os_type, os_description, arch, agent_version, last_seen)
		SELECT $T, concat('h', toString(number)), concat('web-', toString(number)), 'linux', 'Debian', 'amd64', '1', now64(3) - if(number = 39, 3600, 5) FROM numbers(40)`)
	metric := func(name, attr string, series int, value string) {
		// A cumulative counter and a gauge are both written as they arrive in the rollup: one row a minute and series.
		ch(`INSERT INTO openlog.metrics_1m_local (tenant_id, metric_name, host_id, series_id, timestamp, metric_type, is_monotonic, unit, service_name, attributes, value_min, value_max, value_sum, value_count, value_last)
			SELECT $T, '%s', concat('h', toString(h)) AS host, cityHash64(host, '%s', se), toStartOfMinute(now()) - m * 60 AS ts, 'gauge', false, '1', '', %s, %s AS v, v, v, 1, arrayReduce('argMaxState', [toFloat64(v)], [toDateTime64(ts, 9, 'UTC')])
			FROM (SELECT number %% 40 AS h, intDiv(number, 40) %% %d AS se, intDiv(number, %d) AS m FROM numbers(%d)) WHERE NOT (h = 39 AND m < 60)`, name, name, attr, value, series, 40*series, 40*series*14*24*60)
	}
	metric("system.cpu.utilization", "map('cpu.mode', ['idle','user','system','iowait','nice'][se + 1])", 5, "if(se = 0, 1 - 0.02 * h - 0.0001, 0.005 * h)")
	metric("system.memory.utilization", "map('system.memory.state', ['used','free','cached','buffered'][se + 1])", 4, "0.25")
	metric("system.filesystem.utilization", "map('system.filesystem.mountpoint', ['/','/data','/var/bind'][se + 1], 'system.device', ['/dev/sda1','/dev/sdb1','/dev/sdb1'][se + 1])", 3, "if(h = 7 AND se >= 1, 0.92 - 0.02 * m / 1440, 0.3)")
	metric("system.network.io", "map('network.io.direction', ['receive','transmit'][se + 1])", 2, "(20160 - m) * 60000.")
	// 12 services with 20 transactions a minute each; svc-3 is slow and got a new version 20 minutes before its incident.
	ch(`INSERT INTO openlog.apm_services_local (tenant_id, service_name, service_namespace, deployment_environment, last_seen, service_version, sdk_language)
		SELECT $T, concat('svc-', toString(number)), '', 'prod', now64(9), argMaxState('1', now64(9)), argMaxState('go', now64(9)) FROM numbers(12) GROUP BY number`)
	ch(`INSERT INTO openlog.apm_transactions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, transaction_type, transaction_name, requests, samples, errors, duration_sum_ms, duration_max_ms, duration_hist, ok_hist)
		SELECT $T, concat('svc-', toString(number %% 12)), '', 'prod', toStartOfMinute(now()) - intDiv(number, 240) * 60, 'web', concat('GET /', toString(intDiv(number, 12) %% 20)), 10, 10, if(number %% 12 = 5, 1, 0), 1000, 200,
			([toInt16(if(number %% 12 = 3, 60, 40))], [10.]), ([toInt16(40)], [10.]) FROM numbers(%d)`, 240*14*24*60)
	ch(`INSERT INTO openlog.apm_service_versions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, service_version, span_count, first_seen, last_seen)
		SELECT $T, concat('svc-', toString(number %% 12)), '', 'prod', toStartOfMinute(now()) - intDiv(number, 12) * 60 AS ts, if(number %% 12 = 3 AND intDiv(number, 12) < 40, '2.0', '1.0') AS v, 10,
			if(v = '2.0', now64(9) - 40 * 60, now64(9) - 14 * 86400), toDateTime64(ts, 9, 'UTC') FROM numbers(%d)`, 12*14*24*60)
	ch(`INSERT INTO openlog.rum_sessions_local (tenant_id, app, deployment_environment, session_id, first_seen, last_seen, page_views, errors, spans)
		SELECT $T, 'shop', 'prod', toString(generateUUIDv4()), now64(9) - number * 60 - 30, now64(9) - number * 60, 3, 0, 1 FROM numbers(%d)`, 20*24*60)
	ch(`INSERT INTO openlog.inventory_changes_local (tenant_id, host_id, time, previous_time, category, item_key, kind, old_data, new_data, explained_by, related, recorded_at)
		SELECT $T, if(number < 12, 'h1', concat('h', toString(number))), now64(9) - 7200, now64(9) - 10800, if(number < 12, 'package', 'os'), concat('dpkg:p', toString(number)), 'changed', '{}', '{}', '', '', now64(3) FROM numbers(17)`)
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := pool.Exec(ctx, sql, args...)
		must(err)
	}
	incident := func(state, labels string, opened, resolved string) {
		exec(`INSERT INTO alert_incidents (id, org_id, rule_name, rule_type, severity, series_key, labels, summary, state, opened_at, resolved_at)
			VALUES (gen_random_uuid(), $1, 'Slow', 'apm', 'critical', 'k'||random(), $2::jsonb, 'x', $3, now() - $4::interval, CASE WHEN $5 = '' THEN NULL ELSE now() - NULLIF($5, '')::interval END)`, orgID, labels, state, opened, resolved)
	}
	incident("open", `{"service.name": "svc-3"}`, "20 minutes", "")
	incident("resolved", `{"service.name": "svc-9"}`, "3 hours", "2 hours")
	st := security.NewStore(pool, "")
	now := time.Now().UTC()
	_, err = st.Observe(ctx, orgID, []security.Observation{{Source: security.SourceRules, RuleID: "x-root-login", Kind: security.KindEvent, EventKey: [16]byte{1}, Severity: "critical", Title: "Root signs in with a password",
		Subject: security.Subject{Type: "host", ID: "h2", Name: "web-2"}, Item: "ssh", ObservedAt: now}})
	must(err)
	exec(`INSERT INTO security_sensors (org_id, host_id, host_name, first_contact_at, last_contact_at) VALUES ($1, 'h2', 'web-2', now() - interval '9 days', now() - interval '2 hours'), ($1, 'h1', 'web-1', now(), now())`, orgID)

	// Another tenant has something of its own.
	must(conn.Exec(ctx, `INSERT INTO openlog.hosts_local (tenant_id, host_id, host_name, last_seen) VALUES ('`+tenantB+`', 'secret', 'secret-host', now64(3))`))

	raw, err := os.ReadFile("../../docs/contracts/openapi.yaml")
	must(err)
	var openapi struct {
		Components struct{ Schemas map[string]any }
	}
	must(yaml.Unmarshal(raw, &openapi))
	spec := contract(openapi.Components.Schemas)
	get := func(c *client, rng string) (overviewDoc, string) {
		t.Helper()
		rec := c.do("GET", "/api/v1/overview?range="+rng, nil)
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return decode[overviewDoc](t, rec), rec.Body.String()
	}
	for _, rng := range []string{"1h", "24h", "7d"} {
		s.overviews = overviewCache{}
		_, _ = get(a, rng) // the files are read from the page cache, as in a running installation
		s.overviews = overviewCache{}
		must(conn.Exec(ctx, "SYSTEM FLUSH LOGS"))
		from := time.Now()
		doc, body := get(a, rng)
		var plain any
		must(json.Unmarshal([]byte(body), &plain))
		spec.check(t, rng, map[string]any{"$ref": "#/components/schemas/Overview"}, plain)
		took := time.Since(from)
		must(conn.Exec(ctx, "SYSTEM FLUSH LOGS"))
		var queries, rows, bytes, slowest, mem uint64
		must(conn.QueryRow(ctx, `SELECT count(), sum(read_rows), sum(read_bytes), max(query_duration_ms), max(memory_usage)::UInt64 FROM system.query_log
			WHERE type = 'QueryFinish' AND is_initial_query AND query LIKE '%tenant_id%' AND event_time_microseconds >= fromUnixTimestamp64Micro($1)`, from.UnixMicro()).Scan(&queries, &rows, &bytes, &slowest, &mem))
		t.Logf("%s: %v, answer %d kB, %d ClickHouse queries, %d M rows, %d MB read, slowest %d ms, most memory %d MB", rng, took.Round(time.Millisecond), len(body)/1024, queries, rows/1e6, bytes/1e6, slowest, mem/1e6)
		if os.Getenv("OVERVIEW_COST") != "" {
			rs, err := conn.Query(ctx, `SELECT query_duration_ms, read_rows, substring(replaceRegexpAll(query, '\\s+', ' '), 1, 130) FROM system.query_log WHERE type = 'QueryFinish' AND is_initial_query AND query LIKE '%tenant_id%'
				AND event_time_microseconds >= fromUnixTimestamp64Micro($1) ORDER BY query_duration_ms DESC LIMIT 8`, from.UnixMicro())
			must(err)
			for rs.Next() {
				var d, r uint64
				var q string
				must(rs.Scan(&d, &r, &q))
				t.Logf("   %5d ms %9d rows %s", d, r, q)
			}
			rs.Close()
		}
		if took > 5*time.Second {
			t.Errorf("%s took %v", rng, took)
		}
		if strings.Contains(body, "secret-host") || strings.Contains(body, `"failed"`) {
			t.Errorf("%s: %.3000s", rng, body)
		}
		if doc.New || doc.Status.State != "attention" {
			t.Errorf("%s: status %+v", rng, doc.Status)
		}
		kinds := map[string]overviewItem{}
		disks := 0
		for _, x := range doc.First.Items {
			kinds[x.Kind] = x
			if x.Kind == "disk" {
				disks++
			}
		}
		if disks != 1 {
			t.Errorf("%s: a disk that is mounted twice is %d lines", rng, disks)
		}
		if d := kinds["incident"].Deployment; d == nil || d.Version != "2.0" || d.Service != "svc-3" {
			t.Errorf("%s: the incident does not name the deployment before it: %+v", rng, kinds["incident"])
		}
		if kinds["host_silent"].Name != "web-39" || kinds["finding"].Name != "web-2" {
			t.Errorf("%s: %+v", rng, doc.First.Items)
		}
		if d := kinds["disk"]; d.Mount != "/data" || d.FullAt == nil || d.FullAt.Sub(now).Hours() < 80 || d.FullAt.Sub(now).Hours() > 110 {
			t.Errorf("%s: a disk at 92 %% that grows 2 %% a day is full in 4 days: %+v", rng, d)
		}
		if len(doc.Status.Gaps) != 1 || doc.Status.Gaps[0].Kind != "sensor_silent" || doc.Status.Gaps[0].Name != "web-2" {
			t.Errorf("%s: %+v", rng, doc.Status.Gaps)
		}
		m := doc.Machines
		busiest, rest := "web-39", 37
		if rng == "1h" { // it was silent all that hour
			busiest, rest = "web-38", 36
		}
		if m.Running != 39 || m.Silent != 1 || len(m.CPU.Hosts) != 3 || m.CPU.Hosts[0].HostName != busiest || m.CPU.RestCount != rest || len(m.CPU.Hosts[1].Values) != len(doc.Times) {
			t.Errorf("%s: machines %+v", rng, m.CPU)
		}
		// 60 kB a minute in each direction.
		if v := m.Network.Hosts[0].Values[len(doc.Times)/2]; v == nil || *v < 1990 || *v > 2010 {
			t.Errorf("%s: network %v", rng, v)
		}
		ap := doc.Applications
		if ap.Services != 12 || ap.Requests.Value == nil || *ap.Requests.Value < 2300 || *ap.Requests.Value > 2500 || ap.Requests.Previous == nil || ap.Slowest[0].ServiceName != "svc-3" || ap.Failing[0].ServiceName != "svc-5" {
			t.Errorf("%s: applications %+v", rng, ap)
		}
		for i, v := range ap.Requests.Values {
			if v != nil && (*v < 2000 || *v > 5000) {
				t.Errorf("%s: %v requests a minute in bucket %d of %d", rng, *v, i, len(ap.Requests.Values))
			}
		}
		if minutes := map[string]float64{"1h": 60, "24h": 1440, "7d": 10080}[rng]; ap.Visits.Value == nil || *ap.Visits.Value < minutes*0.97 || *ap.Visits.Value > minutes*1.03 {
			t.Errorf("%s: visits %v", rng, ap.Visits)
		}
		if doc.Security.Critical != 1 || doc.Security.Hosts != 40 || doc.Security.WithoutSensor != 38 || doc.Security.Opened[29] != 1 {
			t.Errorf("%s: security %+v", rng, doc.Security)
		}
		if rng != "1h" {
			ch := map[string]overviewChange{}
			for _, x := range doc.Changes.Items {
				ch[x.Kind+x.Category] = x
			}
			if ch["inventorypackage"].Count != 12 || ch["inventorypackage"].Name != "web-1" || ch["inventoryos"].HostCount != 5 || ch["deployment"].Version != "2.0" || ch["incident_ended"].DurationSeconds != 3600 {
				t.Errorf("%s: changes %+v", rng, doc.Changes.Items)
			}
		}
	}

	// A viewer does not see findings, not even as a number.
	viewer := &client{t: t, h: env.h, bearer: createKey(t, a, "viewer", "viewer")}
	doc, body := get(viewer, "24h")
	if doc.Security != nil || strings.Contains(body, "Root signs in") || strings.Contains(body, `"finding"`) || strings.Contains(body, "sensor_silent") {
		t.Error("a viewer sees security")
	}
	if doc, _ := get(b, "24h"); doc.Machines.Running != 1 || doc.Status.State != "ok" || doc.New {
		t.Errorf("the other organization: %+v", doc.Status)
	}

	// The layout belongs to the person and the organization.
	rec := a.do("PUT", "/api/v1/users/me/overview", map[string]any{"order": []string{"security", "first"}, "hidden": []string{"checks"}})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"order":["security","checks","first","changes","anomalies","machines","applications"]`) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if rec := a.do("GET", "/api/v1/users/me/overview", nil); !strings.Contains(rec.Body.String(), `"hidden":["checks"]`) {
		t.Errorf("not kept: %s", rec.Body)
	}
	if rec := b.do("GET", "/api/v1/users/me/overview", nil); !strings.Contains(rec.Body.String(), `"hidden":[]`) {
		t.Errorf("somebody else's: %s", rec.Body)
	}
	if rec := viewer.do("PUT", "/api/v1/users/me/overview", map[string]any{}); rec.Code != 403 {
		t.Errorf("an API key has no page: %d", rec.Code)
	}

	// A part that cannot be read is named, and the rest is there.
	must(conn.Exec(ctx, "RENAME TABLE openlog.apm_transactions_1m TO openlog.apm_transactions_1m_away"))
	defer func() {
		_ = conn.Exec(context.Background(), "RENAME TABLE openlog.apm_transactions_1m_away TO openlog.apm_transactions_1m")
	}()
	s.overviews = overviewCache{}
	doc, _ = get(a, "24h")
	if doc.Applications.State != "failed" || doc.Machines.State != "ok" || doc.First.Total == 0 {
		t.Errorf("applications %s, machines %s, %d lines", doc.Applications.State, doc.Machines.State, doc.First.Total)
	}
}

func postgresExec(dsn, sql string, args ...any) (int64, error) {
	p, err := postgres.Open(context.Background(), postgres.Options{DSN: dsn, MaxConns: 1})
	if err != nil {
		return 0, err
	}
	defer p.Close()
	tag, err := p.Exec(context.Background(), sql, args...)
	return tag.RowsAffected(), err
}

type overviewItem struct {
	Kind, Name string
	Count      int
	Mount      string     `json:"mountpoint"`
	FullAt     *time.Time `json:"full_at"`
	Deployment *overviewDeployJSON
}

type overviewChange struct {
	Kind, Name, Category, Version string
	Count                         int
	HostCount                     int `json:"host_count"`
	DurationSeconds               int `json:"duration_seconds"`
}

// overviewDoc is the answer as a console reads it.
type overviewDoc struct {
	New    bool
	Times  []int64
	Status overviewStatusJSON
	First  struct {
		Total int
		Items []overviewItem
	}
	Changes      struct{ Items []overviewChange }
	Machines     overviewMachinesJSON
	Applications overviewApplicationsJSON
	Security     *overviewSecurityJSON
}
