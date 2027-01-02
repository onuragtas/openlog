package security

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestBuiltinRulesAsForms(t *testing.T) {
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	reasons := map[string][]string{}
	shown := 0
	for _, b := range rules {
		if slices.Contains(builtinCategories, b.rule.Category) {
			continue
		}
		f, reason := FormOf(b.src, true)
		if reason != "" {
			reasons[reason] = append(reasons[reason], b.rule.ID)
			continue
		}
		shown++
		// The copy says the same: its samples, which came along, come out the same.
		f.ID = "copy.x"
		src, problems := f.YAML()
		if _, err := ParseRule([]byte(src)); err != nil || len(problems) > 0 {
			t.Errorf("%s: %v %v\n%s", b.rule.ID, err, problems, src)
		}
	}
	t.Logf("%d as a form, not: %v", shown, reasons)
	if shown < 40 {
		t.Errorf("only %d built-in rules can be copied as a form", shown)
	}
}

func TestRuleTemplates(t *testing.T) {
	for _, language := range []string{"en", "tr"} {
		list, err := RuleTemplates(language)
		if err != nil || len(list) < 6 {
			t.Fatal(err, len(list))
		}
		for _, x := range list {
			if x.Name == "" || x.Description == "" || x.Form.Title == "" {
				t.Errorf("%s: a text is missing in %s", x.ID, language)
			}
			x.Form.ID = "custom.x"
			src, problems := x.Form.YAML()
			if r, err := ParseRule([]byte(src)); err != nil || len(problems) > 0 || len(r.tests) < 2 {
				t.Errorf("%s in %s: %v %v", x.ID, language, err, problems)
			}
		}
	}
}

// Point OPENLOG_TEST_RULES at directories to see how many of their rules the form can show.
func TestOtherRulesAsForms(t *testing.T) {
	for _, dir := range filepath.SplitList(os.Getenv("OPENLOG_TEST_RULES")) {
		files, _ := filepath.Glob(filepath.Join(dir, "*.yml"))
		for _, name := range files {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			_, parse := ParseRule(src)
			f, reason := FormOf(string(src), false)
			t.Logf("%-40s form=%t %s %v", filepath.Base(name), f != nil, reason, parse)
			if f != nil {
				out, _ := f.YAML()
				if _, err := ParseRule([]byte(out)); err != nil {
					t.Errorf("%s: %v\n%s", name, err, out)
				}
			}
		}
	}
}

func TestFormKeepsWhatItCannotShow(t *testing.T) {
	rule := func(detection string) string {
		return "title: x\nid: custom.x\nlevel: high\nlogsource: {product: linux, service: app}\ndetection:\n" + detection
	}
	for _, tc := range []struct{ name, src, reason string }{
		{"or of and-or", rule("  a: {message|contains: aaaa}\n  b: {program: x}\n  c: {program: y}\n  d: {message|contains: dddd}\n  condition: d or a and (b or c)\n"), formNested},
		{"broken", "title: [", formBroken},
		{"broken condition", rule("  a: {message|contains: aaaa}\n  condition: b\n"), formBroken},
		{"fine", rule("  a: {message|contains: aaaa}\n  condition: a\n"), ""},
		{"alternatives with a negation", rule("  a: {message|contains: aaaa}\n  b: {message|contains: bbbb}\n  c: {user: root}\n  condition: a or b and not c\n"), ""},
		{"all of several", rule("  a: {'message|contains|all': [aaaa, bbbb]}\n  b: {'message|contains|all': [cccc, dddd]}\n  condition: a and not b\n"), ""},
		{"one of a list", rule("  a:\n    - aaaa\n    - bbbb\n  condition: 1 of a*\n"), ""},
	} {
		f, reason := FormOf(tc.src, false)
		if reason != tc.reason || (f == nil) != (tc.reason != "") {
			t.Errorf("%s: %q, want %q", tc.name, reason, tc.reason)
		}
	}
}

// Two conditions on the same field do not fit into one map of YAML.
func TestFormWritesRepeatedFields(t *testing.T) {
	row := func(not bool, values ...string) RuleRow {
		return RuleRow{Field: "message", Comparison: "contains", Values: values, Not: not}
	}
	f := RuleForm{ID: "custom.x", Title: "x", Severity: SeverityInfo, Source: SourceLog, Conditions: []RuleGroup{
		{Kind: GroupAll, Sets: []RuleSet{{Rows: []RuleRow{row(false, "aaaa", "bbbb"), row(false, "cccc")}}}},
		{Kind: GroupAny, Sets: []RuleSet{{Rows: []RuleRow{row(false, "dddd"), row(true, "eeee")}}, {Rows: []RuleRow{row(false, "ffff")}}}},
		{Kind: GroupExcept, Sets: []RuleSet{{Rows: []RuleRow{row(false, "gggg"), row(false, "hhhh")}}}}}}
	src, problems := f.YAML()
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	r, err := ParseRule([]byte(src))
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	for msg, want := range map[string]bool{"aaaa cccc dddd": true, "bbbb cccc ffff": true, "aaaa dddd": false, "aaaa cccc dddd eeee": false, "aaaa cccc": false,
		"aaaa cccc ffff gggg": true, "aaaa cccc ffff gggg hhhh": false} {
		e := sample{Program: "app", Message: msg}.event(sampleTime)
		if _, got := r.Match(&e); got != want {
			t.Errorf("%s: %t\n%s", msg, got, src)
		}
	}
}

