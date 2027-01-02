//go:build integration

package security

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Rules and settings of D-185.

func (e *env) settings(change func(s *Settings)) {
	e.Helper()
	set, err := e.s.Settings(e.ctx, e.org)
	e.must(err)
	change(set)
	_, err = e.s.UpdateSettings(e.ctx, e.org, *set, e.actor)
	e.must(err)
}

func TestADecoySSHAccount(t *testing.T) {
	e := newEngineEnv(t)
	en := e.engine("a")
	e.tick(en, 0)
	try := func() {
		e.log(e.clock(), "h1", "sshd", "Invalid user vault-sync-7 from 203.0.113.7 port 50122")
		e.log(e.clock(), "h1", "sshd", "Invalid user oracle from 203.0.113.7 port 50123")
		e.tick(en, 5*time.Minute)
	}
	try()
	e.want("openlog.ssh-decoy-account") // nobody named a decoy
	e.settings(func(s *Settings) { s.DecoyUsers = []string{" vault-sync-7 ", "vault-sync-7"} })
	e.advance(5 * time.Minute)
	try()
	if got := e.items("openlog.ssh-decoy-account"); len(got) != 1 || got[0][:len("h1 vault-sync-7 from 203.0.113.7")] != "h1 vault-sync-7 from 203.0.113.7" {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"backup", "x y", "-o", "a"} {
		if _, err := e.s.UpdateSettings(e.ctx, e.org, Settings{FixDays: DefaultSettings().FixDays, DecoyUsers: []string{bad}}, e.actor); err == nil {
			t.Errorf("%q was taken as a decoy", bad)
		}
	}
}

func TestShellsOfServiceAccounts(t *testing.T) {
	e := newSensorEnv(t)
	e.sensorTick(time.Minute)
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/dash", Parent: "/usr/sbin/php-fpm8.2", User: "www-data", CommandLine: "sh -c id", Count: 1})
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/dash", Parent: "/usr/lib/postgresql/17/bin/postgres", User: "999", CommandLine: "sh -c id", Container: true, Count: 1})
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/dash", Parent: "/usr/sbin/cron", User: "www-data", CommandLine: "sh -c php /var/www/cron.php", Count: 1})
	e.send("h1", sensorevent.KindProcess, sensorevent.Process{Program: "/usr/bin/truncate", Parent: "/usr/bin/bash", User: "root", CommandLine: "truncate -s 0 /var/log/auth.log", Count: 1})
	e.sensorTick(time.Minute)
	e.want("openlog.sensor-web-account-shell", "h1 www-data: /usr/bin/dash from /usr/sbin/php-fpm8.2 x1")
	e.want("openlog.sensor-database-shell", "h1 /usr/lib/postgresql/17/bin/postgres: /usr/bin/dash x1")
	e.want("openlog.sensor-log-tampering", "h1 root x1")
}

