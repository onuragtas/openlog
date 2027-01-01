package scanner

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	stdlog "log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/version"
)

var quietHTTP = stdlog.New(io.Discard, "", 0)

// Engine runs one kind of scan.
type Engine interface {
	// Status says whether the engine can work now, and its versions.
	Status(ctx context.Context) security.ScannerEngine
	// Scan looks at the target. An error means that the scan did not see all of it: with *Incomplete the findings are what it did see, and
	// any other error that it cannot conclude anything. report is called with what is being done and how much of it in percent.
	Scan(ctx context.Context, j *Job, report func(phase string, progress int)) ([]security.ResultsFinding, error)
}

// Incomplete is the error of a scan that saw part of its target.
type Incomplete struct{ Reason string }

func (e *Incomplete) Error() string { return e.Reason }

func incomplete(format string, args ...any) error { return &Incomplete{fmt.Sprintf(format, args...)} }

// Runner asks for scans and runs them one at a time.
type Runner struct {
	client   *Client
	engines  map[string]Engine
	pressure interface{ Busy(running bool) string }
	instance string
	alive    string
	poll     time.Duration
	log      *slog.Logger

	// identity finds the key; nil = client has it. cfg is what the engines are made from, together with remote.
	identity *identity
	cfg      Config
	remote   string // revision of the settings that the engines were made with; "" = none yet

	// Times that tests shorten.
	heartbeat, watch, sendFor, stopFor time.Duration
}

// NewRunner creates a runner. Its engines know the environment only until openlog has told it the settings from the console.
func NewRunner(cfg Config, log *slog.Logger) *Runner {
	hiddenDir = cfg.StateDir
	return &Runner{engines: newEngines(cfg, nil), pressure: confine.NewPressure(cfg.Pressure, "/proc"), instance: cfg.Instance, alive: cfg.AliveFile,
		identity: &identity{cfg: cfg, log: log, refused: map[string]bool{}}, cfg: cfg,
		poll: cfg.PollInterval, log: log, heartbeat: 30 * time.Second, watch: 5 * time.Second, sendFor: 10 * time.Minute, stopFor: 45 * time.Second}
}

// scanOrder is the order engines are listed in.
var scanOrder = []string{"openvas", "nuclei", "trivy", "github", "domain", "discovery"}

func (r *Runner) claim(ctx context.Context) Claim {
	c := Claim{Instance: r.instance, Version: version.String(), Engines: []security.ScannerEngine{}, Environment: r.cfg.Environment, Features: security.ScanFeatures}
	for _, name := range scanOrder {
		if e := r.engines[name]; e != nil {
			sctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			st := e.Status(sctx)
			cancel()
			st.Scan = name
			c.Engines = append(c.Engines, st)
		}
	}
	if busy := r.pressure.Busy(false); busy != "" {
		c.Paused, c.State = true, busy
	}
	return c
}

// Run works until ctx is done.
func (r *Runner) Run(ctx context.Context) error {
	last := ""
	for ctx.Err() == nil {
		r.touch()
		if !r.identify(ctx) {
			// Nothing to ask with. The file with the key is looked at again soon, which costs openlog nothing.
			r.pause(ctx, min(r.poll, 10*time.Second))
			continue
		}
		c := r.claim(ctx)
		got, err := r.client.Claim(ctx, c)
		switch {
		case r.identity != nil && unauthorized(err):
			r.identity.refused[r.client.key] = true
			continue
		case err != nil && ctx.Err() == nil:
			r.log.Warn("cannot ask openlog for work", "err", err)
		case got.Job != nil:
			r.configure(ctx, got.ConfigRevision) // what was changed a moment ago is meant for this scan too
			r.run(ctx, got.Job)
			last = ""
			continue
		case err == nil:
			if r.configure(ctx, got.ConfigRevision) {
				continue // what it can do may have changed
			}
			reason := got.Reason
			if c.Paused {
				reason = c.State
			}
			if reason != last {
				r.log.Info("waiting", "reason", reason)
				last = reason
			}
		}
		r.pause(ctx, r.poll)
	}
	return nil
}

