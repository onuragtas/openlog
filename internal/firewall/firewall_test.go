package firewall

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The fakes follow the documented APIs: https://pfrest.org with the package's own models, and https://developers.cloudflare.com/api. No real
// firewall is part of these tests.

const owner = "openlog:0a1b2c3d"

func allow(netip.Addr, uint16) error { return nil }

func entry(a, until string) Entry {
	return Entry{netip.MustParseAddr(a), owner + " until " + until}
}

func addrs(list ...string) (out []netip.Addr) {
	for _, s := range list {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

type fakePfSense struct {
	t       *testing.T
	aliases []map[string]any
	pending []string
	calls   []string
	slow    int  // answers of GET apply that still say "pending"
	noApply bool // POST apply fails
	moved   bool // another alias takes the id between reading and writing
}

func (f *fakePfSense) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	answer := func(code int, msg string, data any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": code, "status": "ok", "response_id": "X", "message": msg, "data": data})
	}
	if r.Header.Get("X-API-Key") != "pf-key-0123456789" {
		answer(401, "Authentication failed", []any{})
		return
	}
	status := func() map[string]any {
		return map[string]any{"applied": len(f.pending) == 0, "pending_subsystems": append([]string{}, f.pending...)}
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v2/firewall/aliases":
		out := []map[string]any{}
		for i, a := range f.aliases {
			if a["name"] == r.URL.Query().Get("name") {
				a["id"] = i
				out = append(out, a)
			}
		}
		answer(200, "", out)
	case "PATCH /api/v2/firewall/alias":
		var in struct {
			ID      int      `json:"id"`
			Name    string   `json:"name"`
			Address []string `json:"address"`
			Detail  []string `json:"detail"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if f.moved {
			f.aliases = append([]map[string]any{{"name": "servers", "type": "host", "address": []string{"10.0.0.1"}, "detail": []string{"db"}}}, f.aliases...)
		}
		a := f.aliases[in.ID]
		if a["name"] != in.Name {
			answer(400, "Field `name` cannot be changed after it has been created", []any{})
			return
		}
		if len(in.Detail) > len(in.Address) {
			answer(400, "too many details", []any{})
			return
		}
		a["address"], a["detail"] = in.Address, in.Detail
		f.pending = append(f.pending, "aliases")
		answer(200, "", a)
	case "GET /api/v2/firewall/apply":
		if f.slow > 0 {
			f.slow--
			if f.slow == 0 {
				f.pending = nil
			}
		}
		answer(200, "", status())
	case "POST /api/v2/firewall/apply":
		if f.noApply {
			answer(500, "no", []any{})
			return
		}
		if f.slow == 0 {
			f.pending = nil
		}
		answer(200, "", status())
	default:
		f.t.Errorf("unexpected call %s %s", r.Method, r.URL)
		answer(404, "", nil)
	}
}

func (f *fakePfSense) alias(name string) map[string]any {
	for _, a := range f.aliases {
		if a["name"] == name {
			return a
		}
	}
	return nil
}

func newPf(t *testing.T) (*fakePfSense, *PfSense) {
	f := &fakePfSense{t: t, aliases: []map[string]any{
		{"name": "admins", "type": "host", "address": []string{"10.1.1.1"}, "detail": []string{"me"}},
		{"name": "openlog_block", "type": "host", "address": []string{"203.0.113.9", "bad.example.com"}, "detail": []string{"by hand", "also by hand"}},
	}}
	srv := httptest.NewTLSServer(f)
	t.Cleanup(srv.Close)
	roots, err := CertPool(string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})))
	if err != nil {
		t.Fatal(err)
	}
	c := NewPfSense(srv.URL, "openlog_block", "pf-key-0123456789", roots, allow)
	c.poll = time.Millisecond
	return f, c
}

func TestPfSense(t *testing.T) {
	f, c := newPf(t)
	ctx := t.Context()
	if err := c.Check(ctx); err != nil {
		t.Fatal(err)
	}
	e1, e2 := entry("198.51.100.1", "x"), entry("2001:db8::1", "x")
	res, err := c.Apply(ctx, Plan{Owner: owner, Add: []Entry{e1, e2, entry("203.0.113.9", "x")}})
	if err != nil || !reflect.DeepEqual(res.Foreign, addrs("203.0.113.9")) {
		t.Fatalf("%+v %v", res, err)
	}
	a := f.alias("openlog_block")
	if got := fmt.Sprint(a["address"], a["detail"]); got != "[203.0.113.9 bad.example.com 198.51.100.1 2001:db8::1] [by hand also by hand "+e1.Note+" "+e2.Note+"]" || len(f.pending) != 0 {
		t.Fatalf("%s, pending %v", got, f.pending)
	}
	// Nothing to change is nothing written.
	f.calls = nil
	if _, err := c.Apply(ctx, Plan{Owner: owner, Keep: []Entry{e1, e2}}); err != nil || slices.Contains(f.calls, "PATCH /api/v2/firewall/alias") {
		t.Fatalf("%v %v", f.calls, err)
	}
	// An address taken out at the firewall is not put back; an address of the plan no more goes; what others entered stays, also the same address.
	a["address"], a["detail"] = []string{"203.0.113.9", "bad.example.com", "2001:db8::1"}, []string{"by hand", "also by hand", e2.Note}
	res, err = c.Apply(ctx, Plan{Owner: owner, Keep: []Entry{e1}})
	if err != nil || !reflect.DeepEqual(res.Gone, addrs("198.51.100.1")) || fmt.Sprint(a["address"]) != "[203.0.113.9 bad.example.com]" {
		t.Fatalf("%+v %v %v", res, err, a)
	}
	if fmt.Sprint(f.alias("admins")) != fmt.Sprint(map[string]any{"name": "admins", "type": "host", "address": []string{"10.1.1.1"}, "detail": []string{"me"}}) {
		t.Fatalf("another alias changed: %v", f.alias("admins"))
	}
	// A renewed block has another end.
	_, _ = c.Apply(ctx, Plan{Owner: owner, Add: []Entry{e1}})
	if _, err = c.Apply(ctx, Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "later")}}); err != nil || !strings.Contains(fmt.Sprint(a["detail"]), "until later") || strings.Contains(fmt.Sprint(a["detail"]), "until x") {
		t.Fatalf("%v %v", a, err)
	}
}

func TestPfSenseLeavesUnappliedWorkAlone(t *testing.T) {
	f, c := newPf(t)
	f.pending = []string{"filter"}
	plan := Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "x")}}
	if _, err := c.Apply(t.Context(), plan); err == nil || !strings.Contains(err.Error(), "filter") || slices.Contains(f.calls, "POST /api/v2/firewall/apply") ||
		slices.Contains(f.calls, "PATCH /api/v2/firewall/alias") {
		t.Fatalf("%v %v", err, f.calls)
	}
}

func TestPfSenseFinishesWhatWasNotApplied(t *testing.T) {
	f, c := newPf(t)
	plan := Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "x")}, Unsettled: true}
	f.noApply = true
	if _, err := c.Apply(t.Context(), plan); err == nil {
		t.Fatal("an alias that is not applied passed for done")
	}
	f.noApply, f.slow = false, 3
	if _, err := c.Apply(t.Context(), plan); err != nil || len(f.pending) != 0 {
		t.Fatalf("%v, pending %v", err, f.pending)
	}
}

func TestPfSenseRefuses(t *testing.T) {
	plan := Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "x")}}
	f, c := newPf(t)
	f.moved = true
	if _, err := c.Apply(t.Context(), plan); err == nil || fmt.Sprint(f.alias("servers")["address"]) != "[10.0.0.1]" {
		t.Fatalf("%v: wrote into %v", err, f.alias("servers"))
	}
	for name, change := range map[string]func(*fakePfSense, *PfSense){
		"no alias":  func(_ *fakePfSense, c *PfSense) { c.alias = "other" },
		"a network": func(f *fakePfSense, _ *PfSense) { f.alias("openlog_block")["type"] = "network" },
		"wrong key": func(_ *fakePfSense, c *PfSense) { c.key = "secret-but-wrong" },
		"not public": func(_ *fakePfSense, c *PfSense) {
			c.http = newHTTPClient(nil, func(netip.Addr, uint16) error { return errors.New("not allowed") })
		},
		"no trust": func(_ *fakePfSense, c *PfSense) { c.http = newHTTPClient(nil, allow) },
	} {
		f, c := newPf(t)
		change(f, c)
		_, err := c.Apply(t.Context(), plan)
		if err == nil || c.Check(t.Context()) == nil || strings.Contains(err.Error(), c.key) || slices.Contains(f.calls, "PATCH /api/v2/firewall/alias") {
			t.Errorf("%s: %v %v", name, err, f.calls)
		}
	}
}

// The key must not follow a redirect to somewhere else.
func TestNoRedirect(t *testing.T) {
	hits := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer srv.Close()
	if err := NewPfSense(srv.URL, "a", "pf-key-0123456789", nil, allow).Check(t.Context()); err == nil || hits != 0 {
		t.Fatalf("%v, %d requests", err, hits)
	}
}

type fakeCloudflare struct {
	t      *testing.T
	items  []map[string]string
	n      int
	ops    map[string]int // polls until done
	busy   bool
	fail   bool
	writes []string
}

func (f *fakeCloudflare) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	answer := func(status int, result, info any, errs ...map[string]any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"success": len(errs) == 0, "errors": append([]map[string]any{}, errs...), "messages": []any{}, "result": result, "result_info": info})
	}
	if r.Header.Get("Authorization") != "Bearer cf-token-0123456789" {
		answer(403, nil, nil, map[string]any{"code": 10000, "message": "Authentication error"})
		return
	}
	const base = "/accounts/0123456789abcdef0123456789abcdef/rules/lists"
	start := func() {
		if f.busy {
			answer(400, nil, nil, map[string]any{"code": 10033, "message": "a pending bulk operation exists"})
			return
		}
		f.n++
		id := fmt.Sprint("op", f.n)
		f.ops[id] = 2
		answer(200, map[string]any{"operation_id": id}, nil)
	}
	path := strings.TrimPrefix(r.URL.Path, base)
	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method)
	}
	switch {
	case r.Method == "GET" && path == "":
		answer(200, []map[string]any{{"id": "l0", "name": "office", "kind": "ip"}, {"id": "l1", "name": "openlog_block", "kind": "ip"}, {"id": "l2", "name": "hosts", "kind": "hostname"}}, nil)
	case r.Method == "GET" && path == "/l1/items": // two per page, whatever was asked for
		from := 0
		_, _ = fmt.Sscanf(r.URL.Query().Get("cursor"), "c%d", &from)
		to := min(from+2, len(f.items))
		cursors := map[string]any{}
		if to < len(f.items) {
			cursors["after"] = fmt.Sprintf("c%d", to)
		}
		answer(200, f.items[from:to], map[string]any{"cursors": cursors})
	case r.Method == "POST" && path == "/l1/items":
		var in []map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		for _, x := range in {
			f.items = slices.DeleteFunc(f.items, func(y map[string]string) bool { return y["ip"] == x["ip"] })
			f.n++
			f.items = append(f.items, map[string]string{"id": fmt.Sprint("i", f.n), "ip": x["ip"], "comment": x["comment"]})
		}
		start()
	case r.Method == "DELETE" && path == "/l1/items":
		var in struct {
			Items []struct{ ID string } `json:"items"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		for _, x := range in.Items {
			f.items = slices.DeleteFunc(f.items, func(y map[string]string) bool { return y["id"] == x.ID })
		}
		start()
	case r.Method == "GET" && strings.HasPrefix(path, "/bulk_operations/"):
		id := strings.TrimPrefix(path, "/bulk_operations/")
		if f.ops[id]--; f.ops[id] > 0 {
			answer(200, map[string]any{"id": id, "status": "running"}, nil)
		} else if f.fail {
			answer(200, map[string]any{"id": id, "status": "failed", "error": "too many items"}, nil)
		} else {
			answer(200, map[string]any{"id": id, "status": "completed"}, nil)
		}
	default:
		f.t.Errorf("unexpected call %s %s", r.Method, r.URL)
		answer(404, nil, nil)
	}
}

func newCF(t *testing.T) (*fakeCloudflare, *Cloudflare) {
	f := &fakeCloudflare{t: t, ops: map[string]int{}, items: []map[string]string{{"id": "h1", "ip": "203.0.113.9", "comment": "by hand"}, {"id": "h2", "ip": "203.0.113.64/26"}, {"id": "h3", "ip": "192.0.2.77", "comment": "openlog:ffffffff until x"}}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := NewCloudflare("0123456789abcdef0123456789abcdef", "openlog_block", "cf-token-0123456789", allow)
	c.base, c.poll = srv.URL, time.Millisecond
	return f, c
}

func (f *fakeCloudflare) list() (out []string) {
	for _, x := range f.items {
		out = append(out, x["ip"])
	}
	return out
}

func TestCloudflare(t *testing.T) {
	f, c := newCF(t)
	ctx := t.Context()
	e1, e2 := entry("198.51.100.1", "x"), entry("2001:db8::1", "x")
	res, err := c.Apply(ctx, Plan{Owner: owner, Add: []Entry{e1, e2, entry("203.0.113.9", "x")}})
	if err != nil || !reflect.DeepEqual(res.Foreign, addrs("203.0.113.9")) || f.items[0]["comment"] != "by hand" {
		t.Fatalf("%+v %v %v", res, err, f.items)
	}
	if got := strings.Join(f.list(), " "); got != "203.0.113.9 203.0.113.64/26 192.0.2.77 198.51.100.1 2001:db8::1" {
		t.Fatal(got)
	}
	f.writes = nil
	if _, err := c.Apply(ctx, Plan{Owner: owner, Keep: []Entry{e1, e2}}); err != nil || f.writes != nil {
		t.Fatalf("%v %v", f.writes, err)
	}
	// Renewed: the comment changes and the address does not leave the list. The other one goes, those of others stay.
	if _, err := c.Apply(ctx, Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "later")}}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.list(), " "); got != "203.0.113.9 203.0.113.64/26 192.0.2.77 198.51.100.1" || !strings.HasSuffix(f.items[3]["comment"], "later") {
		t.Fatal(got, f.items)
	}
}

