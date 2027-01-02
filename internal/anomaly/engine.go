package anomaly

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/hostdeploy"
)

// Options configure an Engine.
type Options struct {
	Instance string
	Store    *Store
	DB       *query.DB
	Insert   BlockInserter
	Log      *slog.Logger
	// Registerer is optional.
	Registerer prometheus.Registerer
	// Delay is how long after a bucket its data is expected to be there.
	Delay time.Duration
	Now   func() time.Time
	// Workers is how many organizations are looked at side by side.
	Workers int
	// MaxValues bounds what is watched in an organization.
	MaxValues int
}

const (
	leaseFor = 15 * time.Minute
	// turnTimeout bounds one look at one organization.
	turnTimeout = 2 * time.Minute
	// settleBuckets is how long nothing may begin after openlog started or data was missing: what was buffered is still coming in.
	settleBuckets = 2
	// maxCatchUp is the longest gap of openlog itself that is read afterwards; after a longer one the history is read again.
	maxCatchUp = 2 * day
	// forgetAfter is when a subject that sends nothing is not looked at any more.
	forgetAfter = 3 * day
	backStep    = day
	backPause   = 2 * time.Second
	idleEvery   = 15 * time.Minute // an organization that sends nothing
	rereads     = 2                // buckets that are read again for what came late
)

// Engine looks at every organization every five minutes.
type Engine struct {
	o     Options
	mu    sync.Mutex
	cache map[string]*orgMemory
	fails map[string]int // in a row

	turns    *prometheus.CounterVec
	duration prometheus.Histogram
	lag      prometheus.Gauge
	watched  prometheus.Gauge
	found    *prometheus.CounterVec
}

// seriesKey is one value of one subject.
type seriesKey struct {
	Key
	signal string
}

// orgMemory is what is kept of an organization between two turns.
type orgMemory struct {
	values   map[seriesKey]*memory
	alive    *memory
	frame    int64 // first bucket of the hour
	newest   int64 // last bucket that was read
	hold     int   // turns in which nothing may begin
	subjects map[Key]subjectSpan
	hosts    map[Key][]string // of programs
	names    map[string]string
	skipped  map[Key]bool
}

// NewEngine creates an Engine.
func NewEngine(o Options) *Engine {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Delay <= 0 {
		o.Delay = 90 * time.Second
	}
	if o.Workers <= 0 {
		o.Workers = 2
	}
	if o.MaxValues <= 0 {
		o.MaxValues = 5000
	}
	e := &Engine{o: o, cache: map[string]*orgMemory{}, fails: map[string]int{},
		turns: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_anomaly_turns_total", Help: "Looks at an organization by the automatic detection of sudden changes, by result."}, []string{"result"}),
		duration: prometheus.NewHistogram(prometheus.HistogramOpts{Name: "openlog_anomaly_turn_duration_seconds", Help: "How long one look at an organization takes.",
			Buckets: prometheus.ExponentialBuckets(0.01, 2, 14)}),
		lag:     prometheus.NewGauge(prometheus.GaugeOpts{Name: "openlog_anomaly_lag_seconds", Help: "How late the last look at an organization was; above 300 the detection cannot keep up."}),
		watched: prometheus.NewGauge(prometheus.GaugeOpts{Name: "openlog_anomaly_watched_values", Help: "Values this process compares with their past."}),
		found:   prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_anomalies_total", Help: "Sudden changes that were found, by area."}, []string{"area"}),
	}
	for _, r := range []string{"ok", "error", "history"} {
		e.turns.WithLabelValues(r)
	}
	if o.Registerer != nil {
		o.Registerer.MustRegister(e.turns, e.duration, e.lag, e.watched, e.found)
	}
	return e
}

