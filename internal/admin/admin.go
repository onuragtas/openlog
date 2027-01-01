// Package admin implements the admin HTTP server: /healthz (liveness),
// /readyz (readiness, driven by registered checks) and /metrics (Prometheus).
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/onuragtas/openlog/internal/version"
)

// CheckFunc reports nil when a dependency is ready.
type CheckFunc func(ctx context.Context) error

// Server is the admin HTTP server. It is safe for concurrent use.
type Server struct {
	addr     string
	log      *slog.Logger
	registry *prometheus.Registry

	mu       sync.RWMutex
	checks   map[string]CheckFunc
	health   map[string]CheckFunc
	draining atomic.Bool

	srv *http.Server
}

// New creates an admin server with a fresh Prometheus registry that already
// includes Go runtime and process collectors.
func New(addr string, log *slog.Logger) *Server {
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	s := &Server{addr: addr, log: log, registry: reg, checks: map[string]CheckFunc{}, health: map[string]CheckFunc{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}))
	s.srv = &http.Server{Addr: addr, Handler: version.Middleware(mux), ReadHeaderTimeout: 10 * time.Second}
	return s
}

// Registry is the registry services register their metrics on.
func (s *Server) Registry() *prometheus.Registry { return s.registry }

// Handler exposes the HTTP handler (used by tests).
func (s *Server) Handler() http.Handler { return s.srv.Handler }

// AddCheck registers a readiness check.
func (s *Server) AddCheck(name string, fn CheckFunc) {
	s.mu.Lock()
	s.checks[name] = fn
	s.mu.Unlock()
}

// AddHealthCheck registers a check that /readyz shows but that does not make it fail: something is wrong, and taking this process out of
// the load balancer, restarting it or rolling an update back would not help. Writes that fail because the disk is full are the case it
// exists for: ingest still takes data into Kafka, and the console is where somebody looks for the reason. /readyz?strict=1 fails on
// these too.
func (s *Server) AddHealthCheck(name string, fn CheckFunc) {
	s.mu.Lock()
	s.health[name] = fn
	s.mu.Unlock()
}

// Problem is what /readyz?strict=1 fails on ("name: reason; …"), "" when nothing is wrong.
func (s *Server) Problem(ctx context.Context) string {
	status, _, strict := s.evaluate(ctx)
	if strict {
		return ""
	}
	names := make([]string, 0, len(status))
	for n, v := range status {
		if n != "version" && v != "ok" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for i, n := range names {
		names[i] = n + ": " + status[n]
	}
	return strings.Join(names, "; ")
}

// Gate registers a readiness check that fails with reason until the returned release function is called (e.g.
// "applying migrations" while a service migrates before its other checks exist). Without it /readyz, which has no
// checks yet, would report ready during start-up. Release is idempotent.
func (s *Server) Gate(name, reason string) (release func()) {
	var open atomic.Bool
	s.AddCheck(name, func(context.Context) error {
		if !open.Load() {
			return errors.New(reason)
		}
		return nil
	})
	return func() { open.Store(true) }
}

// ListenerCheck reports ready once a TCP listener accepts connections on the local side of listen address addr
// (":8080", "0.0.0.0:8080" and "[::]:8080" are dialed on loopback), so /readyz waits for the service's port, not only
// for its dependencies.
func ListenerCheck(addr string) CheckFunc {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return func(context.Context) error { return err }
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	target := net.JoinHostPort(host, port)
	return func(ctx context.Context) error {
		var d net.Dialer
		c, err := d.DialContext(ctx, "tcp", target)
		if err != nil {
			return errors.New("not listening on " + addr + " yet")
		}
		return c.Close()
	}
}

// SetDraining makes /readyz fail so load balancers stop sending traffic
// before the service shuts down.
func (s *Server) SetDraining() { s.draining.Store(true) }

// evaluate runs every check. ready ignores the health checks, strict does not.
func (s *Server) evaluate(ctx context.Context) (status map[string]string, ready, strict bool) {
	// "version" is the product version (docs/contracts/releases-updates.md §1), not a check.
	status = map[string]string{"version": version.String()}
	ok := true
	if s.draining.Load() {
		status["shutdown"] = "draining"
		ok = false
	}
	s.mu.RLock()
	names := make([]string, 0, len(s.checks))
	for n := range s.checks {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if err := s.checks[n](ctx); err != nil {
			status[n] = err.Error()
			ok = false
		} else {
			status[n] = "ok"
		}
	}
	strict = ok
	for n, fn := range s.health {
		status[n] = "ok"
		if err := fn(ctx); err != nil {
			status[n] = err.Error()
			strict = false
		}
	}
	s.mu.RUnlock()
	return status, ok, strict
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	status, ok, strict := s.evaluate(ctx)
	if v := r.URL.Query().Get("strict"); v == "1" || v == "true" {
		ok = strict
	}
	w.Header().Set("Content-Type", "application/json")
	if !ok {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(status)
}

// Start listens in the background. It returns an error if the address cannot be bound.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Error("admin server failed", "err", err)
		}
	}()
	s.log.Info("admin server listening", "addr", ln.Addr().String())
	return nil
}

// Shutdown stops the server.
func (s *Server) Shutdown(ctx context.Context) error { return s.srv.Shutdown(ctx) }
