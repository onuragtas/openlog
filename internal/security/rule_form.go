package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// A rule as a form (docs/contracts/security.md §4.2, D-197). The YAML stays what is stored and what the engine reads; the form is another way to
// write it, and both consoles get it from here. What a form cannot say is refused with the reason, so that nothing of a rule is lost on the way.

// SourceLog is the source of a rule over the system log. Every other source is a category of sensor_rules.go.
const SourceLog = "log"

// Kinds of a group of conditions. A rule matches when every group does.
const (
	GroupAll    = "all"    // every row of the one set
	GroupAny    = "any"    // one of the sets
	GroupExcept = "except" // none of the sets
)

// RuleForm is a rule as a form shows it.
type RuleForm struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	// Source is log or a category of the sensor; Service names the program of a log ("" = any).
	Source     string        `json:"source"`
	Service    string        `json:"service"`
	Conditions []RuleGroup   `json:"conditions"`
	Extract    []RuleExtract `json:"extract"`
	// FindingTitle and Item are templates with {field}. Item says what makes two events the same finding.
	FindingTitle   string      `json:"finding_title"`
	Item           string      `json:"item"`
	Remediation    string      `json:"remediation"`
	Learn          *RuleLearn  `json:"learn"`
	Repeat         *RuleRepeat `json:"repeat"`
	References     []string    `json:"references"`
	Tags           []string    `json:"tags"`
	FalsePositives []string    `json:"false_positives"`
	Tests          []ruleTest  `json:"tests"`
	// Other are keys a form has no place for and keeps: status, author, date, modified, license, definition.
	Other map[string]string `json:"other"`
}

// RuleGroup is a group of conditions.
type RuleGroup struct {
	Kind string    `json:"kind"`
	Sets []RuleSet `json:"sets"`
}

// RuleSet holds rows that have to be true together.
type RuleSet struct {
	Rows []RuleRow `json:"rows"`
}

// RuleRow compares a field with values, one of which has to fit. Not turns it round.
type RuleRow struct {
	Field      string   `json:"field"`
	Comparison string   `json:"comparison"`
	Values     []string `json:"values"`
	Not        bool     `json:"not"`
}

// RuleExtract takes values out of a line. A request may send a line with marks instead of the pattern, which is then made from them (rule_marks.go).
type RuleExtract struct {
	Pattern string     `json:"pattern"`
	Names   []string   `json:"names"`
	Line    string     `json:"line,omitempty"`
	Marks   []RuleMark `json:"marks,omitempty"`
}

// RuleLearn is Learn.
type RuleLearn struct {
	Value string `json:"value"`
	Days  int    `json:"days"`
}

// RuleRepeat is Correlate: Count events come before the one that is reported.
type RuleRepeat struct {
	Count         int      `json:"count"`
	WithinSeconds int      `json:"within_seconds"`
	Same          []string `json:"same"`
	// SameEvents: the events before are like the reported one. Otherwise Sets and Extract say what they are.
	SameEvents bool          `json:"same_events"`
	Sets       []RuleSet     `json:"sets"`
	Extract    []RuleExtract `json:"extract"`
}

// RulePlace is a row of a form.
type RulePlace struct {
	Group int `json:"group"`
	Set   int `json:"set"`
	Row   int `json:"row"`
}

// RuleProblem says what keeps a rule from working, and where.
type RuleProblem struct {
	Code string `json:"code"`
	// Field is the key of the YAML.
	Field   string     `json:"field"`
	Message string     `json:"message"`
	Place   *RulePlace `json:"place"`
}

// comparisons are the modifiers of Sigma by the name a form uses.
var comparisons = map[string]string{"equals": "", "contains": "contains", "starts_with": "startswith", "ends_with": "endswith", "regex": "re", "regex_ignore_case": "re|i"}

func comparisonOf(op string) string {
	for name, o := range comparisons {
		if o == op {
			return name
		}
	}
	return ""
}

var otherKeys = []string{"status", "author", "date", "modified", "license", "definition"}