// Run looks at the organizations whose turn it is until ctx is done. Any number of processes may run it: the database gives each organization to one.
func (e *Engine) Run(ctx context.Context) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	pruned := time.Time{}
	for {
		select {
		case <-ctx.Done():
			rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := e.o.Store.release(rctx, e.o.Instance); err != nil {
				e.o.Log.Warn("cannot give back the organizations of the anomaly detection", "err", err)
			}
			return
		case <-t.C:
		}
		for ctx.Err() == nil {
			n, err := e.RunOnce(ctx)
			if err != nil && ctx.Err() == nil {
				e.o.Log.Warn("anomaly detection: cannot claim organizations", "err", err)
			}
			if n == 0 {
				break
			}
		}
		if time.Since(pruned) > 24*time.Hour && ctx.Err() == nil {
			pruned = time.Now()
			if err := e.o.Store.prune(ctx); err != nil {
				e.o.Log.Debug("cannot prune anomalies", "err", err)
			}
		}
	}
}

// RunOnce gives one turn to the organizations that are due and returns how many there were.
func (e *Engine) RunOnce(ctx context.Context) (int, error) {
	jobs, err := e.o.Store.claim(ctx, e.o.Instance, e.o.Workers*4, leaseFor)
	if err != nil {
		return 0, err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, e.o.Workers)
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			e.turn(ctx, j)
		}()
	}
	wg.Wait()
	e.mu.Lock()
	n := 0
	for _, m := range e.cache {
		n += len(m.values)
	}
	e.mu.Unlock()
	e.watched.Set(float64(n))
	return len(jobs), nil
}

func (e *Engine) memoryOf(org string) *orgMemory {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cache[org]
}

func (e *Engine) keep(org string, m *orgMemory) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if m == nil {
		delete(e.cache, org)
	} else {
		e.cache[org] = m
	}
}

// phase spreads the organizations over two minutes.
func phase(org string) time.Duration {
	h := fnv.New32a()
	_, _ = h.Write([]byte(org))
	return time.Duration(h.Sum32()%120) * time.Second
}

// dueAt is when the bucket b can be looked at.
func (e *Engine) dueAt(org string, b int64) time.Time {
	return time.Unix((b+1)*StepSeconds, 0).UTC().Add(e.o.Delay + phase(org))
}

func (e *Engine) turn(ctx context.Context, j job) {
	start := time.Now()
	tctx, cancel := context.WithTimeout(ctx, turnTimeout)
	defer cancel()
	r, err := e.look(tctx, j)
	if err == nil {
		if err = e.o.Store.commit(tctx, e.o.Instance, r); errors.Is(err, errLeaseLost) {
			e.keep(j.OrgID, nil)
			return
		}
	}
	e.duration.Observe(time.Since(start).Seconds())
	failed := e.failed(j.OrgID, err != nil && ctx.Err() == nil)
	if err == nil {
		for _, a := range r.opened {
			e.found.WithLabelValues(a.Area).Inc()
			e.o.Log.Info("sudden change", "org_id", j.OrgID, "area", a.Area, "signal", a.Signal, "direction", a.Direction, "severity", a.Severity)
		}
		if r.progress.checked {
			e.turns.WithLabelValues("ok").Inc()
		} else {
			e.turns.WithLabelValues("history").Inc()
		}
		return
	}
	e.keep(j.OrgID, nil) // read again: nobody knows what of it was written
	if ctx.Err() != nil {
		return
	}
	e.turns.WithLabelValues("error").Inc()
	e.o.Log.Warn("anomaly detection failed", "org_id", j.OrgID, "err", err)
	// What fails because it is too much for the organization's query limits fails again: it is asked for less and less often.
	p := progress{next: e.o.Now().Add(min(time.Minute<<min(failed-1, 6), time.Hour)), last: j.Last, backFrom: j.BackFrom, backDone: j.BackDone, problem: err.Error()}
	if !j.BackDone && j.BackFrom > 0 && failed >= maxTries { // a day less to learn from is better than none
		p.backFrom -= backStep
		p.backDone = p.backFrom <= j.Last-MaxLag*day-frameBefore
		e.failed(j.OrgID, false)
	}
	if err := e.o.Store.commit(context.WithoutCancel(ctx), e.o.Instance, &result{job: j, progress: p}); err != nil && !errors.Is(err, errLeaseLost) {
		e.o.Log.Warn("cannot record the failure of the anomaly detection", "org_id", j.OrgID, "err", err)
	}
}

