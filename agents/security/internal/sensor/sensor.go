// Package sensor is the security sensor itself: it reads files, listens to the kernel, keeps what it saw on the disk until openlog has it, and stays within
// its budget (docs/contracts/security-sensor.md).
package sensor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/config"
	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/agents/security/internal/kernel"
	"github.com/onuragtas/openlog/agents/security/internal/pkgdb"
	"github.com/onuragtas/openlog/agents/security/internal/queue"
	"github.com/onuragtas/openlog/agents/security/internal/send"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	// Everything is read again this often, whatever the change notifications say.
	passEvery = time.Minute
	suidEvery = 30 * time.Second
	// After a notification: a moment for the writer to finish, and a pause before the next one.
	settle   = time.Second
	passGap  = 3 * time.Second
	heldPass = 10 * time.Second
	// A complete report of every category goes out at the start and this often.
	fullEvery = 6 * time.Hour
	flushTick = time.Second
	maxBatch  = 500
	// maxPending bounds the events between two flushes.
	maxPending  = 10_000
	budgetTick  = 10 * time.Second
	budgetSpan  = 6 // samples: one minute
	shedFor     = 5 * time.Minute
	kernelRetry = 10 * time.Minute
	statusRetry = 15 * time.Second
	// startGrace: reading everything for the first time costs more than keeping up.
	startGrace = 2 * time.Minute
	// scanGrace is the same for the first walk over every file system, which limits itself (files.firstShare).
	scanGrace = time.Hour
	// usersAgain is how soon the accounts are read again for one that is not known.
	usersAgain = 10 * time.Second
)

// Sensor is a running sensor.
type Sensor struct {
	cfg      config.Config
	version  string
	log      *slog.Logger
	queue    *queue.Queue
	client   *send.Client
	files    *files.Collector
	programs *files.Collector // the same, for programs without a package
	watched  *files.Collector // and for the files the configuration names
	suid     *files.Collector // has its own state and its own loop: its walk can take minutes
	db       *pkgdb.DB
	started  time.Time
	// scanned: the first walk for setuid programs is over.
	scanned atomic.Bool
	// hashed: programs without a package, and the files the configuration names, were hashed for the first time.
	hashed atomic.Bool

	identityMu sync.Mutex
	hostID     string
	hostName   string
	key        *hostidentity.Key
	keyAt      time.Time

	// fileMu orders the file reports: the numbers must be in the order of the queue.
	fileMu   sync.Mutex
	trackers map[string]*tracker
	session  int64
	seq      int64

	mu      sync.Mutex
	pending []send.Event
	dropped int64
	folder  *folder
	recent  recentStarts
	writers accountWriter
	// recheck names checks that should not wait for their turn.
	recheck chan string

	guard   guard // of the goroutine that reads the kernel's events
	inbound inbound

	evidenceMu sync.Mutex
	evidence   evidenceLimit

	stMu        sync.Mutex
	sees        capture
	level       int
	levelReason string
	cpu         float64
	rss         int64
	statusLost  int64 // lost events already told to the server
	shedTotal   int64
	shedTold    int64

	wakeFiles  chan struct{}
	wakeStatus chan struct{}
	levels     chan struct{}
}

// capture is what the kernel lets the sensor see, and why not the rest.
type capture struct {
	procs, conns, udp, attach       bool
	reason, udpReason, attachReason string
}

// state is what survives a restart. Losing it loses nothing but the word whether a package explains a file that disappeared: openlog compares with what it knows.
type state struct {
	Session  int64                         `json:"session"`
	HostID   string                        `json:"host_id"`
	HostName string                        `json:"host_name"`
	Files    map[string][]sensorevent.File `json:"files"`
}

