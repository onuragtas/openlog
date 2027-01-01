//go:build integration

// The timeline of a finding against real PostgreSQL and ClickHouse (see explorer_integration_test.go for the setup).
package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// apmxEnv is an openlog with an organization, a real PostgreSQL and a real ClickHouse.
type apmxEnv struct {
	t      *testing.T
	pool   *pgxpool.Pool
	conn   clickhouse.Conn
	db     *query.DB
	srv    *Server
	store  *security.Store
	owner  *client
	other  *client // owner of another organization
	tenant string
	orgID  string
	e      *accountEnv
}

func newApmxEnv(t *testing.T) *apmxEnv {
	dsn, addr := os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN and OPENLOG_TEST_CLICKHOUSE_ADDR are not set")
	}
	ctx := t.Context()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-timeline-test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	pms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, pms, quiet); err != nil {
		t.Fatal(err)
	}
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run(ctx, conn, cms, quiet); err != nil {
		t.Fatal(err)
	}
	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quiet)
	x := &apmxEnv{t: t, pool: pool, conn: conn, tenant: "tl-" + uuid.NewString()}
	x.db = query.New(conn, "openlog", 20*time.Second)
	x.store = security.NewStore(pool, "")
	x.srv = New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 1000}, x.db, svc, quiet, nil)
	x.srv.SetAccounts(svc)
	x.srv.SetSecurity(x.store)
	x.e = &accountEnv{h: x.srv.srv.Handler}
	login := func(tenant string) *client {
		email := uuid.NewString() + "@example.com"
		if _, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Org", OwnerEmail: email, OwnerPassword: ownerPassword}); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			p, err := postgres.Open(context.Background(), postgres.Options{DSN: dsn, MaxConns: 1})
			if err == nil {
				_, _ = p.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
				p.Close()
			}
		})
		return x.e.login(t, email, ownerPassword)
	}
	x.owner, x.other = login(x.tenant), login("tl-other-"+uuid.NewString())
	if err := pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE tenant_id = $1`, x.tenant).Scan(&x.orgID); err != nil {
		t.Fatal(err)
	}
	return x
}

func (x *apmxEnv) insert(into string, rows ...[]any) {
	x.t.Helper()
	b, err := x.conn.PrepareBatch(x.t.Context(), "INSERT INTO openlog."+into)
	if err != nil {
		x.t.Fatal(err)
	}
	for _, r := range rows {
		if err := b.Append(r...); err != nil {
			x.t.Fatal(err)
		}
	}
	if err := b.Send(); err != nil {
		x.t.Fatal(err)
	}
}

func (x *apmxEnv) get(c *client, path string, want int, into any) {
	x.t.Helper()
	rec := c.do(http.MethodGet, path, nil)
	if rec.Code != want {
		x.t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
	}
	if into != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			x.t.Fatal(err)
		}
	}
}

type timelineBody struct {
	At     string `json:"at"`
	Basis  string `json:"basis"`
	Events []struct {
		timelineEventJSON
	} `json:"events"`
	Truncated bool                 `json:"truncated"`
	Sources   []timelineSourceJSON `json:"sources"`
	Scope     struct {
		HostID    string   `json:"host_id"`
		Services  []string `json:"services"`
		Addresses []string `json:"addresses"`
	} `json:"scope"`
}

type fakeHostEvents []security.HostEvent

func (f fakeHostEvents) HostEvents(_ context.Context, _, hostID string, _, _ time.Time, _ int) ([]security.HostEvent, error) {
	if hostID != "h1" {
		return nil, nil
	}
	return f, nil
}

func eventKey(s string) (k [16]byte) { copy(k[:], s); return k }

func TestFindingTimeline(t *testing.T) {
	x := newApmxEnv(t)
	ctx := t.Context()
	at := time.Now().UTC().Truncate(time.Minute).Add(-3 * time.Hour)
	const attacker = "203.0.113.7"

	login := security.Observation{Source: security.SourceRules, RuleID: "openlog.ssh-login-new-source", Kind: security.KindEvent, Severity: "high",
		Title: "SSH login from a new source", Subject: security.Subject{Type: "host", ID: "h1", Name: "web-1"}, Item: "root from " + attacker, ObservedAt: at,
		EventKey: eventKey("a"), Evidence: []security.Evidence{{At: at, Text: "Accepted password for root from " + attacker, Attributes: map[string]string{"src_ip": attacker}}}}
	near := login
	near.RuleID, near.Severity, near.Title, near.Item, near.EventKey, near.ObservedAt = "openlog.sudo-new-user", "medium", "Unexpected use of sudo", "x", eventKey("b"), at.Add(5*time.Minute)
	near.Evidence = nil
	elsewhere := near // another host, the same address
	elsewhere.Subject.ID, elsewhere.Item, elsewhere.EventKey = "h2", "bob from "+attacker, eventKey("c")
	unrelated := near // another host and an address that only begins the same
	unrelated.Subject.ID, unrelated.Item, unrelated.EventKey = "h3", "bob from "+attacker+"1", eventKey("d")
	old := near
	old.Item, old.EventKey, old.ObservedAt = "old", eventKey("e"), at.Add(-48*time.Hour)
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{login, near, elsewhere, unrelated, old}); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Findings []findingJSON `json:"findings"`
	}
	x.get(x.owner, "/api/v1/security/findings?rule_id=openlog.ssh-login-new-source", 200, &list)
	id := list.Findings[0].ID
	path := "/api/v1/security/findings/" + id + "/timeline"

	// Telemetry of two services, the same host id in another tenant, and the same tenant on another host.
	const spanCols = "spans_local (tenant_id, timestamp, duration_ns, trace_id, span_id, name, kind, service_name, host_id, attributes, is_entry, transaction_type, transaction_name, http_status_code, error_group_id, error_type, error_message)"
	span := func(tenant, host, service string, when time.Time, trace, url string, status int, client string, group int) []any {
		attrs := map[string]string{"url.path": url}
		if client != "" {
			attrs["client.address"] = client
		}
		msg := ""
		if group != 0 {
			msg = "boom password=hunter2"
		}
		return []any{tenant, when, uint64(1000), trace, trace, "GET", "server", service, host, attrs, true, "web", "GET " + url, uint16(status), uint64(group), "E", msg}
	}
	rows := [][]any{
		span(x.tenant, "h1", "shop", at.Add(-10*time.Minute), "probe-ok", "/.env", 200, attacker, 0),
		span(x.tenant, "h1", "shop", at.Add(-10*time.Minute+time.Second), "probe-404", "/.git/config", 404, attacker, 0),
		span(x.tenant, "h1", "shop", at.Add(-20*time.Minute), "wp", "/wp-login.php", 200, "", 0), // a page this application has
		span(x.tenant, "h1", "shop", at.Add(-9*time.Minute), "err", "/pay", 500, "", 77),
		span(x.tenant, "h9", "other-host", at, "h9", "/.env", 200, "", 0),
		span(x.tenant, "h9", "billing", at, "addr", "/export?token=wxyz", 200, attacker, 0),
		span("someone-else", "h1", "secret", at, "leak", "/.env", 200, attacker, 78),
		span(x.tenant, "h1", "shop", at.Add(-30*time.Hour), "outside", "/.env", 200, attacker, 0),
	}
	for i := range 25 {
		rows = append(rows, span(x.tenant, "h1", "shop", at.Add(-8*time.Minute+time.Duration(i)*time.Second), "d"+strconv.Itoa(i), "/login", 401, "", 0))
	}
	x.insert(spanCols, rows...)
	x.insert("apm_service_hosts_local (tenant_id, host_id, service_name, service_namespace, deployment_environment, first_seen, last_seen)",
		[]any{x.tenant, "h1", "shop", "", "prod", at.Add(-100 * time.Hour), at.Add(time.Hour)})
	x.insert("apm_service_versions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, service_version, span_count, first_seen)",
		[]any{x.tenant, "shop", "", "prod", at.Add(-10 * time.Hour), "v1", 10.0, at.Add(-10 * time.Hour)},
		[]any{x.tenant, "shop", "", "prod", at.Add(-15 * time.Minute), "v2", 10.0, at.Add(-15 * time.Minute)})
	x.insert("apm_transactions_1m_local (tenant_id, service_name, timestamp, transaction_type, transaction_name, samples)",
		[]any{x.tenant, "shop", at.Add(-50 * time.Hour), "web", "GET /pay", uint64(1)}, []any{x.tenant, "shop", at.Add(-5 * time.Minute), "web", "GET /pay", uint64(1)},
		[]any{x.tenant, "shop", at.Add(-5 * time.Minute), "web", "POST /upload-shell", uint64(3)})
	x.insert("inventory_changes_local (tenant_id, host_id, time, previous_time, category, item_key, kind, recorded_at)",
		[]any{x.tenant, "h1", at.Add(30 * time.Minute), at.Add(-30 * time.Minute), "user", "eve", "added", at.Add(35 * time.Minute)},
		[]any{x.tenant, "h1", at.Add(30 * time.Minute), at.Add(-30 * time.Minute), "package", "dpkg:app", "changed", at.Add(35 * time.Minute)},
		[]any{x.tenant, "h1", at.Add(-20 * time.Hour), at.Add(-21 * time.Hour), "user", "old", "added", at.Add(-20 * time.Hour)},
		[]any{"someone-else", "h1", at.Add(30 * time.Minute), at.Add(-30 * time.Minute), "user", "secret", "added", at})
	logRow := func(tenant, host string, when time.Time, program, body string) []any {
		return []any{tenant, when, when, host, "web-1", body, map[string]string{"openlog.log.source": "journald", "openlog.syslog.identifier": program, "process.command": program}}
	}
	logs := [][]any{logRow(x.tenant, "h1", at, "sshd", "Accepted password for root from "+attacker+" port 4 ssh2"),
		logRow(x.tenant, "h1", at.Add(time.Minute), "sudo", "root : TTY=pts/0 ; PWD=/ ; USER=root ; COMMAND=/usr/bin/mysql -phunter2"),
		logRow(x.tenant, "h1", at, "myapp", "Accepted password for fake from 198.51.100.9 port 4 ssh2"),
		logRow("someone-else", "h1", at, "sshd", "Accepted password for secret from "+attacker+" port 4 ssh2")}
	for i := range 40 {
		logs = append(logs, logRow(x.tenant, "h1", at.Add(-time.Minute+time.Duration(i)*time.Second), "sshd", "Failed password for invalid user u"+strconv.Itoa(i%3)+" from "+attacker+" port 4 ssh2"))
	}
	x.insert("logs_local (tenant_id, timestamp, observed_timestamp, host_id, host_name, body, attributes)", logs...)

	var tl timelineBody
	x.get(x.owner, path, 200, &tl)
	raw, _ := json.Marshal(tl)
	if tl.Basis != "correlation" || tl.Scope.HostID != "h1" || !slices.Equal(tl.Scope.Services, []string{"shop"}) || !slices.Equal(tl.Scope.Addresses, []string{attacker}) {
		t.Errorf("scope %+v, basis %q", tl.Scope, tl.Basis)
	}
	type sum struct {
		typ, title, relation string
	}
	seen := map[sum]uint64{}
	last := ""
	for _, e := range tl.Events {
		seen[sum{e.Type, e.Title, e.Relation}] += e.Count
		if e.Time < last {
			t.Errorf("not in order: %s after %s", e.Time, last)
		}
		last = e.Time
	}
	for want, n := range map[sum]uint64{
		{"finding_event", "Accepted password for root from " + attacker, "this"}:                             1,
		{"finding_event", "Unexpected use of sudo", "subject"}:                                               1,
		{"finding_event", "Unexpected use of sudo", "address"}:                                               1,
		{"request_probe", "/.env", "host"}:                                                                   2,
		{"status_burst", "", "host"}:                                                                         25,
		{"address_requests", "/export", "address"}:                                                           1,
		{"new_route", "POST /upload-shell", "service"}:                                                       3,
		{"error_group", "boom password=***", "host"}:                                                         1,
		{"login_ok", "Accepted password for root from " + attacker + " port 4 ssh2", "address"}:              1,
		{"login_failed", "Failed password for invalid user u0 from " + attacker + " port 4 ssh2", "address"}: 40,
		{"inventory_change", "eve", "host"}:                                                                  1,
		{"inventory_change", "dpkg:app", "host"}:                                                             1,
		{"deployment", "v2", "service"}:                                                                      1,
	} {
		if seen[want] != n {
			t.Errorf("%+v: %d, want %d", want, seen[want], n)
		}
	}
	for _, no := range []string{"secret", "hunter2", "wxyz", "fake", "outside", "\"old\"", "GET /pay"} {
		if strings.Contains(string(raw), no) {
			t.Errorf("%q is in the timeline", no)
		}
	}
	for _, e := range tl.Events {
		switch {
		case e.Type == "request_probe" && e.Title == "/wp-login.php":
			t.Error("a page that the application has is no probe")
		case e.Type == "request_probe" && (e.Details["answered"] != "1" || e.TraceID != "probe-ok"):
			t.Errorf("the probe that was answered is not the one shown: %+v", e)
		case e.Title == "eve" && (e.NotBefore == nil || e.Details["during_deployment"] != "false"):
			t.Errorf("a new user is not what a release does: %+v", e)
		case e.Title == "dpkg:app" && e.Details["during_deployment"] != "true":
			t.Errorf("a package in a deployment window: %+v", e)
		case e.Type == "error_group" && e.Details["new"] != "true":
			t.Errorf("a new error: %+v", e.Details)
		}
	}
	for _, s := range tl.Sources {
		want := "ok"
		if s.Source == tlEvents {
			want = "unavailable"
		}
		if s.Status != want {
			t.Errorf("%s: %+v", s.Source, s)
		}
	}

	// The same changes in the host's own list: within one snapshot, what a release usually does comes last.
	x.insert("hosts_local (tenant_id, host_id, host_name, last_seen)", []any{x.tenant, "h1", "web-1", at})
	x.insert("inventory_changes_local (tenant_id, host_id, time, previous_time, category, item_key, kind, recorded_at)",
		[]any{x.tenant, "h1", at.Add(90 * time.Minute), at.Add(30 * time.Minute), "listening_port", "tcp:0.0.0.0:1", "added", at.Add(95 * time.Minute)},
		// A deployment somewhere in a day without snapshots explains nothing.
		[]any{x.tenant, "h1", at.Add(40 * time.Minute), at.Add(-20 * time.Hour), "package", "dpkg:long", "changed", at})
	for sort, want := range map[string][]string{"": {"tcp:0.0.0.0:1", "dpkg:long", "eve", "dpkg:app", "old"},
		"?sort=relevance": {"tcp:0.0.0.0:1", "dpkg:long", "eve", "old", "dpkg:app"}, "?sort=relevance&limit=1&offset=4": {"dpkg:app"}} {
		var l struct {
			Changes []changeJSON `json:"changes"`
		}
		x.get(x.owner, "/api/v1/hosts/h1/changes"+sort, 200, &l)
		var got []string
		for _, c := range l.Changes {
			got = append(got, c.Key)
			if c.DuringDeployment != (c.Key == "dpkg:app") {
				t.Errorf("%s: during a deployment %v", c.Key, c.DuringDeployment)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", sort, got, want)
		}
	}

	// With a sensor.
	x.srv.SetHostEvents(fakeHostEvents{{At: at.Add(time.Second), Kind: "connection", Title: "nc " + attacker, Attributes: map[string]string{"destination.address": attacker}}})
	x.e.h, x.owner.h, x.other.h = x.srv.srv.Handler, x.srv.srv.Handler, x.srv.srv.Handler
	x.get(x.owner, path+"?source=host_events", 200, &tl)
	if len(tl.Events) != 1 || tl.Events[0].Type != "host_connection" || tl.Events[0].Relation != "address" || len(tl.Sources) != 1 {
		t.Errorf("host events: %+v", tl)
	}
	// What is closest to the moment stays.
	x.get(x.owner, path+"?limit=2&before=5m&after=5m", 200, &tl)
	if len(tl.Events) != 2 || !tl.Truncated {
		t.Errorf("limit: %d events, truncated %v", len(tl.Events), tl.Truncated)
	}
	for _, bad := range []string{"?before=48h", "?after=x", "?source=nope", "?limit=0", "?at=x"} {
		x.get(x.owner, path+bad, 400, nil)
	}
	x.get(x.other, path, 404, nil)
	member := x.e.addMember(t, x.owner, uuid.NewString()+"@example.com", "member")
	x.get(member, path, 403, nil)
	var n int
	if err := x.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.finding.timeline' AND target_id = $2`, x.orgID, id).Scan(&n); err != nil || n != 3 {
		t.Errorf("%d audit events (%v), want 3", n, err)
	}
}

