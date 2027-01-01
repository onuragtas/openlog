# Contract: Security scanner (D-162)

`openlog-scanner` is an optional container that looks at hosts, domains, container images and GitHub accounts and sends what it finds to
openlog as [security findings](security.md). openlog decides what is scanned, when and for how long; the scanner asks for the scan that is due.

This file is binding for the tables `security_scan_*` and `security_scanners` (`migrations/postgres/0114_security_scanner.sql`), the packages
`internal/scanner` and `internal/scantarget`, the command `cmd/openlog-scanner` and the API `/api/v1/security/scanner/*`. How to install it is in
[operations/scanner.md](../operations/scanner.md).

## 1. Parts and trust

| Part | Has | Does not have |
|---|---|---|
| openlog (api, alert) | targets, schedule, consent, jobs, findings | |
| `openlog-scanner` | an API key with the role `scanner`, optionally a read-only GitHub token | a port, a database, Kafka, the Docker socket, a login to any host |
| `openvasd` (optional, Greenbone's image) | an API that only the scanner reaches | openlog's keys |

**The role `scanner`** is for API keys only. It can take the scan that is due, keep it, and send the results of exactly that scan. It is not
`findings_writer` with more rights, for two reasons: a build machine's key must not learn what is scanned or open the time window of §6, and the
scanner's key must not close the findings of other tools. Nobody else can take scans, not even an admin's key.

The scanner reads answers of machines that may be hostile, so openlog does not believe it more than it has to. Scanner name, scope, start time and
the subject of every finding come from the job, not from the request. Names that begin with `openlog-` can only be used for a scan openlog handed
out. A scanner that was taken over can lie about the one target it holds, and about nothing else.

The programs it starts (Trivy, Nuclei) run without its environment, and cannot read it from `/proc`.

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

**Not available** in SaaS mode (`OPENLOG_SAAS_MODE=true`) and with open sign-up (`OPENLOG_SIGNUP_ENABLED=true`): there the admin of an organization is not
the operator of the network the scanner stands in. `GET /security/scanner` then answers `available: false`, everything else `409`.

## 3. Targets

Only what an admin added is scanned, at most 100 targets. Each is checked when it is added **and again every time it is handed out**.

| Kind | Scans | Allowed when |
|---|---|---|
| `host` | `openvas` | the host itself reported this address in its inventory of the last 24 hours, no other host did, and it is a private one |
| `domain` | `nuclei`, `domain` | the proof is found, and every address the name resolves to is public |
| `image` | `trivy` | it is a complete reference; its registry may be public or private |
| `github` | `github` | an account or repository; what can be seen depends on the token |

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
an SSH server that turned the scanner away, a GitHub permission the token lacks, a DNS server that failed, an image in which Trivy knows no package.

**Pressure.** The scanner reads the machine's pressure stall information and does not start while the machine waits for memory, disk or processors. Three
readings above a limit in 15 seconds stop a running scan. Without that information (`/proc/pressure`) it does not scan, unless it is told to. Processor pressure counts only while less than 15 % of the
processors are idle, because a container at its own limit looks like pressure.

### 4.2 Identity of findings

`source` is `openlog-<scan>`, the subject is the target. Nothing that changes while the problem stays the same is part of the identity:

| Scan | `rule_id` | `item` |
|---|---|---|
| OpenVAS | id of the check (OID) | port and protocol |
| Nuclei | id of the template | scheme, port and matcher, not the path |
| Trivy | CVE | package, and for libraries its place; not the version |
| GitHub | `github.…` | repository and key, webhook, person or file |
| Domain | `domain.…` | record, selector or issuer |

So a feed update that renames a check or changes its severity updates the finding.

### 4.3 What each scan does

| Scan | What | Left out |
|---|---|---|
| OpenVAS | `openvasd` with about 26 000 checks of network services on all TCP ports, `safe_checks` on. Severity from the feed's CVSS vectors | denial of service, password guessing, default accounts, checks that need a login (openlog compares packages itself); results below `min_qod` |
| Nuclei | the HTTP templates on ports 443 and 80, signed ones only | denial of service, fuzzing, password guessing, default logins, templates that need an outside server; results of severity info |
| Trivy | known vulnerabilities of the packages in the image, read from the registry without a login | what has no fix yet, unless it is critical |
| GitHub | branch protection and rulesets, workflow permissions, allowed actions, deploy keys, webhooks, outside collaborators, workflows whose last change did not come through a merged pull request, unsigned releases; for an organization also two-factor authentication and the base permission | forks and archived repositories |
| Domain | SPF, DMARC, DKIM, and the issuers of valid certificates in the public certificate logs | DKIM selectors that are neither common nor given: they cannot be listed |

**Quality of detection** is how sure a check is: 100 for one that used the hole, 30 for one that guessed from a version number. Distributions fix holes without changing
the version, so most of the guesses are wrong, and 70 hides them.

**Certificates.** Without expected issuers every issuer is one low finding. Once the issuers of a domain are entered, a certificate of any other is high.

**The GitHub token** must not be able to write. A classic token with a scope that writes is refused. GitHub does not tell what a fine-grained token may do, so that is up to you.

**Synthetic monitoring** is not part of this: whether a certificate is valid and a name resolves is watched every minute by its `tls` and `dns` checks.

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
| `security.scanner.manage` | consent, settings, targets, proof, scan now | admins and owners in a browser session; no API key and no phone |
| `security.scanner.run` | take a scan, report | API keys with the role `scanner` |

The endpoints are in [api.md](api.md) "Security findings" and `openapi.yaml`. Audit log: `security.scanner.consent`, `.settings.update`, `.target.create`, `.update`, `.verify`, `.run`, `.delete`,
`security.scanner.job.start`, `.cancel`.

## 8. Storage

| Table | Holds |
|---|---|
| `security_scan_settings` | settings and consent |
| `security_scan_targets`, `security_scan_checks` | targets, and when each scan of them is due |
| `security_scan_jobs` | scans (90 days); a unique index lets one run at a time |
| `security_scan_suppressed` | lines left out (§6), with their scan |
| `security_scanners` | scanners that asked in the last week |

Settings and targets are part of the organization's data export, without the tokens that prove a domain.