// maxTries is how often a day of the history is tried.
const maxTries = 3

// failed counts the failures in a row.
func (e *Engine) failed(org string, yes bool) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !yes {
		delete(e.fails, org)
		return 0
	}
	e.fails[org]++
	return e.fails[org]
}

func areaSet(areas []string) map[string]bool {
	out := map[string]bool{}
	for _, a := range areas {
		out[a] = true
	}
	return out
}

// look does one turn.
func (e *Engine) look(ctx context.Context, j job) (*result, error) {
	now := e.o.Now()
	set, err := e.o.Store.Settings(ctx, j.OrgID)
	if err != nil {
		return nil, err
	}
	known, err := e.o.Store.known(ctx, j.OrgID, now.Add(-knownFor*StepSeconds*time.Second))
	if err != nil {
		return nil, err
	}
	r := &result{job: j, settings: set, progress: progress{last: j.Last, backFrom: j.BackFrom, backDone: j.BackDone}}
	current := (now.Add(-e.o.Delay-phase(j.OrgID)).Unix())/StepSeconds - 1
	if !set.Enabled {
		e.keep(j.OrgID, nil)
		for i := range known {
			if known[i].EndedAt == nil {
				r.closed = append(r.closed, ended(&known[i], EndOff, now))
			}
		}
		r.progress.next, r.progress.last, r.progress.checked, r.progress.coverage = now.Add(time.Hour), 0, true, &Coverage{}
		return r, nil
	}
	areas := areaSet(set.Areas)
	collector := Collector{DB: e.o.DB}
	if j.Last > 0 && current-j.Last > maxCatchUp { // nobody looked for days
		r.progress.backDone, r.progress.backFrom, r.progress.last = false, 0, 0
		j.BackDone, j.BackFrom = false, 0
	}
	if !j.BackDone {
		e.keep(j.OrgID, nil)
		return r, e.readBack(ctx, collector, r, areas, current, now)
	}
	r.progress.next, r.progress.checked = e.dueAt(j.OrgID, current+1), true
	m := e.memoryOf(j.OrgID)
	if current <= j.Last && m != nil { // the settings changed
		e.reconcile(m, known, set)
		r.closed = e.unwanted(m, known, set, areas, now)
		r.progress.last = j.Last
		return r, nil
	}
	e.lag.Set(math.Max(0, now.Sub(e.dueAt(j.OrgID, current)).Seconds()))

	sc, err := e.o.DB.Scope(j.TenantID)
	if err != nil {
		return nil, err
	}
	if m == nil || m.newest != j.Last {
		if m, err = e.load(ctx, sc, known, min(j.Last, current), current); err != nil {
			return nil, err
		}
	}
	e.reconcile(m, known, set)
	r.closed = e.unwanted(m, known, set, areas, now)

	// What is new, and what came late.
	from := max(min(m.newest+1, current-rereads), current-maxCatchUp)
	got, err := collector.Collect(ctx, j.TenantID, areas, m.sites(), from, current+1)
	if err != nil {
		return nil, err
	}
	changed := m.take(got, current, e.o.MaxValues)
	if err := writePoints(ctx, e.o.Insert, j.TenantID, changed, now); err != nil {
		return nil, fmt.Errorf("writing the values: %w", err)
	}
	if f := current / hour * hour; f != m.frame {
		if err := m.loadFrame(ctx, sc, f); err != nil {
			return nil, err
		}
	}
	if !m.alive.raw(current, current).ok() {
		m.hold = settleBuckets
		if len(m.values) == 0 {
			r.progress.next = now.Add(idleEvery + phase(j.OrgID))
		}
	}
	if err := e.compare(ctx, sc, r, m, known, areas, current, now); err != nil {
		return nil, err
	}
	if m.hold > 0 {
		m.hold--
	}
	r.progress.last = current
	r.progress.coverage = m.coverage(areas, set.Muted, current, now)
	e.keep(j.OrgID, m)
	return r, nil
}

func ended(a *Anomaly, reason string, now time.Time) *Anomaly {
	at := now.UTC()
	a.EndedAt, a.EndReason = &at, reason
	return a
}

