package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/ratelimit"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview"
)

// The side of openlog-reviewer (docs/contracts/security-review.md §11, D-184): it asks for a review, forwards the questions of its tool and
// gives the answer back. It belongs to the installation and not to an organization, so it proves itself with a token that the installer made
// for both (OPENLOG_REVIEWER_TOKEN) and not with an API key. The token opens these endpoints and nothing else. None of them has a place for a
// credential of the tool.

const (
	reviewerPurpose       = "reviewer"
	reviewerRefusalsPerIP = 30 // per minute
	maxReviewerBody       = 256 << 10
)

// SetReviewer offers the endpoints of openlog-reviewer; token "" = this installation has none. Must be called after SetSecurityReviews and
// before Run.
func (s *Server) SetReviewer(token string, runner *aireview.Runner) {
	s.reviewerRunner = runner
	s.reviewerToken = nil
	if token != "" {
		h := sha256.Sum256([]byte(token))
		s.reviewerToken = h[:]
	}
	s.srv.Handler = s.Handler()
}

func (s *Server) reviewerRoutes(mux *http.ServeMux) {
	if s.reviews == nil || s.reviewerToken == nil {
		return
	}
	if s.publicShares == nil { // its limiter is the one for requests without a login (dashboard_public.go)
		s.publicShares = newShareLimiter(defaultShareLimits)
	}
	for pattern, h := range map[string]func(http.ResponseWriter, *http.Request) error{
		"POST /api/v1/security/reviewer/poll":                s.reviewerPoll,
		"POST /api/v1/security/reviewer/test":                s.reviewerTest,
		"POST /api/v1/security/reviewer/jobs/{id}/heartbeat": s.reviewerHeartbeat,
		"POST /api/v1/security/reviewer/jobs/{id}/ask":       s.reviewerAsk,
		"POST /api/v1/security/reviewer/jobs/{id}/finish":    s.reviewerFinish,
	} {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			err := s.checkReviewer(r)
			if err == nil {
				err = h(rec, r)
			}
			if err != nil {
				s.writeAccountError(rec, pattern, securityError(err))
			}
		}))
	}
}

func (s *Server) checkReviewer(r *http.Request) error {
	lim, refused := s.publicShares.l, ratelimit.NewKey(reviewerPurpose, "refused:"+s.clientIP(r))
	if lim.Exceeded(refused, reviewerRefusalsPerIP) {
		return &apiError{http.StatusTooManyRequests, "resource_exhausted", "too many requests; retry later"}
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	h := sha256.Sum256([]byte(token))
	if subtle.ConstantTimeCompare(h[:], s.reviewerToken) == 1 {
		return nil
	}
	lim.Allow(r.Context(), refused, reviewerRefusalsPerIP)
	return &apiError{http.StatusUnauthorized, "unauthenticated", "the token of the reviewer is not the one of this openlog: OPENLOG_REVIEWER_TOKEN has to be the same for both"}
}

// errReviewOver tells a reviewer to stop: the review was ended, or is not its any more.
var errReviewOver = &apiError{http.StatusConflict, "failed_precondition", "this review is over"}

func (s *Server) ownReview(ctx context.Context, r *http.Request, instance string) (*security.OwnReviewJob, error) {
	j, err := s.security.OwnReview(ctx, instance, r.PathValue("id"))
	if errors.Is(err, security.ErrLeaseLost) {
		return nil, errReviewOver
	}
	return j, err
}

func (s *Server) reviewerPoll(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Instance    string `json:"instance"`
		Version     string `json:"version"`
		Tool        string `json:"tool"`
		ToolVersion string `json:"tool_version"`
		State       string `json:"state"`
	}
	if err := decodeJSONLimit(r, &in, maxReviewerBody); err != nil {
		return err
	}
	work, err := s.security.ReviewerPoll(r.Context(), security.Reviewer{Instance: in.Instance, Version: in.Version, Tool: in.Tool, ToolVersion: in.ToolVersion, State: in.State})
	if err != nil {
		return err
	}
	out := struct {
		Wanted bool              `json:"wanted"`
		Test   bool              `json:"test"`
		Job    *aireview.OwnWork `json:"job"`
	}{Wanted: work.Wanted, Test: work.Test}
	if work.Job != nil {
		if out.Job, err = s.reviewerRunner.OwnWork(r.Context(), work.Job); err != nil {
			s.log.Warn("cannot prepare a security review", "org_id", work.Job.OrgID, "review_id", work.Job.ID, "err", err)
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Second)
			defer cancel()
			if err := s.security.FinishReview(ctx, work.Job, security.ReviewResult{ErrorCode: aireview.ErrInternal}); err != nil && !errors.Is(err, security.ErrLeaseLost) {
				return err
			}
			out.Job = nil
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) reviewerTest(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Instance     string `json:"instance"`
		ErrorCode    string `json:"error_code"`
		Model        string `json:"model"`
		Milliseconds int64  `json:"milliseconds"`
	}
	if err := decodeJSONLimit(r, &in, maxReviewerBody); err != nil {
		return err
	}
	if err := s.security.FinishReviewerTest(r.Context(), in.Instance, in.ErrorCode, in.Model, time.Duration(in.Milliseconds)*time.Millisecond); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) reviewerHeartbeat(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Instance string `json:"instance"`
	}
	if err := decodeJSONLimit(r, &in, maxReviewerBody); err != nil {
		return err
	}
	j, err := s.ownReview(r.Context(), r, in.Instance)
	if err != nil {
		return err
	}
	if ok, err := s.security.RenewOwnReview(r.Context(), &j.ReviewJob); err != nil {
		return err
	} else if !ok {
		return errReviewOver
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) reviewerAsk(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Instance string          `json:"instance"`
		Name     string          `json:"name"`
		Input    json.RawMessage `json:"input"`
	}
	if err := decodeJSONLimit(r, &in, maxReviewerBody); err != nil {
		return err
	}
	j, err := s.ownReview(r.Context(), r, in.Instance)
	if err != nil {
		return err
	}
	if ok, err := s.security.RenewOwnReview(r.Context(), &j.ReviewJob); err != nil {
		return err
	} else if !ok {
		return errReviewOver
	}
	reply, err := s.reviewerRunner.OwnQuestion(r.Context(), j, in.Name, in.Input)
	if errors.Is(err, security.ErrLeaseLost) {
		return errReviewOver
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, reply)
	return nil
}

