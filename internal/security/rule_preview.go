package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Trying a rule before it is stored (docs/contracts/security.md §4.3, D-197). Samples and stored events go through the code of the evaluation itself
// (Rule.Match, evaluation.sift, sensorRun.processEvent...), so what the preview shows is what the rule will do. Nothing is written.

// Limits of a preview.
const (
	MaxPreviewLines    = 20
	maxPreviewLine     = maxBodyRead
	maxPreviewText     = 2000 // characters of a message that are shown
	previewTime        = 12 * time.Second
	previewWait        = 4 * time.Second // for the one before, of the same organization
	maxPreviewRows     = 50000
	maxPreviewWindow   = 20000 // rows of one step back in time
	minPreviewWindow   = time.Minute
	maxPreviewExamples = 20
	maxPreviewFindings = 20
	maxPreviewMissed   = 5
	previewBuckets     = 24
	// tooManyPerDay is when a rule is rather noise than news.
	tooManyPerDay = 50
	// previewFilesBack is how far back the state of the files before the period is looked for.
	previewFilesBack    = 30 * 24 * time.Hour
	maxPreviewFileReps  = 400
	maxPreviewProblems  = 20
	maxPreviewFormTests = 100
)

// PreviewHours are the periods a preview can read; 0 reads nothing stored.
var PreviewHours = []int{0, 1, 24, 168}

// ErrPreviewBusy: the organization's previews before this one are still running.
var ErrPreviewBusy = errors.New("another preview of this organization is running")

// RuleLine is an event to try a rule with: a message of a program, a whole line of a syslog file, or the fields of a sensor event.
type RuleLine struct {
	Program string            `json:"program"`
	Message string            `json:"message"`
	Event   map[string]string `json:"event"`
}

// PreviewInput is what to try: YAML or a form.
type PreviewInput struct {
	Source string     `json:"source"`
	Form   *RuleForm  `json:"form"`
	Lines  []RuleLine `json:"lines"`
	Hours  int        `json:"hours"`
}

// PreviewResult is the answer. Form is nil when the rule cannot be shown as one, FormReason then says why.
type PreviewResult struct {
	Source     string        `json:"source"`
	Form       *RuleForm     `json:"form"`
	FormReason string        `json:"form_reason"`
	Problems   []RuleProblem `json:"problems"`
	// Valid: the rule compiles and its own samples come out right, so it can be stored.
	Valid bool          `json:"valid"`
	Lines []PreviewLine `json:"lines"`
	// Tests are the samples of the rule, in its order.
	Tests []PreviewTest `json:"tests"`
	Run   *PreviewRun   `json:"run"`
}

// PreviewLine is an event as the rule sees it. Secrets are masked as in a finding.
type PreviewLine struct {
	Program string `json:"program"`
	Text    string `json:"text"`
	// Match: the conditions hold. Reports: that alone would be a finding; otherwise Reasons says what is missing.
	Match   bool            `json:"match"`
	Reports bool            `json:"reports"`
	Parts   []LinePart      `json:"parts"`
	Rows    []RowState      `json:"rows"`
	Reasons []PreviewReason `json:"reasons"`
	// Fields are the values that were taken out of the line, Recognised those that could be.
	Fields     map[string]string `json:"fields"`
	Recognised []RuleMark        `json:"recognised"`
	Title      string            `json:"title"`
	Item       string            `json:"item"`
	// Test is the event as a sample that a rule can carry.
	Test ruleTest `json:"test"`
}

// PreviewTest is a sample of the rule and whether it comes out as it should.
type PreviewTest struct {
	PreviewLine
	Expect string `json:"expect"`
	OK     bool   `json:"ok"`
}

// PreviewExample is a stored event that matched, or nearly.
type PreviewExample struct {
	PreviewLine
	At       time.Time `json:"at"`
	HostID   string    `json:"host_id"`
	HostName string    `json:"host_name"`
}

// LinePart is a part of Text in UTF-16 units: what a condition looked for, or a value.
type LinePart struct {
	Kind  string `json:"kind"` // condition or field
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// RowState says whether one row of the form holds.
type RowState struct {
	RulePlace
	Holds bool `json:"holds"`
}

// PreviewReason says why an event is no finding.
type PreviewReason struct {
	// Code is program, extract, condition, except, protocol, repeat or known.
	Code       string   `json:"code"`
	Field      string   `json:"field"`
	Comparison string   `json:"comparison"`
	Values     []string `json:"values"`
	// Got is what the event has instead.
	Got string `json:"got"`
}

// PreviewRun is what the rule would have done in the period.
type PreviewRun struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// CoveredFrom and CoveredTo are what was read; Limit says why that is not the whole period: rows or time.
	CoveredFrom time.Time `json:"covered_from"`
	CoveredTo   time.Time `json:"covered_to"`
	Limit       string    `json:"limit"`
	// Read events were looked at, Matched met the conditions, and Reported of them would have been reported.
	Read     int `json:"read"`
	Matched  int `json:"matched"`
	Reported int `json:"reported"`
	Findings int `json:"findings"`
	Hosts    int `json:"hosts"`
	// PerDay are the findings of a day at this rate.
	PerDay int `json:"findings_per_day"`
	// Verdict is nothing, fine, too_many, learning or no_events.
	Verdict  string           `json:"verdict"`
	Notes    []PreviewNote    `json:"notes"`
	Buckets  []PreviewBucket  `json:"buckets"`
	Examples []PreviewExample `json:"examples"`
	Groups   []PreviewFinding `json:"groups"`
	Missed   []PreviewExample `json:"missed"`
	// Suggested are samples for the rule: one that matches and one that stays clean.
	Suggested []ruleTest `json:"suggested_tests"`
}

// PreviewNote is something the numbers do not show.
type PreviewNote struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

