//go:build integration

package security

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	ruleSSH  = "openlog.ssh-login-new-source"
	ruleSudo = "openlog.sudo-new-user"
)

func sudoLine(user, command string) string {
	return "   " + user + " : TTY=pts/0 ; PWD=/home/" + user + " ; USER=root ; COMMAND=" + command
}

func (e *engineEnv) agent(host string) {
	e.Helper()
	e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, last_sync_at) VALUES ($1, $2, $2 || '-name', $3)
		ON CONFLICT (org_id, host_id) DO UPDATE SET last_sync_at = EXCLUDED.last_sync_at`, e.org, host, e.clock())
}

func (e *engineEnv) learning() *Learning {
	e.Helper()
	l, err := e.s.Learning(e.ctx, e.org, "")
	e.must(err)
	return l
}

func (l *Learning) rule(id string) LearningRule {
	for _, r := range l.Rules {
		if r.RuleID == id {
			return r
		}
	}
	return LearningRule{}
}

func (e *engineEnv) learned(rule string) []string {
	e.Helper()
	l, total, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: rule})
	e.must(err)
	if total != len(l) {
		e.Fatalf("total %d, %d entries", total, len(l))
	}
	out := []string{}
	for _, x := range l {
		out = append(out, fmt.Sprintf("%s %s%s>%s x%d", x.HostID, x.User, map[bool]string{true: "@" + x.Source}[x.Source != ""], x.Target, x.Occurrences))
	}
	slices.Sort(out)
	return out
}

func (e *engineEnv) expect(x Expected) Expected {
	e.Helper()
	if x.Reason == "" {
		x.Reason = "known"
	}
	res, err := e.s.AddExpected(e.ctx, e.org, []Expected{x}, "", e.actor)
	e.must(err)
	return res.Entries[0]
}

func (e *engineEnv) openItems(rule string) []string {
	e.Helper()
	l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule, Limit: 200, Statuses: []string{StatusOpen}})
	e.must(err)
	out := []string{}
	for _, f := range l {
		out = append(out, f.Subject.ID+" "+f.Item)
	}
	slices.Sort(out)
	return out
}

func (e *engineEnv) wantStillOpen(rule string, items ...string) {
	e.Helper()
	if got := e.openItems(rule); !slices.Equal(got, items) && len(got)+len(items) > 0 {
		e.Fatalf("%s: open %q, want %q", rule, got, items)
	}
}

// The case this was built for: somebody logs in and runs sudo in the first week. First the product has to say why it is silent, then, in strict mode, the
// same lines have to reach a channel at once.
func TestALoginInTheFirstWeekIsExplainedAndInStrictModeReported(t *testing.T) {
	e := newEngineEnv(t)
	tg := e.channel("telegram")
	e.useChannels(tg)
	en := e.engine("a")
	e.agent("h1")
	e.agent("quiet")
	e.tick(en, 0)
	login := func() {
		at := e.clock().Add(5 * time.Second)
		e.log(at, "h1", "sshd", accepted("onur", "192.0.2.10"))
		e.log(at.Add(time.Second), "h1", "sudo", sudoLine("onur", "/usr/bin/apt-get update"))
	}
	login()
	e.tick(en, time.Minute)
	e.tell()
	e.want(ruleSSH)
	e.want(ruleSudo)
	l := e.learning()
	for _, id := range []string{ruleSSH, ruleSudo} {
		r := l.rule(id)
		if r.Learning != 1 || r.Learned != 0 || r.Strict || !r.Reports || r.LastUntil == nil || r.LastUntil.Sub(e.clock()) < 6*24*time.Hour {
			t.Fatalf("%+v", r)
		}
	}
	if !l.rule(RuleOutbound).Reports || l.rule(RuleNewPort).Days != 7 || !slices.ContainsFunc(l.Immediate, func(v RuleView) bool { return v.ID == "openlog.ssh-password-login" }) || len(l.Immediate) < 20 {
		t.Fatalf("%+v", l.Immediate)
	}
	if len(l.WithoutLog) != 1 || l.WithoutLog[0].HostID != "quiet" || len(l.Hosts) != 1 || l.Hosts[0].HostName != "h1-name" {
		t.Fatalf("hosts %+v, without a log %+v", l.Hosts, l.WithoutLog)
	}
	if got := append(e.learned(ruleSSH), e.learned(ruleSudo)...); !slices.Equal(got, []string{"h1 onur@192.0.2.10> x1", "h1 onur>root x1"}) {
		t.Fatalf("%q", got)
	}
	note, err := e.s.LearningNote(e.ctx, e.org, "UTC", notify.LangEN)
	e.must(err)
	if !strings.HasPrefix(note, "Still learning until "+l.rule(ruleSSH).LastUntil.UTC().Format("2006-01-02")) {
		t.Fatal(note)
	}

	e.must(e.s.SetRuleStrict(e.ctx, e.org, ruleSSH, true, "", e.actor))
	e.must(e.s.SetRuleStrict(e.ctx, e.org, ruleSudo, true, SeverityHigh, e.actor))
	e.advance(time.Minute)
	day := e.clock().Add(5 * time.Second).Format(time.DateOnly)
	login()
	e.tick(en, time.Minute)
	e.want(ruleSSH, "h1 onur from 192.0.2.10 on "+day+" x1")
	e.want(ruleSudo, "h1 onur as root on "+day+" x1")
	e.advance(2 * time.Minute)
	e.tell()
	if n := e.count(`SELECT count(*) FROM alert_notifications WHERE org_id = $1 AND kind = 'finding' AND payload::text LIKE '%SSH login that is not expected: onur from 192.0.2.10%'
		AND payload::text LIKE '%Unexpected use of sudo: onur as root%' AND payload::text LIKE '%apt-get update%'`, e.org); n != 1 {
		t.Fatalf("%d messages about the login and the command, want one", n)
	}
	if note, _ := e.s.LearningNote(e.ctx, e.org, "UTC", notify.LangEN); note != "" {
		t.Fatalf("a strict rule does not learn: %s", note)
	}
}

func TestStrictModeIsOneFindingADayAndExpectedOnesAreSilent(t *testing.T) {
	e := newEngineEnv(t)
	e.now = time.Now().UTC().Truncate(24 * time.Hour).Add(-36 * time.Hour) // noon, so that the days are where the test thinks
	en := e.engine("a")
	e.tick(en, 0)
	e.must(e.s.SetRuleStrict(e.ctx, e.org, ruleSudo, true, "", e.actor))
	run := func(user, command string) {
		e.log(e.clock().Add(5*time.Second), "h1", "sudo", sudoLine(user, command))
		e.tick(e.engine("b"), time.Minute)
	}
	day := func() string { return e.clock().Format(time.DateOnly) }
	first := day()
	run("ci", "/usr/bin/apt-get update")
	run("ci", "/usr/bin/apt-get upgrade")
	e.want(ruleSudo, "h1 ci as root on "+first+" x2")
	f := e.only()
	_, err := e.s.SetStatus(e.ctx, e.org, []string{f.ID}, StatusResolved, "", e.actor)
	e.must(err)
	run("ci", "/usr/bin/apt-get update")
	e.wantStillOpen(ruleSudo) // the same thing on the same day
	e.tick(en, 24*time.Hour)
	second := day()
	run("ci", "/usr/bin/apt-get update")
	run("ci", "/usr/bin/id")
	e.wantStillOpen(ruleSudo, "h1 ci as root on "+second)

	// An entry for one command does not close a finding that holds another; the finding somebody was looking at is closed.
	if x := e.find(ruleSudo, second).Expectable(); x == nil || x.Kind != ExpectSudo || x.User != "ci" || x.Target != "root" || x.Command != "/usr/bin/id" || x.HostID != "h1" {
		t.Fatalf("%+v", x)
	}
	apt := Expected{Kind: ExpectSudo, User: "ci", Target: "root", Command: "/usr/bin/apt-get *", HostID: "h1", Reason: "the nightly update"}
	res, err := e.s.AddExpected(e.ctx, e.org, []Expected{apt}, "", e.actor)
	e.must(err)
	if res.Closed != 0 {
		t.Fatalf("%d closed", res.Closed)
	}
	all := Expected{Kind: ExpectSudo, User: "ci", HostID: "h1", Reason: "configuration management"}
	res, err = e.s.AddExpected(e.ctx, e.org, []Expected{all}, e.find(ruleSudo, second).ID, e.actor)
	e.must(err)
	if res.Closed != 1 || res.Entries[0].CreatedBy != e.actor.Email {
		t.Fatalf("%+v", res)
	}
	e.tick(en, 24*time.Hour)
	third := day()
	run("ci", "/usr/bin/id")
	run("eve", "/usr/bin/id")
	e.wantStillOpen(ruleSudo, "h1 eve as root on "+third)
	list, _, err := e.s.ListExpected(e.ctx, e.org, ExpectSudo, false, 50, 0)
	e.must(err)
	if len(list) != 2 || !slices.ContainsFunc(list, func(x Expected) bool { return x.Command == "" && x.LastUsedAt != nil }) {
		t.Fatalf("%+v", list)
	}
	// Once it is no longer expected, the next one is reported, and what was expected at its time stays so however often it is read.
	e.must(e.s.EndExpected(e.ctx, e.org, res.Entries[0].ID, e.actor))
	if !errors.Is(e.s.EndExpected(e.ctx, e.org, res.Entries[0].ID, e.actor), ErrNotFound) {
		t.Fatal("ended twice")
	}
	e.exec(`UPDATE security_rule_streams SET cursor_at = cursor_at - interval '1 hour', last_full_sweep_at = NULL WHERE org_id = $1`, e.org)
	e.exec(`DELETE FROM security_scan_buckets WHERE org_id = $1`, e.org)
	e.tick(e.engine("c"), time.Minute)
	e.wantStillOpen(ruleSudo, "h1 eve as root on "+third)
	run("ci", "/usr/bin/apt-get update") // still expected by the other entry
	e.wantStillOpen(ruleSudo, "h1 eve as root on "+third)
	run("ci", "/usr/bin/id")
	e.wantStillOpen(ruleSudo, "h1 ci as root on "+third, "h1 eve as root on "+third)
}

func (e *engineEnv) find(rule, text string) *Finding {
	e.Helper()
	l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule, Query: text, Statuses: []string{StatusOpen}})
	e.must(err)
	if len(l) != 1 {
		e.Fatalf("%d findings with %q", len(l), text)
	}
	f, err := e.s.Get(e.ctx, e.org, l[0].ID)
	e.must(err)
	return f
}

func TestEndingTheLearningCountsForWhatHadBegun(t *testing.T) {
	e := newEngineEnv(t)
	en := e.engine("a")
	e.tick(en, 0)
	ssh := func(at time.Time, host, user, ip string) { e.log(at, host, "sshd", accepted(user, ip)) }
	ssh(e.clock().Add(5*time.Second), "h1", "ada", "192.0.2.1")
	ssh(e.clock().Add(5*time.Second), "h2", "ada", "192.0.2.1")
	e.tick(en, time.Minute)
	before := e.clock()
	e.tick(en, 10*time.Minute)
	if !errors.Is(e.s.EndLearning(e.ctx, e.org, "", "nope", e.actor), ErrNotFound) || e.s.EndLearning(e.ctx, e.org, "openlog.sudo-refused", "", e.actor) == nil {
		t.Fatal("ended what does not learn")
	}
	e.must(e.s.EndLearning(e.ctx, e.org, ruleSSH, "h1", e.actor))
	if r := e.learning().rule(ruleSSH); r.Learning != 1 || r.Learned != 1 {
		t.Fatalf("%+v", r)
	}
	e.advance(time.Minute)
	at := e.clock().Add(5 * time.Second)
	ssh(at, "h1", "ada", "192.0.2.1")
	ssh(at, "h1", "ada", "198.51.100.7")
	ssh(at, "h2", "ada", "198.51.100.7") // still learns
	ssh(before, "h1", "ada", "203.0.113.5")
	e.tick(en, time.Minute)
	e.tick(e.engine("b"), 6*time.Minute) // finds the late one, which is from while h1 was learning
	e.want(ruleSSH, "h1 ada from 198.51.100.7 x1")

	e.must(e.s.EndLearning(e.ctx, e.org, "", "", e.actor))
	e.advance(time.Minute)
	at = e.clock().Add(5 * time.Second)
	ssh(at, "h2", "ada", "203.0.113.9")
	ssh(at, "h3", "ada", "203.0.113.9") // a host that did not exist when the learning was ended
	e.tick(en, time.Minute)
	for range 3 { // another process, overlapping windows, everything once more
		e.exec(`UPDATE security_rule_streams SET cursor_at = cursor_at - interval '10 minutes' WHERE org_id = $1`, e.org)
		e.tick(e.engine("c"), time.Minute)
	}
	e.want(ruleSSH, "h1 ada from 198.51.100.7 x1", "h2 ada from 203.0.113.9 x1")
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.learning.end' AND actor_user_id = $2`, e.org, e.user); n != 2 {
		t.Fatalf("%d audit entries", n)
	}
}

