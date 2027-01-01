//go:build integration

package api

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/schema"
)

const (
	blocksPath    = "/api/v1/security/blocks"
	firewallsPath = "/api/v1/security/firewalls"
	attacker      = "91.198.174.192"
)

type noNames struct{}

func (noNames) LookupTXT(context.Context, string) ([]string, error) { return nil, nil }
func (noNames) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return nil, errors.New("no such host")
}

func newBlockingEnv(t *testing.T) *setupEnv {
	e := newSetupEnv(t)
	e.s.SetBlocking(BlockingDeps{Guard: func(netip.Addr, uint16) error { return nil }, Resolver: noNames{}, PublicURL: "https://apm.example.com",
		Openlog: func(context.Context, netip.Addr) bool { return false },
		OwnHost: func(_ context.Context, _ *auth.Principal, a netip.Addr) (string, error) {
			if a.String() == "91.198.174.7" {
				return "web-1", nil
			}
			return "", nil
		}})
	e.a.h, e.b.h = e.s.srv.Handler, e.s.srv.Handler
	return e
}

func (e *setupEnv) call(c *client, method, path string, body any, want int) []byte {
	e.Helper()
	rec := c.do(method, path, body)
	if rec.Code != want {
		e.Fatalf("%s %s %v: %d %s", method, path, body, rec.Code, rec.Body)
	}
	return rec.Body.Bytes()
}

func read[T any](e *setupEnv, b []byte) T {
	e.Helper()
	var v T
	e.must(json.Unmarshal(b, &v))
	return v
}

func blockBody(fw string, more map[string]any) map[string]any {
	out := map[string]any{"address": attacker, "reason": "scans us", "duration_hours": 1, "firewall_ids": []string{fw}, "password": ownerPassword}
	for k, v := range more {
		out[k] = v
	}
	return out
}

