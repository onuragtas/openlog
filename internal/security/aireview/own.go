package aireview

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"

	"github.com/onuragtas/openlog/internal/security"
)

// A review by openlog-reviewer (docs/contracts/security-review.md §11, D-184). The conversation is between the tool of the person and its
// model; what belongs to openlog stays here and is the same as in Review: the texts, masking and marking, the limits, the record of what was
// sent, and the checks of the answer. The requests of one review may reach different api pods, so what has to be remembered is stored.

// ownSoftTime is when no further question is answered, so that the answer arrives before security.OwnReviewTime.
const ownSoftTime = 11 * time.Minute

// session is what is remembered between two requests.
type session struct {
	Marker   string    `json:"marker"`
	At       time.Time `json:"at"`
	Warnings []string  `json:"warnings,omitempty"`
	Tainted  bool      `json:"tainted,omitempty"`
	Sent     int       `json:"sent,omitempty"`
}

// OwnTool is a question the tool may ask.
type OwnTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// OwnWork is everything a reviewer gets for a review.
type OwnWork struct {
	ID           string          `json:"id"`
	Kind         string          `json:"kind"` // finding, question
	Language     string          `json:"language"`
	System       string          `json:"system"`
	Prompt       string          `json:"prompt"`
	AnswerSchema json.RawMessage `json:"answer_schema"`
	Questions    []OwnTool       `json:"questions"`
	DeadlineAt   time.Time       `json:"deadline_at"`
}

// OwnReply is the answer to a question: exactly what was recorded, with its number and markers.
type OwnReply struct {
	Text   string `json:"text"`
	Failed bool   `json:"failed"`
}

// OwnUsage is what a tool says it used. It is shown and decides nothing.
type OwnUsage struct {
	Requests     int   `json:"requests"`
	InputTokens  int64 `json:"input_tokens"`
	CachedTokens int64 `json:"cached_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

func (u OwnUsage) usage() security.ReviewUsage {
	const most = 100_000_000
	return security.ReviewUsage{Requests: min(max(u.Requests, 1), 1000), InputTokens: min(max(u.InputTokens, 0), most), CachedTokens: min(max(u.CachedTokens, 0), most),
		OutputTokens: min(max(u.OutputTokens, 0), most)}
}

// toolsOf are the questions of a review as a tool outside gets them.
func (c *Case) ownTools() []OwnTool {
	var out []OwnTool
	for _, t := range c.tools() {
		schema := map[string]any{"type": "object", "properties": t.properties, "additionalProperties": false}
		if len(t.required) > 0 {
			schema["required"] = t.required
		}
		out = append(out, OwnTool{t.name, t.description, schema})
	}
	return out
}

// OwnWork prepares a review that a reviewer has just claimed. What the reviewer gets is recorded first.
func (r *Runner) OwnWork(ctx context.Context, j *security.ReviewJob) (*OwnWork, error) {
	c, err := r.prepare(ctx, j)
	if err != nil {
		return nil, err
	}
	rv := &review{c: c, started: j.StartedAt}
	if rv.env, err = newEnvelope(); err != nil {
		return nil, err
	}
	first, err := rv.first()
	if err != nil {
		return nil, err
	}
	if err := r.saveOwn(ctx, j, rv, security.ReviewStep{Output: first}); err != nil {
		return nil, err
	}
	w := &OwnWork{ID: j.ID, Kind: "finding", Language: j.Language, System: systemPrompt, Prompt: first, AnswerSchema: answerSchema, Questions: c.ownTools(),
		DeadlineAt: j.StartedAt.Add(security.OwnReviewTime)}
	if c.Question != nil {
		w.Kind, w.System, w.AnswerSchema = "question", questionPrompt, questionSchema
	}
	return w, nil
}

// session is what to store when sent more bytes are about to go out.
func (r *review) session(sent int) (json.RawMessage, error) {
	return json.Marshal(session{Marker: r.env.marker, At: r.c.At, Warnings: r.warnings, Tainted: r.tainted, Sent: r.sent + sent})
}

func (r *Runner) saveOwn(ctx context.Context, j *security.ReviewJob, rv *review, st security.ReviewStep) error {
	st.N = len(rv.steps)
	sent := 0
	if st.N > 0 {
		sent = len(st.Output)
	}
	raw, err := rv.session(sent)
	if err != nil {
		return err
	}
	if err := r.store.SaveOwnStep(ctx, j, st, raw); err != nil {
		return err
	}
	rv.steps = append(rv.steps, st)
	return nil
}

// resume puts a review together again from what was stored.
func (r *Runner) resume(ctx context.Context, j *security.OwnReviewJob) (*review, error) {
	var s session
	if err := json.Unmarshal(j.Session, &s); err != nil || s.Marker == "" {
		return nil, errors.New("the review has no session")
	}
	c, err := r.prepare(ctx, &j.ReviewJob)
	if err != nil {
		return nil, err
	}
	c.At = s.At // a finding that goes on must not move the default time ranges
	return &review{c: c, started: j.StartedAt, soft: ownSoftTime, env: envelope{s.Marker}, steps: j.Steps, sent: s.Sent, warnings: s.Warnings, tainted: s.Tainted}, nil
}

// OwnQuestion answers one question of a reviewer's tool.
func (r *Runner) OwnQuestion(ctx context.Context, j *security.OwnReviewJob, name string, input json.RawMessage) (*OwnReply, error) {
	rv, err := r.resume(ctx, j)
	if err != nil {
		return nil, err
	}
	if rv.full(0) {
		rv.warn(WarnLimit)
		raw, err := rv.session(0)
		if err != nil {
			return nil, err
		}
		if err := r.store.SaveOwnSession(ctx, &j.ReviewJob, raw); err != nil {
			return nil, err
		}
		return &OwnReply{Text: answerNow, Failed: true}, nil
	}
	st, err := rv.ask(ctx, name, input)
	if err != nil {
		return nil, err
	}
	n := len(rv.steps)
	if err := r.saveOwn(ctx, &j.ReviewJob, rv, st); err != nil {
		return nil, err
	}
	rv.sent += len(st.Output)
	text := "Check " + strconv.Itoa(n) + ":\n" + rv.env.wrap(st.Output)
	if rv.full(0) {
		text += "\n" + answerNow
	}
	return &OwnReply{Text: text, Failed: st.Failed}, nil
}

var ownModel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._:/@\[\]-]{0,79}$`)

