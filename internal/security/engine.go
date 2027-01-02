package security

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/api/query"
)

// Streams.
const (
	StreamBuiltin = "builtin"
	StreamCustom  = "custom"
)

// How the engine reads (docs/contracts/security.md §5). Every record is evaluated at least once, and evaluating it again changes
// nothing (Observation.EventKey), so each of these may overlap:
//
//   - the live scan reads what is new, and again the last few minutes, because most records arrive seconds late;
//   - the sweep compares how many records every ten minutes hold with how many they held when they were last evaluated, and evaluates
//     those that changed again. It finds what an agent sent hours later, whenever that is.
const (
	streamLease   = 2 * time.Minute
	runTimeout    = 100 * time.Second // below the lease: a run that lost it has already stopped
	scanOverlap   = 3 * time.Minute
	maxScanChunk  = time.Hour
	minScanChunk  = 10 * time.Second
	pageSize      = 5000
	maxLivePages  = 10
	bucketStep    = 10 * time.Minute
	recentSweep   = 5 * time.Minute
	recentHorizon = 2 * time.Hour
	fullSweep     = time.Hour
	fullHorizon   = 72 * time.Hour
	maxSweep      = 36 // buckets per run
	maxLogAge     = 14 * 24 * time.Hour
	maxPreceding  = 2000
	streamsAtOnce = 4
)

// EngineOptions configure an Engine.
type EngineOptions struct {
	Instance string
	// RulesDisabled leaves only the store's timed work: expiring exceptions, digests, overdue scans.
	RulesDisabled bool
	// Interval between two evaluations of an organization.
	Interval time.Duration
	// Delay keeps the live scan behind now, so that most records have arrived.
	Delay time.Duration
	// Sensor reads what openlog-security-agent sent; nil = its events are not evaluated.
	Sensor SensorReader
	// Vulns reads the vulnerable packages; nil = they raise no findings.
	Vulns VulnReader
	// Libraries reads the vulnerable libraries of applications; nil = they raise no findings (exploited.go).
	Libraries LibraryReader
	// Images reads which container images run; nil = their origin is not checked.
	Images ImageReader
	// Context reads what else is known about an event when its finding opens; nil = findings have what the event itself says.
	Context ContextReader
	// Addresses looks up public addresses; nil = nothing is looked up or downloaded.
	Addresses *AddressBook
	// OS reads the operating systems of the hosts; nil = one whose support has ended raises no finding.
	OS OSReader
	// SystemLogs reads which hosts send their system log; nil = one that does not raises no finding (system_log.go).
	SystemLogs SystemLogReader
	// Ports reads the listening ports of the hosts; nil = a new one raises no finding (ports.go).
	Ports PortReader
	// Exposure asks which ports the internet reaches, of the addresses that PublicAddresses reads; nil = nobody is asked (exposure.go).
	Exposure        *ExposureIndex
	PublicAddresses ExposureReader
	// Machines reads what hosts say about their networks; nil = nobody looks for machines without an agent (machines.go).
	Machines MachineReader
	// Deployments finds the deployments of the services on a host; nil = changes are not labelled.
	Deployments DeploymentFinder
	Log         *slog.Logger
	Registerer  prometheus.Registerer
	Now         func() time.Time
}

// Engine evaluates detection rules over the logs and does the store's timed work.
type Engine struct {
	store *Store
	logs  LogReader
	o     EngineOptions

	mu     sync.Mutex
	chunks map[string]time.Duration // stream key -> how much to read at once, smaller after a query that was too large

	vulnsAt map[string]time.Time // organization -> when its packages were last looked at
	osAt    map[string]time.Time // organization -> when its operating systems were
	// systemLogAt is when it was last looked at whose system log arrives.
	systemLogAt map[string]time.Time
	// channelsAt is when it was last looked at whether anybody is told.
	channelsAt map[string]time.Time
	// learned is what was connected to while learning (outbound_learned.go).
	learned map[string]*learnedOutbound
	// portsAt is when its listening ports were.
	portsAt map[string]time.Time
	taskAt  map[string]time.Time // task/organization -> its last success (exploited.go)
	// originAt and imagesAt are when the origin of what it runs was last judged, and its containers were last read (origin.go).
	originAt, imagesAt map[string]time.Time

	sensorSeen seenSet

	notifier *notifier

	cRuns       *prometheus.CounterVec
	cSensorRuns *prometheus.CounterVec
	cFindings   *prometheus.CounterVec
	hLag        prometheus.Histogram
}

// NewEngine creates an engine.
func NewEngine(store *Store, logs LogReader, o EngineOptions) *Engine {
	if o.Interval <= 0 {
		o.Interval = time.Minute
	}
	if o.Delay <= 0 {
		o.Delay = 15 * time.Second
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	e := &Engine{store: store, logs: logs, o: o, chunks: map[string]time.Duration{}, vulnsAt: map[string]time.Time{}, osAt: map[string]time.Time{}, systemLogAt: map[string]time.Time{}, portsAt: map[string]time.Time{}, learned: map[string]*learnedOutbound{}, channelsAt: map[string]time.Time{}, taskAt: map[string]time.Time{},
		originAt: map[string]time.Time{}, imagesAt: map[string]time.Time{},
		cRuns: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_rule_runs_total",
			Help: "Evaluations of an organization's security rules by result."}, []string{"result"}),
		cSensorRuns: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_sensor_runs_total",
			Help: "Evaluations of an organization's security sensor events and host states by result."}, []string{"result"}),
		cFindings: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_findings_total",
			Help: "Security findings opened or reopened by the log rules."}, []string{"change"}),
		hLag: prometheus.NewHistogram(prometheus.HistogramOpts{Name: "openlog_security_rule_lag_seconds",
			Help: "How far behind now an organization's logs were evaluated.", Buckets: prometheus.ExponentialBuckets(10, 2, 12)}),
	}
	e.notifier = &notifier{store: store, reader: o.Context, addresses: o.Addresses, instance: o.Instance, wait: noticeWait, log: o.Log}
	if o.Registerer != nil {
		o.Registerer.MustRegister(e.cRuns, e.cSensorRuns, e.cFindings, e.hLag)
	}
	return e
}

