//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// contract compares an answer with openapi.yaml: both consoles are generated from it.
type contract map[string]any

func (c contract) check(t *testing.T, where string, s map[string]any, v any) {
	t.Helper()
	if ref, ok := s["$ref"].(string); ok {
		name := ref[strings.LastIndexByte(ref, '/')+1:]
		s, _ = c[name].(map[string]any)
		if s == nil {
			t.Fatalf("%s: no schema %s", where, name)
		}
	}
	options, ok := s["oneOf"].([]any)
	if !ok {
		options, ok = s["anyOf"].([]any)
	}
	if ok { // something or null
		for _, o := range options {
			if o := o.(map[string]any); (o["type"] == "null") == (v == nil) {
				s = o
				break
			}
		}
		if _, ref := s["$ref"]; ref {
			c.check(t, where, s, v)
			return
		}
	}
	switch x := v.(type) {
	case map[string]any:
		props, _ := s["properties"].(map[string]any)
		if props == nil {
			return
		}
		required, _ := s["required"].([]any)
		for _, r := range required {
			if _, ok := x[r.(string)]; !ok {
				t.Errorf("%s: %s is missing", where, r)
			}
		}
		for k, y := range x {
			p, ok := props[k].(map[string]any)
			if !ok {
				t.Errorf("%s: %s is not in the contract", where, k)
				continue
			}
			c.check(t, where+"."+k, p, y)
		}
	case []any:
		items, _ := s["items"].(map[string]any)
		for _, y := range x {
			c.check(t, where+"[]", items, y)
		}
	case nil:
		if types, ok := s["type"].([]any); s["type"] != "null" && (!ok || !slices.Contains(types, any("null"))) {
			t.Errorf("%s: null", where)
		}
	default:
		if enum, ok := s["enum"].([]any); ok && !slices.Contains(enum, v) {
			t.Errorf("%s: %v is not in %v", where, v, enum)
		}
	}
}