// New prepares a sensor.
func New(cfg config.Config, version string, log *slog.Logger) (*Sensor, error) {
	if err := os.MkdirAll(cfg.StateDir, 0o700); err != nil {
		return nil, err
	}
	q, err := queue.Open(filepath.Join(cfg.StateDir, "queue"), cfg.QueueBytes)
	if err != nil {
		return nil, fmt.Errorf("queue: %w", err)
	}
	s := &Sensor{cfg: cfg, version: version, log: log, queue: q, files: &files.Collector{}, suid: &files.Collector{}, watched: &files.Collector{Watched: cfg.Watched},
		programs: &files.Collector{Packages: &pkgdb.DB{}}, db: &pkgdb.DB{}, started: time.Now(), recheck: make(chan string, 8),
		trackers: map[string]*tracker{}, folder: newFolder(), wakeFiles: make(chan struct{}, 1), wakeStatus: make(chan struct{}, 1), levels: make(chan struct{}, 1)}
	for _, c := range sensorevent.Categories {
		s.trackers[c] = &tracker{category: c}
	}
	s.client = &send.Client{Endpoint: cfg.Endpoint, LicenseKey: cfg.LicenseKey, Key: s.hostKey, Version: version, HTTP: &http.Client{Timeout: cfg.Timeout,
		// A redirect would carry the license key to another host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	s.watched.Room, s.programs.Room = s.waitForRoom, s.waitForRoom
	s.load()
	s.session = max(time.Now().UnixNano(), s.session+1)
	s.hostName = hostName(s.hostName)
	return s, nil
}

func hostName(fallback string) string {
	if n, err := os.Hostname(); err == nil && n != "" {
		return n
	}
	return fallback
}

func (s *Sensor) stateFile() string { return filepath.Join(s.cfg.StateDir, "state.json") }

func (s *Sensor) load() {
	b, err := os.ReadFile(s.stateFile())
	var st state
	if err != nil || json.Unmarshal(b, &st) != nil {
		return
	}
	s.session, s.hostID, s.hostName = st.Session, st.HostID, st.HostName
	for c, list := range st.Files {
		t := s.trackers[c]
		if t == nil {
			continue
		}
		t.known = make(map[string]sensorevent.File, len(list))
		for _, f := range list {
			t.known[f.Path] = f
		}
	}
}

// save writes the state. Call it with fileMu held.
func (s *Sensor) save() {
	st := state{Session: s.session, Files: map[string][]sensorevent.File{}}
	s.identityMu.Lock()
	st.HostID, st.HostName = s.hostID, s.hostName
	s.identityMu.Unlock()
	for c, t := range s.trackers {
		if t.known != nil {
			st.Files[c] = t.all()
		}
	}
	b, err := json.Marshal(st)
	if err == nil {
		tmp := s.stateFile() + ".tmp"
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, s.stateFile())
		}
	}
	if err != nil {
		s.log.Warn("state not saved", "error", err)
	}
}

// ---- identity ----

var errNoHostID = errors.New("the infra agent has not published this host's id yet; the sensor needs openlog-infra-agent on the same host")

// Host returns the id of this host, which the infra agent decides.
func (s *Sensor) Host() (string, error) {
	s.identityMu.Lock()
	defer s.identityMu.Unlock()
	return s.hostLocked()
}

func (s *Sensor) hostLocked() (string, error) {
	if b, err := os.ReadFile(filepath.Join(s.cfg.RuntimeDir, "host-id")); err == nil {
		if id := strings.TrimSpace(string(b)); hostidentity.ValidHostID(id) {
			s.hostID = id
		}
	}
	if s.hostID == "" {
		return "", errNoHostID
	}
	return s.hostID, nil
}

// hostKey reads the infra agent's key again now and then: it can be created after the sensor has started.
func (s *Sensor) hostKey() (*hostidentity.Key, error) {
	s.identityMu.Lock()
	defer s.identityMu.Unlock()
	if s.key != nil && time.Since(s.keyAt) < time.Minute {
		return s.key, nil
	}
	id, err := s.hostLocked()
	if err != nil {
		return nil, err
	}
	key, err := hostidentity.Load(s.cfg.IdentityDir, id)
	if err != nil {
		return nil, err
	}
	s.key, s.keyAt = key, time.Now()
	return key, nil
}

// ---- run ----

