package reviewer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/confine"
	"github.com/onuragtas/openlog/internal/version"
)

const (
	// idlePoll is how often it asks while no organization wants a reviewer. Nothing else happens then.
	idlePoll = 20 * time.Second
	// statusEvery is how often it asks Claude Code whether somebody is signed in, which starts a program. A sign-in is seen at once (touched), and a
	// review that fails for it too.
	statusEvery = 30 * time.Minute
	// retryTool is how often it asks again after Claude Code did not start: right after a restart of the host the disk can be too busy for that.
	retryTool      = time.Minute
	updateEvery    = 24 * time.Hour
	retryInstall   = 10 * time.Minute
	heartbeatEvery = 15 * time.Second
	statusTime     = time.Minute
	installTime    = 30 * time.Minute
	testTime       = 2 * time.Minute
	finishTime     = 30 * time.Second
)

// States openlog knows (security.ReviewerStates).
const (
	stateReady         = "ready"
	stateNotInstalled  = "not_installed"
	stateInstalling    = "installing"
	stateInstallFailed = "install_failed"
	stateSignedOut     = "signed_out"
	stateToolFailed    = "tool_failed"
	stateBusy          = "busy_machine"
	stateIdle          = "idle" // nobody wants it, so nothing was started to find out
)

// tool is a profile.
type tool interface {
	run(ctx context.Context, w *Work, ask Ask) outcome
}

// Runner is the running reviewer.
type Runner struct {
	cfg      Config
	log      *slog.Logger
	client   *client
	tool     tool
	claude   *claudeCode // nil = another command
	install  *installer
	pressure interface{ Busy(running bool) string }

	wanted  bool
	state   string // "" = not looked yet
	looked  time.Time
	touched time.Time
	said    string

	mu         sync.Mutex
	installing bool
	failedAt   time.Time
	updatedAt  time.Time
}

