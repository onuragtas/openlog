package ingest

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/otlputil"
	"github.com/onuragtas/openlog/internal/queue"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// ReasonHostIdentity is the ErrorInfo reason of data refused because its host identity could not be proven; the HTTP
// header Openlog-Host-Identity-Refused says which check failed.
const ReasonHostIdentity = "host_identity"

const (
	attrEntityType = "openlog.entity.type"
	attrEventName  = "event.name"
)

// SetHostIdentity enables host identity checks (docs/contracts/host-identity.md, D-160). Must be called before Run.
func (s *Service) SetHostIdentity(v *hostidentity.Verifier) { s.identity = v }

// verifyHost checks the signature of an OTLP/HTTP request. When it returns false the response is written.
func (s *Service) verifyHost(w http.ResponseWriter, r *http.Request, sig queue.Signal, isJSON bool, tenantID, licenseKey string, body []byte) (hostidentity.Result, bool) {
	if s.identity == nil {
		return hostidentity.Result{}, true
	}
	res, err := s.identity.Verify(r.Context(), hostidentity.Request{TenantID: tenantID, LicenseKey: licenseKey, Method: r.Method,
		Path: r.URL.Path, Header: r.Header, RemoteAddr: r.RemoteAddr, Body: body})
	if err != nil {
		s.identityUnavailable(w, sig, isJSON)
		return res, false
	}
	if res.Refuse() {
		s.refuseIdentity(w, sig, isJSON, res.Reason)
		return res, false
	}
	return res, true
}

func (s *Service) identityUnavailable(w http.ResponseWriter, sig queue.Signal, isJSON bool) {
	w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter/time.Second)))
	s.httpError(w, sig, isJSON, http.StatusServiceUnavailable, codes.Unavailable, "host identity temporarily unavailable, retry later")
}

func (s *Service) refuseIdentity(w http.ResponseWriter, sig queue.Signal, isJSON bool, reason string) {
	hostidentity.SetRefused(w.Header(), reason)
	s.httpErrorInfo(w, sig, isJSON, http.StatusForbidden, codes.PermissionDenied, hostidentity.RefusedMessage(reason), ReasonHostIdentity, 0)
}

// hostDecision is what checkHostIDs decided about a payload.
type hostDecision struct {
	// refuse: the signed request names another host and is refused as a whole.
	refuse bool
	// gate removes unsigned host data of bound hosts.
	gate gateDecision
	// verified is the proven host, "" when there is none.
	verified string
	// reason is why nothing of the request was left; "" = unsigned.
	reason string
}

// checkHostIDs compares the host ids in a payload with the identity of the request (contract §5):
//
//   - a request with a valid signature may name no other host;
//   - a request without a signature may not carry host data of a bound host when the organization enforces identities.
//     The rest of the request is kept: application telemetry that merely says where it ran is not host data.
//
// The error is hostidentity.ErrUnavailable.
func (s *Service) checkHostIDs(ctx context.Context, tenantID string, res *hostidentity.Result, msg proto.Message, remoteAddr string) (hostDecision, error) {
	hd, err := s.checkHosts(ctx, tenantID, res, msg, remoteAddr)
	if err != nil || hd.refuse || hd.gate.all {
		return hd, err
	}
	if hd.verified != "" {
		if name, ok := sensorName(msg); ok {
			s.identity.SawSensor(*res, name)
		}
		return hd, nil
	}
	// Security data is evidence about a machine or it is nothing: without proof it is refused in every mode, off included.
	items, remaining := dropSecurityEvents(msg)
	if items == 0 {
		return hd, nil
	}
	switch hd.reason = res.Reason; {
	case !res.Signed:
		hd.reason = wire.ReasonUnsigned
	case hd.reason == "":
		hd.reason = wire.ReasonOff
	}
	g := gateDecision{rejectedItems: hd.gate.rejectedItems + items, all: remaining == 0, message: hostidentity.RefusedMessage(hd.reason)}
	if hd.gate.message != "" {
		g.message = hd.gate.message + "; " + g.message
	}
	hd.gate = g
	return hd, nil
}

