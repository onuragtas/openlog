package customcheck

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	mrand "math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/internal/exporter"
	"github.com/onuragtas/openlog/agents/infra/internal/sqlcheck"
	"github.com/onuragtas/openlog/libs/release/customcheck"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

const (
	// maxConcurrent bounds the queries that run at the same time: they are other people's databases.
	maxConcurrent = 2
	stateFile     = "custom-checks.json"
	// sinceOverlap reads events again that were written by a transaction or a clock that was behind; the server knows them by their key.
	sinceOverlap = 15 * time.Minute
	maxLookback  = 7 * 24 * time.Hour
	// firstLookback is where a check of events begins that never ran.
	firstLookback = time.Hour
	testLookback  = 24 * time.Hour

	minExchangeGap = 2 * time.Second
	defaultPoll    = time.Minute
	minPoll        = 5 * time.Second
	maxPoll        = time.Hour
	// unsupportedPoll is how often a server without custom checks is asked again.
	unsupportedPoll = 30 * time.Minute
	requestTimeout  = 30 * time.Second
	maxResponse     = 8 << 20
)

// Options configure a Manager.
type Options struct {
	Config                          *config.CustomChecks
	Endpoint, LicenseKey, UserAgent string
	AgentVersion, HostID, HostName  string
	StateDir                        string
	// Identity signs the requests. openlog gives checks to a host that has proven who it is, and takes results from nobody else.
	Identity *hostidentity.Key
	Client   *http.Client
	Log      *slog.Logger
	Now      func() time.Time
}

// source says who wrote a check.
type source byte

const (
	fromServer source = iota
	fromHost
	inspection
)

type jobKey struct {
	source source
	id     string
}

type job struct {
	key     jobKey
	version int
	query   customcheck.Query
	inspect customcheck.Inspection
	every   time.Duration
	next    time.Time
	running bool
}

type state struct {
	Key     []byte               `json:"key"`
	Cursors map[string]time.Time `json:"cursors"`
}

// Manager runs the checks and delivers their results.
type Manager struct {
	o    Options
	sem  chan struct{}
	kick chan struct{}
	wg   sync.WaitGroup

	mu       sync.Mutex
	state    state
	jobs     map[jobKey]*job
	revision string
	// pending holds the newest result of each check until the server has taken it. An older one is of no use: a later run of a check of
	// events covers what the earlier one saw, because its starting point moves only when a result was delivered.
	pending map[jobKey]customcheck.Result
	tests   []customcheck.Result
	lastErr string

	// Replaceable in tests.
	rows    func(ctx context.Context, c *config.SQLCheck, password string, columns []customcheck.Column, since time.Time, limit int) ([][]sqlcheck.Cell, error)
	inspect func(ctx context.Context, c *config.SQLCheck, password string, in customcheck.Inspection) ([]customcheck.Problem, error)
}

// New creates a manager, or nil when this host offers no database.
func New(o Options) *Manager {
	if len(o.Config.Databases) == 0 {
		return nil
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: requestTimeout}
	}
	m := &Manager{o: o, sem: make(chan struct{}, maxConcurrent), kick: make(chan struct{}, 1), jobs: map[jobKey]*job{},
		pending: map[jobKey]customcheck.Result{}, rows: sqlcheck.Rows, inspect: sqlcheck.Inspect}
	m.loadState()
	for i := range o.Config.Checks {
		c := &o.Config.Checks[i]
		m.add(&job{key: jobKey{fromHost, c.Name}, query: c.Definition, every: time.Duration(c.Definition.IntervalSeconds) * time.Second})
	}
	return m
}

func (m *Manager) loadState() {
	b, err := os.ReadFile(filepath.Join(m.o.StateDir, stateFile))
	if err == nil {
		err = json.Unmarshal(b, &m.state)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		m.o.Log.Warn("state of the custom checks is unreadable; events of the last hour may be reported again", "error", err)
	}
	if m.state.Cursors == nil {
		m.state.Cursors = map[string]time.Time{}
	}
	if len(m.state.Key) < 32 {
		m.state.Key = make([]byte, 32)
		_, _ = rand.Read(m.state.Key)
		m.saveState()
	}
}

// saveState is called with mu held, or before the manager runs.
func (m *Manager) saveState() {
	b, err := json.Marshal(m.state)
	if err == nil {
		path := filepath.Join(m.o.StateDir, stateFile)
		if err = os.WriteFile(path+".tmp", b, 0o600); err == nil {
			err = os.Rename(path+".tmp", path)
		}
	}
	if err != nil {
		m.o.Log.Warn("state of the custom checks is not saved", "error", err)
	}
}