func TestBlockingOverHTTP(t *testing.T) {
	e := newBlockingEnv(t)
	f := read[firewallJSON](e, e.call(e.a, "POST", firewallsPath, map[string]any{"kind": "feed", "name": "Edge"}, 201))
	if !strings.HasPrefix(f.FeedURL, "https://apm.example.com/api/v1/public/blocklists/olb_") || !f.TokenSet {
		t.Fatalf("%+v", f)
	}
	path := strings.TrimPrefix(f.FeedURL, "https://apm.example.com")
	get := func(query string) *httptest.ResponseRecorder { return e.anyone().do("GET", path+query, nil) }
	if rec := get(""); rec.Code != 200 || rec.Body.Len() != 0 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	if rec := get("?empty=placeholder"); rec.Body.String() != "192.0.2.1\n" {
		t.Fatalf("%q", rec.Body)
	}

	// Who may: a signed-in admin at a browser who types the password again.
	e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"password": ""}), 403)
	e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"password": "wrong"}), 403)
	key := &client{t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "admin", "admin")}
	e.call(key, "POST", blocksPath, blockBody(f.ID, nil), 403)
	e.call(key, "POST", firewallsPath, map[string]any{"kind": "feed", "name": "x"}, 403)
	reader := &client{t: t, h: e.s.srv.Handler, bearer: createKey(t, e.a, "viewer", "viewer")}
	e.call(reader, "GET", blocksPath, nil, 403)
	e.call(e.anyone(), "GET", blocksPath, nil, 401)
	device := e.anyone()
	sign := read[deviceLoginJSON](e, e.call(device, "POST", "/api/v1/auth/device", map[string]string{"email": e.aMail, "password": ownerPassword, "device_name": "phone"}, 201))
	device.bearer = sign.Token
	e.call(device, "POST", blocksPath, blockBody(f.ID, nil), 403)
	e.call(e.b, "POST", blocksPath, blockBody(f.ID, nil), 404) // another organization
	if n := len(read[struct{ Blocks []blockJSON }](e, e.call(e.a, "GET", blocksPath, nil, 200)).Blocks); n != 0 {
		t.Fatalf("%d blocks", n)
	}

	// Every refusal explains itself, in the dialog and when somebody skips it.
	check := read[struct {
		Allowed       bool
		Code, Message string
	}](e, e.call(e.a, "POST", blocksPath+"/check", map[string]any{"address": "91.198.174.7"}, 200))
	if check.Allowed || check.Code != "own_host" || !strings.Contains(check.Message, "web-1") {
		t.Fatalf("%+v", check)
	}
	if b := e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"address": "91.198.174.7"}), 422); !strings.Contains(string(b), "web-1") {
		t.Fatalf("%s", b)
	}
	e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"duration_hours": 169}), 400)

	b := read[blockJSON](e, e.call(e.a, "POST", blocksPath, blockBody(f.ID, nil), 201))
	if b.Address != attacker || b.CreatedByEmail != e.aMail || len(b.Firewalls) != 1 || b.Firewalls[0].State != "pending" {
		t.Fatalf("%+v", b)
	}
	e.call(e.a, "POST", blocksPath, blockBody(f.ID, nil), 409)
	e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"renew": true, "password": ""}), 403) // a renewal is an approval
	b = read[blockJSON](e, e.call(e.a, "POST", blocksPath, blockBody(f.ID, map[string]any{"renew": true}), 201))
	if rec := get(""); rec.Body.String() != attacker+"\n" {
		t.Fatalf("%q", rec.Body)
	}
	if rec := get("?family=6"); rec.Body.Len() != 0 {
		t.Fatalf("%q", rec.Body)
	}
	list := read[struct{ Firewalls []firewallJSON }](e, e.call(device, "GET", firewallsPath, nil, 200))
	if x := list.Firewalls[0]; x.LastFetchAt == nil || x.LastFetchAddress != "192.0.2.1" || x.FeedURL != "" || x.Active != 1 {
		t.Fatalf("%+v", x)
	}

	// A phone can end a block.
	e.call(e.b, "POST", blocksPath+"/"+b.ID+"/unblock", nil, 404)
	e.call(device, "POST", blocksPath+"/"+b.ID+"/unblock", nil, 200)
	if rec := get(""); rec.Body.Len() != 0 {
		t.Fatalf("%q", rec.Body)
	}

	// The token is replaced and revoked.
	again := read[firewallJSON](e, e.call(e.a, "POST", firewallsPath+"/"+f.ID+"/token", nil, 201))
	if rec := get(""); rec.Code != 404 || again.FeedURL == f.FeedURL {
		t.Fatalf("the old address still works: %d", rec.Code)
	}
	e.call(e.a, "DELETE", firewallsPath+"/"+f.ID+"/token", nil, 200)
	path = strings.TrimPrefix(again.FeedURL, "https://apm.example.com")
	if rec := get(""); rec.Code != 404 {
		t.Fatalf("a revoked address still works: %d", rec.Code)
	}
	token := f.FeedURL[strings.LastIndex(f.FeedURL, "/")+1:]
	if strings.Contains(e.log.String(), token) {
		t.Fatal("the token is in the log")
	}
}

