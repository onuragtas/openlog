package ingest

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"go.opentelemetry.io/collector/pdata/pprofile/pprofileotlp"
	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/hostidentity/identitytest"
	"github.com/onuragtas/openlog/internal/queue"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

type identityEnv struct {
	*fakeProducer
	svc   *Service
	store *identitytest.MemStore
	key   *wire.Key // bound to host-1
}

func newIdentityEnv(t *testing.T, mode hostidentity.Mode) *identityEnv {
	t.Helper()
	e := &identityEnv{fakeProducer: &fakeProducer{}, store: identitytest.NewMemStore(mode)}
	e.svc = newTestService(t, e, 1<<20)
	e.svc.SetHostIdentity(hostidentity.NewVerifier(e.store, hostidentity.Options{}))
	e.key = testKey(t, "host-1")
	if rec := e.post(t, "/v1/metrics", hostMetrics("host-1"), e.key); rec.Code != http.StatusOK {
		t.Fatalf("enrolment: %d %s", rec.Code, rec.Body)
	}
	e.msgs = nil
	return e
}

func testKey(t *testing.T, host string) *wire.Key {
	t.Helper()
	k, err := wire.NewKey(host)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func gz(b []byte) *bytes.Buffer {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(b)
	_ = zw.Close()
	return &buf
}

func sign(t *testing.T, r *http.Request, k *wire.Key, body []byte) {
	t.Helper()
	h, err := k.Sign(wire.Request{Method: r.Method, Path: r.URL.Path, LicenseKey: "goodkey", BodySHA256: wire.BodyDigest(body)}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set(wire.Header, h)
}

func (e *identityEnv) post(t *testing.T, path string, msg proto.Message, k *wire.Key) *httptest.ResponseRecorder {
	t.Helper()
	b, err := proto.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, path, gz(b))
	r.Header.Set("Content-Type", ctProtobuf)
	r.Header.Set("Content-Encoding", "gzip")
	r.Header.Set("openlog-license-key", "goodkey")
	if k != nil {
		sign(t, r, k, b)
	}
	return e.do(r)
}

func (e *identityEnv) do(r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.svc.HTTPHandler().ServeHTTP(rec, r)
	return rec
}

func res(kv ...string) *resourcepb.Resource {
	r := &resourcepb.Resource{}
	for i := 0; i < len(kv); i += 2 {
		r.Attributes = append(r.Attributes, strAttr(kv[i], kv[i+1]))
	}
	return r
}

func strAttr(k, v string) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: k, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: v}}}
}

func rm(r *resourcepb.Resource, names ...string) *metricspb.ResourceMetrics {
	sm := &metricspb.ScopeMetrics{}
	for _, n := range names {
		sm.Metrics = append(sm.Metrics, &metricspb.Metric{Name: n, Data: &metricspb.Metric_Gauge{Gauge: &metricspb.Gauge{
			DataPoints: []*metricspb.NumberDataPoint{{TimeUnixNano: 1}}}}})
	}
	return &metricspb.ResourceMetrics{Resource: r, ScopeMetrics: []*metricspb.ScopeMetrics{sm}}
}

func metricsOf(rms ...*metricspb.ResourceMetrics) *colmetrics.ExportMetricsServiceRequest {
	return &colmetrics.ExportMetricsServiceRequest{ResourceMetrics: rms}
}

func hostMetrics(host string) *colmetrics.ExportMetricsServiceRequest {
	return metricsOf(rm(res("host.id", host, "openlog.entity.type", "host"), "system.uptime"))
}

func logsOf(r *resourcepb.Resource, recs ...*logspb.LogRecord) *collogs.ExportLogsServiceRequest {
	return &collogs.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{Resource: r, ScopeLogs: []*logspb.ScopeLogs{{LogRecords: recs}}}}}
}

func spansOf(r *resourcepb.Resource) *coltrace.ExportTraceServiceRequest {
	return &coltrace.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{Resource: r, ScopeSpans: []*tracepb.ScopeSpans{{
		Spans: []*tracepb.Span{{TraceId: bytes.Repeat([]byte{1}, 16), SpanId: bytes.Repeat([]byte{2}, 8), Name: "GET /"}}}}}}}
}

func TestSignedHostIsVerifiedDownstream(t *testing.T) {
	for _, mode := range []hostidentity.Mode{hostidentity.ModeObserve, hostidentity.ModeEnforce} {
		e := newIdentityEnv(t, mode)
		if rec := e.post(t, "/v1/metrics", hostMetrics("host-1"), e.key); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", mode, rec.Code, rec.Body)
		}
		if len(e.msgs) != 1 || e.msgs[0].VerifiedHost != "host-1" {
			t.Fatalf("%s: messages = %+v", mode, e.msgs)
		}
		e.msgs = nil
		// Unsigned application data passes and is not marked.
		if rec := e.post(t, "/v1/traces", spansOf(res("host.id", "host-1", "service.name", "shop")), nil); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d", mode, rec.Code)
		}
		if len(e.msgs) != 1 || e.msgs[0].VerifiedHost != "" {
			t.Fatalf("%s: messages = %+v", mode, e.msgs)
		}
	}
}

