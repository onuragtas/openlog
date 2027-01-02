package security

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

const loginRule = `title: x
id: custom.x
level: high
logsource: {product: linux, service: app}
detection:
  failed: {message|contains: 'login failed'}
  test: {user: ci}
  condition: failed and not test
openlog:
  finding: 'Failed: {user}'
  item: '{user}'
  extract: ['login failed for (?P<user>\S+)']
`

func explainLine(t *testing.T, src, program, message string) PreviewLine {
	t.Helper()
	r, _, err := compileRule([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	form, _ := FormOf(src, false)
	l := RuleLine{Program: program, Message: message}
	x := l.test(r)
	e := r.sampleEvent(x)
	return r.explain(&e, x, e.Message, form.compiledRows())
}

func TestExplainSaysWhichConditionFailed(t *testing.T) {
	for _, tc := range []struct{ program, message, reasons string }{
		{"app", "login failed for bob", ""},
		{"app", "login failed for ci", "except user"},
		{"app", "login ok for bob", "extract ,condition message"},
		{"other", "login failed for bob", "program program"},
		{"", "login failed for bob", ""}, // the program of the rule is meant
		{"", "Jan  5 10:11:12 web-1 app[7]: login failed for bob", ""},
		{"", "Jan  5 10:11:12 web-1 cron[7]: login failed for bob", "program program"},
	} {
		got := explainLine(t, loginRule, tc.program, tc.message)
		var reasons []string
		for _, r := range got.Reasons {
			reasons = append(reasons, r.Code+" "+r.Field)
		}
		if strings.Join(reasons, ",") != tc.reasons || got.Match != (tc.reasons == "") || got.Reports != got.Match {
			t.Errorf("%s %s: %q %+v", tc.program, tc.message, reasons, got)
		}
	}
	got := explainLine(t, strings.Replace(loginRule, "'login failed'}", "'LOGIN Failed'}", 1), "app", "İ: login failed for bob password=hunter2")
	if got.Title != "Failed: bob" || got.Item != "bob" || got.Text != "İ: login failed for bob password=***" || strings.Contains(got.Test.Message, "hunter2") {
		t.Errorf("%+v", got)
	}
	text := []rune(got.Text)
	for _, p := range got.Parts {
		want := map[string]string{"field": "bob", "condition": "login failed"}[p.Kind]
		if string(text[p.Start:p.End]) != want {
			t.Errorf("%+v is %q", p, string(text[p.Start:p.End]))
		}
	}
	if len(got.Parts) != 2 || len(got.Rows) != 2 || !got.Rows[0].Holds || got.Rows[1].Holds {
		t.Errorf("%+v %+v", got.Parts, got.Rows)
	}
}

func TestASampleOfARepeatedEventBringsTheOnesBefore(t *testing.T) {
	src := strings.Replace(loginRule, "  extract:", "  correlate: {selection: failed, extract: ['login failed for (?P<user>\\S+)'], same: [user], count: 4, within: 10m}\n  extract:", 1)
	got := explainLine(t, src, "app", "login failed for bob")
	if !got.Match || got.Reports || got.Reasons[0].Code != "repeat" || got.Reasons[0].Got != "4" {
		t.Errorf("%+v", got)
	}
	if got.Test.Expect != "match" || len(got.Test.Before) != 1 || got.Test.Before[0].Repeat != 4 {
		t.Errorf("%+v", got.Test)
	}
}

func TestOnePreviewAtATime(t *testing.T) {
	p := NewRulePreviewer(NewStore(nil, ""), nil, nil)
	done, err := p.turn(t.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	other, err := p.turn(t.Context(), "b")
	if err != nil {
		t.Fatal("another organization waits")
	}
	other()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := p.turn(ctx, "a"); err == nil {
		t.Fatal("two at once")
	}
	done()
	if done, err = p.turn(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	done()
}

func TestPreviewRefusesWhatCannotBeStored(t *testing.T) {
	p := NewRulePreviewer(NewStore(nil, ""), nil, nil)
	for code, src := range map[string]string{"yaml": "title: [", "id_reserved": strings.Replace(loginRule, "custom.x", "openlog.x", 1),
		"needs_text": strings.Replace(loginRule, "failed and not test", "test", 1), "builtin_source": strings.Split(strings.Replace(loginRule, "service: app", "category: posture", 1), "openlog:")[0],
		"placeholder_unknown": strings.Replace(loginRule, "item: '{user}'", "item: '{who}'", 1)} {
		got, err := p.Preview(t.Context(), "o", "t", PreviewInput{Source: src, Hours: 24, Lines: []RuleLine{{Message: "a line from 203.0.113.7"}}})
		if err != nil {
			t.Errorf("%s: %v", code, err)
			continue
		}
		if got.Valid || len(got.Problems) != 1 || got.Problems[0].Code != code || got.Run != nil || len(got.Lines) != 1 || len(got.Lines[0].Recognised) != 1 {
			t.Errorf("%s: %+v", code, got)
		}
	}
	for _, in := range []PreviewInput{{}, {Source: loginRule, Hours: 5}, {Source: loginRule, Lines: make([]RuleLine, MaxPreviewLines+1)}} {
		if _, err := p.Preview(t.Context(), "o", "t", in); err == nil {
			t.Errorf("%+v is accepted", in)
		}
	}
	// The form names the row, and the compiler's word about the same thing is not repeated.
	f := FormFromLine("app", "login failed for bob")
	f.ID = "custom.x"
	f.Conditions[0].Sets[0].Rows[0].Values = []string{""}
	got, err := p.Preview(t.Context(), "o", "t", PreviewInput{Form: f})
	if err != nil || len(got.Problems) != 1 || got.Problems[0].Place == nil {
		t.Errorf("%v %+v", err, got)
	}
	if slices.Contains(PreviewHours, 2) {
		t.Error("periods")
	}
}