// readBack reads one day of the past from the rollups, the newest first, until four weeks are read or nothing older is there.
func (e *Engine) readBack(ctx context.Context, c Collector, r *result, areas map[string]bool, current int64, now time.Time) error {
	p := &r.progress
	if p.backFrom == 0 {
		p.backFrom, p.last = current+1, current
	}
	oldest := current - MaxLag*day - frameBefore
	to := p.backFrom
	from := max(to-backStep, oldest)
	got, err := c.Collect(ctx, r.job.TenantID, areas, nil, from, to)
	if err != nil {
		return err
	}
	if err := writePoints(ctx, e.o.Insert, r.job.TenantID, got.samples, now); err != nil {
		return err
	}
	p.backFrom = from
	p.next = now.Add(backPause)
	p.backDone = from <= oldest
	if len(got.samples) == 0 && !p.backDone {
		// A new installation has no four weeks. Is anything older there?
		older, err := c.Collect(ctx, r.job.TenantID, map[string]bool{AreaHost: areas[AreaHost], AreaService: areas[AreaService]}, nil, oldest, from)
		if err != nil {
			return err
		}
		p.backDone = len(older.samples) == 0
	}
	return nil
}

// load reads from the stored values what a process needs that has just got the organization.
func (e *Engine) load(ctx context.Context, sc *query.Scope, known []Anomaly, last, current int64) (*orgMemory, error) {
	m := &orgMemory{values: map[seriesKey]*memory{}, newest: last, hold: settleBuckets, hosts: map[Key][]string{}, skipped: map[Key]bool{}}
	m.alive = newMemory(&Signal{Kind: kindLevel}, nil)
	var err error
	if m.subjects, err = readSubjects(ctx, sc); err != nil {
		return nil, err
	}
	for k, s := range m.subjects {
		if last-s.last > forgetAfter {
			delete(m.subjects, k)
		}
	}
	m.frame = current / hour * hour
	m.alive.frame = m.frame
	err = readPoints(ctx, sc, append(lagSpans(m.frame), [2]int64{last - recentSize + 1, last + 1}), nil, func(p pointRow) {
		if v := m.value(seriesKey{p.key, p.signal}, e.o.MaxValues); v != nil {
			v.set(p.bucket, last, p.Point)
		}
	})
	if err != nil {
		return nil, err
	}
	for i := range known {
		a := &known[i]
		v := m.value(seriesKey{a.Key(), a.Signal}, e.o.MaxValues)
		if v == nil {
			continue
		}
		if a.EndedAt != nil {
			v.track.Past = append(v.track.Past, Past{Direction: a.Direction, Peak: a.Peak, Ended: a.EndedAt.Unix() / StepSeconds, Expected: a.Expected})
			continue
		}
		v.track.Active, v.track.Direction, v.track.Started, v.track.Peak, v.track.Severity = true, a.Direction, a.StartedAt.Unix()/StepSeconds, a.Peak, a.Severity
		v.track.Band = Band{Mid: a.Mid, Low: a.Low, High: a.High, midUp: a.Mid, midDown: a.Mid, seasonLow: a.Low, seasonHigh: a.High, OK: true}
	}
	return m, nil
}

// value returns the memory of a value, a new one if there is room; nil otherwise.
func (m *orgMemory) value(k seriesKey, limit int) *memory {
	if k.Key == aliveKey {
		return m.alive
	}
	if v := m.values[k]; v != nil {
		return v
	}
	s, seen := SignalNamed(k.signal), m.subjects[k.Key]
	if s == nil || seen.first == 0 {
		return nil
	}
	if len(m.values) >= limit {
		m.skipped[k.Key] = true
		return nil
	}
	v := newMemory(s, m.alive)
	v.first, v.frame, v.last = seen.first, m.frame, seen.last
	m.values[k] = v
	return v
}

func (m *orgMemory) sites() []string {
	var out []string
	for k := range m.subjects {
		if k.Area == AreaWeb && !slices.Contains(out, k.Name) {
			out = append(out, k.Name)
		}
	}
	return out
}

