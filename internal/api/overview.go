package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/overview"
)

// The start page of both consoles (docs/contracts/api.md "Overview", D-205): one answer that says what needs somebody, what changed and how
// the machines, the applications, the security and the checks are. It reads what the pages behind it read, with their functions
// (overview_read.go), and puts it in order (overview_first.go). The parts are read next to each other, each with its own deadline: one
// that fails is named in the answer and the others are still there.

const (
	// overviewPartTimeout is the deadline of one part.
	overviewPartTimeout = 6 * time.Second
	// overviewParallel bounds the parts of one answer that are read at the same time.
	overviewParallel = 6
	// overviewSLOFresh is the same for error budgets, which are read over their whole window of up to 90 days.
	overviewSLOFresh = 2 * time.Minute
	// maxOverviewCached bounds the answers kept.
	maxOverviewCached = 500
)

// overviewRanges are the ranges with the width of a bucket. Each range is a whole number of buckets.
// fresh is how long an answer serves everybody of the organization who may see the same.
var overviewRanges = map[string]struct{ span, step, fresh time.Duration }{
	"1h":  {time.Hour, time.Minute, 15 * time.Second},
	"24h": {24 * time.Hour, 15 * time.Minute, 20 * time.Second},
	"7d":  {7 * 24 * time.Hour, 2 * time.Hour, time.Minute},
}

// Section states.
const (
	overviewOK     = "ok"
	overviewEmpty  = "empty"  // there is nothing of this kind: not set up, or no data yet
	overviewFailed = "failed" // it could not be read now
)

// SetOverview enables keeping how people arrange the page (postgres auth mode). Must be called before Run.
func (s *Server) SetOverview(store overview.Store) {
	s.overviewLayouts = store
	s.srv.Handler = s.Handler()
}

func (s *Server) overviewRoutes(mux *http.ServeMux) {
	const pattern = "GET /api/v1/overview"
	mux.Handle(pattern, s.wrap(pattern, s.getOverview))
	if s.overviewLayouts == nil || s.accounts == nil {
		return
	}
	route := func(pattern string, h accountFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			if ae := authorize(p, auth.ActReadTelemetry); ae != nil {
				writeError(rec, ae)
				return
			}
			if err := h(rec, r, p); err != nil {
				s.writeAccountError(rec, pattern, err)
			}
		}))
	}
	route("GET /api/v1/users/me/overview", s.getOverviewLayout)
	route("PUT /api/v1/users/me/overview", s.putOverviewLayout)
}

// ---- layout ----

type overviewLayoutJSON struct {
	Order  []string `json:"order"`
	Hidden []string `json:"hidden"`
}

func (s *Server) getOverviewLayout(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l := overview.Layout{}.Normalize()
	if p.UserID != "" { // an API key has no page of its own
		var err error
		if l, err = s.overviewLayouts.Layout(r.Context(), p.OrgID, p.UserID); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, overviewLayoutJSON(l))
	return nil
}

func (s *Server) putOverviewLayout(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if ae := authorize(p, auth.ActUseOwnAccount); ae != nil {
		return ae
	}
	var in overviewLayoutJSON
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if len(in.Order) > 32 || len(in.Hidden) > 32 {
		return badRequest("order and hidden have at most 32 entries")
	}
	l := overview.Layout(in).Normalize()
	if err := s.overviewLayouts.PutLayout(r.Context(), p.OrgID, p.UserID, l, s.now().UTC()); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, overviewLayoutJSON(l))
	return nil
}

// ---- answer ----

type overviewJSON struct {
	Range       string `json:"range"`
	From        string `json:"from"`
	To          string `json:"to"`
	GeneratedAt string `json:"generated_at"`
	StepSeconds int    `json:"step_seconds"`
	// Times are the starts of the buckets; every values list of the answer has one entry for each, null = no data. The last bucket is
	// not over yet.
	Times []int64 `json:"times"`
	// Unread names the parts that could not be read, for the sections that are there without them.
	Unread []string `json:"unread"`
	// New: nothing has ever reported to this organization.
	New          bool                     `json:"new"`
	Status       overviewStatusJSON       `json:"status"`
	First        overviewFirstJSON        `json:"first"`
	Changes      overviewChangesJSON      `json:"changes"`
	Anomalies    *overviewAnomaliesJSON   `json:"anomalies,omitempty"`
	Machines     overviewMachinesJSON     `json:"machines"`
	Applications overviewApplicationsJSON `json:"applications"`
	Security     *overviewSecurityJSON    `json:"security,omitempty"`
	Checks       overviewChecksJSON       `json:"checks"`
}

type overviewCountJSON struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

// overviewStatusJSON is the sentence at the top, in parts.
type overviewStatusJSON struct {
	// State is attention, ok, partial (nothing is known to be wrong, but not everything is known) or new.
	State string `json:"state"`
	// Total is how many things need somebody; Counts says what they are, in the order of the list.
	Total  int                   `json:"total"`
	Counts []overviewCountJSON   `json:"counts"`
	Gaps   []overviewUnknownJSON `json:"gaps"`
}

// overviewUnknownJSON is something the page cannot answer for.
type overviewUnknownJSON struct {
	// Kind is sensor_silent or unread, a part of the page that could not be read.
	Kind  string  `json:"kind"`
	Name  string  `json:"name"`
	Count int     `json:"count"`
	Since *string `json:"since"`
}

