//go:build integration

package security

import (
	"fmt"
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
