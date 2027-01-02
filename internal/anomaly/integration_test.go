//go:build integration

// The detection over real PostgreSQL and ClickHouse (OPENLOG_TEST_POSTGRES_DSN, OPENLOG_TEST_CLICKHOUSE_ADDR).
package anomaly

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

type directInserter struct{ conn clickhouse.Conn }

func (d directInserter) Insert(ctx context.Context, table string, _, columns []string, _ string, rows [][]any) error {
	b, err := d.conn.PrepareBatch(ctx, "INSERT INTO openlog."+table+"_local ("+strings.Join(columns, ", ")+")")
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := b.Append(r...); err != nil {
			return err
		}
	}
	return b.Send()
}

type env struct {
	t           *testing.T
	pool        *pgxpool.Pool
	conn        clickhouse.Conn
	db          *query.DB
	store       *Store
	engine      *Engine
	now         time.Time
	org, tenant string
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) ch(sql string, args ...any) {
	e.t.Helper()
	e.must(e.conn.Exec(e.t.Context(), sql, args...))
}

func setup(t *testing.T) *env {
	dsn, addr := os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN and OPENLOG_TEST_CLICKHOUSE_ADDR are not set")
	}
	e, ctx := &env{t: t}, t.Context()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	var err error
	e.pool, err = postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "anomaly-test"})
	e.must(err)
	t.Cleanup(e.pool.Close)
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	e.must(err)
	e.must(postgres.Migrate(ctx, e.pool, ms, log))
	e.conn, err = clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	e.must(err)
	t.Cleanup(func() { _ = e.conn.Close() })
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	e.must(err)
	e.must(migrate.Run(ctx, e.conn, cms, log))
	e.db = query.New(e.conn, "openlog", 60*time.Second)
	// Noon of yesterday: a fixed hour, and nothing of it is in the future.
	e.now = time.Now().UTC().Truncate(24 * time.Hour).Add(-12 * time.Hour)
	e.store = NewStore(e.pool, "https://openlog.example")
	e.store.SetClock(func() time.Time { return e.now })
	_, err = e.pool.Exec(ctx, `UPDATE anomaly_state SET next_at = 'infinity'`) // leftovers of another run
	e.must(err)
	e.org, e.tenant = e.organization()
	e.engine = e.newEngine()
	return e
}

func (e *env) newEngine() *Engine {
	return NewEngine(Options{Instance: uuid.NewString(), Store: e.store, DB: e.db, Insert: directInserter{e.conn}, Now: func() time.Time { return e.now },
		Log: slog.New(slog.NewTextHandler(os.Stderr, nil))})
}

func (e *env) organization() (org, tenant string) {
	org, tenant = uuid.NewString(), "anomaly-"+uuid.NewString()[:8]
	_, err := e.pool.Exec(e.t.Context(), `INSERT INTO organizations (id, name, tenant_id, locale) VALUES ($1, 'Acme', $2, 'tr')`, org, tenant)
	e.must(err)
	e.t.Cleanup(func() { _, _ = e.pool.Exec(context.Background(), `DELETE FROM organizations WHERE id = $1`, org) })
	return org, tenant
}

// service writes minutes of a service that ends at the minute `to`: requests a minute, their duration and the share that fails.
func (e *env) service(tenant, name string, from, to time.Time, perMinute, ms, failing float64, version string) {
	n := int(to.Sub(from) / time.Minute)
	e.ch(`INSERT INTO openlog.apm_transactions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, transaction_type, transaction_name, requests, samples, errors,
			duration_sum_ms, duration_max_ms, duration_hist, ok_hist)
		SELECT ?, ?, '', 'prod', toDateTime(?) + number * 60, 'web', 'GET /', r, toUInt64(r), r * ?, r * ?, ?, ([toInt16(ceil(8 * log2(?)))], [r]), ([toInt16(1)], [r])
		FROM (SELECT number, round(? * (0.9 + 0.2 * (cityHash64(number, ?) % 1000) / 1000)) AS r FROM numbers(?))`,
		tenant, name, from.Unix(), failing, ms, ms, ms, perMinute, name, n)
	e.ch(`INSERT INTO openlog.apm_service_versions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, service_version, span_count, first_seen, last_seen)
		SELECT ?, ?, '', 'prod', toDateTime(?) + number * 60, ?, 10, toDateTime(?) + number * 60, toDateTime(?) + number * 60 FROM numbers(?)`, tenant, name, from.Unix(), version, from.Unix(), from.Unix(), n)
}

