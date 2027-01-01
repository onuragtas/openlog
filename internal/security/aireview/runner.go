package aireview

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/security"
)

const (
	atOnce      = 4 // reviews of one process
	pollEvery   = 3 * time.Second
	sweepEvery  = 30 * time.Second
	renewEvery  = 15 * time.Second
	finishTime  = 15 * time.Second
	maxErrorLog = 300
)

// Sources makes the source of a review, or with f = nil of a question: what may be read is decided by the organization, never by Claude.
type Sources func(orgID, tenantID string, f *security.Finding) (Source, error)

// RunnerOptions configure a Runner.
type RunnerOptions struct {
	Options
	// Owner names this process.
	Owner      string
	Log        *slog.Logger
	Registerer prometheus.Registerer
}

// Runner works on the reviews that were asked for. Any number may run: the database hands each review to one of them.
type Runner struct {
	store   *security.Store
	sources Sources
	o       RunnerOptions
	results *prometheus.CounterVec
	tokens  *prometheus.CounterVec
}

// NewRunner creates a runner.
func NewRunner(store *security.Store, sources Sources, o RunnerOptions) *Runner {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	r := &Runner{store: store, sources: sources, o: o,
		results: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_reviews_total", Help: "Reviews of security findings with AI by result."}, []string{"result"}),
		tokens:  prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_review_tokens_total", Help: "Tokens that reviews of security findings read and wrote."}, []string{"direction"})}
	if o.Registerer != nil {
		o.Registerer.MustRegister(r.results, r.tokens)
	}
	return r
}

// Run works until ctx is done. A review that is running then ends as failed and says why.
func (r *Runner) Run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()
	slots := make(chan struct{}, atOnce)
	poll := time.NewTicker(pollEvery)
	defer poll.Stop()
	var swept time.Time
	for {
		if time.Since(swept) >= sweepEvery {
			swept = time.Now()
			if err := r.store.SweepReviews(ctx); err != nil && ctx.Err() == nil {
				r.o.Log.Warn("cannot end the reviews of stopped processes", "err", err)
			}
		}
		for more := true; more && ctx.Err() == nil; {
			select {
			case slots <- struct{}{}:
			default:
				more = false
				continue
			}
			j, err := r.store.ClaimReview(ctx, r.o.Owner)
			if err != nil || j == nil {
				if err != nil && ctx.Err() == nil {
					r.o.Log.Warn("cannot look for security reviews", "err", err)
				}
				<-slots
				more = false
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-slots }()
				r.Do(ctx, j)
			}()
		}
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
		}
	}
}

// Do works on one claimed review and stores how it ended.
func (r *Runner) Do(ctx context.Context, j *security.ReviewJob) {
	rctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	go r.keep(rctx, stop, j)
	res := r.review(rctx, j)
	if res.ErrorCode != "" && rctx.Err() != nil { // stopped from outside, whatever the error looks like
		res.ErrorCode, res.Error = security.ReviewErrInterrupted, ""
		if errors.Is(context.Cause(rctx), errSwitchedOff) {
			res.ErrorCode = security.ReviewErrSwitchedOff
		}
		res.Usage.Requests = max(res.Usage.Requests, 1)
	}
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTime)
	defer cancel()
	if err := r.finish(fctx, j, res); err != nil && !errors.Is(err, security.ErrNotFound) {
		r.o.Log.Warn("cannot store the result of a security review", "org_id", j.OrgID, "review_id", j.ID, "err", err)
	}
}

// finish counts how a review ended and stores it.
func (r *Runner) finish(ctx context.Context, j *security.ReviewJob, res security.ReviewResult) error {
	result := res.Verdict
	if j.Question != nil {
		result = "answered"
	}
	if res.ErrorCode != "" {
		result = "failed"
		r.o.Log.Warn("a security review failed", "org_id", j.OrgID, "review_id", j.ID, "code", res.ErrorCode, "detail", security.Clean(res.Error, maxErrorLog))
	}
	r.results.WithLabelValues(result).Inc()
	r.tokens.WithLabelValues("in").Add(float64(res.Usage.InputTokens))
	r.tokens.WithLabelValues("out").Add(float64(res.Usage.OutputTokens))
	return r.store.FinishReview(ctx, j, res)
}

var errSwitchedOff = errors.New("reviews were switched off")

// keep holds the lease and stops the review when it is lost, which is also how switching reviews off ends one that runs.
func (r *Runner) keep(ctx context.Context, stop context.CancelCauseFunc, j *security.ReviewJob) {
	t := time.NewTicker(renewEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if ok, err := r.store.RenewReview(ctx, j); err == nil && !ok {
			stop(errSwitchedOff)
			return
		}
	}
}

func (r *Runner) review(ctx context.Context, j *security.ReviewJob) security.ReviewResult {
	c, err := r.prepare(ctx, j)
	if err != nil {
		if ctx.Err() == nil {
			r.o.Log.Warn("cannot prepare a security review", "org_id", j.OrgID, "review_id", j.ID, "err", err)
		}
		return security.ReviewResult{ErrorCode: ErrInternal}
	}
	c.Step = func(ctx context.Context, st security.ReviewStep) error { return r.store.SaveReviewStep(ctx, j, st) }
	return Review(ctx, r.o.Options, j.APIKey, c)
}

// prepare reads what a review starts from.
func (r *Runner) prepare(ctx context.Context, j *security.ReviewJob) (*Case, error) {
	now := time.Now()
	if j.Question != nil {
		notes, err := r.store.NotesForQuestion(ctx, j.OrgID)
		if err != nil {
			return nil, err
		}
		src, err := r.sources(j.OrgID, j.TenantID, nil)
		if err != nil {
			return nil, err
		}
		set, err := r.store.Settings(ctx, j.OrgID)
		if err != nil {
			return nil, err
		}
		return &Case{Question: j.Question, At: now, Now: now, Notes: notes, Language: j.Language, Zone: set.DigestTimezone, Model: j.Model, Source: src}, nil
	}
	f, err := r.store.Get(ctx, j.OrgID, j.FindingID)
	if err != nil {
		return nil, err
	}
	notes, err := r.store.NotesFor(ctx, j.OrgID, f)
	if err != nil {
		return nil, err
	}
	src, err := r.sources(j.OrgID, j.TenantID, f)
	if err != nil {
		return nil, err
	}
	return &Case{Finding: f, At: Moment(f), Now: now, Notes: notes, Language: j.Language, Model: j.Model, Source: src}, nil
}
