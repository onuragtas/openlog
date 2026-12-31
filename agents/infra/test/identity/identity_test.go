// Package identity runs the real infra agent (collection, disk buffer, exporter, sync) against the real ingest
// handlers and host identity verifier over HTTP. Only Kafka and PostgreSQL are replaced.
//
//	cd agents/infra/test/identity && go test ./...
package identity

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/agents/infra/internal/agent"
	agentconfig "github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/internal/exporter"
	"github.com/onuragtas/openlog/agents/infra/internal/update"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/fleet"
	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	"github.com/onuragtas/openlog/internal/ingest"
	"github.com/onuragtas/openlog/internal/queue"
	"github.com/onuragtas/openlog/internal/tenant"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

const (
	license   = "license-a"
	machineID = "0123456789abcdef0123456789abcdef"
)

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

// backend is ingest with its OTLP and sync endpoints, behind a proxy that serves it below /telemetry and removes the
// compression of request bodies, as gateways do.
type backend struct {
	ids   *identitytest.MemStore
	v     *hostidentity.Verifier
	url   string
	down  atomic.Bool
	mu    sync.Mutex
	msgs  []queue.Message
	last  *http.Request // the last OTLP request as it arrived
	body  []byte
	codes map[int]int
}

func (b *backend) Produce(_ context.Context, msgs ...queue.Message) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.msgs = append(b.msgs, msgs...)
	return nil
}

func newBackend(t *testing.T, mode hostidentity.Mode) *backend {
	t.Helper()
	b := &backend{ids: identitytest.NewMemStore(mode), codes: map[int]int{}}
	res, err := tenant.ParseStatic(license + "=tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	b.v = hostidentity.NewVerifier(b.ids, hostidentity.Options{TTL: time.Millisecond})
	svc := ingest.New(config.Ingest{MaxBodyBytes: 10 << 20, ProduceTimeout: time.Second}, "openlog", res, b, quiet(), nil)
	svc.SetHostIdentity(b.v)
	svc.SetHTTPRoutes(fleet.NewSyncService(res, nil, nil, nil, fleet.SyncOptions{Identity: b.v}).Register)
	handler := svc.HTTPHandler()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b.down.Load() {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		b.mu.Lock()
		if strings.HasPrefix(r.URL.Path, "/v1/metrics") {
			b.last, b.body = r.Clone(context.Background()), body
		}
		b.codes[rec.Code]++
		b.mu.Unlock()
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
	}))
	t.Cleanup(origin.Close)
	target, _ := url.Parse(origin.URL)
	proxy := httptest.NewServer(&httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		p.Out.URL.Path = strings.TrimPrefix(p.In.URL.Path, "/telemetry")
		if p.In.Header.Get("Content-Encoding") != "gzip" {
			return
		}
		zr, err := gzip.NewReader(p.In.Body)
		if err != nil {
			t.Error(err)
			return
		}
		plain, _ := io.ReadAll(zr)
		p.Out.Body, p.Out.ContentLength = io.NopCloser(bytes.NewReader(plain)), int64(len(plain))
		p.Out.Header.Del("Content-Encoding")
	}})
	t.Cleanup(proxy.Close)
	b.url = proxy.URL + "/telemetry"
	return b
}

func (b *backend) produced() []queue.Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]queue.Message(nil), b.msgs...)
}

func (b *backend) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.msgs = nil
}

// host is a machine: a root file system and the agent's state on it.
type host struct{ root, state, buffer string }

func newHost(t *testing.T) host {
	t.Helper()
	h := host{root: t.TempDir(), state: filepath.Join(t.TempDir(), "state"), buffer: filepath.Join(t.TempDir(), "buffer")}
	h.write(t, "etc/machine-id", machineID)
	h.write(t, "etc/hostname", "web-1")
	h.write(t, "proc/uptime", "1000.00 900.00")
	h.write(t, "proc/loadavg", "0.10 0.20 0.30 1/100 1234")
	return h
}