// Run works until ctx is done.
func (s *Sensor) Run(ctx context.Context) error {
	for {
		id, err := s.Host()
		if err == nil {
			s.log.Info("security sensor started", "host_id", id, "version", s.version, "endpoint", s.cfg.Endpoint)
			break
		}
		s.log.Warn("waiting", "error", err)
		if !sleep(ctx, 15*time.Second) {
			return nil
		}
	}
	var wg sync.WaitGroup
	for _, loop := range []func(context.Context){s.fileLoop, s.suidLoop, s.watchLoop, s.kernelLoop, s.flushLoop, s.sendLoop, s.statusLoop, s.budgetLoop,
		s.postureLoop, s.decoyLoop, s.programLoop, s.largeLoop, s.trailLoop} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loop(ctx)
		}()
	}
	wg.Wait()
	s.flush(time.Now(), true)
	return nil
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// ---- files ----

func (s *Sensor) fileLoop(ctx context.Context) {
	var categories []string
	for _, c := range sensorevent.Categories {
		if c != sensorevent.CategorySUID && c != sensorevent.CategoryPrograms && c != sensorevent.CategoryWatched {
			categories = append(categories, c)
		}
	}
	for {
		wait := passEvery
		if s.pass(ctx, s.files, categories) {
			wait = heldPass
		}
		if !sleep(ctx, passGap) {
			return
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		case <-s.wakeFiles:
			t.Stop()
			if !sleep(ctx, settle) {
				return
			}
		}
	}
}

func (s *Sensor) suidLoop(ctx context.Context) {
	for {
		s.stMu.Lock()
		used := s.cpu
		s.stMu.Unlock()
		s.suid.AdaptDeepShare(used, s.cfg.CPUPercent)
		s.pass(ctx, s.suid, []string{sensorevent.CategorySUID})
		s.scanned.Store(true)
		if !sleep(ctx, suidEvery) {
			return
		}
	}
}

// largeLoop looks at the files the configuration names and for programs no package owns. It has a loop of its own, because hashing large ones takes a while, and a new SSH key
// must not wait for that.
func (s *Sensor) largeLoop(ctx context.Context) {
	for {
		s.pass(ctx, s.watched, []string{sensorevent.CategoryWatched})
		s.pass(ctx, s.programs, []string{sensorevent.CategoryPrograms})
		s.hashed.Store(true)
		if !sleep(ctx, suidEvery) {
			return
		}
	}
}

func (s *Sensor) watchLoop(ctx context.Context) {
	watch(ctx, s.files.WatchDirs, s.wakeFiles, s.log)
}

// pass reads the categories and queues what changed. It reports whether something is held back and should be looked at again soon.
func (s *Sensor) pass(ctx context.Context, c *files.Collector, categories []string) (held bool) {
	saved := true
	for _, category := range categories {
		began := time.Now()
		r := c.Collect(ctx, category)
		if ctx.Err() != nil {
			return false
		}
		if r.Skip {
			continue
		}
		s.fileMu.Lock()
		t := s.trackers[category]
		was := t.err
		changed, removed := t.pass(ctx, r, s.db, time.Now())
		s.react(category, changed, t.passAt)
		t.passAt = began
		if r.Err != nil && was == nil {
			s.log.Warn("files not read completely", "category", category, "error", r.Err)
		}
		if (r.Err == nil) != (was == nil) {
			s.tellStatus()
		}
		if len(changed) > 0 || len(removed) > 0 {
			for i, entries := range append(inOrder(changed), nil) {
				rep := sensorevent.Files{Category: category, Entries: entries}
				if i == 0 {
					rep.Removed = removed
				}
				if len(rep.Entries) > 0 || len(rep.Removed) > 0 {
					s.report(rep)
				}
			}
			s.log.Info("files changed", "category", category, "changed", len(changed), "removed", len(removed))
			saved = false
		}
		// Not while something is held back: a complete report says that there is nothing else to say.
		if len(t.held) == 0 && time.Since(t.fullAt) >= fullEvery {
			rep := sensorevent.Files{Category: category, Entries: t.all(), Complete: r.Err == nil}
			if r.Err != nil {
				rep.Error = r.Err.Error()
			}
			s.report(rep)
			t.fullAt = time.Now()
			saved = false
		}
		held = held || len(t.held) > 0
		s.fileMu.Unlock()
	}
	if !saved {
		s.fileMu.Lock()
		s.save()
		s.fileMu.Unlock()
	}
	return held
}