// The whole way to a pfSense, which is a fake here.
func TestBlockingAtPfSense(t *testing.T) {
	e := newBlockingEnv(t)
	alias, details := []string{"203.0.113.1"}, []string{"by hand"}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any = map[string]any{"applied": true, "pending_subsystems": []string{}}
		switch {
		case r.Header.Get("X-API-Key") != "pf-key-0123456789":
			w.WriteHeader(401)
		case strings.HasSuffix(r.URL.Path, "/aliases"):
			data = []any{map[string]any{"id": 0, "name": "openlog_block", "type": "host", "address": alias, "detail": details}}
		case r.Method == "PATCH":
			var in struct{ Address, Detail []string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			alias, details = in.Address, in.Detail
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": data})
	}))
	defer srv.Close()
	in := map[string]any{"kind": "pfsense", "name": "Edge", "url": srv.URL, "alias": "openlog_block", "api_key": "pf-key-wrong-0000"}
	f := read[firewallJSON](e, e.call(e.a, "POST", firewallsPath, in, 201))
	type result struct {
		OK    bool
		Error string
	}
	if x := read[result](e, e.call(e.a, "POST", firewallsPath+"/"+f.ID+"/check", nil, 200)); x.OK || !strings.Contains(x.Error, "certificate") {
		t.Fatalf("%+v", x)
	}
	in["ca_certificate"] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	e.call(e.a, "PUT", firewallsPath+"/"+f.ID, in, 200)
	if x := read[result](e, e.call(e.a, "POST", firewallsPath+"/"+f.ID+"/check", nil, 200)); x.OK || !strings.Contains(x.Error, "401") {
		t.Fatalf("%+v", x)
	}
	in["api_key"] = "pf-key-0123456789"
	if b := e.call(e.a, "PUT", firewallsPath+"/"+f.ID, in, 200); strings.Contains(string(b), "pf-key") {
		t.Fatal("the key comes out again")
	}
	if x := read[result](e, e.call(e.a, "POST", firewallsPath+"/"+f.ID+"/check", nil, 200)); !x.OK {
		t.Fatalf("%+v", x)
	}
	b := read[blockJSON](e, e.call(e.a, "POST", blocksPath, blockBody(f.ID, nil), 201))
	worker := security.NewBlocker(e.s.security, security.BlockerOptions{Instance: "t", Guard: e.s.blocking.Guard, Log: quietLog()})
	e.must(worker.RunOnce(t.Context()))
	if strings.Join(alias, " ") != "203.0.113.1 "+attacker {
		t.Fatal(alias)
	}
	e.now = e.now.Add(2 * time.Hour)
	e.must(worker.RunOnce(t.Context()))
	if strings.Join(alias, " ") != "203.0.113.1" || details[0] != "by hand" {
		t.Fatal(alias, details)
	}
	past := read[struct{ Blocks []blockJSON }](e, e.call(e.a, "GET", blocksPath+"?state=ended", nil, 200)).Blocks
	if len(past) != 1 || past[0].ID != b.ID || past[0].EndReason != "expired" || past[0].Firewalls[0].State != "removed" {
		t.Fatalf("%+v", past)
	}
}

// The addresses of the organization's hosts come from their inventory.
func TestOwnHostAddress(t *testing.T) {
	addr := os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if addr == "" {
		t.Skip("OPENLOG_TEST_CLICKHOUSE_ADDR is not set")
	}
	e := newBlockingEnv(t)
	ctx := t.Context()
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	e.must(err)
	defer conn.Close()
	cms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	e.must(err)
	e.must(migrate.Run(ctx, conn, cms, quietLog()))
	tenant := "own-" + uuid.NewString()
	now := time.Now().UTC()
	for _, x := range []struct{ tenant, host, addresses string }{{tenant, "h1", `"10.0.0.1/24","91.198.174.7/24","2a02:ec80:300:ed1a::7/64"`}, {"other-" + tenant, "h2", `"91.198.174.8/24"`}} {
		b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog.inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data)")
		e.must(err)
		e.must(b.Append(x.tenant, x.host, uuid.NewString(), now.Add(-time.Hour), "network_interface", "eth0", `{"name":"eth0","addresses":[`+x.addresses+`]}`))
		e.must(b.Send())
		b, err = conn.PrepareBatch(ctx, "INSERT INTO openlog.hosts_local (tenant_id, host_id, host_name, last_seen)")
		e.must(err)
		e.must(b.Append(x.tenant, x.host, "name-of-"+x.host, now))
		e.must(b.Send())
	}
	e.s.db = query.New(conn, "openlog", 10*time.Second)
	e.s.now = time.Now
	p := &auth.Principal{TenantID: tenant}
	for a, want := range map[string]string{"91.198.174.7": "name-of-h1", "2a02:ec80:300:ed1a::7": "name-of-h1", "91.198.174.8": "", "91.198.174.70": "", "1.198.174.7": ""} {
		if got, err := e.s.ownHostAt(ctx, p, netip.MustParseAddr(a)); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", a, got, err, want)
		}
	}
}