// The matrix of docs/contracts/host-identity.md §5: what an unsigned sender may say about a bound host.
func TestUnsignedDataOfABoundHost(t *testing.T) {
	inventory := &logspb.LogRecord{EventName: "openlog.inventory.item"}
	inventoryAttr := &logspb.LogRecord{Attributes: []*commonpb.KeyValue{strAttr("event.name", "openlog.inventory.snapshot")}}
	line := &logspb.LogRecord{Body: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: "hello"}}}
	app := res("host.id", "host-1", "service.name", "shop")
	cases := []struct {
		name     string
		path     string
		msg      proto.Message
		rejected int64 // -1: the whole request
	}{
		{"forged host metrics", "/v1/metrics", hostMetrics("host-1"), -1},
		{"forged host metrics posing as an application", "/v1/metrics", metricsOf(rm(app, "system.cpu.utilization")), -1},
		{"host.id twice, the bound one last", "/v1/metrics", metricsOf(rm(res("host.id", "x", "host.id", "host-1"), "system.uptime")), -1},
		{"host entity spans", "/v1/traces", spansOf(res("host.id", "host-1", "service.name", "shop", "openlog.entity.type", "host")), -1},
		{"forged inventory", "/v1/logs", logsOf(app, inventory, inventoryAttr), -1},
		{"host logs without a service", "/v1/logs", logsOf(res("host.id", "host-1"), line), -1},

		{"application metrics", "/v1/metrics", metricsOf(rm(app, "http.server.request.duration", "process.runtime.gc")), 0},
		{"application logs", "/v1/logs", logsOf(app, line), 0},
		{"spans", "/v1/traces", spansOf(app), 0},
		{"spans without a service", "/v1/traces", spansOf(res("host.id", "host-1")), 0},
		{"host metrics of an unbound host", "/v1/metrics", hostMetrics("host-2"), 0}, // agents before this feature
		{"host metrics without host.id", "/v1/metrics", metricsOf(rm(res("k8s.cluster.uid", "c"), "k8s.pod.phase")), 0},

		{"mixed metrics", "/v1/metrics", metricsOf(rm(app, "http.server.request.duration", "system.cpu.utilization"),
			rm(res("host.id", "host-1"), "redis.up"), rm(res("host.id", "host-2"), "system.uptime")), 2},
		{"mixed logs", "/v1/logs", logsOf(app, line, inventory), 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			observe := newIdentityEnv(t, hostidentity.ModeObserve)
			want, _ := proto.Marshal(c.msg)
			if rec := observe.post(t, c.path, c.msg, nil); rec.Code != http.StatusOK || len(observe.msgs) != 1 || !bytes.Equal(observe.msgs[0].Value, want) {
				t.Fatalf("observe must pass it unchanged: %d %s", rec.Code, rec.Body)
			}
			if observe.msgs[0].VerifiedHost != "" {
				t.Fatal("marked as verified")
			}

			e := newIdentityEnv(t, hostidentity.ModeEnforce)
			rec := e.post(t, c.path, c.msg, nil)
			if c.rejected < 0 {
				if rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonUnsigned || len(e.msgs) != 0 {
					t.Fatalf("enforce: %d %q, %d messages", rec.Code, rec.Header().Get(wire.RefusedHeader), len(e.msgs))
				}
				return
			}
			if rec.Code != http.StatusOK || len(e.msgs) != 1 {
				t.Fatalf("enforce: %d %s, %d messages", rec.Code, rec.Body, len(e.msgs))
			}
			if c.rejected == 0 {
				if !bytes.Equal(e.msgs[0].Value, want) {
					t.Fatal("payload changed")
				}
				return
			}
			if got := rejectedItems(t, c.path, rec.Body.Bytes()); got != c.rejected {
				t.Fatalf("rejected = %d, want %d", got, c.rejected)
			}
			left := newRequest(signalOf(c.path))
			if err := proto.Unmarshal(e.msgs[0].Value, left); err != nil {
				t.Fatal(err)
			}
			if claims := hostDataClaims(left); slices.Contains(claims, "host-1") {
				t.Fatal("host data of the bound host is left")
			}
		})
	}
}

func signalOf(path string) queue.Signal {
	switch path {
	case "/v1/metrics":
		return "metrics"
	case "/v1/logs":
		return "logs"
	}
	return "traces"
}

