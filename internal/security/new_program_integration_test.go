//go:build integration

package security

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Rules of D-193.

func (e *sensorEnv) ran(user, program string) {
	e.Helper()
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: program, Parent: "/usr/bin/bash", User: user, LoginUser: user, StartedBy: sensorevent.StartedByPerson, CommandLine: program, Count: 1})
}

func TestTheFirstProgramOfAPerson(t *testing.T) {
	e := newSensorEnv(t)
	status := func() {
		e.send("h1", sensorevent.KindStatus, sensorevent.Status{Version: "1", Files: true, Processes: true, Connections: true, Attach: true, Sessions: true})
	}
	// An older sensor says nothing about who started a program: nothing is learned, and nothing begins.
	e.send("h1", sensorevent.KindStatus, sensorevent.Status{Version: "0", Files: true, Processes: true, Connections: true})
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/nmap", User: "alice", LoginUser: "alice", Count: 1})
	e.sensorTick(time.Minute)
	if r := e.learning().rule(RuleNewProgram); r.Days != 14 || r.Learning+r.Learned != 0 {
		t.Fatalf("%+v", r)
	}

	status()
	e.ran("alice", "/usr/bin/ls")
	e.ran("alice", "/opt/shop-1.2.3/bin/tool")
	e.ran("bob", "/usr/bin/nmap")
	e.sensorTick(time.Minute)
	if r := e.learning().rule(RuleNewProgram); r.Learning != 1 || !r.Reports {
		t.Fatalf("%+v", r)
	}
	e.want(RuleNewProgram)
	e.advance(13 * 24 * time.Hour)
	e.ran("alice", "/usr/bin/vim")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram)
	e.advance(2 * 24 * time.Hour)
	if r := e.learning().rule(RuleNewProgram); r.Learned != 1 {
		t.Fatalf("%+v", r)
	}

	// Known, or an update of something known, or not a person, or not on the host.
	e.ran("alice", "/usr/bin/ls")
	e.ran("alice", "/opt/shop-1.3.0/bin/tool")
	e.ran("alice", "/tmp/go-build1/main")
	e.ran("jenkins", "/usr/bin/git")
	for _, p := range []sensorevent.Process{{StartedBy: sensorevent.StartedByJob}, {StartedBy: sensorevent.StartedByPackage}, {}, {StartedBy: sensorevent.StartedByPerson, Container: true}} {
		p.Program, p.User, p.LoginUser, p.Count = "/usr/bin/never-seen", "root", "alice", 1
		e.send("h1", sensorevent.KindProcess, p)
	}
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram)

	// Many new programs of one person are one finding. What bob knows is new to alice.
	for _, p := range []string{"/usr/bin/nmap", "/usr/bin/gcc", "/usr/bin/tcpdump"} {
		e.ran("alice", p)
	}
	e.advance(time.Second)
	e.ran("alice", "/usr/bin/nmap")
	e.ran("bob", "/usr/bin/nmap")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 alice x3")
	if n := e.count(`SELECT count(*) FROM security_findings f WHERE org_id = $1 AND rule_id = $2 AND severity = 'low' AND jsonb_array_length(evidence) = 3
		AND links = '{}' AND NOT EXISTS (SELECT 1 FROM security_attack_findings m WHERE m.finding_id = f.id)`, e.org, RuleNewProgram); n != 1 {
		t.Fatal("not a finding for the digest with three samples that is no part of an attack")
	}
	// Read again by another process: the same.
	e.en = e.newEngine()
	e.exec(`UPDATE security_sensor_streams SET cursor_at = cursor_at - interval '1 hour' WHERE org_id = $1`, e.org)
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 alice x3")

	// The learning page has it, and what is removed there is new the next time.
	l, total, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: RuleNewProgram, Query: "nmap"})
	e.must(err)
	i := slices.IndexFunc(l, func(x Learned) bool { return x.User == "alice" })
	if total != 2 || i < 0 || l[i].Value != "alice: /usr/bin/nmap" || l[i].Program != "/usr/bin/nmap" || !l[i].Reported {
		t.Fatalf("%d %+v", total, l)
	}
	n, err := e.s.ForgetLearned(e.ctx, e.org, []string{l[i].ID}, e.actor)
	e.must(err)
	if n != 1 {
		t.Fatal(n)
	}
	e.advance(time.Minute)
	e.ran("alice", "/usr/bin/nmap")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 alice x4")

	// Switched on again it learns again.
	e.must(e.s.SetRuleEnabled(e.ctx, e.org, RuleNewProgram, false, e.actor))
	e.must(e.s.SetRuleEnabled(e.ctx, e.org, RuleNewProgram, true, e.actor))
	e.ran("alice", "/usr/bin/socat")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 alice x4")
	// Until a person ends it.
	e.must(e.s.EndLearning(e.ctx, e.org, RuleNewProgram, "h1", e.actor))
	e.advance(time.Minute)
	e.ran("alice", "/usr/bin/masscan")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 alice x5")

	e.must(e.s.ForgetSensor(e.ctx, e.org, "h1", e.actor))
	if n := e.count(`SELECT count(*) FROM security_baselines WHERE org_id = $1`, e.org); n != 0 {
		t.Errorf("%d programs of a sensor that was forgotten", n)
	}
}

