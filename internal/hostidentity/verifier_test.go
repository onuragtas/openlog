package hostidentity_test

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

const tenantA = "tenant-a"

var body = []byte("payload")

// clock is a settable time source.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type env struct {
	st  *identitytest.MemStore
	clk *clock
	v   *hostidentity.Verifier
}

func newEnv(mode hostidentity.Mode) *env {
	e := &env{st: identitytest.NewMemStore(mode), clk: &clock{now: time.UnixMilli(1_800_000_000_000)}}
	e.v = e.replica()
	return e
}

// replica is another ingest pod on the same store.
func (e *env) replica() *hostidentity.Verifier {
	return hostidentity.NewVerifier(e.st, hostidentity.Options{Now: e.clk.Now})
}

func newKey(t *testing.T, host string) *wire.Key {
	t.Helper()
	k, err := wire.NewKey(host)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func (e *env) signed(t *testing.T, k *wire.Key, at time.Time) hostidentity.Request {
	t.Helper()
	h, err := k.Sign(wire.Request{Method: "POST", Path: "/v1/logs", LicenseKey: "lk", BodySHA256: wire.BodyDigest(body)}, at)
	if err != nil {
		t.Fatal(err)
	}
	return hostidentity.Request{TenantID: tenantA, LicenseKey: "lk", Method: "POST", Path: "/v1/logs",
		Header: http.Header{wire.Header: {h}}, RemoteAddr: "192.0.2.7:4711", Body: body}
}

func verify(t *testing.T, v *hostidentity.Verifier, r hostidentity.Request) hostidentity.Result {
	t.Helper()
	res, err := v.Verify(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (e *env) host(t *testing.T, id string) hostidentity.Host {
	t.Helper()
	if err := e.v.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	h, err := e.st.Host(context.Background(), "", id)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestFirstUseBindsAndLaterRequestsUseTheCache(t *testing.T) {
	e := newEnv(hostidentity.ModeEnforce)
	k := newKey(t, "h1")
	for range 20 {
		if id, ok := verify(t, e.v, e.signed(t, k, e.clk.Now())).Verified(); !ok || id != "h1" {
			t.Fatalf("verified = %q, %v", id, ok)
		}
	}
	if loads, enrols := e.st.Calls(); loads != 1 || enrols != 1 {
		t.Fatalf("%d loads and %d enrolments for 20 requests, want 1 and 1", loads, enrols)
	}
	if h := e.host(t, "h1"); h.Fingerprint != k.Fingerprint() || h.LastVerifiedAt == nil || h.EnrolledFrom != "192.0.2.7" {
		t.Fatalf("host = %+v", h)
	}
}

func TestFailedChecks(t *testing.T) {
	for _, mode := range []hostidentity.Mode{hostidentity.ModeObserve, hostidentity.ModeEnforce} {
		cases := map[string]struct {
			change func(t *testing.T, e *env, r *hostidentity.Request)
			reason string
		}{
			"tampered body": {func(_ *testing.T, _ *env, r *hostidentity.Request) { r.Body = []byte("Payload") }, wire.ReasonBadSignature},
			"other path":    {func(_ *testing.T, _ *env, r *hostidentity.Request) { r.Path = "/v1/metrics" }, wire.ReasonBadSignature},
			"other method":  {func(_ *testing.T, _ *env, r *hostidentity.Request) { r.Method = "PUT" }, wire.ReasonBadSignature},
			"other license": {func(_ *testing.T, _ *env, r *hostidentity.Request) { r.LicenseKey = "lk2" }, wire.ReasonBadSignature},
			"clock behind": {func(t *testing.T, e *env, r *hostidentity.Request) {
				*r = e.signed(t, newKey(t, "h1"), e.clk.Now().Add(-5*time.Minute-time.Second))
			}, wire.ReasonClockSkew},
			"clock ahead": {func(t *testing.T, e *env, r *hostidentity.Request) {
				*r = e.signed(t, newKey(t, "h1"), e.clk.Now().Add(5*time.Minute+time.Second))
			}, wire.ReasonClockSkew},
			"garbage": {func(_ *testing.T, _ *env, r *hostidentity.Request) { r.Header.Set(wire.Header, "v1.x") }, wire.ReasonMalformed},
			"two headers": {func(_ *testing.T, _ *env, r *hostidentity.Request) {
				r.Header.Add(wire.Header, r.Header.Get(wire.Header))
			}, wire.ReasonMalformed},
			"forged host id": {func(t *testing.T, e *env, r *hostidentity.Request) {
				*r = e.signed(t, newKey(t, "h1"), e.clk.Now()) // a thief's own key for a bound host
			}, wire.ReasonKeyMismatch},
		}
		for name, c := range cases {
			t.Run(string(mode)+"/"+name, func(t *testing.T) {
				e := newEnv(mode)
				k := newKey(t, "h1")
				verify(t, e.v, e.signed(t, k, e.clk.Now()))
				r := e.signed(t, k, e.clk.Now())
				c.change(t, e, &r)
				res := verify(t, e.v, r)
				if res.Reason != c.reason {
					t.Fatalf("reason = %q, want %q", res.Reason, c.reason)
				}
				if _, ok := res.Verified(); ok {
					t.Fatal("counted as verified")
				}
				if res.Refuse() != (mode == hostidentity.ModeEnforce) {
					t.Fatalf("refuse = %v in mode %s", res.Refuse(), mode)
				}
				if h := e.host(t, "h1"); h.Fingerprint != k.Fingerprint() {
					t.Fatal("binding changed")
				} else if c.reason != wire.ReasonMalformed && (len(h.Failures) != 1 || h.Failures[0].Reason != c.reason) {
					t.Fatalf("failures = %+v", h.Failures)
				}
			})
		}
	}
}

func TestOffChecksNothing(t *testing.T) {
	e := newEnv(hostidentity.ModeOff)
	res := verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now()))
	if _, ok := res.Verified(); ok || res.Refuse() {
		t.Fatalf("result = %+v", res)
	}
	if _, enrols := e.st.Calls(); enrols != 0 {
		t.Fatal("enrolled in mode off")
	}
}

func TestReplay(t *testing.T) {
	e := newEnv(hostidentity.ModeEnforce)
	k := newKey(t, "h1")
	// Signed at the far end of the window: acceptable for twice the skew.
	r := e.signed(t, k, e.clk.Now().Add(5*time.Minute))
	if _, ok := verify(t, e.v, r).Verified(); !ok {
		t.Fatal("first request refused")
	}
	for range 100 {
		if res := verify(t, e.v, r); res.Reason != wire.ReasonReplay {
			t.Fatalf("replay at %v: reason = %q", e.clk.Now(), res.Reason)
		}
		e.clk.add(6 * time.Second)
		verify(t, e.v, e.signed(t, k, e.clk.Now())) // other traffic must not push it out
	}
	e.clk.add(time.Second)
	if res := verify(t, e.v, r); res.Reason != wire.ReasonClockSkew {
		t.Fatalf("after the window: reason = %q", res.Reason)
	}

	// The documented limit: another replica has not seen the request and accepts it once, inside the window only.
	r = e.signed(t, k, e.clk.Now())
	verify(t, e.v, r)
	other := e.replica()
	if _, ok := verify(t, other, r).Verified(); !ok {
		t.Fatal("another replica is documented to accept it once")
	}
	if res := verify(t, other, r); res.Reason != wire.ReasonReplay {
		t.Fatalf("second time on that replica: %q", res.Reason)
	}
	e.clk.add(5*time.Minute + time.Second)
	if res := verify(t, e.replica(), r); res.Reason != wire.ReasonClockSkew {
		t.Fatalf("on a third replica after the window: %q", res.Reason)
	}
}

func TestEnrolmentRace(t *testing.T) {
	e := newEnv(hostidentity.ModeEnforce)
	replicas := []*hostidentity.Verifier{e.v, e.replica(), e.replica(), e.replica()}
	keys := make([]*wire.Key, 16)
	for i := range keys {
		keys[i] = newKey(t, "h1")
	}
	results := make([]hostidentity.Result, len(keys))
	var wg sync.WaitGroup
	for i, k := range keys {
		r := e.signed(t, k, e.clk.Now())
		wg.Go(func() { results[i], _ = replicas[i%len(replicas)].Verify(context.Background(), r) })
	}
	wg.Wait()
	winner := ""
	for i, res := range results {
		if _, ok := res.Verified(); ok {
			if winner != "" {
				t.Fatal("two keys won")
			}
			winner = keys[i].Fingerprint()
		} else if res.Reason != wire.ReasonKeyMismatch {
			t.Fatalf("loser's reason = %q", res.Reason)
		}
	}
	for _, v := range replicas {
		if err := v.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	h := e.host(t, "h1")
	if winner == "" || h.Fingerprint != winner || len(h.Candidates) != len(keys)-1 {
		t.Fatalf("bound %s, winner %s, %d other keys", h.Fingerprint, winner, len(h.Candidates))
	}
}

func TestReplacementApprovedOnAnotherReplica(t *testing.T) {
	ctx := context.Background()
	e := newEnv(hostidentity.ModeEnforce)
	old, fresh := newKey(t, "h1"), newKey(t, "h1")
	verify(t, e.v, e.signed(t, old, e.clk.Now()))
	if res := verify(t, e.v, e.signed(t, fresh, e.clk.Now())); res.Reason != wire.ReasonKeyMismatch {
		t.Fatalf("reason = %q", res.Reason)
	}
	e.host(t, "h1") // flush
	if err := e.st.Approve(ctx, "", "h1", fresh.Fingerprint(), hostidentity.Actor{}, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	// Well inside the cache time: the mismatch itself makes the replica look again.
	e.clk.add(6 * time.Second)
	if _, ok := verify(t, e.v, e.signed(t, fresh, e.clk.Now())).Verified(); !ok {
		t.Fatal("approved key refused")
	}
	if res := verify(t, e.v, e.signed(t, old, e.clk.Now())); res.Reason != wire.ReasonKeyMismatch {
		t.Fatalf("replaced key: %q", res.Reason)
	}

	if err := e.st.Revoke(ctx, "", "h1", fresh.Fingerprint(), hostidentity.Actor{}, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.clk.add(31 * time.Second)
	if res := verify(t, e.v, e.signed(t, fresh, e.clk.Now())); res.Reason != wire.ReasonRevoked {
		t.Fatalf("revoked key: %q", res.Reason)
	}
	if res := verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now())); res.Reason != wire.ReasonKeyMismatch {
		t.Fatalf("a revoked host must stay bound: %q", res.Reason)
	}
	if err := e.st.Forget(ctx, "", "h1", hostidentity.Actor{}, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.clk.add(31 * time.Second)
	if _, ok := verify(t, e.v, e.signed(t, old, e.clk.Now())).Verified(); !ok {
		t.Fatal("a forgotten host must enrol again")
	}
}

func TestWrongKeyCannotFloodTheStore(t *testing.T) {
	e := newEnv(hostidentity.ModeEnforce)
	verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now()))
	e.clk.add(6 * time.Second)
	thief := newKey(t, "h1")
	for range 200 {
		verify(t, e.v, e.signed(t, thief, e.clk.Now()))
	}
	if loads, enrols := e.st.Calls(); loads > 2 || enrols != 1 {
		t.Fatalf("%d loads, %d enrolments", loads, enrols)
	}
}

func TestHostData(t *testing.T) {
	ctx := context.Background()
	hosts := []string{"h1", "unknown"}
	for _, c := range []struct {
		mode    hostidentity.Mode
		refused bool
		counted bool
	}{{hostidentity.ModeOff, false, false}, {hostidentity.ModeObserve, false, true}, {hostidentity.ModeEnforce, true, true}} {
		e := newEnv(hostidentity.ModeEnforce)
		verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now()))
		e.st.Mode(c.mode)
		e.clk.add(31 * time.Second)
		refused, err := e.v.HostData(ctx, tenantA, hosts, "192.0.2.9:1")
		if err != nil || refused["h1"] != c.refused || refused["unknown"] {
			t.Fatalf("%s: refused = %v, err = %v", c.mode, refused, err)
		}
		h := e.host(t, "h1")
		if got := len(h.Failures) == 1 && h.Failures[0].Reason == wire.ReasonUnsigned; got != c.counted {
			t.Fatalf("%s: failures = %+v", c.mode, h.Failures)
		}
	}

	// Invented host ids cost one load, not one each.
	e := newEnv(hostidentity.ModeEnforce)
	for range 1000 {
		if _, err := e.v.HostData(ctx, tenantA, []string{newKey(t, "x").Fingerprint()}, ""); err != nil {
			t.Fatal(err)
		}
	}
	if loads, _ := e.st.Calls(); loads != 1 {
		t.Fatalf("%d loads", loads)
	}
}

