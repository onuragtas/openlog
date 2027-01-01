//go:build integration

package security

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// own switches reviews by the installation's reviewer on.
func (e *env) own(automatic bool) ReviewSettings {
	e.Helper()
	e.s.SetReviewer(true, false)
	_, err := e.s.pool.Exec(e.ctx, `INSERT INTO org_saas_state (org_id, reviewer_allowed) VALUES ($1, true) ON CONFLICT (org_id) DO UPDATE SET reviewer_allowed = true`, e.org)
	e.must(err)
	in := ReviewSettings{Provider: ProviderOwn, Enabled: true, Automatic: automatic, Questions: true, Model: ReviewModels[0].ID, Language: "en", DailyLimit: 50}
	_, err = e.s.UpdateReviewSettings(e.ctx, e.org, in, nil, OwnReviewConsentVersion, e.actor)
	e.must(err)
	return in
}

func TestChoosingAnOwnReviewer(t *testing.T) {
	e := newEnv(t)
	in := ReviewSettings{Provider: ProviderOwn, Enabled: true, Model: ReviewModels[0].ID, Language: "en", DailyLimit: 5}
	try := func(consent int) error {
		_, err := e.s.UpdateReviewSettings(e.ctx, e.org, in, nil, consent, e.actor)
		return err
	}
	if err := try(OwnReviewConsentVersion); !errors.Is(err, ErrReviewerNotSetUp) {
		t.Fatalf("without a reviewer: %v", err)
	}
	e.s.SetReviewer(true, true) // open to others: even the only organization needs the operator
	if err := try(OwnReviewConsentVersion); !errors.Is(err, ErrReviewerNotAllowed) {
		t.Fatalf("not allowed: %v", err)
	}
	_, err := e.s.pool.Exec(e.ctx, `INSERT INTO org_saas_state (org_id, reviewer_allowed) VALUES ($1, true) ON CONFLICT (org_id) DO UPDATE SET reviewer_allowed = true`, e.org)
	e.must(err)
	var ve *ValidationError
	if err := try(0); !errors.As(err, &ve) {
		t.Fatalf("without consent: %v", err)
	}
	// Agreeing to one text says nothing about the other.
	e.must(try(OwnReviewConsentVersion))
	x, err := e.s.ReviewSettings(e.ctx, e.org)
	e.must(err)
	if !x.Usable() || x.ConsentVersion != 0 || x.OwnConsentVersion != OwnReviewConsentVersion || x.OwnConsentEmail == "" {
		t.Fatalf("%+v", x)
	}
	var enabled bool // what an older pod reads
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT enabled FROM security_review_settings WHERE org_id = $1`, e.org).Scan(&enabled))
	if enabled {
		t.Error("an older pod would send to Anthropic")
	}
	_, err = e.s.pool.Exec(e.ctx, `UPDATE org_saas_state SET reviewer_allowed = false WHERE org_id = $1`, e.org)
	e.must(err)
	if x, err = e.s.ReviewSettings(e.ctx, e.org); err != nil || x.Usable() {
		t.Fatalf("the operator ended it: %+v %v", x, err)
	}
}

func TestReviewsOfAnOwnReviewer(t *testing.T) {
	e := newEnv(t)
	in := e.own(false)
	name := "r-" + uuid.NewString()
	t.Cleanup(func() { _, _ = e.s.pool.Exec(t.Context(), `DELETE FROM security_reviewers WHERE instance LIKE 'r-%'`) })
	_, err := e.s.pool.Exec(e.ctx, `DELETE FROM security_reviewers`)
	e.must(err)
	e.observe(e.event("a", "a", SeverityHigh))
	id := e.only().ID
	poll := func(state string) *ReviewerWork {
		t.Helper()
		w, err := e.s.ReviewerPoll(e.ctx, Reviewer{Instance: name, Tool: "claude-code", State: state})
		e.must(err)
		return w
	}
	if err := e.s.RequestReview(e.ctx, e.org, id, e.actor); !errors.Is(err, ErrNoReviewer) {
		t.Fatalf("without a reviewer: %v", err)
	}
	if w := poll("signed_out"); !w.Wanted || w.Job != nil {
		t.Fatalf("%+v", w)
	}
	if err := e.s.RequestReview(e.ctx, e.org, id, e.actor); !errors.Is(err, ErrReviewerNotReady) {
		t.Fatalf("signed out: %v", err)
	}
	poll(ReviewerReady)
	e.must(e.s.RequestReview(e.ctx, e.org, id, e.actor))
	if j := e.claim(); j != nil {
		t.Fatalf("openlog took the review of an own reviewer itself: %+v", j)
	}
	if w := poll("busy_machine"); w.Job != nil {
		t.Fatal("a busy reviewer got work")
	}
	w := poll(ReviewerReady)
	if w.Job == nil || w.Job.FindingID != id || w.Job.APIKey != "" || w.Job.Model != "" {
		t.Fatalf("%+v", w.Job)
	}
	// Steps are numbered by the server, and what it remembers comes back.
	e.must(e.s.SaveOwnStep(e.ctx, w.Job, ReviewStep{Output: "the finding"}, json.RawMessage(`{"marker":"m"}`)))
	e.must(e.s.SaveOwnStep(e.ctx, w.Job, ReviewStep{N: 1, Tool: "timeline", Output: "x"}, json.RawMessage(`{"marker":"m","sent":1}`)))
	if err := e.s.SaveOwnStep(e.ctx, w.Job, ReviewStep{N: 1, Tool: "timeline"}, json.RawMessage(`{}`)); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("the same number twice: %v", err)
	}
	j, err := e.s.OwnReview(e.ctx, name, w.Job.ID)
	if err != nil || len(j.Steps) != 2 || j.OrgID != e.org || j.Question != nil {
		t.Fatalf("%+v %v", j, err)
	}
	if _, err := e.s.OwnReview(e.ctx, "r-another", w.Job.ID); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("another reviewer has it too: %v", err)
	}
	// A review that runs keeps the reviewer connected, although it does not ask for work.
	e.advance(2 * time.Minute)
	if ok, err := e.s.RenewOwnReview(e.ctx, &j.ReviewJob); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if p, err := e.s.ReviewerProblem(e.ctx); err != nil || p != "" {
		t.Errorf("%q %v", p, err)
	}
	result := func() *Review {
		t.Helper()
		list, err := e.s.Reviews(e.ctx, e.org, id, 10)
		e.must(err)
		return &list[0]
	}
	// One that asks for work again has lost what it had.
	poll(ReviewerReady)
	if r := result(); r.Status != ReviewFailed || r.ErrorCode != ReviewErrReviewerGone {
		t.Fatalf("%+v", r)
	}
	// One that is silent: after a minute for what runs.
	again := func() *ReviewJob {
		t.Helper()
		poll(ReviewerReady)
		e.must(e.s.RequestReview(e.ctx, e.org, id, e.actor))
		w := poll(ReviewerReady)
		if w.Job == nil {
			t.Fatal("no work")
		}
		return w.Job
	}
	again()
	e.advance(reviewLease + time.Second)
	e.must(e.s.SweepReviews(e.ctx))
	if r := result(); r.ErrorCode != ReviewErrReviewerGone {
		t.Fatalf("%+v", r)
	}
	// One that takes too long is told to stop.
	slow := again()
	e.advance(OwnReviewTime)
	if ok, err := e.s.RenewOwnReview(e.ctx, slow); err != nil || ok {
		t.Fatal(ok, err)
	}
	e.must(e.s.SweepReviews(e.ctx))
	if r := result(); r.ErrorCode != ReviewErrTimeout {
		t.Fatalf("%+v", r)
	}
	// Nobody takes it.
	poll(ReviewerReady)
	e.must(e.s.RequestReview(e.ctx, e.org, id, e.actor))
	e.advance(ownQueueTime - time.Second)
	e.must(e.s.SweepReviews(e.ctx))
	if r := result(); r.Status != ReviewQueued {
		t.Fatalf("%+v", r)
	}
	used, err := e.s.ReviewSettings(e.ctx, e.org)
	e.must(err)
	e.advance(2 * time.Second)
	e.must(e.s.SweepReviews(e.ctx))
	if r := result(); r.Status != ReviewFailed || r.ErrorCode != ReviewErrNoReviewer || r.Usage.Requests != 0 {
		t.Fatalf("%+v", r)
	}
	if after, err := e.s.ReviewSettings(e.ctx, e.org); err != nil || after.Used != used.Used-1 {
		t.Errorf("it counts although nothing was sent: %d, before %d, %v", after.Used, used.Used, err)
	}
	// Switched off while it runs.
	running := again()
	in.Enabled = false
	_, err = e.s.UpdateReviewSettings(e.ctx, e.org, in, nil, 0, e.actor)
	e.must(err)
	if ok, err := e.s.RenewOwnReview(e.ctx, running); err != nil || ok {
		t.Fatal(ok, err)
	}
	if w := poll(ReviewerReady); w.Wanted && e.onlyOne() {
		t.Error("still wanted")
	}
}

// onlyOne reports whether no other organization of a test chose the reviewer.
func (e *env) onlyOne() (only bool) {
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT count(*) = 0 FROM security_review_settings WHERE own_enabled`).Scan(&only))
	return only
}

func TestAutomaticReviewWithoutAReviewerIsSaid(t *testing.T) {
	e := newEnv(t)
	e.own(true)
	_, err := e.s.pool.Exec(e.ctx, `DELETE FROM security_reviewers`)
	e.must(err)
	e.observe(e.event("a", "a", SeverityCritical))
	id := e.only().ID
	e.advance(automaticReviewDelay + ownQueueTime + time.Second)
	e.must(e.s.SweepReviews(e.ctx))
	list, err := e.s.Reviews(e.ctx, e.org, id, 10)
	if err != nil || len(list) != 1 || !list[0].Automatic || list[0].ErrorCode != ReviewErrNoReviewer {
		t.Fatalf("%+v %v", list, err)
	}
}