// A finding that reports a change is labelled and sorted after others of its severity, and nothing else about it changes.
func TestFindingsDuringADeployment(t *testing.T) {
	x := newApmxEnv(t)
	ctx := t.Context()
	at := time.Now().UTC().Truncate(time.Minute).Add(-time.Hour)
	x.insert("apm_service_hosts_local (tenant_id, host_id, service_name, service_namespace, deployment_environment, first_seen, last_seen)",
		[]any{x.tenant, "h1", "shop", "", "prod", at.Add(-100 * time.Hour), at.Add(time.Hour)})
	x.insert("apm_service_versions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, service_version, span_count, first_seen)",
		[]any{x.tenant, "shop", "", "prod", at.Add(-10 * time.Hour), "v1", 10.0, at.Add(-10 * time.Hour)},
		[]any{x.tenant, "shop", "", "prod", at.Add(5 * time.Minute), "v2", 10.0, at.Add(5 * time.Minute)})
	obs := func(item, severity, host string, change bool, when time.Time) security.Observation {
		return security.Observation{Source: "sensor", RuleID: "file-changed", Kind: security.KindEvent, Severity: severity, Title: item, Item: item, Change: change,
			Subject: security.Subject{Type: "host", ID: host}, ObservedAt: when, EventKey: eventKey(item + when.Format("150405")), Evidence: []security.Evidence{{At: when, Text: item}}}
	}
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{obs("in-window", "high", "h1", true, at), obs("not-a-change", "high", "h1", false, at.Add(-time.Minute)),
		obs("other-host", "high", "h2", true, at.Add(-2*time.Minute)), obs("both", "high", "h1", true, at), obs("critical", "critical", "h1", true, at)}); err != nil {
		t.Fatal(err)
	}
	// The same file changed again hours before: one of its changes has no deployment, so the finding has no label.
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{obs("both", "high", "h1", true, at.Add(-5*time.Hour))}); err != nil {
		t.Fatal(err)
	}
	engine := security.NewEngine(x.store, security.ClickHouseLogs{DB: x.db}, security.EngineOptions{RulesDisabled: true, Deployments: hostdeploy.Finder{DB: x.db}.SecurityDeployments})
	runEngine := func() {
		rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		engine.Run(rctx)
	}
	type list struct {
		Findings []findingJSON `json:"findings"`
	}
	var before, after list
	x.get(x.owner, "/api/v1/security/findings", 200, &before)
	runEngine()
	x.get(x.owner, "/api/v1/security/findings", 200, &after)
	var order []string
	for _, f := range after.Findings {
		order = append(order, f.Title)
		labelled := f.Title == "in-window" || f.Title == "critical"
		if (len(f.Deployments) > 0) != labelled {
			t.Errorf("%s: %+v", f.Title, f.Deployments)
		}
		for _, b := range before.Findings {
			if b.ID == f.ID {
				b.Deployments, f.Deployments = nil, nil
				was, _ := json.Marshal(b)
				is, _ := json.Marshal(f)
				if string(was) != string(is) {
					t.Errorf("the label changed the finding:\n%s\n%s", was, is)
				}
			}
		}
	}
	if len(order) != 5 || order[0] != "critical" || order[4] != "in-window" {
		t.Errorf("order %q: a label sorts within a severity only", order)
	}
	// Another change outside a window takes the label away.
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{obs("in-window", "high", "h1", true, at.Add(50*time.Minute))}); err != nil {
		t.Fatal(err)
	}
	runEngine()
	x.get(x.owner, "/api/v1/security/findings?q=in-window", 200, &after)
	if len(after.Findings[0].Deployments) != 0 {
		t.Errorf("still labelled: %+v", after.Findings[0].Deployments)
	}
}