func TestWhatAPersonRemovesIsNewAgain(t *testing.T) {
	e := newEngineEnv(t)
	en := e.engine("a")
	e.tick(en, 0)
	ssh := func(user string) {
		e.log(e.clock().Add(5*time.Second), "h1", "sshd", accepted(user, "192.0.2.1"))
		e.tick(en, time.Minute)
	}
	ssh("ada")
	ssh("ada")
	ssh("bob")
	// What an older version learned has no user.
	e.exec(`INSERT INTO security_baselines (org_id, rule_id, host_id, value, first_seen, last_seen) VALUES ($1, $2, 'h9', '192.0.2.99', $3, $3)`, e.org, ruleSSH, e.clock())
	if got := e.learned(ruleSSH); !slices.Equal(got, []string{"h1 ada@192.0.2.1> x2", "h1 bob@192.0.2.1> x1", "h9 @192.0.2.99> x0"}) {
		t.Fatalf("%q", got)
	}
	remove := func(user string) {
		l, _, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: ruleSSH, HostID: "h1"})
		e.must(err)
		i := slices.IndexFunc(l, func(x Learned) bool { return x.User == user })
		n, err := e.s.ForgetLearned(e.ctx, e.org, []string{l[i].ID}, e.actor)
		e.must(err)
		if n != 1 {
			t.Fatalf("removed %d", n)
		}
	}
	remove("ada")
	if got := e.learned(ruleSSH); !slices.Equal(got, []string{"h1 bob@192.0.2.1> x1", "h9 @192.0.2.99> x0"}) {
		t.Fatalf("%q", got)
	}
	e.advance(time.Minute)
	ssh("bob") // still known
	e.want(ruleSSH)
	ssh("ada") // although the host still learns
	e.want(ruleSSH, "h1 ada from 192.0.2.1 x1")
	ssh("ada")
	e.want(ruleSSH, "h1 ada from 192.0.2.1 x2")
	// Everything read once more: the logins from before the removal are not part of it.
	e.exec(`UPDATE security_rule_streams SET cursor_at = cursor_at - interval '1 hour' WHERE org_id = $1`, e.org)
	e.tick(en, time.Minute)
	e.want(ruleSSH, "h1 ada from 192.0.2.1 x2")
	if got := e.learned(ruleSSH); !slices.Equal(got, []string{"h1 ada@192.0.2.1> x4", "h1 bob@192.0.2.1> x2", "h9 @192.0.2.99> x0"}) {
		t.Fatalf("%q", got)
	}
	// With the last one behind it the address is unknown to everybody.
	remove("ada")
	remove("bob")
	e.advance(time.Minute)
	ssh("carol")
	e.want(ruleSSH, "h1 ada from 192.0.2.1 x2", "h1 carol from 192.0.2.1 x1")
	if _, err := e.s.ForgetLearned(e.ctx, e.org, []string{"nonsense"}, e.actor); err == nil {
		t.Fatal("an unknown entry was removed")
	}
}

