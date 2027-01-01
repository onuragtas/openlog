// Package sqlcheck runs business rules as SQL: a query that must return no rows, such as "paid orders without a payment"
// (semantic-conventions §6.19, D-164).
//
// What leaves the host is a number. The query is wrapped in a count, so not even the agent reads a row, and a database error is
// reduced to its code, because its text can quote a value ("invalid input syntax for type integer: \"…\"").
//
// What runs is one statement in a read-only transaction with a statement timeout and a row limit, as a role the operator chose.
// Statement and credentials come from this host's config.yaml and nowhere else.
package sqlcheck

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/internal/otlputil"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
)

// Metrics and attributes of a check.
const (
	MetricViolations = "openlog.check.violations"
	MetricUp         = "openlog.check.up"
	AttrName         = "openlog.check.name"
	AttrError        = "error.type"
	AttrDBSystem     = "db.system.name"
	AttrDBNamespace  = "db.namespace"
)

// maxConcurrent bounds the checks that run at the same time: they are other people's databases.
const maxConcurrent = 2

// connectTimeout is added to the statement timeout for connecting and for the statements around the query.
const connectTimeout = 5 * time.Second

// Error is why a check did not run. Code is safe to send: a SQLSTATE, a MySQL error number or one of our own words.
type Error struct{ Code string }

func (e *Error) Error() string { return "sql check failed: " + e.Code }

func failed(format string, a ...any) error { return &Error{Code: fmt.Sprintf(format, a...)} }

// Counter runs the query of a check and returns how many rows it has, at most the row limit.
type Counter func(ctx context.Context, c *config.SQLCheck, password string) (int64, error)

var counters = map[string]Counter{config.SQLCheckPostgreSQL: countPostgreSQL, config.SQLCheckMySQL: countMySQL}

type result struct {
	at         time.Time
	violations int64
	code       string // "" = it ran
}

// Manager runs the checks.
type Manager struct {
	checks []config.SQLCheck
	log    *slog.Logger
	sem    chan struct{}
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	pending  map[string]result
	last     map[string]string // the last error code per check, so that a lasting failure is logged once
	slowdown float64

	// Now and Count are replaceable in tests.
	Now   func() time.Time
	Count map[string]Counter
}

// NewManager creates a manager; nothing runs until Start or CollectOnce.
func NewManager(checks []config.SQLCheck, log *slog.Logger) *Manager {
	return &Manager{checks: checks, log: log, sem: make(chan struct{}, maxConcurrent), pending: map[string]result{}, last: map[string]string{},
		slowdown: 1, Now: time.Now, Count: counters}
}

// Start runs every check at its interval until Stop.
func (m *Manager) Start(ctx context.Context) {
	ctx, m.cancel = context.WithCancel(ctx)
	for i := range m.checks {
		c := &m.checks[i]
		m.wg.Go(func() {
			// Spread out, so that a restart does not send all of them at once.
			wait := time.Duration(rand.Int64N(int64(min(c.EffectiveInterval(), 30*time.Second))))
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(wait):
				}
				m.run(ctx, c)
				m.mu.Lock()
				wait = time.Duration(float64(c.EffectiveInterval()) * m.slowdown)
				m.mu.Unlock()
			}
		})
	}
}

// Stop ends the loops and waits for the statements that run.
func (m *Manager) Stop() {
	if m.cancel != nil {
		m.cancel()
	}
	m.wg.Wait()
}

// SetSlowdown multiplies all intervals (resource budget back-off).
func (m *Manager) SetSlowdown(f float64) {
	m.mu.Lock()
	m.slowdown = max(f, 1)
	m.mu.Unlock()
}

// CollectOnce runs every check once and waits (-once and tests).
func (m *Manager) CollectOnce(ctx context.Context) {
	var wg sync.WaitGroup
	for i := range m.checks {
		wg.Go(func() { m.run(ctx, &m.checks[i]) })
	}
	wg.Wait()
}

func (m *Manager) run(ctx context.Context, c *config.SQLCheck) {
	select {
	case m.sem <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-m.sem }()
	n, err := m.count(ctx, c)
	if ctx.Err() != nil {
		return // stopping is not a failure of the check
	}
	r := result{at: m.Now(), violations: n}
	if err != nil {
		r.code = "error"
		var e *Error
		if errors.As(err, &e) {
			r.code = e.Code
		}
	}
	m.mu.Lock()
	m.pending[c.Name] = r
	changed := m.last[c.Name] != r.code
	m.last[c.Name] = r.code
	m.mu.Unlock()
	switch {
	case changed && r.code != "":
		m.log.Warn("sql check did not run", "check", c.Name, "error", r.code)
	case changed:
		m.log.Info("sql check runs again", "check", c.Name)
	}
}

func (m *Manager) count(ctx context.Context, c *config.SQLCheck) (int64, error) {
	password, err := c.Password.Resolve()
	if err != nil {
		return 0, failed("password_unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout+c.EffectiveTimeout())
	defer cancel()
	n, err := m.Count[c.Engine](ctx, c, password)
	if err != nil && ctx.Err() != nil {
		return 0, failed("timeout")
	}
	return n, err
}

// Drain returns the results since the last call. A check that failed has no number of violations: 0 would say that all is well.
func (m *Manager) Drain() []*metricspb.Metric {
	m.mu.Lock()
	pending := m.pending
	m.pending = map[string]result{}
	m.mu.Unlock()
	var out []*metricspb.Metric
	for i := range m.checks {
		c := &m.checks[i]
		r, ok := pending[c.Name]
		if !ok {
			continue
		}
		attrs := func(more ...*commonpb.KeyValue) []*commonpb.KeyValue {
			return append([]*commonpb.KeyValue{otlputil.Str(AttrName, c.Name), otlputil.Str(AttrDBSystem, c.Engine), otlputil.Str(AttrDBNamespace, c.Database)}, more...)
		}
		if r.code != "" {
			out = append(out, otlputil.Gauge(MetricUp, "1", r.at, otlputil.IntPoint(0, attrs(otlputil.Str(AttrError, r.code))...)))
			continue
		}
		out = append(out, otlputil.Gauge(MetricUp, "1", r.at, otlputil.IntPoint(1, attrs()...)),
			otlputil.Gauge(MetricViolations, "{row}", r.at, otlputil.IntPoint(r.violations, attrs()...)))
	}
	return out
}

// countStatement asks the database for the number of rows and for nothing in them. The query stands on lines of its own, so that a
// comment at its end does not take the rest with it.
func countStatement(c *config.SQLCheck) string {
	return fmt.Sprintf("SELECT count(*) FROM (SELECT 1 FROM (\n%s\n) AS openlog_query LIMIT %d) AS openlog_check", c.Statement(), c.EffectiveMaxRows())
}