// react does what cannot wait for openlog when files of a category changed. last is when they were looked at before.
func (s *Sensor) react(category string, changed []sensorevent.File, last time.Time) {
	if len(changed) == 0 {
		return
	}
	switch category {
	case sensorevent.CategoryAccounts:
		s.mu.Lock()
		by := s.writers.by(time.Now(), last, runningTool)
		s.mu.Unlock()
		for i := range changed {
			changed[i].Writer = by
		}
		s.checkNow(sensorevent.CheckAccounts)
	case sensorevent.CategoryPreload, sensorevent.CategoryPAM:
		s.checkNow(sensorevent.CheckPreload)
		for _, f := range changed {
			if !f.Pristine {
				s.takeEvidence(category, f.Path, 0)
				return
			}
		}
	}
}

// checkNow lets a check run without waiting for its turn.
func (s *Sensor) checkNow(check string) {
	select {
	case s.recheck <- check:
	default:
	}
}

// report queues a file report. Call it with fileMu held.
func (s *Sensor) report(rep sensorevent.Files) {
	s.seq++
	rep.Session, rep.Seq = s.session, s.seq
	s.enqueue([]send.Event{{Kind: sensorevent.KindFiles, At: time.Now(), Body: rep}}, queue.PriorityFiles)
}

func (s *Sensor) enqueue(events []send.Event, priority int) {
	id, err := s.Host()
	if err != nil {
		s.queue.AddLost(int64(len(events)))
		return
	}
	p, err := send.Payload(id, s.hostName, s.version, events)
	if err != nil {
		s.queue.AddLost(int64(len(events)))
		s.log.Error("events not encoded", "error", err)
		return
	}
	if err := s.queue.Add(p, len(events), priority); err != nil {
		s.log.Warn("events lost", "events", len(events), "error", err)
	}
}

// ---- kernel ----

func (s *Sensor) kernelLoop(ctx context.Context) {
	if !s.cfg.Processes && !s.cfg.Connections {
		s.setCapture(capture{reason: "processes and connections are switched off in the configuration"})
		return
	}
	for ctx.Err() == nil {
		if s.shedLevel() >= 2 {
			s.setCapture(capture{})
			select {
			case <-ctx.Done():
			case <-s.levels:
			}
			continue
		}
		src, err := kernel.Open(kernel.Options{Processes: s.cfg.Processes, Connections: s.cfg.Connections, Guard: len(s.cfg.Guarded) > 0})
		if err != nil {
			s.setCapture(capture{reason: err.Error()})
			s.log.Warn("processes and connections are not watched", "error", err)
			if !sleep(ctx, kernelRetry) {
				return
			}
			continue
		}
		for part, err := range src.Missing {
			s.log.Warn("this kernel does not show everything", "missing", part, "error", err)
		}
		debug.FreeOSMemory() // the kernel's type description is megabytes, and is needed once
		sees := capture{procs: s.cfg.Processes, conns: s.cfg.Connections, udp: src.UDP, udpReason: src.UDPNote}
		if !s.cfg.Processes || !s.cfg.Connections {
			sees.reason = "partly switched off in the configuration"
		}
		if err := src.Missing[kernel.UDP]; err != nil {
			sees.udpReason = mask.Truncate(err.Error(), 500)
		}
		sees.attach, sees.attachReason = src.Attach, src.AttachNote
		if err := src.Missing[kernel.Attach]; err != nil {
			sees.attachReason = mask.Truncate(err.Error(), 500)
		}
		s.setCapture(sees)
		s.log.Info("watching processes and connections", "processes", sees.procs, "connections", sees.conns, "udp", sees.udp, "attach", sees.attach)
		s.listen(ctx, src)
		src.Close()
	}
}

