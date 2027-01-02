//go:build integration

package security

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func (e *engineEnv) preview(in PreviewInput) *PreviewResult {
	e.Helper()
	p := NewRulePreviewer(e.s, ClickHouseLogs{DB: e.db}, ClickHouseSensor{DB: e.db})
	got, err := p.Preview(e.ctx, e.org, e.tenant, in)
	e.must(err)
	if len(got.Problems) > 0 {
		e.Fatalf("%+v", got.Problems)
	}
	return got
}

func (e *engineEnv) stored() (out [5]int) {
	for i, table := range []string{"security_findings", "security_baselines", "security_learning", "security_rules", "security_rule_streams"} {
		out[i] = e.count(`SELECT count(*) FROM `+table+` WHERE org_id = $1`, e.org)
	}
	return out
}

// What the preview says is what the engine then does with the same logs.
func TestPreviewSaysWhatTheEngineDoes(t *testing.T) {
	e, other := newEngineEnv(t), newEngineEnv(t)
	now := e.clock()
	for i := range 6 {
		at := now.Add(-time.Duration(50-i) * time.Minute)
		e.log(at, "h1", "app", "login failed for bob password=hunter2")
		e.log(at, "h2", "app", "login failed for alice")
		e.log(at, "h2", "app", "login failed for ci")
		e.log(at, "h2", "app", "login failed, no name")
		other.log(at, "h9", "app", "login failed for mallory")
	}
	before := e.stored()
	got := e.preview(PreviewInput{Source: loginRule, Hours: 24}).Run
	if got.Matched != 12 || got.Reported != 12 || got.Findings != 2 || got.Hosts != 2 || got.Limit != "" || !got.CoveredFrom.Equal(got.From) || got.Verdict != "fine" {
		t.Errorf("%+v", got)
	}
	if e.stored() != before {
		t.Error("the preview stored something")
	}
	sum := 0
	for _, b := range got.Buckets {
		sum += b.Count
	}
	if sum != 12 || len(got.Examples) != 12 || len(got.Missed) == 0 {
		t.Errorf("%d in buckets, %d examples, %d missed", sum, len(got.Examples), len(got.Missed))
	}
	if all := fmt.Sprintf("%+v", got); strings.Contains(all, "hunter2") || strings.Contains(all, "mallory") {
		t.Error("a secret, or another organization's line")
	}
	if m := got.Groups[0].Message; !strings.Contains(m, got.Groups[0].Title) || !strings.Contains(m, got.Groups[0].HostName) {
		t.Errorf("message: %q", m)
	}
	var expects []string
	for _, x := range got.Suggested {
		expects = append(expects, x.Expect)
	}
	if slices.Sort(expects); !slices.Equal(expects, []string{"clean", "match"}) {
		t.Errorf("suggested: %+v", got.Suggested)
	}

	// Another organization sees its own.
	if x := other.preview(PreviewInput{Source: loginRule, Hours: 24}).Run; x.Matched != 6 || x.Groups[0].Item != "mallory" {
		t.Errorf("%+v", x)
	}

	_, err := e.s.SaveRule(e.ctx, e.org, "", loginRule, true, e.actor)
	e.must(err)
	en := e.engine("a")
	e.advance(-time.Hour) // the rule is switched on before the lines
	_, err = en.RunOnce(e.ctx)
	e.must(err)
	e.tick(en, time.Hour+time.Minute)
	var want []string
	for _, g := range got.Groups {
		want = append(want, fmt.Sprintf("%s %s x%d", g.HostID, g.Item, g.Count))
	}
	slices.Sort(want)
	e.want("custom.x", want...)
}