// seen records that something of a host was stored.
func (e *sensorEnv) seenHost(host string) {
	e.Helper()
	e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.hosts_local (tenant_id, host_id, host_name, last_seen) VALUES ($1, $2, $2, fromUnixTimestamp64Milli(`+
		fmt.Sprint(e.clock().UnixMilli())+`))`, e.tenant, host))
}

func TestAHostWithoutASystemLogIsAFinding(t *testing.T) {
	e := newSensorEnv(t)
	e.en = NewEngine(e.s, ClickHouseLogs{DB: e.db}, EngineOptions{Instance: uuid.NewString(), Log: quiet(), Now: e.clock, SystemLogs: ClickHouseLogs{DB: e.db}})
	e.exec(`UPDATE ingest_liveness SET since = $1`, e.clock().Add(-24*time.Hour))
	channel := e.channel("telegram")
	e.useChannels(channel)
	step := func(d time.Duration) {
		e.advance(d)
		e.seenHost("h1")
		e.contact("h1")
		e.exec(`UPDATE ingest_liveness SET last_at = $1`, e.clock())
		e.run()
	}
	const rule = "openlog.host-no-system-log"
	step(30 * time.Minute)
	e.want(rule)
	step(40 * time.Minute)
	e.want(rule, "h1  x1")
	e.advance(2 * time.Minute)
	e.tell()
	if n := e.sent(alert.KindFinding); n != 1 {
		t.Fatalf("%d messages, want one at once", n)
	}
	// An application's own file is no system log; the journal is.
	e.logs([]LogRecord{{At: e.clock(), HostID: "h1", HostName: "h1", Body: "x", Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/srv/app/app.log"}}})
	step(6 * time.Minute)
	if f := e.list1(rule, ""); f.Status != StatusOpen {
		t.Fatalf("closed by another log: %+v", f)
	}
	e.log(e.clock(), "h1", "sshd", "Server listening on 0.0.0.0 port 22.")
	step(6 * time.Minute)
	if f := e.list1(rule, ""); f.Status != StatusResolved {
		t.Fatalf("the log arrives and the finding is open: %+v", f)
	}
	// Nothing of the host arrives at all: that is another finding, and this one is not judged.
	e.advance(48 * time.Hour)
	e.contact("h1")
	e.exec(`UPDATE ingest_liveness SET last_at = $1`, e.clock())
	e.run()
	if f := e.list1(rule, ""); f.Status != StatusResolved {
		t.Fatalf("judged without any data: %+v", f)
	}
}

func TestAProtectionThatStandsStillIsNoticed(t *testing.T) {
	e := newSensorEnv(t)
	// Other tests leave rows behind; only this organization counts here.
	e.exec(`DELETE FROM organizations WHERE id <> $1`, e.org)
	e.exec(`DELETE FROM alert_notifications`)
	stalled := func(want string) {
		t.Helper()
		got, err := e.s.Stalled(e.ctx, true)
		e.must(err)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Fatalf("%q, want %q", got, want)
		}
	}
	both := func(d time.Duration) {
		e.tick(e.en, d)
		e.contact("h1")
		e.run()
	}
	both(0)
	both(time.Minute)
	stalled("")
	e.advance(9 * time.Minute)
	stalled("")
	e.advance(2 * time.Minute)
	stalled("security rules are not evaluated")
	e.tick(e.en, 0)
	stalled("events of the security sensors are not evaluated")
	if got, err := e.s.Stalled(e.ctx, false); err != nil || got != "" {
		t.Fatalf("rules that are switched off: %q %v", got, err)
	}
	both(0)
	stalled("")
	// A finding that nobody sends, and then a message that nobody delivers.
	channel := e.channel("telegram")
	e.useChannels(channel)
	e.observe(e.event("x", "a", SeverityCritical))
	both(16 * time.Minute)
	stalled("security findings are not sent")
	e.tell()
	e.exec(`UPDATE alert_notifications SET next_attempt_at = $1`, e.clock().Add(-time.Minute))
	stalled("")
	both(15 * time.Minute)
	stalled("notifications are not delivered")
	// One that failed and is tried again later is no standstill.
	e.exec(`UPDATE alert_notifications SET next_attempt_at = $1`, e.clock().Add(time.Hour))
	stalled("")
}

// inventory stores a complete snapshot with these items: category, key, data.
func (e *engineEnv) inventory(host string, items ...[3]string) {
	e.Helper()
	at, id := e.clock(), uuid.NewString()
	b, err := e.conn.PrepareBatch(e.ctx, "INSERT INTO openlog.inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data)")
	e.must(err)
	for _, x := range append(items, [3]string{"os", "os", `{"id":"debian"}`}) {
		e.must(b.Append(e.tenant, host, id, at, x[0], x[1], x[2]))
	}
	e.must(b.Send())
	e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time, item_count) VALUES ($1, $2, $3, fromUnixTimestamp64Milli(`+
		fmt.Sprint(at.UnixMilli())+`), $4)`, e.tenant, host, id, uint32(len(items)+1)))
}

func listens(port int, exe string) [3]string {
	return [3]string{"listening_port", fmt.Sprintf("tcp:0.0.0.0:%d", port), fmt.Sprintf(`{"protocol":"tcp","address":"0.0.0.0","port":%d,"process_exe":%q}`, port, exe)}
}

