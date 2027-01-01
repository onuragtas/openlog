package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

// fakeOpenlog hands out one job and remembers what it is told.
type fakeOpenlog struct {
	*httptest.Server
	mu         sync.Mutex
	job        *Job
	stop       string
	beats      int
	claims     []Claim
	results    []security.Results
	machines   []string // bodies, while there is no result yet
	failFirst  int
	resultCode int
}

func newFakeOpenlog(t *testing.T, j *Job) *fakeOpenlog {
	f := &fakeOpenlog{job: j, resultCode: 200}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ola_key" {
			w.WriteHeader(401)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/claim"):
			var c Claim
			_ = json.NewDecoder(r.Body).Decode(&c)
			f.claims = append(f.claims, c)
			job := f.job
			if c.Paused {
				job = nil
			} else {
				f.job = nil
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"job": job, "reason": "nothing is due"})
		case strings.HasSuffix(r.URL.Path, "/heartbeat"):
			f.beats++
			_ = json.NewEncoder(w).Encode(map[string]any{"stop": f.stop != "", "reason": f.stop})
		case strings.HasSuffix(r.URL.Path, "/machines"):
			b, _ := io.ReadAll(r.Body)
			if len(f.results) == 0 {
				f.machines = append(f.machines, string(b))
			}
			_, _ = io.WriteString(w, "{}")
		case strings.HasSuffix(r.URL.Path, "/results"):
			if f.failFirst > 0 {
				f.failFirst--
				w.WriteHeader(503)
				return
			}
			var in security.Results
			_ = json.NewDecoder(r.Body).Decode(&in)
			f.results = append(f.results, in)
			w.WriteHeader(f.resultCode)
			_, _ = io.WriteString(w, "{}")
		}
	}))
	t.Cleanup(f.Close)
	return f
}

type fakeEngine struct {
	scan func(ctx context.Context, j *Job) ([]security.ResultsFinding, error)
}

func (e fakeEngine) Status(context.Context) security.ScannerEngine {
	return security.ScannerEngine{Name: "fake", Ready: true}
}
func (e fakeEngine) Scan(ctx context.Context, j *Job, report func(string, int)) ([]security.ResultsFinding, error) {
	report("working", 50)
	return e.scan(ctx, j)
}

type fakePressure struct {
	mu   sync.Mutex
	busy string
}

func (p *fakePressure) Busy(bool) string { p.mu.Lock(); defer p.mu.Unlock(); return p.busy }
func (p *fakePressure) set(v string)     { p.mu.Lock(); defer p.mu.Unlock(); p.busy = v }

func testRunner(f *fakeOpenlog, scan func(ctx context.Context, j *Job) ([]security.ResultsFinding, error)) (*Runner, *fakePressure) {
	p := &fakePressure{}
	return &Runner{client: NewClient(f.URL, "ola_key"), engines: map[string]Engine{"openvas": fakeEngine{scan}}, pressure: p, instance: "t", poll: 10 * time.Millisecond,
		log: slog.New(slog.NewTextHandler(io.Discard, nil)), heartbeat: 10 * time.Millisecond, watch: 5 * time.Millisecond, sendFor: 5 * time.Second, stopFor: 2 * time.Second}, p
}

