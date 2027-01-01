//go:build integration

package security

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/firewall"
)

// Addresses nobody in these tests connects to. They have to be public ones, or they would be refused.
const (
	bad1 = "91.198.174.192"
	bad2 = "2a02:ec80:300:ed1a::1"
	bad3 = "91.198.174.208"
)

// wall is a firewall in memory: entries by address, with their notes.
type wall struct {
	mu      sync.Mutex
	entries map[string]string
	down    error
	calls   int
	during  func()
}

func (w *wall) Check(context.Context) error { return w.down }
func (w *wall) Apply(_ context.Context, p firewall.Plan) (firewall.Result, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls++
	var res firewall.Result
	if w.down != nil {
		return res, w.down
	}
	want := map[string]string{}
	for _, e := range p.Keep {
		k := e.Addr.String()
		if note, ok := w.entries[k]; !ok {
			res.Gone = append(res.Gone, e.Addr)
			continue
		} else if !strings.HasPrefix(note, p.Owner) {
			res.Foreign = append(res.Foreign, e.Addr)
		}
		want[k] = e.Note
	}
	for _, e := range p.Add {
		if note, ok := w.entries[e.Addr.String()]; ok && !strings.HasPrefix(note, p.Owner) {
			res.Foreign = append(res.Foreign, e.Addr)
			continue
		}
		want[e.Addr.String()] = e.Note
	}
	for k, note := range w.entries {
		if _, ok := want[k]; !ok && strings.HasPrefix(note, p.Owner) {
			delete(w.entries, k)
		}
	}
	for k, note := range want {
		if old, ok := w.entries[k]; !ok || strings.HasPrefix(old, p.Owner) {
			w.entries[k] = note
		}
	}
	if w.during != nil {
		w.during()
	}
	return res, nil
}

func (w *wall) has(list ...string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, a := range list {
		if _, ok := w.entries[a]; !ok {
			return false
		}
	}
	return len(w.entries) == len(list)
}

type dnsNames map[string]string

func (n dnsNames) LookupTXT(context.Context, string) ([]string, error) { return nil, nil }
func (n dnsNames) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	if v, ok := n[host]; ok {
		return []netip.Addr{netip.MustParseAddr(v)}, nil
	}
	return nil, errors.New("no such host")
}

type blockEnv struct {
	*env
	w     *wall
	b     *Blocker
	guard BlockGuard
	fw    *Firewall
}

func newBlockEnv(t *testing.T) *blockEnv {
	e := &blockEnv{env: newEnv(t), w: &wall{entries: map[string]string{}}}
	kr, err := secrets.NewKeyring(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)), "")
	e.must(err)
	e.s.SetKeys(kr)
	e.b = NewBlocker(e.s, BlockerOptions{Instance: "pod-1", Log: quiet(), Connect: func(f *Firewall, key string) (firewall.Firewall, error) {
		if f.OrgID != e.org || key != "pf-key-0123456789" {
			return nil, fmt.Errorf("unexpected firewall %s with key %q", f.ID, key)
		}
		return e.w, nil
	}})
	e.guard = BlockGuard{Resolver: dnsNames{}, Openlog: func(context.Context, netip.Addr) bool { return false },
		OwnHost: func(context.Context, netip.Addr) (string, error) { return "", nil }, Asker: "91.198.174.1"}
	e.fw, err = e.s.CreateFirewall(e.ctx, e.org, Firewall{Kind: firewall.KindPfSense, Name: "Edge", Enabled: true,
		Config: FirewallConfig{URL: "https://fw.example.com", Alias: "openlog_block"}}, "pf-key-0123456789", e.actor)
	e.must(err)
	return e
}

func (e *blockEnv) feed() (*Firewall, []byte) {
	e.Helper()
	f, err := e.s.CreateFirewall(e.ctx, e.org, Firewall{Kind: firewall.KindFeed, Name: "List", Enabled: true}, "", e.actor)
	e.must(err)
	hash := bytes.Repeat([]byte(e.org[:1]), 32)
	copy(hash, strings.ReplaceAll(e.org, "-", ""))
	_, err = e.s.SetFeedToken(e.ctx, e.org, f.ID, hash, e.actor)
	e.must(err)
	return f, hash
}

func (e *blockEnv) try(address string, d time.Duration, at ...string) (*Block, error) {
	if at == nil {
		at = []string{e.fw.ID}
	}
	return e.s.BlockAddress(e.ctx, e.org, BlockRequest{Address: address, Reason: "scans us", Duration: d, FirewallIDs: at}, e.guard, e.actor)
}

