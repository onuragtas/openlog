//go:build integration

package security

import (
	"testing"
	"time"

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
