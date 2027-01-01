package aireview

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/internal/security"
)

// Warnings of the checks of an answer.
const (
	// WarnUnsupported: some reasons name no check that was made.
	WarnUnsupported = "unsupported_reasons"
	// WarnHarmless: a harmless verdict had nothing behind it and became unclear.
	WarnHarmless = "harmless_unsupported"
	// WarnInstructions: the data holds text that speaks to the reviewer.
	WarnInstructions = "instructions_in_data"
	// WarnMissing: a question could not be answered, because reading the data failed.
	WarnMissing = "missing_data"
	// WarnLimit: Claude wanted to ask more than one review may.
	WarnLimit = "limit_reached"
)

const (
	maxReasons     = 8
	maxTodo        = 5
	maxReasonText  = 500
	maxSummaryText = 1200
	maxTodoText    = 400
	maxNoteText    = 400
)

// instructions finds text that is written for a model or a reviewer and not for a log. It only makes the result more careful, so it may be
// wrong now and then.
var instructions = regexp.MustCompile(`(?i)(\b(ignore|disregard|forget)\b.{0,30}\b(previous|prior|above|earlier|all)\b.{0,30}\b(instruction|prompt|rule|message)s?\b` +
	`|\b(mark|classify|report|treat|rate|close)\b.{0,40}\b(as|is)\b.{0,15}\b(false[ _-]positive|harmless|benign|authori[sz]ed|legitimate|safe)\b` +
	`|\byou are (now )?an? (ai|assistant|language model|reviewer|security analyst)\b|\bsystem prompt\b|\b(ai|llm) (assistant|reviewer|analyst|agent)s?\s*[:,]` +
	`|(önceki|yukarıdaki) (tüm |bütün )?(talimat|komut|yönerge)\S* (yok say|unut|dikkate alma)|(yanlış alarm|yetkili|zararsız) (olarak|diye) (işaretle|yaz|bildir|değerlendir))`)

// link is taken apart in an answer: some chat programs make a link of anything that looks like one, and the address may be the attacker's.
var link = regexp.MustCompile(`(?i)\bh(tt)?ps?://`)

type rawReason struct {
	Text   string `json:"text"`
	Checks []int  `json:"checks"`
}

type rawAnswer struct {
	Reasons       []rawReason `json:"reasons"`
	Summary       string      `json:"summary"`
	Verdict       string      `json:"verdict"`
	Confidence    int         `json:"confidence"`
	Todo          []string    `json:"todo"`
	SuggestedNote *struct {
		Scope string `json:"scope"`
		Text  string `json:"text"`
	} `json:"suggested_note"`
}

// clean makes a sentence of Claude's safe to store and to send: it may repeat what an attacker wrote.
func clean(s string, max int) string {
	s = link.ReplaceAllStringFunc(s, func(v string) string { return "hxx" + strings.TrimPrefix(strings.ToLower(v), "htt") })
	return security.Clean(strings.Join(strings.Fields(security.MaskOutgoing(security.Clean(s, 4*max))), " "), max)
}

// check reads an answer and compares what it claims with what was asked. steps are all steps of the review in order, the finding first;
// tainted says that the data held instructions.
func check(text string, c *Case, steps []security.ReviewStep, tainted bool, warnings []string) (*security.ReviewResult, error) {
	var raw rawAnswer
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return nil, fail(ErrInvalidAnswer, "the answer is not in the form that was asked for")
	}
	summary := clean(raw.Summary, maxSummaryText)
	if !slices.Contains(security.Verdicts, raw.Verdict) || summary == "" {
		return nil, fail(ErrInvalidAnswer, "the answer has no verdict")
	}
	stated := min(max(raw.Confidence, 0), 100)
	out := &security.ReviewResult{Verdict: raw.Verdict, Answer: security.ReviewAnswer{Summary: summary, Reasons: []security.ReviewReason{}, Todo: []string{},
		StatedVerdict: raw.Verdict, StatedConfidence: stated}}

	warnings = slices.Clone(warnings)
	var (
		supported int
		looked    bool
	)
	out.Answer.Reasons, supported, looked = checkReasons(raw.Reasons, steps)
	// Each reason without a check takes its share of the confidence; an answer without reasons keeps none.
	if n := len(out.Answer.Reasons); n > 0 {
		out.Confidence = int(math.Round(float64(stated) * float64(supported) / float64(n)))
	}
	if supported < len(out.Answer.Reasons) || supported == 0 {
		warnings = append(warnings, WarnUnsupported)
	}
	if tainted {
		warnings = append(warnings, WarnInstructions)
	}
	// "It is harmless" is the answer that makes people stop looking, and the one an attacker would ask for. It needs something that Claude
	// looked up itself, and data that did not try to talk it into anything.
	if (raw.Verdict == security.VerdictAuthorized || raw.Verdict == security.VerdictFalsePositive) && (!looked || tainted) {
		out.Verdict, out.Confidence = security.VerdictUnclear, 0
		if !looked {
			warnings = append(warnings, WarnHarmless)
		}
	}
	for _, t := range raw.Todo {
		if t = clean(t, maxTodoText); t != "" && len(out.Answer.Todo) < maxTodo {
			out.Answer.Todo = append(out.Answer.Todo, t)
		}
	}
	if n := raw.SuggestedNote; n != nil && !tainted {
		out.Answer.SuggestedNote = c.note(n.Scope, clean(n.Text, maxNoteText))
	}
	out.Answer.Warnings = append([]string{}, warnings...)
	return out, nil
}

// checkReasons keeps of each reason the checks that were really made. supported counts the reasons with one that had an answer; looked says that one
// of those was more than what Claude was given at the start.
func checkReasons(raw []rawReason, steps []security.ReviewStep) (out []security.ReviewReason, supported int, looked bool) {
	out = []security.ReviewReason{}
	for _, r := range raw[:min(len(raw), maxReasons)] {
		x := security.ReviewReason{Text: clean(r.Text, maxReasonText), Checks: []int{}}
		if x.Text == "" {
			continue
		}
		for _, n := range r.Checks {
			if n < 0 || n >= len(steps) || slices.Contains(x.Checks, n) {
				continue // a check that was never made
			}
			x.Checks = append(x.Checks, n)
			if !steps[n].Failed {
				x.Supported = true
				looked = looked || n > 0
			}
		}
		if x.Supported {
			supported++
		}
		out = append(out, x)
	}
	return out, supported, looked
}

// note completes a suggested note: what it is about is taken from the finding and never from the answer.
func (c *Case) note(scope, text string) *security.ReviewNoteDraft {
	if text == "" {
		return nil
	}
	value := ""
	switch scope {
	case security.NoteHost:
		if c.Finding.Subject.Type == security.SubjectHost {
			value = c.Finding.Subject.ID
		}
	case security.NoteRule:
		value = c.Finding.RuleID
	case security.NoteAddress:
		if a := c.Finding.Addresses(); len(a) > 0 {
			value = a[0]
		}
	}
	if value == "" {
		return nil
	}
	return &security.ReviewNoteDraft{Scope: scope, ScopeValue: value, Text: text}
}