func (e *blockEnv) block(address string, d time.Duration, at ...string) *Block {
	e.Helper()
	b, err := e.try(address, d, at...)
	e.must(err)
	return b
}

func (e *blockEnv) round() { e.Helper(); e.must(e.b.RunOnce(e.ctx)) }

func (e *blockEnv) state(b *Block, want string) {
	e.Helper()
	x, err := e.s.GetBlock(e.ctx, e.org, b.ID)
	e.must(err)
	var got []string
	for _, t := range x.Targets {
		got = append(got, t.Name+"="+t.State)
	}
	if s := strings.Join(got, " "); s != want {
		e.Fatalf("%s: %q, want %q", x.Address, s, want)
	}
}

func (e *blockEnv) messages() []string {
	e.Helper()
	rows, err := e.s.pool.Query(e.ctx, `SELECT payload->'rule'->>'name' FROM alert_notifications WHERE org_id = $1 AND payload->>'event' = 'security.block' ORDER BY created_at, id`, e.org)
	e.must(err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		e.must(rows.Scan(&v))
		out = append(out, v)
	}
	return out
}

func (e *blockEnv) audited(action string) int {
	return e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = $2`, e.org, action)
}

func TestBlockLivesAndEnds(t *testing.T) {
	e := newBlockEnv(t)
	ch := e.channel("webhook")
	e.channel("pagerduty")
	e.exec(`INSERT INTO security_settings (org_id, channel_ids) SELECT $1, array_agg(id) FROM alert_channels WHERE org_id = $1`, e.org)
	_ = ch
	e.observe(e.event(bad1, "x", SeverityLow))
	f := e.only()
	if got := f.BlockableAddresses(); !slices.Equal(got, []string{bad1}) {
		t.Fatal(got)
	}
	b, err := e.s.BlockAddress(e.ctx, e.org, BlockRequest{Address: bad1, Reason: "scans us", FirewallIDs: []string{e.fw.ID}, FindingID: f.ID}, e.guard, e.actor)
	e.must(err)
	if !b.ExpiresAt.Equal(e.clock().Add(DefaultBlockDuration)) || b.CreatedEmail != e.actor.Email || b.FindingTitle != f.Title {
		t.Fatalf("%+v", b)
	}
	e.state(b, "Edge=pending")
	other := e.block(bad2, time.Hour)
	e.round()
	e.state(b, "Edge=applied")
	if !e.w.has(bad1, bad2) {
		t.Fatal(e.w.entries)
	}
	if _, err := e.try(bad1, time.Hour); !errors.Is(err, ErrAlreadyBlocked) {
		t.Fatal(err)
	}

	// Its time passes while nothing runs; another process finds it.
	e.advance(61 * time.Minute)
	e.b = NewBlocker(e.s, BlockerOptions{Instance: "pod-2", Log: quiet(), Connect: e.b.o.Connect})
	e.round()
	e.state(other, "Edge=removed")
	e.state(b, "Edge=applied")
	if !e.w.has(bad1) {
		t.Fatal(e.w.entries)
	}
	e.advance(time.Second)
	got, err := e.s.Unblock(e.ctx, e.org, b.ID, e.actor)
	e.must(err)
	if got.EndReason != BlockUnblocked || got.EndedEmail != e.actor.Email {
		t.Fatalf("%+v", got)
	}
	_, err = e.s.Unblock(e.ctx, e.org, b.ID, e.actor) // twice is once
	e.must(err)
	e.round()
	if !e.w.has() {
		t.Fatal(e.w.entries)
	}
	if m := strings.Join(e.messages(), "|"); m != "Address blocked: "+bad1+"|Address blocked: "+bad2+"|Address unblocked: "+bad1 {
		t.Fatal(m) // one each, and none to PagerDuty
	}
	if e.audited("security.block.create") != 2 || e.audited("security.block.expire") != 1 || e.audited("security.block.end") != 1 || e.audited("security.firewall.create") != 1 {
		t.Fatal("audit")
	}
	f, err = e.s.Get(e.ctx, e.org, f.ID)
	e.must(err)
	if f.History[0].Kind != historyUnblocked || f.History[1].Kind != historyBlocked {
		t.Fatalf("%+v", f.History)
	}
	active, n, err := e.s.Blocks(e.ctx, e.org, false, 10, 0)
	e.must(err)
	past, m, err := e.s.Blocks(e.ctx, e.org, true, 10, 0)
	e.must(err)
	if n != 0 || len(active) != 0 || m != 2 || past[0].ID != b.ID {
		t.Fatalf("%d active, %d past", n, m)
	}
}

func TestBlockRenewIsAnotherApproval(t *testing.T) {
	e := newBlockEnv(t)
	b := e.block(bad1, time.Hour)
	e.round()
	e.advance(30 * time.Minute)
	in := BlockRequest{Address: bad1, Reason: "still scans us", Duration: 2 * time.Hour, FirewallIDs: []string{e.fw.ID}, Renew: true}
	next, err := e.s.BlockAddress(e.ctx, e.org, in, e.guard, e.actor)
	e.must(err)
	e.round()
	e.state(b, "Edge=removed")
	e.state(next, "Edge=applied")
	if !e.w.has(bad1) || !strings.Contains(e.w.entries[bad1], next.ExpiresAt.UTC().Format("15:04Z")) {
		t.Fatal(e.w.entries)
	}
	e.advance(45 * time.Minute) // past the first end
	e.round()
	if !e.w.has(bad1) {
		t.Fatal("the end of the first approval ended the second")
	}
}

func TestBlockRules(t *testing.T) {
	e := newBlockEnv(t)
	_, err := e.s.SetProtected(e.ctx, e.org, []string{"91.198.175.0/24"}, e.actor)
	e.must(err)
	e.exec(`INSERT INTO security_scan_settings (org_id, source_addresses) VALUES ($1, '{91.198.174.30}')`, e.org)
	e.exec(`INSERT INTO security_scan_targets (org_id, kind, ref, name, interval_days, verified_at) VALUES ($1, 'domain', 'shop.example.com', 'shop', 7, now())`, e.org)
	e.guard.Resolver = dnsNames{"fw.example.com": "91.198.174.40", "shop.example.com": "91.198.174.41"}
	e.guard.Openlog = func(_ context.Context, a netip.Addr) bool { return a.String() == "91.198.174.42" }
	e.guard.OwnHost = func(_ context.Context, a netip.Addr) (string, error) {
		if a.String() == "91.198.174.43" {
			return "web-1", nil
		}
		return "", nil
	}
	for address, want := range map[string]string{"91.198.174.1": firewall.RefusedYourself, "91.198.175.7": firewall.RefusedProtected, "91.198.174.30": firewall.RefusedScanner,
		"91.198.174.40": firewall.RefusedFirewall, "91.198.174.41": firewall.RefusedOwnDomain, "91.198.174.42": firewall.RefusedOpenlog, "91.198.174.43": firewall.RefusedOwnHost,
		"104.16.0.1": firewall.RefusedProxy, "10.0.0.1": firewall.RefusedPrivate, "91.198.174.0/24": firewall.RefusedRange} {
		var r *firewall.Refusal
		if _, err := e.try(address, time.Hour); !errors.As(err, &r) || r.Code != want {
			t.Errorf("%s: %v, want %s", address, err, want)
		}
	}
	// Not knowing is not a yes.
	ok := e.guard.OwnHost
	e.guard.OwnHost = func(context.Context, netip.Addr) (string, error) { return "", errors.New("down") }
	if _, err := e.try(bad1, time.Hour); err == nil {
		t.Error("blocked without knowing the own hosts")
	}
	e.guard.OwnHost = ok
	for name, in := range map[string]BlockRequest{"too long": {Duration: MaxBlockDuration + time.Hour}, "too short": {Duration: time.Minute}, "no reason": {Reason: " "}, "nowhere": {FirewallIDs: []string{}},
		"another firewall": {FirewallIDs: []string{"00000000-0000-0000-0000-000000000001"}}, "another finding": {FindingID: "00000000-0000-0000-0000-000000000001"}} {
		in.Address = bad1
		if in.Reason == "" {
			in.Reason = "x"
		}
		if in.FirewallIDs == nil {
			in.FirewallIDs = []string{e.fw.ID}
		}
		if _, err := e.s.BlockAddress(e.ctx, e.org, in, e.guard, e.actor); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	for name, a := range map[string]Actor{"nobody": {}, "a key": {UserID: e.user, APIKeyID: "k"}} {
		if _, err := e.s.BlockAddress(e.ctx, e.org, BlockRequest{Address: bad1, Reason: "x", FirewallIDs: []string{e.fw.ID}}, e.guard, a); err == nil {
			t.Errorf("%s blocked an address", name)
		}
	}
	// The firewall of another organization.
	x := newBlockEnv(t)
	if _, err := x.try(bad1, time.Hour, e.fw.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("blocked at the firewall of another organization: %v", err)
	}
	e.exec(`INSERT INTO security_blocks (org_id, address, reason, created_at, expires_at) SELECT $1, '91.1.' || i / 250 || '.' || i % 250, 'x', $2, $2::timestamptz + interval '1 hour'
		FROM generate_series(1, $3) i`, e.org, e.clock(), MaxActiveBlocks)
	if _, err := e.try(bad1, time.Hour); !errors.Is(err, ErrTooManyBlocks) {
		t.Errorf("no limit: %v", err)
	}
	if n := e.count(`SELECT count(*) FROM security_block_targets t JOIN security_blocks b ON b.id = t.block_id WHERE b.org_id = $1`, e.org); n != 0 {
		t.Errorf("%d blocks were sent out", n)
	}
}

func TestProtectingAnAddressUnblocksIt(t *testing.T) {
	e := newBlockEnv(t)
	b, keep := e.block(bad1, time.Hour), e.block(bad2, time.Hour)
	e.round()
	got, err := e.s.SetProtected(e.ctx, e.org, []string{"91.198.174.0/24", "91.198.174.5"}, e.actor)
	e.must(err)
	if !slices.Equal(got, []string{"91.198.174.0/24", "91.198.174.5"}) {
		t.Fatal(got)
	}
	e.round()
	e.state(b, "Edge=removed")
	e.state(keep, "Edge=applied")
	if !e.w.has(bad2) {
		t.Fatal(e.w.entries)
	}
}

func TestReconcile(t *testing.T) {
	e := newBlockEnv(t)
	owner := e.fw.owner()
	e.w.entries[bad3] = "by hand"
	a, b, foreign := e.block(bad1, 24*time.Hour), e.block(bad2, 24*time.Hour), e.block(bad3, 24*time.Hour)
	e.round()
	e.state(foreign, "Edge=foreign")
	calls := e.w.calls
	e.round()
	if e.w.calls != calls {
		t.Fatal("nothing is due and the firewall was asked")
	}
	delete(e.w.entries, bad1)                     // somebody took it out at the firewall
	e.w.entries["91.198.174.99"] = owner + " old" // a change that was never recorded
	e.advance(reconcileEvery + time.Second)
	e.round()
	e.state(a, "Edge=gone")
	e.state(b, "Edge=applied")
	if !e.w.has(bad2, bad3) {
		t.Fatal(e.w.entries)
	}
	for _, x := range []*Block{a, b, foreign} {
		_, err := e.s.Unblock(e.ctx, e.org, x.ID, e.actor)
		e.must(err)
	}
	e.round()
	if !e.w.has(bad3) || e.w.entries[bad3] != "by hand" {
		t.Fatalf("what somebody entered by hand did not stay: %v", e.w.entries)
	}
}

func TestUnblockWhileTheFirewallIsBeingChanged(t *testing.T) {
	e := newBlockEnv(t)
	b := e.block(bad1, time.Hour)
	e.w.during = func() {
		e.w.during = nil
		_, err := e.s.Unblock(e.ctx, e.org, b.ID, e.actor)
		e.must(err)
	}
	e.round()
	e.round()
	e.state(b, "Edge=removed")
	if !e.w.has() {
		t.Fatal("the address stays blocked for ever")
	}
}

func TestOnePodChangesAFirewall(t *testing.T) {
	e := newBlockEnv(t)
	for i := range 20 {
		e.block(fmt.Sprintf("91.198.170.%d", i+1), time.Hour)
	}
	var wg sync.WaitGroup
	for i := range 6 {
		b := NewBlocker(e.s, BlockerOptions{Instance: fmt.Sprint("pod-", i), Log: quiet(), Connect: e.b.o.Connect})
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := b.RunOnce(e.ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if e.w.calls != 1 || len(e.w.entries) != 20 {
		t.Fatalf("%d calls, %d entries", e.w.calls, len(e.w.entries))
	}
	// A pod that died holds its lease until it ends, and not longer.
	e.exec(`UPDATE security_firewalls SET next_sync_at = $2, owner = 'dead', lease_until = now() + interval '1 minute' WHERE id = $1`, e.fw.ID, e.clock())
	e.round()
	if e.w.calls != 1 {
		t.Fatal("the lease of another pod was ignored")
	}
	e.exec(`UPDATE security_firewalls SET lease_until = now() - interval '1 second' WHERE id = $1`, e.fw.ID)
	e.round()
	if e.w.calls != 2 {
		t.Fatal("the work of a dead pod stays")
	}
}

func TestFirewallThatCannotBeUpdated(t *testing.T) {
	e := newBlockEnv(t)
	e.channel("webhook")
	e.exec(`INSERT INTO security_settings (org_id, channel_ids) SELECT $1, array_agg(id) FROM alert_channels WHERE org_id = $1`, e.org)
	old := e.block(bad1, time.Hour)
	e.round()
	e.w.down = errors.New("connection refused")
	e.advance(2 * time.Hour)
	b := e.block(bad2, time.Hour)
	open := func() int {
		return e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, RuleFirewallFailed)
	}
	e.round()
	if open() != 0 {
		t.Fatal("one failure is a finding already")
	}
	for range 6 {
		e.advance(maxBlockWait)
		e.round()
	}
	if open() != 1 {
		t.Fatal("no finding")
	}
	f, err := e.s.Firewall(e.ctx, e.org, e.fw.ID)
	e.must(err)
	if f.LastError != "connection refused" || f.FailingSince == nil || f.Removing != 2 { // both are over by now
		t.Fatalf("%+v", f)
	}
	e.state(old, "Edge=removing")
	active, _, err := e.s.Blocks(e.ctx, e.org, false, 10, 0)
	e.must(err)
	if len(active) != 2 || active[0].Targets[0].Error != "connection refused" {
		t.Fatalf("an address that is still blocked is not in the list: %+v", active)
	}
	n := 0
	for _, m := range e.messages() {
		if strings.HasPrefix(m, "Firewall could not be updated") {
			n++
		}
	}
	if n != 2 { // not blocked, and still blocked after its end
		t.Fatalf("%d messages: %v", n, e.messages())
	}
	e.w.down = nil
	e.advance(maxBlockWait)
	e.round()
	e.state(old, "Edge=removed")
	e.state(b, "Edge=removed")
	if open() != 0 || !e.w.has() {
		t.Fatalf("%d findings, %v", open(), e.w.entries)
	}
}

func TestFirewallSettings(t *testing.T) {
	e := newBlockEnv(t)
	if !e.fw.SecretSet || e.fw.SecretUnreadable {
		t.Fatalf("%+v", e.fw)
	}
	if n := e.count(`SELECT count(*) FROM security_firewalls WHERE id = $1 AND (secret LIKE '%pf-key%' OR config::text LIKE '%pf-key%')`, e.fw.ID); n != 0 {
		t.Fatal("the key is stored as it is")
	}
	in := *e.fw
	in.Config.URL = "https://evil.example.com"
	var ve *ValidationError
	if _, err := e.s.UpdateFirewall(e.ctx, e.org, e.fw.ID, in, "", e.actor); !errors.As(err, &ve) || ve.Field != "api_key" {
		t.Fatalf("the key went to another address: %v", err)
	}
	b := e.block(bad1, time.Hour)
	e.round()
	if _, err := e.s.UpdateFirewall(e.ctx, e.org, e.fw.ID, in, "pf-key-0123456789", e.actor); !errors.Is(err, ErrFirewallInUse) {
		t.Fatalf("moved away from an address that stays blocked: %v", err)
	}
	if _, err := e.s.DeleteFirewall(e.ctx, e.org, e.fw.ID, false, e.actor); !errors.Is(err, ErrFirewallInUse) {
		t.Fatal(err)
	}
	in = *e.fw
	in.Enabled = false
	_, err := e.s.UpdateFirewall(e.ctx, e.org, e.fw.ID, in, "", e.actor)
	e.must(err)
	e.round()
	e.state(b, "Edge=removed")
	if !e.w.has() {
		t.Fatal("switched off, and the address is still blocked")
	}
	if _, err := e.try(bad2, time.Hour); !errors.Is(err, ErrFirewallOff) {
		t.Fatal(err)
	}
	in.Enabled = true
	_, err = e.s.UpdateFirewall(e.ctx, e.org, e.fw.ID, in, "", e.actor)
	e.must(err)
	b = e.block(bad2, time.Hour)
	e.round()
	left, err := e.s.DeleteFirewall(e.ctx, e.org, e.fw.ID, true, e.actor)
	e.must(err)
	if !slices.Equal(left, []string{bad2}) {
		t.Fatal(left)
	}
	e.state(b, "Edge=abandoned")
	for name, f := range map[string]Firewall{
		"http":            {Kind: firewall.KindPfSense, Name: "x", Config: FirewallConfig{URL: "http://fw.example.com", Alias: "a"}},
		"a path":          {Kind: firewall.KindPfSense, Name: "x", Config: FirewallConfig{URL: "https://fw.example.com/api", Alias: "a"}},
		"a password":      {Kind: firewall.KindPfSense, Name: "x", Config: FirewallConfig{URL: "https://u:p@fw.example.com", Alias: "a"}},
		"no alias":        {Kind: firewall.KindPfSense, Name: "x", Config: FirewallConfig{URL: "https://fw.example.com"}},
		"no certificate":  {Kind: firewall.KindPfSense, Name: "x", Config: FirewallConfig{URL: "https://fw.example.com", Alias: "a", CAPEM: "nonsense"}},
		"another account": {Kind: firewall.KindCloudflare, Name: "x", Config: FirewallConfig{AccountID: "../zones", List: "a"}},
		"unknown":         {Kind: "iptables", Name: "x"},
	} {
		if _, err := e.s.CreateFirewall(e.ctx, e.org, f, "pf-key-0123456789", e.actor); !errors.As(err, &ve) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestFeed(t *testing.T) {
	e := newBlockEnv(t)
	f, hash := e.feed()
	all := func(netip.Addr) bool { return true }
	fetch := func(want func(netip.Addr) bool) string {
		t.Helper()
		l, err := e.s.Feed(e.ctx, hash, "91.198.174.50", want)
		e.must(err)
		return fmt.Sprint(l)
	}
	a := e.block(bad1, time.Hour, f.ID)
	b := e.block(bad2, 24*time.Hour, f.ID)
	e.block(bad3, 24*time.Hour) // at the other firewall only
	e.state(a, "List=pending")
	if got := fetch(netip.Addr.Is4); got != "["+bad1+"]" {
		t.Fatal(got)
	}
	e.state(a, "List=applied")
	e.state(b, "List=pending") // not asked for
	if got := fetch(all); got != "[2a02:ec80:300:ed1a::1 91.198.174.192]" {
		t.Fatal(got)
	}
	// The one that fetches is the firewall: its address is not blocked.
	var r *firewall.Refusal
	if _, err := e.try("91.198.174.50", time.Hour, f.ID); !errors.As(err, &r) || r.Code != firewall.RefusedFirewall {
		t.Fatal(err)
	}
	// On time without any worker.
	e.advance(time.Hour)
	if got := fetch(all); got != "["+bad2+"]" {
		t.Fatal(got)
	}
	e.round()
	e.state(a, "List=removing")
	open := func() int {
		return e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, RuleFirewallFailed)
	}
	e.advance(50 * time.Minute)
	e.round()
	if open() != 0 {
		t.Fatal("too early")
	}
	e.advance(20 * time.Minute) // later than the hour it is expected in
	e.round()
	e.round()
	if open() != 1 {
		t.Fatal("a firewall that stopped fetching is not noticed")
	}
	fetch(all)
	e.round()
	e.state(a, "List=removed")
	if open() != 0 {
		t.Fatal("the finding stays")
	}
	_, err := e.s.SetFeedToken(e.ctx, e.org, f.ID, nil, e.actor)
	e.must(err)
	if _, err := e.s.Feed(e.ctx, hash, "", all); !errors.Is(err, ErrFeedUnknown) {
		t.Fatal(err)
	}
	if e.w.calls == 0 || !e.w.has(bad3) {
		t.Fatal("the other firewall")
	}
}

func TestRotateFirewallSecrets(t *testing.T) {
	e := newBlockEnv(t)
	oldKey, newKey := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)), base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{8}, 32))
	kr, err := secrets.NewKeyring(newKey, oldKey)
	e.must(err)
	e.s.SetKeys(kr)
	_, _, pending, err := e.s.RotateFirewallSecrets(e.ctx, true)
	e.must(err)
	if pending < 1 {
		t.Fatal(pending)
	}
	_, _, _, err = e.s.RotateFirewallSecrets(e.ctx, false)
	e.must(err)
	kr, err = secrets.NewKeyring(newKey, "")
	e.must(err)
	e.s.SetKeys(kr)
	e.block(bad1, time.Hour)
	e.round()
	if !e.w.has(bad1) {
		t.Fatal("the key did not survive")
	}
}