// take puts what was read into memory and returns what has to be written.
func (m *orgMemory) take(got *collected, current int64, limit int) []sample {
	for _, v := range m.values {
		v.advance(m.newest+1, current)
	}
	m.alive.advance(m.newest+1, current)
	before := m.newest
	m.newest = current
	clear(m.skipped)
	var out []sample
	for _, s := range got.samples {
		if s.key != aliveKey {
			seen := m.subjects[s.key]
			if seen.first == 0 {
				seen.first = s.bucket
			}
			seen.first, seen.last = min(seen.first, s.bucket), max(seen.last, s.bucket)
			m.subjects[s.key] = seen
		}
		v := m.value(seriesKey{s.key, s.signal}, limit)
		if v == nil {
			continue
		}
		if s.key != aliveKey {
			v.first = m.subjects[s.key].first
		}
		old := v.raw(s.bucket, current)
		if s.bucket <= before && old.ok() && math.Abs(float64(old.v)-s.V) <= 0.001*math.Abs(s.V) {
			continue
		}
		v.set(s.bucket, current, s.Point)
		out = append(out, s)
	}
	for k, ids := range got.hosts {
		m.hosts[k] = ids
	}
	for k, s := range m.subjects {
		if current-s.last > forgetAfter {
			delete(m.subjects, k)
			for _, g := range Signals {
				delete(m.values, seriesKey{k, g.Name})
			}
		}
	}
	return out
}

// loadFrame reads the same hour of the earlier days for the hour that begins at frame.
func (m *orgMemory) loadFrame(ctx context.Context, sc *query.Scope, frame int64) error {
	m.frame, m.alive.frame = frame, frame
	m.alive.clearDays()
	for _, v := range m.values {
		v.frame = frame
		v.clearDays()
	}
	return readPoints(ctx, sc, lagSpans(frame), nil, func(p pointRow) {
		v := m.alive
		if p.key != aliveKey {
			v = m.values[seriesKey{p.key, p.signal}]
		}
		if v != nil {
			v.set(p.bucket, m.newest, p.Point)
		}
	})
}

// reconcile takes over what people did since the last turn.
func (e *Engine) reconcile(m *orgMemory, known []Anomaly, set Settings) {
	active := map[seriesKey]bool{}
	for i := range known {
		a := &known[i]
		k := seriesKey{a.Key(), a.Signal}
		v := m.values[k]
		if a.EndedAt == nil {
			active[k] = true
			continue
		}
		if v == nil || !a.Expected {
			continue
		}
		at := a.EndedAt.Unix() / StepSeconds
		if v.track.Active && v.track.Started == a.StartedAt.Unix()/StepSeconds {
			v.track.Active = false
		}
		if i := slices.IndexFunc(v.track.Past, func(p Past) bool { return p.Direction == a.Direction && p.Ended >= at-1 && p.Ended <= at+1 }); i >= 0 {
			v.track.Past[i].Expected = true
		} else {
			v.track.Past = append(v.track.Past, Past{Direction: a.Direction, Peak: a.Peak, Ended: at, Expected: true})
		}
	}
	for k, v := range m.values {
		if v.track.Active && !active[k] {
			v.track.Active = false
		}
	}
}

func mutedBy(muted []Muted, k Key, signal string) bool {
	for i := range muted {
		if muted[i].matches(SubjectType(k.Area), k.ID(), k.Environment, signal) {
			return true
		}
	}
	return false
}

// unwanted ends what nobody wants to hear about any more.
func (e *Engine) unwanted(m *orgMemory, known []Anomaly, set Settings, areas map[string]bool, now time.Time) []*Anomaly {
	var out []*Anomaly
	for i := range known {
		a := &known[i]
		if a.EndedAt != nil {
			continue
		}
		reason := ""
		switch {
		case !areas[a.Area]:
			reason = EndOff
		case mutedBy(set.Muted, a.Key(), a.Signal):
			reason = EndExpected
		default:
			continue
		}
		if v := m.values[seriesKey{a.Key(), a.Signal}]; v != nil {
			v.track.Active = false
		}
		out = append(out, ended(a, reason, now))
	}
	return out
}