// notInForm is why a rule cannot be shown as a form.
type notInForm struct{ code string }

func (e notInForm) Error() string { return "the form cannot show this rule: " + e.code }

// Reasons of notInForm.
const (
	formBroken   = "broken"   // the rule does not compile
	formNested   = "nested"   // conditions inside conditions
	formExpected = "expected" // expected entries, built-in rules only
	formBuiltin  = "builtin_source"
	formOther    = "other"
)

// FormOf turns YAML into a form. reason is "" or why that is not possible; the YAML is then the only way to change the rule. forCopy leaves out
// what only a built-in rule may have, and the id.
func FormOf(src string, forCopy bool) (form *RuleForm, reason string) {
	f, err := formOf(src, forCopy)
	var no notInForm
	switch {
	case errors.As(err, &no):
		return nil, no.code
	case err != nil:
		return nil, formBroken
	}
	// The proof that nothing is lost: the form, written and read again, is the same form.
	check := *f
	if forCopy {
		check.ID = "copy"
	}
	out, _ := check.YAML()
	again, err := formOf(out, false)
	if err != nil || !sameJSON(&check, again) {
		return nil, formOther
	}
	return f, ""
}

func sameJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func formOf(src string, forCopy bool) (*RuleForm, error) {
	r, y, err := compileRule([]byte(src))
	if err != nil {
		return nil, err
	}
	if slices.Contains(builtinCategories, r.Category) {
		return nil, notInForm{formBuiltin}
	}
	if y.Openlog.Expected != nil && !forCopy {
		return nil, notInForm{formExpected}
	}
	f := &RuleForm{ID: y.ID, Title: y.Title, Description: y.Description, Severity: r.Severity, Source: orDefault(r.Category, SourceLog), Service: y.LogSource.Service,
		Extract: extractsOf(y.Openlog.Extract), FindingTitle: y.Openlog.Finding, Item: y.Openlog.Item, Remediation: y.Openlog.Remediation,
		References: filled(y.References), Tags: filled(y.Tags), FalsePositives: filled(y.FalsePositives), Tests: filled(y.Openlog.Tests), Other: map[string]string{}}
	for i, v := range []string{y.Status, y.Author, y.Date, y.Modified, y.License, y.LogSource.Definition} {
		if v != "" {
			f.Other[otherKeys[i]] = v
		}
	}
	if forCopy {
		f.ID = ""
	}
	if f.Conditions, err = groupsOf(r.match); err != nil {
		return nil, err
	}
	if r.Learn != nil {
		f.Learn = &RuleLearn{Value: r.Learn.Value, Days: r.Learn.Days}
	}
	if c := r.Correlate; c != nil {
		rep := &RuleRepeat{Count: c.Count, WithinSeconds: int(c.Within / time.Second), Same: filled(c.Same), Extract: extractsOf(y.Openlog.Correlate.Extract)}
		if time.Duration(rep.WithinSeconds)*time.Second != c.Within {
			return nil, notInForm{formOther}
		}
		if rep.Sets, err = setsOf(c.match); err != nil {
			return nil, err
		}
		if main, ok := mainSets(f.Conditions); ok && sameJSON(main, rep.Sets) && sameJSON(f.Extract, rep.Extract) {
			rep.SameEvents, rep.Sets, rep.Extract = true, []RuleSet{}, []RuleExtract{}
		}
		f.Repeat = rep
	}
	return f, nil
}

func filled[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}

func extractsOf(patterns []string) []RuleExtract {
	out := make([]RuleExtract, 0, len(patterns))
	for _, p := range patterns {
		out = append(out, RuleExtract{Pattern: p, Names: groupNames(regexp.MustCompile(p))}) // it compiled before
	}
	return out
}

