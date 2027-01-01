//go:build integration

package security

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/hostidentity"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

type sensorEnv struct {
	*engineEnv
	en  *Engine
	seq map[string]int64
}

// newSensorEnv is an organization with a host h1 whose sensor has reported, and an ingest that has been listening for an hour.
func newSensorEnv(t *testing.T) *sensorEnv {
	e := &sensorEnv{engineEnv: newEngineEnv(t), seq: map[string]int64{}}
	e.exec(`DELETE FROM ingest_liveness`)
	e.contact("h1")
	e.listening()
	e.en = e.newEngine()
	return e
}

func (e *sensorEnv) newEngine() *Engine {
	return NewEngine(e.s, ClickHouseLogs{DB: e.db}, EngineOptions{Instance: uuid.NewString(), Log: quiet(), Now: e.clock, Sensor: ClickHouseSensor{DB: e.db}})
}

func (e *sensorEnv) listening() {
	e.exec(`INSERT INTO ingest_liveness (instance, since, last_at) VALUES ($1, $2, $3) ON CONFLICT (instance) DO UPDATE SET last_at = EXCLUDED.last_at`,
		"test", e.clock().Add(-time.Hour), e.clock())
}

// contact is what ingest records when it hears from a sensor.
func (e *sensorEnv) contact(host string) {
	e.Helper()
	st := hostidentity.NewPGStore(e.s.pool)
	e.must(st.WriteObservations(e.ctx, hostidentity.Observations{Sensors: map[hostidentity.HostKey]hostidentity.Contact{
		{OrgID: e.org, HostID: host}: {At: e.clock(), HostName: host + ".example"}}}))
}

func (e *sensorEnv) send(host, kind string, v any) {
	e.Helper()
	e.sendAt(host, kind, v, e.clock(), e.clock())
}

func (e *sensorEnv) sendAt(host, kind string, v any, at, stored time.Time) {
	e.Helper()
	raw, err := json.Marshal(v)
	e.must(err)
	b, err := e.conn.PrepareBatch(e.ctx, "INSERT INTO openlog.security_events_local (tenant_id, host_id, host_name, timestamp, inserted_at, event_id, kind, detail)")
	e.must(err)
	e.must(b.Append(e.tenant, host, host+".example", at, stored, uuid.NewString(), kind, string(raw)))
	e.must(b.Send())
}

func (e *sensorEnv) files(host string, session int64, rep sensorevent.Files) {
	e.Helper()
	k := fmt.Sprint(host, session)
	e.seq[k]++
	rep.Session, rep.Seq = session, e.seq[k]
	e.send(host, sensorevent.KindFiles, rep)
}

func (e *sensorEnv) sensorTick(d time.Duration) {
	e.Helper()
	e.advance(d)
	e.contact("h1")
	e.listening()
	e.run()
}

