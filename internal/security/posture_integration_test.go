//go:build integration

package security

import (
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func databases(objects ...string) sensorevent.Posture {
	p := sensorevent.Posture{Check: sensorevent.CheckDatabases, Complete: true}
	for _, o := range objects {
		p.Items = append(p.Items, sensorevent.PostureItem{State: sensorevent.StateDatabaseExposed, Object: o, Detail: o + " asks for no password"})
	}
	return p
}

func (e *sensorEnv) postureOpen(rule string) (n int) {
	return int(e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status <> 'resolved'`, e.org, rule))
}

func TestPostureFindingsCloseWhenACompleteResultNoLongerHasThem(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.posture-database-exposed"
	e.send("h1", sensorevent.KindPosture, databases("Redis", "MongoDB"))
	e.send("h2", sensorevent.KindPosture, databases("Redis"))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 MongoDB x1", "h1 Redis x1", "h2 Redis x1")
	if f := e.list1(rule, "MongoDB"); f.Kind != KindState || f.Severity != SeverityCritical || f.HostVerified == nil || !*f.HostVerified || f.Evidence[0].Text != "MongoDB asks for no password" {
		t.Fatalf("%+v", f)
	}

	// A check that did not run, one that is silent and a result of another check say nothing about them.
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckDatabases, Error: "no answer"})
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckSSH, Complete: true})
	e.sensorTick(10 * time.Second)
	if n := e.postureOpen(rule); n != 3 {
		t.Fatalf("%d open after a check that did not run", n)
	}
	checks, err := e.s.Posture(e.ctx, e.org, "h1")
	e.must(err)
	if len(checks) != 2 || checks[0].Check != sensorevent.CheckDatabases || checks[0].Error != "no answer" || checks[0].CompleteAt == nil || checks[0].Open != 2 || checks[1].Open != 0 {
		t.Fatalf("%+v", checks)
	}

	// Seen again: the finding says when, and the same words are not piled up.
	e.send("h1", sensorevent.KindPosture, databases("Redis"))
	e.sensorTick(time.Hour)
	if n := e.postureOpen(rule); n != 2 {
		t.Fatalf("%d open", n)
	}
	if f := e.list1(rule, "MongoDB"); f.Status != StatusResolved || f.ResolveReason != "fixed" {
		t.Fatalf("%s %s", f.Status, f.ResolveReason)
	}
	f, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule, Statuses: []string{StatusOpen}, SubjectID: "h1"})
	e.must(err)
	if len(f) != 1 || len(f[0].Evidence) != 1 || !f[0].LastSeenAt.After(f[0].FirstSeenAt) {
		t.Fatalf("%+v", f)
	}

	// An old result that is read again, or comes late, changes nothing.
	e.sendAt("h1", sensorevent.KindPosture, databases("Redis", "MongoDB"), e.clock().Add(-3*time.Hour), e.clock().Add(-2*time.Hour))
	e.en = e.newEngine()
	e.exec(`UPDATE security_sensor_streams SET cursor_at = cursor_at - interval '3 hours' WHERE org_id = $1`, e.org)
	e.sensorTick(time.Minute)
	if n := e.postureOpen(rule); n != 2 {
		t.Fatalf("%d open after an old result", n)
	}
	e.send("h1", sensorevent.KindPosture, databases("Redis", "MongoDB"))
	e.sensorTick(10 * time.Second)
	if f := e.list1(rule, "MongoDB"); f.Status != StatusOpen || f.ReopenCount != 1 {
		t.Fatalf("%s %d", f.Status, f.ReopenCount)
	}
}

func TestPostureOfANewerSensorIsIgnored(t *testing.T) {
	e := newSensorEnv(t)
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: "firewall", Complete: true, Items: []sensorevent.PostureItem{{State: "open", Object: "x"}}})
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckSSH, Complete: true, Items: []sensorevent.PostureItem{{State: "something_new", Object: "x"}}})
	e.send("h1", "something_else", map[string]string{"a": "b"})
	e.sensorTick(10 * time.Second)
	if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d findings", n)
	}
}

func TestADecoyThatWasOpened(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.posture-decoy-read"
	d := sensorevent.Decoy{Path: "/root/old-passwords.txt", Programs: []string{"cat /root/old-passwords.txt (user root, process 7)"}, Count: 1}
	e.send("h1", sensorevent.KindDecoy, d)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /root/old-passwords.txt x1")
	if f := e.only(); f.Kind != KindEvent || f.Severity != SeverityCritical || !strings.Contains(f.Evidence[0].Text, "cat /root") {
		t.Fatalf("%+v", f)
	}
	e.send("h1", sensorevent.KindDecoy, d)
	// Nothing that is checked later closes it.
	e.send("h1", sensorevent.KindPosture, sensorevent.Posture{Check: sensorevent.CheckDecoys, Complete: true})
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /root/old-passwords.txt x2")
}

func TestHostsPastTheEndOfSupport(t *testing.T) {
	e := newSensorEnv(t)
	e.en.o.OS = ClickHouseOS{DB: e.db}
	put := func(host, id, version string) {
		t.Helper()
		b, err := e.conn.PrepareBatch(e.ctx, `INSERT INTO openlog.inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data)`)
		e.must(err)
		e.must(b.Append(e.tenant, host, host+e.clock().String(), e.clock(), "os", "os", `{"id":"`+id+`","version_id":"`+version+`","pretty_name":"`+id+" "+version+`"}`))
		e.must(b.Send())
	}
	put("h1", "centos", "7")
	put("h2", "ubuntu", "20.04")
	put("h3", "debian", "13")
	e.sensorTick(10 * time.Second)
	e.want("openlog.host-os-unsupported", "h1 centos 7 x1")
	e.want("openlog.host-os-extended", "h2 ubuntu 20.04 x1")

	// h1 was upgraded; h2 is silent for two days, which proves nothing.
	e.advance(48 * time.Hour)
	put("h1", "rocky", "9.4")
	e.sensorTick(10 * time.Second)
	if a, b := e.postureOpen("openlog.host-os-unsupported"), e.postureOpen("openlog.host-os-extended"); a != 0 || b != 1 {
		t.Fatalf("%d %d", a, b)
	}
}