func orgOf(t *testing.T, pool *pgxpool.Pool, tenant string) (id string) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `SELECT id::text FROM organizations WHERE tenant_id = $1`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// The endpoints of D-185 on real databases, each answer against the contract.
func TestSecurityOperationsAPI(t *testing.T) {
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
	raw, err := os.ReadFile("../../docs/contracts/openapi.yaml")
	must(err)
	var doc struct {
		Components struct{ Schemas map[string]any }
	}
	must(yaml.Unmarshal(raw, &doc))
	api := contract(doc.Components.Schemas)
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-operations-test"})
	must(err)
	defer pool.Close()
	pms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	must(err)
	must(postgres.Migrate(ctx, pool, pms, quietLog()))
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	must(err)
	defer conn.Close()
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	must(err)
	must(migrate.Run(ctx, conn, cms, quietLog()))

	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	email, tenant := uuid.NewString()+"@example.com", "ops-"+uuid.NewString()
	_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Ops", OwnerEmail: email, OwnerPassword: ownerPassword})
	must(err)
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
	}()
	store := security.NewStore(pool, "")
	s := New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 1000}, query.New(conn, "openlog", 20*time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	viewer := &client{t: t, h: e.h, bearer: createKey(t, owner, "viewer", "viewer")}
	const base = "/api/v1/security/"
	get := func(name, method, path string, body any, want int) map[string]any {
		t.Helper()
		rec := owner.do(method, base+path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		if want >= 400 || want == 204 {
			return nil
		}
		var v map[string]any
		must(json.Unmarshal(rec.Body.Bytes(), &v))
		if name != "" {
			api.check(t, name, map[string]any{"$ref": "/" + name}, v)
		}
		return v
	}
	each := func(v map[string]any, list, name string, want int) []any {
		t.Helper()
		l, _ := v[list].([]any)
		if len(l) != want {
			t.Fatalf("%s: %d entries, want %d: %v", list, len(l), want, l)
		}
		for _, x := range l {
			api.check(t, name, map[string]any{"$ref": "/" + name}, x)
		}
		return l
	}
	_, err = pool.Exec(ctx, `INSERT INTO agent_hosts (org_id, host_id, host_name, agent_os, last_sync_at) SELECT id, 'h1', 'web-1', 'linux', now() FROM organizations WHERE tenant_id = $1`, tenant)
	must(err)
	now := time.Now().UTC().Truncate(time.Second)
	b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog.logs_local (tenant_id, timestamp, observed_timestamp, service_name, host_id, host_name, body, attributes)")
	must(err)
	for i := range 5 { // all in one second, as a syslog file has them
		must(b.Append(tenant, now.Add(-time.Minute), now, "", "h1", "web-1", fmt.Sprintf("Accepted publickey for user%d from 192.0.2.1 port 1 ssh2", i),
			map[string]string{"openlog.log.source": "journald", "openlog.syslog.identifier": "sshd"}))
	}
	must(b.Send())

	// The log, page by page.
	first := get("SecurityLog", "GET", "log?limit=3&q=ACCEPTED&host_id=h1", nil, 200)
	rest := get("SecurityLog", "GET", "log?limit=3&offset=3&q=ACCEPTED&to="+first["to"].(string), nil, 200)
	seen := map[any]bool{}
	for _, x := range append(first["lines"].([]any), rest["lines"].([]any)...) {
		seen[x.(map[string]any)["text"]] = true
	}
	if len(seen) != 5 || first["has_more"] != true || rest["has_more"] != false || first["keep_days"] != 90.0 {
		t.Fatalf("%v\n%v", first, rest)
	}
	get("", "GET", "log?limit=501", nil, 400)
	get("", "GET", "log?offset=-1", nil, 400)

	c := get("SecurityCoverage", "GET", "coverage", nil, 200)
	hosts := c["hosts"].([]any)
	if len(hosts) != 1 || hosts[0].(map[string]any)["system_log"] != true || len(c["techniques"].([]any)) == 0 {
		t.Fatalf("%v", hosts)
	}

	// The report (security_report.go).
	_, err = store.ApplyRun(ctx, orgOf(t, pool, tenant), security.Run{Scanner: "trivy", Key: "1", Scopes: []string{"image:shop"}, Status: security.RunComplete, StartedAt: now,
		Findings: []security.Observation{{RuleID: "CVE-1", Severity: security.SeverityHigh, Title: "x", Subject: security.Subject{Type: "image", ID: "shop"}}}})
	must(err)
	_, err = pool.Exec(ctx, `INSERT INTO security_blocks (org_id, address, reason, created_email, created_at, expires_at) SELECT id, '192.0.2.7', 'x', 'a@example.com', now(), now() + interval '1 day'
		FROM organizations WHERE tenant_id = $1`, tenant)
	must(err)
	rep := get("SecurityReport", "GET", "report?days=90", nil, 200)
	if rep["days"] != 90.0 || rep["organization"] != "Ops" || rep["generated_by"].(map[string]any)["email"] != email || rep["backup"] != nil ||
		len(rep["findings"].(map[string]any)["worst"].([]any)) != 1 || rep["blocks"].(map[string]any)["total"] != 1.0 || rep["coverage"].(map[string]any)["hosts"] != 1.0 ||
		len(rep["fix_times"].(map[string]any)["by_severity"].([]any)) != 5 || len(rep["compliance"].(map[string]any)["frameworks"].([]any)) != 3 {
		t.Fatalf("%v", rep)
	}
	if x := get("SecurityReport", "GET", "report", nil, 200); x["days"] != 30.0 {
		t.Fatalf("%v", x["days"])
	}
	get("", "GET", "report?days=7", nil, 400)
	reader := &client{t: t, h: e.h, bearer: createKey(t, owner, "auditor", "security_reader")}
	if rec := reader.do("GET", base+"report", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"api_key_name":"auditor"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}

	file := map[string]any{"format": "openlog-security-import", "version": 1,
		"exceptions": []any{map[string]any{"rule_id": "openlog.sudo-refused", "host": "web-1", "reason": "known"}, map[string]any{"rule_id": "openlog.sudo-refused"}},
		"ports":      []any{map[string]any{"port": 8080, "program": "/usr/bin/app"}}}
	if r := get("SecurityImportReport", "POST", "import", map[string]any{"file": file, "dry_run": true}, 200); r["saved"] != false || len(r["problems"].([]any)) != 1 {
		t.Fatalf("%v", r)
	}
	each(get("", "GET", "ports", nil, 200), "ports", "SecurityPort", 0)
	get("SecurityImportReport", "POST", "import", map[string]any{"file": file}, 200)
	// A misspelt field is an error and not a wider exception.
	get("", "POST", "import", map[string]any{"file": map[string]any{"format": "openlog-security-import", "version": 1,
		"exceptions": []any{map[string]any{"rule_id": "openlog.sudo-refused", "hots": "web-1", "reason": "known"}}}}, 400)
	get("", "POST", "import", map[string]any{}, 400)

	p := each(get("", "GET", "exception-patterns", nil, 200), "patterns", "SecurityExceptionPattern", 1)[0].(map[string]any)
	if p["origin"] != "import" || p["host_id"] != "h1" {
		t.Fatalf("%v", p)
	}
	get("", "POST", "exception-patterns/preview", map[string]any{"rule_id": "openlog.sudo-refused"}, 200)
	made := get("", "POST", "exception-patterns", map[string]any{"rule_id": "openlog.sudo-new-user", "reason": "x", "owner_user_id": p["owner_user_id"], "expires_at": now.AddDate(0, 0, 10).Format(time.RFC3339)}, 201)
	api.check(t, "pattern", map[string]any{"$ref": "/SecurityExceptionPattern"}, made["pattern"])
	get("", "DELETE", "exception-patterns/"+p["id"].(string), nil, 204)
	each(get("", "GET", "exception-patterns?state=ended", nil, 200), "patterns", "SecurityExceptionPattern", 1)

	get("SecurityPort", "POST", "ports", map[string]any{"host_id": "h1", "port": 40000, "program": "/usr/bin/other", "protocol": "udp", "note": "n"}, 201)
	get("", "POST", "ports", map[string]any{"program": "/usr/bin/other"}, 400)
	ports := each(get("", "GET", "ports?state=expected&host_id=h1", nil, 200), "ports", "SecurityPort", 2)
	get("", "DELETE", "ports/"+ports[0].(map[string]any)["id"].(string), nil, 204)
	get("", "DELETE", "ports/"+ports[0].(map[string]any)["id"].(string), nil, 404)
	each(get("", "GET", "ports", nil, 200), "ports", "SecurityPort", 1)
	get("", "GET", "ports?state=removed", nil, 400)

	// Settings: what an older console leaves out stays.
	set := get("SecuritySettings", "GET", "settings", nil, 200)
	set["log_keep_days"] = 200
	get("SecuritySettings", "PUT", "settings", set, 200)
	delete(set, "log_keep_days")
	if x := get("SecuritySettings", "PUT", "settings", set, 200); x["log_keep_days"] != 200.0 {
		t.Fatalf("%v", x)
	}
	set["log_keep_days"] = 3
	get("", "PUT", "settings", set, 400)

	_, err = pool.Exec(ctx, `INSERT INTO security_protection_changes (org_id, audit_id, at, kind, target, name, undo)
		SELECT id, -extract(epoch FROM clock_timestamp())::bigint, now(), 'log_keep_shortened', '', '30', '{"days": 90}' FROM organizations WHERE tenant_id = $1`, tenant)
	must(err)
	change := each(get("", "GET", "protection/changes", nil, 200), "changes", "SecurityProtectionChange", 1)[0].(map[string]any)["id"].(string)
	get("SecurityProtectionChange", "POST", "protection/changes/"+change+"/undo", map[string]any{}, 200)
	get("", "POST", "protection/changes/"+change+"/undo", map[string]any{}, 409)
	if x := get("SecuritySettings", "GET", "settings", nil, 200); x["log_keep_days"] != 90.0 {
		t.Fatalf("undone, and %v", x["log_keep_days"])
	}

	for _, r := range [][2]string{{"GET", "log"}, {"GET", "coverage"}, {"GET", "report"}, {"GET", "ports"}, {"POST", "ports"}, {"POST", "import"}, {"GET", "exception-patterns"}, {"GET", "protection/changes"}} {
		if rec := viewer.do(r[0], base+r[1], map[string]any{}); rec.Code != 403 {
			t.Errorf("a viewer: %s %s %d", r[0], r[1], rec.Code)
		}
	}
}
