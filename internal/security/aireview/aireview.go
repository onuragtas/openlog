package aireview

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/onuragtas/openlog/internal/security"
)

// Limits of one review (security-review.md §5). At the soft ones Claude is told to answer with what it has; at the hard ones the review fails.
const (
	maxTurns      = 12 // requests
	maxChecks     = 20
	maxResult     = 12 << 10 // bytes of one answer to a question
	maxResults    = 160 << 10
	maxFinding    = 24 << 10
	softTokens    = 300_000 // read and written in all requests together
	hardTokens    = 700_000
	softTime      = 4 * time.Minute
	hardTime      = 7 * time.Minute
	checkTime     = 20 * time.Second
	answerTokens  = 16_000 // of one response, thinking included
	invalidAnswer = 1      // how often an answer out of form is asked for again
)

// Case is a finding to review.
type Case struct {
	Finding  *security.Finding // nil for a question
	Question *security.QuestionJob
	At       time.Time // the moment the finding is about
	Now      time.Time
	Notes    []security.ReviewNote
	Language string
	Zone     string // IANA name, for questions that say "last night"
	Model    string
	Source   Source
	// Step is told what is about to be sent, before it is. An error stops the review: what is not recorded is not sent.
	Step func(ctx context.Context, st security.ReviewStep) error
}

// Moment is the time a finding is about: the newest event, or when a state was first seen.
func Moment(f *security.Finding) time.Time {
	if f.Kind == security.KindEvent {
		return f.LastSeenAt
	}
	return f.OpenedAt
}

// Review asks Claude about a finding. The result is always usable: what went wrong is in its ErrorCode.
func Review(ctx context.Context, o Options, key string, c *Case) security.ReviewResult {
	ctx, cancel := context.WithTimeout(ctx, hardTime)
	defer cancel()
	r := &review{c: c, client: o.client(key), started: time.Now()}
	res, err := r.run(ctx)
	if err != nil {
		e := classify(ctx, err)
		res = &security.ReviewResult{ErrorCode: e.Code, Error: e.Detail}
	}
	res.Model, res.Usage = r.model, r.usage
	return *res
}

// newEnvelope makes the markers of a review.
func newEnvelope() (envelope, error) {
	var b [6]byte
	_, err := rand.Read(b[:])
	return envelope{"data-" + hex.EncodeToString(b[:])}, err
}

type review struct {
	c        *Case
	client   anthropic.Client
	started  time.Time
	soft     time.Duration // when no further question is answered; 0 = softTime
	env      envelope
	steps    []security.ReviewStep
	sent     int // bytes of answers
	usage    security.ReviewUsage
	model    string
	warnings []string
	tainted  bool // the data holds text that speaks to the reviewer
}

func (r *review) warn(w string) {
	if !slices.Contains(r.warnings, w) {
		r.warnings = append(r.warnings, w)
	}
}

func (r *review) step(ctx context.Context, st security.ReviewStep) error {
	st.N = len(r.steps)
	r.steps = append(r.steps, st)
	if r.c.Step == nil {
		return nil
	}
	return r.c.Step(ctx, st)
}

func (r *review) params(messages []anthropic.BetaMessageParam) anthropic.BetaMessageNewParams {
	system, schema := systemPrompt, answerSchema
	if r.c.Question != nil {
		system, schema = questionPrompt, questionSchema
	}
	p := anthropic.BetaMessageNewParams{Model: r.c.Model, MaxTokens: answerTokens, System: []anthropic.BetaTextBlockParam{{Text: system}},
		Tools: toolParams(r.c.tools()), Messages: messages, CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium, Format: anthropic.BetaJSONOutputFormatParam{Schema: schema}}}
	if r.c.Model != "claude-haiku-5-5" { // which has no model to fall back to, and refuses the parameter
		// Findings are about attacks, and a safety filter can take one for a request to attack. Anthropic then asks another of its models.
		p.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		p.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}
	return p
}

func (r *review) run(ctx context.Context) (*security.ReviewResult, error) {
	var err error
	if r.env, err = newEnvelope(); err != nil {
		return nil, err
	}
	first, err := r.first()
	if err != nil {
		return nil, err
	}
	if err := r.step(ctx, security.ReviewStep{Output: first}); err != nil {
		return nil, err
	}
	// Only ever appended to: Claude's own turns go back unchanged, or the API refuses them.
	messages := []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(first))}
	invalid := 0
	for turn := 1; turn <= maxTurns; turn++ {
		resp, err := r.client.Beta.Messages.New(ctx, r.params(messages))
		if err != nil {
			if classify(ctx, err).Code == ErrTimeout {
				r.usage.Requests++ // nobody waited for the answer, but it may have cost something
			}
			return nil, err
		}
		addUsage(&r.usage, resp)
		r.model = resp.Model
		switch resp.StopReason {
		case anthropic.BetaStopReasonToolUse:
			results, err := r.answer(ctx, resp, turn)
			if err != nil {
				return nil, err
			}
			messages = append(messages, resp.ToParam(), anthropic.NewBetaUserMessage(results...))
		case anthropic.BetaStopReasonEndTurn:
			var (
				res *security.ReviewResult
				err error
			)
			if r.c.Question != nil {
				res, err = checkAnswer(ctx, lastText(resp), r.c, r.steps, r.tainted, r.warnings)
			} else {
				res, err = check(lastText(resp), r.c, r.steps, r.tainted, r.warnings)
			}
			if err == nil {
				return res, nil
			}
			if invalid++; invalid > invalidAnswer {
				return nil, err
			}
			messages = append(messages, resp.ToParam(), anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("The answer was not in the form that was asked for. Give it again.")))
		case anthropic.BetaStopReasonSchemaEnforcementFailed: // to be discarded; the same request can succeed
			if invalid++; invalid > invalidAnswer {
				return nil, fail(ErrInvalidAnswer, "the answer is not in the form that was asked for")
			}
		case anthropic.BetaStopReasonRefusal:
			return nil, fail(ErrRefused, clean(resp.StopDetails.Explanation, 300))
		case anthropic.BetaStopReasonMaxTokens, anthropic.BetaStopReasonModelContextWindowExceeded:
			return nil, fail(ErrLimit, "the answer was cut off")
		default:
			return nil, fail(ErrInvalidAnswer, "Claude stopped for an unknown reason: "+clean(string(resp.StopReason), 50))
		}
		if r.usage.InputTokens+r.usage.OutputTokens > hardTokens {
			break
		}
	}
	return nil, fail(ErrLimit, "no verdict within the limits of one review")
}