// Notes of a preview.
const (
	noteLearning     = "learning"        // Count days of silence come first
	noteScans        = "scans"           // Count events of openlog's own scanner were left out
	noteRepeatExcept = "repeat_except"   // exceptions do not apply to the events that are counted
	noteNoLog        = "no_system_log"   // no host sends its system log
	noteNoSensor     = "no_sensor"       // no sensor reported in the period
	noteNoWatch      = "no_watch"        // no database is watched
	noteFiles        = "files_unknown"   // Count reports of files whose state before is not known
	noteNewProgram   = "new_program"     // NewProgram is known to the evaluation only
	noteAllowed      = "allowed_unknown" // the same for Allowed
)

// PreviewBucket counts what would have been reported in a part of the period.
type PreviewBucket struct {
	At    time.Time `json:"at"`
	Count int       `json:"count"`
}

// PreviewFinding is a finding the rule would have made.
type PreviewFinding struct {
	Title    string    `json:"title"`
	Item     string    `json:"item"`
	Severity string    `json:"severity"`
	HostID   string    `json:"host_id"`
	HostName string    `json:"host_name"`
	Count    int       `json:"count"`
	FirstAt  time.Time `json:"first_at"`
	LastAt   time.Time `json:"last_at"`
	// Message is the text a chat would get. Only the newest has it.
	Message string `json:"message"`
}

// RulePreviewer tries rules.
type RulePreviewer struct {
	e    *Engine
	mu   sync.Mutex
	busy map[string]chan struct{}
}

// NewRulePreviewer returns a previewer over the same stores the engine reads.
func NewRulePreviewer(store *Store, logs LogReader, sensor SensorReader) *RulePreviewer {
	return &RulePreviewer{e: &Engine{store: store, logs: logs, o: EngineOptions{Sensor: sensor, Now: store.clock}, learned: map[string]*learnedOutbound{}}, busy: map[string]chan struct{}{}}
}

// turn waits for the preview before, so that one organization runs one at a time in this process.
func (p *RulePreviewer) turn(ctx context.Context, orgID string) (done func(), err error) {
	p.mu.Lock()
	slot := p.busy[orgID]
	if slot == nil {
		slot = make(chan struct{}, 1)
		p.busy[orgID] = slot
	}
	p.mu.Unlock()
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(previewWait):
		return nil, ErrPreviewBusy
	}
}

// Preview compiles a rule, tries it with the lines and with its own samples, and runs it over what is stored.
func (p *RulePreviewer) Preview(ctx context.Context, orgID, tenantID string, in PreviewInput) (*PreviewResult, error) {
	if !slices.Contains(PreviewHours, in.Hours) {
		return nil, invalid("hours", "must be one of %v", PreviewHours)
	}
	if len(in.Lines) > MaxPreviewLines {
		return nil, invalid("lines", "at most %d", MaxPreviewLines)
	}
	for _, l := range in.Lines {
		if len(l.Message) > maxPreviewLine || len(l.Event) > 50 {
			return nil, invalid("lines", "a line has at most %d bytes", maxPreviewLine)
		}
	}
	if (in.Form == nil) == (in.Source == "") {
		return nil, invalid("source", "either source or form is required")
	}
	out := &PreviewResult{Source: in.Source, Problems: []RuleProblem{}, Lines: []PreviewLine{}, Tests: []PreviewTest{}}
	if in.Form != nil {
		if err := in.Form.check(); err != nil {
			return nil, err
		}
		out.Form = in.Form
		out.Source, out.Problems = in.Form.YAML()
		out.Problems = filled(out.Problems)
	} else {
		out.Form, out.FormReason = FormOf(in.Source, false)
	}
	r, _, err := compileRule([]byte(out.Source))
	if err == nil {
		err = ownRule(r)
	}
	if err != nil {
		// What the rows said already is not said again: the compiler stops at the first of them.
		if x := problemOf(err, "rule"); !slices.ContainsFunc(out.Problems, func(y RuleProblem) bool { return y.Code == x.Code || y.Code == "conditions" }) {
			out.Problems = append(out.Problems, x)
		}
	}
	if len(out.Problems) > 0 {
		out.Problems = out.Problems[:min(len(out.Problems), maxPreviewProblems)]
		if r == nil || err != nil {
			for _, l := range in.Lines { // what can be taken out of a line does not depend on the rule
				out.Lines = append(out.Lines, bareLine(l))
			}
			return out, nil
		}
	}
	listed, err := p.e.store.listedKind(ctx)
	if err != nil {
		return nil, err
	}
	rows := out.Form.compiledRows()
	for _, l := range in.Lines {
		t := l.test(r)
		e := r.sampleEvent(t)
		e.listed = listed
		out.Lines = append(out.Lines, r.explain(&e, t, lineText(r, &e), rows))
	}
	out.Valid = len(out.Problems) == 0
	for i, t := range r.tests {
		x := PreviewTest{Expect: t.Expect}
		x.OK = (t.Expect == "match" || t.Expect == "clean") && r.testSample(t) == (t.Expect == "match")
		e := r.sampleEvent(t)
		x.PreviewLine = r.explain(&e, t, lineText(r, &e), rows)
		if !x.OK {
			out.Valid = false
			out.Problems = append(out.Problems, RuleProblem{Code: "tests", Field: "openlog.tests", Message: fmt.Sprintf("sample %d is expected to be %q and is not", i+1, t.Expect)})
		}
		out.Tests = append(out.Tests, x)
	}
	if in.Hours == 0 {
		return out, nil
	}
	done, err := p.turn(ctx, orgID)
	if err != nil {
		return nil, err
	}
	defer done()
	out.Run, err = p.run(ctx, orgID, tenantID, r, rows, time.Duration(in.Hours)*time.Hour)
	return out, err
}

