// Package checksync serves POST /v1/openlog/agent/checks on ingest: a host asks for its custom checks and delivers what they found
// (docs/contracts/custom-checks.md §4).
package checksync

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/tenant"
	"github.com/onuragtas/openlog/libs/release/customcheck"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

// maxBody holds a few thousand rows of a few hundred bytes, which is more than a host sends at once.
const maxBody = 8 << 20

// Store is what the endpoint needs of security.Store.
type Store interface {
	ExchangeChecks(ctx context.Context, tenantID string, in *customcheck.Request) (*customcheck.Response, error)
}

// Service serves the endpoint.
type Service struct {
	resolver tenant.Resolver
	identity *hostidentity.Verifier
	store    Store
	log      *slog.Logger
	requests *prometheus.CounterVec
}

// New creates the service. identity is required: a query leaves openlog, and a result is believed, only for a host that has proven who
// it is and that an administrator approved.
func New(res tenant.Resolver, identity *hostidentity.Verifier, store Store, reg prometheus.Registerer, log *slog.Logger) *Service {
	s := &Service{resolver: res, identity: identity, store: store, log: log,
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_custom_check_requests_total",
			Help: "Requests of hosts about their custom checks by HTTP status code."}, []string{"code"})}
	if reg != nil {
		reg.MustRegister(s.requests)
	}
	return s
}

// Register adds the endpoint to an ingest mux.
func (s *Service) Register(mux *http.ServeMux) { mux.HandleFunc("POST "+customcheck.Path, s.handle) }

func (s *Service) write(w http.ResponseWriter, status int, body any) {
	s.requests.WithLabelValues(strconv.Itoa(status)).Inc()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (s *Service) fail(w http.ResponseWriter, status int, code, msg string) {
	if status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", "5")
	}
	s.write(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func (s *Service) handle(w http.ResponseWriter, r *http.Request) {
	tenantID, err := s.resolver.Resolve(r.Context(), tenant.KeyFromHTTP(r.Header))
	if errors.Is(err, tenant.ErrUnavailable) {
		s.fail(w, http.StatusServiceUnavailable, "unavailable", "authentication temporarily unavailable, retry later")
		return
	}
	if err != nil {
		s.fail(w, http.StatusUnauthorized, "unauthenticated", "invalid or missing license key")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		s.fail(w, http.StatusRequestEntityTooLarge, "resource_exhausted", "request body too large")
		return
	}
	var in customcheck.Request
	if err := json.Unmarshal(body, &in); err != nil {
		s.fail(w, http.StatusBadRequest, "invalid_argument", "invalid JSON body")
		return
	}
	in.HostID = strings.TrimSpace(in.HostID)
	res, err := s.identity.Verify(r.Context(), hostidentity.Request{TenantID: tenantID, LicenseKey: tenant.KeyFromHTTP(r.Header), Method: r.Method, Path: r.URL.Path,
		Header: r.Header, RemoteAddr: r.RemoteAddr, Body: body})
	if err != nil {
		s.fail(w, http.StatusServiceUnavailable, "unavailable", "host identity temporarily unavailable, retry later")
		return
	}
	if id, ok := res.Verified(); ok && id != in.HostID {
		s.identity.PayloadMismatch(&res, r.RemoteAddr)
	}
	if _, ok := res.Verified(); !ok {
		if reason := res.Reason; reason != "" {
			hostidentity.SetRefused(w.Header(), reason)
			s.fail(w, http.StatusForbidden, "host_identity", hostidentity.RefusedMessage(reason))
			return
		}
		hostidentity.SetRefused(w.Header(), wire.ReasonUnsigned)
		s.fail(w, http.StatusForbidden, "host_identity", "custom checks need a host that proves its identity; it is switched off for this organization, or the request is not signed")
		return
	}
	if !res.Secrets() {
		s.fail(w, http.StatusForbidden, "host_not_approved", "an administrator has to approve this host in openlog (the host's Overview tab, Host identity) before it gets custom checks")
		return
	}
	out, err := s.store.ExchangeChecks(r.Context(), tenantID, &in)
	if err != nil {
		if errors.Is(err, security.ErrNotFound) {
			s.fail(w, http.StatusUnauthorized, "unauthenticated", "the organization does not exist")
			return
		}
		s.log.Error("custom checks of a host not exchanged", "host_id", in.HostID, "err", err)
		s.fail(w, http.StatusServiceUnavailable, "unavailable", "custom checks temporarily unavailable, retry later")
		return
	}
	s.write(w, http.StatusOK, out)
}