func TestAnExpectedLoginTeachesNothingAndCanEndByItself(t *testing.T) {
	e := newEngineEnv(t)
	en := e.engine("a")
	e.tick(en, 0)
	ssh := func(user, ip string) {
		e.log(e.clock().Add(5*time.Second), "h1", "sshd", accepted(user, ip))
		e.tick(en, time.Minute)
	}
	ssh("ada", "192.0.2.1") // learned before it was expected
	until := e.clock().Add(24 * time.Hour)
	x := e.expect(Expected{Kind: ExpectSSH, User: "ada", Network: "192.0.2.0/24", ExpiresAt: &until})
	ssh("ada", "192.0.2.1")
	ssh("ada", "192.0.2.2")
	if got := e.learned(ruleSSH); !slices.Equal(got, []string{"h1 ada@192.0.2.1> x1"}) {
		t.Fatalf("%q", got)
	}
	// The same entry again only moves its end.
	if y := e.expect(Expected{Kind: ExpectSSH, User: "ada", Network: "192.0.2.9/24", ExpiresAt: &until}); y.ID != x.ID {
		t.Fatal("a second entry about the same")
	}
	e.tick(en, 25*time.Hour)
	ssh("ada", "192.0.2.1")
	ssh("ada", "192.0.2.2")
	ssh("ada", "192.0.2.2")
	ssh("ada", "198.51.100.1") // the host learns
	e.want(ruleSSH, "h1 ada from 192.0.2.1 x1", "h1 ada from 192.0.2.2 x2")
	ended, _, err := e.s.ListExpected(e.ctx, e.org, "", true, 50, 0)
	e.must(err)
	if len(ended) != 1 || ended[0].ID != x.ID {
		t.Fatalf("%+v", ended)
	}
	// Adding it again closes what it covers.
	res, err := e.s.AddExpected(e.ctx, e.org, []Expected{{Kind: ExpectSSH, Network: "192.0.2.0/24", Reason: "office"}}, "", e.actor)
	e.must(err)
	if res.Closed != 2 {
		t.Fatalf("closed %d", res.Closed)
	}
	e.wantStillOpen(ruleSSH)
}