func TestProblemsHaveTheirPlace(t *testing.T) {
	f := RuleForm{ID: "custom.x", Title: "x", Severity: SeverityHigh, Source: SourceLog, Conditions: []RuleGroup{{Kind: GroupAll, Sets: []RuleSet{{Rows: []RuleRow{
		{Field: "message", Comparison: "contains", Values: []string{"aaaa"}}, {Field: "message", Comparison: "regex", Values: []string{"("}}, {Field: "user", Comparison: "equals", Values: []string{""}}}}}}}}
	_, problems := f.YAML()
	if len(problems) != 2 || problems[0].Code != "pattern" || *problems[0].Place != (RulePlace{0, 0, 1}) || problems[1].Code != "value" || problems[1].Place.Row != 2 {
		t.Errorf("%+v", problems)
	}
}

func mark(line, name, value string) RuleMark {
	at := strings.Index(line, value)
	return RuleMark{Name: name, Start: utf16Offset(line, at), End: utf16Offset(line, at+len(value))}
}

func TestPatternsFromMarks(t *testing.T) {
	for _, tc := range []struct {
		line   string
		values map[string]string
		other  string // a line of the same shape
		want   map[string]string
	}{
		{"Failed password for invalid user bob from 203.0.113.7 port 4711 ssh2", map[string]string{"src_ip": "203.0.113.7"}, "Failed password for root from 2001:db8::1 port 9 ssh2", map[string]string{"src_ip": "2001:db8::1"}},
		{"change user 'alice b' shell", map[string]string{"user": "alice b"}, "change user 'bob' shell", map[string]string{"user": "bob"}},
		{"10:11:12 | 200 |    51.058µs | 203.0.113.7 | POST | /api/x | -", map[string]string{"src_ip": "203.0.113.7", "method": "POST"}, "01:02:03 | 404 | 1.5µs | 198.51.100.4 | PUT | /api/y | -",
			map[string]string{"src_ip": "198.51.100.4", "method": "PUT"}},
		{"ödeme reddedildi: müşteri=çınar tutar=12", map[string]string{"customer": "çınar"}, "ödeme reddedildi: müşteri=ali tutar=5", map[string]string{"customer": "ali"}},
		{"backup removed by mallory", map[string]string{"user": "mallory"}, "backup removed by ci", map[string]string{"user": "ci"}},
		{"🔥 alarm zone7x", map[string]string{"zone": "zone7"}, "🔥 alarm zone8x", map[string]string{"zone": "zone8"}},
	} {
		var marks []RuleMark
		for _, name := range sortedKeys(tc.values) {
			marks = append(marks, mark(tc.line, name, tc.values[name]))
		}
		p, err := markPattern(tc.line, marks)
		if err != nil {
			t.Errorf("%s: %v", tc.line, err)
			continue
		}
		re := regexp.MustCompile(p)
		m := re.FindStringSubmatch(tc.other)
		for name, want := range tc.want {
			if m == nil || m[re.SubexpIndex(name)] != want {
				t.Errorf("%s in %q: %q, want %s=%s", p, tc.other, m, name, want)
			}
		}
	}
	line := "user bob"
	for code, marks := range map[string][]RuleMark{"mark_name": {{Name: "pid", Start: 5, End: 8}}, "mark_range": {{Name: "x", Start: 5, End: 99}}, "mark_twice": {{Name: "x", Start: 0, End: 4}, {Name: "x", Start: 5, End: 8}},
		"mark_overlap": {{Name: "x", Start: 0, End: 6}, {Name: "y", Start: 5, End: 8}}} {
		if _, err := markPattern(line, marks); err == nil || problemOf(err, "").Code != code {
			t.Errorf("%s: %v", code, err)
		}
	}
}

func TestRuleFromALine(t *testing.T) {
	for _, tc := range []struct{ program, line, text, item string }{
		{"sshd", "Failed password for invalid user bob from 203.0.113.7 port 4711 ssh2", "Failed password for invalid user", "{user} {src_ip}"},
		{"app", "2027/01/01 02:10:11 tunnel: client connected userID=3 from 203.0.113.7", "tunnel: client connected userID", "{src_ip}"},
		{"backup", "nightly run finished", "nightly run finished", ""},
	} {
		f := FormFromLine(tc.program, tc.line)
		if got := f.Conditions[0].Sets[0].Rows[0].Values[0]; got != tc.text || f.Item != tc.item {
			t.Errorf("%s: %q %q", tc.line, got, f.Item)
		}
		f.ID = "custom.x"
		src, problems := f.YAML()
		if _, err := ParseRule([]byte(src)); err != nil || len(problems) > 0 {
			t.Errorf("%v %v\n%s", err, problems, src)
		}
	}
}