// ownRule refuses what SaveRule refuses whatever is stored.
func ownRule(r *Rule) error {
	if strings.HasPrefix(r.ID, builtinPrefix) {
		return coded("id_reserved", "id", "ids that start with %s belong to the built-in rules", builtinPrefix)
	}
	if slices.Contains(builtinCategories, r.Category) {
		return coded("builtin_source", "logsource.category", "%s is evaluated by the built-in rules only", r.Category)
	}
	if r.Expected != nil {
		return coded("expected", "openlog.expected", "is for the built-in rules only")
	}
	return nil
}

// check bounds a form, which is not limited by the size of a rule yet.
func (f *RuleForm) check() error {
	rows := 0
	for _, g := range f.Conditions {
		for _, s := range g.Sets {
			rows += len(s.Rows)
		}
	}
	if rows > maxPatterns || len(f.Extract) > maxPatterns || len(f.Tests) > maxPreviewFormTests {
		return invalid("form", "at most %d conditions, %d patterns and %d samples", maxPatterns, maxPatterns, maxPreviewFormTests)
	}
	return nil
}

type compiledRow struct {
	RulePlace
	m matcher
}

func (f *RuleForm) compiledRows() []compiledRow {
	var out []compiledRow
	if f == nil {
		return nil
	}
	for g := range f.Conditions {
		for s := range f.Conditions[g].Sets {
			for i := range f.Conditions[g].Sets[s].Rows {
				if m, err := f.Conditions[g].Sets[s].Rows[i].matcherOf(); err == nil {
					out = append(out, compiledRow{RulePlace{g, s, i}, m})
				}
			}
		}
	}
	return out
}

// test makes a sample of a line somebody typed or picked.
func (l *RuleLine) test(r *Rule) ruleTest {
	if r.Category != "" {
		return ruleTest{Event: l.Event}
	}
	if l.Program == "" {
		t := ruleTest{sample: sample{Line: l.Message}}
		if e := t.event(sampleTime); e.Program != "" {
			return t
		}
		if len(r.programs) > 0 {
			l.Program = r.programs[0]
		}
	}
	return ruleTest{sample: sample{Program: l.Program, Message: l.Message}}
}

func bareLine(l RuleLine) PreviewLine {
	e := (&RuleLine{Program: l.Program, Message: l.Message}).test(&Rule{}).event(sampleTime)
	text := shownText(e.Message)
	return PreviewLine{Program: e.Program, Text: text, Parts: []LinePart{}, Rows: []RowState{}, Reasons: []PreviewReason{}, Fields: map[string]string{}, Recognised: recognise(text),
		Test: ruleTest{Expect: "clean", sample: sample{Program: e.Program, Message: text}}}
}

func lineText(r *Rule, e *Event) string {
	if r.Category == "" {
		return e.Message
	}
	var parts []string
	for _, k := range sortedKeys(e.Fields) {
		if v := e.Fields[k]; v != "" && v != "false" {
			parts = append(parts, k+"="+v)
		}
	}
	return strings.Join(parts, " ")
}

func shownText(s string) string {
	s = Mask(Clean(s, maxBodyRead))
	n := 0
	for i := range s {
		if n++; n > maxPreviewText {
			return s[:i]
		}
	}
	return s
}

// explain says what the rule makes of an event, and when it makes nothing of it, why.
func (r *Rule) explain(e *Event, t ruleTest, text string, rows []compiledRow) PreviewLine {
	out := PreviewLine{Program: e.Program, Text: shownText(text), Parts: []LinePart{}, Rows: []RowState{}, Reasons: []PreviewReason{}, Fields: map[string]string{}, Test: t, Recognised: []RuleMark{}}
	fields, found := extractFields(r.extract, e)
	_, out.Match = r.matchSensor(e)
	for _, x := range rows {
		out.Rows = append(out.Rows, RowState{x.RulePlace, x.m.match(fields)})
	}
	if r.Category == "" {
		out.Recognised = recognise(out.Text)
	}
	for k, v := range fields {
		if _, std := e.Fields[k]; (!std || r.Category != "") && v != "" && k != "user_decoy" {
			out.Fields[k] = Mask(Clean(v, maxFactText))
		}
	}
	out.Parts = r.parts(e, fields, out.Text)
	if out.Match {
		out.Title, out.Item = Clean(Mask(oneLine(fill(r.FindingTitle, fields), 500)), 500), Mask(Clean(fill(r.Item, fields), 1000))
		out.Reports = r.Correlate == nil
		if r.Correlate != nil {
			out.Reasons = append(out.Reasons, PreviewReason{Code: "repeat", Values: []string{}, Got: fmt.Sprint(r.Correlate.Count)})
			if len(t.Before) > 0 && r.testSample(ruleTest{sample: t.sample, Before: t.Before, Listed: t.Listed, Decoys: t.Decoys}) {
				out.Reports, out.Reasons = true, []PreviewReason{}
			}
		}
		if r.Learn != nil && slices.Contains(t.Known, fill(r.Learn.Value, fields)) {
			out.Reports = false
			out.Reasons = append(out.Reasons, PreviewReason{Code: "known", Values: []string{}, Got: fill(r.Learn.Value, fields)})
		}
	} else {
		if r.programs != nil && !slices.Contains(r.programs, strings.ToLower(e.Program)) {
			out.Reasons = append(out.Reasons, PreviewReason{Code: "program", Field: "program", Values: r.programs, Got: e.Program})
		}
		if !found {
			out.Reasons = append(out.Reasons, PreviewReason{Code: "extract", Values: []string{}})
		}
		out.Reasons = append(out.Reasons, blame(r.match, fields, true)...)
		if len(out.Reasons) == 0 {
			out.Reasons = append(out.Reasons, PreviewReason{Code: "protocol", Field: "Protocol", Values: []string{}, Got: e.Fields["Protocol"]})
		}
	}
	out.Test = r.keep(e, t, out.Reports)
	return out
}