func (e *env) host(tenant, id string, from, to time.Time, cpu float64) {
	n := int(to.Sub(from) / time.Minute)
	e.ch(`INSERT INTO openlog.metrics_1m_local (tenant_id, metric_name, host_id, series_id, timestamp, metric_type, is_monotonic, unit, service_name, attributes, value_min, value_max, value_sum, value_count, value_last)
		SELECT ?, m, ?, cityHash64(m, k), toDateTime(?) + number * 60, 'gauge', false, '1', '', map(a, k), v, v, v, 1, argMaxState(v, toDateTime64(toDateTime(?) + number * 60, 9, 'UTC'))
		FROM (SELECT number, tupleElement(x, 1) AS m, tupleElement(x, 2) AS a, tupleElement(x, 3) AS k, tupleElement(x, 4) * (0.95 + 0.1 * (cityHash64(number, m) % 100) / 100) AS v
			FROM numbers(?) ARRAY JOIN [('system.cpu.utilization', 'cpu.mode', 'user', ?), ('system.cpu.utilization', 'cpu.mode', 'idle', 0.5), ('system.memory.utilization', 'system.memory.state', 'used', 0.4),
				('system.filesystem.utilization', 'system.filesystem.mountpoint', '/', 0.5)] AS x)
		GROUP BY number, m, a, k, v`, tenant, id, from.Unix(), from.Unix(), n, cpu)
	e.ch(`INSERT INTO openlog.hosts_local (tenant_id, host_id, host_name, last_seen) VALUES (?, ?, 'web-1', ?)`, tenant, id, to)
}

func (e *env) site(tenant, name string, from, to time.Time, perMinute float64) {
	n := int(to.Sub(from) / time.Minute)
	e.ch(`INSERT INTO openlog.rum_page_views_1m_local (tenant_id, app, deployment_environment, timestamp, route, page_view_kind, device_type, browser_name, views, samples, duration_sum_ms, duration_max_ms, duration_hist)
		SELECT ?, ?, 'prod', toDateTime(?) + number * 60, '/', 'load', 'desktop', 'Chrome', ?, ?, 1, 1, ([toInt16(80)], [toFloat64(?)]) FROM numbers(?)`, tenant, name, from.Unix(), perMinute, uint64(perMinute), perMinute, n)
	e.ch(`INSERT INTO openlog.analytics_events_local (tenant_id, app, deployment_environment, timestamp, kind, name, session_id, actor_hash, weight)
		SELECT ?, ?, 'prod', toDateTime(?) + intDiv(number, 10) * 60, 'page_view', '/', toString(number % 200), 0, 1 FROM numbers(?)`, tenant, name, from.Unix(), n*10)
}

func (e *env) log(tenant, program string, from, to time.Time, perMinute, errs int) {
	n := int(to.Sub(from) / time.Minute)
	e.ch(`INSERT INTO openlog.logs_local (tenant_id, timestamp, host_id, severity_number, body, attributes)
		SELECT ?, toDateTime64(?, 9, 'UTC') + intDiv(number, ?) * 60, 'h1', if(number % ? < ?, 17, 9), 'x', map('openlog.syslog.identifier', ?) FROM numbers(?)`, tenant, from.Unix(), perMinute, perMinute, errs, program, n*perMinute)
}