func rejectedItems(t *testing.T, path string, b []byte) int64 {
	t.Helper()
	if path == "/v1/metrics" {
		var r colmetrics.ExportMetricsServiceResponse
		if err := proto.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		return r.GetPartialSuccess().GetRejectedDataPoints()
	}
	var r collogs.ExportLogsServiceResponse
	if err := proto.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r.GetPartialSuccess().GetRejectedLogRecords()
}

func TestSignedPayloadNamingAnotherHost(t *testing.T) {
	msg := metricsOf(rm(res("host.id", "host-1"), "system.uptime"), rm(res("host.id", "victim", "service.name", "x"), "up"))
	e := newIdentityEnv(t, hostidentity.ModeEnforce)
	if rec := e.post(t, "/v1/metrics", msg, e.key); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonPayloadMismatch || len(e.msgs) != 0 {
		t.Fatalf("enforce: %d %v", rec.Code, rec.Header())
	}
	o := newIdentityEnv(t, hostidentity.ModeObserve)
	if rec := o.post(t, "/v1/metrics", msg, o.key); rec.Code != http.StatusOK || len(o.msgs) != 1 || o.msgs[0].VerifiedHost != "" {
		t.Fatalf("observe: %d, %+v", rec.Code, o.msgs)
	}
}

func TestIdentityRefusals(t *testing.T) {
	e := newIdentityEnv(t, hostidentity.ModeEnforce)
	raw, _ := proto.Marshal(hostMetrics("host-1"))
	request := func(body *bytes.Buffer, encoding string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/v1/metrics", body)
		r.Header.Set("Content-Type", ctProtobuf)
		r.Header.Set("openlog-license-key", "goodkey")
		if encoding != "" {
			r.Header.Set("Content-Encoding", encoding)
		}
		return r
	}

	// A proxy that removes the compression does not break the signature: it covers the uncompressed body.
	r := request(bytes.NewBuffer(raw), "")
	sign(t, r, e.key, raw)
	signature := r.Header.Get(wire.Header)
	if rec := e.do(r); rec.Code != http.StatusOK {
		t.Fatalf("recompressed body: %d %s", rec.Code, rec.Body)
	}
	// The same request again.
	r = request(gz(raw), "gzip")
	r.Header.Set(wire.Header, signature)
	if rec := e.do(r); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonReplay {
		t.Fatalf("replay: %d %v", rec.Code, rec.Header())
	}
	// Another body under a valid signature.
	tampered, _ := proto.Marshal(metricsOf(rm(res("host.id", "host-1", "openlog.entity.type", "host"), "system.uptimf")))
	r = request(gz(tampered), "gzip")
	sign(t, r, e.key, raw)
	if rec := e.do(r); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonBadSignature {
		t.Fatalf("tampered: %d %v", rec.Code, rec.Header())
	}
	// A thief with the license key and a key of their own.
	r = request(gz(raw), "gzip")
	sign(t, r, testKey(t, "host-1"), raw)
	if rec := e.do(r); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonKeyMismatch || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("other key: %d %v", rec.Code, rec.Header())
	}
	if len(e.msgs) != 1 {
		t.Fatalf("%d messages produced, want 1", len(e.msgs))
	}
}

func TestIdentityJSONAndStoreDown(t *testing.T) {
	e := newIdentityEnv(t, hostidentity.ModeEnforce)
	b, _ := protojson.Marshal(hostMetrics("host-1"))
	r := httptest.NewRequest(http.MethodPost, "/v1/metrics", bytes.NewReader(b))
	r.Header.Set("Content-Type", ctJSON)
	r.Header.Set("openlog-license-key", "goodkey")
	if rec := e.do(r.Clone(context.Background())); rec.Code != http.StatusForbidden {
		t.Fatalf("unsigned JSON: %d", rec.Code)
	}

	down := &identityEnv{fakeProducer: &fakeProducer{}, store: identitytest.NewMemStore(hostidentity.ModeEnforce)}
	down.svc = newTestService(t, down, 1<<20)
	down.svc.SetHostIdentity(hostidentity.NewVerifier(down.store, hostidentity.Options{}))
	down.store.Fail(io.ErrUnexpectedEOF)
	if rec := down.post(t, "/v1/metrics", hostMetrics("host-1"), nil); rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("host data without a known state: %d", rec.Code)
	}
	if rec := down.post(t, "/v1/traces", spansOf(res("host.id", "host-1", "service.name", "shop")), nil); rec.Code != http.StatusOK {
		t.Fatalf("spans need no identity state: %d", rec.Code)
	}
}