func (s *Service) checkHosts(ctx context.Context, tenantID string, res *hostidentity.Result, msg proto.Message, remoteAddr string) (hostDecision, error) {
	if s.identity == nil {
		return hostDecision{}, nil
	}
	if signed, ok := res.Verified(); ok {
		for _, r := range resourcesOf(msg) {
			if h := otlputil.AttrString(r.GetAttributes(), otlputil.AttrHostID); h != "" && h != signed {
				s.identity.PayloadMismatch(res, remoteAddr)
				return hostDecision{refuse: res.Refuse()}, nil
			}
		}
		return hostDecision{verified: signed}, nil
	}
	if res.Signed { // mode off, or a failed check in mode observe: counted already
		return hostDecision{}, nil
	}
	claimed := hostDataClaims(msg)
	refused, err := s.identity.HostData(ctx, tenantID, claimed, remoteAddr)
	if err != nil || len(refused) == 0 {
		return hostDecision{}, err
	}
	items, remaining := dropHostData(msg, refused)
	return hostDecision{gate: gateDecision{rejectedItems: items, all: remaining == 0,
		message: fmt.Sprintf("host_identity: unsigned host data of %d host(s) with a bound key rejected; "+
			"host metrics, inventory and logs of these hosts are accepted only from their openlog agent", len(refused))}}, nil
}

// ---- what is host data ----
//
// host.id alone does not make telemetry host data: every language agent sends it to say where the application runs.
// Host data is what openlog shows as a statement about the machine itself:
//
//   - anything of a resource with openlog.entity.type (it creates or updates the host record);
//   - metrics and logs of a resource without service.name: there is no application they could be about;
//   - metrics named system.*, container.* or k8s.*, whoever sends them: the host pages and host alerts read them;
//   - log records whose event name starts with openlog.: inventory and database monitoring.
//
// Spans and profiles are never host data otherwise. Attributes are read the way the processor reads them (the last
// duplicate wins), so a payload cannot mean one thing here and another there.

// resourceClaim returns the host id a resource names and whether all of the resource is host data.
func resourceClaim(r *resourcepb.Resource, spans bool) (hostID string, whole bool) {
	attrs := r.GetAttributes()
	hostID = otlputil.AttrString(attrs, otlputil.AttrHostID)
	if hostID == "" {
		return "", false
	}
	whole = otlputil.AttrString(attrs, attrEntityType) != "" ||
		(!spans && otlputil.AttrString(attrs, otlputil.AttrServiceName) == "")
	return hostID, whole
}

func hostMetric(m *metricspb.Metric) bool {
	n := m.GetName()
	return strings.HasPrefix(n, "system.") || strings.HasPrefix(n, "container.") || strings.HasPrefix(n, "k8s.")
}

func hostEvent(lr *logspb.LogRecord) bool {
	return strings.HasPrefix(otlputil.AttrString(lr.GetAttributes(), attrEventName), "openlog.") ||
		strings.HasPrefix(lr.GetEventName(), "openlog.")
}

// securityEvent reports whether a record is one of openlog-security-agent.
func securityEvent(lr *logspb.LogRecord) bool {
	return strings.HasPrefix(otlputil.AttrString(lr.GetAttributes(), attrEventName), sensorevent.Prefix) ||
		strings.HasPrefix(lr.GetEventName(), sensorevent.Prefix)
}

// sensorName returns the host name of a request that carries security events; ok is false when it carries none.
func sensorName(msg proto.Message) (name string, ok bool) {
	req, isLogs := msg.(*collogs.ExportLogsServiceRequest)
	if !isLogs {
		return "", false
	}
	for _, rl := range req.GetResourceLogs() {
		if anyRecord(rl, securityEvent) {
			return otlputil.AttrString(rl.GetResource().GetAttributes(), otlputil.AttrHostName), true
		}
	}
	return "", false
}

// dropSecurityEvents removes the events of the security sensor and returns how many there were and the resources left.
func dropSecurityEvents(msg proto.Message) (items int64, remaining int) {
	req, isLogs := msg.(*collogs.ExportLogsServiceRequest)
	if !isLogs {
		return 0, 1
	}
	kept := req.ResourceLogs[:0]
	for _, rl := range req.ResourceLogs {
		if anyRecord(rl, securityEvent) {
			left := 0
			for _, sl := range rl.GetScopeLogs() {
				recs := sl.LogRecords[:0]
				for _, lr := range sl.LogRecords {
					if securityEvent(lr) {
						items++
						continue
					}
					recs = append(recs, lr)
				}
				sl.LogRecords = recs
				left += len(recs)
			}
			if left == 0 {
				continue
			}
		}
		kept = append(kept, rl)
	}
	req.ResourceLogs = kept
	return items, len(kept)
}

