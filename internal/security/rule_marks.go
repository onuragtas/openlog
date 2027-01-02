package security

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Values in a log line (docs/contracts/security.md §4.2): what a person marks in a line becomes a pattern, and what is usual, such as an address, is
// found without marking. Nobody has to write a regular expression for it.

// RuleMark is a part of a line with a name. Start and End count UTF-16 units, as JavaScript and Dart do.
type RuleMark struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	// Kind is set for a part that was recognised: address, user, number, path, value.
	Kind string `json:"kind,omitempty"`
}

var (
	markName = regexp.MustCompile(`^[a-z][a-z_]{0,39}$`)
	// reservedNames are fields that a line has already, or that openlog makes from others.
	reservedNames = []string{"program", "message", "pid", "unit", "command", "source", "src_net", "src_listed", "user_decoy"}

	knownParts = []struct {
		kind, name string
		re         *regexp.Regexp // the last group is the value
	}{
		{"time", "", regexp.MustCompile(`\d{4}[-/]\d\d[-/]\d\d[T ]\d\d:\d\d:\d\d(?:[.,]\d+)?(?:Z|[+-]\d\d:?\d\d)?|\b\d\d:\d\d:\d\d(?:[.,]\d+)?\b`)},
		{"address", "src_ip", regexp.MustCompile(`(?:^|[^0-9A-Za-z.:])((?:\d{1,3}\.){3}\d{1,3})(?:$|[^0-9A-Za-z.]|\.(?:$|\s))`)},
		{"address", "src_ip", regexp.MustCompile(`(?:^|[^0-9A-Za-z:.])((?:[0-9a-fA-F]{1,4}:){2,7}(?::|[0-9a-fA-F]{1,4})(?:[0-9a-fA-F:]*)|::1|[0-9a-fA-F]{1,4}::[0-9a-fA-F:]+)`)},
		{"user", "user", regexp.MustCompile(`(?i)\b(?:user(?:name)?|account|login)(?: name)?\s*[=:]\s*["']?([^\s"',;|()\[\]]+)`)},
		{"user", "user", regexp.MustCompile(`(?i)\bfor (?:invalid user |user )?["']?([\w.@$-]+)["']? from\b`)},
		{"user", "user", regexp.MustCompile(`(?i)\b(?:user|account) ["']([^"']+)["']`)},
		{"user", "user", regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`)},
		{"value", "", regexp.MustCompile(`\b([A-Za-z][A-Za-z_]{1,30})=["']?([^\s"',;|()\[\]]+)`)}, // the key is the name
		{"path", "path", regexp.MustCompile(`(?:^|[\s"'=(])(/[\w.@%+~-]+(?:/[\w.@%+~-]+)*/?)`)},
		{"number", "number", regexp.MustCompile(`(?:^|[\s"'=(|#])(\d+)(?:$|[\s"',;)|])`)},
	}
)

// part is a RuleMark in bytes.
type part struct {
	name, kind string
	from, to   int
}

// findParts are the values of a line that look like something known, in order and without overlap.
func findParts(s string) []part {
	var out []part
	names := map[string]bool{}
	for _, k := range knownParts {
		for at := 0; at <= len(s); {
			m := k.re.FindStringSubmatchIndex(s[at:])
			if m == nil {
				break
			}
			from, to := m[len(m)-2]+at, m[len(m)-1]+at
			next := max(to, at+1)
			name := k.name
			if k.kind == "value" {
				name = strings.ToLower(s[m[2]+at : m[3]+at])
			}
			at = next
			if slices.ContainsFunc(out, func(p part) bool { return from < p.to && p.from < to }) {
				continue
			}
			p := part{kind: k.kind, from: from, to: to}
			if name == "src_ip" && names[name] {
				name = "dst_ip"
			}
			if markName.MatchString(name) && !slices.Contains(reservedNames, name) && !names[name] {
				p.name, names[name] = name, true
			}
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b part) int { return cmp.Compare(a.from, b.from) })
	return out
}

// recognise are the values a person can take out of a line without marking them.
func recognise(s string) []RuleMark {
	out := []RuleMark{}
	for _, p := range findParts(s) {
		if p.name != "" && s[p.from:p.to] != maskText {
			out = append(out, RuleMark{Name: p.name, Kind: p.kind, Start: utf16Offset(s, p.from), End: utf16Offset(s, p.to)})
		}
	}
	return out
}

func utf16Offset(s string, at int) int {
	n := 0
	for _, r := range s[:at] {
		n += max(utf16.RuneLen(r), 1)
	}
	return n
}

// byteOffset is the other way round; ok is false for a place that is not between two characters.
func byteOffset(s string, at int) (int, bool) {
	n := 0
	for i, r := range s {
		if n == at {
			return i, true
		}
		n += max(utf16.RuneLen(r), 1)
	}
	return len(s), n == at
}

// maxGap is how much text between two marks is taken over word by word.
const maxGap = 60

// markPattern makes a pattern that finds the marked values in lines of the same shape: a little of the text around them, in which numbers and
// other known values may differ. It takes as little of the text before as is needed to find the right place.
func markPattern(line string, marks []RuleMark) (string, error) {
	const field = "openlog.extract"
	if len(line) > maxBodyRead {
		return "", coded("mark_range", field, "the line is too long")
	}
	var parts []part
	for _, m := range marks {
		if !markName.MatchString(m.Name) || slices.Contains(reservedNames, m.Name) {
			return "", coded("mark_name", field, "%q cannot be a name: a-z and _, and not one of %s", m.Name, strings.Join(reservedNames, ", "))
		}
		from, a := byteOffset(line, m.Start)
		to, b := byteOffset(line, m.End)
		if !a || !b || from >= to || strings.TrimSpace(line[from:to]) == "" {
			return "", coded("mark_range", field, "the mark %s is not a part of the line", m.Name)
		}
		if slices.ContainsFunc(parts, func(p part) bool { return p.name == m.Name }) {
			return "", coded("mark_twice", field, "two marks are called %s", m.Name)
		}
		parts = append(parts, part{name: m.Name, from: from, to: to})
	}
	if len(parts) == 0 {
		return "", coded("mark_range", field, "nothing is marked")
	}
	slices.SortFunc(parts, func(a, b part) int { return cmp.Compare(a.from, b.from) })
	known := findParts(line)
	var body strings.Builder
	for i, p := range parts {
		if i > 0 {
			if p.from < parts[i-1].to {
				return "", coded("mark_overlap", field, "the marks %s and %s overlap", parts[i-1].name, p.name)
			}
			gap := line[parts[i-1].to:p.from]
			if len(gap) <= maxGap {
				body.WriteString(loose(line, parts[i-1].to, p.from, known))
			} else {
				_, size := utf8.DecodeRuneInString(gap)
				body.WriteString(regexp.QuoteMeta(gap[:size]) + ".*?" + loose(line, wordBefore(line, p.from), p.from, known))
			}
		}
		class, end := valueClass(line, p)
		body.WriteString("(?P<" + p.name + ">" + class + ")" + end)
	}
	for start := parts[0].from; ; {
		pattern := loose(line, start, parts[0].from, known) + body.String()
		if start == 0 {
			pattern = "^" + pattern
		}
		if finds(pattern, line, parts) {
			return pattern, nil
		}
		if start == 0 {
			return "", coded("mark_unclear", field, "no pattern finds exactly the marked part; mark the whole value")
		}
		start = wordBefore(line, start)
	}
}

func finds(pattern, line string, parts []part) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	m := re.FindStringSubmatchIndex(line)
	if m == nil || len(pattern) > maxPatternBytes {
		return false
	}
	// Without any text around it, a pattern would take the first thing of its kind in every line.
	if strings.HasPrefix(pattern, "(?P<") {
		return false
	}
	for _, p := range parts {
		i := re.SubexpIndex(p.name)
		if m[2*i] != p.from || m[2*i+1] != p.to {
			return false
		}
	}
	return true
}

// wordBefore is where the word before a place begins.
func wordBefore(s string, at int) int {
	head := strings.TrimRightFunc(s[:at], func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.LastIndexFunc(head, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) + 1
}

var looseRuns = regexp.MustCompile(`\d+|\s{2,}`)

// loose writes text as a pattern in which numbers, known values and the width of gaps may differ.
func loose(line string, from, to int, known []part) string {
	var b strings.Builder
	plain := func(s string) {
		at := 0
		for _, m := range looseRuns.FindAllStringIndex(s, -1) {
			b.WriteString(regexp.QuoteMeta(s[at:m[0]]))
			if s[m[0]] >= '0' && s[m[0]] <= '9' {
				b.WriteString(`\d+`)
			} else {
				b.WriteString(`\s+`)
			}
			at = m[1]
		}
		b.WriteString(regexp.QuoteMeta(s[at:]))
	}
	for _, p := range known {
		if p.to <= from || p.from >= to || p.kind == "number" || p.kind == "time" {
			continue
		}
		if p.from < from || p.to > to { // cut in the middle
			continue
		}
		plain(line[from:p.from])
		b.WriteString(`\S+`)
		from = p.to
	}
	plain(line[from:to])
	return b.String()
}

var (
	addressValue = regexp.MustCompile(`^(?:(?:\d{1,3}\.){3}\d{1,3}|[0-9a-fA-F]*:[0-9a-fA-F:.]+)$`)
	numberValue  = regexp.MustCompile(`^\d+$`)
)

// valueClass says what a value is made of, and what has to follow when that alone does not end it.
func valueClass(line string, p part) (class, end string) {
	v := line[p.from:p.to]
	next, size := utf8.DecodeRuneInString(line[p.to:])
	follows := ""
	if size > 0 {
		follows = regexp.QuoteMeta(line[p.to : p.to+size])
	}
	switch {
	case addressValue.MatchString(v) && !strings.ContainsRune("0123456789abcdefABCDEF:.", next):
		return `[0-9A-Fa-f.:]+`, ""
	case numberValue.MatchString(v) && !unicode.IsDigit(next):
		return `\d+`, ""
	case size == 0:
		if strings.ContainsFunc(v, unicode.IsSpace) {
			return `.+`, "$"
		}
		return `\S+`, "$"
	case strings.ContainsFunc(v, unicode.IsSpace):
		if strings.ContainsRune(v, next) {
			return `.+?`, follows
		}
		return `[^` + inClass(next) + `]+`, ""
	case unicode.IsSpace(next):
		return `\S+`, ""
	case strings.ContainsRune(v, next) || unicode.IsLetter(next) || unicode.IsDigit(next):
		return `\S+?`, follows
	}
	return `[^\s` + inClass(next) + `]+`, ""
}

func inClass(r rune) string {
	if strings.ContainsRune(`\]^-[`, r) {
		return `\` + string(r)
	}
	return string(r)
}

// shape is a line without what changes in it; lines of one shape say the same about different things.
func shape(program, message string) string {
	return program + "\x00" + loose(message, 0, len(message), findParts(message))
}

// constantText is the longest text of a line that does not change from one event to the next.
func constantText(s string) string {
	best := ""
	try := func(t string) {
		t = strings.TrimFunc(t, func(r rune) bool { return !unicode.IsLetter(r) })
		if len(t) > maxGap {
			if i := strings.LastIndexByte(t[:maxGap], ' '); i > 0 {
				t = t[:i]
			}
		}
		if len(t) > len(best) && len(t) <= maxPatternBytes {
			best = t
		}
	}
	at := 0
	for _, p := range findParts(s) {
		for _, t := range looseRuns.Split(s[at:p.from], -1) {
			try(t)
		}
		at = p.to
	}
	for _, t := range looseRuns.Split(s[at:], -1) {
		try(t)
	}
	return best
}

// FormFromLine is a rule about lines like this one: its program, the text that stays, and the values openlog recognises.
func FormFromLine(program, message string) *RuleForm {
	message = Mask(Clean(message, maxBodyRead))
	text := constantText(message)
	f := &RuleForm{Title: oneLine(strings.TrimPrefix(program+": ", ": ")+text, 200), Severity: SeverityMedium, Source: SourceLog, Service: program, References: []string{}, Tags: []string{},
		FalsePositives: []string{}, Other: map[string]string{}, Conditions: []RuleGroup{}, Tests: []ruleTest{{Expect: "match", sample: sample{Program: program, Message: message}}}}
	if text != "" && !strings.ContainsAny(text, "*?") {
		f.Conditions = append(f.Conditions, RuleGroup{Kind: GroupAll, Sets: []RuleSet{{Rows: []RuleRow{{Field: "message", Comparison: "contains", Values: []string{text}}}}}})
	}
	var marks []RuleMark
	for _, m := range recognise(message) {
		if m.Name == "src_ip" || m.Name == "user" {
			marks = append(marks, m)
			f.Item = strings.TrimSpace(f.Item + " {" + m.Name + "}")
		}
	}
	f.FindingTitle = f.Title
	if len(marks) > 0 {
		if _, err := markPattern(message, marks); err == nil {
			f.Extract = []RuleExtract{{Line: message, Marks: marks}}
			f.FindingTitle = oneLine(f.Title, 300) + ": " + strings.ReplaceAll(f.Item, "} {", "}, {")
		} else {
			f.Item = ""
		}
	}
	f.fillPatterns()
	return f
}