// compare looks at every value.
func (e *Engine) compare(ctx context.Context, sc *query.Scope, r *result, m *orgMemory, known []Anomaly, areas map[string]bool, b int64, now time.Time) error {
	holiday, err := e.o.Store.holidays(ctx, r.job.OrgID)
	if err != nil {
		return err
	}
	byKey := map[seriesKey]*Anomaly{}
	for i := range known {
		if known[i].EndedAt == nil {
			byKey[seriesKey{known[i].Key(), known[i].Signal}] = &known[i]
		}
	}
	type begun struct {
		k seriesKey
		v *memory
		s Step
	}
	var opens []begun
	for k, v := range m.values {
		if !areas[k.Area] || mutedBy(r.settings.Muted, k.Key, k.signal) {
			continue
		}
		st := Advance(v.signal, view{v, b}, b, Conditions{Sensitivity: r.settings.Sensitivity, First: v.first, Holiday: holiday}, &v.track, m.hold > 0)
		switch st.Kind {
		case opened:
			opens = append(opens, begun{k, v, st})
		case stays, closed:
			a := byKey[k]
			if a == nil {
				continue
			}
			if !math.IsNaN(st.Value) {
				a.Value = st.Value
			}
			if st.Band.OK && st.Kind == stays {
				a.Mid, a.Low, a.High = st.Band.Mid, st.Band.Low, st.Band.High
			}
			if st.Score >= 1 {
				a.LastSeenAt = time.Unix((b+1)*StepSeconds, 0).UTC()
			}
			a.Peak, a.Severity = v.track.Peak, v.track.Severity
			if st.Kind == closed {
				r.closed = append(r.closed, ended(a, st.Reason, now))
			} else {
				r.updated = append(r.updated, a)
			}
		}
	}
	if len(opens) == 0 && len(r.updated) == 0 {
		return nil
	}
	if r.routing, err = e.o.Store.alerts.ChangeRouting(ctx, r.job.OrgID); err != nil {
		return err
	}
	if len(opens) == 0 {
		return nil
	}
	slices.SortFunc(opens, func(a, b begun) int { // the same order every time
		return slices.Compare([]string{a.k.Area, a.k.Name, a.k.Namespace, a.k.Environment, a.k.signal}, []string{b.k.Area, b.k.Name, b.k.Namespace, b.k.Environment, b.k.signal})
	})
	rel, err := loadRelations(ctx, sc, now)
	if err != nil {
		return err
	}
	if m.names, err = hostNames(ctx, sc); err != nil {
		return err
	}
	mutes, err := e.o.Store.alerts.ActiveMutes(ctx, r.job.OrgID, now)
	if err != nil {
		return err
	}
	for _, o := range opens {
		a := &Anomaly{ID: newID(), Area: o.k.Area, Subject: Subject{Type: SubjectType(o.k.Area), ID: o.k.ID(), Name: o.k.ID(), Environment: o.k.Environment}, Namespace: o.k.Namespace,
			Signal: o.k.signal, Direction: o.v.track.Direction, Severity: o.s.Severity, Unit: o.v.signal.Unit, Value: o.s.Value, Peak: o.s.Value, Mid: o.s.Band.Mid, Low: o.s.Band.Low, High: o.s.Band.High,
			StartedAt: time.Unix(o.v.track.Started*StepSeconds, 0).UTC(), DetectedAt: now.UTC(), hosts: m.hosts[o.k.Key], Why: why(&o.s)}
		if n := m.names[o.k.Name]; o.k.Area == AreaHost && n != "" {
			a.Subject.Name = n
		}
		// During a maintenance window, and when it is the host that went silent, this is not a story of its own. It is looked at again in five minutes.
		if alert.MatchingMute(mutes, "", labelsOf(a), now) != nil || o.s.Stopped && m.silentHosts(rel.hostsOf(a), b) {
			o.v.track.postpone()
			continue
		}
		r.opened = append(r.opened, a)
	}
	if len(r.opened) == 0 {
		return nil
	}
	var active []Anomaly
	for _, a := range r.updated {
		active = append(active, *a)
	}
	rel.assign(r.opened, active, now)
	return e.deployments(ctx, sc, r.opened, rel)
}