// listen reads events until the sensor stops or has to shed them.
func (s *Sensor) listen(ctx context.Context, src *kernel.Source) {
	users, at := s.files.Users(), time.Now()
	e := &kernel.Enricher{Proc: "/proc", Level: src.Level, Commands: len(s.cfg.Guarded) > 0}
	if s.cfg.Processes {
		s.mu.Lock()
		s.writers.since = time.Now()
		s.mu.Unlock()
	}
	defer func() {
		s.mu.Lock()
		s.writers.since = time.Time{}
		s.mu.Unlock()
		s.guard.looked, s.guard.found = time.Time{}, time.Time{}
	}()
	e.User = func(uid uint32) string {
		if n := users[uid]; n != "" {
			return n
		}
		// An account that was just created. In a container most are unknown, so not each time.
		if time.Since(at) > usersAgain {
			users, at = s.files.Users(), time.Now()
			if n := users[uid]; n != "" {
				return n
			}
		}
		return fmt.Sprint(uid)
	}
	next := time.Now().Add(time.Second)
	for ctx.Err() == nil && s.shedLevel() < 2 {
		rec, err := src.Read(time.Second)
		now := time.Now()
		if now.After(next) {
			next = now.Add(time.Second)
			s.queue.AddLost(src.Lost())
			s.refreshGuard(src, now)
			s.accepted(src, now)
			if now.Sub(at) > time.Minute {
				users, at = s.files.Users(), now
			}
		}
		if err != nil {
			if !errors.Is(err, os.ErrDeadlineExceeded) {
				s.log.Warn("kernel event not read", "error", err)
				if !sleep(ctx, 100*time.Millisecond) {
					return
				}
			}
			continue
		}
		switch x := rec.(type) {
		case *kernel.Exec:
			p := e.Process(x)
			s.recent.add(&p, now)
			if why := critical(&p); why != "" {
				s.takeEvidence(why, p.Program, p.PID)
			}
			s.named(&p, now)
			s.mu.Lock()
			s.writers.started(&p, now)
			if s.folder.process(&p, now, s.shedLevel() >= 1) {
				s.push(send.Event{Kind: sensorevent.KindProcess, At: now, Body: p})
			}
			s.mu.Unlock()
		case *kernel.Connect:
			if c, ok := e.Connection(x); ok {
				if sensorevent.Tool(c.Program) == sensorevent.ToolShell && !strings.HasSuffix(c.Program, "/busybox") && public(c.RemoteIP) {
					s.takeEvidence("shell_connection", c.Program, c.PID)
				}
				s.mu.Lock()
				if s.folder.connection(&c, now) {
					s.push(send.Event{Kind: c.Kind(), At: now, Body: c})
				}
				s.mu.Unlock()
			}
		case *kernel.Access:
			a := e.Attach(x)
			s.mu.Lock()
			if s.folder.attach(&a, now) {
				s.push(send.Event{Kind: sensorevent.KindAttach, At: now, Body: a})
			}
			s.mu.Unlock()
		case *kernel.Opened:
			s.opened(e, x, now)
		case *kernel.Module:
			s.module(ctx, e, x)
		}
	}
}

// push adds an event for the next flush. Call it with mu held.
func (s *Sensor) push(e send.Event) {
	if len(s.pending) >= maxPending {
		s.dropped++
		return
	}
	s.pending = append(s.pending, e)
}

func (s *Sensor) setCapture(c capture) {
	s.stMu.Lock()
	changed := s.sees != c
	s.sees = c
	s.stMu.Unlock()
	if changed {
		s.tellStatus()
	}
}

func (s *Sensor) flushLoop(ctx context.Context) {
	for sleep(ctx, flushTick) {
		s.flush(time.Now(), false)
	}
}

// flush writes what was seen since the last one to the disk.
func (s *Sensor) flush(now time.Time, all bool) {
	s.mu.Lock()
	for _, f := range s.folder.close(now, all) {
		s.push(send.Event{Kind: f.kind, At: now, Body: f.body})
	}
	events, dropped, shed := s.pending, s.dropped, s.folder.shed
	s.pending, s.dropped, s.folder.shed = nil, 0, 0
	s.mu.Unlock()
	s.queue.AddLost(dropped)
	if shed > 0 {
		s.stMu.Lock()
		s.shedTotal += shed
		s.stMu.Unlock()
	}
	for len(events) > 0 {
		n := min(len(events), maxBatch)
		s.enqueue(events[:n], queue.PriorityEvents)
		events = events[n:]
	}
}

// ---- sending ----