// blame lists the rows that keep a condition from being what it should.
func blame(m matcher, fields map[string]string, want bool) []PreviewReason {
	if m.match(fields) == want {
		return nil
	}
	var out []PreviewReason
	each := func(list []matcher) {
		for _, x := range list {
			out = append(out, blame(x, fields, want)...)
		}
	}
	switch x := m.(type) {
	case allOf:
		each(x)
	case anyOf:
		each(x)
	case notOf:
		return blame(x.m, fields, !want)
	case rowTest:
		code := "condition"
		if !want {
			code = "except"
		}
		return []PreviewReason{{Code: code, Field: x.field, Comparison: comparisonOf(x.op), Values: x.values, Got: Mask(Clean(fields[x.field], maxFactText))}}
	}
	return out
}

// parts marks what the conditions and the patterns found. It looks in the text that is shown, where secrets are masked already.
func (r *Rule) parts(e *Event, fields map[string]string, text string) []LinePart {
	out := []LinePart{}
	put := func(kind, name string, from, to int) {
		if from >= 0 && from < to && to <= len(text) {
			out = append(out, LinePart{Kind: kind, Name: name, Start: utf16Offset(text, from), End: utf16Offset(text, to)})
		}
	}
	for _, re := range r.extract {
		m := re.FindStringSubmatchIndex(text)
		if m == nil {
			continue
		}
		for i, name := range re.SubexpNames() {
			if name != "" {
				put("field", name, m[2*i], m[2*i+1])
			}
		}
		break
	}
	var walk func(m matcher)
	walk = func(m matcher) {
		switch x := m.(type) {
		case allOf:
			for _, c := range x {
				walk(c)
			}
		case anyOf:
			for _, c := range x {
				walk(c)
			}
		case rowTest:
			if x.field != "message" && r.Category == "" || !x.match(fields) {
				return
			}
			if strings.HasPrefix(x.op, "re") {
				if re, ok := x.m.(regexTest); ok {
					if at := re.re.FindStringIndex(text); at != nil {
						put("condition", x.field, at[0], at[1])
					}
				}
				return
			}
			for _, v := range x.values {
				if from, to := foldIndex(text, v); from >= 0 {
					put("condition", x.field, from, to)
				}
			}
		}
	}
	walk(r.match)
	return out
}

// foldIndex finds text ignoring case, as the conditions do, and returns its place in s itself.
func foldIndex(s, text string) (from, to int) {
	var (
		low    strings.Builder
		places = make([]int, 0, len(s)+1)
	)
	for i, r := range s {
		n := low.Len()
		low.WriteRune(unicode.ToLower(r))
		for ; n < low.Len(); n++ {
			places = append(places, i)
		}
	}
	places = append(places, len(s))
	text = strings.ToLower(text)
	at := strings.Index(low.String(), text)
	if at < 0 || text == "" {
		return -1, -1
	}
	return places[at], places[at+len(text)]
}

// keep makes an event a sample that a rule can carry: without secrets, and with the events before it that it needs to match.
func (r *Rule) keep(e *Event, t ruleTest, reports bool) ruleTest {
	t.Expect = "clean"
	if reports {
		t.Expect = "match"
	}
	if r.Category != "" {
		fields := map[string]string{}
		for k, v := range e.Fields {
			if v != "" {
				fields[k] = Mask(Clean(v, maxPatternBytes))
			}
		}
		t.Event = fields
		return t
	}
	t.Message, t.Line = Mask(Clean(t.Message, maxPreviewText)), Mask(Clean(t.Line, maxPreviewText))
	if c := r.Correlate; c != nil && len(t.Before) == 0 {
		with := t
		with.Expect, with.Before = "match", []sample{{Path: t.Path, Line: t.Line, Program: t.Program, Command: t.Command, Message: t.Message, Repeat: c.Count}}
		if r.testSample(with) {
			return with
		}
	}
	return t
}

// ---- over what is stored ----

// previewRun collects what a rule would have done.
type previewRun struct {
	p      *RulePreviewer
	r      *Rule
	rows   []compiledRow
	org    string
	tenant string
	out    *PreviewRun
	groups map[[32]byte]*PreviewFinding
	newest map[[32]byte]*Observation
	// keys saves the normalization of a finding that was seen before.
	keys    map[string][32]byte
	learned map[baselineKey]bool
	hosts   map[string]bool
	scans   int
	missed  map[string]bool // shapes
	first   *hit            // the newest
}

func (p *RulePreviewer) run(ctx context.Context, orgID, tenantID string, r *Rule, rows []compiledRow, period time.Duration) (*PreviewRun, error) {
	ctx, cancel := context.WithTimeout(ctx, previewTime)
	defer cancel()
	to := p.e.o.Now().UTC()
	out := &PreviewRun{From: to.Add(-period), To: to, CoveredFrom: to, CoveredTo: to, Notes: []PreviewNote{}, Buckets: make([]PreviewBucket, previewBuckets), Examples: []PreviewExample{},
		Groups: []PreviewFinding{}, Missed: []PreviewExample{}, Suggested: []ruleTest{}}
	for i := range out.Buckets {
		out.Buckets[i].At = out.From.Add(period / previewBuckets * time.Duration(i))
	}
	c := &previewRun{p: p, r: r, rows: rows, org: orgID, tenant: tenantID, out: out, groups: map[[32]byte]*PreviewFinding{}, newest: map[[32]byte]*Observation{}, keys: map[string][32]byte{},
		learned: map[baselineKey]bool{}, hosts: map[string]bool{}, missed: map[string]bool{}}
	var err error
	switch r.Category {
	case "":
		err = c.overLogs(ctx)
	case CategoryDatabase:
		err = c.overDatabase(ctx)
	case CategoryFile:
		err = c.overFiles(ctx)
	default:
		err = c.overSensor(ctx)
	}
	if err != nil {
		return nil, err
	}
	return out, c.finish(context.WithoutCancel(ctx))
}