func TestIdentityOverGRPC(t *testing.T) {
	e := newIdentityEnv(t, hostidentity.ModeEnforce)
	lis := bufconn.Listen(1 << 20)
	go func() { _ = e.svc.GRPCServer().Serve(lis) }()
	defer e.svc.GRPCServer().Stop()
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// gRPC is not a way around the check, and a signature header does not help there.
	raw, _ := proto.Marshal(hostMetrics("host-1"))
	h, _ := e.key.Sign(wire.Request{Method: "POST", Path: "/v1/metrics", LicenseKey: "goodkey", BodySHA256: wire.BodyDigest(raw)}, time.Now())
	ctx := metadata.AppendToOutgoingContext(context.Background(), "openlog-license-key", "goodkey", wire.Header, h)
	if _, err := colmetrics.NewMetricsServiceClient(conn).Export(ctx, hostMetrics("host-1")); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("forged host metrics: %v", err)
	}
	if _, err := coltrace.NewTraceServiceClient(conn).Export(ctx, spansOf(res("host.id", "host-1", "service.name", "shop"))); err != nil {
		t.Fatalf("spans: %v", err)
	}
	// The eBPF profiler runs under another account and does not sign.
	if _, err := pprofileotlp.NewGRPCClient(conn).Export(ctx, pprofileotlp.NewExportRequest()); err != nil {
		t.Fatalf("profiles: %v", err)
	}
	if len(e.msgs) != 1 || e.msgs[0].VerifiedHost != "" {
		t.Fatalf("messages = %+v", e.msgs)
	}
}

func securityLogs(host string) *collogs.ExportLogsServiceRequest {
	return &collogs.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{Resource: res("host.id", host, "host.name", "web-1", "service.name", "x"),
		ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{{Attributes: []*commonpb.KeyValue{strAttr("event.name", "openlog.security.status")}}}}}}}}
}

// Security data is evidence or it is nothing: without a proven host it is refused in every mode, for bound and unknown hosts alike.
func TestSecurityEventsNeedAProvenHost(t *testing.T) {
	for mode, want := range map[hostidentity.Mode]struct {
		signed string // reason, "" = accepted
	}{hostidentity.ModeEnforce: {""}, hostidentity.ModeObserve: {""}, hostidentity.ModeOff: {wire.ReasonOff}} {
		t.Run(string(mode), func(t *testing.T) {
			e := newIdentityEnv(t, mode)
			for name, tc := range map[string]struct {
				msg    *collogs.ExportLogsServiceRequest
				key    *wire.Key
				reason string
			}{
				"unsigned":      {securityLogs("host-1"), nil, wire.ReasonUnsigned},
				"unsigned, new": {securityLogs("host-9"), nil, wire.ReasonUnsigned},
				"signed":        {securityLogs("host-1"), e.key, want.signed},
			} {
				e.msgs = nil
				rec := e.post(t, "/v1/logs", tc.msg, tc.key)
				if tc.reason == "" {
					if rec.Code != http.StatusOK || len(e.msgs) != 1 || e.msgs[0].VerifiedHost != "host-1" {
						t.Errorf("%s: %d, %+v", name, rec.Code, e.msgs)
					}
					continue
				}
				if rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != tc.reason || len(e.msgs) != 0 {
					t.Errorf("%s: %d %q, %d messages", name, rec.Code, rec.Header().Get(wire.RefusedHeader), len(e.msgs))
				}
			}
			if mode == hostidentity.ModeOff {
				return
			}
			// Another host's key, and a request that names two hosts.
			if rec := e.post(t, "/v1/logs", securityLogs("host-1"), testKey(t, "host-1")); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonKeyMismatch {
				t.Errorf("another key: %d %q", rec.Code, rec.Header().Get(wire.RefusedHeader))
			}
			two := securityLogs("host-1")
			two.ResourceLogs = append(two.ResourceLogs, securityLogs("host-2").ResourceLogs...)
			if rec := e.post(t, "/v1/logs", two, e.key); rec.Code != http.StatusForbidden || rec.Header().Get(wire.RefusedHeader) != wire.ReasonPayloadMismatch {
				t.Errorf("two hosts: %d %q", rec.Code, rec.Header().Get(wire.RefusedHeader))
			}
		})
	}
}

func TestSecurityEventsAreRemovedAndTheRestIsKept(t *testing.T) {
	e := newIdentityEnv(t, hostidentity.ModeObserve)
	msg := securityLogs("host-1")
	msg.ResourceLogs[0].ScopeLogs[0].LogRecords = append(msg.ResourceLogs[0].ScopeLogs[0].LogRecords, &logspb.LogRecord{SeverityText: "INFO"})
	if rec := e.post(t, "/v1/logs", msg, nil); rec.Code != http.StatusOK || len(e.msgs) != 1 {
		t.Fatalf("%d, %d messages", rec.Code, len(e.msgs))
	}
	var out collogs.ExportLogsServiceRequest
	if err := proto.Unmarshal(e.msgs[0].Value, &out); err != nil {
		t.Fatal(err)
	}
	if n := len(out.ResourceLogs[0].ScopeLogs[0].LogRecords); n != 1 {
		t.Fatalf("%d records left, want 1", n)
	}
}
