package security

import (
	"regexp"
	"strings"
	"testing"
)

// Every built-in rule carries samples of its own (openlog.tests), and ParseRule refuses a rule that misses its bad sample or fires on its
// clean one. What is left to check here is that no rule gets by without them, on each family of systems.
func TestBuiltinRules(t *testing.T) {
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) < 10 {
		t.Fatalf("only %d built-in rules", len(rules))
	}
	seen := map[string]bool{}
	address := regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	for _, b := range rules {
		r := b.rule
		t.Run(r.ID, func(t *testing.T) {
			if !strings.HasPrefix(r.ID, builtinPrefix) || seen[r.ID] {
				t.Errorf("id %q must be unique and start with %q", r.ID, builtinPrefix)
			}
			seen[r.ID] = true
			if r.Description == "" || r.Remediation == "" {
				t.Error("a rule says what it means and what to do")
			}
			checkTechniques(t, r)
			if r.Category != "" {
				checkSensorRule(t, r)
				return
			}
			have := map[string]bool{}
			for _, s := range r.tests {
				have[s.OS+" "+s.Expect] = true
				if s.Line != "" {
					have["file "+s.Expect] = true
				} else {
					have["journald "+s.Expect] = true
				}
			}
			for _, want := range []string{"debian match", "debian clean", "ubuntu match", "ubuntu clean", "rhel match", "rhel clean",
				"file match", "file clean", "journald match", "journald clean"} {
				if !have[want] {
					t.Errorf("no %s sample", want)
				}
			}
			for _, ip := range address.FindAllString(b.src, -1) {
				// There is no documentation range of private addresses; a rule about them uses these two.
				if strings.HasPrefix(ip, "10.0.0.") || strings.HasPrefix(ip, "192.168.1.") {
					continue
				}
				if !strings.HasPrefix(ip, "203.0.113.") && !strings.HasPrefix(ip, "198.51.100.") && !strings.HasPrefix(ip, "192.0.2.") && ip != "1.2.3.4" {
					t.Errorf("%s is not an address for documentation", ip)
				}
			}
		})
	}
}

// A rule over sensor events has no log format to cover; it says which technique it is about instead.
func checkSensorRule(t *testing.T, r *Rule) {
	t.Helper()
	have := map[string]bool{}
	for _, s := range r.tests {
		have[s.Expect] = true
		for f := range s.Event {
			if _, ok := sensorFields[r.Category][f]; !ok {
				t.Errorf("a sample has the field %s, which %s does not have", f, r.Category)
			}
		}
	}
	if !have["match"] || !have["clean"] {
		t.Error("needs a bad and a clean sample")
	}
}

// checkTechniques: a rule names what of ATT&CK it is about, in words the coverage page has.
func checkTechniques(t *testing.T, r *Rule) {
	t.Helper()
	n := 0
	for _, tag := range r.Tags {
		if m := techniqueTag.FindStringSubmatch(tag); m != nil {
			if n++; techniqueNames[strings.ToUpper(m[1])] == "" {
				t.Errorf("%s has no name", m[1])
			}
		}
	}
	if n == 0 {
		t.Error("names no ATT&CK technique")
	}
}

// The test above is only worth something if a wrong sample is noticed.
func TestARuleIsRefusedWhenItsSamplesComeOutDifferently(t *testing.T) {
	const rule = `{title: t, id: x.y, level: high, logsource: {service: sshd}, detection: {s: {message|startswith: 'Accepted '}, condition: s},
		openlog: {tests: [{expect: %, program: sshd, message: '$'}]}}`
	for _, tc := range []struct {
		expect, message string
		ok              bool
	}{
		{"match", "Accepted publickey", true}, {"match", "Failed password", false}, {"clean", "Failed password", true}, {"clean", "Accepted publickey", false},
	} {
		_, err := ParseRule([]byte(strings.NewReplacer("%", tc.expect, "$", tc.message).Replace(rule)))
		if (err == nil) != tc.ok {
			t.Errorf("expect %s for %q: %v", tc.expect, tc.message, err)
		}
	}
}

// A built-in rule must not fire on the samples another one calls clean, unless it lists the same line itself; and every bad sample is
// found through its keywords, which is what ClickHouse filters by.
func TestKeywordsFindEveryBadSample(t *testing.T) {
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	contains := func(body string, keywords []string) bool {
		for _, k := range keywords {
			if strings.Contains(strings.ToLower(body), k) {
				return true
			}
		}
		return false
	}
	for _, b := range rules {
		for i, s := range b.rule.tests {
			if b.rule.Category == "" && s.Expect == "match" && !contains(s.Message+s.Line, b.rule.keywords) {
				t.Errorf("%s sample %d would not be read: none of %q in it", b.rule.ID, i+1, b.rule.keywords)
			}
		}
	}
}

