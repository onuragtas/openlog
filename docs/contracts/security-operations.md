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

## 5. Changes that weaken the protection

Somebody who got hold of an administrator's session switches the alarm off first. Every change of that kind is told to the channels of security messages within seconds, whoever
made it: a person, an API key or another part of openlog. Nothing is delayed, so a change that is right works at once. The message names who did it and from which address, and
links to **Security → Coverage**, where one click undoes it.

| Told | Can be undone there |
|---|---|
| a rule is switched off; an own rule is deleted | yes |
| the severity of an own rule is lowered; learning is ended; strict mode is switched off | no |
| a channel gets no security messages any more, by its own settings, a routing rule or the security settings | yes, when it is switched off or was taken out of the security settings |
| a channel sends to another place | no |
| fewer findings are sent at once (threshold); the daily digest is switched off; decoy accounts are removed | digest and decoys |
| a mute that holds back every security message | yes, it deletes the mute |
| an exception for a whole rule on every host, or for several rules (§6) | yes |
| new outbound connections are not reported any more (§8) | yes |
| a security sensor is removed, its baseline is reset | no |
| scans are switched off, a target is switched off or deleted, a scanner is removed | the first two |
| a firewall for blocking is switched off or removed | no |
| reviews with AI, the check of program origins, or a custom check are switched off | yes; a deleted check not |
| host identity goes from `enforce` to `observe` or `off`; two-factor sign-in is not required any more | host identity |

**How it works.** All of these are in the audit log already, written in the transaction of the change. `openlog-alert` reads it every second and compares an entry with the one
before it where only the new value is stored. Which channels security messages reach is compared as a whole, over a week, because routing rules, channels and settings can each
take one away. Changes that follow each other within 20 seconds come together.

**Who is told.** The channels of severe findings, and the one that was taken away. A channel that was switched off still gets this one message, and no mute holds it back. One
that is deleted or gets another address is sent a last message directly, before nobody can any more; that is tried once. PagerDuty and Opsgenie get it only where there is
nothing else. The event of webhooks is `security.protection`.

`GET /api/v1/security/protection/changes` lists the changes of 400 days, `POST …/{id}/undo` undoes one (`security.write`; `409` when it cannot be or was undone).

## 6. Exceptions by pattern

An exception accepts one finding. The same expected thing on ten hosts is one decision, made with a pattern: a rule, a host or all of them, and what the finding is about, where
`*` stands for any text.

```json
{"rule_id": "openlog.sensor-web-account-shell", "host_id": "", "item": "www-data: /usr/bin/dash from /usr/bin/php*",
 "reason": "The shop makes its PDF invoices this way", "owner_user_id": "…", "expires_at": "2027-03-01T00:00:00Z"}
```

- It has a reason, an owner and an end, at most 90 days away, like every exception. Another one with the same rule, host and item takes its place.
- What it covers and is open is accepted at once. A finding that opens later is accepted when it opens, and nobody is told. Both show the exception.
- When it ends, or somebody ends it, what it covered is open again and is told like something new.
- `POST /security/exception-patterns/preview` says how many open findings it would accept. The console shows that before it saves.
- `*` alone is no rule. A pattern for a whole rule on every host, or for several rules, is possible and told like a rule that is switched off (§5).

At most 500 at a time. Audit log: `security.exception.pattern.create`, `security.exception.pattern.end`.

## 7. New listening ports

`openlog.host-new-port` (high, sent at once): a program listens on an address that other machines can reach, and did not in the host's first 7 days. It needs the infra agent
only, which sends its inventory as soon as the set of ports changes, so the finding is there within one to two minutes. It closes when nobody listens any more; a service that is
restarted does not tell you again.

| Counts | Left out |
|---|---|
| TCP, and UDP below 32768 | the loopback address; UDP 68, 546 and 5353, which clients hold |
| a port that a container publishes, by the name of its image, with or without Docker's proxy | a new version of the same image or program: numbers in a path do not count |
| ports above 32767 as one per program, because programs take another at every start | |

A host that openlog has known for more than 7 days starts with the ports it has at the moment of the update. **This is expected** in the finding allows the port for this host or for
all (`POST /security/findings/{id}/allow`) and closes the findings it covers.

## 8. The list of outbound connections starts by itself

What a host connected to during its first 7 days counts as allowed, and the first connection to somewhere else is `openlog.sensor-outbound` (high). Nobody has to switch anything
on. The learned connections are under **Security → Outbound connections** for review: allow one to keep it for good, or reject it, and the next connection is a finding.

So that this stays quiet:

- an address in the same /16 (IPv6: /32) as a learned one of the same program and port is known;
- a program that talked to more than 5 addresses on a port may talk to any on that port;
- an address that the same program of another host talks to is known;
- numbers in the path of a program do not count, so an upgrade is not a new program;
- of a program's new addresses, 5 a day are findings of their own. One finding, "many addresses", stands for the rest.

What a shell itself connected to is never learned. Connections inside the own network are not reported.

**This is expected** in the finding allows the connection for the host or for all. An organization that had switched the alerts on or off before this version keeps its decision, and
one that had not starts with everything its hosts connected to until the update. `PUT /security/outbound/alerts` takes `learned_counts: false` for a list with only what a
person allowed.

The price of quiet: somebody who is on the host in its first week, or who uses an address next to a known one, is not seen by this rule. The others still are.