func (h host) write(t *testing.T, name, content string) {
	t.Helper()
	p := filepath.Join(h.root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (h host) agent(t *testing.T, b *backend, change func(*agentconfig.Config)) *agent.Agent {
	t.Helper()
	cfg := agentconfig.Default()
	cfg.Host.RootPath, cfg.Host.CloudMetadata = h.root, "off"
	cfg.Endpoint, cfg.LicenseKey, cfg.StateDir, cfg.Buffer.Dir = b.url, license, h.state, h.buffer
	cfg.Interval = agentconfig.Duration(time.Second)
	cfg.Integrations.Enabled, cfg.Containers.Enabled = false, false
	if change != nil {
		change(cfg)
	}
	a, err := agent.New(cfg, "test", quiet(), true)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// run runs an agent until done reports true.
func run(t *testing.T, a *agent.Agent, what string, done func() bool) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	exited := make(chan error, 1)
	go func() { exited <- a.Run(ctx) }()
	deadline := time.Now().Add(30 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	if err := <-exited; err != nil {
		t.Fatal(err)
	}
}

func sync1(a *agent.Agent, b *backend) error {
	s := &update.Syncer{Endpoint: b.url, LicenseKey: license, Identity: a.Identity(),
		Request: func() update.SyncRequest { return update.SyncRequest{HostID: a.HostID()} }}
	_, err := s.Once(context.Background())
	return err
}

func (b *backend) host(t *testing.T) hostidentity.Host {
	t.Helper()
	if err := b.v.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	h, err := b.ids.Host(context.Background(), "", machineID)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestAgentIsVerifiedEndToEnd(t *testing.T) {
	b, h := newBackend(t, hostidentity.ModeEnforce), newHost(t)
	a := h.agent(t, b, nil)
	run(t, a, "metrics and inventory", func() bool { return len(b.produced()) >= 3 })
	signals := map[string]bool{}
	for _, m := range b.produced() {
		signals[m.Topic] = true
		if m.VerifiedHost != machineID {
			t.Fatalf("message on %s is not marked as verified", m.Topic)
		}
	}
	if !signals["openlog.otlp.metrics.v1"] || !signals["openlog.otlp.logs.v1"] {
		t.Fatalf("signals = %v", signals)
	}
	if err := sync1(a, b); err != nil {
		t.Fatalf("signed sync: %v", err)
	}
	if got := b.host(t); got.Fingerprint != a.Identity().Fingerprint() || len(got.Candidates)+len(got.Failures) != 0 {
		t.Fatalf("host = %+v", got)
	}

	// A restart (and therefore an update, which keeps state_dir) uses the same key.
	again := h.agent(t, b, nil)
	if again.Identity().Fingerprint() != a.Identity().Fingerprint() {
		t.Fatal("restart changed the key")
	}

	// Somebody recorded a request and sends it again.
	b.mu.Lock()
	captured, body := b.last, b.body
	b.mu.Unlock()
	send := func(change func(*http.Request)) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, b.url+"/v1/metrics", bytes.NewReader(body))
		req.Header = captured.Header.Clone()
		if change != nil {
			change(req)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	if resp := send(nil); resp.StatusCode != http.StatusForbidden || resp.Header.Get(wire.RefusedHeader) != wire.ReasonReplay {
		t.Fatalf("replay: %d %q", resp.StatusCode, resp.Header.Get(wire.RefusedHeader))
	}
	// Without the signature it is an unsigned request about a bound host.
	if resp := send(func(r *http.Request) { r.Header.Del(wire.Header) }); resp.StatusCode != http.StatusForbidden || resp.Header.Get(wire.RefusedHeader) != wire.ReasonUnsigned {
		t.Fatalf("stripped signature: %d %q", resp.StatusCode, resp.Header.Get(wire.RefusedHeader))
	}
}

func TestBufferedPayloadsAreSignedWhenSent(t *testing.T) {
	b, h := newBackend(t, hostidentity.ModeEnforce), newHost(t)
	// Collect into the disk buffer while the backend is away.
	b.down.Store(true)
	files := func() int {
		n := 0
		_ = filepath.WalkDir(h.buffer, func(_ string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n++
			}
			return nil
		})
		return n
	}
	run(t, h.agent(t, b, func(c *agentconfig.Config) { c.Export.Timeout = agentconfig.Duration(time.Second) }), "a full buffer", func() bool { return files() >= 2 })
	if len(b.produced()) != 0 {
		t.Fatal("the backend was supposed to be down")
	}
	// The files hold no signature: nothing in them can expire or be replayed.
	_ = filepath.WalkDir(h.buffer, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if raw, _ := os.ReadFile(p); bytes.Contains(raw, []byte(wire.Header)) {
				t.Errorf("%s contains a signature", p)
			}
		}
		return nil
	})
	b.down.Store(false)
	// The accepted window is five minutes; the payload's own time does not matter.
	buffered := files()
	run(t, h.agent(t, b, nil), "the buffer to drain", func() bool { return len(b.produced()) >= buffered })
	if got := b.host(t); len(got.Failures) != 0 {
		t.Fatalf("failures = %+v", got.Failures)
	}
}

func TestReinstalledHostWaitsForApproval(t *testing.T) {
	ctx := context.Background()
	b, h := newBackend(t, hostidentity.ModeEnforce), newHost(t)
	first := h.agent(t, b, nil)
	run(t, first, "the first agent", func() bool { return len(b.produced()) >= 1 })
	b.reset()

	// Same machine id, empty state directory: a reinstallation, or a clone made before the first start.
	h2 := host{root: h.root, state: filepath.Join(t.TempDir(), "state"), buffer: filepath.Join(t.TempDir(), "buffer")}
	second := h2.agent(t, b, nil)
	run(t, second, "a refusal", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.codes[http.StatusForbidden] >= 1
	})
	if len(b.produced()) != 0 {
		t.Fatal("data of an unapproved key was accepted")
	}
	if err := sync1(second, b); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("sync with an unapproved key: %v", err)
	}
	got := b.host(t)
	if got.Fingerprint != first.Identity().Fingerprint() || len(got.Candidates) != 1 || got.Candidates[0].Fingerprint != second.Identity().Fingerprint() {
		t.Fatalf("host = %+v", got)
	}

	// Nothing was lost: the agent kept its data and delivers it after the approval.
	if err := b.ids.Approve(ctx, "", machineID, second.Identity().Fingerprint(), hostidentity.Actor{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	third := h2.agent(t, b, nil)
	run(t, third, "buffered data", func() bool { return len(b.produced()) >= 1 })
	if err := sync1(third, b); err != nil {
		t.Fatal(err)
	}
	if err := sync1(first, b); err == nil {
		t.Fatal("the replaced key is still accepted")
	}
}

func TestClockSkewKeepsTheData(t *testing.T) {
	b := newBackend(t, hostidentity.ModeEnforce)
	key, err := wire.NewKey(machineID)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := proto.Marshal(&colmetrics.ExportMetricsServiceRequest{})
	for _, off := range []time.Duration{-time.Hour, time.Hour} {
		e := exporter.New(b.url, license, "test", 5*time.Second)
		e.Identity, e.Now = key, func() time.Time { return time.Now().Add(off) }
		err := e.Send(context.Background(), exporter.SignalMetrics, payload)
		var xe *exporter.Error
		if !errors.As(err, &xe) || xe.IdentityRefused != wire.ReasonClockSkew || !exporter.IsRetryable(err) || xe.RetryAfter <= 0 {
			t.Fatalf("clock off by %v: %v", off, err)
		}
	}
	e := exporter.New(b.url, license, "test", 5*time.Second)
	e.Identity = key
	if err := e.Send(context.Background(), exporter.SignalMetrics, payload); err != nil {
		t.Fatalf("after the clock was corrected: %v", err)
	}
}

func TestAgentsWithoutAKey(t *testing.T) {
	off := func(c *agentconfig.Config) { c.Host.Identity = "off" } // sends what agents before this feature send
	b, h := newBackend(t, hostidentity.ModeEnforce), newHost(t)
	old := h.agent(t, b, off)
	if old.Identity() != nil {
		t.Fatal("host.identity: off still has a key")
	}
	run(t, old, "an old agent on a host without a key", func() bool { return len(b.produced()) >= 1 })
	if m := b.produced()[0]; m.VerifiedHost != "" {
		t.Fatal("unsigned data marked as verified")
	}

	// Once the host is bound, going back to an unsigned agent is indistinguishable from a forgery.
	run(t, h.agent(t, b, nil), "enrolment", func() bool { ps := b.produced(); return ps[len(ps)-1].VerifiedHost != "" })
	b.reset()
	run(t, h.agent(t, b, off), "a refusal", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.codes[http.StatusForbidden] >= 1
	})
	if len(b.produced()) != 0 {
		t.Fatal("unsigned host data of a bound host accepted")
	}

	// In observe the same agent works and is reported.
	b.ids.Mode(hostidentity.ModeObserve)
	run(t, h.agent(t, b, off), "observe", func() bool { return len(b.produced()) >= 1 })
	if got := b.host(t); len(got.Failures) != 1 || got.Failures[0].Reason != wire.ReasonUnsigned {
		t.Fatalf("failures = %+v", got.Failures)
	}
}
