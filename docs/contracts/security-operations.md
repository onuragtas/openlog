# Contract: Watching the watcher (D-185)

What openlog does so that its own protection does not fail or get switched off without anybody noticing, and the settings that go with the rules of
[security.md](security.md). Binding for `migrations/postgres/0156_security_operations.sql`.

## 1. Decoy SSH accounts

Name up to 20 accounts under **Security → Settings** that exist nowhere. Leave the name where only an intruder would read it: in an old
`~/.ssh/config`, in a script, in a note on the file server. A login attempt with it opens `openlog.ssh-decoy-account` (critical, sent at once), whether it failed or
not. Do not create the account on any host.

A name that scanners try anyway (`admin`, `backup`, `oracle`…) is refused, because it would report the noise of the internet.
Needs the system log of the hosts (§2).

## 2. The system log of every watched host

The rules about logins, sudo, accounts and a cleared log read the system log, which the infra agent sends only when told to. Without it they are blind, and a blind
host looks like a quiet one.

**Finding.** `openlog.host-no-system-log` (high, sent at once) opens for a host whose security sensor reports and whose system log does not arrive: no journal and no file of
syslog (`auth.log`, `secure`, `syslog`, `messages`…). Logs of applications do not count. It closes by itself when a line arrives.

| The host | Reported after |
|---|---|
| never sent a system log | 1 hour after the sensor's first report |
| logs in at least four of five hours, which every host with cron does | 70 minutes without a line |
| logs seldom | 26 hours without a line |

Checked every 5 minutes. A host of which nothing at all was stored for 10 minutes is not judged, and neither is any while openlog's own ingest was down.

**Installing.** `install.sh --with-security-agent` switches `logs.journald.enabled` on, unless the agent already reads the journal or a syslog file under `/var/log`. To refuse:
`--no-system-log`, which is remembered in `/etc/openlog-infra-agent/no-system-log`. `--with-system-log` does it without the sensor. A run without either flag on a host that
has the sensor and sends no system log says so and changes nothing. By hand, on an existing host:

```sh
sudo openlog-infra-agent -configure -system-log on
sudo systemctl restart openlog-infra-agent
```

`-system-log auto` leaves a configuration alone that reads the system log already, and `off` switches the journal off. Comments and everything else in the file stay.

## 3. A journal that lost its newest entries

journald deletes its oldest entries when it needs room. Every 5 minutes, and when it starts, the infra agent looks whether the entry it had read last is still there. One
that is gone was deleted by somebody, and the agent says so in the host's log: `openlog.journal-lost` (high). `openlog.journal-reset` (medium) reads what journald itself
writes about a rotation; removing the files writes nothing.

Not reported: an entry older than a day (an hour after a start of the agent), and a reboot of a host that keeps its journal in memory only.
Needs an infra agent of this version and `logs.journald`.

## 4. When the protection itself stands still

openlog can accept and store data while nobody evaluates it. The [heartbeat](../operations/server-health.md) to an outside service therefore also stops when

- the built-in rules of an organization were not evaluated for 10 minutes, or are 10 minutes behind;
- the events of security sensors were not evaluated for 10 minutes;
- a security finding that is to be sent, or a notification that is due, has been waiting for 15 minutes. One that failed and is tried again later, or that a mute holds
  back, does not count.

After three minutes in a row the same is a message about openlog itself ("openlog does not watch for attacks"), as far as messages still go out. The console shows the reason
under **Settings → Server → Heartbeat**. With `OPENLOG_SECURITY_RULES_ENABLED=false` only the delivery of notifications is looked at.