func (r *Runner) pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// identify makes sure that there is a key to ask with.
func (r *Runner) identify(ctx context.Context) bool {
	if r.identity == nil {
		return true
	}
	c := r.identity.credentials(ctx)
	if c == nil {
		return false
	}
	if r.client == nil || r.client.key != c.APIKey {
		r.client, r.instance = NewClient(c.APIURL, c.APIKey), c.Instance
		// The settings of the organization before must not stay, and its token least of all.
		r.remote, r.engines = "", newEngines(r.cfg, nil)
	}
	return true
}

func (r *Runner) touch() {
	if r.alive != "" {
		_ = os.WriteFile(r.alive, []byte(time.Now().UTC().Format(time.RFC3339)), 0o600)
	}
}

// stopped is the cause of a scan that was told to stop.
type stopped struct{ reason string }

func (s stopped) Error() string { return s.reason }

// progress is what the heartbeat tells openlog.
type progress struct {
	mu      sync.Mutex
	phase   string
	percent int
}

func (p *progress) set(phase string, percent int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.phase, p.percent = phase, percent
}

func (p *progress) get() (string, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.phase, p.percent
}

// run runs one scan and sends its outcome. It goes on for a while after ctx is done, to report what was found until then.
func (r *Runner) run(ctx context.Context, j *Job) {
	log := r.log.With("job", j.ID, "scan", j.Scan, "scope", j.Scope)
	log.Info("scan started", "addresses", j.Addresses, "deadline", j.DeadlineAt)
	began := time.Now()
	engine := r.engines[j.Scan]
	p := &progress{phase: "starting"}

	scanCtx, stop := context.WithCancelCause(context.WithoutCancel(ctx))
	defer stop(nil)
	defer context.AfterFunc(ctx, func() { stop(stopped{"the scanner was stopped"}) })()
	// openlog says the same, but it may not be reachable.
	timer := time.AfterFunc(time.Until(j.DeadlineAt), func() { stop(stopped{"the time for this scan is over"}) })
	defer timer.Stop()

	var (
		findings []security.ResultsFinding
		err      error
	)
	// The heartbeat goes on until the results are sent: a scan whose lease ends counts as failed.
	beatCtx, endBeat := context.WithCancel(context.WithoutCancel(ctx))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); r.beat(beatCtx, j, p, stop, log) }()
	if len(security.LightScans([]string{j.Scan})) == 0 { // one that only reads an API puts no load on the machine
		wg.Add(1)
		go func() { defer wg.Done(); r.watchPressure(scanCtx, stop) }()
	}
	if engine == nil {
		err = fmt.Errorf("this scanner has no engine for %s", j.Scan)
	} else {
		findings, err = scanSafely(engine, scanCtx, j, p.set)
	}
	status, problem := outcome(scanCtx, err)
	stop(nil)
	p.set("sending results", 100)
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.sendFor)
	if ctx.Err() != nil {
		cancel()
		sendCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), r.stopFor)
	}
	var serr error
	if len(j.machines) > 0 {
		if serr = r.client.SendMachines(sendCtx, j); serr != nil {
			// Ended all the same, so that openlog does not wait for a scan that is over.
			status, problem = security.RunFailed, "the machines that were found could not be sent: "+serr.Error()
		}
	}
	if len(j.facts) > 0 && j.knows(security.FeatureFacts) {
		if serr = r.client.SendFacts(sendCtx, j); serr != nil {
			status, problem = security.RunPartial, "what was found could not be compared with the last scan: "+serr.Error()
		}
	}
	serr = r.client.Send(sendCtx, j, status, problem, findings)
	cancel()
	endBeat()
	wg.Wait()
	if serr != nil {
		log.Error("cannot send the results; openlog will record the scan as failed", "err", serr, "status", status, "findings", len(findings))
		return
	}
	log.Info("scan finished", "status", status, "problem", problem, "findings", len(findings), "seconds", int(time.Since(began).Seconds()))
}

// scanSafely turns a panic over a hostile answer into a failed scan.
func scanSafely(e Engine, ctx context.Context, j *Job, report func(string, int)) (f []security.ResultsFinding, err error) { //nolint:revive // ctx follows its engine
	defer func() {
		if p := recover(); p != nil {
			f, err = nil, fmt.Errorf("the scan crashed: %v", p)
		}
	}()
	return e.Scan(ctx, j, report)
}

