# Contract: Security findings (D-161)

openlog evaluates security rules over the logs it already stores, takes the results of external scanners, and keeps both as **findings**
with a status, an owner and a fix target.

This file is binding for the tables `security_*` (`migrations/postgres/0112_security_findings.sql`,
`0113_security_notifications.sql`), the package `internal/security` and the API `/api/v1/security/*`
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). PostgreSQL auth mode only.

## 1. Findings

| Part | Meaning |
|---|---|
| `source` | `rules` (log rules, §4), `openlog` (about a scan itself, §7) or the name of a scanner |
| `rule_id` | the rule, or the scanner's own id of the check |
| `kind` | `event`: it happened. `state`: it is so until it is fixed |
| `severity` | `critical`, `high`, `medium`, `low`, `info` |
| `subject` | what it is about: `type` (`host` with the `host.id`, or `image`, `repository`, `domain`…), `id`, `name` |
| `item` | tells findings of one rule on one subject apart, such as a user and address, a package or a port |
| `evidence` | at most 10 samples of at most 1 KiB: the first two and the newest ones |

**Identity.** Two observations are the same finding when `source`, `rule_id`, `subject.type`, `subject.id` and `item` are equal inside one
organization (`security_findings.fingerprint`, unique). None of them may hold a value that changes while the problem stays the same: no
line number, age, counter or time. "26 hours old" and "27 hours old" would be two findings.

**Text is foreign.** Titles, items and evidence come from monitored hosts and scanners. They are bounded, freed of control characters and
masked (passwords, tokens, keys, credentials in URLs) before they are stored, and every console and channel shows them as plain text.
Masking looks for the shape of a secret and cannot find one that looks like an ordinary word.

**Host identity.** `host_verified` says whether the newest observation of a finding came in a request that proved the host
([host-identity.md](host-identity.md)): `true`, `false` = not proven, which is not the same as forged, `null` = not recorded (an older version, or a scanner). It is recorded with
every log line when it is stored (`logs.host_verified`), never looked up afterwards, because "this host has a key" says nothing about who sent one line. The
evidence has it for every sample (`host.verified`). On a host that has a key, a line that is not proven is still reported but teaches the learning rules nothing.

## 2. Life of a finding

| Status | Meaning | Next |
|---|---|---|
| `open` | nobody has decided anything | acknowledge, accept, resolve |
| `acknowledged` | somebody works on it | reopen, accept, resolve |
| `accepted` | the risk is accepted until a date (an exception) | open when the exception ends |
| `resolved` | closed by a person (`manual`) or by a complete scan that no longer sees it (`fixed`) | open when it is seen again |

These rules are enforced in the store with the row locked, whoever writes:

- An event is counted once however often it arrives. After 1000 events the count of a finding stands still; its last-seen time moves on.
- An event finding is closed by a person only. A state finding is also closed by a complete run (§7).
- **Silence closes nothing.** A host that stops sending, a scan that fails and a scan that stops coming leave every finding as it is.
- A new event, or a run that sees the problem again, reopens a resolved finding. An acknowledged one stays acknowledged.

**Exceptions** need a reason, an owner who is a member of the organization, and an expiry at most 90 days away; the table refuses a longer
one. There is no permanent exception. When it ends the finding is open again: it reads as open from that moment, and is announced within about
a minute. A finding that is fixed and comes back during its exception is accepted again.

**Fix targets** are 1, 7, 30 and 90 days for critical, high, medium and low, counted from when the finding last became open. The organization
can change them. `info` has none.

Resolved findings are deleted after 400 days.

## 3. Permissions

| Permission | What | Who |
|---|---|---|
| `security.read` | findings, exceptions, rules, scans, settings | admin, owner |
| `security.write` | acknowledge, resolve, reopen, assign, note, accept, rules, settings | admin, owner |
| `security.ingest` | `POST /security/results` and `/security/results/sarif` | admin, owner, and API keys with the role `findings_writer` |

Findings say where an organization is weak, so members and viewers do not see them. The permissions are rows of the matrix in
`internal/auth/roles.go`; there is no way to give them to a single member yet.

`findings_writer` is a role for API keys only. Such a key can send results and do nothing else, not even read; use it for scanners.

Audit log: `security.finding.view` (every read of the details), `.acknowledge`, `.reopen`, `.resolve`, `.assign`, `.note`,
`security.exception.create`, `.revoke`, `security.rule.create`, `.update`, `.enable`, `.disable`, `.delete`, `security.settings.update`,
`security.results.ingest`.

## 4. Rules