// add spreads the first runs, so that a restart does not send all of them at once.
func (m *Manager) add(j *job) {
	j.next = m.o.Now().Add(time.Duration(mrand.Int64N(int64(min(j.every, 15*time.Second)))))
	m.jobs[j.key] = j
}

// Run works until ctx is done.
func (m *Manager) Run(ctx context.Context) {
	if m == nil {
		return
	}
	if m.o.Identity == nil {
		m.o.Log.Error("custom checks are off: this host cannot sign its requests (host.identity)")
		return
	}
	var wg sync.WaitGroup
	wg.Go(func() { m.exchangeLoop(ctx) })
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for ctx.Err() == nil {
		m.startDue(ctx)
		select {
		case <-ctx.Done():
		case <-t.C:
		}
	}
	wg.Wait()
	m.wg.Wait()
}

func (m *Manager) startDue(ctx context.Context) {
	now := m.o.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.jobs {
		if j.running || now.Before(j.next) {
			continue
		}
		j.running, j.next = true, now.Add(j.every)
		m.wg.Go(func() { m.runJob(ctx, j) })
	}
}

func (m *Manager) runJob(ctx context.Context, j *job) {
	defer func() {
		m.mu.Lock()
		j.running = false
		m.mu.Unlock()
	}()
	select {
	case m.sem <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-m.sem }()
	var res customcheck.Result
	if j.key.source == inspection {
		res = m.runInspection(ctx, j.inspect)
	} else {
		res = m.runQuery(ctx, &j.query, j.key.source == fromServer, m.since(j.key))
	}
	if ctx.Err() != nil {
		return // stopping is not a failure of the check
	}
	res.Version = j.version
	if j.key.source == fromHost {
		res.Host = j.key.id
	} else {
		res.Check = j.key.id
	}
	m.mu.Lock()
	if m.jobs[j.key] == j { // not removed or replaced while it ran
		m.pending[j.key] = res
	}
	m.mu.Unlock()
	m.wake()
}

func (m *Manager) wake() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

func cursorKey(k jobKey) string { return strconv.Itoa(int(k.source)) + "/" + k.id }

func (m *Manager) since(k jobKey) time.Time {
	now := m.o.Now()
	m.mu.Lock()
	at, ok := m.state.Cursors[cursorKey(k)]
	m.mu.Unlock()
	if !ok {
		return now.Add(-firstLookback)
	}
	if at = at.Add(-sinceOverlap); at.Before(now.Add(-maxLookback)) {
		return now.Add(-maxLookback)
	}
	return at
}

func (m *Manager) database(name string) *config.CustomCheckDatabase {
	for i := range m.o.Config.Databases {
		if m.o.Config.Databases[i].Name == name {
			return &m.o.Config.Databases[i]
		}
	}
	return nil
}

func (m *Manager) failed(res customcheck.Result, err error) customcheck.Result {
	res.Status, res.Error = customcheck.StatusError, "error"
	var e *sqlcheck.Error
	if errors.As(err, &e) {
		res.Error = e.Code
	}
	res.Millis = m.o.Now().Sub(res.StartedAt).Milliseconds()
	return res
}

func code(c string) error { return &sqlcheck.Error{Code: c} }

// open finds the database and its password.
func (m *Manager) open(name string) (*config.CustomCheckDatabase, string, error) {
	d := m.database(name)
	if d == nil {
		return nil, "", code("unknown_database")
	}
	password, err := d.Password.Resolve()
	if err != nil {
		return nil, "", code("password_unavailable")
	}
	return d, password, nil
}

// runQuery runs one check. remote: the query was written in openlog, which the database has to allow.
func (m *Manager) runQuery(ctx context.Context, q *customcheck.Query, remote bool, since time.Time) customcheck.Result {
	res := customcheck.Result{StartedAt: m.o.Now().UTC()}
	d, password, err := m.open(q.Database)
	if err != nil {
		return m.failed(res, err)
	}
	if remote && !d.SQLFromOpenlog {
		return m.failed(res, code("not_allowed"))
	}
	limit, send := customcheck.MaxRows, customcheck.SampleRows
	switch q.Kind {
	case customcheck.KindNumber:
		limit, send = 1, 1
	case customcheck.KindEvents:
		limit, send = customcheck.EventRows, customcheck.EventRows
	}
	// One more than counts, to know whether there are more.
	rows, err := m.rows(ctx, d.Connection(q.SQL, time.Duration(q.TimeoutSeconds)*time.Second), password, q.Columns, since, limit+1)
	if err != nil {
		return m.failed(res, err)
	}
	res.Status = customcheck.StatusOK
	if q.Kind == customcheck.KindNumber {
		if len(rows) != 1 {
			return m.failed(res, code("not_one_row"))
		}
		if rows[0][0] == nil {
			return m.failed(res, code("no_value"))
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(*rows[0][0]), 64)
		if err != nil || v-v != 0 { // NaN and infinity compare with nothing
			return m.failed(res, code("not_a_number"))
		}
		if d.EffectiveValues() == customcheck.ValuesShown {
			res.Value = &v
		}
		if q.Holds(v) {
			res.Status = customcheck.StatusViolated
		}
	} else {
		res.Truncated = len(rows) > limit
		rows = rows[:min(len(rows), limit)]
		if len(rows) > q.AllowedRows {
			res.Status = customcheck.StatusViolated
		}
	}
	res.RowCount = len(rows)
	if res.Status == customcheck.StatusViolated && len(q.Columns) > 0 {
		for _, r := range rows[:min(len(rows), send)] {
			res.Rows = append(res.Rows, m.row(q, r, d.EffectiveValues()))
		}
	}
	res.Millis = m.o.Now().Sub(res.StartedAt).Milliseconds()
	return res
}

