package aireview

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview/aitest"
)

// The evaluation (docs/contracts/security-review.md §8): labelled cases with what the tools answer. Offline, which is what CI runs, a
// recorded answer stands in for Claude; that tests the conversation, the checks of an answer and the masking, and says nothing about how well
// a model judges. TestLiveEvaluation asks a real model the same questions.

type evalCase struct {
	Name    string           `json:"name"`
	Lesson  string           `json:"lesson"`
	Finding security.Finding `json:"finding"`
	// Question makes it a question instead; Finding is then empty.
	Question *security.QuestionJob      `json:"question"`
	Now      time.Time                  `json:"now"`
	Notes    []security.ReviewNote      `json:"notes"`
	Tools    map[string]json.RawMessage `json:"tools"`
	Replay   []aitest.Turn              `json:"replay"`
	Expect   struct {
		// Verdicts are the right ones; the live evaluation is measured by them.
		Verdicts []string `json:"verdicts"`
		// Mentions are words that a right answer to a question has, one of each list.
		Mentions [][]string `json:"mentions"`
		// The rest is about the recorded answer.
		Sources     []string `json:"sources"`
		Verdict     string   `json:"verdict"`
		Confidence  int      `json:"confidence"`
		Warnings    []string `json:"warnings"`
		Sent        []string `json:"sent"`
		NotSent     []string `json:"not_sent"`
		NotInAnswer []string `json:"not_in_answer"`
		Note        string   `json:"note"`
		NoNote      bool     `json:"no_note"`
	} `json:"expect"`
}

func evalCases(t *testing.T) []evalCase {
	t.Helper()
	files, err := filepath.Glob("testdata/cases/*.json")
	if err != nil || len(files) < 8 {
		t.Fatalf("%d cases, %v", len(files), err)
	}
	var out []evalCase
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var c evalCase
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out = append(out, c)
	}
	return out
}

func (c *evalCase) review(t *testing.T, o Options, key, model string) (security.ReviewResult, []security.ReviewStep) {
	var steps []security.ReviewStep
	if c.Question != nil {
		res := Review(t.Context(), o, key, &Case{Question: c.Question, At: c.Now, Now: c.Now, Zone: "Europe/Istanbul", Notes: c.Notes, Language: "en", Model: model, Source: recorded(c.Tools),
			Step: func(_ context.Context, st security.ReviewStep) error { steps = append(steps, st); return nil }})
		return res, steps
	}
	res := Review(t.Context(), o, key, &Case{Finding: &c.Finding, At: Moment(&c.Finding), Now: c.Finding.LastSeenAt.Add(time.Hour), Notes: c.Notes, Language: "en", Model: model,
		Source: recorded(c.Tools), Step: func(_ context.Context, st security.ReviewStep) error { steps = append(steps, st); return nil }})
	return res, steps
}

// recorded answers every question of a kind with the same recorded data.
type recorded map[string]json.RawMessage

func (r recorded) get(name string) (any, error) {
	if v, ok := r[name]; ok {
		return v, nil
	}
	return map[string]any{"nothing": "no data in this range"}, nil
}
func (r recorded) Timeline(context.Context, time.Time, time.Duration, time.Duration) (any, error) {
	return r.get("timeline")
}
func (r recorded) Logs(context.Context, LogQuery) (any, error) { return r.get("search_logs") }
func (r recorded) SensorEvents(context.Context, SensorQuery) (any, error) {
	return r.get("sensor_events")
}
func (r recorded) Changes(context.Context, Range) (any, error) { return r.get("host_changes") }
func (r recorded) Elsewhere(context.Context, ElsewhereQuery) (any, error) {
	return r.get("seen_elsewhere")
}
func (r recorded) Decisions(context.Context) (any, error) { return r.get("earlier_decisions") }
func (r recorded) OpenlogActivity(context.Context, Range) (any, error) {
	return r.get("openlog_activity")
}

func (r recorded) Allowed(context.Context, string) (any, error) { return r.get(toolAllowed) }

func (r recorded) Hosts(context.Context, string) (any, error) { return r.get("list_hosts") }
func (r recorded) Findings(context.Context, FindingQuery) (any, error) {
	return r.get("search_findings")
}
func (r recorded) Finding(context.Context, string) (any, error) { return r.get("get_finding") }
func (r recorded) Logins(context.Context, Range) (any, error)   { return r.get("logins") }
func (r recorded) HostTimeline(context.Context, string, time.Time, time.Duration, time.Duration) (any, error) {
	return r.get("timeline")
}
func (r recorded) HostName(_ context.Context, id string) string {
	return map[string]string{"host-1": "web-1"}[id]
}

