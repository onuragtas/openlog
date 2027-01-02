# Contract: Security findings (D-161)

openlog evaluates security rules over the logs it already stores, takes the results of external scanners, and keeps both as **findings**
with a status, an owner and a fix target.

This file is binding for the tables `security_*` (`migrations/postgres/0112_security_findings.sql`,
`0113_security_notifications.sql`), the package `internal/security` and the API `/api/v1/security/*`
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). PostgreSQL auth mode only.

## 1. Findings

| Part | Meaning |
|---|---|
| `source` | `rules` (log rules, §4), `openlog` (about a scan itself, §7), `openlog-checks` (a query of the organization, [custom-checks.md](custom-checks.md)) or the name of a scanner |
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
a minute. A finding that is fixed and comes back during its exception is accepted again. A finding that says openlog no longer sees something (the sensor is silent or loses events, logs were cut, the audit log of a database stopped, a custom check does not report, the backup is not tested) can be accepted for at most 7 days: an accepted one would keep that quiet.

**Fix targets** are 1, 7, 30 and 90 days for critical, high, medium and low, counted from when the finding last became open. The organization
can change them. `info` has none.

Resolved findings are deleted after 400 days.

## 3. Permissions

| Permission | What | Who |
|---|---|---|
| `security.read` | findings, exceptions, rules, scans, settings | admin, owner, and API keys with the role `security_reader` |
| `security.write` | acknowledge, resolve, reopen, assign, note, accept, rules, settings | admin, owner |
| `security.review.manage` | settings, key and notes of reviews with AI ([security-review.md](security-review.md)); asking for a review is `security.write` | admin, owner, signed in; on a device after a step-up |
| `security.block` | approve blocking an address at the firewall, set up firewalls ([blocking.md](blocking.md)) | admin, owner; on a device after a [step-up](api.md#step-up-on-a-device) |
| `security.checks.manage` | writing custom checks and trying their queries ([custom-checks.md](custom-checks.md) §7) | admin, owner; on a device after a step-up |
| `security.ingest` | `POST /security/results` and `/security/results/sarif` | admin, owner, and API keys with the role `findings_writer`; the role `scanner` for the scan it holds |
| `security.reports.ingest` | `POST /security/dmarc/reports` ([dmarc.md](dmarc.md)) | admin, owner, and API keys with the role `findings_writer` |
| `security.builds.ingest` | `POST /security/builds` ([program-origin.md](program-origin.md)) | admin, owner, and API keys with the role `build_writer` |

Findings say where an organization is weak, so members and viewers do not see them. The permissions are rows of the matrix in
`internal/auth/roles.go`; there is no way to give them to a single member yet.

`findings_writer` is a role for API keys only. Such a key can send results and DMARC reports and do nothing else, not even read; use it for scanners of your own. openlog's own scanner has its own role and permissions ([scanner.md](scanner.md) §1).

`build_writer` is a role for API keys only as well. Such a key says what a CI built and does nothing else, not even read. It is not `findings_writer`, because what it sends makes findings disappear.

`security_reader` is a role for API keys only, too. Such a key reads what a `viewer` key reads and has `security.read`, and it changes nothing. Use it for tools that analyse
findings, such as [`openlog-mcp`](../operations/mcp.md): an attacker chooses part of the text of a finding, and the key of a tool that reads it should not be able to close one. Creating one needs an admin or owner.

Audit log: `security.finding.view` (every read of the details), `security.finding.timeline` (§9), `security.finding.evidence` (what the sensor wrote down, [security-sensor.md](security-sensor.md) §11), `.acknowledge`, `.reopen`, `.resolve`, `.assign`, `.note`,
`security.exception.create`, `.revoke`, `security.rule.create`, `.update`, `.enable`, `.disable`, `.strict`, `.delete`, `security.learning.end`, `security.learned.remove`, `security.expected.add`, `.remove` (§4.1), `security.settings.update`,
`security.results.ingest`. Those of custom checks are in [custom-checks.md](custom-checks.md) §7.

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
| `logsource` | `product: linux`; `service`: `sshd`, `sudo`, `su`, `cron`, `auditd`, `journald`, `auth` and `syslog` (any program), or a program's name. Or a `category` instead: `process_creation`, `network_connection`, `file_event`, over the events of the [security sensor](security-sensor.md) §6, or `database_activity`, over the log of a watched database ([custom-checks.md](custom-checks.md) §5) |
| fields | `message`, `program`, `pid`, `unit`, `command`, `source`, `file.path`, `host.name`, `syslog.host`, and what `openlog.extract` finds |
| modifiers | `contains`, `startswith`, `endswith`, `re` (RE2), `re\|i`, `all`. Comparison ignores case, except `re`. No `*` and `?` wildcards |
| `condition` | `and`, `or`, `not`, parentheses, `1 of x*`, `all of x*`, `1 of them`, `all of them`. No `timeframe` and no aggregation; see `correlate` |

Every way to match needs a text of at least 4 characters that the message contains. ClickHouse filters by it; a rule without one would have to
read every log line.

The block `openlog` holds what Sigma has no word for:

| Key | Meaning |
|---|---|
| `extract` | RE2 patterns with named groups on the message. With any given, one of them has to match. `src_ip` also gives `src_net`: the address itself, or the /64 of an IPv6 address, and `src_listed`: `c2`, `hijacked` or `tor` when it is on a public list (§13), else empty. A sample says so with `listed` |
| `finding`, `item` | title and item, with `{field}`. `{pid}` and `{message}` are refused: every event would be a new finding |
| `learn` | `{value, days}`: report only values not seen on that host before. Learning takes `days` (default 7) from the later of: the host's system log first appeared, the rule was switched on |
| `expected` | `{kind, finding}`, built-in rules only: expected entries of this kind apply, and the rule has a strict mode with its own title (§4.1) |
| `correlate` | `{selection, extract, same, count, within}`: report only when at least `count` events of `selection` with equal `same` fields came before on the same host, at most 1 h earlier |
| `tests` | samples that must `match` or stay `clean`. A rule whose samples come out differently cannot be saved |

An organization can have 100 rules of its own. A learned or once reported value stays known: later logins from it update an open finding and do not
reopen a closed one. Switching a rule on starts its learning again. What a person can see and change of it is in §4.1.

**Built-in rules** (`internal/security/rules`), each with samples of Debian, Ubuntu and RHEL. Rules, findings and notifications are English; the consoles show what
openlog wrote itself in Turkish too, by the id of the rule (`web/src/i18n/rules.tr.json`):

| Rule | Severity |
|---|---|
| `openlog.ssh-login-new-source` SSH login from an address new to the host; in strict mode every one that is not expected | high |
| `openlog.ssh-success-after-failures` password login after 5 failures from the same address in 30 min | critical |
| `openlog.ssh-guessing-inside` more than 20 failed SSH logins within 10 min from a private address (10/8, 172.16/12, 192.168/16, 100.64/10, fc00::/7); from the internet this is noise and is not reported | high |
| `openlog.ssh-password-login` SSH login with a password | medium |
| `openlog.ssh-login-listed` SSH login from an address on a list of malware control servers or criminal networks (§13) | critical |
| `openlog.ssh-login-tor` SSH login through Tor; one finding per account | high |
| `openlog.ssh-decoy-account` somebody tried a decoy SSH account ([security-operations.md](security-operations.md) §1); off until one is named | critical |
| `openlog.sudo-new-user` first use of sudo by a user; in strict mode every one that is not expected | medium |
| `openlog.sudo-refused` sudo refused, or 3 wrong passwords | high |
| `openlog.su-refused` su refused 3 times within 10 min for one user | high |
| `openlog.account-created` account with a login shell created | high |
| `openlog.account-root-id` second account with user id 0 | critical |
| `openlog.privileged-group` member added to sudo, wheel, docker… | high |
| `openlog.password-changed` password changed | medium |
| `openlog.account-shell` an account that was closed for logins was given a shell | high |
| `openlog.account-changed` account deleted or unlocked, or its user id or shell changed | medium |
| `openlog.log-tampering` system log cleared, emptied or turned off with sudo or cron | critical |
| `openlog.journal-reset` journal rotated on request, or damaged and replaced | medium |
| `openlog.no-security-channel` no channel gets a severe finding ([security-operations.md](security-operations.md) §13) | high |
| `openlog.journal-lost` the newest entries of the journal were deleted ([security-operations.md](security-operations.md) §3) | high |
| `openlog.suspicious-command` download piped to a shell, network shell, hidden payload, cron job in /tmp | critical |

Four more are about the sign-in of openlog itself (`logsource: {product: openlog, category: sign_in}`, built-in rules only). They read the failed sign-ins the API counted ([postgres.md](postgres.md)) for the members of the organization,
need no log and no host, and are evaluated every minute. The subject is the account (`account`, with the e-mail address as its name) or the address (`address`).

| Rule | Severity |
|---|---|
| `openlog.signin-failures` 10 failed sign-ins for one account in an hour, or 20 in a day; one event per hour | medium |
| `openlog.signin-after-failures` a sign-in from a place the account had never used, after 5 failures from there or 10 from anywhere within the hour before | high |
| `openlog.signin-code-failures` right password and wrong second factor, 5 times in an hour | high |
| `openlog.signin-many-accounts` failed sign-ins for 5 accounts of the organization from one address in an hour | medium |

The rules over the events of the security sensor and about the hosts themselves (`openlog.sensor-*`, `openlog.host-*`), and about how a host is set up (`openlog.posture-*`), are in [security-sensor.md](security-sensor.md) §6 and §10, those about databases and custom checks (`openlog.database-*`, `openlog.check-*`) in [custom-checks.md](custom-checks.md) §5 and §6, those about DMARC reports
(`openlog.dmarc-*`, `logsource: {product: openlog, category: dmarc}`) in [dmarc.md](dmarc.md) §3, those about openlog's own backups (`openlog.installation-*`, category `installation`, subject `installation`, in the organization that is told about problems of openlog) in [server-health.md](../operations/server-health.md#the-weekly-restore-test), and those about the origin of programs (`openlog.program-*`, `openlog.image-unknown-origin`, category `program_origin`) in
[program-origin.md](program-origin.md) §5. These categories are for built-in rules only.

### 4.1 Learning, expected entries and strict mode

A rule that learns says nothing about what is new until it is done, and whoever is already inside by then counts as normal. Both consoles therefore say which rules learn, per host until when,
which rules report from the start, and which hosts with an agent send no system log at all, so that no rule over the log sees anything there (`GET /security/learning`). The daily digest and the test message of a channel that
findings go to say it too.

**What was learned** (`GET /security/learned`): for SSH logins the user with the source, for sudo the user with the target user, for the outbound allowlist the connections of [security-sensor.md](security-sensor.md) §6, for the first program of a person (`openlog.sensor-new-program`) the person with the program, each
per host with first and last time and a count. SSH is still compared by source: a second user from a known address is not new, and is listed. The count is a lower bound: a line that arrives after a later one of the same entry is not
counted. What a version before this one learned has no user and no count.

- **Removing** an entry makes the next occurrence new, also while the host still learns. A source stays known while another user stands behind it. A removed connection is reported only when alerts are on, the host has learned and no rule allows it.
- **Ending the learning** (`POST /security/learning/end`) for everything, one rule, one host or both counts for what had begun to learn before that moment. A host that appears later still learns for its own 7 days (14 for the programs of people). Every end is
  kept, and an event is judged by the time it happened: a log from before the end that arrives after it is learned, not reported.

**Expected entries** (`security_expected`) say what is normal without learning it:

| `kind` | Compares | Needs |
|---|---|---|
| `ssh_login` | user, address or network, host | a user or a network |
| `sudo` | user, target user, command, host | a user |

An empty field is any. `command` is the whole command line with its full path, in which `*` is any text; it is not a regular expression. A bare name is refused, because it would also cover a program of that name in a directory
anybody can write to. A line of sudo that contains `USER=` or `COMMAND=` twice is only covered by an entry without target user and command: the directory and the arguments are chosen by the user.

What an entry covers is not reported by the rule and teaches nothing. Every other rule still sees it: a login with a password, from a listed address or after failures is reported as before. An entry has a reason and can have an end;
unlike an exception it needs none. After its end, or when a person removes it, the next occurrence is new, whatever was learned before. Adding one closes the open findings it covers completely, and the one it was added from ("This is expected").
`POST /security/expected/import` reads lines of user, network and host; with an error in one line nothing is stored. An organization can have 2000.

**Strict mode** (`PUT /security/rules/{id}/mode`), off by default, for `openlog.ssh-login-new-source` and `openlog.sudo-new-user`: from that moment everything that is not expected is reported, learned or not, with a severity of its own if
one is chosen. There is one finding per user, source or target user, host and day (UTC); further occurrences of the day are added to it, and do not open it again when somebody closed it. The day is part of the `item`, the one exception to
§1: a login of tomorrow is another event, not the same problem. Learning goes on in the background, so that switching strict mode off does not start from nothing.

Those of the category `scan_change` say what is new since the last scan of a GitHub account, a domain or a network ([scanner.md](scanner.md) §4.4). They are events about the target of the scan:

| Rule | Severity |
|---|---|
| `openlog.github-access-key` new SSH key on a GitHub account | high |
| `openlog.github-signing-key` new key for signing commits | high |
| `openlog.github-email` new e-mail address on a GitHub account | high |
| `openlog.github-app` new app in a GitHub organization | high |
| `openlog.github-member` new member of a GitHub organization | medium |
| `openlog.github-collaborator` somebody from outside got access to a repository, or may do more | high |
| `openlog.github-deploy-key` new deploy key | high |
| `openlog.github-webhook` new webhook, or another receiver | high |
| `openlog.github-repository-public` a private repository was made public | critical |
| `openlog.github-repository-new-public` new public repository | medium |
| `openlog.github-repository-gone` a repository was deleted or moved | high |
| `openlog.github-workflow-changed` workflow changed without a pull request | medium |
| `openlog.github-workflow-stranger` the same by a bot, by nobody GitHub knows, or by somebody new to the repository | high |
| `openlog.github-clone-spike` private repository cloned unusually often | high |
| `openlog.domain-name-servers` name servers of a domain changed | high |
| `openlog.domain-mail-servers` mail servers of a domain changed | high |
| `openlog.domain-certificate-name` certificate for a name that no earlier one had | medium |
| `openlog.domain-lookalike-active` a similar domain name began to take e-mail | high |
| `openlog.domain-lookalike-registered` a similar domain name was registered | medium |
| `openlog.machine-port-new` new open port on a machine without an agent ([discovery.md](discovery.md) §5) | medium |

What is in container images and what the internet reaches (`container_image`, `exposure`) is in §15 and §16.

### 4.2 A rule as a form

Both consoles write rules with a form, and the YAML above stays what is stored (D-197). The mapping is on the server, so that there is one of it: `POST /security/rules/form` takes YAML and returns the form, takes a form and returns YAML, or takes a log line and returns a form to start from. `GET /security/rules/templates` has
rules to start from, and `GET /security/rules/lines` the newest lines of the system log, one of each shape.

- **Conditions** are groups that all have to hold: `all` (rows that are true together), `any` (one of several sets of rows), `except` (none of them). A row has a field, a comparison and values, one of which has to fit. Names of selections are not kept; a rule written by the form calls them `selection`, `one_of` and `except`.
- **What a form cannot show** is never guessed. `form` is then null and `form_reason` says why: `nested` (an alternative that itself has alternatives inside), `expected` and `builtin_source` (built-in rules only), `broken` (it does not compile), `other`. A form is only returned when writing and reading it again gives the same form. `status`, `author`, `date`, `modified`, `license` and
  `logsource.definition` have no place in it and are kept under `other`.
- **Comments and the layout of the YAML** are kept as long as nobody changes the rule with the form. A change there writes the YAML anew.
- **Values of a line:** instead of a pattern a request can send a line and `marks` (name, start, end in UTF-16 units). The pattern takes as little of the text before as is needed to find the right place, and lets numbers and other known values around it differ. It is refused (`mark_unclear`) when it would not find exactly what was marked.
- **Copying a built-in rule** (`copy: true`) leaves out its id and its `expected` block.

Every built-in rule over a source an organization can use fits the form.

### 4.3 Trying a rule

`POST /security/rules/preview` tries a rule, as YAML or as a form, and stores nothing. It needs `security.write`, as storing a rule does. The answer has

- **problems**, each with a code, the key of the YAML, a message, and for a condition its place in the form;
- **lines**: for each line that was sent, whether it matches, where in the text the conditions and values were found, the title and item, and otherwise every condition that did not hold;
- **tests**: the same for the samples of the rule. `valid` is true when it compiles and all of them come out right;
- **run**: what it would have done with what is stored of the last hour, day or 7 days: events that matched, findings, their spread over time, up to 20 examples, up to 5 events that did not match, the message a chat would get, and samples the rule could carry.

It is the code of the evaluation (§5) that runs: the same filter in ClickHouse, the same matching, correlation and identity of findings, and secrets masked the same way. What it cannot show is said in `notes`: a rule that learns is silent first, and the findings are what it would have learned (`learning`); exceptions do not apply to the events
`correlate` counts (`repeat_except`); openlog's own scanner was left out (`scans`); the state of a file before the period is unknown (`files_unknown`); `NewProgram` is only known to the evaluation (`new_program`). Exceptions and accepted risks are not looked at, because they belong to findings that exist.

Limits: 12 seconds, 50 000 events that pass the filter, 20 lines, one preview at a time per organization and API process (another waits 4 seconds and then gets 429). A period that holds more is read from its newest end; `covered_from` says how far and `limit` why. Files are played from the oldest report on, so there `covered_to` can be earlier.

## 5. Evaluation

Rules read what the operating system logs: journald, and the files syslog writes (`auth.log`, `secure`, `syslog`, `messages`, `cron`…).
Containers and applications are left out, because what they print proves nothing about the host. The infra agent sends these logs only when
told to (`logs.journald.enabled` or `logs.files`, both off by default); **without them no rule can match**. A line that a local user writes under
another program's name (`logger -t sshd`) is recognized in the journal and not in a file. A host that receives the logs of others over syslog is
reported as the host itself.

What openlog's own scanner causes in a host's log during a scan is left out under narrow conditions and kept with the scan ([scanner.md](scanner.md) §6).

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

- **Severe ones:** `event` findings that are critical or high (`notify_severity` in the settings: critical only, high, medium or low and above), and the states `openlog.sensor-silent`, `openlog.host-key-pending`, `openlog.host-exploited-package`, `openlog.program-changed`, of custom checks and of database audits, and the critical ones of a host's setup (`openlog.posture-*`), when they open or reopen; and a milder event that makes an attack (§14)
  high or critical. At most 30 per organization and hour; the rest waits for the digest, and the last message says so.
- **One message per host and minute.** A critical finding goes out at once. A high one waits up to a minute for others about the same host, and they come as one message; a critical one takes along what waits. Telegram, Slack, Teams
  and e-mail get them together. Webhooks, PagerDuty and Opsgenie get one message per finding, because their receivers keep count by finding. What is acknowledged or closed within that minute is not sent.
- **Daily digest:** everything else that opened, at `digest_hour` in `digest_timezone` (default 08:00 UTC). It is sent only when there is something
  new, and not to PagerDuty or Opsgenie. While rules learn it says which ones and until when (§4.1).
- An open finding is never repeated.

**Vulnerable packages.** Most vulnerabilities of installed packages raise no finding: a host has hundreds, and the list of vulnerabilities is the place to
work through them. One does, `openlog.host-exploited-package` (high): a package with a vulnerability from CISA's catalog of exploited ones, with or without a
fix. There is one finding per host and package; a further exploited vulnerability of the same package does not open a second one. Packages that are known
not to run, such as an old kernel, are left out. Checked every five minutes against what the matcher concluded, it closes when the package was updated. Libraries of
applications are treated the same way: `openlog.app-exploited-library` (high) is one finding per service and library ([apm.md](apm.md) §14), sent at once, and closes when no host runs the vulnerable version any more.

Routing rules see the rule types `security_finding` and `security_digest`, the severity (`critical` → `critical`, `high` → `warning`, others → `info`)
and the labels `host.id`, `host.name`, `security.severity`, `security.source`, `security.rule`, `security.kind`, `security.subject`. When no rule matches,
the channels of the security settings are used; with none chosen, nothing is sent and the findings wait for the digest. A mute without `rule_ids`
that matches the labels postpones the message until it ends.

**What a message says.** Where, how severe and what; then the command or the log line, the address with what is known about it (§13), the user and how they logged in, the program and what started it, the container or unit, and when, in
`digest_timezone`. All of it is from the context (§12), as plain text and bounded. To find these out a message waits at most 1.5 seconds; what is not known by then is missing from it and is on the page later. Another finding of an attack people
were told about is "Added to an attack", with the severity of the attack; a critical one always comes in full.

Webhooks get the events `security.finding` and `security.digest` in the usual payload, with the finding in the `incident` fields. `security.finding` also has `findings` (`id`, `rule_id`, `severity`, `title`, `subject`, `facts`, `context`, first and last
time, `occurrences`) and, for an attack, `attack` (`id`, `severity`, `findings`, `hosts`, `reason`). A finding
that PagerDuty or Opsgenie was told about has to be closed there by hand.

The verdict of an automatic [review with AI](security-review.md) follows a finding as the event `security.review`.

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
| `scanner` | the tool, `a-z0-9._-`; the `source` of its findings. `rules`, `openlog` and names that begin with `openlog-` are reserved |
| `id` | the scanner's own id of this execution. Sending a finished run again changes nothing (`duplicate: true`) |
| `scope` | 1–100 names of what was looked at. Every finding is in one of them |
| `status` | `complete`: everything in the scope was looked at. `partial`: some of it. `failed`: nothing can be concluded |
| `started_at` | orders runs. One that started before the latest complete run of a scope is refused (`409`) |
| `more` | further requests with the same `id` follow; the run ends with the first request without it. For more than 5000 findings or 16 MiB |
| `next_within_seconds` | how soon the next run is expected |
| `not_judged` | ids of rules that this run could not look at, at most 200. A complete run leaves their findings as they are |

**Only a complete run resolves findings:** the state findings of the same scanner, in the run's scopes, that the run did not report and nothing newer
did. Say `complete` only when the whole scope was looked at: an empty complete run closes everything in it.

A run that is `partial` or `failed`, that never sends its last request (6 hours), or that does not come within `next_within_seconds` opens the finding
`openlog.scan-failed` or `openlog.scan-overdue`; the next complete run closes it.

**SARIF.** Identity is rule, file and fingerprint, never the line; results of one rule in one file without a fingerprint are one finding that lists its
lines. Severity comes from `security-severity` (9, 7, 4), else from `level`. Suppressed, passed and absent results are left out. A
file that says that its tool failed, or that has no `results`, is recorded as `partial` whatever `status` says.

**Go: is the flaw reached at all?** [govulncheck](https://go.dev/doc/security/vuln/) writes SARIF with the level `error` when your code calls the vulnerable function, `warning` when it only imports the package and `note` when it only requires the module.
The first is high here, and the other two are low. The script below does this for every module of a repository.

The result of a tool that looks for secrets (gitleaks, TruffleHog) is high when it says nothing about severity. A ready script for a CI is in [operations/repository-scans.md](../operations/repository-scans.md).

[openlog-scanner](scanner.md) uses the same format for its own scans.

**What attackers use.** Each finding of a run, whoever sent it, is compared with [CISA's catalog of known exploited vulnerabilities](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) by the CVEs in its rule id, title, item and the evidence attribute `cve`. Links in `references` do not count, because advisories name
others there. One that is in the catalog gets `known_exploited` in its context (§12), is raised from high to critical and from anything lower to high, and is sent at once. When the catalog grows, the next run marks what is open.

### 7.1 For code inside openlog

`security.Store.Observe` records events and `security.Store.ApplyRun` the result of a run; both keep the guarantees of §2. `Observe` needs an
`EventKey`, which identifies one event so that sending it again changes nothing. A source that knows whether the host was proven sets
`Observation.HostVerified`.

A source that reports a change on a host, such as a file that is not what it was, sets `Observation.Change`; the deployments near it are then
looked up (§10). A source that records processes, connections or file changes implements `security.HostEventSource` and is given to the API
with `Server.SetHostEvents`; the timeline (§9) shows them, and says `unavailable` while there is none.

## 8. Storage

| Table | Holds |
|---|---|
| `security_scan_fact_sets`, `security_scan_facts` | what the last scan saw, to tell what is new ([scanner.md](scanner.md) §4.4) |
| `container_images` | the images that run, with their vulnerable packages (§15); replaced with every match |
| `security_exposure_settings`, `security_exposure` | what an organization chose about its public addresses, and the last answer for each (§16) |
| `security_findings`, `security_finding_history`, `security_finding_events` | findings, their history, and the keys of counted events (16 days) |
| `security_exceptions` | exceptions, past ones included |
| `security_settings`, `security_rules` | settings; own rules and switched-off built-in ones |
| `security_runs`, `security_scan_scopes` | runs (90 days) and the latest one per scanner and scope |
| `security_rule_streams`, `security_scan_buckets`, `security_learning`, `security_baselines` | state of the evaluation (§5); a learned value is forgotten after 180 days without use |
| `security_learned_items`, `security_learning_ends` | who stands behind a learned value (180 days without use), and where a person ended the learning (60 days) (§4.1) |
| `security_expected` | expected entries; an ended one is kept for 190 days, because what it covered is new after it (§4.1) |
| `security_notices` | severe findings that wait to be sent (§6) |
| `security_address_lists`, `security_address_list_entries` | the public lists of bad addresses, for the whole installation (§13) |
| `security_address_info` | reverse DNS and network of public addresses, for the whole installation (asked again after 7 days, deleted after 30) |
| `security_address_settings`, `security_address_reports` | what an organization chose, with its encrypted AbuseIPDB key, and the answers to it (30 days) |
| `security_attacks`, `security_attack_findings` | attacks and their findings (§14) |

Findings, attacks, exceptions, rules, learned and expected entries and linked Telegram accounts are part of the organization's data export. Nothing is written to ClickHouse.

## 9. Timeline of a finding

`GET /api/v1/security/findings/{id}/timeline` lists what openlog knows about the same host, service or address around a finding, ordered by
time (D-164). Admin or owner; every read is audited as `security.finding.timeline`.

**It shows correlation and not causation.** The events are close in time, and `relation` says what else they share with the finding. Nothing
says that one caused another, and the answer carries `"basis": "correlation"` so that no reader loses that.

| Source | Shows | Looked up by |
|---|---|---|
| `findings` | the finding's own evidence; other findings that were seen, opened or closed | same subject, or an address the finding names |
| `requests` | `request_probe`: requests for paths such as `/.env` or `/.git/`, or from known scanning tools, and how many were answered with success. `status_burst`: at least 10 refused (401, 403), 20 missing (404) or 10 failed (5xx) in a minute. `new_route`: a route not used in the 7 days before. `address_requests`: requests from an address the finding names, to any service | host, service, address |
| `errors` | error groups, marked `new` when nobody had seen them before | host, service |
| `logins` | SSH logins, failed ones grouped by address and ten minutes, `sudo` and `su` | host |
| `changes` | inventory changes between two snapshots that overlap the window | host |
| `deployments` | deployments of the services on the host | host, service |
| `host_events` | processes, connections and file changes a sensor recorded | host |

`before` and `after` (default `1h`, at most `24h`) are counted from `at`: by default the newest event of an event finding, and the moment a state finding
opened. Each source adds at most 200 events; the `limit` (300) closest to `at` are kept.

**`sources` says what the list cannot show.** A source that failed, was cut or does not exist here is named with its status, because an empty list
must not read as "nothing happened". What is older than its retention is gone without a mark: traces are kept 7 days, logs 14 and changes 90 by default.

Limits:

- Requests are counted from stored traces. A sampled service needs more requests to reach a threshold, and a rare probe can be missing.
- A request is found by address only when the span has one: `client.address`, `http.client_ip`, `network.peer.address`, `net.sock.peer.addr` or
  `net.peer.ip`. Few openlog agents send it, and behind a proxy the peer is the proxy.
- An address comes from the finding's item and from evidence attributes such as `src_ip`, at most 5. Logins need the system logs of the host (§5).
- Paths are shown without their query, and credentials are masked. All titles and details are foreign text.

## 10. Deployments next to a change

A change in the minutes of a release is usually the release. openlog names the deployments ([apm.md](apm.md) §12) of the host's services next to a change
and sorts it lower. **It never hides it.**

- **Window:** the first request of a new version comes at most 30 minutes after the change, or at most 15 minutes before it.
- **Inventory changes** ([api.md](api.md#inventory-changes)): `during_deployment` is true when a release usually changes the category (package, port, unit,
  service, container) and the two snapshots are at most 3 hours apart. Within a snapshot such a change is listed last, and `sort=relevance` lists all of them last.
  A new user or kernel module keeps its place, whatever was deployed.
- **Findings** that report a change (§7.1) get `deployments` when *every* change they count was inside a window. They are sorted after other findings
  of the same severity. The engine looks for 2 hours after the last change; another change takes the label away until it was looked up as well.

**What a deployment does not change:** severity, status, fix target, notifications, alert rules (`inventory_change` included), retention and counts.

**Why so little.** A deployment is a new `service.version` in the traces, and traces need only the license key, which every application server has.
Somebody who broke in can deploy, or can send one span with a new version, before or after the change. All that buys is a place further down among
equals, with the label naming the deployment to check. The label covers a service and not one host: a release that has reached only another host counts too.

## 11. Compliance view

`GET /api/v1/security/compliance` lists controls of **CIS Controls v8** and **ISO/IEC 27001:2022 Annex A** by number, and the technical measures of the Turkish data protection authority (**KVKK**, Table 4.1 of its guide on the security of personal data, by row): what in openlog watches a part of each, and what it
found (D-164). Admin or owner.

**It is a map, not an assessment.** A control also asks for processes and evidence that no telemetry has. openlog never says that a control is met, and no status here is a
certification. The short descriptions are openlog's own; the controls themselves are in the documents.

| `status` | Meaning |
|---|---|
| `no_open_findings` | at least one check watches now, and nothing is open |
| `open_findings` | something is open or acknowledged, also when the check that found it has stopped since |
| `not_monitored` | no check watches now |

Accepted risks are counted in `accepted` and do not open a control. Each control lists its checks, so a control that is watched by one of three shows which two are missing.
`total` is the number of controls in the document: 153 and 93. Those that are not listed are not monitored.

| Check | Watches while |
|---|---|
| `rule:<id>`, one per built-in rule (§4) | it is switched on, the rules ran without an error in the last hour, and a system log arrived in the last 24 hours; for `openlog.database-*` instead of the log: a database watch is switched on, and for `openlog.check-*`: a custom check is |
| `rule:openlog.machine-new` | the same rules run, it is switched on ([discovery.md](discovery.md) §5), and a host reported neighbours in the last 24 hours |
| `rule:openlog.github-*`, `rule:openlog.domain-*` | they are switched on, and a scan of an account or of a domain sent its lists in the last 48 hours |
| `rule:openlog.app-*`, `rule:openlog.image-*` (§15), `rule:openlog.exposure-*` (§16) | they are switched on, and the advisories for libraries were synced in the last 7 days, an image was matched in the last 26 hours, or the index answered about an address in the last 48 hours |
| `system_logs` | a host sent its system log in the last 24 hours |
| `host_inventory` | a host sent an inventory in the last 24 hours |
| `host_vulnerabilities`, `app_libraries` | the advisories were synced in the last 7 days, and there is a host with an inventory or a running service with a library list |
| `scan_network`, `scan_web`, `scan_code`, `scan_image` | the latest run of a scanner for such a scope is complete, and it is not overdue or older than 35 days |

When a check does not watch, `reason` is `disabled`, `no_data`, `failing` or `outdated`. One host, service or scope is enough for a check to watch: the view does not say that
*every* host is covered.

What a scan covers is taken from the prefix of its scope (`host:`, `network:`, `domain:`, `url:`, `repository:`, `image:`), else from the scanner when openlog knows it. Findings of your own rules
and of scans that cannot be placed belong to no control; `unmapped_open` counts them. A check of scans names the `sources` of its
open findings; the consoles link what is open with it, and a rule by its id.

The map is `internal/security/compliance.go`. A new built-in rule has to be placed in it, or a test fails.

The tables of the security sensor are in [security-sensor.md](security-sensor.md), those of DMARC reports in [dmarc.md](dmarc.md), and those of builds and running programs in [program-origin.md](program-origin.md).

## 12. Context

A finding of a log or sensor rule carries `context`: what openlog knew when it opened (D-174). It is a map of text with a fixed vocabulary, shown above the evidence in both consoles and used for the message (§6).

| Keys | From |
|---|---|
| `process`, `command_line`, `parent`, `pid`, `parent_pid`, `user`, `login_user`, `remote_address`, `remote_port`, `file`, `file_owner`, `package`, `sha256` | the event of the [security sensor](security-sensor.md) |
| `user`, `target_user`, `command_line`, `directory`, `login_method`, `remote_address`, `remote_port` | the line of sshd or sudo |
| `process_chain` | up to 6 programs, each started by the next, from the sensor's events of the 24 hours before |
| `systemd_unit`, `container`, `image` | the host's inventory within 3 hours; only when the process itself is in it, or the program runs in one place |
| `known_exploited` | CVEs of the finding that are in CISA's catalog (§7). Also on findings of scanners, images and libraries |
| `login_address`, `login_method`, `login_at`, `login_other_addresses` | the last SSH login of the user of the session within the 12 hours before. Linux does not say which login a session belongs to, so other addresses of the same user are named |

- **Nothing more is collected from a host for it.** The host is not asked.
- **It is not part of the identity** (§2): another process id or address is the same finding. It stays as it was when the finding opened, and is replaced when the finding opens again.
- Values are masked like evidence, on one line, at most 300 bytes (`command_line` 1024).
- Findings of scanners have only `known_exploited`, and those that opened before openlog had this have none. `security_findings.context_at` says when the last two rows of the table were looked up.

## 13. Addresses

For the addresses a finding names, at most 5, its page and message say whose they are:

| What | How | Sent to |
|---|---|---|
| One of the organization's own hosts | the hosts' inventory of the last 24 hours | nobody |
| `openlog-scanner` | the addresses entered for it | nobody |
| On a public list | the lists below, downloaded and compared on the server | nobody |
| Name (reverse DNS) | the server's DNS resolver | the DNS |
| Network, its owner and the country it is registered in | [Team Cymru's IP to ASN mapping](https://www.team-cymru.com/ip-asn-mapping), a free DNS service | the DNS |
| Reports of others | [AbuseIPDB](https://www.abuseipdb.com/), only with a key of the organization | AbuseIPDB |

**Only the address is sent,** never a host name, a user or a text. Private, documentation, shared and reserved ranges are never sent. Answers are kept: name and network 7 days, AbuseIPDB 24 hours, failures one hour. At most 60 addresses a
minute are looked up per process, and 800 a day asked of AbuseIPDB per organization (a free account has 1000). Whoever owns an address chooses its name, so the name proves nothing.

**Switching it off.** Security → Settings → Addresses in findings, per organization. `OPENLOG_SECURITY_ADDRESS_LOOKUPS=false` asks nobody for the whole server. The AbuseIPDB key is stored encrypted with `OPENLOG_SECRETS_KEY` and never
returned.

**Lists.** Every installation downloads them itself; openlog contains none and passes none on. Each has a setting with its URL, a mirror, or `off` ([config.md](config.md)). A download that is cut short or is something else leaves the stored list in use.

| List | Kind | Terms |
|---|---|---|
| [abuse.ch Feodo Tracker](https://feodotracker.abuse.ch/) | `c2`: servers that control malware. Often only a few entries | [CC0](https://abuse.ch/terms-of-use/) (§3.4) |
| [Spamhaus DROP and DROPv6](https://www.spamhaus.org/blocklists/do-not-route-or-peer/) | `hijacked`: whole networks that criminals run or took over | free of charge for any use; the source has to be named. © The Spamhaus Project. Downloaded once a day, as they ask |
| [Tor exits](https://check.torproject.org/torbulkexitlist) | `tor`: where traffic leaves the Tor network | published by the Tor Project for this purpose; the page names no licence |

A login from a `c2` or `hijacked` address (`openlog.ssh-login-listed`) and a connection to one (`openlog.sensor-listed-connection`) are critical findings of their own, next to what other rules say about the same event. **Tor** only makes a login a finding
(`openlog.ssh-login-tor`, high): its exits are shared by everybody who uses it, and their addresses also serve other things, so a connection to one says little. Broader lists that mix in shared and recycled addresses are left out for the same reason.
A sign-in to openlog itself is not compared with the lists.

## 14. Attacks

Somebody logs in from a new address, starts a program, and it connects somewhere: three findings of one story. openlog shows them as one **attack** (D-174), with one severity and one timeline.

**Who takes part.** Events found by rules over logs and sensor events, and by the sign-in rules. States, vulnerabilities and results of scanners never do: what a hundred open vulnerabilities have in common is the host.

**What links them:** the same public address (an IPv6 one by its /64) or the same file hash, on any host; or on one host the same user or the same program. Each has to be within **two hours** of an event of the attack, so an attack that goes on
stays one. The user is who logged in, when that is known; root without a login, and programs that run everywhere such as `sshd`, `sudo` or `systemd`, link nothing.

- **One finding is not an attack.** The second one that is linked makes it.
- **Severity** is that of the worst finding, or one step above it when the attack is on several hosts, or combines at least two of access (logins, accounts, keys), execution (programs, services) and network (connections). `raised_by` says which.
- **Status** follows from the findings: open while one is open, acknowledged when the rest is, resolved when none is left. Acknowledging or resolving an attack does so for each of its findings, with their own history and audit event.
- Something new in an acknowledged attack opens it. A resolved attack gets nothing new: what comes later starts another one.
- Links are not proof. Two administrators who work as the same user are one "attack" as well.

The timeline holds the samples the findings kept (§1), at most 10 each, so it is not everything that happened. §9 shows more around one finding.

### 14.1 For code inside openlog

An `Observation` takes part when its `Links` are set; `eventLinks` makes them from the context. `security.Store.AddMessageButton` puts a further button under findings in Telegram, and `telegrambot.Bots.Handle` says what pressing it does.

## 15. Container images

The infra agent reads what is inside the images of the running **Docker** containers, and openlog compares it with the same advisories as the packages of hosts (D-187).

**How it is read.** Once per image, from one of its containers, through the Docker API the agent uses already (`GET /containers/{id}/archive`): the database of dpkg, apk or rpm, `os-release`, and the start of the container's own program for its version of Go. Nothing runs in a container, nothing is written, and no registry is asked, so
private images need no password. Of the environment only the version variables of official images are kept, such as `PG_VERSION` ([semantic-conventions.md](semantic-conventions.md) §3). The security sensor has no part in it and no access to Docker. `containers.images: false` in the agent's configuration switches it off.

**One finding per image,** by its name (`postgres:16`), however many containers and hosts run it; the evidence names them and the worst eight packages.

| Rule | Severity |
|---|---|
| `openlog.image-exploited-package` a package with a vulnerability that attackers use | high, sent at once |
| `openlog.image-critical-packages` critical vulnerabilities for which a fix is published | high |
| `openlog.image-outdated-packages` vulnerabilities of high severity for which a fix is published | medium |
| `openlog.image-unsupported` a version of PostgreSQL, Redis, Node.js… whose support has ended | high |
| `openlog.image-os-unsupported` the distribution inside gets no free updates any more | medium |
| `openlog.image-go-unsupported` the program was built with a version of Go without updates for half a year | low |

An image has at most one of the first three. Left out on purpose: vulnerabilities without a fix, unless attackers use them, because nobody can do anything about them; those of the kernel, which a container does not bring; the system inside when the program itself is unsupported. Projects that end a release every few months (nginx, Traefik,
Grafana, Kafka, Elasticsearch, Keycloak) count a year after the end, RabbitMQ and HAProxy half a year.

**How much to expect.** Measured on 2027-01-01 with eight images of Docker Hub, pulled the same day or a few weeks before: the three on Debian had no serious vulnerability with a fix, and the five on Ubuntu and Alpine had some, because projects build their images again weeks after the distribution published a fix. That is at most one finding per image, and only in the daily digest.

**When.** The matcher runs every hour, findings are brought up to date every 10 minutes, and close when no container runs the old image any more. When the matcher has not run for 26 hours, or an image could not be read, nothing closes. The dates of the releases are in the code (`internal/security/eol_products.go`), from
[endoflife.date](https://endoflife.date); nobody is asked.

**Limits.** Containers of Kubernetes (containerd, CRI-O) are not read, nor are rpm databases from before 2020 (RHEL 8 and older) and images without a package manager. Libraries of a language inside an image are seen only when its application runs an openlog agent ([apm.md](apm.md) §14). Packages that a container installed by itself are seen
when it was the one that was read.

## 16. What the internet reaches

A host knows what it listens on, and not what the firewalls in front of it let through. [Shodan](https://www.shodan.io) looks at every address of the internet, and publishes what it found as [InternetDB](https://internetdb.shodan.io), free and without a key. openlog asks it about your own public addresses, once an admin has switched that on under **Security → Settings** (D-187). It is off until then, because the addresses go to somebody else.

| What is sent | To whom | When |
|---|---|---|
| one public IP address per request, in the path, with the user agent `openlog` | `internetdb.shodan.io` | once a day per address, also when it failed; at most one per second |

**Nothing else is sent:** no host name, no organization, no version, no port. Private, shared, documentation and reserved addresses are never sent. Like with every request, Shodan sees the address that openlog's server connects from. openlog itself connects to none of the ports.

**Which addresses.** Those that hosts report on their network interfaces, and up to 50 that an admin entered, such as that of a router. At most 200 per organization. Addresses of domains are not taken, because they often belong to a CDN or a hosting company.

| Rule | Severity |
|---|---|
| `openlog.exposure-sensitive-port` a database, the API of Docker or Kubernetes, a remote desktop… | high |
| `openlog.exposure-port` any other port that is not allowed | medium |
| `openlog.exposure-vulnerability` known vulnerabilities, guessed from the versions that services show; high when attackers use one | medium |

**Quiet on an ordinary server:** ports 22, 80 and 443 are allowed from the start, and the list can be changed. Addresses that Shodan marks as those of a CDN are left out.

- Shodan updates its index about once a week. A port that was closed can stay a finding until then.
- **Silence closes nothing.** When the index does not answer, the last answer counts for 7 days, and then the findings stay as they are. After three failures in a row it is left alone for an hour. An address leaves when its host reports again without it; one of a silent host stays for 30 days.

**Switching it off.** Security → Settings → Ports that the internet reaches, per organization (`PUT /security/exposure`, audit event `security.exposure.settings.update`). For the whole server `OPENLOG_SECURITY_EXPOSURE_URL=off`, or `OPENLOG_SECURITY_ADDRESS_LOOKUPS=false`.

## 17. Report and fix times

`GET /api/v1/security/report?days=30|90|365` (`security.read`) puts a period on one page for an auditor or a manager (D-195): open findings with the worst ones, what is overdue, fix times, attacks, accepted risks with reason, owner and end, blocked addresses, what is watched (§13 of [security-operations.md](security-operations.md)), the number of controls per framework (§11), and when openlog's own backup was last restored as a test. The console shows it under **Security → Overview → Report** and prints it with the browser, which also saves it as a PDF. The app shows the same and opens the web page for printing.

The report is made when it is asked for and not stored. It is not in the audit log, because the lists it is made of are not; opening a single finding from it is.

**What counts as what.** A finding counts as it is now and from its last opening (`opened_at`), so each one counts once.

| Number | What it counts |
|---|---|
| `opened` | findings that last opened in the period |
| `fixed` | state findings that openlog itself closed in the period, because it looked and the problem was gone. `fixed_median_seconds` is the median from the last opening to that moment |
| `fixed_in_time` of `fixed_with_target` | fixed ones that had a fix target (§2), and those of them that were fixed before it |
| `handled` | findings that a person closed, events and states. openlog did not check that anything changed, so they are not fixes. Also what was marked as expected |
| `closed` | `fixed`, `handled`, and findings about what openlog sees |
| `open`, `overdue` | those of now, whatever the period |

- **An accepted risk is not fixed.** When it is fixed later, the time during which it was accepted counts too: the problem was there.
- **One that came back is not fixed.** It counts as open, and when it is fixed again, from its last opening.
- **Findings about what openlog sees are not fixes:** a silent or degraded sensor, a host or log that stopped, a failed or overdue scan, a mailbox or a CI that is silent, and everything else that can be accepted for 7 days only (§2). They also end when a host is forgotten. The list is `notAFix` in `internal/security/report.go`.
- **Removing a scan target fixes nothing.** Its findings stay open, and who closes them by hand has handled them.
- Gone is not always solved: an image that no longer runs counts as fixed. And a fix is noticed with the next look, so the time includes the wait for the next scan.
- Severities and targets are those of today. Resolved findings are deleted after 400 days, so a year is complete.

Every list is bounded (15 findings, overdue ones and attacks, 50 accepted risks, patterns and blocks) and comes with its total. `backup` is `null` when openlog makes no backups, or when the reader may not see the settings of the installation; an API key never may. If one part cannot be read the whole request fails: a report must not leave something out without saying so.