// hostDataClaims returns the distinct host ids msg carries host data of.
func hostDataClaims(msg proto.Message) []string {
	var hosts []string
	seen := map[string]bool{}
	claim := func(h string) {
		if !seen[h] {
			seen[h] = true
			hosts = append(hosts, h)
		}
	}
	switch req := msg.(type) {
	case *colmetrics.ExportMetricsServiceRequest:
		for _, rm := range req.GetResourceMetrics() {
			h, whole := resourceClaim(rm.GetResource(), false)
			if h != "" && (whole || anyMetric(rm, hostMetric)) {
				claim(h)
			}
		}
	case *collogs.ExportLogsServiceRequest:
		for _, rl := range req.GetResourceLogs() {
			h, whole := resourceClaim(rl.GetResource(), false)
			if h != "" && (whole || anyRecord(rl, hostEvent)) {
				claim(h)
			}
		}
	case *coltrace.ExportTraceServiceRequest:
		for _, rs := range req.GetResourceSpans() {
			if h, whole := resourceClaim(rs.GetResource(), true); whole {
				claim(h)
			}
		}
	}
	return hosts
}

func anyMetric(rm *metricspb.ResourceMetrics, match func(*metricspb.Metric) bool) bool {
	for _, sm := range rm.GetScopeMetrics() {
		for _, m := range sm.GetMetrics() {
			if match(m) {
				return true
			}
		}
	}
	return false
}

func anyRecord(rl *logspb.ResourceLogs, match func(*logspb.LogRecord) bool) bool {
	for _, sl := range rl.GetScopeLogs() {
		for _, lr := range sl.GetLogRecords() {
			if match(lr) {
				return true
			}
		}
	}
	return false
}

// dropHostData removes the host data of the refused hosts and returns the removed items and the resources that still
// carry something.
func dropHostData(msg proto.Message, refused map[string]bool) (items int64, remaining int) {
	switch req := msg.(type) {
	case *colmetrics.ExportMetricsServiceRequest:
		kept := req.ResourceMetrics[:0]
		for _, rm := range req.ResourceMetrics {
			h, whole := resourceClaim(rm.GetResource(), false)
			if refused[h] {
				left := 0
				for _, sm := range rm.GetScopeMetrics() {
					ms := sm.Metrics[:0]
					for _, m := range sm.Metrics {
						if whole || hostMetric(m) {
							items += int64(dataPointCount(m))
							continue
						}
						ms = append(ms, m)
					}
					sm.Metrics = ms
					left += len(ms)
				}
				if left == 0 {
					continue
				}
			}
			kept = append(kept, rm)
		}
		req.ResourceMetrics = kept
		return items, len(kept)
	case *collogs.ExportLogsServiceRequest:
		kept := req.ResourceLogs[:0]
		for _, rl := range req.ResourceLogs {
			h, whole := resourceClaim(rl.GetResource(), false)
			if refused[h] {
				left := 0
				for _, sl := range rl.GetScopeLogs() {
					recs := sl.LogRecords[:0]
					for _, lr := range sl.LogRecords {
						if whole || hostEvent(lr) {
							items++
							continue
						}
						recs = append(recs, lr)
					}
					sl.LogRecords = recs
					left += len(recs)
				}
				if left == 0 {
					continue
				}
			}
			kept = append(kept, rl)
		}
		req.ResourceLogs = kept
		return items, len(kept)
	case *coltrace.ExportTraceServiceRequest:
		kept := req.ResourceSpans[:0]
		for _, rs := range req.ResourceSpans {
			if h, whole := resourceClaim(rs.GetResource(), true); whole && refused[h] {
				for _, ss := range rs.GetScopeSpans() {
					items += int64(len(ss.GetSpans()))
				}
				continue
			}
			kept = append(kept, rs)
		}
		req.ResourceSpans = kept
		return items, len(kept)
	}
	return 0, 1
}

func orUnsigned(reason string) string {
	if reason == "" {
		return wire.ReasonUnsigned
	}
	return reason
}