func (e *sensorEnv) run() {
	e.Helper()
	for i := 0; i < 50 && (i == 0 || e.count(`SELECT count(*) FROM security_sensor_streams WHERE org_id = $1 AND next_run_at <= $2`, e.org, e.clock()) > 0); i++ {
		_, err := e.en.RunSensorOnce(e.ctx)
		e.must(err)
	}
	var msg string
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT last_error FROM security_sensor_streams WHERE org_id = $1`, e.org).Scan(&msg))
	if msg != "" {
		e.Fatal(msg)
	}
}

func suid(paths ...string) sensorevent.Files {
	r := sensorevent.Files{Category: sensorevent.CategorySUID, Complete: true}
	for _, p := range paths {
		r.Entries = append(r.Entries, sensorevent.File{Path: p, Type: "file", SHA256: "aa" + p, Mode: "4755", Owner: "root"})
	}
	return r
}

func TestSensorFilesAreComparedWithWhatTheServerKnows(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-setuid-file"
	e.files("h1", 1, suid("/usr/bin/sudo", "/usr/bin/evil-before"))
	e.sensorTick(10 * time.Second)
	e.want(rule) // a baseline, not an alarm

	e.files("h1", 1, sensorevent.Files{Category: sensorevent.CategorySUID, Entries: suid("/tmp/sh").Entries})
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /tmp/sh x1")
	if f := e.only(); f.HostVerified == nil || !*f.HostVerified || !strings.Contains(f.Evidence[0].Text, "4755") || f.Severity != SeverityCritical {
		t.Fatalf("%+v", f)
	}

	// The sensor's own state is deleted and it starts anew, while a file was added: what it reports is compared with what openlog knew.
	e.files("h1", 2, suid("/usr/bin/sudo", "/usr/bin/evil-before", "/tmp/sh", "/opt/later"))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/later x1", "h1 /tmp/sh x1")

	// Reading everything again, in another process, changes nothing.
	e.en = e.newEngine()
	e.exec(`UPDATE security_sensor_streams SET cursor_at = cursor_at - interval '1 hour' WHERE org_id = $1`, e.org)
	e.sensorTick(time.Minute)
	e.want(rule, "h1 /opt/later x1", "h1 /tmp/sh x1")

	// A clock that was set back does not make later reports look old.
	e.files("h1", 1-1000, suid("/usr/bin/sudo", "/usr/bin/evil-before", "/tmp/sh", "/opt/later", "/opt/third"))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/later x1", "h1 /opt/third x1", "h1 /tmp/sh x1")
}

func TestSensorFileReportsWaitForTheOneBefore(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-setuid-file"
	e.files("h1", 1, suid("/usr/bin/sudo"))
	e.sensorTick(10 * time.Second)
	rep := func(seq int64, r sensorevent.Files) sensorevent.Files { r.Session, r.Seq = 1, seq; return r }
	added := sensorevent.Files{Category: sensorevent.CategorySUID, Entries: suid("/tmp/short").Entries}
	gone := sensorevent.Files{Category: sensorevent.CategorySUID, Removed: []sensorevent.RemovedFile{{Path: "/tmp/short"}}}
	// The file existed for a moment, and the report that it is gone is stored first.
	e.send("h1", sensorevent.KindFiles, rep(3, gone))
	e.sensorTick(5 * time.Second)
	e.want(rule)
	e.send("h1", sensorevent.KindFiles, rep(2, added))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /tmp/short x1")
	if n := e.count(`SELECT count(*) FROM security_files WHERE org_id = $1 AND path = '/tmp/short'`, e.org); n != 0 {
		t.Fatal("the removal was forgotten")
	}
	// One that never comes is not waited for forever.
	e.send("h1", sensorevent.KindFiles, rep(9, sensorevent.Files{Category: sensorevent.CategorySUID, Entries: suid("/tmp/next").Entries}))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /tmp/short x1")
	e.sensorTick(30 * time.Second)
	e.want(rule, "h1 /tmp/next x1", "h1 /tmp/short x1")
}

func TestTheFirstStatusCanArriveBeforeTheContactIsWritten(t *testing.T) {
	e := newSensorEnv(t)
	e.send("h9", sensorevent.KindStatus, sensorevent.Status{Version: "1", Files: true, Processes: true, Connections: true})
	e.sendAt("h8", sensorevent.KindStatus, sensorevent.Status{Version: "1"}, e.clock().Add(-time.Hour), e.clock()) // forgotten meanwhile
	e.sensorTick(10 * time.Second)
	if n := e.count(`SELECT count(*) FROM security_sensors WHERE org_id = $1 AND host_id IN ('h8', 'h9') AND status->>'version' = '1' AND host_name = 'h9.example'`, e.org); n != 1 {
		t.Fatalf("%d sensors", n)
	}
}

// After an outage the reports of two sessions are stored at the same instant, more of them than one page holds.
func TestASensorThatLeavesSomethingOutSaysSo(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-degraded"
	ok := sensorevent.Status{Files: true, Processes: true, Connections: true}
	shed, old := ok, ok
	shed.Shed, shed.SheddingReason = 120, "120 left out"
	old.Processes, old.Connections, old.Reason = false, false, "no BTF"
	e.send("h1", sensorevent.KindStatus, ok)
	e.sensorTick(10 * time.Second)
	e.sensorTick(10 * time.Second)
	e.want(rule)
	e.send("h1", sensorevent.KindStatus, shed)
	e.sensorTick(10 * time.Second)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 volume x1")
	e.send("h1", sensorevent.KindStatus, old)
	e.sensorTick(10 * time.Second)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 capture x1", "h1 volume x1")
	if f := e.list1(rule, "volume"); f.Status != StatusResolved {
		t.Fatal(f.Status)
	}
}

func (e *sensorEnv) list1(rule, item string) *Finding {
	e.Helper()
	l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule})
	e.must(err)
	for i := range l {
		if l[i].Item == item {
			return &l[i]
		}
	}
	e.Fatalf("no finding %s %s", rule, item)
	return nil
}

func TestAQueueThatArrivesAtOnceIsReadInOrder(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-setuid-file"
	e.files("h1", 1, suid("/usr/bin/sudo"))
	e.sensorTick(10 * time.Second)
	stored := e.clock()
	send := func(session, seq int64, rep sensorevent.Files) {
		rep.Session, rep.Seq = session, seq
		e.sendAt("h1", sensorevent.KindFiles, rep, stored.Add(-time.Hour+time.Duration(session*1000+seq)*time.Second), stored)
	}
	var want []string
	seq := int64(1)
	for i := range sensorFilePage {
		p := fmt.Sprintf("/tmp/%02d", i)
		want = append(want, "h1 "+p+" x1")
		seq++
		send(1, seq, sensorevent.Files{Category: sensorevent.CategorySUID, Entries: suid(p).Entries})
		seq++
		send(1, seq, sensorevent.Files{Category: sensorevent.CategorySUID, Removed: []sensorevent.RemovedFile{{Path: p}}})
	}
	send(2, 1, suid("/usr/bin/sudo")) // restarted: everything is as it was
	e.sensorTick(10 * time.Second)
	e.want(rule, want...)
	if n := e.count(`SELECT count(*) FROM security_files WHERE org_id = $1`, e.org); n != 1 {
		t.Fatalf("%d files are left, want 1", n)
	}
	e.en = e.newEngine() // and reading it all again changes nothing
	e.exec(`UPDATE security_sensor_streams SET cursor_at = cursor_at - interval '1 hour' WHERE org_id = $1`, e.org)
	e.sensorTick(time.Minute)
	e.want(rule, want...)
}

func TestSensorEventsThatWaitedInTheQueueAreFound(t *testing.T) {
	e := newSensorEnv(t)
	e.sensorTick(time.Hour)
	p := sensorevent.Process{Program: "/usr/bin/bash", CommandLine: "bash -i", Socket: true, User: "www-data", Parent: "/usr/sbin/php-fpm8.2", Count: 1}
	e.sendAt("h1", sensorevent.KindProcess, p, e.clock().Add(-50*time.Hour), e.clock())
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-reverse-shell", "h1 /usr/bin/bash from /usr/sbin/php-fpm8.2 as www-data x1")
}

func TestSensorProcessesAndABrokenEvent(t *testing.T) {
	e := newSensorEnv(t)
	e.files("h1", 1, suid("/usr/bin/sudo"))
	e.send("h1", sensorevent.KindProcess, map[string]any{"program": "/usr/bin/x\x00y", "command_line": "a\x00b", "deleted": true})
	e.send("h1", sensorevent.KindProcess, "not an object")
	e.send("h1", "a-later-kind", map[string]any{"x": 1})
	e.sensorTick(10 * time.Second)
	for _, p := range []sensorevent.Process{
		{Program: "/usr/bin/sudo", SetUID: true, User: "alice"}, {Program: "/var/lib/x/sh", SetUID: true, User: "alice"},
		{Program: "/var/lib/x/sh", SetUID: true, User: "alice", Container: true}} {
		e.send("h1", sensorevent.KindProcess, p)
	}
	e.send("h2", sensorevent.KindProcess, sensorevent.Process{Program: "/var/lib/x/sh", SetUID: true}) // has not said which ones it has
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-setuid-run", "h1 /var/lib/x/sh x1")
}

func TestOutboundIsLearnedProposedAndOnlyThenReported(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-outbound"
	ok := sensorevent.Status{Files: true, Processes: true, Connections: true}
	conn := func(program, ip string, port uint16) {
		e.send("h1", sensorevent.KindConnection, sensorevent.Connection{Program: program, RemoteIP: ip, RemotePort: port, Count: 1})
	}
	e.send("h1", sensorevent.KindStatus, ok)
	conn("/opt/app/server", "203.0.113.7", 443)
	conn("/opt/app/server", "192.168.3.4", 5432)
	conn("/opt/app/server", "127.0.0.1", 6379)
	conn("/usr/bin/curl", "203.0.113.8", 443)
	e.must(e.s.SetOutboundAlerts(e.ctx, e.org, true, false, e.actor))
	e.sensorTick(10 * time.Second)
	o, err := e.s.Outbound(e.ctx, e.org)
	e.must(err)
	if len(o.Proposals) != 0 || o.Learning != 1 || !o.Alerts {
		t.Fatalf("still learning: %+v", o)
	}
	e.want(rule)
	e.sensorTick(8 * 24 * time.Hour)
	o, err = e.s.Outbound(e.ctx, e.org)
	e.must(err)
	var got []string
	var allow []OutboundRule
	for _, p := range o.Proposals {
		got = append(got, fmt.Sprintf("%s %s %d %s", p.Program, p.Destination, p.Port, p.Tool))
		if p.Tool == "" {
			allow = append(allow, OutboundRule{HostID: p.HostID, Program: p.Program, Destination: p.Destination, Port: p.Port, Decision: OutboundAllow})
		}
	}
	if want := []string{"/opt/app/server 203.0.113.7 443 ", "/opt/app/server internal 5432 ", "/usr/bin/curl 203.0.113.8 443 download"}; !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
	e.must(e.s.DecideOutbound(e.ctx, e.org, allow, e.actor))
	conn("/opt/app/server", "203.0.113.7", 443)
	conn("/opt/app/server", "192.168.99.99", 9999) // the own network is never "outside"
	conn("/opt/app/server", "198.51.100.66", 4444)
	conn("/usr/bin/curl", "203.0.113.8", 443)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/app/server to 198.51.100.66:4444 x1", "h1 /usr/bin/curl to 203.0.113.8:443 x1")
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action IN ('security.outbound.allow', 'security.outbound.alerts')`, e.org); n != 3 {
		t.Fatalf("%d audit entries", n)
	}
}