// back reads the period in steps, the newest first, and makes a step smaller when it holds too much. read returns how many rows [from, to) has, and
// full when there are more than it may read; what it found then does not count.
func (c *previewRun) back(ctx context.Context, read func(ctx context.Context, from, to time.Time) (rows int, full bool, done func() error, err error)) error {
	step := time.Hour
	for end := c.out.To; end.After(c.out.From); {
		start := later(end.Add(-step), c.out.From)
		rows, full, done, err := read(ctx, start, end)
		if err == nil && !full {
			err = done()
		}
		switch {
		case ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded):
			c.out.Limit = "time"
			return nil
		case full || err != nil && tooLarge(err):
			if step = end.Sub(start) / 4; step >= minPreviewWindow {
				continue
			}
			c.out.Limit = "rows"
			return nil
		case err != nil:
			return err
		}
		c.out.Read += rows
		c.out.CoveredFrom, end = start, start
		if c.out.Read >= maxPreviewRows && end.After(c.out.From) {
			c.out.Limit = "rows"
			return nil
		}
		if rows < maxPreviewWindow/8 {
			step = min(step*4, 48*time.Hour)
		}
	}
	return nil
}

func (c *previewRun) note(code string, n int) {
	c.out.Notes = append(c.out.Notes, PreviewNote{Code: code, Count: n})
}

// pages reads the candidate lines of a window.
func (c *previewRun) pages(ctx context.Context, q PageQuery, each func([]LogRecord) error) (int, bool, error) {
	rows := 0
	for q.Limit = pageSize; ; {
		recs, pos, err := c.p.e.logs.Page(ctx, c.tenant, q)
		if err != nil {
			return rows, false, err
		}
		if rows += len(recs); rows > maxPreviewWindow {
			return rows, true, nil
		}
		if err := each(recs); err != nil {
			return rows, false, err
		}
		if len(recs) < pageSize {
			return rows, false, nil
		}
		q.After = pos
	}
}

func (c *previewRun) evaluation(ctx context.Context) (*evaluation, error) {
	ev := &evaluation{e: c.p.e, st: &stream{OrgID: c.org, TenantID: c.tenant, Name: StreamCustom}, rules: []*Rule{c.r}, keywords: c.r.keywords, dry: true}
	if c.r.Correlate != nil {
		ev.span = c.r.Correlate.Within
	}
	var err error
	ev.decoys, err = c.p.e.store.decoyUsers(ctx, c.org)
	return ev, err
}

func (c *previewRun) overLogs(ctx context.Context) error {
	ev, err := c.evaluation(ctx)
	if err != nil {
		return err
	}
	err = c.back(ctx, func(ctx context.Context, from, to time.Time) (int, bool, func() error, error) {
		var hits []hit
		var missed []*Event
		rows, full, err := c.pages(ctx, PageQuery{Keywords: c.r.keywords, From: from, To: to}, func(recs []LogRecord) error {
			more, err := ev.match(ctx, recs, func(e *Event) {
				if missed = append(missed, e); len(missed) > 200 {
					missed = missed[100:]
				}
			})
			hits = append(hits, more...)
			return err
		})
		return rows, full, func() error {
			kept, scans, err := ev.sift(ctx, hits)
			if err != nil {
				return err
			}
			c.scans += scans
			c.out.Matched += len(hits) - scans
			c.take(kept, func(h *hit) (string, Observation) { return h.event.Message, h.observation() })
			for i := len(missed) - 1; i >= 0; i-- {
				c.miss(missed[i], missed[i].Message)
			}
			return nil
		}, err
	})
	if err != nil {
		return err
	}
	if c.first != nil && c.r.Correlate != nil {
		c.before(ctx, ev)
	}
	if c.out.Read == 0 {
		on, err := c.sendsLog(ctx)
		if err == nil && !on {
			c.note(noteNoLog, 0)
		}
	}
	return nil
}

func (c *previewRun) sendsLog(ctx context.Context) (bool, error) {
	l, ok := c.p.e.logs.(ClickHouseLogs)
	if !ok {
		return true, nil
	}
	sc, err := l.DB.Scope(c.tenant)
	if err != nil {
		return true, err
	}
	q := SystemLogs(sc)
	whereTime(q, c.out.From, c.out.To)
	rows, err := sc.Query(ctx, q.Limit(1))
	if err != nil {
		return true, err
	}
	defer rows.Close()
	on := rows.Next()
	return on || rows.Err() != nil, rows.Err()
}

// before puts the events that were counted into the sample of the newest finding, when they are others than itself.
func (c *previewRun) before(ctx context.Context, ev *evaluation) {
	h := *c.first
	t := c.r.keep(h.event, sampleOf(h.event), true)
	if c.r.testSample(t) {
		return
	}
	events, err := ev.preceding(ctx, h, h.event.At.Add(-c.r.Correlate.Within), h.event.At)
	if err != nil {
		return
	}
	for i := range events {
		b := events[i]
		got, ok := c.r.precedes(&b)
		if !ok || slices.ContainsFunc(c.r.Correlate.Same, func(f string) bool { return got[f] != h.fields[f] }) {
			continue
		}
		s := sampleOf(&b).sample
		s.Message, s.Repeat = Mask(s.Message), c.r.Correlate.Count
		t.Before = []sample{s}
		if c.r.testSample(t) {
			c.suggest(t)
			return
		}
	}
}

// sampleOf is a stored line as a sample.
func sampleOf(e *Event) ruleTest {
	return ruleTest{sample: sample{Program: e.Program, Message: e.Message}}
}