// outcome decides what a scan may claim. Only one that ran to its end undisturbed is complete.
func outcome(ctx context.Context, err error) (status, problem string) {
	var (
		s   stopped
		inc *Incomplete
	)
	switch {
	case ctx.Err() != nil && errors.As(context.Cause(ctx), &s):
		return security.RunPartial, "stopped: " + s.reason
	case ctx.Err() != nil:
		return security.RunPartial, "stopped"
	case errors.As(err, &inc):
		return security.RunPartial, inc.Reason
	case err != nil:
		return security.RunFailed, err.Error()
	}
	return security.RunComplete, ""
}

func (r *Runner) beat(ctx context.Context, j *Job, p *progress, stop context.CancelCauseFunc, log *slog.Logger) {
	t := time.NewTicker(r.heartbeat)
	defer t.Stop()
	for {
		r.touch()
		phase, percent := p.get()
		reason, err := r.client.Heartbeat(ctx, j.ID, phase, percent)
		switch {
		case ctx.Err() != nil:
			return
		case final(err):
			stop(stopped{"openlog no longer waits for this scan"})
		case err != nil:
			log.Warn("heartbeat failed", "err", err)
		case reason != "":
			stop(stopped{reason})
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// watchPressure stops the scan when the machine has been under pressure for three readings in a row.
func (r *Runner) watchPressure(ctx context.Context, stop context.CancelCauseFunc) {
	t := time.NewTicker(r.watch)
	defer t.Stop()
	for high := 0; ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		busy := r.pressure.Busy(true)
		if busy == "" {
			high = 0
			continue
		}
		if high++; high == 3 {
			stop(stopped{"the machine is under pressure: " + busy})
			return
		}
	}
}

// Healthy reports whether the loop turned recently.
func Healthy(aliveFile string, within time.Duration) error {
	st, err := os.Stat(aliveFile)
	if err != nil {
		return err
	}
	if age := time.Since(st.ModTime()); age > within {
		return fmt.Errorf("the scanner has not moved for %s", age.Round(time.Second))
	}
	return nil
}

// program runs one of the bundled programs. It gets an environment of its own, so no secret of the scanner's, cannot open the directory
// with the scanner's key (internal/confine), and its output is handed over line by line. The whole process group ends with ctx.
func program(ctx context.Context, dir string, env []string, path string, args []string, line func([]byte) error) (stderr string, err error) {
	path, args = sandboxed(path, args)
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = append([]string{"PATH=/usr/bin:/bin", "HOME=" + dir, "TMPDIR=" + dir, "XDG_CONFIG_HOME=" + filepath.Join(dir, "config"), "XDG_CACHE_HOME=" + filepath.Join(dir, "cache"), "NO_COLOR=1"}, env...)
	confine.OwnGroup(cmd)
	cmd.WaitDelay = 10 * time.Second
	tail := &tailBuffer{max: 8 << 10}
	cmd.Stderr = tail
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64<<10), 32<<20)
	var lineErr error
	for sc.Scan() {
		if lineErr == nil && line != nil {
			lineErr = line(sc.Bytes())
		}
	}
	if serr := sc.Err(); serr != nil && lineErr == nil && ctx.Err() == nil {
		lineErr = fmt.Errorf("unexpected output: %w", serr)
		_ = cmd.Cancel()
	}
	err = cmd.Wait()
	return tail.String(), errors.Join(lineErr, err)
}

// tailBuffer keeps the last bytes written to it.
type tailBuffer struct {
	max int
	b   []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if over := len(t.b) - t.max; over > 0 {
		t.b = bytes.Clone(t.b[over:])
	}
	return len(p), nil
}

// String is the last lines that say something, short enough for an error message.
func (t *tailBuffer) String() string {
	lines := strings.Split(strings.TrimSpace(string(t.b)), "\n")
	return security.Clean(strings.Join(lines[max(0, len(lines)-3):], " "), 600)
}

// tempDir creates a directory for one scan and returns how to remove it.
func tempDir(parent string) (string, func(), error) {
	dir, err := os.MkdirTemp(parent, "scan-")
	return dir, func() { _ = os.RemoveAll(dir) }, err
}