func TestSilence(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-silent"
	step := func(d time.Duration, listening bool) {
		e.advance(d)
		if listening {
			e.listening()
		}
		e.run()
	}
	e.sensorTick(10 * time.Second)
	step(3*time.Minute, true)
	e.want(rule)
	// Ingest was not there: nobody can have been heard.
	step(10*time.Minute, false)
	e.want(rule)
	e.exec(`UPDATE ingest_liveness SET since = $1, last_at = $1`, e.clock())
	e.run()
	e.want(rule)
	e.sensorTick(10 * time.Second) // it reports, and then stops
	for range 7 {
		step(30*time.Second, true)
	}
	step(20*time.Second, true)
	e.want(rule, "h1  x1")
	f := e.only()
	if f.Kind != KindState || f.Status != StatusOpen || f.Severity != SeverityHigh {
		t.Fatalf("%+v", f)
	}
	e.advance(noticeHold)
	e.tell()
	var notified int
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT count(*) FROM security_findings WHERE id = $1 AND digest_pending_since IS NOT NULL`, f.ID).Scan(&notified))
	if notified != 1 {
		t.Fatal("no channel is chosen, so it waits for the digest")
	}
	e.sensorTick(time.Minute)
	if f := e.only(); f.Status != StatusResolved || f.ResolveReason != "fixed" {
		t.Fatalf("it reports again: %+v", f)
	}
	e.must(e.s.ForgetSensor(e.ctx, e.org, "h1", e.actor))
	e.advance(time.Hour)
	e.run()
	if f := e.only(); f.Status != StatusResolved {
		t.Fatal("a sensor that was removed on purpose is silent")
	}
}

func TestIdentityFindings(t *testing.T) {
	e := newSensorEnv(t)
	st := hostidentity.NewPGStore(e.s.pool)
	host := hostidentity.HostKey{OrgID: e.org, HostID: "h1"}
	_, err := st.Enrol(e.ctx, host, [32]byte{1}, "192.0.2.1", e.clock())
	e.must(err)
	other := hostidentity.Tally{Count: 1, First: e.clock(), Last: e.clock(), Addr: "198.51.100.9"}
	e.must(st.WriteObservations(e.ctx, hostidentity.Observations{Candidates: map[hostidentity.CandidateKey]hostidentity.Tally{{HostKey: host, PublicKey: [32]byte{2}}: other},
		Failures: map[hostidentity.FailureKey]hostidentity.Tally{{HostKey: host, Reason: "key_mismatch"}: other, {HostKey: host, Reason: "unsigned"}: other}}))
	e.sensorTick(10 * time.Second)
	e.want("openlog.host-identity-mismatch", "h1 unsigned x1")
	pending := e.items("openlog.host-key-pending")
	if len(pending) != 1 {
		t.Fatalf("%q", pending)
	}
	e.sensorTick(10 * time.Second)
	e.want("openlog.host-identity-mismatch", "h1 unsigned x1") // the same failures
	hosts, err := st.Hosts(e.ctx, e.org, hostidentity.HostFilter{FailingSince: e.clock(), Limit: 10})
	e.must(err)
	e.must(st.Reject(e.ctx, e.org, "h1", hosts[0].Candidates[0].Fingerprint, hostidentity.Actor{UserID: e.user}, e.clock()))
	e.sensorTick(time.Minute)
	l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: "openlog.host-key-pending"})
	e.must(err)
	if l[0].Status != StatusResolved {
		t.Fatal("the key was decided about")
	}
	e.want("openlog.host-silent")
	for range 20 {
		e.sensorTick(time.Minute)
	}
	e.want("openlog.host-silent", "h1  x1")
}

func TestOnlyProvenLinesTeachASignedHost(t *testing.T) {
	e := newEngineEnv(t)
	const rule = "openlog.ssh-login-new-source"
	_, err := hostidentity.NewPGStore(e.s.pool).Enrol(e.ctx, hostidentity.HostKey{OrgID: e.org, HostID: "h1"}, [32]byte{1}, "", e.clock())
	e.must(err)
	insert := func(proof uint8, ip string) {
		e.exec(`SELECT 1`)
		e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.logs_local (tenant_id, timestamp, observed_timestamp, host_id, host_name, host_verified, body, attributes) VALUES (?, ?, ?, 'h1', 'h1', ?, ?, ?)`,
			e.tenant, e.clock().Add(10*time.Second), e.clock(), proof, accepted("deploy", ip), map[string]string{attrLogSource: "journald", attrIdentifier: "sshd", attrCommand: "sshd", attrPID: "7"}))
	}
	en := e.engine("a")
	e.tick(en, 0)
	insert(2, "198.51.100.9") // somebody with the license key makes an address familiar
	insert(1, "203.0.113.7")
	e.tick(en, time.Minute)
	e.tick(en, 8*24*time.Hour)
	insert(1, "198.51.100.9")
	insert(1, "203.0.113.7")
	e.tick(en, time.Minute)
	e.want(rule, "h1 deploy from 198.51.100.9 x1")
	if f := e.only(); f.HostVerified == nil || !*f.HostVerified {
		t.Fatal("the line was signed")
	}
	insert(2, "192.0.2.77")
	e.tick(en, time.Minute)
	l, _, err := e.s.List(e.ctx, e.org, Filter{Query: "192.0.2.77"})
	e.must(err)
	if len(l) != 1 {
		t.Fatalf("%d findings", len(l))
	}
	f, err := e.s.Get(e.ctx, e.org, l[0].ID)
	e.must(err)
	if f.HostVerified == nil || *f.HostVerified || f.Evidence[0].Attributes["host.verified"] != "false" {
		t.Fatalf("the line was not signed: %+v", f)
	}
}