func TestImportOfExpectedLogins(t *testing.T) {
	e := newEngineEnv(t)
	e.agent("h1")
	e.agent("h2")
	e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name) VALUES ($1, 'h3', 'H2-NAME')`, e.org)
	list, bad, err := e.s.ParseExpected(e.ctx, e.org, "user,network,host\r\n# the office\nada, 192.0.2.0/24, H1-name\n*;198.51.100.7;*\nbob 203.0.113.0/24\n\"ada\",192.0.2.1/24,h1\n"+
		"eve,office,h1\neve,192.0.2.1,nowhere\neve,192.0.2.1,h2-name\n*,*,h1\njustone\n")
	e.must(err)
	var got []string
	for _, x := range list {
		got = append(got, x.User+"|"+x.Network+"|"+x.HostID)
	}
	if !slices.Equal(got, []string{"ada|192.0.2.0/24|h1", "|198.51.100.7|", "bob|203.0.113.0/24|"}) {
		t.Fatalf("%q", got)
	}
	var lines []int
	for _, b := range bad {
		lines = append(lines, b.Line)
	}
	if !slices.Equal(lines, []int{7, 8, 9, 10, 11}) {
		t.Fatalf("%+v", bad)
	}
}

func TestTheThresholdOfTheOrganization(t *testing.T) {
	e := newEnv(t)
	e.useChannels(e.channel("telegram"))
	set := func(sev string) {
		x, err := e.s.Settings(e.ctx, e.org)
		e.must(err)
		x.NotifySeverity = sev
		x, err = e.s.UpdateSettings(e.ctx, e.org, *x, e.actor)
		e.must(err)
		if sev != "" && x.NotifySeverity != sev {
			t.Fatalf("%+v", x)
		}
	}
	send := func(item, sev string) int {
		n := e.sent("finding")
		e.observe(e.event(item, item, sev))
		e.advance(2 * time.Minute)
		e.tell()
		return e.sent("finding") - n
	}
	if send("a", SeverityMedium) != 0 || send("b", SeverityHigh) != 1 {
		t.Fatal("the default is high")
	}
	set(SeverityMedium)
	set("") // an older console
	if send("c", SeverityMedium) != 1 || send("d", SeverityLow) != 0 {
		t.Fatal("medium was chosen")
	}
	set(SeverityCritical)
	if send("e", SeverityHigh) != 0 {
		t.Fatal("critical was chosen")
	}
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND digest_pending_since IS NOT NULL`, e.org); n != 3 {
		t.Fatalf("%d wait for the digest, want 3", n)
	}
}