// turns lets the engine work until nothing is due.
func (e *env) turns() {
	e.t.Helper()
	for range 200 {
		n, err := e.engine.RunOnce(e.t.Context())
		e.must(err)
		var due int
		e.must(e.pool.QueryRow(e.t.Context(), `SELECT count(*) FROM anomaly_state WHERE next_at <= $1`, e.now.Add(backPause)).Scan(&due))
		if due == 0 {
			break
		}
		if n == 0 || due > 0 {
			e.now = e.now.Add(backPause)
		}
	}
	var problem string
	e.must(e.pool.QueryRow(e.t.Context(), `SELECT last_error FROM anomaly_state WHERE org_id = $1`, e.org).Scan(&problem))
	if problem != "" {
		e.t.Fatal(problem)
	}
}

func (e *env) list(org, state string) []Anomaly {
	e.t.Helper()
	l, _, err := e.store.List(e.t.Context(), org, Filter{State: state, Limit: 100})
	e.must(err)
	return l
}

func names(l []Anomaly) string {
	var out []string
	for _, a := range l {
		out = append(out, a.Subject.Name+" "+a.Signal+" "+a.Direction)
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

func TestDetection(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	channel := uuid.NewString()
	_, err := e.pool.Exec(ctx, `INSERT INTO alert_channels (id, org_id, name, type, enabled, config, secrets) VALUES ($1, $2, 'chat', 'slack', true, '{}', ''), ($3, $2, 'pager', 'pagerduty', true, '{}', '')`, channel, e.org, uuid.NewString())
	e.must(err)
	other, otherTenant := e.organization()

	// Half past eleven is when it starts; the past is four weeks.
	begin := e.now.Add(-30 * time.Minute)
	from := begin.Add(-29 * 24 * time.Hour)
	e.service(e.tenant, "checkout", from, begin, 200, 100, 0, "1.0")
	e.service(e.tenant, "mail", from, e.now.Add(4*time.Hour), 100, 50, 0, "7")
	e.service(otherTenant, "checkout", from, e.now.Add(4*time.Hour), 200, 100, 0, "1.0")
	e.host(e.tenant, "h1", from, begin, 0.2)
	e.ch(`INSERT INTO openlog.apm_service_hosts_local (tenant_id, host_id, service_name, deployment_environment, first_seen, last_seen) VALUES (?, 'h1', 'checkout', 'prod', ?, ?)`, e.tenant, from, e.now)
	e.site(e.tenant, "shop", from, e.now.Add(4*time.Hour), 30)
	e.log(e.tenant, "nginx", begin.Add(-10*24*time.Hour), e.now.Add(4*time.Hour), 20, 0)
	e.now = begin
	started := time.Now()
	e.turns()
	t.Logf("history read in %s", time.Since(started).Round(time.Millisecond))
	// openlog has just started, so nothing may begin for two turns.
	for range 3 {
		e.now = e.now.Add(5 * time.Minute)
		end := e.now
		e.service(e.tenant, "checkout", end.Add(-5*time.Minute), end, 200, 100, 0, "1.0")
		e.host(e.tenant, "h1", end.Add(-5*time.Minute), end, 0.2)
		e.turns()
	}
	if l := e.list(e.org, "all"); len(l) != 0 {
		t.Fatalf("a quiet day: %s", names(l))
	}
	c, err := e.store.Coverage(ctx, e.org)
	e.must(err)
	if c.Watched != 5 || c.State != CoverageOK || c.Learning != 0 {
		t.Fatalf("coverage %+v", c)
	}

	// A bad deployment: slow, failing, and the host is busy.
	e.now = e.now.Truncate(5 * time.Minute)
	bad := e.now
	for range 5 {
		e.service(e.tenant, "checkout", e.now, e.now.Add(5*time.Minute), 200, 900, 0.3, "1.1")
		e.host(e.tenant, "h1", e.now, e.now.Add(5*time.Minute), 0.97)
		e.now = e.now.Add(5 * time.Minute)
		next := e.now
		e.now = e.now.Add(4 * time.Minute)
		e.turns()
		e.now = next
	}
	active := e.list(e.org, "active")
	if got := names(active); got != "checkout error_rate up, checkout response_time up, web-1 cpu up" {
		t.Fatalf("found %s", got)
	}
	for _, a := range active {
		if a.GroupID != active[0].GroupID || a.IncidentID == "" || a.IncidentID != active[0].IncidentID {
			t.Errorf("%s %s is a story of its own", a.Subject.Name, a.Signal)
		}
		if d := a.StartedAt.Sub(bad); d < -5*time.Minute || d > 5*time.Minute {
			t.Errorf("%s began at %s instead of %s", a.Signal, a.StartedAt, bad)
		}
		if a.Deployment == nil || a.Deployment.Version != "1.1" || a.Deployment.PreviousVersion != "1.0" {
			t.Errorf("%s: deployment %+v", a.Signal, a.Deployment)
		}
		if a.Signal == "error_rate" && a.Severity != SeverityCritical {
			t.Errorf("30%% errors of a busy service are %s", a.Severity)
		}
	}
	// One message to each channel: a critical one pages.
	var kinds []string
	rows, err := e.pool.Query(ctx, `SELECT channel_type || ' ' || kind FROM alert_notifications WHERE org_id = $1 ORDER BY seq`, e.org)
	e.must(err)
	for rows.Next() {
		var k string
		e.must(rows.Scan(&k))
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	if got := strings.Join(kinds, ", "); got != "pagerduty opened, slack opened" {
		t.Fatalf("messages: %s", got)
	}
	var payload []byte
	e.must(e.pool.QueryRow(ctx, `SELECT payload FROM alert_notifications WHERE org_id = $1 AND channel_type = 'slack'`, e.org).Scan(&payload))
	var ev notify.Event
	e.must(json.Unmarshal(payload, &ev))
	if ev.Change == nil || !ev.Change.Explain || ev.Rule.Type != alert.TypeSuddenChange || !strings.Contains(ev.Incident.URL, "/anomalies/"+ev.Change.AnomalyID) {
		t.Errorf("payload %s", payload)
	}
	if l := e.list(other, "all"); len(l) != 0 {
		t.Errorf("the other organization has %s", names(l))
	}
	if _, err := e.store.Get(ctx, other, active[0].ID); err != ErrNotFound {
		t.Errorf("another organization reads the anomaly: %v", err)
	}
	if _, err := e.store.MarkExpected(ctx, other, active[0].ID, ScopeOnce, alert.Actor{}); err != ErrNotFound {
		t.Errorf("another organization calls it normal: %v", err)
	}

	// The curve has the normal range and the change.
	sc, err := e.db.Scope(e.tenant)
	e.must(err)
	for _, a := range active {
		if a.Signal != "response_time" {
			continue
		}
		curve, err := Curve(ctx, sc, &a, DefaultSettings(), nil, e.now)
		e.must(err)
		in, out := 0, 0
		for _, p := range curve {
			if p.Value > p.High {
				out++
			} else if p.Value >= p.Low {
				in++
			}
		}
		if in < 60 || out < 3 {
			t.Errorf("curve of %d points: %d inside, %d outside", len(curve), in, out)
		}
	}

	// Another process takes over and goes on with what is active.
	e.must(e.store.release(ctx, e.engine.o.Instance))
	e.engine = e.newEngine()

	// The CPU is called normal for good; the rest gets well again.
	for _, a := range active {
		if a.Signal == "cpu" {
			_, err := e.store.MarkExpected(ctx, e.org, a.ID, ScopeSignal, alert.Actor{Email: "ops@example.com"})
			e.must(err)
		}
	}
	for range 6 {
		e.service(e.tenant, "checkout", e.now, e.now.Add(5*time.Minute), 200, 100, 0, "1.2")
		e.host(e.tenant, "h1", e.now, e.now.Add(5*time.Minute), 0.97)
		e.now = e.now.Add(5 * time.Minute)
		next := e.now
		e.now = e.now.Add(4 * time.Minute)
		e.turns()
		e.now = next
	}
	if l := e.list(e.org, "active"); len(l) != 0 {
		t.Fatalf("still active: %s", names(l))
	}
	var state, reason string
	e.must(e.pool.QueryRow(ctx, `SELECT state, resolve_reason FROM alert_incidents WHERE id = $1`, active[0].IncidentID).Scan(&state, &reason))
	if state != "resolved" || reason != "recovered" {
		t.Errorf("incident %s (%s)", state, reason)
	}
	var resolved int
	e.must(e.pool.QueryRow(ctx, `SELECT count(*) FROM alert_notifications WHERE org_id = $1 AND kind = 'resolved'`, e.org).Scan(&resolved))
	if resolved != 2 {
		t.Errorf("%d messages that it is over", resolved)
	}
	set, err := e.store.Settings(ctx, e.org)
	e.must(err)
	if len(set.Muted) != 1 || set.Muted[0].Signal != "cpu" || set.Muted[0].Name != "web-1" {
		t.Errorf("muted %+v", set.Muted)
	}

	// The next one goes out without the explanation, and during a maintenance window there is none.
	_, err = e.pool.Exec(ctx, `INSERT INTO alert_mutes (org_id, name, starts_at, ends_at, matchers) VALUES ($1, 'maintenance', $2, $3, '[{"label": "service.name", "op": "eq", "value": "mail"}]')`, e.org, e.now.Add(-time.Hour), e.now.Add(30*time.Minute))
	e.must(err)
	e.ch(`ALTER TABLE openlog.apm_transactions_1m_local DELETE WHERE tenant_id = ? AND service_name = 'mail' AND timestamp >= ? SETTINGS mutations_sync = 1`, e.tenant, e.now)
	for i := range 9 {
		e.service(e.tenant, "checkout", e.now, e.now.Add(5*time.Minute), 200, 100, 0, "1.2")
		e.host(e.tenant, "h1", e.now, e.now.Add(5*time.Minute), 0.2)
		e.now = e.now.Add(5 * time.Minute)
		next := e.now
		e.now = e.now.Add(4 * time.Minute)
		e.turns()
		e.now = next
		if l := e.list(e.org, "active"); i < 4 && len(l) != 0 {
			t.Fatalf("during maintenance: %s", names(l))
		}
	}
	active = e.list(e.org, "active")
	if got := names(active); got != "mail requests down" {
		t.Fatalf("after the maintenance: %s", got)
	}
	if active[0].Severity != SeverityCritical || active[0].Value != 0 || !slices.Contains(active[0].Why, "stopped") {
		t.Errorf("%+v", active[0])
	}
	e.must(e.pool.QueryRow(ctx, `SELECT payload FROM alert_notifications WHERE org_id = $1 AND channel_type = 'slack' AND kind = 'opened' ORDER BY seq DESC LIMIT 1`, e.org).Scan(&payload))
	ev = notify.Event{}
	e.must(json.Unmarshal(payload, &ev))
	if ev.Change == nil || ev.Change.Subject != "mail" || ev.Change.Explain {
		t.Errorf("payload %s", payload)
	}

	// Switched off: everything ends, and nothing is watched.
	set.Enabled = false
	_, err = e.store.UpdateSettings(ctx, e.org, set, alert.Actor{})
	e.must(err)
	e.turns()
	if l := e.list(e.org, "active"); len(l) != 0 {
		t.Errorf("switched off: %s", names(l))
	}
	if c, err = e.store.Coverage(ctx, e.org); err != nil || c.State != CoverageOff {
		t.Errorf("coverage %+v %v", c, err)
	}
	var written int32
	e.must(e.conn.QueryRow(ctx, `SELECT toInt32(count()) FROM openlog.anomaly_points_local FINAL WHERE tenant_id = ?`, e.tenant).Scan(&written))
	t.Logf("%d stored values", written)
}

// TestLoad measures a large organization: OPENLOG_ANOMALY_LOAD=services,hosts.
func TestLoad(t *testing.T) {
	var services, hosts int
	if n, _ := fmt.Sscanf(os.Getenv("OPENLOG_ANOMALY_LOAD"), "%d,%d", &services, &hosts); n != 2 {
		t.Skip("OPENLOG_ANOMALY_LOAD is not set")
	}
	e := setup(t)
	from, to := e.now.Add(-29*24*time.Hour), e.now.Add(2*time.Hour)
	minutes := int(to.Sub(from) / time.Minute)
	for d := 0; d < minutes; d += 1440 {
		e.ch(`INSERT INTO openlog.apm_transactions_1m_local (tenant_id, service_name, deployment_environment, timestamp, transaction_type, transaction_name, requests, samples, errors, duration_sum_ms, duration_max_ms, duration_hist, ok_hist)
			SELECT ?, concat('svc-', toString(s.number)), 'prod', toDateTime(?) + (? + m.number) * 60, 'web', concat('GET /', toString(x.number)), 40 + rand() % 10, 40, 0, 4000, 300, ([toInt16(50), toInt16(54)], [38., 2.]), ([toInt16(50)], [40.])
			FROM numbers(?) AS s, numbers(1440) AS m, numbers(5) AS x`, e.tenant, from.Unix(), d, services)
		e.ch(`INSERT INTO openlog.metrics_1m_local (tenant_id, metric_name, host_id, series_id, timestamp, metric_type, attributes, value_min, value_max, value_sum, value_count)
			SELECT ?, ['system.cpu.utilization', 'system.memory.utilization', 'system.filesystem.utilization', 'system.network.io'][x.number % 4 + 1], concat('h', toString(s.number)), x.number, toDateTime(?) + (? + m.number) * 60, 'gauge',
				map('cpu.mode', 'user', 'system.memory.state', 'used', 'network.io.direction', 'receive'), 0.1, 0.1, 0.1 + (rand() % 100) / 2000, 1
			FROM numbers(?) AS s, numbers(1440) AS m, numbers(20) AS x`, e.tenant, from.Unix(), d, hosts)
	}
	e.ch(`SYSTEM FLUSH LOGS`)
	measure := func(what string, fn func()) {
		mark, started := time.Now(), time.Now()
		fn()
		took := time.Since(started)
		e.ch(`SYSTEM FLUSH LOGS`)
		var queries, rows, bytes, memory uint64
		e.must(e.conn.QueryRow(t.Context(), `SELECT count(), sum(read_rows), sum(read_bytes), max(memory_usage) FROM system.query_log WHERE type = 'QueryFinish' AND query_kind = 'Select' AND query_start_time_microseconds >= fromUnixTimestamp64Micro(?)
			AND log_comment LIKE ?`, mark.UnixMicro(), "%"+e.tenant+"%").Scan(&queries, &rows, &bytes, &memory))
		t.Logf("%-28s %8s %4d queries, %11d rows, %6d MB read, %4d MB most memory", what, took.Round(10*time.Millisecond), queries, rows, bytes>>20, memory>>20)
	}
	measure("history", e.turns)
	e.now = e.now.Truncate(time.Hour).Add(20 * time.Minute)
	measure("turn with a new frame", e.turns)
	for range 3 {
		e.now = e.now.Add(5 * time.Minute)
		measure("turn", e.turns)
	}
	c, err := e.store.Coverage(t.Context(), e.org)
	e.must(err)
	t.Logf("%+v", c)
	if l := e.list(e.org, "all"); len(l) > 0 {
		t.Errorf("found %d in noise: %s", len(l), names(l[:min(len(l), 5)]))
	}
}