func TestANewListeningPort(t *testing.T) {
	e := newSensorEnv(t)
	e.en = NewEngine(e.s, ClickHouseLogs{DB: e.db}, EngineOptions{Instance: uuid.NewString(), Log: quiet(), Now: e.clock, Ports: ClickHousePorts{DB: e.db}})
	channel := e.channel("telegram")
	e.useChannels(channel)
	const rule = "openlog.host-new-port"
	known := func(host string, since time.Duration) {
		e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, first_seen_at, last_sync_at) VALUES ($1, $2, $2, $3, $4)`, e.org, host, e.clock().Add(-since), e.clock())
	}
	known("h1", 30*24*time.Hour)
	known("h2", 24*time.Hour)
	ssh, web := listens(22, "/usr/sbin/sshd"), listens(80, "/usr/sbin/nginx")
	e.inventory("h1", ssh, web)
	e.inventory("h2", ssh)
	e.sensorTick(time.Minute)
	e.want(rule)
	// Both open another one: the new host still learns, the other is known for a month.
	back := listens(8080, "/usr/bin/python3.12")
	e.advance(time.Minute)
	e.inventory("h1", ssh, web, back)
	e.inventory("h2", ssh, back)
	e.sensorTick(time.Minute)
	e.want(rule, "h1 tcp 8080 by /usr/bin/python3.12 x1")
	learning, err := e.s.Learning(e.ctx, e.org, "")
	e.must(err)
	for _, r := range learning.Rules {
		if r.RuleID == rule && (r.Learning != 1 || r.Learned != 1) {
			t.Fatalf("%+v", r)
		}
	}
	known2, _, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: rule, HostID: "h2"})
	e.must(err)
	if len(known2) != 2 || known2[0].Value[:4] != "tcp " {
		t.Fatalf("%+v", known2)
	}
	e.advance(2 * time.Minute)
	e.tell()
	if n := e.sent(alert.KindFinding); n != 1 {
		t.Fatalf("%d messages", n)
	}
	// It is closed and opened again: the finding follows, and nobody is told a second time.
	e.inventory("h1", ssh, web)
	e.sensorTick(time.Minute)
	if f := e.list1(rule, "tcp 8080 by /usr/bin/python3.12"); f.Status != StatusResolved {
		t.Fatalf("closed, and the finding is %s", f.Status)
	}
	e.advance(time.Minute)
	e.inventory("h1", ssh, web, back)
	e.sensorTick(time.Minute)
	f := e.list1(rule, "tcp 8080 by /usr/bin/python3.12")
	if f.Status != StatusOpen {
		t.Fatalf("open again, and the finding is %s", f.Status)
	}
	e.advance(2 * time.Minute)
	e.tell()
	if n := e.sent(alert.KindFinding); n != 1 {
		t.Fatalf("%d messages after a restart", n)
	}
	// Expected on every host: this finding closes, and another host does not open one.
	n, err := e.s.AllowFinding(e.ctx, e.org, f.ID, true, "debug server", e.actor)
	e.must(err)
	if n != 1 || e.list1(rule, "tcp 8080 by /usr/bin/python3.12").Status != StatusResolved {
		t.Fatalf("%d closed", n)
	}
	known("h3", 30*24*time.Hour)
	e.inventory("h3", ssh)
	e.sensorTick(time.Minute)
	e.advance(time.Minute)
	e.inventory("h3", ssh, back, listens(4444, "/tmp/x"))
	e.sensorTick(time.Minute)
	e.want(rule, "h1 tcp 8080 by /usr/bin/python3.12 x2", "h3 tcp 4444 by /tmp/x x1")
}

func TestTheOutboundListStartsByItself(t *testing.T) {
	e := newSensorEnv(t)
	channel := e.channel("telegram")
	e.useChannels(channel)
	const rule = "openlog.sensor-outbound"
	conn := func(program, ip string, port uint16) {
		e.Helper()
		e.send("h1", sensorevent.KindConnection, sensorevent.Connection{Program: program, RemoteIP: ip, RemotePort: port, Count: 1})
	}
	e.send("h1", sensorevent.KindStatus, sensorevent.Status{Files: true, Processes: true, Connections: true})
	conn("/srv/app/releases/20270101/server", "203.0.113.7", 443)
	conn("/usr/bin/bash", "203.0.113.9", 4444)
	for i := range 7 { // a program that talks to a service with many addresses
		conn("/usr/bin/node", fmt.Sprintf("198.51.100.%d", i+1), 443)
	}
	e.sensorTick(10 * time.Second)
	e.sensorTick(8 * 24 * time.Hour)
	o, err := e.s.Outbound(e.ctx, e.org)
	e.must(err)
	if !o.Alerts || !o.Learned || o.LearnedHosts != 1 || len(o.Proposals) == 0 {
		t.Fatalf("not started, or nothing to review: %+v", o)
	}
	e.want(rule)
	conn("/srv/app/releases/20270109/server", "203.0.113.7", 443) // the next release of the same program
	conn("/srv/app/releases/20270109/server", "203.0.200.1", 443) // a neighbour of what is known
	conn("/usr/bin/node", "192.0.2.77", 443)
	conn("/srv/app/releases/20270109/server", "192.0.2.66", 443)
	conn("/usr/bin/bash", "203.0.113.9", 4444) // a shell teaches nothing
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /srv/app/releases/20270109/server to 192.0.2.66:443 x1", "h1 /usr/bin/bash to 203.0.113.9:4444 x1")

	// A new program with fifty addresses is five findings and one for the rest.
	for i := range 50 {
		conn("/opt/new/crawler", fmt.Sprintf("192.0.%d.1", 100+i), 443)
	}
	e.sensorTick(10 * time.Second)
	crawler := 0
	for _, x := range e.items(rule) {
		if strings.Contains(x, "crawler") {
			crawler++
		}
	}
	if crawler != maxSingleDestinations+1 {
		t.Fatalf("%d findings about one program: %q", crawler, e.items(rule))
	}
	// Marking the one for the rest as expected closes all of them, and the program is quiet.
	f := e.list1(rule, "/opt/new/crawler to many addresses:443")
	if f.AllowKind() != AllowOutbound {
		t.Fatalf("%+v", f)
	}
	n, err := e.s.AllowFinding(e.ctx, e.org, f.ID, false, "", e.actor)
	e.must(err)
	if n != maxSingleDestinations+1 {
		t.Fatalf("%d closed", n)
	}
	conn("/opt/new/crawler", "192.0.99.1", 443)
	// What was learned can be rejected in the review; then it is a finding like any other.
	e.must(e.s.DecideOutbound(e.ctx, e.org, []OutboundRule{{Program: "/usr/bin/node", Destination: DestinationAny, Port: 443, Decision: OutboundReject}}, e.actor))
	conn("/usr/bin/node", "198.51.100.1", 443)
	e.sensorTick(10 * time.Second)
	if f := e.list1(rule, "/opt/new/crawler to many addresses:443"); f.Status != StatusResolved {
		t.Fatalf("expected, and %s again", f.Status)
	}
	e.list1(rule, "/usr/bin/node to 198.51.100.1:443")
}

// An installation that updates has seen connections for months. None of them becomes a finding on that day.
func TestAnUpdateReportsNoOldConnections(t *testing.T) {
	e := newSensorEnv(t)
	e.send("h1", sensorevent.KindStatus, sensorevent.Status{Files: true, Processes: true, Connections: true})
	e.sensorTick(10 * time.Second)
	e.exec(`UPDATE security_sensors SET learning_since = $2 WHERE org_id = $1`, e.org, e.clock().Add(-60*24*time.Hour))
	e.exec(`UPDATE security_settings SET outbound_started_at = NULL WHERE org_id = $1`, e.org)
	e.exec(`INSERT INTO security_outbound_seen (org_id, host_id, program, destination, port, tool, first_seen, last_seen) VALUES ($1, 'h1', '/opt/app/server', '203.0.113.7', 443, '', $2, $2)`,
		e.org, e.clock().Add(-20*24*time.Hour)) // after the learning, when nobody had switched the alerts on
	e.en = e.newEngine()
	e.sensorTick(10 * time.Second)
	e.send("h1", sensorevent.KindConnection, sensorevent.Connection{Program: "/opt/app/server", RemoteIP: "203.0.113.7", RemotePort: 443, Count: 1})
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-outbound")
	e.send("h1", sensorevent.KindConnection, sensorevent.Connection{Program: "/opt/app/server", RemoteIP: "192.0.2.5", RemotePort: 443, Count: 1})
	e.sensorTick(10 * time.Second)
	e.want("openlog.sensor-outbound", "h1 /opt/app/server to 192.0.2.5:443 x1")
}

// The sensor of a host that has learned its connections long ago is updated and begins to see UDP. That is learned for itself, and raises nothing meanwhile.
func TestUDPIsLearnedFromWhenItIsSeen(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.sensor-outbound"
	day := 24 * time.Hour
	conn := func(program, protocol, ip string, port uint16) {
		e.Helper()
		c := sensorevent.Connection{Program: program, RemoteIP: ip, RemotePort: port, Protocol: protocol, Count: 1}
		e.send("h1", c.Kind(), c)
	}
	status := sensorevent.Status{Files: true, Processes: true, Connections: true}
	e.send("h1", sensorevent.KindStatus, status)
	conn("/opt/app/server", "", "203.0.113.7", 443)
	e.sensorTick(10 * time.Second)
	e.sensorTick(40 * day)
	conn("/opt/app/server", "", "192.0.2.66", 443)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/app/server to 192.0.2.66:443 x1")

	// The update. The first datagrams can be here before the status that announces them.
	conn("/usr/lib/systemd/systemd-resolved", "udp", "198.51.100.53", 53)
	conn("/opt/app/server", "udp", "203.0.113.7", 443)
	e.sensorTick(10 * time.Second)
	status.UDP = true
	e.send("h1", sensorevent.KindStatus, status)
	for i := range 300 { // a resolver that asks every name server itself, and a program that talks to others like it
		conn("/usr/sbin/unbound", "udp", fmt.Sprintf("198.%d.%d.1", i%200, i), 53)
		conn("/usr/bin/peers", "udp", fmt.Sprintf("192.0.2.%d", i%250+1), uint16(20000+i))
	}
	e.sensorTick(6 * day)
	conn("/opt/app/server", "", "192.0.2.66", 443) // TCP is judged all the time
	conn("/usr/bin/ntpd", "udp", "192.0.2.123", 123)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/app/server to 192.0.2.66:443 x2")
	o, err := e.s.Outbound(e.ctx, e.org)
	e.must(err)
	if o.Learning != 0 || o.LearnedHosts != 1 || o.LearningUDP != 1 || slices.ContainsFunc(o.Proposals, func(p OutboundProposal) bool { return p.Protocol != "" }) {
		t.Fatalf("UDP is proposed while it is learned: %+v", o)
	}
	if n := e.count(`SELECT count(*) FROM security_outbound_seen WHERE org_id = $1 AND program = '/usr/bin/peers'`, e.org); n != maxDatagramRows+1 {
		t.Fatalf("%d rows of one program", n)
	}
	x, _, _, err := e.s.Sensor(e.ctx, e.org, "h1")
	e.must(err)
	if x.UDPLearningUntil == nil || !x.UDPLearningUntil.After(e.clock()) || x.LearningUntil.After(e.clock()) {
		t.Fatalf("%+v", x)
	}

	e.sensorTick(2 * day)
	for _, known := range []struct {
		program, ip string
		port        uint16
	}{{"/usr/lib/systemd/systemd-resolved", "198.51.100.53", 53}, {"/opt/app/server", "203.0.113.7", 443}, {"/usr/sbin/unbound", "192.0.2.200", 53},
		{"/usr/bin/peers", "192.0.2.201", 51234}, {"/usr/bin/ntpd", "192.0.2.123", 123}} {
		conn(known.program, "udp", known.ip, known.port)
	}
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/app/server to 192.0.2.66:443 x2")
	// Now what is new is a finding, and the address that was learned over TCP is new over UDP on another port.
	conn("/opt/app/server", "udp", "203.0.113.7", 4444)
	conn("/opt/app/server", "udp", "192.0.2.66", 443)
	e.sensorTick(10 * time.Second)
	e.want(rule, "h1 /opt/app/server to 192.0.2.66:443 x2", "h1 /opt/app/server to 192.0.2.66:443/udp x1", "h1 /opt/app/server to 203.0.113.7:4444/udp x1")

	// It is expected, for UDP alone; the finding about TCP stays.
	n, err := e.s.AllowFinding(e.ctx, e.org, e.list1(rule, "/opt/app/server to 192.0.2.66:443/udp").ID, false, "", e.actor)
	e.must(err)
	if n != 1 || e.list1(rule, "/opt/app/server to 192.0.2.66:443").Status != StatusOpen {
		t.Fatalf("%d closed", n)
	}
	conn("/opt/app/server", "udp", "192.0.2.66", 443)
	e.sensorTick(10 * time.Second)
	if f := e.list1(rule, "/opt/app/server to 192.0.2.66:443/udp"); f.Status != StatusResolved {
		t.Fatalf("expected, and %s again", f.Status)
	}
	// Both decisions about one address and port stand next to each other.
	e.must(e.s.DecideOutbound(e.ctx, e.org, []OutboundRule{{Program: "/opt/app/server", Destination: "192.0.2.66", Port: 443, HostID: "h1", Decision: OutboundReject}}, e.actor))
	o, err = e.s.Outbound(e.ctx, e.org)
	e.must(err)
	if len(o.Rules) != 2 || o.LearningUDP != 0 || !slices.ContainsFunc(o.Proposals, func(p OutboundProposal) bool {
		return p.Program == "/usr/bin/peers" && p.Protocol == "udp" && p.Destination == DestinationAny && p.Port == 0
	}) {
		t.Fatalf("%+v", o)
	}
	e.must(e.s.DeleteOutbound(e.ctx, e.org, o.Rules[0].ID, e.actor))

	// A new program that sends everywhere, and an address that changes all the time, are a few findings a day.
	for d := range 3 {
		for i := range 400 {
			conn("/opt/new/flood", "udp", fmt.Sprintf("203.0.%d.%d", d*2+i/250, i%250+1), uint16(1024+i*7+d))
		}
		e.sensorTick(time.Hour)
		for i := range 20 {
			conn("/opt/new/flood", "udp", fmt.Sprintf("192.0.%d.77", i), 53)
		}
		e.sensorTick(day)
	}
	flood := 0
	for _, x := range e.items(rule) {
		if strings.Contains(x, "flood") {
			flood++
		}
	}
	if flood > maxSingleDestinations+1 {
		t.Fatalf("%d findings about one program: %q", flood, e.items(rule))
	}
	f := e.list1(rule, "/opt/new/flood to many addresses:any/udp")
	n, err = e.s.AllowFinding(e.ctx, e.org, f.ID, false, "", e.actor)
	e.must(err)
	if n != flood {
		t.Fatalf("%d of %d closed", n, flood)
	}
	l, _, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: RuleOutbound, Query: "ntpd"})
	e.must(err)
	if len(l) != 1 || l[0].Protocol != "udp" || l[0].Dest != "192.0.2.123" {
		t.Fatalf("%+v", l)
	}
	if n, err := e.s.ForgetLearned(e.ctx, e.org, []string{l[0].ID}, e.actor); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestASilentServerWithoutASensorIsUrgent(t *testing.T) {
	e := newSensorEnv(t)
	e.exec(`UPDATE ingest_liveness SET since = $1`, e.clock().Add(-24*time.Hour))
	e.contact("sensor")
	for host, age := range map[string]time.Duration{"old": 30 * 24 * time.Hour, "new": 24 * time.Hour, "sensor": 30 * 24 * time.Hour} {
		e.exec(`INSERT INTO host_identities (org_id, host_id, public_key, enrolled_at, last_verified_at) VALUES ($1, $2, decode(md5($2) || md5($2), 'hex'), $3, $4)`, e.org, host, e.clock().Add(-age), e.clock())
	}
	e.advance(16 * time.Minute)
	e.exec(`UPDATE ingest_liveness SET last_at = $1`, e.clock())
	e.run()
	got := map[string]string{}
	rows, err := e.s.pool.Query(e.ctx, `SELECT subject_id, severity FROM security_findings WHERE org_id = $1 AND rule_id = $2`, e.org, RuleHostSilent)
	e.must(err)
	for rows.Next() {
		var host, severity string
		e.must(rows.Scan(&host, &severity))
		got[host] = severity
	}
	e.must(rows.Err())
	if want := map[string]string{"old": SeverityHigh, "new": SeverityMedium, "sensor": SeverityMedium}; !maps.Equal(got, want) {
		t.Fatalf("%v, want %v", got, want)
	}
	if n := e.count(`SELECT count(*) FROM security_notices WHERE org_id = $1 AND bundle = 'host:old'`, e.org); n != 1 {
		t.Fatal("nobody is told at once")
	}
}

func TestTheSecurityLogIsKeptForLonger(t *testing.T) {
	e := newEngineEnv(t)
	e.log(e.clock().Add(-time.Minute), "h1", "sshd", accepted("alice", "192.0.2.10")+" password=hunter2hunter2")
	e.log(e.clock().Add(-time.Minute), "h1", "nginx", "GET /")
	e.logs([]LogRecord{{At: e.clock().Add(-2 * time.Minute), HostID: "h2", HostName: "h2", Body: "2027-01-05T10:11:12.123456+00:00 h2 sudo: bob : command not allowed",
		Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/var/log/auth.log"}}, {At: e.clock(), HostID: "h2", HostName: "h2", Body: "x",
		Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/srv/app/secure.txt"}}})
	sc, err := e.db.Scope(e.tenant)
	e.must(err)
	read := func(f SecurityLogFilter) []SecurityLogLine {
		t.Helper()
		f.From, f.To, f.Limit = e.clock().Add(-300*24*time.Hour), e.clock().Add(time.Hour), 10
		l, err := SecurityLog(e.ctx, sc, f)
		e.must(err)
		return l
	}
	l := read(SecurityLogFilter{})
	if len(l) != 2 || l[0].Program != "sshd" || strings.Contains(l[0].Text, "hunter2") || l[1].Program != "sudo" || l[1].Text != "bob : command not allowed" {
		t.Fatalf("%+v", l)
	}
	if l := read(SecurityLogFilter{HostID: "h2", Query: "NOT ALLOWED"}); len(l) != 1 {
		t.Fatalf("%+v", l)
	}
	// 100 days later the organization's 90 days are over; one with 365 still has its line.
	other := newEngineEnv(t)
	other.settings(func(s *Settings) { s.LogKeepDays = 365 })
	old := e.clock().Add(-100 * 24 * time.Hour)
	for _, x := range []*engineEnv{e, other} {
		x.must(x.conn.Exec(x.ctx, `INSERT INTO openlog.security_logs_local (tenant_id, timestamp, host_id, host_name, body, attributes) VALUES ($1, fromUnixTimestamp64Milli(`+fmt.Sprint(old.UnixMilli())+
			`), 'h1', 'h1', 'old', map('openlog.log.source', 'journald', 'openlog.syslog.identifier', 'sshd'))`, x.tenant))
	}
	k := &LogKeeper{Store: e.s, Conn: e.conn, Database: "openlog", Cluster: "openlog", Log: quiet()}
	e.must(k.RunOnce(e.ctx))
	count := func(tenant string) (n uint64) {
		e.must(e.conn.QueryRow(e.ctx, `SELECT count() FROM openlog.security_logs_local WHERE tenant_id = $1 AND body = 'old'`, tenant).Scan(&n))
		return n
	}
	for range 100 {
		if count(e.tenant) == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if a, b := count(e.tenant), count(other.tenant); a != 0 || b != 1 {
		t.Fatalf("%d lines of who keeps 90 days, %d of who keeps 365", a, b)
	}
	if l := read(SecurityLogFilter{}); len(l) != 2 {
		t.Fatalf("new lines are gone: %+v", l)
	}
}

func TestAKnownPortIsTakenBackAndExpectedByHand(t *testing.T) {
	e := newSensorEnv(t)
	e.en = NewEngine(e.s, ClickHouseLogs{DB: e.db}, EngineOptions{Instance: uuid.NewString(), Log: quiet(), Now: e.clock, Ports: ClickHousePorts{DB: e.db}})
	const rule = "openlog.host-new-port"
	for host, age := range map[string]time.Duration{"old": 30 * 24 * time.Hour, "young": 24 * time.Hour} {
		e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, first_seen_at, last_sync_at) VALUES ($1, $2, $2, $3, $4)`, e.org, host, e.clock().Add(-age), e.clock())
		e.inventory(host, listens(22, "/usr/sbin/sshd"), listens(80, "/usr/sbin/nginx"))
	}
	e.sensorTick(time.Minute)
	e.want(rule)
	ports := func(f PortFilter) []KnownPort {
		t.Helper()
		f.Limit = 50
		l, n, err := e.s.KnownPorts(e.ctx, e.org, f)
		e.must(err)
		if n != len(l) {
			t.Fatalf("total %d of %d", n, len(l))
		}
		return l
	}
	if l := ports(PortFilter{State: PortLearned}); len(l) != 4 {
		t.Fatalf("%+v", l)
	}
	// Taken back on both, one with the list of learned things: both are new, though one host still learns and neither sent another inventory.
	l := ports(PortFilter{HostID: "young", Query: "NGINX"})
	if len(l) != 1 || l[0].Port != 80 {
		t.Fatalf("%+v", l)
	}
	e.must(e.s.RemovePort(e.ctx, e.org, l[0].ID, e.actor))
	if err := e.s.RemovePort(e.ctx, e.org, l[0].ID, e.actor); !errors.Is(err, ErrNotFound) {
		t.Fatalf("twice: %v", err)
	}
	learned, _, err := e.s.Learned(e.ctx, e.org, LearnedFilter{RuleID: rule, HostID: "old", Query: "nginx"})
	e.must(err)
	if n, err := e.s.ForgetLearned(e.ctx, e.org, []string{learned[0].ID}, e.actor); err != nil || n != 1 {
		t.Fatalf("%d %v", n, err)
	}
	e.sensorTick(2 * time.Minute)
	e.want(rule, "old tcp 80 by /usr/sbin/nginx x1", "young tcp 80 by /usr/sbin/nginx x1")
	if l := ports(PortFilter{State: PortReported}); len(l) != 2 {
		t.Fatalf("%+v", l)
	}
	// Expected on every host by hand: both findings close by themselves. Taken back, they are there again.
	p, err := e.s.ExpectPort(e.ctx, e.org, "", "", 80, "/usr/sbin/nginx", "web", e.actor)
	e.must(err)
	if p.HostID != "" || p.Protocol != "tcp" || p.State != PortExpected || p.DecidedByEmail != e.actor.Email || p.Note != "web" {
		t.Fatalf("%+v", p)
	}
	e.sensorTick(2 * time.Minute)
	if l := e.openItems(rule); len(l) != 0 {
		t.Fatalf("still open: %q", l)
	}
	e.must(e.s.RemovePort(e.ctx, e.org, p.ID, e.actor))
	e.sensorTick(2 * time.Minute)
	if l := e.openItems(rule); len(l) != 2 {
		t.Fatalf("open: %q", l)
	}
	for _, bad := range []struct {
		protocol, program string
		port              int
	}{{"sctp", "/x", 1}, {"tcp", "", 1}, {"tcp", "/x", 70000}, {"tcp", "/x", -1}} {
		if _, err := e.s.ExpectPort(e.ctx, e.org, "", bad.protocol, bad.port, bad.program, "", e.actor); err == nil {
			t.Errorf("%+v is accepted", bad)
		}
	}
}