func TestTheDigestSaysWhatStillLearns(t *testing.T) {
	e := newEngineEnv(t)
	e.useChannels(e.channel("email"))
	en := e.engine("a")
	e.tick(en, 0)
	e.log(e.clock().Add(5*time.Second), "h1", "sshd", accepted("ada", "192.0.2.1"))
	e.tick(en, time.Minute)
	e.observe(e.event("x", "x", SeverityLow))
	e.advance(25 * time.Hour)
	e.must(e.s.SendDigests(e.ctx))
	if n := e.count(`SELECT count(*) FROM alert_notifications WHERE org_id = $1 AND payload::text LIKE '%Still learning until %, on up to 1 hosts: %These rules report nothing new before that%'`, e.org); n != 1 {
		t.Fatalf("%d digests say it", n)
	}
}

func TestEndingTheLearningOfConnections(t *testing.T) {
	e := newSensorEnv(t)
	conn := func(ip string) {
		e.send("h1", sensorevent.KindConnection, sensorevent.Connection{Program: "/opt/app/server", RemoteIP: ip, RemotePort: 443, Count: 3})
	}
	e.send("h1", sensorevent.KindStatus, sensorevent.Status{Files: true, Processes: true, Connections: true})
	conn("203.0.113.7")
	e.must(e.s.SetOutboundAlerts(e.ctx, e.org, true, false, e.actor))
	e.sensorTick(10 * time.Second)
	e.sensorTick(10 * time.Second)
	l, _, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: RuleOutbound})
	e.must(err)
	if len(l) != 1 || l[0].Occurrences != 3 || l[0].Expected || l[0].Program != "/opt/app/server" {
		t.Fatalf("%+v", l)
	}
	if r := e.learning().rule(RuleOutbound); r.Learning != 1 || !r.Reports {
		t.Fatalf("%+v", r)
	}
	e.must(e.s.EndLearning(e.ctx, e.org, RuleOutbound, "", e.actor))
	e.must(e.s.DecideOutbound(e.ctx, e.org, []OutboundRule{{Program: "/opt/app/server", Destination: "203.0.113.7", Port: 443, Decision: OutboundAllow}}, e.actor))
	e.sensorTick(10 * time.Second)
	e.want(RuleOutbound) // what was seen while it learned is not judged afterwards
	conn("203.0.113.7")
	conn("198.51.100.66")
	e.sensorTick(10 * time.Second)
	e.want(RuleOutbound, "h1 /opt/app/server to 198.51.100.66:443 x1")
	o, err := e.s.Outbound(e.ctx, e.org)
	e.must(err)
	if o.Learning != 0 || o.LearnedHosts != 1 || len(o.Proposals) != 1 {
		t.Fatalf("%+v", o)
	}
	n, err := e.s.ForgetLearned(e.ctx, e.org, []string{l[0].ID}, e.actor)
	e.must(err)
	if n != 1 {
		t.Fatal("not removed")
	}
}