func (c *previewRun) overDatabase(ctx context.Context) error {
	checks, err := c.p.e.store.activeWatches(ctx, c.org)
	if err != nil {
		return err
	}
	if len(checks) == 0 {
		c.note(noteNoWatch, 0)
		return nil
	}
	w := newWatchRun(checks)
	return c.back(ctx, func(ctx context.Context, from, to time.Time) (int, bool, func() error, error) {
		var events []sensorHit
		rows, full, err := c.pages(ctx, PageQuery{Keywords: w.keywords(), HostIDs: w.hosts, Containers: w.container, From: from, To: to}, func(recs []LogRecord) error {
			w.events(recs, func(_ *Check, e *Event, text string) { events = append(events, sensorHit{*e, text}) })
			return nil
		})
		return rows, full, func() error { c.sensorHits(events); return nil }, err
	})
}

// sensorHit is an event of a category and its evidence.
type sensorHit struct {
	event Event
	text  string
}

// sensorHits takes events in the order they happened.
func (c *previewRun) sensorHits(events []sensorHit) {
	var hits []hit
	texts := map[*Event]string{}
	for i := range events {
		e := &events[i].event
		fields, ok := c.r.matchSensor(e)
		if !ok {
			continue
		}
		texts[e] = events[i].text
		hits = append(hits, hit{rule: c.r, event: e, fields: fields})
	}
	c.out.Matched += len(hits)
	c.take(hits, func(h *hit) (string, Observation) {
		return texts[h.event], sensorObservation(c.r, h.event, h.fields, texts[h.event])
	})
	for i := len(events) - 1; i >= 0 && len(c.out.Missed) < maxPreviewMissed; i-- {
		if _, ok := c.r.matchSensor(&events[i].event); !ok {
			c.miss(&events[i].event, events[i].text)
		}
	}
}

func (c *previewRun) overSensor(ctx context.Context) error {
	if c.p.e.o.Sensor == nil {
		c.note(noteNoSensor, 0)
		return nil
	}
	s := &sensorRun{e: c.p.e, st: &sensorStream{OrgID: c.org, TenantID: c.tenant}, rules: []*Rule{c.r}, now: c.out.To, setuid: map[string]map[string]bool{}}
	listed, err := c.p.e.store.listedKind(ctx)
	if err != nil {
		return err
	}
	if s.outbound, err = c.p.e.store.outboundPolicy(ctx, c.org); err != nil {
		return err
	}
	if testsField(c.r.match, "NewProgram") {
		c.note(noteNewProgram, 0)
	}
	if s.outbound.learnedCounts && testsField(c.r.match, "Allowed") {
		if err := c.learnedOutbound(ctx, s); err != nil {
			return err
		}
	}
	if s.outbound.learned == nil {
		s.outbound.learnedCounts = false // fold needs it
	}
	any := false
	err = c.back(ctx, func(ctx context.Context, from, to time.Time) (int, bool, func() error, error) {
		var events []sensorHit
		rows, full, err := c.sensorPages(ctx, false, from, to, sensorPage, func(rows []SensorRow) error {
			for i := range rows {
				r := &rows[i]
				any = true
				switch {
				case r.Kind == sensorevent.KindProcess && c.r.Category == CategoryProcess:
					var p sensorevent.Process
					if json.Unmarshal([]byte(r.Detail), &p) != nil {
						continue
					}
					e, text, err := s.processEvent(ctx, r, &p, &programsSeen{})
					if err != nil {
						return err
					}
					events = append(events, sensorHit{e, text})
				case (r.Kind == sensorevent.KindConnection || r.Kind == sensorevent.KindDatagram) && c.r.Category == CategoryConnection:
					var x sensorevent.Connection
					if json.Unmarshal([]byte(r.Detail), &x) != nil {
						continue
					}
					if e, text, _, ok := s.connectionEvent(r, &x, listed); ok {
						events = append(events, sensorHit{e, text})
					}
				}
			}
			return nil
		})
		return rows, full, func() error { c.sensorHits(events); return nil }, err
	})
	if err == nil && !any && c.out.Limit == "" {
		c.note(noteNoSensor, 0)
	}
	return err
}

// learnedOutbound loads what was learned, unless the evaluation has not begun with it: that is for the evaluation to do.
func (c *previewRun) learnedOutbound(ctx context.Context, s *sensorRun) error {
	var started bool
	err := c.p.e.store.pool.QueryRow(ctx, `SELECT coalesce((SELECT outbound_started_at IS NOT NULL FROM security_settings WHERE org_id = $1), false)`, c.org).Scan(&started)
	if err != nil {
		return err
	}
	if !started {
		c.note(noteAllowed, 0)
		return nil
	}
	if s.outbound.learned, err = c.p.e.learnedOutbound(ctx, c.org, s.outbound.learning, s.now); err != nil {
		return err
	}
	s.outbound.fresh, err = c.p.e.store.freshDestinations(ctx, c.org, s.now, s.outbound)
	return err
}

func (c *previewRun) sensorPages(ctx context.Context, files bool, from, to time.Time, limit int, each func([]SensorRow) error) (int, bool, error) {
	var pos SensorPosition
	for rows := 0; ; {
		page, err := c.p.e.o.Sensor.Events(ctx, c.tenant, files, from, to, pos, limit)
		if err != nil {
			return rows, false, err
		}
		if rows += len(page); rows > maxPreviewWindow || files && rows > maxPreviewFileReps {
			return rows, true, nil
		}
		if err := each(slices.DeleteFunc(slices.Clone(page), func(r SensorRow) bool { return strings.Contains(r.Detail, `\u0000`) })); err != nil {
			return rows, false, err
		}
		if len(page) < limit {
			return rows, false, nil
		}
		last := page[len(page)-1]
		pos = SensorPosition{InsertedAt: last.InsertedAt, HostID: last.HostID, At: last.At, EventID: last.EventID}
	}
}