// NewRunner creates the reviewer.
func NewRunner(cfg Config, log *slog.Logger) (*Runner, error) {
	r := &Runner{cfg: cfg, log: log, client: newClient(cfg), pressure: confine.NewPressure(cfg.Pressure, "/proc")}
	if cfg.Tool == ToolCommand {
		r.tool = &command{argv: cfg.Command, home: cfg.home(), ports: cfg.Ports, log: log}
		return r, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	r.claude = &claudeCode{home: cfg.home(), model: cfg.Model, ports: cfg.Ports, log: log, self: self}
	r.tool, r.install = r.claude, newInstaller(cfg.home())
	return r, nil
}

// Run works until ctx is done.
func (r *Runner) Run(ctx context.Context) error {
	if r.cfg.Token == "" {
		r.log.Info("OPENLOG_REVIEWER_TOKEN is empty, so there is nothing to do. The installer of openlog makes one")
		<-ctx.Done()
		return nil
	}
	for {
		wait := r.turn(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}

// turn asks openlog once, does what there is to do and returns how long to wait.
func (r *Runner) turn(ctx context.Context) time.Duration {
	if r.wanted {
		r.prepare(ctx)
	}
	var p polled
	state := r.current()
	toolVersion := ""
	if r.install != nil {
		toolVersion = r.install.installed()
	}
	err := r.client.post(ctx, "/poll", map[string]any{"version": version.String(), "tool": r.cfg.Tool, "tool_version": toolVersion, "state": state}, &p)
	if err != nil {
		if ctx.Err() == nil {
			r.sayOnce(err)
		}
		return idlePoll
	}
	r.said = ""
	changed := false
	if p.Wanted != r.wanted {
		r.wanted = p.Wanted
		r.log.Info("an organization wants reviews by this reviewer", "wanted", p.Wanted)
		changed = true
	}
	switch {
	case p.Test:
		r.test(ctx)
		return 0
	case p.Job != nil:
		r.review(ctx, p.Job)
		return 0
	case changed:
		return 0
	case !p.Wanted:
		return idlePoll
	}
	return r.cfg.Poll
}

// sayOnce logs a problem when it is new: the next attempt is seconds away.
func (r *Runner) sayOnce(err error) {
	msg := err.Error()
	var se *statusError
	if errors.As(err, &se) && se.status == http.StatusNotFound {
		msg = "openlog does not know this reviewer: it is older, or OPENLOG_REVIEWER_TOKEN is not set there"
	}
	if msg != r.said {
		r.said = msg
		r.log.Warn("cannot ask openlog for work; trying again", "err", msg)
	}
}

// current is what openlog is told.
func (r *Runner) current() string {
	if r.claude == nil {
		if _, err := os.Stat(r.cfg.Command[0]); err != nil {
			return stateNotInstalled
		}
		return r.orBusy(stateReady)
	}
	if !r.wanted {
		return stateIdle
	}
	r.mu.Lock()
	installing, failed := r.installing, !r.failedAt.IsZero()
	r.mu.Unlock()
	if r.install.installed() == "" {
		switch {
		case installing:
			return stateInstalling
		case failed:
			return stateInstallFailed
		}
		return stateNotInstalled
	}
	if r.state == stateReady || r.state == stateToolFailed {
		return r.orBusy(r.state) // a host that is too busy for a review is so for the start of the tool
	}
	return r.state
}

func (r *Runner) orBusy(state string) string {
	if busy := r.pressure.Busy(false); busy != "" {
		return stateBusy
	}
	return state
}

// prepare gets Claude Code when it is missing or old, and looks whether somebody is signed in.
func (r *Runner) prepare(ctx context.Context) {
	if r.claude == nil {
		return
	}
	r.mu.Lock()
	now := time.Now()
	missing := r.install.installed() == ""
	due := now.Sub(r.updatedAt) > updateEvery && now.Sub(r.failedAt) > retryInstall && (missing || r.pressure.Busy(false) == "")
	start := due && !r.installing
	r.installing = r.installing || start
	r.mu.Unlock()
	if start {
		go r.getClaude(ctx)
	}
	if missing {
		return
	}
	if st, err := os.Stat(r.cfg.touched()); err == nil && !st.ModTime().Equal(r.touched) {
		r.touched, r.looked = st.ModTime(), time.Time{}
	}
	every := statusEvery
	if r.state == stateToolFailed {
		every = retryTool
	}
	if r.state == "" || now.Sub(r.looked) > every || r.looked.IsZero() {
		r.look(ctx)
	}
}

func (r *Runner) look(ctx context.Context) {
	sctx, cancel := context.WithTimeout(ctx, statusTime)
	defer cancel()
	ok, err := r.claude.signedIn(sctx)
	if ctx.Err() != nil {
		return
	}
	before := r.state
	switch r.looked = time.Now(); {
	case err != nil:
		r.state = stateToolFailed
		r.log.Error("Claude Code does not start", "err", err)
	case ok:
		r.state = stateReady
	default:
		r.state = stateSignedOut
	}
	if r.state != before {
		r.log.Info("looked at Claude Code", "state", r.state, "version", r.install.installed())
	}
}

// getClaude runs beside the loop: openlog wants to know that it goes on.
func (r *Runner) getClaude(ctx context.Context) {
	ictx, cancel := context.WithTimeout(ctx, installTime)
	defer cancel()
	unlock, err := r.cfg.lock(ictx)
	if err == nil {
		if err = os.MkdirAll(r.cfg.home(), 0o700); err == nil {
			_, err = r.install.install(ictx, func(s string) { r.log.Info(s) })
		}
		unlock()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.installing = false
	if err != nil {
		r.failedAt = time.Now()
		if ctx.Err() == nil {
			r.log.Error("cannot get Claude Code; trying again in ten minutes", "err", err)
		}
		return
	}
	r.failedAt, r.updatedAt = time.Time{}, time.Now()
}

// review makes one review and gives the answer back.
func (r *Runner) review(ctx context.Context, w *Work) {
	log := r.log.With("review_id", w.ID)
	log.Info("review started", "kind", w.Kind)
	started := time.Now()
	path := "/jobs/" + w.ID
	rctx, stop := context.WithDeadline(ctx, w.DeadlineAt.Add(-finishTime))
	defer stop()
	over := false // written by keep before it stops rctx
	kept := make(chan struct{})
	go func() {
		defer close(kept)
		t := time.NewTicker(heartbeatEvery)
		defer t.Stop()
		for {
			select {
			case <-rctx.Done():
				return
			case <-t.C:
			}
			if err := r.client.post(rctx, path+"/heartbeat", map[string]any{}, nil); errors.Is(err, errOver) {
				over = true
				stop()
				return
			}
		}
	}()
	var (
		mu    sync.Mutex // the tool may ask several at once, and openlog numbers them
		asked int
	)
	out := r.tool.run(rctx, w, func(ctx context.Context, name string, input []byte) (*Reply, error) {
		mu.Lock()
		defer mu.Unlock()
		asked++
		if !json.Valid(input) {
			input = []byte("{}")
		}
		var reply Reply
		return &reply, r.client.post(ctx, path+"/ask", map[string]any{"name": name, "input": json.RawMessage(input)}, &reply)
	})
	stop()
	<-kept
	if over {
		log.Info("openlog ended the review")
		return
	}
	if ctx.Err() != nil {
		out = outcome{Code: "reviewer_gone"}
	}
	body := map[string]any{"error_code": out.Code}
	if out.Code == "" {
		body = map[string]any{"answer": out.Answer, "model": out.Model, "usage": out.Usage}
	}
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTime)
	defer cancel()
	if err := r.client.post(fctx, path+"/finish", body, nil); err != nil && !errors.Is(err, errOver) {
		log.Warn("cannot give the answer back", "err", err)
	}
	if out.Code == codeSignedOut {
		r.looked = time.Time{}
	}
	log.Info("review finished", "questions", asked, "error_code", out.Code, "seconds", int(time.Since(started).Seconds()))
}

// testWork holds nothing of an organization.
var testWork = Work{System: "This is a test of a connection.", Prompt: "Answer with ok set to true.",
	AnswerSchema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["ok"],"properties":{"ok":{"type":"boolean"}}}`)}

func (r *Runner) test(ctx context.Context) {
	if r.state == stateToolFailed {
		r.look(ctx) // whoever presses the button asks how it is now
	}
	started := time.Now()
	code, model := r.current(), ""
	if code == stateReady || code == stateBusy {
		tctx, cancel := context.WithTimeout(ctx, testTime)
		w := testWork
		out := r.tool.run(tctx, &w, func(context.Context, string, []byte) (*Reply, error) {
			return &Reply{Text: "There is nothing to ask in a test.", Failed: true}, nil
		})
		cancel()
		code, model = out.Code, out.Model
		if code == codeSignedOut {
			r.looked = time.Time{}
		}
	}
	if err := r.client.post(ctx, "/test", map[string]any{"error_code": code, "model": model, "milliseconds": time.Since(started).Milliseconds()}, nil); err != nil {
		r.log.Warn("cannot report the test", "err", err)
	}
}