func (f *fakeOpenlog) wait(t *testing.T, r *Runner, ctx context.Context) security.Results { //nolint:revive // t first
	t.Helper()
	done := make(chan struct{})
	ctx, cancel := context.WithCancel(ctx)
	go func() { defer close(done); _ = r.Run(ctx) }()
	defer func() { cancel(); <-done }()
	for range 1000 {
		f.mu.Lock()
		n := len(f.results)
		f.mu.Unlock()
		if n > 0 {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.results[n-1]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("no results")
	return security.Results{}
}

func testJob() *Job {
	return &Job{ID: "j1", Scan: "openvas", Scanner: "openlog-openvas", Scope: "host:h1", Ref: "h1", Addresses: []string{"10.0.0.1"}, StartedAt: time.Now(), DeadlineAt: time.Now().Add(time.Hour)}
}

var one = []security.ResultsFinding{{RuleID: "r", Severity: "high", Title: "t"}}

// What a run claims decides what openlog closes, so everything but an undisturbed end is not complete.
func TestTheOutcomeOfAScan(t *testing.T) {
	block := func(ctx context.Context, _ *Job) ([]security.ResultsFinding, error) {
		<-ctx.Done()
		return one, ctx.Err()
	}
	for _, c := range []struct {
		name    string
		scan    func(ctx context.Context, j *Job) ([]security.ResultsFinding, error)
		prepare func(f *fakeOpenlog, p *fakePressure, j *Job)
		status  string
		problem string
		found   int
	}{
		{"complete", func(context.Context, *Job) ([]security.ResultsFinding, error) { return one, nil }, nil, security.RunComplete, "", 1},
		{"nothing found", func(context.Context, *Job) ([]security.ResultsFinding, error) { return nil, nil }, nil, security.RunComplete, "", 0},
		{"incomplete", func(context.Context, *Job) ([]security.ResultsFinding, error) { return one, incomplete("half") }, nil, security.RunPartial, "half", 1},
		{"failed", func(context.Context, *Job) ([]security.ResultsFinding, error) { return nil, errors.New("down") }, nil, security.RunFailed, "down", 0},
		{"crashed", func(context.Context, *Job) ([]security.ResultsFinding, error) { panic("hostile answer") }, nil, security.RunFailed, "hostile answer", 0},
		{"openlog says stop", block, func(f *fakeOpenlog, _ *fakePressure, _ *Job) { f.stop = "stopped by a@b.c" }, security.RunPartial, "stopped by a@b.c", 1},
		{"an engine that ends quietly when it is stopped is not complete", func(ctx context.Context, _ *Job) ([]security.ResultsFinding, error) { <-ctx.Done(); return nil, nil },
			func(f *fakeOpenlog, _ *fakePressure, _ *Job) { f.stop = "x" }, security.RunPartial, "stopped: x", 0},
		{"the time is over", block, func(_ *fakeOpenlog, _ *fakePressure, j *Job) { j.DeadlineAt = time.Now().Add(20 * time.Millisecond) }, security.RunPartial, "time for this scan is over", 1},
		{"no such engine", nil, func(_ *fakeOpenlog, _ *fakePressure, j *Job) { j.Scan = "other" }, security.RunFailed, "no engine", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			j := testJob()
			f := newFakeOpenlog(t, j)
			r, p := testRunner(f, c.scan)
			if c.prepare != nil {
				c.prepare(f, p, j)
			}
			got := f.wait(t, r, t.Context())
			if got.Run.Status != c.status || !strings.Contains(got.Run.Error, c.problem) || len(got.Findings) != c.found || got.Run.ID != "j1" || got.Run.Scope[0] != "host:h1" {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestPressureStopsAScanAndKeepsTheNextFromStarting(t *testing.T) {
	f := newFakeOpenlog(t, testJob())
	var p *fakePressure
	r, p := testRunner(f, func(ctx context.Context, _ *Job) ([]security.ResultsFinding, error) {
		p.set("io pressure is 80%")
		<-ctx.Done()
		return one, ctx.Err()
	})
	got := f.wait(t, r, t.Context())
	if got.Run.Status != security.RunPartial || !strings.Contains(got.Run.Error, "io pressure is 80%") {
		t.Fatalf("%+v", got.Run)
	}
	f = newFakeOpenlog(t, testJob())
	r, p = testRunner(f, func(context.Context, *Job) ([]security.ResultsFinding, error) { return nil, nil })
	p.set("memory pressure is 9%")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_ = r.Run(ctx)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.job == nil || len(f.claims) == 0 || !f.claims[0].Paused || f.claims[0].State != "memory pressure is 9%" {
		t.Fatalf("%+v", f.claims)
	}
}

func TestAStoppedScannerStillReports(t *testing.T) {
	f := newFakeOpenlog(t, testJob())
	ctx, cancel := context.WithCancel(t.Context())
	r, _ := testRunner(f, func(sctx context.Context, _ *Job) ([]security.ResultsFinding, error) {
		cancel()
		<-sctx.Done()
		return one, sctx.Err()
	})
	got := f.wait(t, r, ctx)
	if got.Run.Status != security.RunPartial || len(got.Findings) != 1 || !strings.Contains(got.Run.Error, "the scanner was stopped") {
		t.Fatalf("%+v", got)
	}
}

func TestResultsGoInPartsAndAreTriedAgain(t *testing.T) {
	f := newFakeOpenlog(t, testJob())
	f.failFirst = 1
	c := NewClient(f.URL, "ola_key")
	if err := c.Send(t.Context(), testJob(), security.RunComplete, "", make([]security.ResultsFinding, 2*resultsPart+1)); err != nil {
		t.Fatal(err)
	}
	if len(f.results) != 3 || !f.results[0].Run.More || !f.results[1].Run.More || f.results[2].Run.More || len(f.results[2].Findings) != 1 {
		t.Fatalf("%d parts", len(f.results))
	}
	f.resultCode = 404 // openlog gave the scan up
	if err := c.Send(t.Context(), testJob(), security.RunComplete, "", nil); err == nil {
		t.Fatal("no error")
	}
}

func TestTheKeyIsNotSentToARedirect(t *testing.T) {
	hits := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer srv.Close()
	if _, err := NewClient(srv.URL, "ola_key").Claim(t.Context(), Claim{}); err == nil || hits != 0 {
		t.Fatalf("%v, %d requests", err, hits)
	}
}

// The programs read hostile input: they see neither the key nor anything else of the scanner's environment.
func TestProgramsGetNoSecrets(t *testing.T) {
	t.Setenv("OPENLOG_SCANNER_API_KEY", "ola_secret")
	t.Setenv("HTTPS_PROXY", "http://elsewhere")
	var out strings.Builder
	dir := t.TempDir()
	if _, err := program(t.Context(), dir, []string{"A=b"}, "/usr/bin/env", nil, func(l []byte) error { fmt.Fprintln(&out, string(l)); return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "ola_secret") || strings.Contains(out.String(), "elsewhere") || !strings.Contains(out.String(), "HOME="+dir) || !strings.Contains(out.String(), "A=b") {
		t.Fatal(out.String())
	}
}

func TestAProgramEndsWithItsChildren(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "s")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n(sleep 3; touch "+dir+"/survived) &\nsleep 30\n"), 0o700); err != nil { //nolint:gosec // a script
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	began := time.Now()
	if _, err := program(ctx, dir, nil, script, nil, nil); err == nil || time.Since(began) > 2*time.Second {
		t.Fatalf("%v after %s", err, time.Since(began))
	}
	time.Sleep(3200 * time.Millisecond)
	if _, err := os.Stat(dir + "/survived"); err == nil {
		t.Fatal("a child went on")
	}
}

func TestLoadConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(file, []byte("ola_file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	load := func(kv ...string) (Config, error) {
		m := map[string]string{"OPENLOG_SCANNER_API_URL": "https://apm.resoft.org/", "OPENLOG_SCANNER_API_KEY_FILE": file}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return LoadConfig(func(k string) string { return m[k] })
	}
	c, err := load("OPENLOG_SCANNER_SCANS", "trivy, domain")
	if err != nil || c.APIKey != "ola_file" || c.APIURL != "https://apm.resoft.org" || !c.Scans["domain"] || c.Scans["nuclei"] || !c.Pressure.Required {
		t.Fatalf("%+v %v", c, err)
	}
	for _, kv := range [][]string{{"OPENLOG_SCANNER_API_URL", ""}, {"OPENLOG_SCANNER_API_URL", "ftp://x"}, {"OPENLOG_SCANNER_API_URL", "https://u:p@x"}, {"OPENLOG_SCANNER_API_KEY_FILE", "/nonexistent"},
		{"OPENLOG_SCANNER_SCANS", "nmap"}, {"OPENLOG_SCANNER_POLL_SECONDS", "0"}, {"OPENLOG_SCANNER_MAX_IO_PRESSURE", "101"}} {
		if _, err := load(kv...); err == nil {
			t.Errorf("%v was accepted", kv)
		}
	}
}

func TestPressure(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	line := func(kind string, avg10, avg60 float64) string {
		return fmt.Sprintf("%s avg10=%.2f avg60=%.2f avg300=0.00 total=1\n", kind, avg10, avg60)
	}
	calm := func() {
		for _, r := range []string{"cpu", "memory", "io"} {
			write("pressure/"+r, line("some", 1, 1)+line("full", 0, 0))
		}
	}
	limits := PressureLimits{CPU: 40, Memory: 5, IO: 30, Required: true}
	busy := func(running bool, idle int) string {
		write("stat", "cpu  100 0 100 1000 0 0 0 0 0 0\n")
		p := NewPressure(limits, dir)
		write("stat", fmt.Sprintf("cpu  %d 0 100 %d 0 0 0 0 0 0\n", 200-idle, 1000+idle))
		p.at = time.Now().Add(-5 * time.Second)
		return p.Busy(running)
	}
	calm()
	if got := busy(false, 50); got != "" {
		t.Fatal(got)
	}
	write("pressure/memory", line("some", 50, 50)+line("full", 2, 9))
	if got := busy(false, 50); !strings.Contains(got, "memory pressure is 9%") {
		t.Errorf("the last minute does not count: %q", got)
	}
	if got := busy(true, 50); got != "" {
		t.Errorf("a running scan is stopped for what is over: %q", got)
	}
	calm()
	write("pressure/io", line("some", 90, 90)+line("full", 31, 0))
	if got := busy(true, 50); !strings.Contains(got, "io pressure") {
		t.Errorf("%q", got)
	}
	calm()
	write("pressure/cpu", line("some", 95, 95)) // a scan at its own CPU limit looks like this
	if got := busy(true, 60); got != "" {
		t.Errorf("a scan would stop itself: %q", got)
	}
	if got := busy(true, 3); !strings.Contains(got, "cpu pressure") {
		t.Errorf("%q", got)
	}
	if err := os.RemoveAll(filepath.Join(dir, "pressure")); err != nil {
		t.Fatal(err)
	}
	if got := busy(false, 50); got == "" {
		t.Error("an unknown pressure is taken for none")
	}
	limits.Required = false
	if got := busy(false, 50); got != "" {
		t.Error(got)
	}
}