// Run works until ctx is done. Any number of engines may run: the database hands each stream to one of them.
func (e *Engine) Run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Add(1)
	// On its own: a message must not wait for an organization with many logs.
	go func() { defer wg.Done(); e.notifier.run(ctx) }()
	if e.o.Addresses != nil {
		wg.Add(1)
		go func() { defer wg.Done(); e.syncLists(ctx) }()
	}
	if e.o.Exposure != nil {
		wg.Add(1)
		go func() { defer wg.Done(); e.runExposure(ctx) }()
	}
	var lastTimed time.Time
	for ctx.Err() == nil {
		if now := e.o.Now(); now.Sub(lastTimed) >= time.Minute {
			lastTimed = now
			e.timedWork(ctx)
		}
		var (
			n   int
			err error
		)
		if !e.o.RulesDisabled {
			n, err = e.RunOnce(ctx)
		}
		if err != nil && ctx.Err() == nil {
			e.o.Log.Warn("security rules round failed", "err", err)
		}
		if !e.o.RulesDisabled {
			var m int
			m, err = e.RunSensorOnce(ctx)
			n += m
		}
		if err != nil && ctx.Err() == nil {
			e.o.Log.Warn("security rules round failed", "err", err)
		}
		if n > 0 && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}

// syncLists keeps the public lists of bad addresses up to date. A download can take a while, which nothing else waits for.
func (e *Engine) syncLists(ctx context.Context) {
	for ctx.Err() == nil {
		if err := e.o.Addresses.SyncLists(ctx); err != nil && ctx.Err() == nil {
			e.o.Log.Warn("cannot update the lists of bad addresses", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Minute):
		}
	}
}

func (e *Engine) timedWork(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	if n, err := e.store.ExpireExceptions(ctx); err != nil {
		e.o.Log.Warn("cannot expire security exceptions", "err", err)
	} else if n > 0 {
		e.o.Log.Info("security exceptions expired; their findings are open again", "findings", n)
	}
	for name, fn := range map[string]func(context.Context) error{"overdue scans": e.store.SweepScans,
		"stopped scanners": func(ctx context.Context) error { return e.store.SweepScanJobs(ctx, "") }, "digests": e.store.SendDigests, "pruning": e.store.Prune,
		"channels of security messages": e.store.rememberChannels, "deployments": e.labelDeployments, "machines without an agent": e.machines} {
		if err := fn(ctx); err != nil && ctx.Err() == nil {
			e.o.Log.Warn("security maintenance failed", "task", name, "err", err)
		}
	}
}

// RunOnce evaluates the streams that are due and returns how many there were.
func (e *Engine) RunOnce(ctx context.Context) (int, error) {
	due, err := e.store.claimStreams(ctx, e.o.Instance, streamsAtOnce)
	if err != nil {
		return 0, err
	}
	watches, err := e.store.claimDatabaseStreams(ctx, e.o.Instance, streamsAtOnce)
	if err != nil {
		return 0, err
	}
	due = append(due, watches...)
	var wg sync.WaitGroup
	for _, st := range due {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A run that started finishes during shutdown; its time is bounded.
			rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), runTimeout)
			defer cancel()
			e.runStream(rctx, st)
		}()
	}
	wg.Wait()
	return len(due), nil
}

// stream is a claimed row of security_rule_streams.
type stream struct {
	OrgID, TenantID, Name     string
	Cursor                    time.Time // zero = never ran
	Behind                    bool
	StartedAt                 time.Time
	LastRecentSweep, LastFull time.Time
}

func (st *stream) key() string { return st.OrgID + "/" + st.Name }

// streamTable is where the positions of a stream are kept.
func streamTable(name string) string {
	if name == StreamDatabase {
		return "security_database_streams"
	}
	return "security_rule_streams"
}

func (e *Engine) runStream(ctx context.Context, st stream) {
	next := st
	msg, err := e.evaluate(ctx, st, &next)
	result := "ok"
	if err != nil {
		result, msg = "error", err.Error()
		e.o.Log.Warn("security rules evaluation failed", "org_id", st.OrgID, "stream", st.Name, "err", err)
	}
	if !next.Cursor.IsZero() {
		e.hLag.Observe(max(0, e.o.Now().Sub(next.Cursor).Seconds()))
	}
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	wait := e.o.Interval
	if next.Behind && err == nil {
		wait = 0
	}
	if err := e.store.finishStream(fctx, e.o.Instance, &next, wait, Clean(msg, 2000)); err != nil {
		result = "lease_lost"
		e.o.Log.Warn("cannot record security rules evaluation", "org_id", st.OrgID, "stream", st.Name, "err", err)
	}
	e.cRuns.WithLabelValues(result).Inc()
}

// evaluate advances next as far as it got; what is in next is true even when an error follows.
func (e *Engine) evaluate(ctx context.Context, st stream, next *stream) (string, error) {
	var (
		rules []*Rule
		msg   string
		watch *watchRun
		err   error
	)
	if st.Name == StreamDatabase {
		var checks []Check
		if checks, err = e.store.activeWatches(ctx, st.OrgID); err == nil && len(checks) > 0 {
			watch = newWatchRun(checks)
			rules, err = e.store.databaseRules(ctx, st.OrgID)
		}
	} else {
		rules, msg, err = e.store.activeRules(ctx, st.OrgID, st.Name)
		rules = logRules(rules)
	}
	if err != nil {
		return "", err
	}
	now := e.o.Now().UTC()
	end := now.Add(-e.o.Delay).Truncate(time.Microsecond) // what PostgreSQL keeps of the cursor
	if st.Cursor.IsZero() || len(rules) == 0 && watch == nil {
		// Rules apply from the moment they are switched on, not to what was logged before.
		next.Cursor, next.Behind = later(end, st.Cursor), false
		next.StartedAt = later(end, st.StartedAt)
		return msg, nil
	}
	ev := &evaluation{e: e, st: &st, rules: rules, watch: watch}
	if err := ev.prepare(ctx, st.Cursor); err != nil {
		return msg, err
	}
	if err := e.live(ctx, ev, &st, next, end); err != nil {
		return msg, err
	}
	if next.Behind {
		return msg, nil // the live scan comes first
	}
	return msg, e.sweep(ctx, ev, &st, next, now)
}

