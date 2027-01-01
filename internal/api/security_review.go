package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview"
)

// Reviews of findings with AI (docs/contracts/security-review.md, D-173). Reading one needs security.read, asking for one security.write,
// because it sends data out and spends the organization's money, and the settings a signed-in admin.

// SetSecurityReviews offers the review endpoints. Must be called after SetSecurity and before Run.
func (s *Server) SetSecurityReviews(o aireview.Options) {
	s.reviews = &o
	s.srv.Handler = s.Handler()
}

func (s *Server) reviewRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	if s.reviews == nil {
		return
	}
	route("GET /api/v1/security/review-settings", auth.ActReadSecurity, s.getReviewSettings)
	route("PUT /api/v1/security/review-settings", auth.ActManageReviews, s.updateReviewSettings)
	route("POST /api/v1/security/review-settings/test", auth.ActManageReviews, s.testReviewSettings)
	route("GET /api/v1/security/findings/{id}/reviews", auth.ActReadSecurity, s.listReviews)
	route("POST /api/v1/security/findings/{id}/reviews", auth.ActWriteSecurity, s.requestReview)
	route("GET /api/v1/security/findings/{id}/reviews/{review_id}", auth.ActReadSecurity, s.getReview)
	route("GET /api/v1/security/questions", auth.ActReadSecurity, s.listQuestions)
	route("GET /api/v1/security/questions/{id}", auth.ActReadSecurity, s.getQuestion)
	route("GET /api/v1/security/review-notes", auth.ActReadSecurity, s.listReviewNotes)
	route("POST /api/v1/security/review-notes", auth.ActManageReviews, s.createReviewNote)
	route("PUT /api/v1/security/review-notes/{id}", auth.ActManageReviews, s.updateReviewNote)
	route("DELETE /api/v1/security/review-notes/{id}", auth.ActManageReviews, s.deleteReviewNote)
}

func reviewError(err error) error {
	switch {
	case errors.Is(err, security.ErrReviewLimit), errors.Is(err, security.ErrReviewTestTooSoon):
		return &apiError{http.StatusTooManyRequests, "resource_exhausted", err.Error()}
	case errors.Is(err, security.ErrReviewsOff), errors.Is(err, security.ErrReviewActive), errors.Is(err, security.ErrReviewNoSecretsKey),
		errors.Is(err, security.ErrReviewNoKey), errors.Is(err, security.ErrReviewKeyUnread), errors.Is(err, security.ErrNoReviewer), errors.Is(err, security.ErrReviewerNotReady),
		errors.Is(err, security.ErrReviewerNotAllowed), errors.Is(err, security.ErrReviewerNotSetUp):
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	}
	return err
}

// ---- settings ----

type reviewModelJSON struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type reviewSettingsJSON struct {
	Enabled   bool `json:"enabled"`
	Active    bool `json:"active"`
	Automatic bool `json:"automatic"`
	// Questions: people may ask questions in Telegram chats.
	Questions  bool   `json:"questions"`
	Model      string `json:"model"`
	Language   string `json:"language"`
	DailyLimit int    `json:"daily_limit"`
	// UsedToday is how many reviews the last 24 hours had.
	UsedToday int `json:"used_today"`

	APIKeySet        bool    `json:"api_key_set"`
	APIKeySetAt      *string `json:"api_key_set_at"`
	APIKeySetByEmail string  `json:"api_key_set_by_email"`
	APIKeyUnreadable bool    `json:"api_key_unreadable"`

	// ConsentVersion is what somebody agreed to, RequiredConsentVersion what has to be agreed to now.
	ConsentVersion         int     `json:"consent_version"`
	RequiredConsentVersion int     `json:"required_consent_version"`
	ConsentEmail           string  `json:"consent_email"`
	ConsentAt              *string `json:"consent_at"`

	Models            []reviewModelJSON `json:"models"`
	SecretsConfigured bool              `json:"secrets_configured"`
	// Gateway: the operator sends requests through an address of their own instead of to api.anthropic.com.
	Gateway bool `json:"gateway"`

	// Provider is who makes the reviews: api or own (security_reviewer.go).
	Provider string           `json:"provider"`
	Own      *ownReviewerJSON `json:"own"`
}