func (s *Sensor) sendLoop(ctx context.Context) {
	wait := time.Second
	refused := ""
	for ctx.Err() == nil {
		it, payload, ok := s.queue.Next()
		if !ok {
			t := time.NewTimer(5 * time.Second)
			select {
			case <-ctx.Done():
			case <-s.queue.Ready:
			case <-t.C:
			}
			t.Stop()
			continue
		}
		rejected, err := s.client.Send(ctx, payload)
		if err == nil {
			s.queue.Done(it)
			if rejected > 0 {
				s.queue.AddLost(rejected)
				s.log.Warn("openlog rejected events", "events", rejected)
			}
			if refused != "" {
				s.log.Info("sending again")
			}
			wait, refused = time.Second, ""
			continue
		}
		if ctx.Err() != nil {
			return
		}
		e := send.AsError(err)
		if e.Permanent {
			s.queue.AddLost(int64(it.Events))
			s.queue.Done(it)
			s.log.Error("events dropped: openlog will never take them", "events", it.Events, "error", err)
			continue
		}
		if msg := err.Error(); msg != refused { // once per cause and not once per attempt
			s.log.Warn("events are kept on the disk", "error", err)
			refused = msg
		}
		d := wait + time.Duration(rand.Int64N(int64(wait)/2+1))
		if e.After > 0 {
			d = e.After
		}
		if !sleep(ctx, d) {
			return
		}
		wait = min(wait*2, 30*time.Second)
	}
}

func (s *Sensor) tellStatus() {
	select {
	case s.wakeStatus <- struct{}{}:
	default:
	}
}

// statusLoop sends the status past the queue: it is the sign of life, and a full queue must not delay it.
func (s *Sensor) statusLoop(ctx context.Context) {
	// The first report waits for the kernel's answer, or it would say that nothing is watched.
	select {
	case <-ctx.Done():
		return
	case <-s.wakeStatus:
	case <-time.After(15 * time.Second):
	}
	for {
		next := sensorevent.StatusInterval * time.Second
		if !s.sendStatus(ctx) {
			next = statusRetry // the sign of life is late already
		}
		if !sleep(ctx, 2*time.Second) { // several changes at once are one report
			return
		}
		t := time.NewTimer(next - 2*time.Second)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		case <-s.wakeStatus:
			t.Stop()
		}
	}
}

func (s *Sensor) status() (st sensorevent.Status, lost, shed int64) {
	st = sensorevent.Status{Version: s.version, Kernel: kernelRelease(), StartedAt: s.started.Unix(), Files: true}
	st.QueueEvents, st.QueueBytes, st.Lost = s.queue.Stats()
	s.stMu.Lock()
	defer s.stMu.Unlock()
	st.Processes, st.Connections, st.Reason = s.sees.procs, s.sees.conns, s.sees.reason
	st.UDP, st.UDPReason = s.sees.udp, s.sees.udpReason
	st.Attach, st.AttachReason, st.Sessions = s.sees.attach, s.sees.attachReason, s.sees.procs
	st.Shedding, st.SheddingReason = s.level, s.levelReason
	st.CPUPercent, st.MemoryBytes = s.cpu, s.rss
	s.fileMu.Lock()
	for _, c := range sensorevent.Categories {
		if err := s.trackers[c].err; err != nil {
			st.Files = false
			if st.Reason != "" {
				st.Reason += "; "
			}
			st.Reason = mask.Truncate(st.Reason+c+" files: "+err.Error(), 1000)
		}
	}
	s.fileMu.Unlock()
	st.LostRecent, st.Shed = st.Lost-s.statusLost, s.shedTotal-s.shedTold
	if st.Shed > 0 && st.SheddingReason == "" { // the budget held because of it, and somebody may be hiding in the noise
		st.SheddingReason = fmt.Sprintf("%d processes or connections were left out: more different ones than are reported in a minute", st.Shed)
	}
	return st, st.Lost, s.shedTotal
}

func (s *Sensor) sendStatus(ctx context.Context) bool {
	id, err := s.Host()
	if err != nil {
		return false
	}
	st, lost, shed := s.status()
	p, err := send.Payload(id, s.hostName, s.version, []send.Event{{Kind: sensorevent.KindStatus, At: time.Now(), Body: st}})
	if err != nil {
		return false
	}
	if _, err := s.client.Send(ctx, p); err != nil {
		if ctx.Err() == nil {
			s.log.Debug("status not sent", "error", err)
		}
		return false
	}
	s.stMu.Lock()
	s.statusLost, s.shedTold = lost, shed
	s.stMu.Unlock()
	return true
}