func (e *Engine) live(ctx context.Context, ev *evaluation, st, next *stream, end time.Time) error {
	if !end.After(st.Cursor) {
		return nil
	}
	from := st.Cursor
	if oldest := end.Add(-maxLogAge); from.Before(oldest) {
		from = oldest // older logs no longer exist
	}
	chunk := e.chunk(st.key(), 0)
	to := end
	if to.Sub(from) > chunk {
		to = from.Add(chunk)
	}
	start := from
	if !st.Behind {
		start = later(from.Add(-scanOverlap), st.StartedAt)
	}
	reached, err := ev.scan(ctx, start, to, maxLivePages)
	if err != nil {
		if tooLarge(err) {
			e.chunk(st.key(), -1)
		}
		return err
	}
	e.chunk(st.key(), 1)
	next.Cursor = later(reached, st.Cursor)
	next.Behind = reached.Before(end)
	return nil
}

// chunk returns how much time to read at once; dir -1 halves it and 1 doubles it back.
func (e *Engine) chunk(key string, dir int) time.Duration {
	e.mu.Lock()
	defer e.mu.Unlock()
	c, ok := e.chunks[key]
	if !ok {
		c = maxScanChunk
	}
	switch dir {
	case -1:
		c = max(c/2, minScanChunk)
	case 1:
		c = min(c*2, maxScanChunk)
	}
	e.chunks[key] = c
	return c
}

func tooLarge(err error) bool {
	var le *query.LimitError
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &le)
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// sweep evaluates again what has changed since it was evaluated.
func (e *Engine) sweep(ctx context.Context, ev *evaluation, st, next *stream, now time.Time) error {
	horizon, full := recentHorizon, false
	switch {
	case now.Sub(st.LastFull) >= fullSweep:
		horizon, full = fullHorizon, true
	case now.Sub(st.LastRecentSweep) < recentSweep:
		return nil
	}
	if st.Name == StreamBuiltin {
		if err := e.noteHosts(ctx, st, now); err != nil {
			e.o.Log.Warn("cannot note since when hosts send their log", "org_id", st.OrgID, "err", err) // late logs must not wait for it
		}
	}
	// Only whole steps that the live scan has passed, and nothing from before the rules were switched on.
	to := next.Cursor.Add(-scanOverlap).Truncate(bucketStep)
	from := later(now.Add(-horizon), st.StartedAt).Truncate(bucketStep)
	done := true
	if to.After(from) {
		// Counted before they are read: a record that arrives in between makes the count wrong, and the step is read once more.
		counts, err := e.logs.Counts(ctx, st.TenantID, from, to, bucketStep)
		if err != nil {
			return fmt.Errorf("count logs: %w", err)
		}
		known, err := e.store.scanBuckets(ctx, st, from)
		if err != nil {
			return err
		}
		var changed []time.Time
		for b, n := range counts {
			if known[b] != n {
				changed = append(changed, b)
			}
		}
		slices.SortFunc(changed, func(a, b time.Time) int { return b.Compare(a) }) // newest first
		if len(changed) > maxSweep {
			changed, done = changed[:maxSweep], false
		}
		for _, b := range changed {
			// A late failure in this step can complete a sequence that ends after it.
			if err := ev.scanAll(ctx, later(b, st.StartedAt), b.Add(bucketStep+ev.span)); err != nil {
				return fmt.Errorf("late logs of %s: %w", b.Format(time.RFC3339), err)
			}
			if err := e.store.saveBucket(ctx, st, b, counts[b]); err != nil {
				return err
			}
		}
	}
	if !done {
		return nil // continues with the next run
	}
	next.LastRecentSweep = now
	if full {
		next.LastFull = now
	}
	return nil
}

// evaluation applies one set of rules to one organization's logs.
type evaluation struct {
	e        *Engine
	st       *stream
	rules    []*Rule
	keywords []string
	span     time.Duration // the longest correlation
	// activated is when each learning rule was switched on for this organization.
	activated map[string]time.Time
	// decoys are the names of the decoy SSH accounts.
	decoys []string
	// knows is what is expected, which rules are strict and where a person ended the learning (learning.go).
	knows *knowledge
	// watch is set for the stream of the database watches, whose lines are read by database_watch.go.
	watch *watchRun
	// dry: nothing is written (rule_preview.go).
	dry bool
}

func (ev *evaluation) prepare(ctx context.Context, activation time.Time) error {
	var learning []string
	for _, r := range ev.rules {
		ev.keywords = append(ev.keywords, r.keywords...)
		if r.Correlate != nil {
			ev.span = max(ev.span, r.Correlate.Within)
		}
		if r.Learn != nil {
			learning = append(learning, r.ID)
		}
	}
	if ev.watch != nil {
		ev.keywords = ev.watch.keywords()
	}
	slices.Sort(ev.keywords)
	ev.keywords = slices.Compact(ev.keywords)
	var err error
	if ev.decoys, err = ev.e.store.decoyUsers(ctx, ev.st.OrgID); err != nil {
		return err
	}
	if ev.activated, err = ev.e.store.learningSince(ctx, ev.st.OrgID, learning, activation); err != nil || len(learning) == 0 {
		return err
	}
	ev.knows, err = ev.e.store.knowledge(ctx, ev.st.OrgID)
	return err
}