func (s *Server) writeReviewSettings(ctx context.Context, w http.ResponseWriter, x *security.ReviewSettings) error {
	own, err := s.ownReviewerResponse(ctx, x)
	if err != nil {
		return err
	}
	out := reviewSettingsJSON{Enabled: x.Enabled, Active: x.Usable(), Automatic: x.Automatic, Questions: x.Questions, Model: x.Model, Language: x.Language, DailyLimit: x.DailyLimit,
		UsedToday: x.Used, APIKeySet: x.KeySet, APIKeySetAt: optTime(x.KeySetAt), APIKeySetByEmail: x.KeyEmail, APIKeyUnreadable: x.KeyUnreadable,
		ConsentVersion: x.ConsentVersion, RequiredConsentVersion: security.ReviewConsentVersion, ConsentEmail: x.ConsentEmail, ConsentAt: optTime(x.ConsentAt),
		Models: []reviewModelJSON{}, SecretsConfigured: s.security.SecretsConfigured(), Gateway: s.reviews.BaseURL != "",
		Provider: x.Provider, Own: own}
	for _, m := range security.ReviewModels {
		out.Models = append(out.Models, reviewModelJSON{m.ID, m.Name})
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) getReviewSettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, err := s.security.ReviewSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	return s.writeReviewSettings(r.Context(), w, x)
}

