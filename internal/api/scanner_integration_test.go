//go:build integration

package api

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/operator"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
	"github.com/onuragtas/openlog/schema"
)

// changingDNS is a resolver whose answers the test changes.
type changingDNS struct {
	mu  sync.Mutex
	txt map[string]string
	ip  map[string][]string
}

func (d *changingDNS) set(name, txt string, ips ...string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.txt["_openlog-scan."+name+"."], d.ip[name+"."] = txt, ips
}

func (d *changingDNS) LookupTXT(_ context.Context, name string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if v := d.txt[name]; v != "" {
		return []string{v}, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (d *changingDNS) LookupNetIP(_ context.Context, _, name string) ([]netip.Addr, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if strings.HasPrefix(name, "_") || len(d.ip[name]) == 0 {
		return nil, errors.New("no address")
	}
	var out []netip.Addr
	for _, v := range d.ip[name] {
		// Port 443 of these is asked for the proof page; nothing listens on a documentation address, and it is refused before that.
		out = append(out, netip.MustParseAddr(v))
	}
	return out, nil
}

// From adding targets to findings, over HTTP, with the inventory in ClickHouse and everything else in PostgreSQL.
func TestScannerEndToEnd(t *testing.T) {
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
	pool, err := postgres.Open(ctx, postgres.Options{DSN: dsn, MaxConns: 5, Application: "api-scanner-test"})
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
	email, tenant := uuid.NewString()+"@example.com", "scan-"+uuid.NewString()
	_, err = svc.Bootstrap(ctx, auth.BootstrapSpec{TenantID: tenant, OrgName: "Scan", OwnerEmail: email, OwnerPassword: ownerPassword})
	must(err)
	defer func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM organizations WHERE tenant_id = $1`, tenant)
	}()

	insert := func(into string, rows ...[]any) {
		t.Helper()
		b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog."+into)
		must(err)
		for _, r := range rows {
			must(b.Append(r...))
		}
		must(b.Send())
	}
	snapshot := func(tn, host string, at time.Time, addresses string) {
		t.Helper()
		id := uuid.NewString()
		insert("inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data)",
			[]any{tn, host, id, at, "network_interface", "eth0", `{"name":"eth0","addresses":[` + addresses + `]}`},
			[]any{tn, host, id, at, "network_interface", "docker0", `{"name":"docker0","addresses":["172.17.0.1/16"]}`},
			[]any{tn, host, id, at, "network_interface", "lo", `{"name":"lo","addresses":["127.0.0.1/8"]}`})
		insert("inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time, item_count)", []any{tn, host, id, at, uint32(3)})
		insert("hosts_local (tenant_id, host_id, host_name, last_seen)", []any{tn, host, "name-of-" + host, at})
	}
	now := time.Now().UTC().Truncate(time.Second)
	snapshot(tenant, "h1", now.Add(-2*time.Hour), `"10.0.0.1/24","fe80::1/64","203.0.113.5/24"`)
	snapshot(tenant, "h2", now.Add(-2*time.Hour), `"10.0.0.2/24","10.0.0.50/24"`)
	snapshot(tenant, "h3", now.Add(-2*time.Hour), `"10.0.0.50/24"`)
	snapshot(tenant, "old", now.Add(-30*time.Hour), `"10.0.0.9/24"`)
	snapshot("another-"+tenant, "x1", now.Add(-2*time.Hour), `"10.0.0.77/24"`)

	dns := &changingDNS{txt: map[string]string{}, ip: map[string][]string{}}
	s := New(config.API{QueryTimeout: 10 * time.Second, MaxRows: 1000}, query.New(conn, "openlog", 10*time.Second), svc, quietLog(), nil)
	s.SetAccounts(svc)
	s.SetSecurity(security.NewStore(pool, ""))
	s.SetScanner(true, scantarget.NewProver(dns))
	e := &accountEnv{h: s.srv.Handler}
	owner := e.login(t, email, ownerPassword)
	scanner := &client{t: t, h: e.h, bearer: createKey(t, owner, "scanner", "scanner")}
	ci := &client{t: t, h: e.h, bearer: createKey(t, owner, "ci", "findings_writer")}
	admin := &client{t: t, h: e.h, bearer: createKey(t, owner, "admin", "admin")}
	const base = "/api/v1/security/scanner"
	ok := func(c *client, method, path string, body any, want int) string {
		t.Helper()
		rec := c.do(method, path, body)
		if rec.Code != want {
			t.Fatalf("%s %s %v: %d %s", method, path, body, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}

	// Who may do what.
	settings := map[string]any{"enabled": true, "window": map[string]any{"start": "00:00", "end": "00:00", "days": []int{0, 1, 2, 3, 4, 5, 6}, "timezone": "UTC"},
		"max_minutes": 60, "min_qod": 70, "source_addresses": []string{"10.9.9.9"}}
	claim := map[string]any{"instance": "s1", "version": "1", "engines": []any{map[string]any{"scan": "openvas", "name": "openvas", "ready": true},
		map[string]any{"scan": "nuclei", "name": "nuclei", "ready": false}, map[string]any{"scan": "domain", "name": "openlog", "ready": true}}}
	ok(admin, "PUT", base+"/settings", settings, 403)
	ok(admin, "POST", base+"/targets", map[string]any{"kind": "host", "ref": "h1", "address": "10.0.0.1"}, 403)
	for _, c := range []*client{admin, ci, owner} {
		ok(c, "POST", base+"/claim", claim, 403)
	}
	ok(scanner, "GET", base, nil, 403)
	ok(scanner, "GET", base+"/targets", nil, 403)
	ok(owner, "PUT", base+"/settings", settings, 400) // no consent
	settings["consent_version"] = security.ConsentVersion
	ok(owner, "PUT", base+"/settings", settings, 200)

	// Hosts: only what they report themselves, privately, recently and alone.
	if body := ok(owner, "GET", base+"/candidates", nil, 200); !strings.Contains(body, `"10.0.0.1"`) || strings.Contains(body, "10.0.0.50") || strings.Contains(body, "172.17") ||
		strings.Contains(body, "203.0.113.5") || strings.Contains(body, "10.0.0.9") || strings.Contains(body, "10.0.0.77") || strings.Contains(body, "127.0.0.1") {
		t.Fatal(body)
	}
	for name, in := range map[string][2]string{"a range": {"h1", "10.0.0.0/24"}, "another host's": {"h1", "10.0.0.2"}, "nobody's": {"h1", "10.0.0.200"}, "shared by two": {"h2", "10.0.0.50"},
		"another tenant's": {"x1", "10.0.0.77"}, "a day old": {"old", "10.0.0.9"}, "the docker bridge": {"h1", "172.17.0.1"}, "loopback": {"h1", "127.0.0.1"}, "public": {"h1", "203.0.113.5"},
		"link-local": {"h1", "fe80::1"}, "metadata": {"h1", "169.254.169.254"}, "no host": {"", "10.0.0.1"}, "an unknown host": {"h9", "10.0.0.1"}} {
		if rec := owner.do("POST", base+"/targets", map[string]any{"kind": "host", "ref": in[0], "address": in[1]}); rec.Code != 400 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	h1 := decode[scanTargetJSON](t, owner.do("POST", base+"/targets", map[string]any{"kind": "host", "ref": "h1", "address": "10.0.0.1"}))
	if h1.Name != "name-of-h1" || h1.IntervalDays != 7 || h1.Proof != nil {
		t.Fatalf("%+v", h1)
	}
	ok(owner, "POST", base+"/targets", map[string]any{"kind": "host", "ref": "h1", "address": "10.0.0.1"}, 409)

	type claimed struct {
		Reason string `json:"reason"`
		Job    *struct {
			ID, Scan, Scope, Scanner, Ref string
			Addresses                     []string
		} `json:"job"`
	}
	take := func() claimed { t.Helper(); return decode[claimed](t, scanner.do("POST", base+"/claim", claim)) }
	results := func(j claimed, status string, findings ...any) map[string]any {
		return map[string]any{"run": map[string]any{"id": j.Job.ID, "scanner": j.Job.Scanner, "scope": []string{j.Job.Scope}, "status": status, "started_at": now.Format(time.RFC3339)}, "findings": findings}
	}
	c := take()
	if c.Job == nil || c.Job.Scan != "openvas" || !slices.Equal(c.Job.Addresses, []string{"10.0.0.1"}) || c.Job.Scope != "host:h1" {
		t.Fatalf("%+v", c)
	}
	if again := take(); again.Job != nil || again.Reason != security.ScanIdleBusy {
		t.Fatalf("%+v", again)
	}
	ok(scanner, "POST", base+"/jobs/"+c.Job.ID+"/heartbeat", map[string]any{"phase": "looking", "progress": 40}, 200)
	vt := map[string]any{"rule_id": "1.3.6.1.4.1.25623.1.0.1", "severity": "high", "title": "Open Redis", "item": "6379/tcp", "subject": map[string]any{"type": "host", "id": "h2"}}
	ok(ci, "POST", "/api/v1/security/results", results(c, "complete"), 400) // the reserved name
	ok(admin, "POST", "/api/v1/security/results", results(c, "complete"), 400)
	other := results(c, "complete")
	other["run"].(map[string]any)["scope"] = []string{"host:h2"}
	ok(scanner, "POST", "/api/v1/security/results", other, 400)
	ok(scanner, "POST", "/api/v1/security/results", results(c, "complete", vt), 200)
	ok(scanner, "POST", "/api/v1/security/results", results(c, "complete"), 404) // it no longer holds it
	if body := ok(owner, "GET", "/api/v1/security/findings?source=openlog-openvas", nil, 200); !strings.Contains(body, `"id":"h1"`) || strings.Contains(body, `"id":"h2"`) {
		t.Fatal(body)
	}

	// The address belongs to another machine by the time of the next scan.
	snapshot(tenant, "h1", now.Add(-time.Hour), `"10.0.0.31/24"`)
	snapshot(tenant, "h2", now.Add(-time.Hour), `"10.0.0.1/24"`)
	ok(owner, "POST", base+"/targets/"+h1.ID+"/run", nil, 204)
	if c = take(); c.Job != nil {
		t.Fatalf("a scan of an address that moved: %+v", c.Job)
	}
	if body := ok(owner, "GET", base+"/jobs", nil, 200); !strings.Contains(body, "another host reports the same one") {
		t.Fatal(body)
	}
	if body := ok(owner, "GET", "/api/v1/security/findings?status=open", nil, 200); !strings.Contains(body, "openlog.scan-failed") || !strings.Contains(body, "Open Redis") {
		t.Fatal(body)
	}

	// A domain: proof, then an address that turns private, then the proof gone.
	d := decode[scanTargetJSON](t, owner.do("POST", base+"/targets", map[string]any{"kind": "domain", "ref": "Example.COM"}))
	if d.Ref != "example.com" || d.Proof == nil || d.VerifiedAt != nil {
		t.Fatalf("%+v", d)
	}
	ok(owner, "POST", base+"/targets/"+d.ID+"/run", nil, 409)
	if v := decode[scanTargetJSON](t, owner.do("POST", base+"/targets/"+d.ID+"/verify", map[string]any{})); v.VerifiedAt != nil || v.VerifyError == "" {
		t.Fatalf("%+v", v)
	}
	dns.set("example.com", d.Proof.Value, "93.184.216.34")
	if v := decode[scanTargetJSON](t, owner.do("POST", base+"/targets/"+d.ID+"/verify", map[string]any{})); v.VerifiedAt == nil || v.VerifyMethod != "dns" {
		t.Fatalf("%+v", v)
	}
	if c = take(); c.Job == nil || c.Job.Scan != "domain" || !slices.Equal(c.Job.Addresses, []string{"93.184.216.34"}) { // nuclei is not ready
		t.Fatalf("%+v", c)
	}
	ok(scanner, "POST", "/api/v1/security/results", results(c, "complete"), 200)
	for _, bad := range [][]string{{"10.0.0.2"}, {"93.184.216.34", "127.0.0.1"}, {"169.254.169.254"}, {"::ffff:10.0.0.2"}} {
		dns.set("example.com", d.Proof.Value, bad...)
		ok(owner, "POST", base+"/targets/"+d.ID+"/run", nil, 204)
		if c = take(); c.Job != nil {
			t.Fatalf("a domain that resolves to %v was handed out: %+v", bad, c.Job)
		}
	}
	dns.set("example.com", "", "10.0.0.2")
	ok(owner, "POST", base+"/targets/"+d.ID+"/run", nil, 204)
	if c = take(); c.Job != nil {
		t.Fatalf("%+v", c.Job)
	}
	if body := ok(owner, "GET", base+"/targets", nil, 200); !strings.Contains(body, "found neither in DNS") {
		t.Fatal(body)
	}
	ok(owner, "POST", base+"/targets/"+d.ID+"/run", nil, 409)

	for _, in := range []map[string]any{{"kind": "image", "ref": "nginx:1.25"}, {"kind": "github", "ref": "acme/shop"}} {
		ok(owner, "POST", base+"/targets", in, 201)
	}
	for _, in := range []map[string]any{{"kind": "image", "ref": "--config=x"}, {"kind": "github", "ref": "a/b/c"}, {"kind": "domain", "ref": "co.uk"}, {"kind": "network", "ref": "10.0.0.0/8"}} {
		ok(owner, "POST", base+"/targets", in, 400)
	}
	if body := ok(owner, "GET", base, nil, 200); !strings.Contains(body, `"instance":"s1"`) || !strings.Contains(body, email) {
		t.Fatal(body)
	}

	// The same installation as a service for others.
	s.SetScanner(false, scantarget.NewProver(dns))
	e.h, owner.h, scanner.h = s.srv.Handler, s.srv.Handler, s.srv.Handler
	if body := ok(owner, "GET", base, nil, 200); !strings.Contains(body, `"available":false`) || strings.Contains(body, "settings") {
		t.Fatal(body)
	}
	ok(owner, "PUT", base+"/settings", settings, 409)
	ok(owner, "POST", base+"/targets", map[string]any{"kind": "image", "ref": "nginx"}, 409)
	ok(scanner, "POST", base+"/claim", claim, 409)

	// Its operator can allow it to one organization, and end it.
	op := operator.Store{Pool: pool}
	for _, allowed := range []bool{true, false} {
		l, err := op.SetScannerAllowed(ctx, tenant, allowed, "our own", operator.Actor{})
		if err != nil || l.ScannerAllowed != allowed {
			t.Fatalf("allow %v: %+v, %v", allowed, l, err)
		}
		if body := ok(owner, "GET", base, nil, 200); strings.Contains(body, `"available":true`) != allowed {
			t.Fatal(body)
		}
		want := 409
		if allowed {
			want = 200
		}
		ok(owner, "GET", base+"/targets", nil, want)
	}
}
