package security

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Rules are Sigma rules over the operating system's log: a subset of the language (docs/contracts/security.md §4) and one extra block,
// `openlog`, for what Sigma has no word for. What is not supported is refused when the rule is saved, never ignored: a rule that
// quietly means something else than its author thinks is worse than none.

// Limits of a rule.
const (
	MaxRuleBytes      = 64 << 10
	MaxRulesPerOrg    = 100
	maxPatterns       = 200
	maxPatternBytes   = 1024
	minKeywordBytes   = 4
	maxCorrelateCount = 100
	maxCorrelateSpan  = time.Hour
)

// Rule is a compiled rule.
type Rule struct {
	ID             string
	Title          string
	Description    string
	Severity       string
	References     []string
	FalsePositives []string
	Tags           []string
	Remediation    string
	FindingTitle   string // template
	Item           string // template
	Learn          *Learn
	Expected       *ExpectedRule
	Correlate      *Correlate
	Builtin        bool
	// Category is set for a rule over the events of the security sensor instead of the log (sensor_rules.go).
	Category string

	programs []string // lower case; nil = any
	extract  []*regexp.Regexp
	match    matcher
	keywords []string
	tests    []ruleTest
}

// Learn makes a rule report only values it has not seen on that host before.
type Learn struct {
	Value string // template
	Days  int
}

// ExpectedRule says that entries of security_expected apply to a rule (expected.go), and that it has a strict mode. Built-in rules only.
type ExpectedRule struct {
	Kind         string // ExpectSSH or ExpectSudo
	FindingTitle string // template in strict mode, where "new" would be wrong
}

// Correlate makes a rule report only when enough other events came before.
type Correlate struct {
	Same   []string // fields with equal values
	Count  int
	Within time.Duration

	extract  []*regexp.Regexp
	match    matcher
	keywords []string
}

type ruleYAML struct {
	Title          string               `yaml:"title"`
	ID             string               `yaml:"id"`
	Status         string               `yaml:"status"`
	Description    string               `yaml:"description"`
	References     []string             `yaml:"references"`
	Author         string               `yaml:"author"`
	Date           string               `yaml:"date"`
	Modified       string               `yaml:"modified"`
	License        string               `yaml:"license"`
	Tags           []string             `yaml:"tags"`
	Level          string               `yaml:"level"`
	FalsePositives []string             `yaml:"falsepositives"`
	LogSource      logSourceYAML        `yaml:"logsource"`
	Detection      map[string]yaml.Node `yaml:"detection"`
	Openlog        openlogYAML          `yaml:"openlog"`
}

type logSourceYAML struct {
	Product    string `yaml:"product"`
	Service    string `yaml:"service"`
	Category   string `yaml:"category"`
	Definition string `yaml:"definition"`
}

type openlogYAML struct {
	Finding     string   `yaml:"finding"`
	Item        string   `yaml:"item"`
	Remediation string   `yaml:"remediation"`
	Extract     []string `yaml:"extract"`
	Learn       *struct {
		Value string `yaml:"value"`
		Days  int    `yaml:"days"`
	} `yaml:"learn"`
	Expected *struct {
		Kind    string `yaml:"kind"`
		Finding string `yaml:"finding"`
	} `yaml:"expected"`
	Correlate *struct {
		Selection string   `yaml:"selection"`
		Extract   []string `yaml:"extract"`
		Same      []string `yaml:"same"`
		Count     int      `yaml:"count"`
		Within    string   `yaml:"within"`
	} `yaml:"correlate"`
	Tests []ruleTest `yaml:"tests"`
}