func (s *Server) updateReviewSettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled        bool    `json:"enabled"`
		Automatic      bool    `json:"automatic"`
		Questions      *bool   `json:"questions"`
		Model          string  `json:"model"`
		Language       string  `json:"language"`
		DailyLimit     int     `json:"daily_limit"`
		APIKey         *string `json:"api_key"`
		Provider       *string `json:"provider"`
		ConsentVersion int     `json:"consent_version"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	old, err := s.security.ReviewSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	// A console that does not know a setting leaves it as it is.
	questions, provider := old.Questions, old.Provider
	if in.Questions != nil {
		questions = *in.Questions
	}
	if in.Provider != nil {
		provider = *in.Provider
	} else if provider != security.ProviderAPI {
		in.ConsentVersion = 0 // it showed the other text
	}
	x, err := s.security.UpdateReviewSettings(r.Context(), p.OrgID, security.ReviewSettings{Provider: provider, Enabled: in.Enabled, Automatic: in.Automatic, Questions: questions, Model: in.Model,
		Language: in.Language, DailyLimit: in.DailyLimit}, in.APIKey, in.ConsentVersion, s.securityActor(r, p))
	if err != nil {
		return reviewError(err)
	}
	return s.writeReviewSettings(r.Context(), w, x)
}

// testReviewSettings tries the stored key with a request that holds nothing of the organization. That it failed is an answer and not an
// error of this server.
func (s *Server) testReviewSettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	set, err := s.security.ReviewSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	if set.Provider == security.ProviderOwn { // the reviewer asks for it in a few seconds; the settings then say how it ended
		if err := s.security.RequestReviewerTest(r.Context(), p.OrgID, s.securityActor(r, p)); err != nil {
			return reviewError(err)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "pending": true, "model": "", "milliseconds": 0, "error_code": "", "error": ""})
		return nil
	}
	key, model, err := s.security.ReviewTestKey(r.Context(), p.OrgID, s.securityActor(r, p))
	if err != nil {
		return reviewError(err)
	}
	res, failed := aireview.Test(r.Context(), *s.reviews, key, model)
	if failed != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "model": model, "milliseconds": 0, "error_code": failed.Code, "error": failed.Detail})
		return nil
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "model": res.Model, "milliseconds": res.Took.Milliseconds(), "error_code": "", "error": ""})
	return nil
}

// ---- reviews ----

type reviewStepJSON struct {
	N      int            `json:"n"`
	Tool   string         `json:"tool"`
	Input  map[string]any `json:"input"`
	Output string         `json:"output"`
	Failed bool           `json:"failed"`
	At     string         `json:"at"`
}

type reviewJSON struct {
	ID               string                    `json:"id"`
	FindingID        string                    `json:"finding_id"`
	Status           string                    `json:"status"`
	Automatic        bool                      `json:"automatic"`
	RequestedByEmail string                    `json:"requested_by_email"`
	RequestedAt      string                    `json:"requested_at"`
	StartedAt        *string                   `json:"started_at"`
	FinishedAt       *string                   `json:"finished_at"`
	Model            string                    `json:"model"`
	Language         string                    `json:"language"`
	Verdict          string                    `json:"verdict"`
	Confidence       int                       `json:"confidence"`
	Summary          string                    `json:"summary"`
	Reasons          []security.ReviewReason   `json:"reasons"`
	Todo             []string                  `json:"todo"`
	Warnings         []string                  `json:"warnings"`
	StatedVerdict    string                    `json:"stated_verdict"`
	StatedConfidence int                       `json:"stated_confidence"`
	SuggestedNote    *security.ReviewNoteDraft `json:"suggested_note"`
	ErrorCode        string                    `json:"error_code"`
	Error            string                    `json:"error"`
	Checks           int                       `json:"checks"`
	Requests         int                       `json:"requests"`
	InputTokens      int64                     `json:"input_tokens"`
	CachedTokens     int64                     `json:"cached_tokens"`
	OutputTokens     int64                     `json:"output_tokens"`
	// Steps is what was sent; only in the answer about one review.
	Steps []reviewStepJSON `json:"steps,omitempty"`
}

func reviewResponse(x *security.Review) reviewJSON {
	out := reviewJSON{ID: x.ID, FindingID: x.FindingID, Status: x.Status, Automatic: x.Automatic, RequestedByEmail: x.RequestedEmail, RequestedAt: formatTime(x.RequestedAt),
		StartedAt: optTime(x.StartedAt), FinishedAt: optTime(x.FinishedAt), Model: x.Model, Language: x.Language, Verdict: x.Verdict, Confidence: x.Confidence,
		Summary: x.Answer.Summary, Reasons: nonNil(x.Answer.Reasons), Todo: nonNil(x.Answer.Todo), Warnings: nonNil(x.Answer.Warnings), StatedVerdict: x.Answer.StatedVerdict,
		StatedConfidence: x.Answer.StatedConfidence, SuggestedNote: x.Answer.SuggestedNote, ErrorCode: x.ErrorCode, Error: x.Error, Checks: x.Checks,
		Requests: x.Usage.Requests, InputTokens: x.Usage.InputTokens, CachedTokens: x.Usage.CachedTokens, OutputTokens: x.Usage.OutputTokens}
	out.Steps = reviewStepsResponse(x.Steps)
	return out
}

func reviewStepsResponse(steps []security.ReviewStep) (out []reviewStepJSON) {
	for _, st := range steps {
		out = append(out, reviewStepJSON{N: st.N, Tool: st.Tool, Input: st.Input, Output: st.Output, Failed: st.Failed, At: formatTime(st.At)})
	}
	return out
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

// reviewsShown is how many reviews of one finding are listed.
const reviewsShown = 20

func (s *Server) writeReviews(w http.ResponseWriter, r *http.Request, p *auth.Principal, status int) error {
	f, err := s.security.Get(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	list, err := s.security.Reviews(r.Context(), p.OrgID, f.ID, reviewsShown)
	if err != nil {
		return err
	}
	set, err := s.security.ReviewSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	notes, err := s.security.NotesFor(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	out := make([]reviewJSON, 0, len(list))
	for i := range list {
		out = append(out, reviewResponse(&list[i]))
	}
	problem := "" // of an own reviewer: said at once, instead of after nobody took the review
	if set.Provider == security.ProviderOwn && set.Active() {
		if problem, err = s.security.ReviewerProblem(r.Context()); err != nil {
			return err
		}
	}
	writeJSON(w, status, map[string]any{"active": set.Usable(), "problem": problem, "used_today": set.Used, "daily_limit": set.DailyLimit, "reviews": out,
		"notes": reviewNotesResponse(notes)})
	return nil
}

func (s *Server) listReviews(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.writeReviews(w, r, p, http.StatusOK)
}

func (s *Server) requestReview(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.RequestReview(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return reviewError(err)
	}
	return s.writeReviews(w, r, p, http.StatusAccepted)
}

func (s *Server) getReview(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	// What was sent holds log lines, so it needs the permission to read those as well.
	if ae := authorize(p, auth.ActReadTelemetry); ae != nil {
		return ae
	}
	x, err := s.security.ViewReview(r.Context(), p.OrgID, r.PathValue("id"), r.PathValue("review_id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, reviewResponse(x))
	return nil
}

// ---- notes ----

type reviewNoteJSON struct {
	ID             string `json:"id"`
	Scope          string `json:"scope"`
	ScopeValue     string `json:"scope_value"`
	HostName       string `json:"host_name"`
	Text           string `json:"text"`
	Suggested      bool   `json:"suggested"`
	CreatedByEmail string `json:"created_by_email"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