// scan evaluates [from, to) up to maxPages pages and returns how far it got.
func (ev *evaluation) scan(ctx context.Context, from, to time.Time, maxPages int) (time.Time, error) {
	var pos Position
	for page := 0; page < maxPages || maxPages == 0; page++ {
		q := PageQuery{Keywords: ev.keywords, SystemFilesOnly: ev.st.Name == StreamBuiltin, From: from, To: to, After: pos, Limit: pageSize}
		if ev.watch != nil {
			q.HostIDs, q.Containers = ev.watch.hosts, ev.watch.container
		}
		recs, after, err := ev.e.logs.Page(ctx, ev.st.TenantID, q)
		if err != nil {
			return from, err
		}
		if err := ev.apply(ctx, recs); err != nil {
			return from, err
		}
		if len(recs) < pageSize {
			return to, nil
		}
		pos = after
	}
	// Records of the same instant may be left, so the next run starts at it and not after it. Should one instant hold more than a run
	// reads, going past it is the only way on; the sweep, which has no limit, reads it again.
	if at := pos.At.Truncate(time.Microsecond); at.After(from) {
		return at, nil
	}
	return from.Add(time.Microsecond), nil
}

func (ev *evaluation) scanAll(ctx context.Context, from, to time.Time) error {
	_, err := ev.scan(ctx, from, to, 0)
	return err
}

// hit is an event that matched a rule.
type hit struct {
	rule   *Rule
	event  *Event
	fields map[string]string
	// lapsed is when the last entry that expected this had ended; zero = there was none.
	lapsed time.Time
}

// apply evaluates one page and stores what it found.
func (ev *evaluation) apply(ctx context.Context, recs []LogRecord) error {
	if ev.watch != nil {
		if err := ev.observe(ctx, ev.watch.hits(recs, ev.rules)); err != nil {
			return err
		}
		return ev.e.store.saveWatchLines(ctx, ev.st.OrgID, ev.watch)
	}
	hits, err := ev.match(ctx, recs, nil)
	if err != nil {
		return err
	}
	if hits, _, err = ev.sift(ctx, hits); err != nil || len(hits) == 0 {
		return err
	}
	hits, used := ev.unexpected(hits)
	if err := ev.e.store.saveExpectedUse(ctx, used); err != nil {
		return err
	}
	learned, err := ev.learn(ctx, hits)
	if err != nil {
		return err
	}
	obs := make([]Observation, 0, len(hits))
	for _, h := range hits {
		if strict := ev.strict(h); strict != nil {
			o := h.observation()
			h.makeStrict(&o, strict)
			o.NoReopen = !learned.isNew(h)
			o.HostVerified = h.event.Verified
			obs = append(obs, o)
			continue
		}
		if h.rule.Learn != nil && !learned.isNew(h) && (!learned.reported(h) || learned.beforeRemoval(h)) {
			continue
		}
		o := h.observation()
		// A source that was reported once is known: more logins from it update an open finding and do not reopen a closed one.
		o.KeepResolved = h.rule.Learn != nil && !learned.isNew(h)
		o.HostVerified = h.event.Verified // recorded with the line itself
		obs = append(obs, o)
	}
	if err := ev.observe(ctx, obs); err != nil {
		return err
	}
	// After the findings: a crash in between repeats them, which changes nothing. The other way round it would lose them.
	return ev.e.store.saveBaselines(ctx, ev.st.OrgID, learned.updates, learned.itemUpdates)
}

// match finds the events of a page that match a rule. missed, when set, is given those that match none.
func (ev *evaluation) match(ctx context.Context, recs []LogRecord, missed func(*Event)) ([]hit, error) {
	listed, err := ev.e.store.listedKind(ctx)
	if err != nil {
		return nil, err
	}
	var hits []hit
	for i := range recs {
		e := ParseEvent(recs[i])
		e.listed, e.decoys = listed, ev.decoys
		before := len(hits)
		for _, r := range ev.rules {
			if fields, ok := r.Match(&e); ok {
				hits = append(hits, hit{rule: r, event: &e, fields: fields})
			}
		}
		if missed != nil && len(hits) == before {
			missed(&e)
		}
	}
	return hits, nil
}

// sift leaves out what openlog's own scanner caused, and then the hits that not enough other events came before. scans counts the first.
func (ev *evaluation) sift(ctx context.Context, hits []hit) (kept []hit, scans int, err error) {
	guard, err := ev.scanGuard(ctx, hits)
	if err != nil {
		return nil, 0, err
	}
	rest, err := guard.withoutScans(ctx, hits)
	if err != nil {
		return nil, 0, err
	}
	kept, err = ev.correlate(ctx, rest, guard)
	return kept, len(hits) - len(rest), err
}

// unexpected leaves out what an administrator expects, and says when each entry was last used.
func (ev *evaluation) unexpected(hits []hit) ([]hit, map[string]time.Time) {
	out, used := make([]hit, 0, len(hits)), map[string]time.Time{}
	for _, h := range hits {
		if h.rule.Expected != nil {
			id, lapsed := ev.knows.expected.find(h.fact(), h.event.At)
			if id != "" {
				used[id] = later(used[id], h.event.At)
				continue
			}
			h.lapsed = lapsed
		}
		out = append(out, h)
	}
	return out, used
}

func (ev *evaluation) strict(h hit) *strictMode {
	if h.rule.Expected == nil {
		return nil
	}
	return ev.knows.strictFor(h.rule, h.event.At)
}

// makeStrict turns what the rule would say about a new value into what it says in strict mode: one finding a day for the same thing.
func (h *hit) makeStrict(o *Observation, m *strictMode) {
	o.Title = fill(h.rule.Expected.FindingTitle, h.fields)
	o.Item = Clean(o.Item, 900) + " on " + h.event.At.UTC().Format(time.DateOnly)
	o.Severity = orDefault(m.severity, o.Severity)
}