func groupNames(re *regexp.Regexp) []string {
	out := []string{}
	for _, n := range re.SubexpNames() {
		if n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// groupsOf takes a condition apart: everything joined with "and" is a group or a row of the first one.
func groupsOf(m matcher) ([]RuleGroup, error) {
	var (
		all    RuleSet
		anyOne []RuleGroup
		except []RuleSet
	)
	for _, t := range conjuncts(m) {
		if n, ok := t.(notOf); ok {
			sets, err := setsOf(n.m)
			if err != nil {
				return nil, err
			}
			except = append(except, sets...)
			continue
		}
		sets, err := setsOf(t)
		if err != nil {
			return nil, err
		}
		if len(sets) == 1 {
			all.Rows = append(all.Rows, sets[0].Rows...)
			continue
		}
		anyOne = append(anyOne, RuleGroup{Kind: GroupAny, Sets: sets})
	}
	out := []RuleGroup{}
	if len(all.Rows) > 0 {
		out = append(out, RuleGroup{Kind: GroupAll, Sets: []RuleSet{all}})
	}
	out = append(out, anyOne...)
	if len(except) > 0 {
		out = append(out, RuleGroup{Kind: GroupExcept, Sets: except})
	}
	return out, nil
}

// conjuncts are the parts that "and" joins.
func conjuncts(m matcher) []matcher {
	switch x := m.(type) {
	case allOf:
		var out []matcher
		for _, c := range x {
			out = append(out, conjuncts(c)...)
		}
		return out
	case anyOf:
		if len(x) == 1 {
			return conjuncts(x[0])
		}
	case notOf:
		switch in := x.m.(type) {
		case notOf:
			return conjuncts(in.m)
		case allOf:
			if len(in) == 1 {
				return conjuncts(notOf{in[0]})
			}
		case anyOf: // not (a or b) is not a and not b
			var out []matcher
			for _, c := range in {
				out = append(out, conjuncts(notOf{c})...)
			}
			return out
		}
	case rowTest:
		if x.all {
			var out []matcher
			for i, c := range x.m.(allOf) {
				out = append(out, rowTest{field: x.field, op: x.op, values: x.values[i : i+1], m: c})
			}
			return out
		}
	}
	return []matcher{m}
}

// setsOf reads a part as alternatives, each of them rows that are true together.
func setsOf(m matcher) ([]RuleSet, error) {
	if x, ok := m.(anyOf); ok {
		var out []RuleSet
		for _, c := range x {
			sets, err := setsOf(c)
			if err != nil {
				return nil, err
			}
			out = append(out, sets...)
		}
		return out, nil
	}
	if x, ok := m.(allOf); ok && len(x) == 1 {
		return setsOf(x[0])
	}
	var set RuleSet
	for _, t := range conjuncts(m) {
		not := false
		if n, ok := t.(notOf); ok {
			t, not = n.m, true
		}
		row, ok := t.(rowTest)
		if !ok || row.all {
			return nil, notInForm{formNested}
		}
		set.Rows = append(set.Rows, RuleRow{Field: row.field, Comparison: comparisonOf(row.op), Values: row.values, Not: not})
	}
	return []RuleSet{set}, nil
}

// maxRepeatSets bounds what "the same events" can become when there are alternatives inside alternatives.
const maxRepeatSets = 50

// mainSets are the sets of events that the conditions without the exceptions describe. ok is false when one selection cannot say it.
func mainSets(groups []RuleGroup) ([]RuleSet, bool) {
	out := []RuleSet{{}}
	for _, g := range groups {
		if g.Kind == GroupExcept {
			continue
		}
		var next []RuleSet
		for _, a := range out {
			for _, b := range g.Sets {
				if slices.ContainsFunc(b.Rows, func(r RuleRow) bool { return r.Not }) {
					return nil, false
				}
				next = append(next, RuleSet{Rows: append(slices.Clone(a.Rows), b.Rows...)})
			}
		}
		if out = next; len(out) > maxRepeatSets {
			return nil, false
		}
	}
	return out, len(out) > 0 && len(out[0].Rows) > 0
}

// ---- writing ----

// YAML writes the form as a rule. The problems are those that have no place in the YAML, or a more exact one in the form.
func (f *RuleForm) YAML() (string, []RuleProblem) {
	problems := f.fillPatterns()
	w := detectionWriter{used: map[string]bool{"condition": true, "timeframe": true}, det: mapping()}
	var (
		parts []string
		first string // the selection that says all there is without the exceptions
		plain int
	)
	for _, g := range f.Conditions {
		name := map[string]string{GroupAll: "selection", GroupAny: "one_of", GroupExcept: "except"}[g.Kind]
		if name == "" {
			problems = append(problems, RuleProblem{Code: "group", Field: "detection", Message: "a group is all, any or except"})
			continue
		}
		expr, single := w.group(name, g.Sets, g.Kind == GroupExcept)
		if expr == "" {
			continue
		}
		if g.Kind == GroupExcept {
			expr = "not " + expr
		} else {
			plain++
			first = single
		}
		parts = append(parts, expr)
	}
	if plain == 0 {
		problems = append(problems, RuleProblem{Code: "conditions", Field: "detection", Message: "at least one condition is needed"})
	}
	problems = append(f.rowProblems(), problems...)

	o := mapping()
	add(o, "finding", f.FindingTitle)
	add(o, "item", f.Item)
	add(o, "remediation", f.Remediation)
	addList(o, "extract", patternsOf(f.Extract))
	if f.Learn != nil {
		o.Content = append(o.Content, scalar("learn"), flow(encoded(struct {
			Value string `yaml:"value"`
			Days  int    `yaml:"days"`
		}{f.Learn.Value, f.Learn.Days})))
	}
	if f.Repeat != nil {
		c, ok := f.writeRepeat(&w, plain == 1, first)
		if !ok && plain > 0 {
			problems = append(problems, RuleProblem{Code: "repeat_conditions", Field: "openlog.correlate.selection", Message: "these events cannot be counted: describe them with simpler conditions"})
		}
		o.Content = append(o.Content, scalar("correlate"), c)
	}
	if len(f.Tests) > 0 {
		list := &yaml.Node{Kind: yaml.SequenceNode}
		for _, t := range f.Tests {
			list.Content = append(list.Content, flow(encoded(t)))
		}
		o.Content = append(o.Content, scalar("tests"), list)
	}

	root := mapping()
	root.Content = append(root.Content, scalar("title"), scalar(f.Title), scalar("id"), scalar(f.ID))
	add(root, "status", f.Other["status"])
	add(root, "description", f.Description)
	addList(root, "references", f.References)
	for _, k := range []string{"author", "date", "modified", "license"} {
		add(root, k, f.Other[k])
	}
	level := f.Severity
	if level == SeverityInfo {
		level = "informational"
	}
	root.Content = append(root.Content, scalar("level"), scalar(level))
	addList(root, "tags", f.Tags)
	ls := mapping()
	add(ls, "product", "linux")
	add(ls, "service", f.Service)
	if f.Source != SourceLog {
		add(ls, "category", f.Source)
	}
	add(ls, "definition", f.Other["definition"])
	w.det.Content = append(w.det.Content, scalar("condition"), scalar(strings.Join(parts, " and ")))
	root.Content = append(root.Content, scalar("logsource"), flow(ls), scalar("detection"), w.det)
	addList(root, "falsepositives", f.FalsePositives)
	if len(o.Content) > 0 {
		root.Content = append(root.Content, scalar("openlog"), o)
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return "", append(problems, RuleProblem{Code: "yaml", Field: "rule", Message: err.Error()})
	}
	return b.String(), problems
}

// writeRepeat writes what is counted. The selection of the rule itself is named when it says the same.
func (f *RuleForm) writeRepeat(w *detectionWriter, one bool, first string) (*yaml.Node, bool) {
	r := f.Repeat
	sets, extract, name := r.Sets, r.Extract, ""
	if r.SameEvents {
		extract = f.Extract
		if one {
			name = first
		}
		if name == "" {
			sets, _ = mainSets(f.Conditions)
		}
	}
	if name == "" {
		name = w.one("before", sets)
	}
	c := mapping()
	add(c, "selection", name)
	addList(c, "extract", patternsOf(extract))
	c.Content = append(c.Content, scalar("same"), flow(encoded(filled(r.Same))), scalar("count"), encoded(r.Count), scalar("within"),
		scalar((time.Duration(r.WithinSeconds) * time.Second).String()))
	return c, name != ""
}

// fillPatterns makes the patterns of the lines that were marked.
func (f *RuleForm) fillPatterns() []RuleProblem {
	var out []RuleProblem
	fill := func(field string, list []RuleExtract) []RuleExtract {
		list = slices.Clone(list)
		for i := range list {
			x := &list[i]
			if len(x.Marks) > 0 {
				p, err := markPattern(x.Line, x.Marks)
				if err != nil {
					out = append(out, problemOf(err, field))
				} else {
					x.Pattern = p
				}
			}
			x.Names = []string{}
			if re, err := regexp.Compile(x.Pattern); err == nil {
				x.Names = groupNames(re)
			}
			x.Line, x.Marks = "", nil
		}
		return filled(slices.DeleteFunc(list, func(x RuleExtract) bool { return x.Pattern == "" }))
	}
	f.Extract = fill("openlog.extract", f.Extract)
	if f.Repeat != nil {
		r := *f.Repeat
		r.Extract = fill("openlog.correlate.extract", r.Extract)
		f.Repeat = &r
	}
	return out
}

func patternsOf(list []RuleExtract) []string {
	out := make([]string, len(list))
	for i := range list {
		out[i] = list[i].Pattern
	}
	return out
}

func problemOf(err error, field string) RuleProblem {
	var ve *ValidationError
	if !errors.As(err, &ve) {
		return RuleProblem{Code: "invalid", Field: field, Message: err.Error()}
	}
	return RuleProblem{Code: orDefault(ve.Code, "invalid"), Field: orDefault(ve.Field, field), Message: ve.Msg}
}

// matcherOf compiles one row with the compiler of the rules.
func (r *RuleRow) matcherOf() (matcher, error) {
	op, ok := comparisons[r.Comparison]
	if !ok {
		return nil, coded("comparison", "detection", "unknown comparison %q", r.Comparison)
	}
	if r.Field == "" || strings.Contains(r.Field, "|") {
		return nil, coded("field", "detection", "needs a field name")
	}
	key := r.Field
	if op != "" {
		key += "|" + op
	}
	m, err := (&compiler{}).field("detection", key, encoded(filled(r.Values)))
	if err == nil && r.Not {
		m = notOf{m}
	}
	return m, err
}

// rowProblems checks every row by itself, so that a problem has the place of the row.
func (f *RuleForm) rowProblems() []RuleProblem {
	var out []RuleProblem
	for g := range f.Conditions {
		for s := range f.Conditions[g].Sets {
			for i := range f.Conditions[g].Sets[s].Rows {
				row := &f.Conditions[g].Sets[s].Rows[i]
				_, err := row.matcherOf()
				if _, known := sensorFields[f.Source][row.Field]; err == nil && !known && f.Source != SourceLog {
					err = coded("field_unknown", "detection", "%s has no field %s", f.Source, row.Field)
				}
				if err != nil {
					p := problemOf(err, "detection")
					p.Place = &RulePlace{g, s, i}
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// detectionWriter writes groups as selections.
type detectionWriter struct {
	det  *yaml.Node
	used map[string]bool
}

func (w *detectionWriter) put(base string, n *yaml.Node) string {
	name := base
	for i := 2; w.used[name]; i++ {
		name = base + "_" + strconv.Itoa(i)
	}
	w.used[name] = true
	w.det.Content = append(w.det.Content, scalar(name), n)
	return name
}

// one writes sets as a single selection and returns its name, "" when that is not possible.
func (w *detectionWriter) one(base string, sets []RuleSet) string {
	maps := make([]*yaml.Node, 0, len(sets))
	for _, s := range sets {
		m, rest := rowMap(s.Rows)
		if len(rest) > 0 || len(m.Content) == 0 {
			return ""
		}
		maps = append(maps, m)
	}
	switch len(maps) {
	case 0:
		return ""
	case 1:
		return w.put(base, maps[0])
	}
	return w.put(base, &yaml.Node{Kind: yaml.SequenceNode, Content: maps})
}

// group writes a group and returns the expression of it, and the name when one selection says all of it.
func (w *detectionWriter) group(base string, sets []RuleSet, negated bool) (expr, single string) {
	sets = slices.DeleteFunc(slices.Clone(sets), func(s RuleSet) bool { return len(s.Rows) == 0 })
	if len(sets) == 0 {
		return "", ""
	}
	if n := w.one(base, sets); n != "" {
		return n, n
	}
	var alternatives []string
	for _, s := range sets {
		var parts []string
		for rows := s.Rows; len(rows) > 0; {
			m, rest := rowMap(rows)
			if len(m.Content) == 0 { // only negated ones are left
				for _, r := range rest {
					r.Not = false
					one, _ := rowMap([]RuleRow{r})
					parts = append(parts, "not "+w.put(base+"_not", one))
				}
				break
			}
			parts, rows = append(parts, w.put(base, m)), rest
		}
		expr := strings.Join(parts, " and ")
		if len(parts) > 1 && (len(sets) > 1 || negated) {
			expr = "(" + expr + ")"
		}
		alternatives = append(alternatives, expr)
	}
	expr = strings.Join(alternatives, " or ")
	if len(alternatives) > 1 {
		expr = "(" + expr + ")"
	}
	return expr, ""
}

// rowMap writes rows as the map of a selection. A map has every key once; what does not fit is returned.
func rowMap(rows []RuleRow) (*yaml.Node, []RuleRow) {
	key := func(r RuleRow) string {
		if op := comparisons[r.Comparison]; op != "" {
			return r.Field + "|" + op
		}
		return r.Field
	}
	several := func(r RuleRow) bool { return len(r.Values) != 1 }
	byKey := map[string][]RuleRow{}
	for _, r := range rows {
		if !r.Not {
			byKey[key(r)] = append(byKey[key(r)], r)
		}
	}
	out, done := mapping(), map[string]bool{}
	var rest []RuleRow
	for _, r := range rows {
		if r.Not {
			rest = append(rest, r)
			continue
		}
		k := key(r)
		join := len(byKey[k]) > 1 && !slices.ContainsFunc(byKey[k], several) // both values in one line: contains|all
		switch {
		case done[k] && join:
			continue
		case done[k]:
			rest = append(rest, r)
			continue
		case join:
			var values []string
			for _, x := range byKey[k] {
				values = append(values, x.Values[0])
			}
			out.Content = append(out.Content, scalar(k+"|all"), flow(encoded(values)))
		case several(r):
			out.Content = append(out.Content, scalar(k), flow(encoded(filled(r.Values))))
		default:
			out.Content = append(out.Content, scalar(k), scalar(r.Values[0]))
		}
		done[k] = true
	}
	return out, rest
}

func mapping() *yaml.Node { return &yaml.Node{Kind: yaml.MappingNode} }

func scalar(s string) *yaml.Node { return encoded(s) }

func flow(n *yaml.Node) *yaml.Node {
	n.Style = yaml.FlowStyle
	return n
}

func encoded(v any) *yaml.Node {
	n := &yaml.Node{}
	if err := n.Encode(v); err != nil {
		panic(fmt.Sprintf("encode %T: %v", v, err)) // plain structs, text and lists of text
	}
	return n
}

func add(m *yaml.Node, key, value string) {
	if value != "" {
		m.Content = append(m.Content, scalar(key), scalar(value))
	}
}

func addList(m *yaml.Node, key string, values []string) {
	if len(values) > 0 {
		m.Content = append(m.Content, scalar(key), encoded(values))
	}
}