// FinishOwn checks the answer of a reviewer like one of the API and stores it. The model is what the tool says.
func (r *Runner) FinishOwn(ctx context.Context, j *security.OwnReviewJob, answer json.RawMessage, model string, u OwnUsage) error {
	rv, err := r.resume(ctx, j)
	if err != nil {
		return err
	}
	var res *security.ReviewResult
	if j.Question != nil {
		res, err = checkAnswer(ctx, string(answer), rv.c, rv.steps, rv.tainted, rv.warnings)
	} else {
		res, err = check(string(answer), rv.c, rv.steps, rv.tainted, rv.warnings)
	}
	if err != nil {
		e := classify(ctx, err)
		res = &security.ReviewResult{ErrorCode: e.Code, Error: e.Detail}
	}
	if ownModel.MatchString(model) {
		res.Model = model
	}
	res.Usage = u.usage()
	return r.finish(ctx, &j.ReviewJob, *res)
}

// ownFailures are the reasons a reviewer can give. Nothing that its tool printed comes along: it stays in the log on that machine.
var ownFailures = map[string]bool{"signed_out": true, "tool_limit": true, "tool_failed": true, ErrTimeout: true, ErrInvalidAnswer: true, ErrRefused: true, security.ReviewErrReviewerGone: true}

// FailOwn ends a review that the reviewer could not make.
func (r *Runner) FailOwn(ctx context.Context, j *security.OwnReviewJob, code string) error {
	if !ownFailures[code] {
		code = "tool_failed"
	}
	return r.finish(ctx, &j.ReviewJob, security.ReviewResult{ErrorCode: code, Usage: security.ReviewUsage{Requests: 1}})
}