func (s *Server) reviewerFinish(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Instance  string            `json:"instance"`
		Answer    json.RawMessage   `json:"answer"`
		ErrorCode string            `json:"error_code"`
		Model     string            `json:"model"`
		Usage     aireview.OwnUsage `json:"usage"`
	}
	if err := decodeJSONLimit(r, &in, maxReviewerBody); err != nil {
		return err
	}
	j, err := s.ownReview(r.Context(), r, in.Instance)
	if err != nil {
		return err
	}
	if ok, err := s.security.RenewOwnReview(r.Context(), &j.ReviewJob); err != nil {
		return err
	} else if !ok {
		return errReviewOver // switched off, or too late: the sweep ends it and says which
	}
	if in.ErrorCode != "" {
		err = s.reviewerRunner.FailOwn(r.Context(), j, in.ErrorCode)
	} else {
		err = s.reviewerRunner.FinishOwn(r.Context(), j, in.Answer, in.Model, in.Usage)
	}
	if errors.Is(err, security.ErrLeaseLost) {
		return errReviewOver
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- for the settings ----

type reviewerTestJSON struct {
	RequestedAt  string  `json:"requested_at"`
	FinishedAt   *string `json:"finished_at"`
	OK           bool    `json:"ok"`
	ErrorCode    string  `json:"error_code"`
	Model        string  `json:"model"`
	Milliseconds int     `json:"milliseconds"`
}

type reviewerJSON struct {
	Instance    string            `json:"instance"`
	Version     string            `json:"version"`
	Tool        string            `json:"tool"`
	ToolVersion string            `json:"tool_version"`
	State       string            `json:"state"`
	Connected   bool              `json:"connected"`
	LastSeenAt  string            `json:"last_seen_at"`
	LastJobAt   *string           `json:"last_job_at"`
	Test        *reviewerTestJSON `json:"test"`
}

// ownReviewerJSON is what an organization sees of the installation's reviewer. Until it may use it, that is nothing but that.
type ownReviewerJSON struct {
	// SetUp: the installation has a reviewer. Available: this organization may choose it.
	SetUp     bool           `json:"set_up"`
	Available bool           `json:"available"`
	Problem   string         `json:"problem"`
	Reviewers []reviewerJSON `json:"reviewers"`

	ConsentVersion         int     `json:"consent_version"`
	RequiredConsentVersion int     `json:"required_consent_version"`
	ConsentEmail           string  `json:"consent_email"`
	ConsentAt              *string `json:"consent_at"`
}

func (s *Server) ownReviewerResponse(ctx context.Context, x *security.ReviewSettings) (*ownReviewerJSON, error) {
	out := &ownReviewerJSON{SetUp: s.reviewerToken != nil, Reviewers: []reviewerJSON{}, ConsentVersion: x.OwnConsentVersion, RequiredConsentVersion: security.OwnReviewConsentVersion,
		ConsentEmail: x.OwnConsentEmail, ConsentAt: optTime(x.OwnConsentAt)}
	if !out.SetUp {
		return out, nil
	}
	var err error
	if out.Available, err = s.security.ReviewerAvailable(ctx, x); err != nil || !out.Available {
		return out, err
	}
	if out.Problem, err = s.security.ReviewerProblem(ctx); err != nil {
		return nil, err
	}
	list, err := s.security.Reviewers(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range list {
		r := reviewerJSON{Instance: v.Instance, Version: v.Version, Tool: v.Tool, ToolVersion: v.ToolVersion, State: v.State, Connected: v.Connected, LastSeenAt: formatTime(v.LastSeenAt),
			LastJobAt: optTime(v.LastJobAt)}
		if v.TestRequestedAt != nil {
			r.Test = &reviewerTestJSON{RequestedAt: formatTime(*v.TestRequestedAt)}
			if v.TestFinishedAt != nil && !v.TestFinishedAt.Before(*v.TestRequestedAt) {
				r.Test.FinishedAt, r.Test.OK, r.Test.ErrorCode = optTime(v.TestFinishedAt), v.TestError == "", v.TestError
				r.Test.Model, r.Test.Milliseconds = v.TestModel, v.TestMilliseconds
			}
		}
		out.Reviewers = append(out.Reviewers, r)
	}
	return out, nil
}
