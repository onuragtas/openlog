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

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// The inventory of real tables, the engine, a scan of a named network, and who may see and decide what.
func TestMachinesEndToEnd(t *testing.T) {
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
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-machines-test"})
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
	email, tenant := uuid.NewString()+"@example.com", "machines-"+uuid.NewString()
	_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Machines", OwnerEmail: email, OwnerPassword: ownerPassword})
	must(err)
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
	}()

	now := time.Now().UTC().Truncate(time.Second)
	insert := func(into string, rows ...[]any) {
		t.Helper()
		b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog."+into)
		must(err)
		for _, r := range rows {
			must(b.Append(r...))
		}
		must(b.Send())
	}
	// neighbors: address, hardware address.
	snapshot := func(tn, host, osType, mac, address string, at time.Time, neighbors ...[2]string) {
		t.Helper()
		id := uuid.NewString()
		rows := [][]any{{tn, host, id, at, "network_interface", "eth0", fmt.Sprintf(`{"name":"eth0","mac":%q,"addresses":[%q]}`, mac, address)},
			{tn, host, id, at, "network_interface", "docker0", `{"name":"docker0","mac":"02:42:00:00:00:01","addresses":["172.17.0.1/16"]}`}}
		for _, n := range neighbors {
			b, err := json.Marshal(map[string]any{"address": n[0], "mac": n[1], "interface": "eth0", "seen": []string{"neighbor"}, "confirmed_at": at.Format(time.RFC3339)})
			must(err)
			rows = append(rows, []any{tn, host, id, at, "network_neighbor", n[0], string(b)})
		}
		insert("inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data)", rows...)
		insert("inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time, item_count)", []any{tn, host, id, at, uint32(len(rows))})
		insert("hosts_local (tenant_id, host_id, host_name, os_type, last_seen)", []any{tn, host, "name-of-" + host, osType, at})
	}
	const mac = "00:11:22:00:00:"
	snapshot(tenant, "h1", "linux", mac+"01", "10.0.0.1/24", now.Add(-time.Hour), [2]string{"10.0.0.2", mac + "02"}, [2]string{"10.0.0.9", mac + "09"}, [2]string{"192.0.2.9", mac + "0a"})
	snapshot(tenant, "h2", "windows", mac+"02", "10.0.0.2/24", now.Add(-time.Hour))
	snapshot("another-"+tenant, "x1", "linux", mac+"71", "10.0.0.71/24", now.Add(-time.Hour), [2]string{"10.0.0.72", mac + "72"})

	db, store := query.New(conn, "openlog", 10*time.Second), security.NewStore(pool, "")
	s := New(config.API{QueryTimeout: 10 * time.Second, MaxRows: 1000}, db, svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(store)
	s.SetScanner(true, scantarget.NewProver(&changingDNS{txt: map[string]string{}, ip: map[string][]string{}}))
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	key := func(role string) *client {
		return &client{t: t, h: e.h, bearer: createKey(t, owner, role, role)}
	}
	viewer, member, admin, scanner, ci := key("viewer"), key("member"), key("admin"), key("scanner"), key("findings_writer")
	ok := func(c *client, method, path string, body any, want int) string {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != want {
			t.Fatalf("%s %s %v: %d %s, want %d", method, path, body, rec.Code, rec.Body, want)
		}
		return rec.Body.String()
	}
	type answer struct {
		Machines []machineJSON
		Total    int
		ByState  map[string]int `json:"by_state"`
		Closed   int
	}
	list := func(path string) answer {
		t.Helper()
		return decode[answer](t, viewer.do("GET", "/api/v1/machines"+path, nil))
	}
	look := func() {
		t.Helper()
		_, err := pool.Exec(ctx, `UPDATE network_discovery SET next_run_at = now() - interval '1 minute', last_run_at = NULL`)
		must(err)
		// RulesDisabled: the list does not depend on the rules.
		engine := security.NewEngine(store, nil, security.EngineOptions{RulesDisabled: true, Machines: security.ClickHouseMachines{DB: db}})
		rctx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); engine.Run(rctx) }()
		for range 100 {
			var ran bool
			must(pool.QueryRow(ctx, `SELECT d.last_run_at IS NOT NULL FROM organizations o LEFT JOIN network_discovery d ON d.org_id = o.id WHERE o.tenant_id = $1`, tenant).Scan(&ran))
			if ran {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		cancel()
		<-done
	}

	if got := list(""); got.Total != 0 || got.ByState["new"] != 0 {
		t.Fatalf("before the first look: %+v", got)
	}
	look()
	got := list("")
	if got.Total != 1 || got.Machines[0].Address != "10.0.0.9" || got.Machines[0].SeenBy[0].HostName != "name-of-h1" || got.Machines[0].State != "new" || got.Machines[0].Guess != nil {
		t.Fatalf("%+v", got)
	}
	id := got.Machines[0].ID

	// Who may do what. Hosts are for everybody who reads telemetry; which of them nobody watches is not.
	decision := map[string]any{"ids": []string{id}, "state": "install"}
	for _, c := range []*client{scanner, ci} {
		ok(c, "GET", "/api/v1/machines", nil, 403)
	}
	for _, c := range []*client{viewer, member} {
		ok(c, "PUT", "/api/v1/machines/state", decision, 403)
		ok(c, "PUT", "/api/v1/machines/settings", map[string]any{"alert_new": true}, 403)
		ok(c, "GET", "/api/v1/machines/without-sensor", nil, 403)
	}
	ok(admin, "PUT", "/api/v1/machines/state", decision, 200)
	ok(admin, "PUT", "/api/v1/machines/state", map[string]any{"ids": []string{id}, "state": "cannot_install"}, 400)
	ok(admin, "PUT", "/api/v1/machines/state", map[string]any{"ids": []string{uuid.NewString()}, "state": "not_ours"}, 404)
	if body := ok(admin, "PUT", "/api/v1/machines/settings", map[string]any{"alert_new": true}, 200); !strings.Contains(body, `"alert_new":true`) {
		t.Fatal(body)
	}
	ok(viewer, "GET", "/api/v1/machines?state=odd", nil, 400)
	if got = list("?state=install"); got.Total != 1 || got.Machines[0].State != "install" || got.Machines[0].DecidedAt == nil {
		t.Fatalf("%+v", got)
	}
	if got = list("?state=new,ignored"); got.Total != 0 {
		t.Fatalf("%+v", got)
	}

	// Hosts without a sensor: Linux only, and not those that have one.
	if body := ok(admin, "GET", "/api/v1/machines/without-sensor", nil, 200); !strings.Contains(body, "name-of-h1") || strings.Contains(body, "h2") || strings.Contains(body, "x1") {
		t.Fatal(body)
	}
	_, err = pool.Exec(ctx, `INSERT INTO security_sensors (org_id, host_id, host_name, first_contact_at, last_contact_at) SELECT id, 'h1', 'n', now(), now() FROM organizations WHERE tenant_id = $1`, tenant)
	must(err)
	if body := ok(admin, "GET", "/api/v1/machines/without-sensor", nil, 200); strings.Contains(body, "h1") || !strings.Contains(body, `"linux_hosts":1`) {
		t.Fatal(body)
	}

	// A network for the scanner: only one that a host is in.
	const base = "/api/v1/security/scanner"
	ok(owner, "PUT", base+"/settings", map[string]any{"enabled": true, "consent_version": security.ConsentVersion, "max_minutes": 60, "min_qod": 70, "source_addresses": []string{},
		"window": map[string]any{"start": "00:00", "end": "00:00", "days": []int{0, 1, 2, 3, 4, 5, 6}, "timezone": "UTC"}}, 200)
	if body := ok(owner, "GET", base+"/candidates", nil, 200); !strings.Contains(body, `"networks":[{"network":"10.0.0.0/24","hosts":2}]`) {
		t.Fatal(body)
	}
	for _, ref := range []string{"10.0.0.0/21", "10.3.0.0/24", "192.0.2.0/24", "172.17.0.0/24", "10.0.0.1", ""} {
		ok(owner, "POST", base+"/targets", map[string]any{"kind": "network", "ref": ref}, 400)
	}
	ok(admin, "POST", base+"/targets", map[string]any{"kind": "network", "ref": "10.0.0.0/24"}, 403)
	target := decode[scanTargetJSON](t, owner.do("POST", base+"/targets", map[string]any{"kind": "network", "ref": "10.0.0.77/24"}))
	if target.Ref != "10.0.0.0/24" || len(target.Scans) != 1 || target.Scans[0].Scan != "discovery" {
		t.Fatalf("%+v", target)
	}
	type claimed struct {
		Reason string
		Job    *struct {
			ID, Scan, Scope, Scanner string
			Addresses, Exclude       []string
		}
	}
	claim := func(scan string) claimed {
		t.Helper()
		return decode[claimed](t, scanner.do("POST", base+"/claim", map[string]any{"instance": "s1", "engines": []any{map[string]any{"scan": scan, "ready": true}}}))
	}
	if c := claim("openvas"); c.Job != nil { // an older scanner does not get it
		t.Fatalf("%+v", c.Job)
	}
	c := claim("discovery")
	if c.Job == nil || !slices.Equal(c.Job.Addresses, []string{"10.0.0.0/24"}) || !slices.Equal(c.Job.Exclude, []string{"10.0.0.1", "10.0.0.2"}) {
		t.Fatalf("%+v", c)
	}
	path := base + "/jobs/" + c.Job.ID + "/machines"
	found := func(list ...map[string]any) map[string]any { return map[string]any{"machines": list} }
	ok(ci, "POST", path, found(), 403)
	ok(owner, "POST", path, found(), 403)
	ok(scanner, "POST", base+"/jobs/"+uuid.NewString()+"/machines", found(), 404)
	ok(scanner, "POST", path, found(map[string]any{"address": "10.0.1.5"}), 400) // not in the network of the scan
	ok(scanner, "POST", path, found(map[string]any{"address": "10.0.0.9", "ports": []int{22}, "ssh_banner": "SSH-2.0-OpenSSH_9.7 FreeBSD-20240806", "name": "nas.example.com"},
		map[string]any{"address": "10.0.0.50", "ports": []int{80, 631, 9100}}, map[string]any{"address": "10.0.0.2", "ports": []int{445}}), 200)
	ok(scanner, "POST", "/api/v1/security/results", map[string]any{"run": map[string]any{"id": c.Job.ID, "scanner": c.Job.Scanner, "scope": []string{c.Job.Scope}, "status": "complete",
		"started_at": now.Format(time.RFC3339)}, "findings": []any{}}, 200)
	ok(scanner, "POST", path, found(), 404) // the scan is over

	got = list("?sort=address")
	if got.Total != 2 || got.Machines[0].ID != id || got.Machines[0].State != "install" || got.Machines[0].Guess == nil || got.Machines[0].Guess.System != "freebsd" ||
		got.Machines[0].Name != "nas.example.com" || got.Machines[1].Guess.System != "printer" || got.Machines[1].SeenBy[0].Network != "10.0.0.0/24" {
		t.Fatalf("%+v", got)
	}
	look() // the regular look forgets nothing of it
	if got = list("?sort=address&q=FreeBSD"); got.Total != 1 || got.Machines[0].Guess.System != "freebsd" || len(got.Machines[0].SeenBy) != 2 {
		t.Fatalf("%+v", got)
	}

	// An agent was installed on it.
	snapshot(tenant, "h9", "linux", mac+"09", "10.0.0.9/24", now)
	look()
	if got = list("?state=closed"); got.Total != 1 || got.Closed != 1 || got.Machines[0].HostID != "h9" {
		t.Fatalf("%+v", got)
	}
	if got = list(""); got.Total != 1 || got.Machines[0].Address != "10.0.0.50" {
		t.Fatalf("%+v", got)
	}
}