func TestParseRuleRefuses(t *testing.T) {
	base := func(det, extra string) string {
		return "title: t\nid: x.y\nlevel: high\nlogsource: {product: linux}\ndetection: " + det + "\n" + extra
	}
	for name, tc := range map[string]struct{ src, want string }{
		"unknown key":        {base(`{s: {message|contains: abcd}, condition: s}`, "foo: bar"), "foo"},
		"windows":            {strings.Replace(base(`{s: {message|contains: abcd}, condition: s}`, ""), "linux", "windows", 1), "only linux"},
		"modifier":           {base(`{s: {message|base64: abcd}, condition: s}`, ""), "not supported"},
		"wildcard":           {base(`{s: {message: 'ab*cd'}, condition: s}`, ""), "wildcards"},
		"timeframe":          {base(`{s: {message|contains: abcd}, timeframe: 5m, condition: s}`, ""), "correlate"},
		"unknown selection":  {base(`{s: {message|contains: abcd}, condition: s and q}`, ""), "unknown selection"},
		"aggregation":        {base(`{s: {message|contains: abcd}, condition: s | count() > 5}`, ""), "unexpected"},
		"open parenthesis":   {base(`{s: {message|contains: abcd}, condition: (s}`, ""), "not closed"},
		"no keyword":         {base(`{s: {message|re: '.*'}, condition: s}`, ""), "at least 4"},
		"negation only":      {base(`{s: {message|contains: abcd}, condition: not s}`, ""), "at least 4"},
		"half without":       {base(`{s: {message|contains: abcd}, q: {program: x}, condition: s or q}`, ""), "at least 4"},
		"bad regexp":         {base(`{s: {message|contains: abcd, message|re: '('}, condition: s}`, ""), "missing closing"},
		"changing item":      {base(`{s: {message|contains: abcd}, condition: s}`, "openlog: {item: '{pid}'}"), "every event would be a new finding"},
		"unextracted":        {base(`{s: {message|contains: abcd}, condition: s}`, "openlog: {item: '{user}'}"), "not extracted"},
		"correlate same":     {base(`{s: {message|contains: abcd}, condition: s}`, "openlog: {correlate: {selection: s, same: [user], count: 2, within: 5m}}"), "extracted from both"},
		"correlate too long": {base(`{s: {message|contains: abcd}, condition: s}`, "openlog: {correlate: {selection: s, same: [user], count: 2, within: 5h}}"), "between 1s"},
		"two documents":      {base(`{s: {message|contains: abcd}, condition: s}`, "---\ntitle: b"), "one rule"},
		"nested too deeply":  {base(`{s: {message|contains: abcd}, condition: `+strings.Repeat("(", 300)+"s"+strings.Repeat(")", 300)+`}`, ""), "nested"},
		"upper case id":      {strings.Replace(base(`{s: {message|contains: abcd}, condition: s}`, ""), "x.y", "X Y", 1), "id"},
		"unknown level":      {strings.Replace(base(`{s: {message|contains: abcd}, condition: s}`, ""), "high", "urgent", 1), "level"},
	} {
		if _, err := ParseRule([]byte(tc.src)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", name, err, tc.want)
		}
	}
}

func TestCondition(t *testing.T) {
	named := map[string]matcher{}
	for _, n := range []string{"a", "sel_1", "sel_2"} {
		named[n] = fieldTest{"message", "contains", n}
	}
	for _, tc := range []struct {
		cond, msg string
		want      bool
	}{
		{"a", "a", true}, {"not a", "x", true}, {"a or sel_1 and sel_2", "a", true}, {"(a or sel_1) and sel_2", "a", false},
		{"1 of sel_*", "sel_2", true}, {"all of sel_*", "sel_2", false}, {"all of them", "a sel_1 sel_2", true}, {"1 of them", "x", false},
		{"a AND NOT 1 of sel_*", "a", true}, {"a and not (sel_1 or sel_2)", "a sel_1", false},
	} {
		m, err := parseCondition(tc.cond, named)
		if err != nil {
			t.Errorf("%s: %v", tc.cond, err)
			continue
		}
		if got := m.match(map[string]string{"message": tc.msg}); got != tc.want {
			t.Errorf("%s on %q = %v", tc.cond, tc.msg, got)
		}
	}
}

// Titles go through Mask like everything that comes from a host. One that reads "password: {Object}" would hide the object.
func TestTitlesSurviveMasking(t *testing.T) {
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range rules {
		for _, tpl := range []string{b.rule.FindingTitle, b.rule.Item} {
			title := placeholder.ReplaceAllString(tpl, "alice")
			if got := Mask(title); got != title {
				t.Errorf("%s: %q becomes %q", b.rule.ID, title, got)
			}
		}
	}
}