func TestStoreDown(t *testing.T) {
	ctx := context.Background()
	down := errors.New("connection refused")
	k := newKey(t, "h1")

	t.Run("nothing cached", func(t *testing.T) {
		e := newEnv(hostidentity.ModeObserve)
		e.st.Fail(down)
		if _, err := e.v.Verify(ctx, e.signed(t, k, e.clk.Now())); !errors.Is(err, hostidentity.ErrUnavailable) {
			t.Fatalf("signed: %v", err)
		}
		if _, err := e.v.HostData(ctx, tenantA, []string{"h1"}, ""); !errors.Is(err, hostidentity.ErrUnavailable) {
			t.Fatalf("unsigned host data: %v", err)
		}
		if _, err := e.v.Verify(ctx, hostidentity.Request{TenantID: tenantA}); err != nil {
			t.Fatalf("unsigned request needs no store: %v", err)
		}
	})
	t.Run("cached", func(t *testing.T) {
		e := newEnv(hostidentity.ModeEnforce)
		verify(t, e.v, e.signed(t, k, e.clk.Now()))
		e.st.Fail(down)
		for range 14 {
			e.clk.add(time.Minute)
			if _, ok := verify(t, e.v, e.signed(t, k, e.clk.Now())).Verified(); !ok {
				t.Fatal("known host refused while the store is down")
			}
			if refused, err := e.v.HostData(ctx, tenantA, []string{"h1"}, ""); err != nil || !refused["h1"] {
				t.Fatalf("enforcement lost while the store is down: %v, %v", refused, err)
			}
		}
		if _, err := e.v.Verify(ctx, e.signed(t, newKey(t, "h2"), e.clk.Now())); !errors.Is(err, hostidentity.ErrUnavailable) {
			t.Fatalf("new host in enforce: %v", err)
		}
		e.clk.add(2 * time.Minute)
		if _, err := e.v.Verify(ctx, e.signed(t, k, e.clk.Now())); !errors.Is(err, hostidentity.ErrUnavailable) {
			t.Fatalf("after MaxStale: %v", err)
		}
	})
	t.Run("new host in observe", func(t *testing.T) {
		e := newEnv(hostidentity.ModeObserve)
		verify(t, e.v, e.signed(t, k, e.clk.Now()))
		e.st.Fail(down)
		res := verify(t, e.v, e.signed(t, newKey(t, "h2"), e.clk.Now()))
		if _, ok := res.Verified(); ok || res.Refuse() || res.Reason != wire.ReasonUnavailable {
			t.Fatalf("result = %+v", res)
		}
	})
	t.Run("observations survive", func(t *testing.T) {
		e := newEnv(hostidentity.ModeObserve)
		verify(t, e.v, e.signed(t, k, e.clk.Now()))
		verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now()))
		e.st.Fail(down)
		if err := e.v.Flush(ctx); err == nil {
			t.Fatal("flush succeeded")
		}
		verify(t, e.v, e.signed(t, newKey(t, "h1"), e.clk.Now()))
		e.st.Fail(nil)
		if h := e.host(t, "h1"); len(h.Candidates) != 2 || h.Failures[0].Requests != 2 {
			t.Fatalf("host = %+v", h)
		}
	})
}

func TestHostLimit(t *testing.T) {
	e := newEnv(hostidentity.ModeEnforce)
	v := hostidentity.NewVerifier(e.st, hostidentity.Options{Now: e.clk.Now, MaxHosts: 1})
	k := newKey(t, "h1")
	verify(t, v, e.signed(t, k, e.clk.Now()))
	if res := verify(t, v, e.signed(t, newKey(t, "h2"), e.clk.Now())); res.Reason != wire.ReasonHostLimit {
		t.Fatalf("reason = %q", res.Reason)
	}
	if _, ok := verify(t, v, e.signed(t, k, e.clk.Now())).Verified(); !ok {
		t.Fatal("known host refused at the limit")
	}
}

func TestVerifiedHostContext(t *testing.T) {
	if _, ok := hostidentity.VerifiedHost(context.Background()); ok {
		t.Fatal("verified by default")
	}
	if h, ok := hostidentity.VerifiedHost(hostidentity.WithVerifiedHost(context.Background(), "h1")); !ok || h != "h1" {
		t.Fatalf("VerifiedHost = %q, %v", h, ok)
	}
}