func (ev *evaluation) observe(ctx context.Context, obs []Observation) error {
	for start := 0; start < len(obs); start += MaxFindingsPerWrite {
		res, err := ev.e.store.Observe(ctx, ev.st.OrgID, obs[start:min(start+MaxFindingsPerWrite, len(obs))])
		if err != nil {
			return err
		}
		ev.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		ev.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	return nil
}

func (h *hit) observation() Observation {
	r, e := h.rule, h.event
	attrs := map[string]string{"program": e.Program, "log.source": e.Fields["source"]}
	if e.Verified != nil {
		attrs["host.verified"] = strconv.FormatBool(*e.Verified) // of this sample; the finding shows that of the newest one
	}
	for _, k := range []string{"pid", "file.path", "syslog.host"} {
		if v := e.Fields[k]; v != "" {
			attrs[k] = v
		}
	}
	for k, v := range h.fields {
		if _, std := e.Fields[k]; !std && v != "" {
			attrs[k] = v
		}
	}
	about := logContext(e, h.fields)
	return Observation{Source: SourceRules, RuleID: r.ID, Kind: KindEvent, Severity: r.Severity, Title: fill(r.FindingTitle, h.fields),
		Description: r.Description, Remediation: r.Remediation, References: r.References,
		Subject: Subject{Type: SubjectHost, ID: e.HostID, Name: e.HostName}, Item: Clean(fill(r.Item, h.fields), 1000), ObservedAt: e.At, EventKey: e.key,
		Evidence: []Evidence{{At: e.At, Text: e.Raw, Attributes: attrs}}, Context: about, Links: eventLinks("", e.HostID, about), Phase: r.phase(h.fields)}
}

// scanGuard knows when the hosts of hits were being scanned, as far back as a correlation looks.
func (ev *evaluation) scanGuard(ctx context.Context, hits []hit) (*scanGuard, error) {
	if len(hits) == 0 {
		return &scanGuard{}, nil
	}
	var hosts []string
	from, to := hits[0].event.At, hits[0].event.At
	for _, h := range hits {
		if !slices.Contains(hosts, h.event.HostID) {
			hosts = append(hosts, h.event.HostID)
		}
		if h.event.At.Before(from) {
			from = h.event.At
		}
		to = later(to, h.event.At)
	}
	g, err := ev.e.store.newScanGuard(ctx, ev.st.OrgID, hosts, from.Add(-ev.span), to)
	if g != nil {
		g.dry = ev.dry
	}
	return g, err
}

// withoutScans leaves out the hits that openlog's own scanner caused.
func (g *scanGuard) withoutScans(ctx context.Context, hits []hit) ([]hit, error) {
	var mine []suppressible
	for _, h := range hits {
		if x, ok := g.explains(h.event, h.rule.ID); ok {
			mine = append(mine, x)
		}
	}
	excused, err := g.suppress(ctx, mine)
	if err != nil || len(excused) == 0 {
		return hits, err
	}
	return slices.DeleteFunc(slices.Clone(hits), func(h hit) bool { return excused[h.event.key] }), nil
}

// enoughBefore reports whether enough events came before h that openlog's own scanner did not cause.
func (g *scanGuard) enoughBefore(ctx context.Context, h hit, before []Event) (bool, error) {
	c := h.rule.Correlate
	if h.rule.countBefore(h.event, h.fields, before) < c.Count {
		return false, nil
	}
	var mine []suppressible
	for i := range before {
		if x, ok := g.explains(&before[i], h.rule.ID); ok {
			mine = append(mine, x)
		}
	}
	excused, err := g.suppress(ctx, mine)
	if err != nil || len(excused) == 0 {
		return err == nil, err
	}
	rest := slices.DeleteFunc(slices.Clone(before), func(e Event) bool { return excused[e.key] })
	return h.rule.countBefore(h.event, h.fields, rest) >= c.Count, nil
}

// correlate keeps the hits that enough other events came before.
func (ev *evaluation) correlate(ctx context.Context, hits []hit, guard *scanGuard) ([]hit, error) {
	type key struct{ rule, host, values string }
	groups := map[key][]hit{}
	var order []key
	out := hits[:0:0]
	for _, h := range hits {
		if h.rule.Correlate == nil {
			out = append(out, h)
			continue
		}
		k := key{h.rule.ID, h.event.HostID, strings.Join(sameValues(h), "\x00")}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], h)
	}
	for _, k := range order {
		g := groups[k]
		c := g[0].rule.Correlate
		first, last := g[0].event.At, g[0].event.At
		for _, h := range g {
			if h.event.At.Before(first) {
				first = h.event.At
			}
			last = later(last, h.event.At)
		}
		read := func(from, to time.Time) ([]Event, error) { return ev.preceding(ctx, g[0], from, to) }
		before, err := read(first.Add(-c.Within), last)
		if err != nil {
			return nil, err
		}
		for _, h := range g {
			mine := before
			// The newest ones were read; an earlier hit needs its own.
			if len(before) == maxPreceding && h.rule.countBefore(h.event, h.fields, before) < c.Count {
				if mine, err = read(h.event.At.Add(-c.Within), h.event.At); err != nil {
					return nil, err
				}
			}
			ok, err := guard.enoughBefore(ctx, h, mine)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, h)
			}
		}
	}
	return out, nil
}

// preceding reads what the correlation of a hit may count.
func (ev *evaluation) preceding(ctx context.Context, h hit, from, to time.Time) ([]Event, error) {
	recs, err := ev.e.logs.Preceding(ctx, ev.st.TenantID, h.event.HostID, h.rule.Correlate.keywords, sameValues(h), from, to, maxPreceding)
	events := make([]Event, len(recs))
	for i := range recs {
		events[i] = ParseEvent(recs[i])
	}
	return events, err
}

func sameValues(h hit) []string {
	out := make([]string, len(h.rule.Correlate.Same))
	for i, f := range h.rule.Correlate.Same {
		out[i] = h.fields[f]
	}
	return out
}

// baselineKey is one value of one rule on one host.
type baselineKey struct{ rule, host, value string }

type baseline struct {
	first, last time.Time
	reported    bool
	forgotten   *time.Time // a person removed it (learning.go)
}

// seen is b after it was seen once more.
func (b baseline) seen(known bool, at time.Time, reported bool) baseline {
	if !known || at.Before(b.first) {
		b.first = at
	}
	b.last = later(b.last, at)
	b.reported = b.reported || reported
	return b
}

// learnResult says what the learning rules know after a page.
type learnResult struct {
	fresh   map[*Event]map[string]bool // hits whose value is new, by rule
	known   map[baselineKey]baseline
	updates map[baselineKey]baseline
	// items are who stands behind the values.
	items, itemUpdates map[itemKey]learnedItem
}