func (m *Manager) row(q *customcheck.Query, cells []sqlcheck.Cell, values string) customcheck.Row {
	first := "\x00NULL"
	if cells[0] != nil {
		first = *cells[0]
	}
	out := customcheck.Row{Key: hash(m.state.Key, first), Values: []string{}}
	if values == customcheck.ValuesNone {
		return out
	}
	for i, c := range cells {
		mask := q.Columns[i].Mask
		if q.Kind == customcheck.KindNumber && i == 0 {
			mask = customcheck.MaskNone // the number itself, which is compared in the open
		}
		out.Values = append(out.Values, show(m.state.Key, c, mask, values))
	}
	return out
}

func (m *Manager) runInspection(ctx context.Context, in customcheck.Inspection) customcheck.Result {
	res := customcheck.Result{StartedAt: m.o.Now().UTC()}
	d, password, err := m.open(in.Database)
	if err != nil {
		return m.failed(res, err)
	}
	if res.Problems, err = m.inspect(ctx, d.Connection("", customcheck.DefaultTimeout), password, in); err != nil {
		return m.failed(res, err)
	}
	res.Status = customcheck.StatusOK
	if len(res.Problems) > 0 {
		res.Status = customcheck.StatusViolated
	}
	res.Millis = m.o.Now().Sub(res.StartedAt).Milliseconds()
	return res
}

// ---- exchange with openlog ----

func (m *Manager) exchangeLoop(ctx context.Context) {
	wait := time.Duration(0)
	for {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		poll, err := m.exchange(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			if msg := err.Error(); msg != m.lastErr {
				m.o.Log.Warn("custom checks: openlog did not take the results; they are kept and sent again", "error", err, "retry_in", poll)
				m.lastErr = msg
			}
		} else if m.lastErr != "" {
			m.lastErr = ""
			m.o.Log.Info("custom checks: openlog takes results again")
		}
		wait = time.Duration(float64(poll) * (0.9 + 0.2*mrand.Float64()))
		if err != nil {
			continue
		}
		// A result goes out at once, a few together.
		select {
		case <-ctx.Done():
			return
		case <-time.After(minExchangeGap):
		}
		rest := time.NewTimer(max(wait-minExchangeGap, 0))
		select {
		case <-ctx.Done():
			rest.Stop()
			return
		case <-m.kick:
			rest.Stop()
		case <-rest.C:
		}
		wait = 0
	}
}