func reviewNotesResponse(list []security.ReviewNote) []reviewNoteJSON {
	out := make([]reviewNoteJSON, 0, len(list))
	for _, n := range list {
		out = append(out, reviewNoteJSON{ID: n.ID, Scope: n.Scope, ScopeValue: n.ScopeValue, HostName: n.HostName, Text: n.Text, Suggested: n.Suggested,
			CreatedByEmail: n.CreatedEmail, CreatedAt: formatTime(n.CreatedAt), UpdatedAt: formatTime(n.UpdatedAt)})
	}
	return out
}

func (s *Server) listReviewNotes(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.ReviewNotes(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": reviewNotesResponse(list), "max_notes": security.MaxReviewNotes})
	return nil
}

func (s *Server) saveReviewNote(w http.ResponseWriter, r *http.Request, p *auth.Principal, id string, status int) error {
	var in struct {
		Scope      string `json:"scope"`
		ScopeValue string `json:"scope_value"`
		Text       string `json:"text"`
		Suggested  bool   `json:"suggested"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	n, err := s.security.SaveReviewNote(r.Context(), p.OrgID, security.ReviewNote{ID: id, Scope: in.Scope, ScopeValue: in.ScopeValue, Text: in.Text, Suggested: in.Suggested},
		s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, status, reviewNotesResponse([]security.ReviewNote{*n})[0])
	return nil
}

func (s *Server) createReviewNote(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.saveReviewNote(w, r, p, "", http.StatusCreated)
}

func (s *Server) updateReviewNote(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	return s.saveReviewNote(w, r, p, r.PathValue("id"), http.StatusOK)
}

func (s *Server) deleteReviewNote(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteReviewNote(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- questions ----

// questionJSON is a question that somebody asked in Telegram, and its answer (security-review.md §10).
type questionJSON struct {
	ID           string                  `json:"id"`
	Question     string                  `json:"question"`
	FollowsID    string                  `json:"follows_id"`
	Channel      string                  `json:"channel"`
	AskedByEmail string                  `json:"asked_by_email"`
	AskedAt      string                  `json:"asked_at"`
	FinishedAt   *string                 `json:"finished_at"`
	Status       string                  `json:"status"`
	Model        string                  `json:"model"`
	Answer       string                  `json:"answer"`
	Facts        []security.ReviewReason `json:"facts"`
	Warnings     []string                `json:"warnings"`
	ErrorCode    string                  `json:"error_code"`
	Error        string                  `json:"error"`
	Checks       int                     `json:"checks"`
	Requests     int                     `json:"requests"`
	InputTokens  int64                   `json:"input_tokens"`
	CachedTokens int64                   `json:"cached_tokens"`
	OutputTokens int64                   `json:"output_tokens"`
	Steps        []reviewStepJSON        `json:"steps,omitempty"`
}

func questionResponse(x *security.Question) questionJSON {
	return questionJSON{ID: x.ID, Question: x.Text, FollowsID: x.Follows, Channel: x.Channel, AskedByEmail: x.Email, AskedAt: formatTime(x.AskedAt), FinishedAt: optTime(x.Finished),
		Status: x.Status, Model: x.Model, Answer: x.Answer.Summary, Facts: nonNil(x.Answer.Reasons), Warnings: nonNil(x.Answer.Warnings), ErrorCode: x.ErrCode, Error: x.Error,
		Checks: x.Checks, Requests: x.Usage.Requests, InputTokens: x.Usage.InputTokens, CachedTokens: x.Usage.CachedTokens, OutputTokens: x.Usage.OutputTokens,
		Steps: reviewStepsResponse(x.Steps)}
}

var questionList = listSpec{columns: map[string]string{"asked": "asked"}, sort: "asked", limit: 10, maxLimit: 100}

func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := questionList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	list, total, err := s.security.Questions(r.Context(), p.OrgID, l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]questionJSON, 0, len(list))
	for i := range list {
		out = append(out, questionResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if ae := authorize(p, auth.ActReadTelemetry); ae != nil {
		return ae // as for what was sent for a review
	}
	x, err := s.security.ViewQuestion(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, questionResponse(x))
	return nil
}