func TestNobodyIsToldIsAFinding(t *testing.T) {
	e := newSensorEnv(t)
	const rule = "openlog.no-security-channel"
	open := func(want int) {
		t.Helper()
		e.advance(noChannelEvery)
		e.run()
		if n := e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND rule_id = $2 AND status = 'open'`, e.org, rule); n != want {
			t.Fatalf("%d findings, want %d", n, want)
		}
	}
	open(0) // nothing is watched yet
	e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, first_seen_at, last_sync_at) VALUES ($1, 'h1', 'h1', $2, $2)`, e.org, e.clock())
	open(0)
	e.advance(noChannelAfter)
	open(1)
	e.useChannels(e.channel("telegram"))
	open(0)
}

func TestCoverageTellsWhatIsWatched(t *testing.T) {
	e := newSensorEnv(t)
	e.exec(`DELETE FROM security_sensors WHERE org_id = $1`, e.org)
	cover := func(in CoverageInput) (*Coverage, map[string]Area) {
		t.Helper()
		c, err := e.s.Coverage(e.ctx, e.org, in)
		e.must(err)
		areas := map[string]Area{}
		for _, a := range c.Areas {
			areas[a.ID] = a
		}
		return c, areas
	}
	_, a := cover(CoverageInput{})
	if a[AreaChannels].Reason != WhyNoChannel || a[AreaSensors].Reason != WhyNoHosts || a[AreaScanNetwork].Reason != WhyNoScanner || a[AreaOutside].Reason != WhyNotSet || len(a) != 26 {
		t.Fatalf("an empty organization: %+v", a)
	}
	e.useChannels(e.channel("telegram"))
	e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, agent_os, last_sync_at) VALUES ($1, 'bare', 'bare', 'linux', $2), ($1, 'mac', 'mac', 'darwin', $2), ($1, 'full', 'full', 'linux', $2)`, e.org, e.clock())
	e.contact("full")
	e.exec(`UPDATE security_sensors SET status = '{"files":true,"processes":true,"connections":true}', status_at = $2 WHERE org_id = $1`, e.org, e.clock())
	e.settings(func(s *Settings) { s.DecoyUsers = []string{"svc-archive"} })
	c, a := cover(CoverageInput{SystemLog: map[string]bool{"full": true}, States: map[string]CheckState{
		"rule:openlog.ssh-login-new-source": {Active: true}, "rule:openlog.log-tampering": {Reason: IdleNoData}, "rule:openlog.sudo-refused": {Reason: IdleDisabled}}})
	if len(c.Hosts) != 2 || c.Hosts[0].HostID != "bare" || c.Hosts[0].Sensor != "none" || c.Hosts[0].Missing != 5 || c.Hosts[1].Missing != 0 || c.Hosts[1].Sensor != SensorOK {
		t.Fatalf("%+v", c.Hosts)
	}
	if x := a[AreaSensors]; x.State != CoverageOn || x.Reason != WhySomeHosts || x.On != 1 || x.Total != 2 {
		t.Fatalf("%+v", x)
	}
	if a[AreaReview].State != CoverageWaiting {
		t.Fatalf("%+v", a[AreaReview])
	}
	// Reviews by a reviewer of one's own are reviews too, and switched off they can be put back.
	e.exec(`INSERT INTO security_review_settings (org_id, provider, own_enabled, own_consent_version) VALUES ($1, 'own', true, 1)`, e.org)
	if _, b := cover(CoverageInput{}); b[AreaReview].State != CoverageOn {
		t.Fatalf("%+v", b[AreaReview])
	}
	e.exec(`UPDATE security_review_settings SET own_enabled = false WHERE org_id = $1`, e.org)
	e.must(e.s.undo(e.ctx, e.org, ProtectionReviewOff, "", map[string]any{"automatic": true}, e.actor))
	if x, err := e.s.ReviewSettings(e.ctx, e.org); err != nil || !x.Enabled || !x.Automatic || x.Provider != ProviderOwn {
		t.Fatalf("%+v %v", x, err)
	}
	if a[AreaChannels].State != CoverageOn || a[AreaDecoySSH].State != CoverageOn {
		t.Fatalf("%+v", a)
	}
	states := map[string]string{}
	for _, r := range c.Rules {
		states[r.ID] = r.State
	}
	if states["openlog.ssh-login-new-source"] != CoverageOn || states["openlog.log-tampering"] != CoverageWaiting || states["openlog.sudo-refused"] != CoverageOff {
		t.Fatalf("%v", states)
	}
	for _, x := range c.Techniques {
		if x.Name == "" || len(x.Rules) == 0 || len(x.Tactics) == 0 {
			t.Errorf("%+v", x)
		}
	}
	// A sensor that fell silent sees nothing.
	e.advance(sensorSilentAfter + time.Minute)
	if c, _ := cover(CoverageInput{}); c.Hosts[0].Sensor != SensorSilent && c.Hosts[1].Sensor != SensorSilent {
		t.Fatalf("%+v", c.Hosts)
	}
}

func TestImportFromAnotherTool(t *testing.T) {
	e := newEnv(t)
	e.exec(`INSERT INTO agent_hosts (org_id, host_id, host_name, last_sync_at) VALUES ($1, 'id-1', 'shop-1', $2), ($1, 'id-2', 'twin', $2), ($1, 'id-3', 'twin', $2), ($1, 'id-4', 'shop-10', $2)`, e.org, e.clock())
	e.observe(e.event("cron job", "k1", SeverityHigh))
	rule := e.only().RuleID
	far := e.clock().AddDate(2, 0, 0).Format(time.DateOnly)
	f := ImportFile{Format: ImportFormat, Version: ImportVersion,
		Exceptions: []ImportException{{RuleID: rule, Item: "cron*", Reason: "ours", ExpiresAt: far}, {RuleID: rule, Host: "nowhere", Reason: "x"}, {RuleID: rule, Host: "twin", Reason: "x"}, {RuleID: rule}},
		Expected:   []ImportExpected{{Kind: ExpectSSH, Host: "SHOP-1", User: "deploy", Network: "192.0.2.0/24", Reason: "deploys"}, {Kind: "ftp", Reason: "x"}},
		Outbound:   []ImportOutbound{{Host: "shop-1", Program: "/usr/bin/apt", Destination: "any", Port: 443}},
		Ports:      []ImportPort{{Port: 8080, Program: "image:example/app"}},
		DecoyUsers: []string{"svc-archive"},
		Notes:      []ImportNote{{Text: "Backups run at night. "}, {Scope: NoteHost, Value: "shop-1", Text: "test machine"}}}
	want := map[string]int{"exceptions": 1, "expected": 1, "outbound": 1, "ports": 1, "decoy_users": 1, "notes": 2}
	rows := func() int {
		return e.count(`SELECT (SELECT count(*) FROM security_exception_patterns WHERE org_id = $1 AND ended_at IS NULL) + (SELECT count(*) FROM security_expected WHERE org_id = $1 AND ended_at IS NULL)
			+ (SELECT count(*) FROM security_outbound_rules WHERE org_id = $1) + (SELECT count(*) FROM security_ports WHERE org_id = $1) + (SELECT count(*) FROM security_review_notes WHERE org_id = $1)`, e.org)
	}
	check := func(dry bool, stored, accepted int) {
		t.Helper()
		rep, err := e.s.Import(e.ctx, e.org, &f, dry, true, e.actor)
		e.must(err)
		if !maps.Equal(rep.Added, want) || len(rep.Problems) != 4 || rep.Accepted != accepted {
			t.Fatalf("dry %v: %+v", dry, rep)
		}
		if n := rows(); n != stored {
			t.Fatalf("dry %v: %d rows, want %d", dry, n, stored)
		}
	}
	check(true, 0, 1)
	check(false, 6, 1)
	check(false, 6, 1) // again: nothing twice
	if s := e.only().Status; s != StatusAccepted {
		t.Fatalf("the finding is %s", s)
	}
	set, err := e.s.Settings(e.ctx, e.org)
	e.must(err)
	if !slices.Equal(set.DecoyUsers, []string{"svc-archive"}) {
		t.Fatalf("%q", set.DecoyUsers)
	}
	// Without a person nobody would answer for the exceptions; without the permission no notes.
	rep, err := e.s.Import(e.ctx, e.org, &f, false, false, Actor{})
	e.must(err)
	if rep.Added["exceptions"] != 0 || rep.Added["notes"] != 0 || rep.Added["expected"] != 1 {
		t.Fatalf("%+v", rep)
	}
	for _, bad := range []ImportFile{{}, {Format: ImportFormat, Version: 2, DecoyUsers: []string{"a"}}, {Format: ImportFormat, Version: 1}} {
		if _, err := e.s.Import(e.ctx, e.org, &bad, true, true, e.actor); err == nil {
			t.Errorf("%+v is accepted", bad)
		}
	}
}
