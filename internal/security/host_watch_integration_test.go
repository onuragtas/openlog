//go:build integration

package security

import (
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestNoticesOfTheSensor(t *testing.T) {
	e := newSensorEnv(t)
	for _, n := range []sensorevent.Notice{
		{Check: sensorevent.CheckGuarded, State: sensorevent.StateGuardedRead, Object: "/var/lib/jenkins/secrets/master.key", Reason: "cat", Detail: "was opened by /usr/bin/cat: cat --password=hunter2"},
		{Check: sensorevent.CheckLogs, State: sensorevent.StateLogShrunk, Object: "/var/log/auth.log", Reason: "emptied"},
		{Check: sensorevent.CheckKernel, State: sensorevent.StateModuleLoaded, Object: "rootkit"},
		{Check: "newer", State: "something_new", Object: "x"},
	} {
		e.send("h1", sensorevent.KindNotice, n)
	}
	e.sensorTick(10 * time.Second)
	e.want("openlog.posture-guarded-read", "h1 /var/lib/jenkins/secrets/master.key by cat x1")
	e.want("openlog.sensor-log-shrunk", "h1 /var/log/auth.log emptied x1")
	e.want("openlog.sensor-module-loaded", "h1 rootkit x1")
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, e.org); n != 3 {
		t.Fatalf("%d findings", n)
	}
	f := e.list1("openlog.posture-guarded-read", "/var/lib/jenkins/secrets/master.key by cat")
	if f.Kind != KindEvent || f.Severity != SeverityCritical || strings.Contains(f.Evidence[0].Text, "hunter2") {
		t.Fatalf("%+v", f)
	}
}

func TestConnectionsFromTheInternet(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-inbound"
	report := func(ips ...string) sensorevent.Inbound {
		x := sensorevent.Inbound{Program: "/usr/sbin/nginx", Port: 443, Addresses: len(ips), Connections: uint64(len(ips))}
		for _, ip := range ips {
			x.Sources = append(x.Sources, sensorevent.InboundSource{IP: ip, Count: 1})
		}
		return x
	}
	e.send("h1", sensorevent.KindInbound, report("203.0.113.9", "198.51.100.4"))
	e.sensorTick(10 * time.Second)
	e.want(rule) // nobody has said who is expected

	if _, err := e.s.SetInbound(e.ctx, e.org, InboundSettings{Alerts: true, Expected: []string{" 198.51.100.0/24 ", "198.51.100.0/24", "any 25"}}, Actor{}); err != nil {
		t.Fatal(err)
	}
	if x, err := e.s.Inbound(e.ctx, e.org); err != nil || !x.Alerts || strings.Join(x.Expected, "|") != "198.51.100.0/24|any 25" {
		t.Fatalf("%+v %v", x, err)
	}
	if _, err := e.s.SetInbound(e.ctx, e.org, InboundSettings{Alerts: true, Expected: []string{"example.com"}}, Actor{}); err == nil {
		t.Fatal("a name was taken for an address")
	}
	e.send("h1", sensorevent.KindInbound, report("198.51.100.4", "198.51.100.5"))
	e.sensorTick(10 * time.Second)
	e.want(rule)
	e.send("h1", sensorevent.KindInbound, report("198.51.100.4", "203.0.113.9", "203.0.113.10"))
	e.send("h1", sensorevent.KindInbound, report("203.0.113.11"))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /usr/sbin/nginx port 443 x2")
	if f := e.list1(rule, "/usr/sbin/nginx port 443"); len(f.Evidence) != 2 || !strings.Contains(f.Evidence[0].Text+f.Evidence[1].Text, "2 addresses") || strings.Contains(f.Evidence[0].Text+f.Evidence[1].Text, "198.51.100.4") {
		t.Fatalf("%+v", f.Evidence)
	}

	sc, err := e.db.Scope(e.tenant)
	e.must(err)
	x, err := e.s.Inbound(e.ctx, e.org)
	e.must(err)
	seen, err := x.Seen(e.ctx, sc, e.clock())
	e.must(err)
	if len(seen) != 1 || seen[0].UnexpectedCount != 3 || seen[0].Connections != 8 || seen[0].Program != "/usr/sbin/nginx" {
		t.Fatalf("%+v", seen)
	}
}