func (l *learnResult) isNew(h hit) bool { return l.fresh[h.event][h.rule.ID] }
func (l *learnResult) reported(h hit) bool {
	return l.known[h.baselineKey()].reported
}

// beforeRemoval reports whether the hit is from before a person removed its value. Logs are read more than once, and what was known then does not
// belong to the finding about what came after.
func (l *learnResult) beforeRemoval(h hit) bool {
	for _, at := range []*time.Time{l.known[h.baselineKey()].forgotten, l.items[h.itemKey()].forgotten} {
		if at != nil && h.event.At.Before(*at) {
			return true
		}
	}
	return false
}

func (h *hit) baselineKey() baselineKey {
	return baselineKey{h.rule.ID, h.event.HostID, orDefault(Clean(fill(h.rule.Learn.Value, h.fields), 500), "-")}
}

// learn decides for every hit of a learning rule whether its value is known, still being learned or new.
func (ev *evaluation) learn(ctx context.Context, hits []hit) (*learnResult, error) {
	res := &learnResult{fresh: map[*Event]map[string]bool{}, known: map[baselineKey]baseline{}, updates: map[baselineKey]baseline{},
		itemUpdates: map[itemKey]learnedItem{}}
	var (
		hosts []string
		keys  []baselineKey
		items []itemKey
	)
	for i := range hits {
		if hits[i].rule.Learn != nil {
			hosts = append(hosts, hits[i].event.HostID)
			keys, items = append(keys, hits[i].baselineKey()), append(items, hits[i].itemKey())
		}
	}
	if len(keys) == 0 {
		return res, nil
	}
	slices.Sort(hosts)
	hosts = slices.Compact(hosts)
	since, err := ev.hostsSince(ctx, hosts)
	if err != nil {
		return nil, err
	}
	if res.known, err = ev.e.store.baselines(ctx, ev.st.OrgID, keys); err != nil {
		return nil, err
	}
	if res.items, err = ev.e.store.learnedItems(ctx, ev.st.OrgID, items); err != nil {
		return nil, err
	}
	bound, err := ev.e.store.boundHosts(ctx, ev.st.OrgID, hosts)
	if err != nil {
		return nil, err
	}
	ordered := make([]hit, 0, len(keys))
	for _, h := range hits {
		if h.rule.Learn != nil {
			ordered = append(ordered, h)
		}
	}
	slices.SortStableFunc(ordered, func(a, b hit) int { return a.event.At.Compare(b.event.At) })
	for _, h := range ordered {
		at := h.event.At
		ik := h.itemKey()
		k := ik.baselineKey
		b, hasValue := res.known[k]
		x, hasItem := res.items[ik]
		// Known is what was seen with this item, or with this value by somebody else, unless a person removed it or it was expected until it no
		// longer was: then the next one is new, also while the host learns.
		removed := hasValue && b.forgottenAt(at) || hasItem && x.forgottenAt(at)
		itemKnown := hasItem && !x.forgottenAt(at) && !x.last.Before(h.lapsed)
		valueKnown := hasValue && !removed && h.lapsed.IsZero()
		fresh := !itemKnown && !valueKnown
		report := false
		if fresh {
			until, _ := ev.knows.ends.until(h.rule.ID, h.event.HostID, later(since[h.event.HostID], ev.activated[h.rule.ID]), time.Duration(h.rule.Learn.Days)*24*time.Hour)
			if report = removed || !h.lapsed.IsZero() || !at.Before(until) || ev.strict(h) != nil; report {
				if res.fresh[h.event] == nil {
					res.fresh[h.event] = map[string]bool{}
				}
				res.fresh[h.event][h.rule.ID] = true
			}
		}
		unproven := bound[h.event.HostID] && h.event.Verified != nil && !*h.event.Verified
		if fresh && unproven {
			// This host signs what it sends, and this line is not signed: it is reported, but it teaches nothing. Otherwise whoever
			// has the license key could make an address familiar first and log in from it later.
			continue
		}
		b = b.seen(hasValue, at, report)
		res.known[k], res.updates[k] = b, b
		if !hasItem && unproven {
			continue
		}
		x.baseline = x.baseline.seen(hasItem, at, report)
		x.user, x.source, x.target, x.times = h.fields["user"], h.fields["src_net"], h.fields["target"], append(x.times, at)
		res.items[ik], res.itemUpdates[ik] = x, x
	}
	return res, nil
}

// hostsSince returns when the system log of each host was first seen.
func (ev *evaluation) hostsSince(ctx context.Context, hosts []string) (map[string]time.Time, error) {
	since, err := ev.e.store.hostLearning(ctx, ev.st.OrgID, hosts)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, h := range hosts {
		if _, ok := since[h]; !ok {
			missing = append(missing, h)
		}
	}
	if len(missing) == 0 {
		return since, nil
	}
	now := ev.e.o.Now().UTC()
	first, err := ev.e.logs.FirstSeen(ctx, ev.st.TenantID, missing, now.Add(-maxLogAge))
	if err != nil {
		return nil, err
	}
	found := map[string]time.Time{}
	for _, h := range missing {
		at, ok := first[h]
		if !ok {
			at = now
		}
		since[h], found[h] = at, at
	}
	return since, ev.e.store.saveHostLearning(ctx, ev.st.OrgID, found)
}

// ---- store of the engine ----

func (s *Store) claimStreams(ctx context.Context, instance string, n int) ([]stream, error) {
	// A row per organization that lives; the statement writes only when one is missing.
	if _, err := s.pool.Exec(ctx, `INSERT INTO security_rule_streams (org_id, stream, started_at, next_run_at)
		SELECT o.id, v.name, $1, $1 FROM organizations o CROSS JOIN (VALUES ('builtin'), ('custom')) v(name)
		WHERE o.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM security_rule_streams x WHERE x.org_id = o.id AND x.stream = v.name)
		  AND (v.name = 'builtin' OR EXISTS (SELECT 1 FROM security_rules r WHERE r.org_id = o.id AND r.source_yaml <> ''))
		ON CONFLICT DO NOTHING`, s.clock()); err != nil {
		return nil, err
	}
	return s.claim(ctx, "security_rule_streams", instance, n)
}