// ruleTest is a sample log a rule carries with it. A rule whose samples come out differently is refused.
type ruleTest struct {
	OS     string `yaml:"os,omitempty" json:"os,omitempty"`
	Expect string `yaml:"expect" json:"expect"` // match or clean
	sample `yaml:",inline"`
	// Before are earlier events, for correlate. Known are values already learned, for learn.
	Before []sample `yaml:"before,omitempty" json:"before,omitempty"`
	Known  []string `yaml:"known,omitempty" json:"known,omitempty"`
	// Event are the fields of a sensor event, for a rule with a category.
	Event map[string]string `yaml:"event,omitempty" json:"event,omitempty"`
	// Listed is the kind of public list src_ip is on.
	Listed string `yaml:"listed,omitempty" json:"listed,omitempty"`
	// Decoys are the SSH accounts that exist for an intruder only.
	Decoys []string `yaml:"decoys,omitempty" json:"decoys,omitempty"`
}

// sample is either a line of a syslog file or a journald record.
type sample struct {
	Path    string `yaml:"path,omitempty" json:"path,omitempty"`
	Line    string `yaml:"line,omitempty" json:"line,omitempty"`
	Program string `yaml:"program,omitempty" json:"program,omitempty"`
	Command string `yaml:"command,omitempty" json:"command,omitempty"`
	PID     string `yaml:"pid,omitempty" json:"pid,omitempty"`
	Message string `yaml:"message,omitempty" json:"message,omitempty"`
	Repeat  int    `yaml:"repeat,omitempty" json:"repeat,omitempty"`
}

var levels = map[string]string{"critical": SeverityCritical, "high": SeverityHigh, "medium": SeverityMedium, "low": SeverityLow, "informational": SeverityInfo, "info": SeverityInfo}

// services maps a Sigma service to the programs that write its log. auth and syslog are every program.
var services = map[string][]string{
	"sshd": {"sshd", "sshd-session", "sshd-auth"}, "sudo": {"sudo"}, "su": {"su"}, "cron": {"cron", "crond", "anacron"},
	"auditd": {"audit", "auditd"}, "journald": {"systemd-journald"}, "auth": nil, "syslog": nil,
}