// A source that could not be asked must not say that it has nothing to do with the finding.
func TestTimelineSaysThatTheServiceWasNotFound(t *testing.T) {
	x := newApmxEnv(t)
	at := time.Now().UTC().Add(-time.Hour)
	if _, err := x.store.Observe(t.Context(), x.orgID, []security.Observation{{Source: "acme", RuleID: "r", Kind: security.KindEvent, Severity: "high", Title: "x",
		Subject: security.Subject{Type: "service", ID: "shop"}, Item: "x", ObservedAt: at, EventKey: eventKey("s")}}); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Findings []findingJSON `json:"findings"`
	}
	x.get(x.owner, "/api/v1/security/findings", 200, &list)
	x.conn.Close() // ClickHouse is gone; the finding is in PostgreSQL
	var tl timelineBody
	x.get(x.owner, "/api/v1/security/findings/"+list.Findings[0].ID+"/timeline", 200, &tl)
	status := map[string]string{}
	for _, s := range tl.Sources {
		status[s.Source] = s.Status
	}
	for source, want := range map[string]string{tlFindings: "ok", tlRequests: "failed", tlErrors: "failed", tlDeployments: "failed", tlLogins: "none"} {
		if status[source] != want {
			t.Errorf("%s: %q, want %q", source, status[source], want)
		}
	}
}