// claimDatabaseStreams is claimStreams for the organizations that watch a database.
func (s *Store) claimDatabaseStreams(ctx context.Context, instance string, n int) ([]stream, error) {
	if _, err := s.pool.Exec(ctx, `INSERT INTO security_database_streams (org_id, stream, started_at, next_run_at)
		SELECT o.id, 'database', $1, $1 FROM organizations o WHERE o.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM security_database_streams x WHERE x.org_id = o.id)
			AND EXISTS (SELECT 1 FROM security_checks c WHERE c.org_id = o.id AND c.type = 'database_watch') ON CONFLICT DO NOTHING`, s.clock()); err != nil {
		return nil, err
	}
	return s.claim(ctx, "security_database_streams", instance, n)
}

func (s *Store) claim(ctx context.Context, table, instance string, n int) ([]stream, error) {
	// The lease is measured with the database's clock: two pods whose clocks differ must not both hold it.
	rows, err := s.pool.Query(ctx, `WITH due AS (SELECT x.org_id, x.stream FROM `+table+` x
			JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
			WHERE x.next_run_at <= $4 AND x.lease_until < now() ORDER BY x.next_run_at LIMIT $2 FOR UPDATE OF x SKIP LOCKED)
		UPDATE `+table+` s SET owner = $1, lease_until = now() + make_interval(secs => $3)
		FROM due, organizations o WHERE s.org_id = due.org_id AND s.stream = due.stream AND o.id = s.org_id
		RETURNING s.org_id::text, o.tenant_id, s.stream, s.cursor_at, s.behind, s.started_at, s.last_recent_sweep_at, s.last_full_sweep_at`,
		instance, n, streamLease.Seconds(), s.clock())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (stream, error) {
		var (
			st                   stream
			cursor, recent, full *time.Time
		)
		err := row.Scan(&st.OrgID, &st.TenantID, &st.Name, &cursor, &st.Behind, &st.StartedAt, &recent, &full)
		for _, x := range []struct {
			to   *time.Time
			from *time.Time
		}{{&st.Cursor, cursor}, {&st.LastRecentSweep, recent}, {&st.LastFull, full}} {
			if x.from != nil {
				*x.to = x.from.UTC()
			}
		}
		st.StartedAt = st.StartedAt.UTC()
		return st, err
	})
}

// finishStream records how far a run got and gives the lease back, unless another instance has taken it over.
func (s *Store) finishStream(ctx context.Context, instance string, st *stream, wait time.Duration, msg string) error {
	now := s.clock()
	tag, err := s.pool.Exec(ctx, `UPDATE `+streamTable(st.Name)+` SET owner = '', lease_until = 'epoch', next_run_at = $4, cursor_at = $5, behind = $6,
		last_run_at = $7, last_recent_sweep_at = $8, last_full_sweep_at = $9, last_error = $10, started_at = $11
		WHERE org_id = $1 AND stream = $2 AND owner = $3 AND lease_until > now()`,
		st.OrgID, st.Name, instance, now.Add(wait), nullTime(st.Cursor), st.Behind, now, nullTime(st.LastRecentSweep), nullTime(st.LastFull), msg, st.StartedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

func (s *Store) scanBuckets(ctx context.Context, st *stream, from time.Time) (map[time.Time]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT bucket, records FROM security_scan_buckets WHERE org_id = $1 AND stream = $2 AND bucket >= $3`, st.OrgID, st.Name, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[time.Time]int64{}
	for rows.Next() {
		var (
			b time.Time
			n int64
		)
		if err := rows.Scan(&b, &n); err != nil {
			return nil, err
		}
		out[b.UTC()] = n
	}
	return out, rows.Err()
}

func (s *Store) saveBucket(ctx context.Context, st *stream, bucket time.Time, n int64) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO security_scan_buckets (org_id, stream, bucket, records) VALUES ($1, $2, $3, $4)
		ON CONFLICT (org_id, stream, bucket) DO UPDATE SET records = EXCLUDED.records`, st.OrgID, st.Name, bucket, n)
	return err
}

// learningSince returns when each rule was switched on, which for one not seen before is at.
func (s *Store) learningSince(ctx context.Context, orgID string, rules []string, at time.Time) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(rules) == 0 {
		return out, nil
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO security_learning (org_id, rule_id, host_id, since) SELECT $1, r, '', $3 FROM unnest($2::text[]) r
		ON CONFLICT DO NOTHING`, orgID, rules, at); err != nil {
		return nil, err
	}
	return s.learning(ctx, `SELECT rule_id, since FROM security_learning WHERE org_id = $1 AND host_id = '' AND rule_id = ANY($2)`, orgID, rules)
}

func (s *Store) hostLearning(ctx context.Context, orgID string, hosts []string) (map[string]time.Time, error) {
	return s.learning(ctx, `SELECT host_id, since FROM security_learning WHERE org_id = $1 AND rule_id = '' AND host_id = ANY($2)`, orgID, hosts)
}

func (s *Store) learning(ctx context.Context, sql, orgID string, names []string) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, sql, orgID, names)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var (
			name string
			at   time.Time
		)
		if err := rows.Scan(&name, &at); err != nil {
			return nil, err
		}
		out[name] = at.UTC()
	}
	return out, rows.Err()
}

// boundHosts returns which of the hosts have a key of their own.
func (s *Store) boundHosts(ctx context.Context, orgID string, hosts []string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id FROM host_identities WHERE org_id = $1 AND host_id = ANY($2)`, orgID, hosts)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, err
}

func (s *Store) saveHostLearning(ctx context.Context, orgID string, since map[string]time.Time) error {
	b := &pgx.Batch{}
	for _, h := range sortedKeys(since) {
		b.Queue(`INSERT INTO security_learning (org_id, rule_id, host_id, since) VALUES ($1, '', $2, $3) ON CONFLICT DO NOTHING`, orgID, h, since[h])
	}
	return s.pool.SendBatch(ctx, b).Close()
}

func splitKeys(keys []baselineKey) (rules, hosts, values []string) {
	for _, k := range keys {
		rules, hosts, values = append(rules, k.rule), append(hosts, k.host), append(values, k.value)
	}
	return
}