var (
	ruleIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,99}$`)
	placeholder   = regexp.MustCompile(`\{([A-Za-z_.]+)\}`)
)

// builtinPrefix is reserved for the rules that come with openlog.
const builtinPrefix = "openlog."

// ParseRule compiles a rule and checks its own samples. Errors are ValidationErrors that name what is wrong.
func ParseRule(src []byte) (*Rule, error) {
	r, _, err := compileRule(src)
	if err != nil {
		return nil, err
	}
	return r, r.runTests()
}

// compileRule is ParseRule without the samples, for the preview, which shows how they come out. It also returns what the rule was made of.
func compileRule(src []byte) (*Rule, *ruleYAML, error) {
	var y ruleYAML
	r, err := compileInto(src, &y)
	return r, &y, err
}

func compileInto(src []byte, y *ruleYAML) (*Rule, error) {
	if len(src) > MaxRuleBytes {
		return nil, invalid("rule", "at most %d bytes", MaxRuleBytes)
	}
	dec := yaml.NewDecoder(bytes.NewReader(src))
	dec.KnownFields(true)
	if err := dec.Decode(y); err != nil {
		return nil, coded("yaml", "rule", "%s", Clean(err.Error(), 500))
	}
	if err := dec.Decode(&yaml.Node{}); err == nil {
		return nil, coded("yaml", "rule", "one rule per document")
	}
	r := &Rule{ID: y.ID, Title: oneLine(y.Title, 200), Description: Clean(y.Description, 4000), References: y.References,
		FalsePositives: y.FalsePositives, Tags: y.Tags, Remediation: Clean(y.Openlog.Remediation, 4000), FindingTitle: y.Openlog.Finding,
		Item: y.Openlog.Item, tests: y.Openlog.Tests}
	if !ruleIDPattern.MatchString(r.ID) {
		return nil, coded("id", "id", "must match %s", ruleIDPattern)
	}
	if r.Title == "" {
		return nil, coded("title", "title", "is required")
	}
	if r.Severity = levels[strings.ToLower(y.Level)]; r.Severity == "" {
		return nil, coded("level", "level", "must be critical, high, medium, low or informational")
	}
	// Only built-in rules are not about a host: on openlog's own sign-in (signin.go), on its installation (installation.go), on DMARC reports (dmarc.go), on what a scan saw (scan_facts.go), on
	// what the internet sees (exposure.go) and on images (images.go).
	if p := y.LogSource.Product; p != "" && p != "linux" && !(p == "openlog" && slices.Contains([]string{CategorySignIn, CategoryDMARC, CategoryInstallation, CategoryOrigin, CategoryScanChange, CategoryExposure, CategoryImage}, y.LogSource.Category)) {
		return nil, invalid("logsource.product", "only linux is supported")
	}
	if r.Category = y.LogSource.Category; r.Category != "" {
		if err := r.checkCategory(y); err != nil {
			return nil, err
		}
	}
	if svc := y.LogSource.Service; svc != "" {
		programs, ok := services[svc]
		if !ok {
			programs = []string{strings.ToLower(svc)}
		}
		r.programs = programs
	}
	c := &compiler{}
	var err error
	if r.extract, err = c.regexps("openlog.extract", y.Openlog.Extract); err != nil {
		return nil, err
	}
	correlated := ""
	if y.Openlog.Correlate != nil {
		correlated = y.Openlog.Correlate.Selection
	}
	if err := c.selections(y.Detection); err != nil {
		return nil, err
	}
	cond, ok := y.Detection["condition"]
	if !ok || cond.Kind != yaml.ScalarNode {
		return nil, invalid("detection.condition", "is required and must be one expression")
	}
	if r.match, err = parseCondition(cond.Value, c.named); err != nil {
		return nil, invalid("detection.condition", "%v", err)
	}
	if r.Category == "" { // sensor events are few and are all read
		if r.keywords, err = usableKeywords("detection", r.match); err != nil {
			return nil, err
		}
	}
	if err := r.compileExtras(&y.Openlog, c, correlated); err != nil {
		return nil, err
	}
	if r.FindingTitle == "" {
		r.FindingTitle = r.Title
	}
	for name, tpl := range map[string]string{"openlog.finding": r.FindingTitle, "openlog.item": r.Item} {
		if err := r.checkTemplate(name, tpl); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Rule) compileExtras(y *openlogYAML, c *compiler, correlated string) error {
	if l := y.Learn; l != nil {
		if l.Days == 0 {
			l.Days = 7
		}
		if l.Days < 1 || l.Days > 30 {
			return coded("learn_days", "openlog.learn.days", "must be between 1 and 30")
		}
		if l.Value == "" {
			return coded("learn_value", "openlog.learn.value", "is required")
		}
		if err := r.checkTemplate("openlog.learn.value", l.Value); err != nil {
			return err
		}
		r.Learn = &Learn{Value: l.Value, Days: l.Days}
	}
	if x := y.Expected; x != nil {
		if r.Learn == nil || (x.Kind != ExpectSSH && x.Kind != ExpectSudo) {
			return invalid("openlog.expected.kind", "must be %s or %s, on a rule that learns", ExpectSSH, ExpectSudo)
		}
		if err := r.checkTemplate("openlog.expected.finding", x.Finding); err != nil {
			return err
		}
		r.Expected = &ExpectedRule{Kind: x.Kind, FindingTitle: orDefault(x.Finding, r.Title)}
	}
	if y.Correlate == nil {
		return nil
	}
	in := y.Correlate
	out := &Correlate{Same: in.Same, Count: in.Count}
	var err error
	if out.Within, err = time.ParseDuration(in.Within); err != nil || out.Within < time.Second || out.Within > maxCorrelateSpan {
		return coded("repeat_within", "openlog.correlate.within", "must be a duration between 1s and %s", maxCorrelateSpan)
	}
	if out.Count < 1 || out.Count > maxCorrelateCount {
		return coded("repeat_count", "openlog.correlate.count", "must be between 1 and %d", maxCorrelateCount)
	}
	if out.match = c.named[correlated]; out.match == nil {
		return invalid("openlog.correlate.selection", "must name a selection of detection")
	}
	if out.extract, err = c.regexps("openlog.correlate.extract", in.Extract); err != nil {
		return err
	}
	if len(out.Same) == 0 || len(out.Same) > 5 {
		return coded("repeat_same", "openlog.correlate.same", "between 1 and 5 fields")
	}
	for _, f := range out.Same {
		if !captures(r.extract, f) || !captures(out.extract, f) {
			return coded("repeat_field", "openlog.correlate.same", "%s must be extracted from both events", f)
		}
	}
	if out.keywords, err = usableKeywords("openlog.correlate.selection", out.match); err != nil {
		return err
	}
	r.Correlate = out
	return nil
}

// checkTemplate refuses a placeholder nothing fills, and those that change from one event to the next in the identity.
func (r *Rule) checkTemplate(name, tpl string) error {
	if len(tpl) > 500 {
		return invalid(name, "at most 500 bytes")
	}
	for _, m := range placeholder.FindAllStringSubmatch(tpl, -1) {
		f := m[1]
		if r.Category != "" {
			if err := checkSensorField(name, r.Category, f); err != nil {
				return err
			}
			continue
		}
		if strings.ToLower(f) != f {
			continue // text: the fields of a log line are in lower case
		}
		switch f {
		case "program", "unit", "host.name", "command", "file.path":
			continue
		case "pid", "message":
			return coded("placeholder_changes", name, "{%s} differs from one event to the next; every event would be a new finding", f)
		case "src_net", "src_listed":
			f = "src_ip"
		}
		if !captures(r.extract, f) {
			return coded("placeholder_unknown", name, "{%s} is not extracted by openlog.extract", m[1])
		}
	}
	return nil
}

func captures(res []*regexp.Regexp, name string) bool {
	return slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.SubexpIndex(name) > 0 })
}

// Match reports whether the event matches, and the fields extracted from it.
func (r *Rule) Match(e *Event) (map[string]string, bool) {
	if r.Category != e.Category {
		return nil, false
	}
	if r.programs != nil && !slices.Contains(r.programs, strings.ToLower(e.Program)) {
		return nil, false
	}
	return matchWith(r.match, r.extract, e)
}

// precedes reports whether the event is one that Correlate counts.
func (r *Rule) precedes(e *Event) (map[string]string, bool) {
	if r.programs != nil && !slices.Contains(r.programs, strings.ToLower(e.Program)) {
		return nil, false
	}
	return matchWith(r.Correlate.match, r.Correlate.extract, e)
}

// matchWith extracts first, so that detection can test the extracted fields. With patterns given, one of them has to match.
func matchWith(m matcher, extract []*regexp.Regexp, e *Event) (map[string]string, bool) {
	fields, found := extractFields(extract, e)
	if !found {
		return nil, false
	}
	return fields, m.match(fields)
}

// extractFields are the fields a detection tests. found is false when none of the patterns matched the message.
func extractFields(extract []*regexp.Regexp, e *Event) (fields map[string]string, found bool) {
	fields = make(map[string]string, len(e.Fields)+4)
	for k, v := range e.Fields {
		fields[k] = v
	}
	found = len(extract) == 0
	for _, re := range extract {
		sub := re.FindStringSubmatch(e.Message)
		if sub == nil {
			continue
		}
		found = true
		for i, name := range re.SubexpNames() {
			if name != "" {
				fields[name] = sub[i]
			}
		}
		break
	}
	if ip := fields["src_ip"]; ip != "" {
		fields["src_net"] = sourceNetwork(ip)
		if e.listed != nil {
			fields["src_listed"] = e.listed(ip)
		}
	}
	if user := fields["user"]; user != "" {
		fields["user_decoy"] = yes(slices.Contains(e.decoys, user))
	}
	return fields, found
}

func fill(tpl string, fields map[string]string) string {
	return placeholder.ReplaceAllStringFunc(tpl, func(p string) string {
		name := p[1 : len(p)-1]
		if v, ok := fields[name]; ok || strings.ToLower(name) == name {
			return v
		}
		return p
	})
}

// ---- detection ----

// matcher is a node of the condition.
type matcher interface {
	match(fields map[string]string) bool
	// keywords is a set of texts of which every matching message contains at least one, or nil when there is none. ClickHouse filters
	// by them, so that only candidate lines are read into this process.
	keywords() []string
}

type (
	allOf []matcher
	anyOf []matcher
	notOf struct{ m matcher }
	// fieldTest compares one field with one value, ignoring case like Sigma does.
	fieldTest struct{ field, op, value string }
	regexTest struct {
		field string
		re    *regexp.Regexp
	}
)

// rowTest is one line of a selection: a field, and the values it is compared with. It tests what m says and remembers how it was written, which a
// form shows (rule_form.go) and the preview explains (rule_preview.go).
type rowTest struct {
	field, op string
	all       bool
	values    []string
	m         matcher
}

func (m rowTest) match(f map[string]string) bool { return m.m.match(f) }
func (m rowTest) keywords() []string             { return m.m.keywords() }

func (m allOf) match(f map[string]string) bool {
	for _, x := range m {
		if !x.match(f) {
			return false
		}
	}
	return true
}

func (m allOf) keywords() []string {
	var best []string
	for _, x := range m {
		if k := x.keywords(); k != nil && (best == nil || shortest(k) > shortest(best) || shortest(k) == shortest(best) && len(k) < len(best)) {
			best = k
		}
	}
	return best
}

func (m anyOf) match(f map[string]string) bool {
	return slices.ContainsFunc(m, func(x matcher) bool { return x.match(f) })
}

func (m anyOf) keywords() []string {
	var out []string
	for _, x := range m {
		k := x.keywords()
		if k == nil {
			return nil
		}
		out = append(out, k...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (m notOf) match(f map[string]string) bool { return !m.m.match(f) }
func (notOf) keywords() []string               { return nil }

func (m fieldTest) match(f map[string]string) bool {
	v, ok := f[m.field]
	if !ok {
		return false
	}
	v = strings.ToLower(v)
	switch m.op {
	case "contains":
		return strings.Contains(v, m.value)
	case "startswith":
		return strings.HasPrefix(v, m.value)
	case "endswith":
		return strings.HasSuffix(v, m.value)
	}
	return v == m.value
}

func (m fieldTest) keywords() []string {
	if m.field != "message" {
		return nil
	}
	// The longest ASCII run: case folding beyond ASCII differs between here and ClickHouse.
	best := ""
	for _, run := range strings.FieldsFunc(m.value, func(r rune) bool { return r > unicode.MaxASCII }) {
		if len(run) > len(best) {
			best = run
		}
	}
	if len(best) < minKeywordBytes {
		return nil
	}
	return []string{best}
}

func (m regexTest) match(f map[string]string) bool {
	v, ok := f[m.field]
	return ok && m.re.MatchString(v)
}
func (regexTest) keywords() []string { return nil }

func shortest(k []string) int {
	n := len(k[0])
	for _, s := range k {
		n = min(n, len(s))
	}
	return n
}

// testsField reports whether a detection looks at a field.
func testsField(m matcher, field string) bool {
	has := func(x matcher) bool { return testsField(x, field) }
	switch x := m.(type) {
	case allOf:
		return slices.ContainsFunc(x, has)
	case anyOf:
		return slices.ContainsFunc(x, has)
	case notOf:
		return has(x.m)
	case rowTest:
		return x.field == field
	case fieldTest:
		return x.field == field
	case regexTest:
		return x.field == field
	}
	return false
}

func usableKeywords(field string, m matcher) ([]string, error) {
	k := m.keywords()
	if len(k) == 0 {
		return nil, coded("needs_text", field, "every way to match needs a text of at least %d characters that the message contains (message with contains, startswith, endswith or an exact value); otherwise every log line would have to be read", minKeywordBytes)
	}
	return k, nil
}

// compiler turns the YAML of a detection into matchers.
type compiler struct {
	named    map[string]matcher
	patterns int
}

func (c *compiler) count(field, v string) error {
	if c.patterns++; c.patterns > maxPatterns {
		return coded("too_many_values", field, "at most %d values in one rule", maxPatterns)
	}
	if v == "" || len(v) > maxPatternBytes {
		return coded("value", field, "values must be 1-%d bytes", maxPatternBytes)
	}
	return nil
}

func (c *compiler) regexps(field string, in []string) ([]*regexp.Regexp, error) {
	var out []*regexp.Regexp
	for _, src := range in {
		if err := c.count(field, src); err != nil {
			return nil, err
		}
		re, err := regexp.Compile(src)
		if err != nil {
			return nil, coded("pattern", field, "%v", err)
		}
		out = append(out, re)
	}
	return out, nil
}

func (c *compiler) selections(det map[string]yaml.Node) error {
	c.named = map[string]matcher{}
	for _, name := range sortedKeys(det) {
		switch name {
		case "condition":
			continue
		case "timeframe":
			return invalid("detection.timeframe", "is not supported; use openlog.correlate")
		}
		node := det[name]
		m, err := c.selection("detection."+name, &node)
		if err != nil {
			return err
		}
		c.named[name] = m
	}
	return nil
}

func (c *compiler) selection(field string, n *yaml.Node) (matcher, error) {
	switch n.Kind {
	case yaml.MappingNode:
		var out allOf
		for i := 0; i+1 < len(n.Content); i += 2 {
			m, err := c.field(field, n.Content[i].Value, n.Content[i+1])
			if err != nil {
				return nil, err
			}
			out = append(out, m)
		}
		if len(out) > 0 {
			return out, nil
		}
	case yaml.SequenceNode:
		var out anyOf
		for _, item := range n.Content {
			var (
				m   matcher
				err error
			)
			if item.Kind == yaml.ScalarNode { // keywords
				if m, err = c.value(field, "message", "contains", item); err == nil {
					m = rowTest{field: "message", op: "contains", values: []string{item.Value}, m: m}
				}
			} else {
				m, err = c.selection(field, item)
			}
			if err != nil {
				return nil, err
			}
			out = append(out, m)
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return nil, invalid(field, "must be a map of fields, or a list")
}

func (c *compiler) field(path, key string, n *yaml.Node) (matcher, error) {
	parts := strings.Split(key, "|")
	name, op, all := parts[0], "", false
	path += "." + key
	if name == "" {
		return nil, coded("field", path, "needs a field name")
	}
	for _, mod := range parts[1:] {
		switch {
		case mod == "all":
			all = true
		case op == "" && slices.Contains([]string{"contains", "startswith", "endswith", "re"}, mod):
			op = mod
		case op == "re" && mod == "i":
			op = "re|i"
		default:
			return nil, invalid(path, "modifier %q is not supported (contains, startswith, endswith, re, re|i, all)", mod)
		}
	}
	values := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		values = n.Content
	}
	if len(values) == 0 {
		return nil, coded("value", path, "needs a value")
	}
	row := rowTest{field: name, op: op, all: all && len(values) > 1}
	ms := make([]matcher, 0, len(values))
	for _, v := range values {
		row.values = append(row.values, v.Value)
		m, err := c.value(path, name, op, v)
		if err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	switch {
	case len(ms) == 1:
		row.m = ms[0]
	case all:
		row.m = allOf(ms)
	default:
		row.m = anyOf(ms)
	}
	return row, nil
}

func (c *compiler) value(path, field, op string, n *yaml.Node) (matcher, error) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return nil, invalid(path, "values must be text or numbers")
	}
	if err := c.count(path, n.Value); err != nil {
		return nil, err
	}
	if strings.HasPrefix(op, "re") {
		src := n.Value
		if op == "re|i" {
			src = "(?i)" + src
		}
		re, err := regexp.Compile(src)
		if err != nil {
			return nil, coded("pattern", path, "%v", err)
		}
		return regexTest{field, re}, nil
	}
	if strings.ContainsAny(n.Value, "*?") {
		return nil, coded("wildcard", path, "the wildcards * and ? are not supported; use contains, startswith, endswith or re")
	}
	return fieldTest{field, op, strings.ToLower(n.Value)}, nil
}

// ---- condition ----

type conditionParser struct {
	tokens []string
	named  map[string]matcher
	depth  int
}

var conditionToken = regexp.MustCompile(`\(|\)|[^\s()]+`)

// parseCondition parses and, or, not, parentheses and "1 of x*", "all of x*", "1 of them", "all of them".
func parseCondition(src string, named map[string]matcher) (matcher, error) {
	if len(src) > 2000 {
		return nil, fmt.Errorf("is too long")
	}
	p := &conditionParser{tokens: conditionToken.FindAllString(src, -1), named: named}
	m, err := p.or()
	if err != nil {
		return nil, err
	}
	if len(p.tokens) > 0 {
		return nil, fmt.Errorf("unexpected %q", p.tokens[0])
	}
	return m, nil
}

func (p *conditionParser) next(want string) bool {
	if len(p.tokens) > 0 && strings.EqualFold(p.tokens[0], want) {
		p.tokens = p.tokens[1:]
		return true
	}
	return false
}

func (p *conditionParser) or() (matcher, error) {
	var out anyOf
	for {
		m, err := p.and()
		if err != nil {
			return nil, err
		}
		out = append(out, m)
		if !p.next("or") {
			break
		}
	}
	if len(out) == 1 {
		return out[0], nil
	}
	return out, nil
}

func (p *conditionParser) and() (matcher, error) {
	var out allOf
	for {
		m, err := p.unary()
		if err != nil {
			return nil, err
		}
		out = append(out, m)
		if !p.next("and") {
			break
		}
	}
	if len(out) == 1 {
		return out[0], nil
	}
	return out, nil
}

func (p *conditionParser) unary() (matcher, error) {
	if p.depth++; p.depth > 100 {
		return nil, fmt.Errorf("is nested too deeply")
	}
	defer func() { p.depth-- }()
	if p.next("not") {
		m, err := p.unary()
		return notOf{m}, err
	}
	if p.next("(") {
		m, err := p.or()
		if err == nil && !p.next(")") {
			err = fmt.Errorf("a parenthesis is not closed")
		}
		return m, err
	}
	if len(p.tokens) == 0 {
		return nil, fmt.Errorf("ends too early")
	}
	name := p.tokens[0]
	p.tokens = p.tokens[1:]
	if (name == "1" || strings.EqualFold(name, "any") || strings.EqualFold(name, "all")) && p.next("of") {
		if len(p.tokens) == 0 {
			return nil, fmt.Errorf("ends too early")
		}
		pattern := p.tokens[0]
		p.tokens = p.tokens[1:]
		var ms []matcher
		for _, n := range sortedKeys(p.named) {
			prefix, wild := strings.CutSuffix(pattern, "*")
			if strings.EqualFold(pattern, "them") || n == pattern || wild && strings.HasPrefix(n, prefix) {
				ms = append(ms, p.named[n])
			}
		}
		if len(ms) == 0 {
			return nil, fmt.Errorf("no selection matches %q", pattern)
		}
		if strings.EqualFold(name, "all") {
			return allOf(ms), nil
		}
		return anyOf(ms), nil
	}
	m, ok := p.named[name]
	if !ok {
		return nil, fmt.Errorf("unknown selection %q", name)
	}
	return m, nil
}

// ---- a rule's own samples ----

func (s sample) event(at time.Time) Event {
	r := LogRecord{At: at, HostID: "sample", HostName: "sample"}
	if s.Line != "" {
		r.Body = s.Line
		r.Attributes = map[string]string{attrLogSource: "file", attrLogPath: orDefault(s.Path, "/var/log/auth.log")}
	} else {
		r.Body = s.Message
		r.Attributes = map[string]string{attrLogSource: "journald", attrIdentifier: s.Program, attrCommand: orDefault(s.Command, s.Program), attrPID: s.PID}
	}
	return ParseEvent(r)
}

// RunTests checks the samples a rule carries.
func (r *Rule) runTests() error {
	for i, t := range r.tests {
		if t.Expect != "match" && t.Expect != "clean" {
			return invalid("openlog.tests", "sample %d: expect must be match or clean", i+1)
		}
		if got := r.testSample(t); got != (t.Expect == "match") {
			return coded("tests", "openlog.tests", "sample %d is expected to be %q and is not", i+1, t.Expect)
		}
	}
	return nil
}

// sampleTime is when the samples happen.
var sampleTime = time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)

func (r *Rule) sampleEvent(t ruleTest) Event {
	if r.Category != "" {
		return sensorSample(r.Category, t.Event, sampleTime)
	}
	e := t.event(sampleTime)
	e.listed, e.decoys = func(string) string { return t.Listed }, t.Decoys
	return e
}

func (r *Rule) testSample(t ruleTest) bool {
	now, e := sampleTime, r.sampleEvent(t)
	fields, ok := r.Match(&e)
	if !ok {
		return false
	}
	if r.Correlate != nil {
		var before []Event
		for i, s := range t.Before {
			for j := range max(1, s.Repeat) {
				before = append(before, s.event(now.Add(-time.Duration(len(t.Before)-i)*time.Second+time.Duration(j)*time.Millisecond)))
			}
		}
		if r.countBefore(&e, fields, before) < r.Correlate.Count {
			return false
		}
	}
	return r.Learn == nil || !slices.Contains(t.Known, fill(r.Learn.Value, fields))
}

// repeated is how rsyslog and sshd write the same message several times.
var repeated = regexp.MustCompile(`(?s)^message repeated (\d+) times: \[ ?(.*?)\]?$`)

// countBefore counts the events that precede e. The same event can be in the journal and in a file; the two are counted apart and the
// larger number is taken, so that a host collecting both does not look twice as bad.
func (r *Rule) countBefore(e *Event, fields map[string]string, before []Event) int {
	bySource := map[string]int{}
	most := 0
	seen := map[[16]byte]bool{}
	for i := range before {
		b := before[i]
		if b.At.After(e.At) || b.At.Before(e.At.Add(-r.Correlate.Within)) || b.HostID != e.HostID {
			continue
		}
		// A file has the second an event happened in, not more: several equal lines are several events.
		if b.Fields["source"] == "journald" {
			if seen[b.key] {
				continue
			}
			seen[b.key] = true
		}
		n := 1
		if m := repeated.FindStringSubmatch(b.Message); m != nil {
			_, _ = fmt.Sscanf(m[1], "%d", &n)
			n = min(max(n, 1), maxCorrelateCount)
			b.Message = m[2]
			b.Fields = cloneWith(b.Fields, "message", m[2])
		}
		got, ok := r.precedes(&b)
		if !ok || slices.ContainsFunc(r.Correlate.Same, func(f string) bool { return got[f] != fields[f] }) {
			continue
		}
		src := b.Fields["source"]
		bySource[src] += n
		most = max(most, bySource[src])
	}
	return most
}

func cloneWith(m map[string]string, k, v string) map[string]string {
	out := make(map[string]string, len(m))
	for a, b := range m {
		out[a] = b
	}
	out[k] = v
	return out
}