// A rule of the sensor must not count as watching a control where no sensor reports, or where it cannot see that kind of event.
func TestComplianceCountsSensorRulesOnlyWhereASensorSees(t *testing.T) {
	e := newEnv(t)
	now := time.Now()
	e.s.now = func() time.Time { return now }
	if _, err := e.s.pool.Exec(e.ctx, `INSERT INTO security_rule_streams (org_id, stream, last_run_at) VALUES ($1, 'builtin', $2)
		ON CONFLICT (org_id, stream) DO UPDATE SET last_run_at = EXCLUDED.last_run_at`, e.org, now); err != nil {
		t.Fatal(err)
	}
	active := func() map[string]bool {
		t.Helper()
		states, _, err := e.s.ComplianceStates(e.ctx, e.org, true)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, n := range []string{"ssh-password-login", "sensor-sshd-config", "sensor-reverse-shell", "sensor-outbound", "sensor-silent"} {
			out[n] = states[rulePrefix+n].Active
		}
		return out
	}
	want := func(what string, w map[string]bool) {
		t.Helper()
		if got := active(); !maps.Equal(got, w) {
			t.Errorf("%s: %v, want %v", what, got, w)
		}
	}
	none := map[string]bool{"ssh-password-login": true, "sensor-sshd-config": false, "sensor-reverse-shell": false, "sensor-outbound": false, "sensor-silent": false}
	want("no sensor", none)
	report := func(contact time.Time, status string) {
		t.Helper()
		if _, err := e.s.pool.Exec(e.ctx, `INSERT INTO security_sensors (org_id, host_id, first_contact_at, last_contact_at, status) VALUES ($1, 'h1', $2, $2, $3)
			ON CONFLICT (org_id, host_id) DO UPDATE SET last_contact_at = EXCLUDED.last_contact_at, status = EXCLUDED.status`, e.org, contact, status); err != nil {
			t.Fatal(err)
		}
	}
	report(now, `{"files": true, "processes": false, "connections": false}`)
	want("files only", map[string]bool{"ssh-password-login": true, "sensor-sshd-config": true, "sensor-reverse-shell": false, "sensor-outbound": false, "sensor-silent": true})
	report(now, `{"files": true, "processes": true, "connections": true}`)
	want("everything", map[string]bool{"ssh-password-login": true, "sensor-sshd-config": true, "sensor-reverse-shell": true, "sensor-outbound": true, "sensor-silent": true})
	report(now.Add(-time.Hour), `{"files": true, "processes": true, "connections": true}`)
	want("silent", none)
}