func why(s *Step) []string {
	out := []string{s.Band.Basis, "sudden"}
	if s.Stopped {
		out = append(out, "stopped")
	}
	if s.Severity == SeverityCritical {
		out = append(out, "busy")
	}
	return out
}

// silentHosts reports whether none of the hosts sends anything: their own alert says that.
func (m *orgMemory) silentHosts(ids []string, b int64) bool {
	silent := false
	for _, id := range ids {
		v := m.values[seriesKey{Key{AreaHost, id, "", ""}, "memory"}]
		if v == nil {
			continue
		}
		if v.raw(b, b).ok() {
			return false
		}
		silent = true
	}
	return silent
}

// deployments finds what was deployed shortly before.
func (e *Engine) deployments(ctx context.Context, sc *query.Scope, opened []*Anomaly, rel *relations) error {
	from, to := opened[0].StartedAt, opened[0].StartedAt
	services := map[hostdeploy.Service]bool{}
	of := make([][]hostdeploy.Service, len(opened))
	for i, a := range opened {
		if a.StartedAt.Before(from) {
			from = a.StartedAt
		}
		if a.StartedAt.After(to) {
			to = a.StartedAt
		}
		k := a.Key()
		switch a.Area {
		case AreaService, AreaWeb:
			of[i] = append(of[i], hostdeploy.Service{Name: k.Name, Namespace: k.Namespace, Environment: k.Environment})
		case AreaHost:
			for s, ids := range rel.hosts {
				if slices.Contains(ids, k.Name) {
					of[i] = append(of[i], hostdeploy.Service{Name: s.Name, Namespace: s.Namespace, Environment: s.Environment})
				}
			}
		}
		for s := range rel.hosts { // the program of a service, and what a site calls
			if a.Area == AreaLog && s.Name == k.Name || a.Area == AreaWeb && rel.calls[[2]string{k.Name, s.Name}] {
				of[i] = append(of[i], hostdeploy.Service{Name: s.Name, Namespace: s.Namespace, Environment: s.Environment})
			}
		}
		for _, s := range of[i] {
			services[s] = true
		}
	}
	list := make([]hostdeploy.Service, 0, len(services))
	for s := range services {
		list = append(list, s)
	}
	if len(list) == 0 {
		return nil
	}
	const before = 45 * time.Minute
	found, err := hostdeploy.Of(ctx, sc, list[:min(len(list), 50)], from.Add(-before), to.Add(StepSeconds*time.Second))
	if err != nil {
		return err
	}
	for i, a := range opened {
		for _, d := range found { // oldest first: the last one counts
			if !slices.Contains(of[i], hostdeploy.Service{Name: d.Service, Namespace: d.Namespace, Environment: d.Environment}) ||
				d.Time.Before(a.StartedAt.Add(-before)) || d.Time.After(a.StartedAt.Add(StepSeconds*time.Second)) {
				continue
			}
			if a.Deployment == nil {
				a.Why = append(a.Why, "after_deployment")
			}
			a.Deployment = &notify.ChangeDeployment{Service: d.Service, Version: d.Version, PreviousVersion: d.PreviousVersion, At: d.Time.UTC().Format(time.RFC3339)}
		}
	}
	return nil
}

// coverage counts the subjects.
func (m *orgMemory) coverage(areas map[string]bool, muted []Muted, b int64, now time.Time) *Coverage {
	c := &Coverage{Skipped: len(m.skipped)}
	subjects := map[Key]int64{}
	for k, v := range m.values {
		if areas[k.Area] && !mutedBy(muted, k.Key, k.signal) {
			subjects[k.Key] = v.first
		}
	}
	for _, first := range subjects {
		c.Watched++
		if b-first < LearnBuckets {
			c.Learning++
			if at := time.Unix((first+LearnBuckets)*StepSeconds, 0).UTC(); c.LearningUntil == nil || at.After(*c.LearningUntil) {
				c.LearningUntil = &at
			}
		}
	}
	return c
}