// ---- reading ----

// overviewPart is the result of one part. A part that is not asked for (role, feature not installed) is skipped.
type overviewPart[T any] struct {
	v    T
	read bool
	err  error
}

// overviewRun reads the parts of one answer.
type overviewRun struct {
	s   *Server
	r   *http.Request
	sc  *query.Scope
	p   *auth.Principal
	wg  sync.WaitGroup
	sem chan struct{}

	now, from, to time.Time
	span, step    time.Duration
	times         []int64

	mu     sync.Mutex
	failed []string
}

func newOverviewRun(s *Server, r *http.Request, sc *query.Scope, p *auth.Principal, rng string) *overviewRun {
	spec := overviewRanges[rng]
	o := &overviewRun{s: s, r: r, sc: sc, p: p, sem: make(chan struct{}, overviewParallel), now: s.now().UTC(), span: spec.span, step: spec.step}
	o.to = o.now
	o.from = o.now.Truncate(o.step).Add(o.step - o.span)
	for t := o.from; t.Before(o.from.Add(o.span)); t = t.Add(o.step) {
		o.times = append(o.times, t.UnixMilli())
	}
	return o
}

// overviewRead starts reading a part. The function gets a request whose context has the deadline of the part.
func overviewRead[T any](o *overviewRun, name string, out *overviewPart[T], read func(r *http.Request) (T, error)) {
	o.wg.Add(1)
	go func() {
		defer o.wg.Done()
		o.sem <- struct{}{}
		defer func() { <-o.sem }()
		ctx, cancel := context.WithTimeout(o.r.Context(), overviewPartTimeout)
		defer cancel()
		defer func() {
			if p := recover(); p != nil {
				out.err = fmt.Errorf("panic: %v", p)
			}
			out.read = out.err == nil
			if out.err != nil {
				o.s.log.Warn("a part of the overview could not be read", "part", name, "tenant_id", o.p.TenantID, "err", out.err)
				o.mu.Lock()
				o.failed = append(o.failed, name)
				o.mu.Unlock()
			}
		}()
		out.v, out.err = read(o.r.WithContext(ctx))
	}()
}

// index is the bucket of t, -1 outside the range.
func (o *overviewRun) index(t time.Time) int {
	if t.Before(o.from) {
		return -1
	}
	if i := int(t.Sub(o.from) / o.step); i < len(o.times) {
		return i
	}
	return -1
}

// values is an empty line of the answer.
func (o *overviewRun) values() []*float64 { return make([]*float64, len(o.times)) }

// ---- cache ----

// overviewKey is who may be served the same answer.
type overviewKey struct {
	tenant, org, rng       string
	security, installation bool
}

type overviewEntry struct {
	done chan struct{}
	body []byte
	at   time.Time
}

// overviewCache keeps answers for a few seconds, so that a wall of screens costs as much as one.
type overviewCache struct {
	mu      sync.Mutex
	entries map[overviewKey]*overviewEntry
	slos    map[string]overviewSLOEntry
}

// get returns the answer of key, waiting for the one that is being made.
func (c *overviewCache) get(ctx context.Context, now time.Time, key overviewKey, make_ func() ([]byte, error)) ([]byte, error) {
	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[overviewKey]*overviewEntry{}
	}
	e := c.entries[key]
	mine := e == nil || (!e.at.IsZero() && now.Sub(e.at) >= overviewRanges[key.rng].fresh)
	if mine {
		for k, x := range c.entries {
			if !x.at.IsZero() && now.Sub(x.at) >= overviewRanges[k.rng].fresh {
				delete(c.entries, k)
			}
		}
		e = &overviewEntry{done: make(chan struct{})}
		if len(c.entries) < maxOverviewCached {
			c.entries[key] = e
		}
	}
	c.mu.Unlock()
	if !mine {
		select {
		case <-e.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if e.body != nil {
			return e.body, nil
		}
		return make_()
	}
	body, err := make_()
	c.mu.Lock()
	if err != nil {
		if c.entries[key] == e {
			delete(c.entries, key)
		}
	} else {
		e.body, e.at = body, now
	}
	c.mu.Unlock()
	close(e.done)
	return body, err
}

func (s *Server) getOverview(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	p, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
	}
	rng := r.URL.Query().Get("range")
	if rng == "" {
		rng = "24h"
	}
	if _, ok := overviewRanges[rng]; !ok {
		return badRequest("range must be one of %s", strings.Join([]string{"1h", "24h", "7d"}, ", "))
	}
	key := overviewKey{tenant: p.TenantID, org: p.OrgID, rng: rng, security: s.security != nil && allowed(p, auth.ActReadSecurity)}
	if s.installation != nil {
		if _, readable, _, err := s.installationAccess(r.Context(), p); err == nil {
			key.installation = readable
		}
	}
	// The one who asked first may leave; the others wait for the same answer.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*overviewPartTimeout)
	defer cancel()
	body, err := s.overviews.get(r.Context(), s.now(), key, func() ([]byte, error) {
		return json.Marshal(s.buildOverview(newOverviewRun(s, r.WithContext(ctx), sc, p, rng), rng, key))
	})
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
	return nil
}