func (s *Store) baselines(ctx context.Context, orgID string, keys []baselineKey) (map[baselineKey]baseline, error) {
	rules, hosts, values := splitKeys(keys)
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT b.rule_id, b.host_id, b.value, b.first_seen, b.last_seen, b.reported, b.forgotten_at
		FROM unnest($2::text[], $3::text[], $4::text[]) k(rule_id, host_id, value) JOIN security_baselines b
		ON b.org_id = $1 AND b.rule_id = k.rule_id AND b.host_id = k.host_id AND b.value = k.value`, orgID, rules, hosts, values)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[baselineKey]baseline{}
	for rows.Next() {
		var (
			k baselineKey
			b baseline
		)
		if err := rows.Scan(&k.rule, &k.host, &k.value, &b.first, &b.last, &b.reported, &b.forgotten); err != nil {
			return nil, err
		}
		out[k] = b
	}
	return out, rows.Err()
}

func (s *Store) saveBaselines(ctx context.Context, orgID string, all map[baselineKey]baseline, items map[itemKey]learnedItem) error {
	if len(all) == 0 {
		return nil
	}
	keys := make([]baselineKey, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b baselineKey) int {
		return strings.Compare(a.rule+"\x00"+a.host+"\x00"+a.value, b.rule+"\x00"+b.host+"\x00"+b.value)
	})
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		for _, k := range keys {
			v := all[k]
			b.Queue(`INSERT INTO security_baselines (org_id, rule_id, host_id, value, first_seen, last_seen, reported) VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (org_id, rule_id, host_id, value) DO UPDATE SET first_seen = least(security_baselines.first_seen, EXCLUDED.first_seen),
				last_seen = greatest(security_baselines.last_seen, EXCLUDED.last_seen), reported = security_baselines.reported OR EXCLUDED.reported`,
				orgID, k.rule, k.host, k.value, v.first, v.last, v.reported)
		}
		queueItems(b, orgID, items)
		return tx.SendBatch(ctx, b).Close()
	})
}

// Prune deletes what no longer has a use. Event keys outlive every log they could be read from again.
func (s *Store) Prune(ctx context.Context) error {
	now := s.clock()
	for _, p := range []struct {
		sql string
		age time.Duration
	}{
		{`DELETE FROM security_finding_events WHERE occurred_at < $1`, maxLogAge + 48*time.Hour},
		{`DELETE FROM security_scan_buckets WHERE bucket < $1`, fullHorizon + 24*time.Hour},
		{`DELETE FROM security_runs WHERE created_at < $1 AND status <> 'receiving'`, 90 * 24 * time.Hour},
		{`DELETE FROM security_scan_jobs WHERE started_at < $1 AND status <> 'running'`, 90 * 24 * time.Hour},
		{`DELETE FROM security_review_steps WHERE at < $1`, reviewStepsKept},
		{`DELETE FROM security_questions WHERE asked_at < $1 AND status IN ('done', 'failed')`, reviewStepsKept},
		{`DELETE FROM security_baselines WHERE last_seen < $1`, 180 * 24 * time.Hour},
		{`DELETE FROM security_learned_items WHERE last_seen < $1`, 180 * 24 * time.Hour},
		{`DELETE FROM security_learning_ends WHERE ended_at < $1`, endsKept},
		{`DELETE FROM security_expected WHERE least(ended_at, expires_at) < $1`, expectedKeep},
		{`DELETE FROM security_outbound_seen WHERE last_seen < $1`, 90 * 24 * time.Hour},
		{`DELETE FROM security_ports WHERE state <> 'expected' AND last_seen < $1`, portKeep},
		{`DELETE FROM security_port_hosts WHERE snapshot_at < $1`, portKeep},
		{`DELETE FROM security_protection_changes WHERE at < $1`, 400 * 24 * time.Hour},
		{`DELETE FROM network_machines WHERE last_seen_at < $1`, machineKeep},
		{`DELETE FROM network_observers WHERE last_at < $1`, machineKeep},
		{`DELETE FROM security_dmarc_reports WHERE end_at < $1`, dmarcKeep},
		{`DELETE FROM security_origin_items i USING security_origin_hosts h WHERE h.org_id = i.org_id AND h.host_id = i.host_id AND h.kind = i.kind AND h.reported_at < $1`, originKeep},
		{`DELETE FROM security_origin_hosts WHERE reported_at < $1`, originKeep},
		// A build stays as long as something it produced runs, however old it is.
		{`DELETE FROM security_builds b WHERE received_at < $1 AND NOT EXISTS (SELECT 1 FROM security_origin_items i WHERE b.id IN (i.build_id, i.before_build))`, buildKeep},
		{`DELETE FROM ingest_liveness WHERE last_at < $1`, 24 * time.Hour},
		{`DELETE FROM security_blocks b WHERE b.ended_at < $1 AND NOT EXISTS (SELECT 1 FROM security_block_targets t WHERE t.block_id = b.id AND t.state = 'removing')`, 400 * 24 * time.Hour},
		{`DELETE FROM security_address_info WHERE looked_up_at < $1`, 30 * 24 * time.Hour},
		{`DELETE FROM security_address_reports WHERE looked_up_at < $1`, 30 * 24 * time.Hour},
		{`DELETE FROM security_notices WHERE queued_at < $1`, 24 * time.Hour}, // an engine that could not send it for a day
		{`DELETE FROM telegram_link_codes WHERE expires_at < $1`, 0},
		{`DELETE FROM security_attacks a WHERE updated_at < $1 AND NOT EXISTS (SELECT 1 FROM security_attack_findings m WHERE m.attack_id = a.id)`, 24 * time.Hour},
		{`DELETE FROM security_findings WHERE status = 'resolved' AND resolved_at < $1`, 400 * 24 * time.Hour}, // like alert incidents
	} {
		if _, err := s.pool.Exec(ctx, p.sql, now.Add(-p.age)); err != nil {
			return err
		}
	}
	return s.pruneChecks(ctx, now)
}