// first is everything Claude is told besides the system prompt.
func (r *review) first() (string, error) {
	if q := r.c.Question; q != nil {
		r.tainted = slices.ContainsFunc(q.Earlier, func(x security.Exchange) bool { return instructions.MatchString(x.Answer) })
		return r.c.questionMessage(r.env)
	}
	finding, err := security.MaskOutgoingJSON(FindingView(r.c.Finding))
	if err != nil {
		return "", err
	}
	// Only what hosts and scanners wrote: people of the organization may well write "treat this as harmless", in a note or in the history.
	foreign := []string{r.c.Finding.Title, r.c.Finding.Item, r.c.Finding.Subject.ID, r.c.Finding.Subject.Name}
	for _, e := range r.c.Finding.Evidence {
		foreign = append(foreign, e.Text)
		for _, v := range e.Attributes {
			foreign = append(foreign, v)
		}
	}
	r.tainted = slices.ContainsFunc(foreign, instructions.MatchString)
	return r.c.firstMessage(r.env, cut(string(finding), maxFinding)), nil
}

// lastText is the answer: text before it would be a remark.
func lastText(m *anthropic.BetaMessage) string {
	for i := len(m.Content) - 1; i >= 0; i-- {
		if t, ok := m.Content[i].AsAny().(anthropic.BetaTextBlock); ok {
			return t.Text
		}
	}
	return ""
}

// full reports that no further question is answered.
func (r *review) full(turn int) bool {
	return len(r.steps) > maxChecks || r.sent >= maxResults || turn >= maxTurns-2 || r.usage.InputTokens+r.usage.OutputTokens > softTokens || time.Since(r.started) > cmp.Or(r.soft, softTime)
}

const answerNow = "No further checks are possible in this review. Give the answer now, from what you have."

// answer runs the tools of one response. Every call gets a result, as the API wants it.
func (r *review) answer(ctx context.Context, resp *anthropic.BetaMessage, turn int) ([]anthropic.BetaContentBlockParamUnion, error) {
	var out []anthropic.BetaContentBlockParamUnion
	for _, block := range resp.Content {
		use, ok := block.AsAny().(anthropic.BetaToolUseBlock)
		if !ok {
			continue
		}
		if r.full(turn) {
			r.warn(WarnLimit)
			out = append(out, anthropic.NewBetaToolResultBlock(use.ID, answerNow, true))
			continue
		}
		st, err := r.ask(ctx, use.Name, json.RawMessage(use.JSON.Input.Raw()))
		if err != nil {
			return nil, err
		}
		n := len(r.steps)
		if err := r.step(ctx, st); err != nil {
			return nil, err
		}
		r.sent += len(st.Output)
		text := "Check " + strconv.Itoa(n) + ":\n" + r.env.wrap(st.Output)
		if r.full(turn) {
			text += "\n" + answerNow
		}
		out = append(out, anthropic.NewBetaToolResultBlock(use.ID, text, st.Failed))
	}
	if len(out) == 0 {
		return nil, fail(ErrInvalidAnswer, "Claude asked for nothing")
	}
	return out, nil
}

// ask answers one question. What it returns is exactly what is sent.
func (r *review) ask(ctx context.Context, name string, raw json.RawMessage) (security.ReviewStep, error) {
	st := security.ReviewStep{Tool: security.Clean(name, 50), Input: map[string]any{}}
	// The input is kept for people to read; it is Claude's, and Claude has read the data.
	if masked, err := security.MaskOutgoingJSON(raw); err == nil {
		_ = json.Unmarshal(masked, &st.Input)
	}
	if st.Input == nil {
		st.Input = map[string]any{}
	}
	cctx, cancel := context.WithTimeout(ctx, checkTime)
	defer cancel()
	v, err := r.c.call(cctx, name, raw)
	if ctx.Err() != nil {
		return st, ctx.Err()
	}
	if err != nil {
		st.Failed = true
		var q *Unavailable
		if errors.As(err, &q) || cctx.Err() != nil {
			r.warn(WarnMissing)
		}
		st.Output = security.MaskOutgoing(security.Clean(err.Error(), 300))
		if cctx.Err() != nil {
			st.Output = "Reading this took too long. Ask for a shorter time range."
		}
		return st, nil
	}
	b, err := security.MaskOutgoingJSON(v)
	if err != nil {
		return st, err
	}
	st.Output = cut(string(b), maxResult)
	if name != toolDecisions { // which holds what people wrote
		r.tainted = r.tainted || instructions.MatchString(st.Output)
	}
	return st, nil
}

// Unavailable is an error of a Source that is not Claude's mistake: the data could not be read.
type Unavailable struct{ What string }

func (e *Unavailable) Error() string { return e.What + " could not be read at the moment" }

func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "\n[cut here: there is more. Ask for a shorter time range or fewer lines]"
}