A rule is a [Sigma](https://sigmahq.io) rule in YAML. What is not supported is refused when the rule is saved, with the reason; nothing is
ignored silently.

```yaml
title: Backup removed
id: acme.backup-tampering
level: high
logsource: {product: linux, service: backup}
detection:
  selection:
    message|contains: 'backup removed by'
  test:
    user: ci
  condition: selection and not test
openlog:
  finding: 'Backup removed by {user}'
  item: '{user}'
  remediation: Restore the backup and ask the user.
  extract:
    - 'removed by (?P<user>\S+)$'
  tests:
    - {expect: match, program: backup, message: 'backup removed by mallory'}
    - {expect: clean, program: backup, message: 'backup removed by ci'}
```

| Key | Supported |
|---|---|
| `id` | `a-z0-9._-`, at most 100. `openlog.` is reserved. It cannot change later |
| `level` | `critical`, `high`, `medium`, `low`, `informational` |
| `logsource` | `product: linux`; `service`: `sshd`, `sudo`, `su`, `cron`, `auditd`, `journald`, `auth` and `syslog` (any program), or a program's name. Or a `category` instead: `process_creation`, `network_connection`, `file_event`, over the events of the [security sensor](security-sensor.md) §6 |
| fields | `message`, `program`, `pid`, `unit`, `command`, `source`, `file.path`, `host.name`, `syslog.host`, and what `openlog.extract` finds |
| modifiers | `contains`, `startswith`, `endswith`, `re` (RE2), `re\|i`, `all`. Comparison ignores case, except `re`. No `*` and `?` wildcards |
| `condition` | `and`, `or`, `not`, parentheses, `1 of x*`, `all of x*`, `1 of them`, `all of them`. No `timeframe` and no aggregation; see `correlate` |

Every way to match needs a text of at least 4 characters that the message contains. ClickHouse filters by it; a rule without one would have to
read every log line.

The block `openlog` holds what Sigma has no word for:

| Key | Meaning |
|---|---|
| `extract` | RE2 patterns with named groups on the message. With any given, one of them has to match. `src_ip` also gives `src_net`: the address itself, or the /64 of an IPv6 address |
| `finding`, `item` | title and item, with `{field}`. `{pid}` and `{message}` are refused: every event would be a new finding |
| `learn` | `{value, days}`: report only values not seen on that host before. Learning takes `days` (default 7) from the later of: the host's system log first appeared, the rule was switched on |
| `correlate` | `{selection, extract, same, count, within}`: report only when at least `count` events of `selection` with equal `same` fields came before on the same host, at most 1 h earlier |
| `tests` | samples that must `match` or stay `clean`. A rule whose samples come out differently cannot be saved |

An organization can have 100 rules of its own. A learned or once reported value stays known: later logins from it update an open finding and do not
reopen a closed one. Switching a rule on starts its learning again.

**Built-in rules** (`internal/security/rules`), each with samples of Debian, Ubuntu and RHEL:

| Rule | Severity |
|---|---|
| `openlog.ssh-login-new-source` SSH login from an address new to the host | high |
| `openlog.ssh-success-after-failures` password login after 5 failures from the same address in 30 min | critical |
| `openlog.ssh-password-login` SSH login with a password | medium |
| `openlog.sudo-new-user` first use of sudo by a user | medium |
| `openlog.sudo-refused` sudo refused, or 3 wrong passwords | high |
| `openlog.account-created` account with a login shell created | high |
| `openlog.account-root-id` second account with user id 0 | critical |
| `openlog.privileged-group` member added to sudo, wheel, docker… | high |
| `openlog.password-changed` password changed | medium |
| `openlog.log-tampering` system log cleared, emptied or turned off with sudo or cron | critical |
| `openlog.journal-reset` journal rotated on request, or damaged and replaced | medium |
| `openlog.suspicious-command` download piped to a shell, network shell, hidden payload, cron job in /tmp | critical |

The rules over the events of the security sensor and about the hosts themselves (`openlog.sensor-*`, `openlog.host-*`) are in [security-sensor.md](security-sensor.md) §6.

## 5. Evaluation

Rules read what the operating system logs: journald, and the files syslog writes (`auth.log`, `secure`, `syslog`, `messages`, `cron`…).
Containers and applications are left out, because what they print proves nothing about the host. The infra agent sends these logs only when
told to (`logs.journald.enabled` or `logs.files`, both off by default); **without them no rule can match**. A line that a local user writes under
another program's name (`logger -t sshd`) is recognized in the journal and not in a file. A host that receives the logs of others over syslog is
reported as the host itself.

`openlog-alert` evaluates every organization once a minute, in two streams (built-in and own rules), each leased to one pod
(`security_rule_streams`). Nothing is missed and nothing counted twice:

- the cursor of a stream moves only after its findings are stored, so a crash repeats work and loses none; repeating is harmless (§2);
- each run reads the last 3 minutes again, and a run that hits its limit (50 000 candidate lines) continues where it stopped;
- every 5 minutes for the last 2 hours, and every hour for the last 3 days, the number of records of each ten minutes is compared with the number at
  its last evaluation, and what changed is evaluated again. This finds what an agent sends after an outage. Logs that arrive more than 3 days late
  are not evaluated.

Rules apply from the moment they are switched on, not to older logs. A query that is too large is retried with half the time range and never skipped;
`GET /security/rules` shows how far each stream has read and its last error. Metrics: `openlog_security_rule_runs_total`,
`openlog_security_findings_total`, `openlog_security_rule_lag_seconds`. `OPENLOG_SECURITY_RULES_ENABLED=false` stops the rules
([config.md](config.md)).

## 6. Notifications

Findings use the alert channels, routing rules, mutes and outbox of [alerting.md](alerting.md) §5; there is no second path.

- **At once:** `event` findings that are critical or high, and the states `openlog.sensor-silent` and `openlog.host-key-pending`, when they open or reopen. At most 30 per organization and hour; the rest waits for the
  digest, and the last message says so.
- **Daily digest:** everything else that opened, at `digest_hour` in `digest_timezone` (default 08:00 UTC). It is sent only when there is something
  new, and not to PagerDuty or Opsgenie.
- An open finding is never repeated.

Routing rules see the rule types `security_finding` and `security_digest`, the severity (`critical` → `critical`, `high` → `warning`, others → `info`)
and the labels `host.id`, `host.name`, `security.severity`, `security.source`, `security.rule`, `security.kind`, `security.subject`. When no rule matches,
the channels of the security settings are used; with none chosen, nothing is sent and the findings wait for the digest. A mute without `rule_ids`
that matches the labels postpones the message until it ends.

Webhooks get the events `security.finding` and `security.digest` in the usual payload, with the finding in the `incident` fields. A finding
that PagerDuty or Opsgenie was told about has to be closed there by hand.

## 7. Results of external scanners

`POST /api/v1/security/results` takes openlog's own format:

```sh
curl -fsS https://apm.resoft.org/api/v1/security/results \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" -H 'Content-Type: application/json' -d '{
  "run": {"id": "2027-01-05T02:00", "scanner": "nuclei", "scope": ["domain:example.com"], "status": "complete",
          "started_at": "2027-01-05T02:00:00Z", "next_within_seconds": 93600},
  "findings": [{"rule_id": "exposed-admin", "severity": "high", "title": "Admin page is public",
                "subject": {"type": "domain", "id": "example.com"}, "item": "443/tcp",
                "evidence": [{"text": "GET /admin 200"}]}]}'
```

`POST /api/v1/security/results/sarif` takes a SARIF 2.1.0 file as a tool wrote it, with the rest in the query:

```sh
curl -fsS "https://apm.resoft.org/api/v1/security/results/sarif?scanner=semgrep&run_id=$CI_JOB_ID&scope=repository:acme/shop&status=complete&started_at=$STARTED&next_within=26h" \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" -H 'Content-Type: application/sarif+json' --data-binary @results.sarif
```

| Field of `run` | Meaning |
|---|---|
| `scanner` | the tool, `a-z0-9._-`; the `source` of its findings. `rules` and `openlog` are reserved |
| `id` | the scanner's own id of this execution. Sending a finished run again changes nothing (`duplicate: true`) |
| `scope` | 1–100 names of what was looked at. Every finding is in one of them |
| `status` | `complete`: everything in the scope was looked at. `partial`: some of it. `failed`: nothing can be concluded |
| `started_at` | orders runs. One that started before the latest complete run of a scope is refused (`409`) |
| `more` | further requests with the same `id` follow; the run ends with the first request without it. For more than 5000 findings or 16 MiB |
| `next_within_seconds` | how soon the next run is expected |

**Only a complete run resolves findings:** the state findings of the same scanner, in the run's scopes, that the run did not report and nothing newer
did. Say `complete` only when the whole scope was looked at: an empty complete run closes everything in it.

A run that is `partial` or `failed`, that never sends its last request (6 hours), or that does not come within `next_within_seconds` opens the finding
`openlog.scan-failed` or `openlog.scan-overdue`; the next complete run closes it.

**SARIF.** Identity is rule, file and fingerprint, never the line; results of one rule in one file without a fingerprint are one finding that lists its
lines. Severity comes from `security-severity` (9, 7, 4), else from `level`. Suppressed, passed and absent results are left out. A
file that says that its tool failed, or that has no `results`, is recorded as `partial` whatever `status` says.

### 7.1 For code inside openlog

`security.Store.Observe` records events and `security.Store.ApplyRun` the result of a run; both keep the guarantees of §2. `Observe` needs an
`EventKey`, which identifies one event so that sending it again changes nothing. A source that knows whether the host was proven sets
`Observation.HostVerified`.

## 8. Storage

| Table | Holds |
|---|---|
| `security_findings`, `security_finding_history`, `security_finding_events` | findings, their history, and the keys of counted events (16 days) |
| `security_exceptions` | exceptions, past ones included |
| `security_settings`, `security_rules` | settings; own rules and switched-off built-in ones |
| `security_runs`, `security_scan_scopes` | runs (90 days) and the latest one per scanner and scope |
| `security_rule_streams`, `security_scan_buckets`, `security_learning`, `security_baselines` | state of the evaluation (§5); a learned value is forgotten after 180 days without use |

Findings, exceptions and rules are part of the organization's data export. Nothing is written to ClickHouse.
The tables of the security sensor are in [security-sensor.md](security-sensor.md).