// overFiles plays the reports of the files again. A report says what is there and not what was, so the state before the period is built from older ones.
func (c *previewRun) overFiles(ctx context.Context) error {
	if c.p.e.o.Sensor == nil {
		c.note(noteNoSensor, 0)
		return nil
	}
	type key struct{ host, category string }
	known := map[key]map[string]sensorevent.File{}
	unknown, any := 0, false
	var events []sensorHit
	reached := c.out.From
	_, full, err := c.sensorPages(ctx, true, c.out.To.Add(-previewFilesBack), c.out.To, sensorFilePage, func(rows []SensorRow) error {
		for i := range rows {
			r := &rows[i]
			var rep sensorevent.Files
			if json.Unmarshal([]byte(r.Detail), &rep) != nil || !slices.Contains(sensorevent.Categories, rep.Category) {
				continue
			}
			k := key{r.HostID, rep.Category}
			state, have := known[k]
			inside := !r.At.Before(c.out.From)
			if inside {
				any, reached = true, later(reached, r.InsertedAt)
				c.out.Read++
			}
			if !have && !rep.Complete {
				if inside {
					unknown++
				}
				continue
			}
			d := diffFiles(state, &rep)
			if inside {
				for _, x := range reportedChanges(&d, &rep, !have) {
					events = append(events, sensorHit{x.event(r, rep.Category), x.text()})
				}
			}
			if state == nil {
				state = map[string]sensorevent.File{}
			}
			for _, f := range d.Upsert {
				state[f.Path] = cleanFile(f)
			}
			for _, p := range d.Delete {
				delete(state, p)
			}
			known[k] = state
		}
		return nil
	})
	c.out.CoveredFrom = c.out.From
	switch {
	case ctx.Err() != nil || err != nil && tooLarge(err):
		c.out.Limit, c.out.CoveredTo = "time", reached
	case full:
		c.out.Limit, c.out.CoveredTo = "rows", reached
	case err != nil:
		return err
	}
	c.sensorHits(events)
	if unknown > 0 {
		c.note(noteFiles, unknown)
	}
	if !any && c.out.Limit == "" {
		c.note(noteNoSensor, 0)
	}
	return nil
}

// take counts hits and groups them into findings as the evaluation does. Hits come in the order of their time; steps come the newest first.
func (c *previewRun) take(hits []hit, observe func(h *hit) (string, Observation)) {
	width := c.out.To.Sub(c.out.From) / previewBuckets
	room := maxPreviewExamples - len(c.out.Examples)
	for i := len(hits) - 1; i >= 0; i-- {
		h := &hits[i]
		at := h.event.At
		c.out.Reported++
		c.hosts[h.event.HostID] = true
		if n := int(at.Sub(c.out.From) / width); at.Before(c.out.From) {
			c.out.Buckets[0].Count++
		} else {
			c.out.Buckets[min(n, previewBuckets-1)].Count++
		}
		if h.rule.Learn != nil {
			c.learned[h.baselineKey()] = true
		}
		raw := h.event.HostID + "\x00" + fill(c.r.Item, h.fields)
		fp, ok := c.keys[raw]
		if !ok || room > 0 {
			text, o := observe(h)
			if o.normalize(c.out.To) != nil {
				continue // it would not be stored either
			}
			fp = o.Fingerprint()
			c.keys[raw] = fp
			if c.newest[fp] == nil {
				c.newest[fp] = &o
			}
			if room > 0 {
				room--
				c.out.Examples = append(c.out.Examples, c.example(h.event, text))
			}
		}
		if c.first == nil {
			first := *h
			c.first = &first
		}
		g := c.groups[fp]
		if g == nil {
			o := c.newest[fp]
			g = &PreviewFinding{Title: o.Title, Item: o.Item, Severity: o.Severity, HostID: o.Subject.ID, HostName: o.Subject.Name, FirstAt: at, LastAt: at}
			c.groups[fp] = g
		}
		g.Count++
		g.LastAt = later(g.LastAt, at)
		if at.Before(g.FirstAt) {
			g.FirstAt = at
		}
	}
}

func (c *previewRun) example(e *Event, text string) PreviewExample {
	return PreviewExample{PreviewLine: c.r.explain(e, sampleOf(e), text, c.rows), At: e.At, HostID: e.HostID, HostName: Mask(oneLine(e.HostName, 300))}
}

// miss keeps a few events that nearly matched, each of another shape.
func (c *previewRun) miss(e *Event, text string) {
	if len(c.out.Missed) >= maxPreviewMissed {
		return
	}
	k := shape(e.Program, text)
	if c.r.Category != "" {
		k = e.Fields["Image"] + e.Fields["Change"] + e.Fields["Operation"]
	}
	if c.missed[k] {
		return
	}
	c.missed[k] = true
	c.out.Missed = append(c.out.Missed, c.example(e, text))
}

func (c *previewRun) suggest(t ruleTest) {
	if !slices.ContainsFunc(c.out.Suggested, func(x ruleTest) bool { return x.Expect == t.Expect }) && c.r.testSample(t) == (t.Expect == "match") {
		c.out.Suggested = append(c.out.Suggested, t)
	}
}

// finish turns what was collected into the answer.
func (c *previewRun) finish(ctx context.Context) error {
	out := c.out
	for _, g := range c.groups {
		out.Groups = append(out.Groups, *g)
	}
	slices.SortFunc(out.Groups, func(a, b PreviewFinding) int {
		if n := b.LastAt.Compare(a.LastAt); n != 0 {
			return n
		}
		return strings.Compare(a.HostID+"\x00"+a.Item, b.HostID+"\x00"+b.Item)
	})
	out.Findings, out.Hosts = len(out.Groups), len(c.hosts)
	out.Groups = out.Groups[:min(len(out.Groups), maxPreviewFindings)]
	if len(out.Groups) > 0 {
		g := &out.Groups[0]
		var err error
		if g.Message, err = c.message(ctx, g, c.newest[Fingerprint(SourceRules, c.r.ID, Subject{Type: SubjectHost, ID: g.HostID}, g.Item)]); err != nil {
			return err
		}
	}
	if covered := out.CoveredTo.Sub(out.CoveredFrom); covered > 0 {
		out.PerDay = int(float64(out.Findings) * float64(24*time.Hour) / float64(max(covered, time.Hour)))
	}
	if c.scans > 0 {
		c.note(noteScans, c.scans)
	}
	if c.r.Learn != nil {
		c.note(noteLearning, c.r.Learn.Days)
	}
	if c.r.Correlate != nil && hasNot(c.r.match) {
		c.note(noteRepeatExcept, 0)
	}
	has := func(codes ...string) bool {
		return slices.ContainsFunc(out.Notes, func(n PreviewNote) bool { return slices.Contains(codes, n.Code) })
	}
	switch {
	case out.Reported == 0 && has(noteNoLog, noteNoSensor, noteNoWatch):
		out.Verdict = "no_events"
	case out.Reported == 0:
		out.Verdict = "nothing"
	case out.PerDay >= tooManyPerDay:
		out.Verdict = "too_many"
	case c.r.Learn != nil:
		out.Verdict = "learning"
	default:
		out.Verdict = "fine"
	}
	c.suggestTests()
	return nil
}