// A package with a vulnerability from the catalog of exploited ones is one finding that is sent at once, and closes when it is fixed.
func TestExploitedPackages(t *testing.T) {
	e := newSensorEnv(t)
	e.en.o.Vulns = ClickHouseVulns{DB: e.db}
	const rule = "openlog.host-exploited-package"
	zero := time.Unix(0, 0)
	put := func(host, pkg, cve, exploited, running, fix string, resolved time.Time) {
		t.Helper()
		b, err := e.conn.PrepareBatch(e.ctx, `INSERT INTO openlog.host_vulnerabilities_local (tenant_id, host_id, host_name, vuln_id, cve, severity, package, version,
			fixed_in, fix_state, exploited, running, first_seen, last_seen, resolved_at)`)
		e.must(err)
		state := "none"
		if fix != "" {
			state = "available"
		}
		e.must(b.Append(e.tenant, host, host+".example", "DSA-"+cve, cve, "high", pkg, "1.0", fix, state, exploited, running, e.clock(), e.clock(), resolved))
		e.must(b.Send())
	}
	put("h1", "openssl", "CVE-1", "yes", "unknown", "1.1", zero)
	put("h1", "openssl", "CVE-2", "yes", "yes", "", zero)
	put("h1", "linux", "CVE-3", "yes", "no", "6.9", zero) // an old kernel that does not run
	put("h1", "curl", "CVE-4", "no", "yes", "8.1", zero)
	put("h2", "linux", "CVE-5", "yes", "yes", "6.9", zero)
	// No longer built, although one of its flaws has no fix at all; and next to it a package that can be updated.
	for _, f := range [][3]any{{"mesa", "available", map[string]string{"libglapi-mesa": "dropped"}}, {"mesa", "none", map[string]string{}},
		{"half", "available", map[string]string{"half-old": "dropped"}}} {
		pkgs := []string{"libglapi-mesa"}
		if f[0] == "half" {
			pkgs = []string{"half", "half-old"}
		}
		e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.host_vulnerabilities_local (tenant_id, host_id, vuln_id, package, packages, version, fixed_in, fix_state, fix_blocked, exploited, running, first_seen, last_seen, resolved_at)
			VALUES (?, 'h3', ?, ?, ?, '1.0', if(? = 'available', '2.0', ''), ?, ?, 'yes', 'unknown', now(), now(), toDateTime(0))`, e.tenant, "CVE-"+f[1].(string), f[0], pkgs, f[1], f[1], f[2]))
	}
	got, err := ClickHouseVulns{DB: e.db}.ExploitedPackages(e.ctx, e.tenant, 100)
	e.must(err)
	for _, p := range got {
		if (p.Package == "mesa") != (len(p.Dropped) == 1) || p.HostID == "h3" && p.FixedIn != "2.0" {
			t.Errorf("%+v", p)
		}
	}
	e.must(e.conn.Exec(e.ctx, `ALTER TABLE openlog.host_vulnerabilities_local DELETE WHERE tenant_id = ? AND host_id = 'h3' SETTINGS mutations_sync = 1`, e.tenant))
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 openssl x1", "h2 linux x1")
	l, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: rule})
	e.must(err)
	for _, f := range l {
		if f.Severity != SeverityHigh || f.Kind != KindState {
			t.Fatalf("%+v", f)
		}
	}
	// Looked at every few minutes, not every time; then the fixed one closes and the other stays.
	put("h1", "openssl", "CVE-1", "yes", "unknown", "1.1", e.clock())
	put("h1", "openssl", "CVE-2", "yes", "yes", "", e.clock())
	e.sensorTick(10 * time.Second)
	open := func() (n int) {
		return int(e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, rule))
	}
	if open() != 2 {
		t.Fatal("read again at once")
	}
	e.sensorTick(vulnEvery)
	if open() != 1 {
		t.Fatalf("%d open after the fix", open())
	}
}
