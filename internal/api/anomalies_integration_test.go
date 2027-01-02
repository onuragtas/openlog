//go:build integration

package api

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/anomaly"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// The endpoints of D-204 on real databases, each answer against the contract.
func TestAnomaliesAPI(t *testing.T) {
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
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-anomalies-test"})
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
	s := New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 1000}, query.New(conn, "openlog", 20*time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetAnomalies(anomaly.NewStore(pool, ""), true)
	e := &accountEnv{h: s.srv.Handler}
	// Two organizations: neither sees the other's.
	var owners []*client
	var orgs, tenants []string
	for range 2 {
		email, tenant := uuid.NewString()+"@example.com", "anomapi-"+uuid.NewString()
		_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Anomalies", OwnerEmail: email, OwnerPassword: ownerPassword})
		must(err)
		defer func() {
			_, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
		}()
		owners, orgs, tenants = append(owners, e.login(t, email, ownerPassword)), append(orgs, orgOf(t, pool, tenant)), append(tenants, tenant)
	}
	owner, other := owners[0], owners[1]
	viewer := &client{t: t, h: e.h, bearer: createKey(t, owner, "viewer", "viewer")}
	member := &client{t: t, h: e.h, bearer: createKey(t, owner, "member", "member")}

	now := time.Now().UTC().Truncate(5 * time.Minute)
	slow, cpu, group := uuid.NewString(), uuid.NewString(), uuid.NewString()
	for _, a := range []struct{ id, area, kind, name, signal, unit string }{{slow, "service", "service", "checkout", "response_time", "ms"}, {cpu, "host", "host", "h1", "cpu", "percent"}} {
		_, err = pool.Exec(ctx, `INSERT INTO anomalies (id, org_id, group_id, area, subject_type, subject_id, subject_name, signal, direction, severity, unit, value, peak, normal_mid, normal_low, normal_high,
			started_at, detected_at, last_seen_at, deployment, why) VALUES ($1, $2, $3, $4, $5, $6, $6, $7, 'up', 'warning', $8, 90, 95, 20, 10, 40, $9, $9, $9, $10, '{season_daily,sudden}')`,
			a.id, orgs[0], group, a.area, a.kind, a.name, a.signal, a.unit, now.Add(-time.Hour), notify.ChangeDeployment{Service: "checkout", Version: "2", PreviousVersion: "1", At: now.Add(-65 * time.Minute).Format(time.RFC3339)})
		must(err)
	}
	must(conn.Exec(ctx, `INSERT INTO openlog.anomaly_points_local (tenant_id, area, signal, subject, timestamp, value, samples, written_at)
		SELECT ?, 'service', 'response_time', 'checkout', toDateTime(?) - number * 300, if(number < 12, 90, 20) + number % 3, 500, now64(3) FROM numbers(4000)`, tenants[0], now.Unix()-300))

	get := func(c *client, schema, method, path string, body any, want int) map[string]any {
		t.Helper()
		rec := c.do(method, "/api/v1/anomalies"+path, body)
		if rec.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		var v map[string]any
		must(json.Unmarshal(rec.Body.Bytes(), &v))
		if schema != "" {
			api.check(t, schema, map[string]any{"$ref": "/" + schema}, v)
		}
		return v
	}
	list := get(viewer, "", "GET", "?limit=1", nil, 200)
	if list["total"] != 2.0 || list["has_more"] != true || len(list["anomalies"].([]any)) != 1 {
		t.Fatalf("%v", list)
	}
	api.check(t, "Anomaly", map[string]any{"$ref": "/Anomaly"}, list["anomalies"].([]any)[0])
	api.check(t, "AnomalyCoverage", map[string]any{"$ref": "/AnomalyCoverage"}, list["coverage"])
	if l := get(viewer, "", "GET", "?state=all&area=host", nil, 200); l["total"] != 1.0 {
		t.Errorf("%v", l)
	}
	get(viewer, "", "GET", "?state=x", nil, 400)
	get(viewer, "", "GET", "?limit=0", nil, 400)
	if l := get(other, "", "GET", "?state=all", nil, 200); l["total"] != 0.0 {
		t.Errorf("the other organization: %v", l)
	}
	get(other, "", "GET", "/"+slow, nil, 404)
	get(other, "", "POST", "/"+slow+"/expected", map[string]any{"scope": "once"}, 404)
	get(viewer, "", "GET", "/nonsense", nil, 404)

	rec := viewer.do("GET", "/api/v1/anomalies/"+slow, nil)
	var d map[string]any
	must(json.Unmarshal(rec.Body.Bytes(), &d))
	in, out := 0, 0
	for _, p := range d["series"].([]any) {
		p := p.(map[string]any)
		api.check(t, "AnomalyPoint", map[string]any{"$ref": "/AnomalyPoint"}, p)
		if v, ok := p["value"].(float64); ok && p["normal_high"] != nil {
			if v > p["normal_high"].(float64) {
				out++
			} else {
				in++
			}
		}
	}
	if in < 50 || out < 10 || len(d["related_anomalies"].([]any)) != 1 || d["related"].([]any)[0] != cpu {
		t.Errorf("%d inside, %d outside: %s", in, out, rec.Body.String()[:400])
	}

	get(viewer, "", "POST", "/"+cpu+"/expected", map[string]any{"scope": "signal"}, 403)
	get(member, "", "POST", "/"+cpu+"/expected", map[string]any{"scope": "always"}, 400)
	if a := get(member, "Anomaly", "POST", "/"+cpu+"/expected", map[string]any{"scope": "signal"}, 200); a["state"] != "ended" || a["end_reason"] != "expected" || a["value"] != 95.0 {
		t.Errorf("%v", a)
	}
	// The start page draws them, an active and an ended one. Both consoles are generated from the contract and break on anything else.
	var page map[string]any
	rec = viewer.do("GET", "/api/v1/overview", nil)
	must(json.Unmarshal(rec.Body.Bytes(), &page))
	api.check(t, "Overview", map[string]any{"$ref": "/Overview"}, page)
	if xs, _ := page["anomalies"].(map[string]any)["items"].([]any); len(xs) != 2 || len(xs[0].(map[string]any)["series"].([]any)) < 50 {
		t.Errorf("the sudden changes of the start page: %.2000s", rec.Body.String())
	}
	set := get(viewer, "AnomalySettings", "GET", "/settings", nil, 200)
	if set["enabled"] != true || set["notify"] != "all" || len(set["muted"].([]any)) != 1 {
		t.Errorf("%v", set)
	}
	change := map[string]any{"enabled": true, "areas": []string{"service"}, "sensitivity": "low", "notify": "big", "muted": []any{}}
	get(member, "", "PUT", "/settings", change, 403)
	get(owner, "", "PUT", "/settings", map[string]any{"enabled": true}, 400)
	set = get(owner, "AnomalySettings", "PUT", "/settings", change, 200)
	if set["notify"] != "big" || len(set["muted"].([]any)) != 0 || len(set["areas"].([]any)) != 1 || set["updated_by_email"] == "" {
		t.Errorf("%v", set)
	}
}