// ---- budget ----

func (s *Sensor) shedLevel() int {
	s.stMu.Lock()
	defer s.stMu.Unlock()
	return s.level
}

// starting reports whether the sensor is still reading the host for the first time.
func (s *Sensor) starting(now time.Time) bool {
	up := now.Sub(s.started)
	return up < startGrace || !(s.scanned.Load() && s.hashed.Load()) && up < scanGrace
}

func (s *Sensor) budgetLoop(ctx context.Context) {
	b := budget{cpuLimit: s.cfg.CPUPercent, memLimit: s.cfg.MemoryBytes}
	last, at := cpuTime(), time.Now()
	for sleep(ctx, budgetTick) {
		now, used := time.Now(), cpuTime()
		percent := 100 * float64(used-last) / float64(now.Sub(at))
		last, at = used, now
		rss := residentBytes()
		if rss > s.cfg.MemoryBytes*8/10 {
			debug.FreeOSMemory()
			rss = residentBytes()
		}
		level, reason := b.step(percent, rss, now, s.starting(now))
		s.stMu.Lock()
		changed := level != s.level
		s.level, s.levelReason, s.cpu, s.rss = level, reason, b.average(), rss
		s.stMu.Unlock()
		if changed {
			s.log.Warn("volume changed to stay within the budget", "level", level, "reason", reason, "cpu_percent", b.average(), "memory_bytes", rss)
			select {
			case s.levels <- struct{}{}:
			default:
			}
			s.tellStatus()
		}
	}
}

// budget decides how much is given up.
type budget struct {
	cpuLimit float64
	memLimit int64
	samples  []float64
	level    int
	reason   string
	since    time.Time
	// graced: the last sample was of the start, which may cost more.
	graced bool
}

func (b *budget) average() float64 {
	if len(b.samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range b.samples {
		sum += v
	}
	return sum / float64(len(b.samples))
}

// blindOver is how many times the CPU limit the sensor uses before it stops seeing processes and connections. A little over is no reason to be
// blind: whoever wants to hide would only have to start some programs.
const blindOver = 2

// step takes one sample. Volume goes down one level at a time, and comes back one level at a time after a calm while.
func (b *budget) step(cpu float64, rss int64, now time.Time, grace bool) (int, string) {
	if b.samples = append(b.samples, cpu); len(b.samples) > budgetSpan {
		b.samples = b.samples[1:]
	}
	if grace {
		b.samples, b.graced = b.samples[len(b.samples)-1:], true
		return b.level, b.reason
	}
	if b.graced { // the first walk ended somewhere in this sample; counted, it would make the next minute one over the limit
		b.samples, b.graced = nil, false
		return b.level, b.reason
	}
	over, far := "", false
	switch {
	case len(b.samples) == budgetSpan && b.average() > b.cpuLimit:
		far = b.average() > blindOver*b.cpuLimit
		over = fmt.Sprintf("%.1f%% of a CPU over the last minute, limit %.1f%%", b.average(), b.cpuLimit)
	case rss > b.memLimit:
		far = true
		over = fmt.Sprintf("%d MB of memory, limit %d MB", rss>>20, b.memLimit>>20)
	}
	switch {
	case over != "" && (b.level == 0 || far && b.level < 2):
		b.level, b.reason, b.since, b.samples = b.level+1, over, now, nil // judged anew with the lower volume
	case over != "":
		b.since = now
	case b.level > 0 && now.Sub(b.since) >= shedFor:
		b.level, b.since, b.samples = b.level-1, now, nil
		if b.level == 0 {
			b.reason = ""
		}
	}
	return b.level, b.reason
}

// Identity returns the host id and the fingerprint of the key the sensor would sign with.
func Identity(cfg config.Config) (hostID, fingerprint string, err error) {
	s := &Sensor{cfg: cfg}
	s.load()
	key, err := s.hostKey()
	if err != nil {
		return "", "", err
	}
	return key.HostID(), key.Fingerprint(), nil
}