func TestCloudflareFails(t *testing.T) {
	plan := Plan{Owner: owner, Add: []Entry{entry("198.51.100.1", "x")}}
	for name, change := range map[string]func(*fakeCloudflare, *Cloudflare){
		"busy":       func(f *fakeCloudflare, _ *Cloudflare) { f.busy = true },
		"failed":     func(f *fakeCloudflare, _ *Cloudflare) { f.fail = true },
		"no list":    func(_ *fakeCloudflare, c *Cloudflare) { c.list = "nothing" },
		"other kind": func(_ *fakeCloudflare, c *Cloudflare) { c.list = "hosts" },
		"token":      func(_ *fakeCloudflare, c *Cloudflare) { c.token = "cf-token-wrong" },
	} {
		f, c := newCF(t)
		change(f, c)
		if _, err := c.Apply(context.Background(), plan); err == nil || strings.Contains(err.Error(), c.token) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseAddress(t *testing.T) {
	for in, want := range map[string]string{
		"91.198.174.192": "", " 2a00:1450:4001:800::200e ": "", "::ffff:91.198.174.192": "",
		"91.198.174.0/24": RefusedRange, "91.198.174.1, 91.198.174.2": RefusedRange, "91.198.174.1-9": RefusedInvalid, "example.com": RefusedInvalid, "": RefusedInvalid,
		"10.0.0.1": RefusedPrivate, "172.20.1.1": RefusedPrivate, "192.168.1.1": RefusedPrivate, "127.0.0.1": RefusedPrivate, "169.254.1.1": RefusedPrivate, "fe80::1%eth0": RefusedPrivate,
		"::ffff:10.0.0.1": RefusedPrivate, "fd00::1": RefusedPrivate, "100.64.0.1": RefusedReserved, "192.0.2.1": RefusedReserved, "203.0.113.5": RefusedReserved, "2001:db8::1": RefusedReserved,
		"224.0.0.1": RefusedReserved, "0.0.0.0": RefusedReserved, "255.255.255.255": RefusedReserved, "64:ff9b::7f00:1": RefusedReserved,
	} {
		a, r := ParseAddress(in)
		got := ""
		if r != nil {
			got = r.Code
			if r.Error() == "" {
				t.Errorf("%s has no explanation", got)
			}
		}
		if got != want || (want == "" && a.Is4In6()) {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestShared(t *testing.T) {
	for in, want := range map[string]string{"104.16.1.1": RefusedProxy, "2606:4700::1": RefusedProxy, "151.101.1.1": RefusedProxy, "1.1.1.1": RefusedDNS, "8.8.8.8": RefusedDNS, "91.198.174.192": ""} {
		got := ""
		if r := CheckShared(netip.MustParseAddr(in)); r != nil {
			got = r.Code
		}
		if got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
	a := netip.MustParseAddr
	if !SameNetwork(a("2a00:1:2:3::1"), a("2a00:1:2:3:ffff::9")) || SameNetwork(a("2a00:1:2:3::1"), a("2a00:1:2:4::1")) || SameNetwork(a("91.198.174.1"), a("91.198.174.2")) {
		t.Error("SameNetwork")
	}
}

func TestParseProtected(t *testing.T) {
	got, err := ParseProtected([]string{" 91.198.174.192", "91.198.174.7/24", "91.198.174.0/24", "", "2a00::/16"})
	if err != nil || fmt.Sprint(got) != "[91.198.174.192/32 91.198.174.0/24 2a00::/16]" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"example.com", "1.2.3", "fe80::1%eth0"} {
		if _, err := ParseProtected([]string{bad}); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
}