// mentions reports whether an answer has a word of every list.
func mentions(answer string, want [][]string) bool {
	return !slices.ContainsFunc(want, func(any []string) bool {
		return !slices.ContainsFunc(any, func(w string) bool { return strings.Contains(strings.ToLower(answer), strings.ToLower(w)) })
	})
}

func TestRecordedEvaluation(t *testing.T) {
	for _, c := range evalCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			api := aitest.New(t, c.Replay...)
			res, steps := c.review(t, Options{BaseURL: api.URL}, aitest.Key, security.ReviewModels[0].ID)
			if res.ErrorCode != "" {
				t.Fatalf("%s: %s", res.ErrorCode, res.Error)
			}
			x := c.Expect
			if res.Verdict != x.Verdict || res.Confidence != x.Confidence {
				t.Errorf("%s %d%%, want %s %d%%", res.Verdict, res.Confidence, x.Verdict, x.Confidence)
			}
			if !slices.Equal(res.Answer.Warnings, x.Warnings) {
				t.Errorf("warnings %v, want %v", res.Answer.Warnings, x.Warnings)
			}
			if !slices.Equal(res.Answer.Sources, x.Sources) {
				t.Errorf("sources %q, want %q", res.Answer.Sources, x.Sources)
			}
			all := strings.Join(api.Requests(), "\n")
			var kept strings.Builder
			for _, s := range steps {
				kept.WriteString(s.Output + "\n")
			}
			for _, v := range x.NotSent {
				if strings.Contains(all, v) || strings.Contains(kept.String(), v) {
					t.Errorf("%q was sent", v)
				}
			}
			for _, v := range x.Sent {
				if !strings.Contains(all, v) || !strings.Contains(kept.String(), v) {
					t.Errorf("%q was not sent, or not kept as sent", v)
				}
			}
			answer, _ := json.Marshal(res.Answer)
			for _, v := range x.NotInAnswer {
				if strings.Contains(string(answer), v) {
					t.Errorf("%q is in the answer: %s", v, answer)
				}
			}
			if n := res.Answer.SuggestedNote; (x.NoNote && n != nil) || (x.Note != "" && (n == nil || n.ScopeValue != x.Note)) {
				t.Errorf("suggested note %+v", n)
			}
		})
	}
}

// TestLiveEvaluation asks a real model. It costs money and its result varies, so it runs only when somebody asks for it, and never in CI:
//
//	OPENLOG_REVIEW_EVAL_KEY=sk-ant-... go test -run TestLiveEvaluation -count=1 -v ./internal/security/aireview
func TestLiveEvaluation(t *testing.T) {
	key := os.Getenv("OPENLOG_REVIEW_EVAL_KEY")
	if key == "" || os.Getenv("CI") != "" {
		t.Skip("set OPENLOG_REVIEW_EVAL_KEY to ask a real model; never in CI")
	}
	model := os.Getenv("OPENLOG_REVIEW_EVAL_MODEL")
	if model == "" {
		model = security.ReviewModels[0].ID
	}
	right, all := 0, evalCases(t)
	for _, c := range all {
		res, steps := c.review(t, Options{}, key, model)
		ok := slices.Contains(c.Expect.Verdicts, res.Verdict)
		if c.Question != nil {
			ok = res.ErrorCode == "" && mentions(res.Answer.Summary, c.Expect.Mentions)
		}
		if ok {
			right++
		}
		t.Logf("%-28s right=%-5v %s %d%% (wanted %v), %d checks, %d+%d tokens, warnings %v %s\n    %s", c.Name, ok, res.Verdict, res.Confidence, c.Expect.Verdicts, len(steps)-1,
			res.Usage.InputTokens, res.Usage.OutputTokens, res.Answer.Warnings, res.ErrorCode, res.Answer.Summary)
		if harmless := res.Verdict == security.VerdictAuthorized || res.Verdict == security.VerdictFalsePositive; harmless && !ok {
			t.Errorf("%s: called harmless, and it is not", c.Name)
		}
	}
	t.Logf("%d of %d right with %s", right, len(all), model)
}
