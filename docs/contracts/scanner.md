# Contract: Security scanner (D-162, D-170)

`openlog-scanner` is an optional container that looks at hosts, domains, container images, GitHub accounts and private networks and sends what it finds to
openlog as [security findings](security.md). openlog decides what is scanned, when and for how long; the scanner asks for the scan that is due.

This file is binding for the tables `security_scan_*` and `security_scanners` (`migrations/postgres/0114_security_scanner.sql`, `0126`, `0127`, `0160`), the packages
`internal/scanner` and `internal/scantarget`, the command `cmd/openlog-scanner` and the API `/api/v1/security/scanner/*`. How to install it is in
[operations/scanner.md](../operations/scanner.md).

## 1. Parts and trust

| Part | Has | Does not have |
|---|---|---|
| openlog (api, alert) | targets, schedule, consent, jobs, findings | |
| `openlog-scanner` | an API key with the role `scanner` (§9), optionally a read-only GitHub token | a port, a database, Kafka, the Docker socket, a login to any host |
| `openvasd` (optional, Greenbone's image) | an API that only the scanner reaches | openlog's keys |

**The role `scanner`** is for API keys only. It can take the scan that is due, keep it, and send the results of exactly that scan. It is not
`findings_writer` with more rights, for two reasons: a build machine's key must not learn what is scanned or open the time window of §6, and the
scanner's key must not close the findings of other tools. Nobody else can take scans, not even an admin's key.

The scanner reads answers of machines that may be hostile, so openlog does not believe it more than it has to. Scanner name, scope, start time and
the subject of every finding come from the job, not from the request. Names that begin with `openlog-` can only be used for a scan openlog handed
out. A scanner that was taken over can lie about the one target it holds, and about nothing else.

The programs it starts (Trivy, Nuclei) run without its environment, and cannot read it from `/proc`. They cannot open the directory with its key either: the scanner gives up that directory with Landlock before it becomes the
program. That needs Linux 5.19 or newer; on an older kernel the scanner logs a warning, and only the mode of the file is left, which does not separate programs of the same user.

## 2. Consent and settings

Scanning is off until a signed-in admin switches it on and agrees to this text, which the console shows:

> Checks can run commands on the target. To prove a hole, a check uses it, for example to run the program `id`. Checks send thousands of
> requests, many of which look like an attack, and connect to every port. A weak or old service can become slow, or stop. Checks that are meant to
> stop a service, and password guessing, are off. Logs and other security tools on the target will show the scan.

Who agreed, when, and to which version of the text is stored and audited. When the text says more, its version (`security.ConsentVersion`) goes up
and scanning stops until somebody agrees again.

| Setting | Default | Meaning |
|---|---|---|
| `window` | every day 01:00–06:00 UTC | scans start and end inside it; an end at or before the start is on the next day; the same start and end mean all day |
| `max_minutes` | 120 | the longest one scan may take |
| `min_qod` | 70 | OpenVAS results below this quality of detection are left out (§4.3) |
| `source_addresses` | none | what hosts see the scanner come from (§6), at most 4 single addresses |

**What a scanner takes from the console** (`PUT …/options`, for all scanners of the organization):

| Setting | Default | Meaning |
|---|---|---|
| `disabled_scans` | none | scans that are not handed out. This is also how OpenVAS is switched off while its engine runs |
| `nuclei_rate` | 30 | requests per second of Nuclei, and connections per second of a network discovery |
| `nuclei_updates` | on | fetch newer signed templates once a day (§4.6) |
| `ct_url` | `https://crt.sh` | certificate log search, `https` only; `off` = none |
| `github_api_url` | `https://api.github.com` | `https` only |
| `github_token` | none | write-only |

- **The scanner's environment wins.** It reports which of these it has from there, with the value, and for secrets without it. The console shows that.
- **The token** is stored encrypted with `OPENLOG_SECRETS_KEY`, bound to the organization and to `github_api_url`. Nobody can read it back; answers say that there is one, who stored it and when. Changing the address without sending the token
  again is refused. Only `GET …/config` returns it, and only to a scanner of this organization that was enrolled (§9): a key that a person created may be anywhere. The scanner keeps it in memory, and does not use it when its own environment names another GitHub address.
- A scanner asks for the settings when the `config_revision` in the answer to its claim has changed.

**Off by default in an installation that is open to others**: SaaS mode (`OPENLOG_SAAS_MODE=true`) or open sign-up (`OPENLOG_SIGNUP_ENABLED=true`). There the admin of an organization
need not be the operator of the network the scanner stands in, so an operator (`OPENLOG_SUPERADMIN_EMAILS`) allows it to single organizations in the operator console ("Allow scanning", D-171).
For all others `GET /security/scanner` answers `available: false` and everything else `409`. Ending the permission stops the organization's scanners at their next request.

## 3. Targets

Only what an admin added is scanned, at most 100 targets. Each is checked when it is added **and again every time it is handed out**.

| Kind | Scans | Allowed when |
|---|---|---|
| `host` | `openvas` | the host itself reported this address in its inventory of the last 24 hours, no other host did, and it is a private one |
| `domain` | `nuclei`, `domain` | the proof is found, and every address the name resolves to is public |
| `image` | `trivy` | it is a complete reference, or the address of its page on hub.docker.com; its registry may be public or private |
| `github` | `github` | an account or repository; what can be seen depends on the token |
| `network` | `discovery` | a private IPv4 network of at most /22 in which a host of the organization reported an address in the last 24 hours ([discovery.md](discovery.md) §3) |

- **Addresses are an allowlist** (`internal/scantarget`). A host's is in `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` or `fc00::/7`; a domain's is global unicast. Always refused:
  ranges, loopback, link-local, multicast, cloud metadata services (also those inside allowed ranges, such as `fd00:ec2::254`), shared and documentation
  ranges, and IPv6 addresses that carry an IPv4 address. Addresses of bridges and tunnels (`docker0`, `cni0`…) are not offered, because every host has them.
- **The inventory is the sender's word**, like all host data ([host identity](host-identity.md)). Somebody with the license key can report an address for a made-up host; then the address has two owners and is refused, which is a finding.
- **A host on a public address** is not a host target. Prove a domain for it.
- **A domain is not scanned with OpenVAS**: its address often belongs to a CDN or a hosting company, and proving the name does not prove the address.
- **Proof of a domain**: the TXT record `_openlog-scan.<domain>` or the page `https://<domain>/.well-known/openlog-scan.txt` (or `http://`) contains exactly
  `openlog-scan=<token>`. It is looked for before every scan; a proof that is gone takes the permission away. Every name is a target of its own, and public suffixes are refused.
- **DNS rebinding**: the scanner resolves a name once more, checks the addresses and holds the whole scan to them. Nuclei and Trivy can connect through the scanner's
  own proxy only, which refuses every other name and address, redirects included.

A target that fails its check is a failed run, and so a finding. Its older findings stay as they are.

## 4. Scans

### 4.1 Life of a scan

1. The scanner asks (`POST /security/scanner/claim`) about once a minute with the scans it is able to do.
2. openlog picks what a person asked for, else what has waited longest, if the window is open for 5 more minutes. One scan runs at a time in an organization.
3. The scanner reports every 30 seconds. The answer may tell it to stop: the window or the limit is over, somebody stopped the scan, the target or scanning was
   switched off.
4. The results go through `POST /security/results` ([security.md](security.md) §7) with the job's id as run id.
5. A scanner that is silent for 2 minutes has lost the scan, and the run is failed.

| The run is | when | next |
|---|---|---|
| `complete` | the scan ran to its end undisturbed. Only this closes findings | after the target's interval |
| `partial` | it was stopped, or did not see everything; what it found is kept | the next night |
| `failed` | nothing can be concluded: the target is down, its check failed, the scanner died | the next night |

What looks like success and is not counts as partial or failed: a target that stopped answering, a host without any open port, an OpenVAS check that timed out,
an SSH server that turned the scanner away, a DNS server that failed, an image in which Trivy knows no package.

**Light scans.** `github` and `domain` only read an API or public records; the one thing a domain's own addresses get is a DNS question (§4.3). They run every **6 hours**, whatever the interval of the target, the time window and the load of the machine: a stolen account or domain must not wait until the morning.
They still wait for another scan of the organization that runs. A light scan that is 24 hours late is a finding. What costs more of a domain, the certificate logs and the similar names, is done once a day.

**What a scan could not judge.** A GitHub permission the token lacks, certificate logs that do not answer, and a web site that shows an error page do not make a run partial. The run names the rules it could not look at (`not_judged`), and their findings stay as they are; everything else closes and opens as usual.

**Pressure.** The scanner reads the machine's pressure stall information and does not start while the machine waits for memory, disk or processors. Three
readings above a limit in 15 seconds stop a running scan. Without that information (`/proc/pressure`) it does not scan, unless it is told to. Processor pressure counts only while less than 15 % of the
processors are idle, because a container at its own limit looks like pressure.
A scan that runs already is only stopped above 90 % processor and 60 % disk pressure, when those limits are lower: it causes part of both itself.

### 4.2 Identity of findings

`source` is `openlog-<scan>`, the subject is the target. Nothing that changes while the problem stays the same is part of the identity:

| Scan | `rule_id` | `item` |
|---|---|---|
| OpenVAS | id of the check (OID) | port and protocol |
| Nuclei | id of the template | scheme, port and matcher, not the path |
| Nuclei, the web site itself | `web.…` | the kind of problem, or the cookie's name |
| Trivy | CVE | package, and for libraries its place; not the version |
| GitHub | `github.…` | repository and key, webhook, person or file |
| Domain | `domain.…` | record, selector, issuer or port |

Trivy's results for packages with kernel headers (`linux-libc-dev`, `linux-headers-*`) are left out: they name vulnerabilities of a kernel, and a container runs on the kernel of its host.

So a feed update that renames a check or changes its severity updates the finding.

### 4.3 What each scan does

| Scan | What | Left out |
|---|---|---|
| OpenVAS | `openvasd` with about 26 000 checks of network services on all TCP ports, `safe_checks` on. Severity from the feed's CVSS vectors | denial of service, password guessing, default accounts, checks that need a login (openlog compares packages itself); results below `min_qod` |
| Nuclei | the web site itself (below), then the HTTP templates on ports 443 and 80, signed ones only | denial of service, fuzzing, password guessing, default logins, templates that need an outside server; results of severity info |
| Trivy | known vulnerabilities of the packages in the image, read from the registry without a login | what has no fix yet, unless it is critical |
| GitHub | branch protection and rulesets, workflow permissions, allowed actions, deploy keys, webhooks, outside collaborators, workflows whose last change did not come through a merged pull request, unsigned releases; the second factor of the account, or of every member of an organization, and whether the organization requires it; the base permission; GitHub's own alerts (Dependabot, code scanning, secret scanning); and what is new (§4.4) | forks and archived repositories; alerts below high; packages that only developers use; the value of a secret; the audit log, which only GitHub Enterprise Cloud has, and so who cloned a repository from where |
| Domain | SPF, DMARC, DKIM, the issuers of valid certificates in the public certificate logs, names that somebody else could take over, an open DNS resolver; and what is new (§4.4) | DKIM selectors that are neither common nor given: they cannot be listed; names without a valid certificate |
| Discovery | who is on a private network: a few TCP connections per address, the SSH greeting, certificate and page title. Its result are [machines without an agent](discovery.md), not findings | everything that looks for holes; addresses that have an agent |

**Quality of detection** is how sure a check is: 100 for one that used the hole, 30 for one that guessed from a version number. Distributions fix holes without changing
the version, so most of the guesses are wrong, and 70 hides them.

**Certificates.** Without expected issuers every issuer is one low finding. Once the issuers of a domain are entered, a certificate of any other is high.

**Missing permissions.** Whatever the token may not read is one low finding, `github.token-permissions`, which names each missing read-only permission and what needs it, not one per repository. Whether the account has a second factor is shown by GitHub only to a classic token
with the scope `read:user`; when nothing else is missing, the finding is only a note (info). A repository that does not use Dependabot, code scanning or secret scanning is no gap.

**GitHub's alerts.** Dependabot: one finding per package and repository, critical and high. Code scanning: one per rule and repository. Secrets: one per secret, critical when GitHub says that it still works or was seen in public. GitHub is asked to leave the secret out (`hide_secret`), and openlog does not read that field.

**The web site itself** (D-194). Before the templates run, the scanner looks at the start page of the domain: at most five requests and one TLS handshake, one redirect followed inside the same host, 256 KiB read, no login, no other path. It is part of the scan `nuclei`, so the same consent, time window and switch apply.

| `rule_id` | Finding | Severity | Silent when |
|---|---|---|---|
| `web.cors-any-origin` | an origin that cannot exist is repeated in `Access-Control-Allow-Origin`, with credentials allowed | medium; high when a session cookie with `SameSite=None` was seen | credentials are not allowed, or the origin is `*`, which browsers refuse together with credentials |
| `web.session-cookie` | a cookie whose name looks like a login (`session`, `sid`, `auth`, `token`, `jwt`, `remember`) lacks `Secure` or `HttpOnly` | medium | it is a CSRF cookie, which scripts have to read, or is being deleted. Most sites set the cookie only after the login, which the scanner does not see |
| `web.no-https-redirect` | the site has HTTPS and also shows a page over HTTP | medium | port 80 is closed, redirects to HTTPS, or answers with an error |
| `web.old-tls` | a handshake that offers TLS 1.0 and 1.1 only succeeds | medium | |
| `web.headers` | one finding that lists what is missing: `Strict-Transport-Security`, `Content-Security-Policy`, `X-Content-Type-Options`, protection against framing | low | the last three are asked of HTML pages only |

An error page, or a redirect that was not followed to its end, can show a problem but not that there is none: those rules are not judged then (§4.1), and neither is TLS on a port that does not answer. A site that stops answering makes the run partial, and one that never answered makes it failed. The value of a cookie is in no finding.

**Open DNS resolver** (`domain.open-resolver`, high). Each address of the domain gets one question for a public name (`example.com`) on UDP port 53, a second one only when nothing came back. An answer that offers recursion and contains a public address is the finding. To check a DNS server, add its name as a target.
Only the addresses of a proven domain are asked, and those are public. Hosts and networks have private addresses, where a DNS server that answers everybody does its job, so nothing is asked there and nothing is found. A router or provider that answers all DNS questions on the way makes every domain look like this.

**Takeover.** Each name that a valid certificate was issued for, at most 300, is looked up. An alias for a name that does not exist is `domain.dangling-cname` (high). It is `domain.takeover` (critical) when nobody has registered the domain it points to, or when a hosting service answers that
nobody has claimed the name there; for that the scanner reads the first page of names that point to such a service, and only of those.

**The GitHub token** must not be able to write. A classic token with a scope that writes is refused. GitHub does not tell what a fine-grained token may do, so that is up to you.

**Synthetic monitoring** is not part of this: whether a certificate is valid and a name resolves is watched every minute by its `tls` and `dns` checks.

### 4.4 What is new since the last scan

Some things are only worth a word when they change. For these the scanner sends **lists** (`POST …/jobs/{id}/facts`), and openlog compares them with those of the scan before (`internal/security/scan_facts.go`, D-187).

| Scan | Lists |
|---|---|
| GitHub | SSH keys, signing keys and e-mail addresses of an account; apps and members of an organization; repositories and whether they are public; per repository deploy keys, webhooks (only the host they send to), collaborators, workflow files, days with unusually many clones |
| Domain | name servers, mail servers, names in certificates, similar domain names |
| Discovery | open ports of each machine without an agent; openlog makes this list from the result of the scan |

- **The first list is the baseline and says nothing.** Each list has its own, so a repository or a machine that is new does not report everything in it, and a permission that the token gets later does not either.
- A list that could not be read is not sent, and nothing is concluded from it. Something is gone only when a list that was read to its end no longer has it.
- What is new is an event of the built-in rules of the category `scan_change` ([security.md](security.md) §4): severe ones are sent at once. More than 10 of one kind in one scan become one finding.
- Removing a target removes its lists. Names of things are kept, keys and secrets never are.

**Workflows.** A changed workflow file is reported unless the change came through a merged pull request: high when it was made by a bot, by nobody GitHub knows, or by somebody with at most one commit in the repository, else medium.

**Clones.** GitHub counts the clones of 14 days and does not say who made them. A day is unusual when a private repository was cloned by more different machines than on any day before, and at least 3; or more than three times as often as ever, and at least 20 times more. At least 3 earlier days with clones are needed.

**Similar names.** openlog makes up at most 400 names that people take for the domain (`examp1e.com`, `example-login.com`, `example.net`, letters of other alphabets) and looks them up in the DNS, about 20 a second. Those that exist at the first scan are the baseline. One that is registered later is medium, and high as soon as it
takes e-mail. Names that are targets of the organization are left out. Nothing connects to such a name.

### 4.5 Older scanners and servers

Scanner and openlog are updated one after the other, so each names what it knows (`features` in the claim and in the scan): `facts` (§4.4), `light` and `not_judged` (§4.1). Without `light`, an older scanner gets its scans in the time window as before. To an older openlog the scanner sends no lists, leaves out the checks that came with D-187 and D-194,
and reports a missing permission as a partial run.

### 4.6 Newer Nuclei templates

A hole is used within days, and its template must not wait for a release of openlog. Once a day, before a Nuclei scan, the scanner looks for a newer release of the [templates](https://github.com/projectdiscovery/nuclei-templates) and keeps it in its cache directory.

- **Only templates with a good signature are kept.** The project signs every template. The scanner checks each one with the certificate that Nuclei itself contains, and Nuclei checks it again.
- A download with less than 90 % of the templates in the image, or with more than a tenth unsigned, is refused as a whole. Word lists have no signature and always come from the image.
- When anything fails, the templates that are there stay in use, and the version on the scanner page says why. Only GitHub is asked, and nothing about you is sent.
- **Switching it off:** the setting above, or `OPENLOG_SCANNER_NUCLEI_TEMPLATES_URL=off`. The same variable takes a mirror.

## 5. Licences

Trivy is Apache-2.0, Nuclei and its templates are MIT; they are in the scanner's image with their licences. OpenVAS is Greenbone's: engine and checks GPL-2.0, feed database
[ODbL 1.0](https://opendatacommons.org/licenses/odbl/1-0/). openlog talks to it over HTTP, and neither bundles nor mirrors Greenbone's images or feed: you pull the official ones.

The ODbL asks for a notice wherever something made from the database is shown. The API sends it as `notice` with every finding of `openlog-openvas`, and a client has to show it.

## 6. The scanner's own traffic

A scan leaves failed logins and broken connections in the host's log, and log rules would report them. openlog leaves such a line out only when **all** of this is true:

1. the host was being scanned at that moment (± 1 minute), in a scan openlog handed out and before its deadline;
2. the connection came from a `source_addresses` entry that an admin had entered **before** the scan started. The scanner cannot name its own address;
3. the line is one that sshd writes about a visitor who never logged in. A failed login counts only for an account that does not exist, under the name OpenVAS uses (`OpenVASVT…`);
4. the scan has not used up its share: 20 logins and 500 lines.

**A login that succeeded is always reported**, whoever it came from, because the scanner has no account anywhere. So are guesses at an account that exists and everything beyond the limits. Somebody who
takes over the scanner's machine gains no more than broken connections and logins under a name that leads nowhere.

Lines that are left out are kept with the scan (`security_scan_suppressed`) and shown there. Failures of the scanner are not counted by rules that look for failures before a login either.
Without `source_addresses` nothing is left out.

`security.Store.ScannerWindows` gives other sources of connection findings the same windows. They have to apply conditions 1 and 2 and decide 3 and 4 for what they see.

## 7. API

| Permission | What | Who |
|---|---|---|
| `security.read` | status, targets, runs, lines left out | admin, owner |
| `security.write` | stop a scan | admin, owner |
| `security.scanner.manage` | consent, settings, targets, proof, scan now | signed-in admins and owners, on a device after a [step-up](api.md#step-up-on-a-device) (D-198); no API key |
| `security.scanner.setup` | codes, removing a scanner, what scanners take from the console | signed-in admins and owners, on a device after a [step-up](api.md#step-up-on-a-device) (D-181); no API key |
| `security.scanner.run` | take a scan, report, read its settings | API keys with the role `scanner` |

The endpoints are in [api.md](api.md) "Security findings" and `openapi.yaml`. Audit log: `security.scanner.consent`, `.settings.update`, `.target.create`, `.update`, `.verify`, `.run`, `.delete`,
`security.scanner.job.start`, `.cancel`, `security.scanner.code.create`, `.code.delete`, `security.scanner.enroll`, `.remove`, `.options.update`. Neither codes, keys nor tokens are in them.

## 8. Storage

| Table | Holds |
|---|---|
| `security_scan_settings` | settings and consent |
| `security_scan_targets`, `security_scan_checks` | targets, and when each scan of them is due |
| `security_scan_jobs` | scans (90 days); a unique index lets one run at a time |
| `security_scan_suppressed` | lines left out (§6), with their scan |
| `security_scan_fact_sets`, `security_scan_facts` | the lists of §4.4 as the last scan saw them, and when each was first read |
| `security_scan_options` | what scanners take from the console, with the encrypted token |
| `security_scanners` | enrolled scanners, and others that asked in the last week |
| `security_scanner_enrollments` | codes as SHA-256, with the key each was exchanged for |

Settings and targets are part of the organization's data export, without the tokens that prove a domain and without the GitHub token.

## 9. How a scanner gets its key

A key that a person creates and copies ends up in a shell history, a chat and a file. So the person gets a code instead, and the key goes from openlog to the scanner only. openlog never starts a container and has no access to Docker for this: somebody
runs the command.

1. A signed-in admin creates a **code** (`POST …/codes`): `ole_` and 192 random bits. It is shown once, stored as a hash, valid for 30 minutes and for one use. A new code deletes an unused one.
2. `openlog-scanner -enroll` reads the code from standard input and sends it to `POST …/enroll`, the only endpoint here without a login. In one transaction openlog uses up the code, creates an API key with the role `scanner` and lists the scanner.
   Of several requests with one code one succeeds.
3. The scanner writes the key to `credentials.json` in its state directory (`OPENLOG_SCANNER_STATE_DIR`, a volume), mode 0600, together with the address it belongs to. With another address configured the key is not sent.

`409` refuses a code and says what to do:

| The code | Why |
|---|---|
| is not known | copied incompletely, deleted, or replaced by a newer one |
| is too old | 30 minutes are over |
| was already used | the answer names the scanner and the time. A code that somebody else used shows up here |
| belongs to somebody who is no longer an admin | whoever left cannot add a scanner with a code they kept |

An address gets `429` after 10 refused codes or 30 requests in a minute.

| What happens | Then |
|---|---|
| the container is created again | the key is in the volume |
| the command is run again | the scanner's key still works, so nothing changes and the code stays unused |
| the volume is lost | the old code is used up; the scanner logs that it has no key and waits for a new code. The old entry stays until somebody removes it, because its key still works |
| the answer with the key is lost | the code is used up, and the scanner is listed without ever asking for work. Remove it and use a new code |
| the scanner is removed (`DELETE …/scanners/{id}`), or its key is revoked | its scan ends. The scanner logs the reason and stops asking, until it finds a new key in the volume. After a restart it asks once |
| two scanners want one name | the second gets a number: `web-2`. An enrolled scanner keeps its name whatever it says later |

`OPENLOG_SCANNER_API_KEY` wins over all of this. `OPENLOG_SCANNER_ENROLL_CODE` takes the code from the environment, for Kubernetes; a key in the volume wins over it.