func (c *previewRun) suggestTests() {
	for _, x := range c.out.Examples {
		if x.Test.Expect == "match" {
			c.suggest(x.Test)
		}
	}
	for _, x := range c.out.Missed {
		t := x.Test
		t.Expect = "clean"
		c.suggest(t)
	}
	for _, s := range slices.Clone(c.out.Suggested) {
		if s.Expect == "match" && c.r.Learn != nil {
			e := c.r.sampleEvent(s)
			if fields, ok := c.r.Match(&e); ok {
				s.Expect, s.Known = "clean", []string{fill(c.r.Learn.Value, fields)}
				c.suggest(s)
			}
		}
	}
	if c.r.Category == "" {
		program := ""
		if len(c.r.programs) > 0 {
			program = c.r.programs[0]
		}
		c.suggest(ruleTest{Expect: "clean", sample: sample{Program: orDefault(program, "cron"), Message: "an ordinary line of this program"}})
	} else {
		c.suggest(ruleTest{Expect: "clean", Event: map[string]string{"User": "nobody"}})
	}
}

func hasNot(m matcher) bool {
	switch x := m.(type) {
	case allOf:
		return slices.ContainsFunc(x, hasNot)
	case anyOf:
		return slices.ContainsFunc(x, hasNot)
	case notOf:
		return true
	}
	return false
}

// message is what a chat would get about a finding, in the language of the organization.
func (c *previewRun) message(ctx context.Context, g *PreviewFinding, o *Observation) (string, error) {
	set, err := c.p.e.store.Settings(ctx, c.org)
	if err != nil {
		return "", err
	}
	route, err := c.p.e.store.loadRouting(ctx, c.org)
	if err != nil {
		return "", err
	}
	l := notify.Lang(route.language)
	f := &Finding{RuleID: o.RuleID, Severity: o.Severity, Title: o.Title, Item: o.Item, Subject: o.Subject, Evidence: o.Evidence, Context: o.Context, FirstSeenAt: g.FirstAt, LastSeenAt: g.LastAt,
		Occurrences: int64(g.Count)}
	return notify.FindingText(notify.Event{Event: notify.EventFinding, Language: string(l), Findings: []notify.Finding{{Severity: f.Severity, Title: f.Title,
		Subject: orDefault(f.Subject.Name, f.Subject.ID), Facts: facts(l, f, nil, set.DigestTimezone), Occurrences: f.Occurrences}}}), nil
}

// ---- lines to start from ----

// RecentLine is a line of the system log that a rule can start from.
type RecentLine struct {
	At       time.Time `json:"at"`
	HostID   string    `json:"host_id"`
	HostName string    `json:"host_name"`
	Program  string    `json:"program"`
	Message  string    `json:"message"`
	// Similar is how many lines of the same shape were read with it.
	Similar int `json:"similar"`
}

const (
	recentRead = 1000
	// MaxRecentLines is how many different lines an answer has.
	MaxRecentLines = 50
)

// RecentLines finds the newest lines of the system log that contain a text, one of each shape.
func RecentLines(ctx context.Context, sc *query.Scope, text, program string, since, now time.Time) ([]RecentLine, error) {
	out := []RecentLine{}
	// Newest first is cheap only over a short time, and what somebody looks for has mostly just happened.
	for _, back := range []time.Duration{time.Hour, now.Sub(since)} {
		q := selectRecords(sc, systemLogSources)
		whereTime(q, later(now.Add(-back), since), now)
		for i, v := range []string{text, program} {
			if v != "" {
				name := "needle" + fmt.Sprint(i)
				if i == 0 {
					q.Where("positionCaseInsensitiveUTF8(body, {" + name + ":String}) > 0")
				} else {
					q.Where("(positionCaseInsensitiveUTF8(body, {" + name + ":String}) > 0 OR lower(attributes[{attr2:String}]) = lower({" + name + ":String}))")
				}
				q.Param(name, v)
			}
		}
		rows, err := sc.Query(ctx, q.OrderBy("ts DESC").Limit(recentRead))
		if err != nil {
			return nil, err
		}
		out = out[:0]
		at := map[string]int{}
		for rows.Next() {
			r, err := scanRecord(rows.Scan)
			if err != nil {
				rows.Close()
				return nil, err
			}
			e := ParseEvent(r)
			if e.Program == "" || e.Message == "" || program != "" && !strings.EqualFold(e.Program, program) || !utf8.ValidString(e.Message) {
				continue
			}
			k := shape(e.Program, e.Message)
			if i, ok := at[k]; ok {
				out[i].Similar++
				continue
			}
			if len(out) < MaxRecentLines {
				at[k] = len(out)
				out = append(out, RecentLine{At: e.At, HostID: e.HostID, HostName: e.HostName, Program: e.Program, Message: shownText(e.Message), Similar: 1})
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		if len(out) >= 10 {
			break
		}
	}
	return out, nil
}
