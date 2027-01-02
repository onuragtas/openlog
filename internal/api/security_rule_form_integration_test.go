//go:build integration

package api

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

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

// A line of the log becomes a form, the form is tried, and what is stored is what was tried, over HTTP.
func TestWritingARuleWithTheForm(t *testing.T) {
	dsn, addr := os.Getenv("OPENLOG_TEST_POSTGRES_DSN"), os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if dsn == "" || addr == "" {
		t.Skip("OPENLOG_TEST_POSTGRES_DSN and OPENLOG_TEST_CLICKHOUSE_ADDR are not set")
	}
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5})
	must(err)
	t.Cleanup(pool.Close)
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	must(err)
	must(postgres.Migrate(ctx, pool, ms, quietLog()))
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	must(err)
	t.Cleanup(func() { conn.Close() })
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	must(err)
	must(migrate.Run(ctx, conn, cms, quietLog()))

	svc := auth.NewService(postgres.NewStore(pool), auth.Config{CookieSecure: true}, quietLog())
	s := New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 1000}, query.New(conn, "openlog", 20*time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(security.NewStore(pool, ""))
	e := &accountEnv{h: s.srv.Handler}
	organization := func() (*client, string) {
		email, tenant := uuid.NewString()+"@example.com", "form-"+uuid.NewString()
		_, err := svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Form", OwnerEmail: email, OwnerPassword: ownerPassword})
		must(err)
		t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM organizations WHERE tenant_id = $1`, tenant) })
		return e.login(t, email, ownerPassword), tenant
	}
	owner, tenant := organization()
	other, _ := organization()
	b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog.logs_local (tenant_id, timestamp, observed_timestamp, service_name, host_id, host_name, body, attributes)")
	must(err)
	for i, user := range []string{"bob", "bob", "alice"} {
		at := time.Now().Add(-time.Duration(i+1) * time.Minute)
		must(b.Append(tenant, at, at, "", "h1", "web-1", "payment refused for "+user+" from 203.0.113.7",
			map[string]string{"openlog.log.source": "journald", "openlog.syslog.identifier": "shop", "process.command": "shop"}))
	}
	must(b.Send())

	type object = map[string]any
	call := func(c *client, method, path string, body any, want int) object {
		t.Helper()
		rec := c.do(method, "/api/v1/security/rules"+path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		return decode[object](t, rec)
	}
	lines := call(owner, http.MethodGet, "/lines?q=refused&hours=1", nil, 200)["lines"].([]any)
	if len(lines) != 1 || lines[0].(object)["similar"] != 3.0 {
		t.Fatalf("%v", lines)
	}
	if got := call(other, http.MethodGet, "/lines", nil, 200)["lines"].([]any); len(got) != 0 {
		t.Errorf("another organization reads %v", got)
	}
	form := call(owner, http.MethodPost, "/form", object{"line": lines[0]}, 200)["form"].(object)
	form["id"], form["title"] = "custom.refused", "Payment refused"
	in := object{"form": form, "hours": 24, "lines": []object{{"message": "payment accepted for bob"}}}
	got := call(owner, http.MethodPost, "/preview", in, 200)
	run := got["run"].(object)
	if got["valid"] != true || run["findings"] != 2.0 || run["matched"] != 3.0 || got["lines"].([]any)[0].(object)["match"] != false {
		t.Errorf("%v", got)
	}
	if got := call(other, http.MethodPost, "/preview", in, 200)["run"].(object); got["matched"] != 0.0 || got["verdict"] != "no_events" {
		t.Errorf("another organization: %v", got)
	}
	call(owner, http.MethodPost, "", object{"source": got["source"]}, 201)
	back := call(owner, http.MethodPost, "/form", object{"source": got["source"]}, 200)
	if back["form"].(object)["title"] != "Payment refused" || !strings.Contains(back["source"].(string), "payment refused for") {
		t.Errorf("%v", back)
	}
	call(owner, http.MethodPost, "/preview", object{"form": form, "hours": 5}, 400)
	call(owner, http.MethodPost, "/form", object{"form": form, "source": "x"}, 400)
	call(owner, http.MethodGet, "/lines?hours=2", nil, 400)
	if n := len(call(owner, http.MethodGet, "/templates?lang=tr", nil, 200)["templates"].([]any)); n < 6 {
		t.Errorf("%d templates", n)
	}
}