func TestEvidenceOfTheHostIsFoundWithItsFinding(t *testing.T) {
	e := newSensorEnv(t)
	at := e.clock()
	shell := sensorevent.Process{PID: 51, Program: "/usr/bin/bash", CommandLine: "bash -i", Parent: "/usr/sbin/php-fpm8.2", UID: 33, EUID: 33, User: "www-data", Socket: true, Count: 1}
	pack := func(pid uint32) sensorevent.Evidence {
		return sensorevent.Evidence{Trigger: "socket", Program: "/usr/bin/bash", PID: pid, Sections: []sensorevent.EvidenceSection{{Name: "tree", Lines: []string{"51 bash --password=hunter2"}}}}
	}
	e.send("h1", sensorevent.KindProcess, shell)
	e.sendAt("h1", sensorevent.KindEvidence, pack(51), at.Add(5*time.Second), at)
	e.sendAt("h1", sensorevent.KindEvidence, pack(9), at.Add(-3*time.Hour), at) // of another time
	e.sendAt("h2", sensorevent.KindEvidence, pack(8), at, at)                   // and of another host
	e.sensorTick(10 * time.Second)
	f := e.only()
	sc, err := e.db.Scope(e.tenant)
	e.must(err)
	list, err := f.HostEvidence(e.ctx, sc)
	e.must(err)
	if len(list) != 1 || list[0].PID != 51 || strings.Contains(list[0].Sections[0].Lines[0], "hunter2") {
		t.Fatalf("%+v", list)
	}
}

func TestHardeningIsKeptWithItsCheck(t *testing.T) {
	e := newSensorEnv(t)
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckHardening, Complete: true, Controls: []sensorevent.HardeningControl{{ID: "aslr", OK: true, Value: "2"}, {ID: "firewall"}},
		Items: []sensorevent.PostureItem{{State: sensorevent.StateHardening, Object: "host", Detail: "perm_shadow (mode 644)"}}})
	e.sensorTick(10 * time.Second)
	e.want("openlog.posture-hardening", "h1 hardening x1")
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckHardening, Error: "no answer"})
	e.sensorTick(10 * time.Second)
	c, err := e.s.Posture(e.ctx, e.org, "h1")
	e.must(err)
	if len(c) != 1 || len(c[0].Controls) != 2 || c[0].Controls[0].ID != "firewall" || c[0].Error == "" {
		t.Fatalf("%+v", c)
	}
}

// Files of the new categories through the whole way: the baseline, then a change.
func TestAccountsAndProgramsThroughTheStream(t *testing.T) {
	e := newSensorEnv(t)
	passwd := func(writer, sum string, l ...sensorevent.Account) sensorevent.File {
		return sensorevent.File{Path: "/etc/passwd", Type: "file", SHA256: sum, Mode: "644", Accounts: l, Writer: writer}
	}
	root := sensorevent.Account{Name: "root", Login: true}
	e.send("h1", sensorevent.KindFiles, sensorevent.Files{Category: sensorevent.CategoryAccounts, Session: 1, Seq: 1, Complete: true, Entries: []sensorevent.File{passwd("", "1", root)}})
	e.send("h1", sensorevent.KindFiles, sensorevent.Files{Category: sensorevent.CategoryPrograms, Session: 1, Seq: 2, Complete: true, Entries: []sensorevent.File{{Path: "/usr/local/bin/tool", Type: "file", SHA256: "1", Mode: "755"}}})
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-program-baseline", "h1 programs from before x1")
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, e.org); n != 1 {
		t.Fatalf("%d findings after the first look", n)
	}
	e.send("h1", sensorevent.KindFiles, sensorevent.Files{Category: sensorevent.CategoryAccounts, Session: 1, Seq: 3, Entries: []sensorevent.File{passwd(sensorevent.WriterNone, "2", root, sensorevent.Account{Name: "x", Login: true})}})
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-account-file", "h1 /etc/passwd x1")
}