func (m *Manager) request() (customcheck.Request, []jobKey) {
	req := customcheck.Request{HostID: m.o.HostID, HostName: m.o.HostName, Agent: m.o.AgentVersion, Databases: []customcheck.Database{},
		Checks: []customcheck.HostCheck{}, Results: []customcheck.Result{}}
	for i := range m.o.Config.Databases {
		d := &m.o.Config.Databases[i]
		req.Databases = append(req.Databases, customcheck.Database{Name: d.Name, Engine: d.Engine, RemoteSQL: d.SQLFromOpenlog, Values: d.EffectiveValues()})
	}
	for i := range m.o.Config.Checks {
		c := &m.o.Config.Checks[i]
		q := &c.Definition
		cols := q.Columns
		if cols == nil {
			cols = []customcheck.Column{}
		}
		req.Checks = append(req.Checks, customcheck.HostCheck{Name: c.Name, Title: c.Title, Severity: c.Severity, Remediation: c.Remediation, Kind: q.Kind,
			Database: q.Database, Columns: cols, AllowedRows: q.AllowedRows, Operator: q.Operator, Threshold: q.Threshold,
			IntervalSeconds: q.IntervalSeconds, TimeoutSeconds: q.TimeoutSeconds})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	req.Revision, req.Tests = m.revision, slices.Clone(m.tests)
	var keys []jobKey
	for k, r := range m.pending {
		keys = append(keys, k)
		req.Results = append(req.Results, r)
	}
	return req, keys
}

// exchange delivers what is pending and takes the checks. It returns when to ask again.
func (m *Manager) exchange(ctx context.Context) (time.Duration, error) {
	req, keys := m.request()
	resp, err := m.post(ctx, req)
	if err != nil {
		if errors.Is(err, errUnsupported) {
			return unsupportedPoll, err
		}
		return defaultPoll, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	moved := false
	for i, k := range keys {
		sent := req.Results[i]
		if cur, ok := m.pending[k]; ok && cur.StartedAt.Equal(sent.StartedAt) {
			delete(m.pending, k)
		}
		if j := m.jobs[k]; j != nil && j.query.Kind == customcheck.KindEvents && sent.Status != customcheck.StatusError {
			m.state.Cursors[cursorKey(k)], moved = sent.StartedAt, true
		}
	}
	m.tests = m.tests[len(req.Tests):]
	if resp.Revision != m.revision {
		m.apply(resp)
		moved = true
	}
	if moved {
		m.saveState()
	}
	for _, t := range resp.Tests {
		m.wg.Go(func() { m.runTest(ctx, t) })
	}
	poll := time.Duration(resp.PollSeconds) * time.Second
	if poll <= 0 {
		poll = defaultPoll
	}
	return min(max(poll, minPoll), maxPoll), nil
}

// apply replaces the checks that come from the server. One that did not change keeps its schedule.
func (m *Manager) apply(resp *customcheck.Response) {
	m.revision = resp.Revision
	want := map[jobKey]*job{}
	for _, c := range resp.Checks {
		j := &job{key: jobKey{fromServer, c.ID}, version: c.Version, query: c.Query}
		if err := j.query.Normalize(); err != nil || len(want) >= customcheck.MaxChecks {
			m.o.Log.Warn("custom check from openlog is not run", "check", c.ID, "error", err)
			continue
		}
		j.every = time.Duration(j.query.IntervalSeconds) * time.Second
		want[j.key] = j
	}
	for _, in := range resp.Inspections {
		want[jobKey{inspection, in.ID}] = &job{key: jobKey{inspection, in.ID}, version: in.Version, inspect: in, every: customcheck.DefaultInterval}
	}
	for k, j := range m.jobs {
		if k.source == fromHost {
			continue
		}
		if n, ok := want[k]; ok && n.version == j.version {
			delete(want, k)
			continue
		} else if !ok {
			delete(m.state.Cursors, cursorKey(k))
		}
		delete(m.jobs, k)
		delete(m.pending, k)
	}
	for _, j := range want {
		m.add(j)
	}
	m.o.Log.Info("custom checks from openlog applied", "checks", len(resp.Checks), "audits", len(resp.Inspections))
}

func (m *Manager) runTest(ctx context.Context, t customcheck.Check) {
	select {
	case m.sem <- struct{}{}:
	case <-ctx.Done():
		return
	}
	defer func() { <-m.sem }()
	var res customcheck.Result
	if err := t.Query.Normalize(); err != nil {
		res = m.failed(customcheck.Result{StartedAt: m.o.Now().UTC()}, code("invalid_definition"))
	} else {
		res = m.runQuery(ctx, &t.Query, true, m.o.Now().Add(-testLookback))
	}
	if ctx.Err() != nil {
		return
	}
	res.Check = t.ID
	res.Rows = res.Rows[:min(len(res.Rows), customcheck.SampleRows)]
	m.mu.Lock()
	m.tests = append(m.tests, res)
	m.mu.Unlock()
	m.wake()
}

var errUnsupported = errors.New("this openlog has no custom checks")

func (m *Manager) post(ctx context.Context, in customcheck.Request) (*customcheck.Response, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(m.o.Endpoint, "/")+customcheck.Path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(exporter.LicenseHeader, m.o.LicenseKey)
	req.Header.Set("User-Agent", m.o.UserAgent)
	sig, err := m.o.Identity.Sign(hostidentity.Request{Method: http.MethodPost, Path: customcheck.Path, LicenseKey: m.o.LicenseKey,
		BodySHA256: hostidentity.BodyDigest(body)}, time.Now())
	if err != nil {
		return nil, err
	}
	req.Header.Set(hostidentity.Header, sig)
	resp, err := m.o.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNotImplemented:
		return nil, errUnsupported
	case resp.StatusCode != http.StatusOK:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var out customcheck.Response
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponse)).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &out, nil
}