func TestPreviewCorrelatesAndLearns(t *testing.T) {
	e := newEngineEnv(t)
	now := e.clock()
	for i := range 8 {
		e.log(now.Add(-time.Duration(600-i)*time.Second), "h1", "app", "login failed for bob")
	}
	e.log(now.Add(-9*time.Minute), "h1", "app", "login ok for bob")
	e.log(now.Add(-9*time.Minute), "h1", "app", "login ok for alice")
	src := `title: x
id: custom.x
level: high
logsource: {product: linux, service: app}
detection:
  ok: {message|contains: 'login ok'}
  failed: {message|contains: 'login failed'}
  condition: ok
openlog:
  finding: 'In: {user}'
  item: '{user}'
  extract: ['login ok for (?P<user>\S+)']
`
	got := e.preview(PreviewInput{Source: src + "  correlate: {selection: failed, extract: ['login failed for (?P<user>\\S+)'], same: [user], count: 8, within: 10m}\n", Hours: 1}).Run
	if got.Matched != 2 || got.Reported != 1 || got.Findings != 1 || got.Groups[0].Item != "bob" {
		t.Errorf("%+v", got)
	}
	match := slices.IndexFunc(got.Suggested, func(x ruleTest) bool { return x.Expect == "match" })
	if match < 0 || got.Suggested[match].Before[0].Message != "login failed for bob" || got.Suggested[match].Before[0].Repeat != 8 {
		t.Errorf("suggested: %+v", got.Suggested)
	}
	got = e.preview(PreviewInput{Source: src + "  learn: {value: '{user}', days: 7}\n", Hours: 1}).Run
	if got.Findings != 2 || got.Verdict != "learning" && got.Verdict != "too_many" || len(got.Notes) != 1 || got.Notes[0] != (PreviewNote{noteLearning, 7}) {
		t.Errorf("%+v", got)
	}
	empty := newEngineEnv(t)
	if got = empty.preview(PreviewInput{Source: src, Hours: 168}).Run; got.Verdict != "no_events" || got.Notes[0].Code != noteNoLog {
		t.Errorf("%+v", got)
	}
	empty.log(now.Add(-time.Hour), "h1", "cron", "something else")
	if got = empty.preview(PreviewInput{Source: src, Hours: 168}).Run; got.Verdict != "nothing" || len(got.Notes) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestPreviewReadsTheNewestWhenThereIsTooMuch(t *testing.T) {
	e := newEngineEnv(t)
	now := e.clock()
	var recs []LogRecord
	line := func(at time.Time, user string) {
		recs = append(recs, LogRecord{At: at, HostID: "h1", HostName: "h1", Body: "login failed for " + user, Attributes: map[string]string{attrLogSource: "journald", attrIdentifier: "app", attrCommand: "app"}})
	}
	for i := range maxPreviewWindow + 1000 { // more in a moment than one step may hold
		line(now.Add(-3*time.Hour).Add(time.Duration(i)*time.Millisecond), "old")
	}
	line(now.Add(-time.Minute), "bob")
	e.logs(recs)
	start := time.Now()
	got := e.preview(PreviewInput{Source: loginRule, Hours: 24}).Run
	if got.Limit != "rows" || got.Matched != 1 || got.Groups[0].Item != "bob" || !got.CoveredFrom.After(now.Add(-3*time.Hour)) || got.CoveredFrom.After(now.Add(-2*time.Hour)) {
		t.Errorf("%+v", got)
	}
	if took := time.Since(start); took > previewTime {
		t.Errorf("took %s", took)
	}
}

func TestPreviewOverTheSensor(t *testing.T) {
	e := newSensorEnv(t)
	now := e.clock()
	e.sendAt("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/nmap", CommandLine: "nmap -p- 10.0.0.1", User: "bob"}, now.Add(-time.Hour), now.Add(-time.Hour))
	e.sendAt("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/ls", User: "bob"}, now.Add(-time.Hour), now.Add(-time.Hour))
	e.sendAt("h1", sensorevent.KindConnection, sensorevent.Connection{Program: "/usr/bin/curl", RemoteIP: "203.0.113.7", RemotePort: 4444, User: "bob"}, now.Add(-time.Hour), now.Add(-time.Hour))
	rule := func(category, detection, item string) PreviewInput {
		return PreviewInput{Hours: 24, Source: "title: x\nid: custom.x\nlevel: high\nlogsource: {product: linux, category: " + category + "}\ndetection:\n  s: " + detection +
			"\n  condition: s\nopenlog: {finding: 'x', item: '" + item + "'}\n"}
	}
	got := e.preview(rule(CategoryProcess, "{Image|endswith: /nmap}", "{Image}")).Run
	if got.Findings != 1 || got.Groups[0].Item != "/usr/bin/nmap" || got.Examples[0].Text != "nmap -p- 10.0.0.1" || len(got.Missed) != 1 || len(got.Suggested) != 2 {
		t.Errorf("%+v", got)
	}
	if got = e.preview(rule(CategoryConnection, "{DestinationPort: 4444}", "{Destination}")).Run; got.Findings != 1 || got.Groups[0].Item != "203.0.113.7" {
		t.Errorf("%+v", got)
	}

	// What was there before the period is no change in it.
	file := func(sha string) sensorevent.File {
		return sensorevent.File{Path: "/etc/cron.d/x", Type: "file", SHA256: sha, Mode: "0644"}
	}
	report := func(seq int64, complete bool, at time.Time, f sensorevent.File) {
		e.sendAt("h1", sensorevent.KindFiles, sensorevent.Files{Category: sensorevent.CategoryCron, Session: 1, Seq: seq, Complete: complete, Entries: []sensorevent.File{f}}, at, at)
	}
	report(1, true, now.Add(-72*time.Hour), file("a"))
	report(2, false, now.Add(-30*time.Hour), file("b"))
	report(3, false, now.Add(-time.Hour), file("c"))
	got = e.preview(rule(CategoryFile, "{TargetFilename|startswith: /etc/cron}", "{TargetFilename}")).Run
	if got.Reported != 1 || got.Examples[0].Fields["Change"] != ChangeModified || len(got.Notes) != 0 {
		t.Errorf("%+v", got)
	}
	e.sendAt("h2", sensorevent.KindFiles, sensorevent.Files{Category: sensorevent.CategoryCron, Session: 1, Seq: 9, Entries: []sensorevent.File{file("z")}}, now.Add(-time.Hour), now.Add(-time.Hour))
	if got = e.preview(rule(CategoryFile, "{TargetFilename|startswith: /etc/cron}", "{TargetFilename}")).Run; got.Reported != 1 || got.Notes[0] != (PreviewNote{noteFiles, 1}) {
		t.Errorf("%+v", got)
	}
	if got = e.preview(rule(CategoryDatabase, "{Operation: read}", "{Table}")).Run; got.Verdict != "no_events" || got.Notes[0].Code != noteNoWatch {
		t.Errorf("%+v", got)
	}
}

func TestRecentLinesAreOneOfEachShape(t *testing.T) {
	e, other := newEngineEnv(t), newEngineEnv(t)
	now := e.clock()
	for i := range 30 {
		e.log(now.Add(-time.Duration(i+1)*time.Second), "h1", "sshd", accepted("bob", fmt.Sprintf("203.0.113.%d", i+1)))
	}
	e.log(now.Add(-time.Hour-time.Minute), "h1", "app", "token=abcdef123456 refused")
	other.log(now.Add(-time.Second), "h9", "sshd", "other "+uuid.NewString())
	sc, err := e.db.Scope(e.tenant)
	e.must(err)
	got, err := RecentLines(e.ctx, sc, "", "", now.Add(-24*time.Hour), now)
	e.must(err)
	if len(got) != 2 || got[0].Similar != 30 || !strings.Contains(got[0].Message, "203.0.113.1 ") || got[1].Message != "token=*** refused" {
		t.Errorf("%+v", got)
	}
	if got, err = RecentLines(e.ctx, sc, "REFUSED", "App", now.Add(-24*time.Hour), now); err != nil || len(got) != 1 || got[0].Program != "app" {
		t.Errorf("%v %+v", err, got)
	}
}