// Somebody with endless new programs is one entry, and then silence.
func TestTheProgramsOfAPersonAreBounded(t *testing.T) {
	e := newSensorEnv(t)
	name := func(i int) string {
		return "/usr/bin/p" + strings.NewReplacer("0", "a", "1", "b", "2", "c", "3", "d", "4", "e", "5", "f", "6", "g", "7", "h", "8", "i", "9", "j").Replace(fmt.Sprint(i))
	}
	for i := range maxPersonPrograms + 20 {
		e.ran("alice", name(i))
	}
	e.sensorTick(time.Minute)
	if n := e.count(`SELECT count(*) FROM security_baselines WHERE org_id = $1`, e.org); n != maxPersonPrograms+1 {
		t.Fatalf("%d programs", n)
	}
	e.advance(15 * 24 * time.Hour)
	e.ran("alice", "/usr/bin/nmap")
	e.ran("carol", "/usr/bin/nmap")
	e.sensorTick(time.Minute)
	e.want(RuleNewProgram, "h1 carol x1")
}

func TestAttachingAndCIAccounts(t *testing.T) {
	e := newSensorEnv(t)
	e.send("h1", sensorevent.KindAttach, sensorevent.Attach{PID: 7, Program: "/usr/bin/python3.12", CommandLine: "python3 dump.py", User: "root", TargetPID: 800, TargetProgram: "/usr/sbin/sshd", TargetUser: "root", Count: 1})
	e.send("h1", sensorevent.KindAttach, sensorevent.Attach{PID: 8, Program: "/usr/bin/gdb", User: "alice", LoginUser: "alice", TargetPID: 801, TargetProgram: "/home/alice/server", TargetUser: "alice", SameSession: true, Count: 1})
	curl := sensorevent.Process{Program: "/usr/bin/curl", Parent: "/usr/bin/java", User: "jenkins", CommandLine: "curl http://203.0.113.9/x", Count: 1}
	for _, dir := range []string{"", "/var/lib/jenkins/workspace/shop", "/var/lib/jenkins"} {
		curl.Directory = dir
		e.send("h1", sensorevent.KindProcess, curl)
	}
	curl.LoginUser = "alice"
	e.send("h1", sensorevent.KindProcess, curl)
	e.sensorTick(time.Minute)
	e.want("openlog.sensor-ptrace", "h1 root: /usr/bin/python3.12 to /usr/sbin/sshd x1")
	e.want("openlog.sensor-ci-account-command", "h1 jenkins: /usr/bin/curl from /usr/bin/java x1")
	_, err := e.en.RunOnce(e.ctx)
	e.must(err)
	states, _, err := e.s.ComplianceStates(e.ctx, e.org, true)
	e.must(err)
	if s := states["rule:openlog.sensor-ptrace"]; s.Active || s.Reason != IdleNoData {
		t.Errorf("no sensor says that it sees this: %+v", s)
	}
}
