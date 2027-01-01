# Contract: DMARC reports (D-176)

Mail receivers send a daily report about every domain that asks for it with `rua=` in its DMARC record: which addresses sent e-mail in its name, how many messages, and whether SPF and DKIM passed.
openlog reads these aggregate reports (RFC 7489, appendix C) and says who sends in the name of an organization's domains. How to set it up is in [the guide](../guide/dmarc.md).

This file is binding for the package `internal/dmarc`, the files `internal/security/dmarc*.go`, the tables `security_dmarc_*` (`0144_security_dmarc.sql`) and the API below `/api/v1/security/dmarc`.

## 1. Which reports are used

Only reports about domains the organization has **proven** for the scanner ([scanner.md](scanner.md) §3), and domains below them. Reports about others are counted and their domains named (the first 10), and nothing of them is stored.
When a proof is gone, the domain is no longer shown, and its findings stay as they are.

- The same report counts once: domain, reporter and report id are unique.
- Reports are kept for 30 days after they end. Older ones, and ones that end more than a day in the future, are not taken.
- At most 300 000 rows per organization; what does not fit is counted as `full`.

**A report is a claim.** Anybody who can send e-mail to the mailbox can send a made-up report. Use a mailbox that receives nothing else, and look at the page before you change a DMARC policy.

## 2. Three ways in

| Way | Details |
|---|---|
| Mailbox | IMAP inside TLS on port 993 only; no STARTTLS, no other port. TLS 1.2 or newer with a certificate that the system trusts |
| Upload | the consoles' page: on the web, one file |
| API | `POST /api/v1/security/dmarc/reports` with the file as the body; an API key with the role `findings_writer` is enough |

**The mailbox is not changed.** It is opened with `EXAMINE` and e-mails are read with `BODY.PEEK[]`: nothing is marked, moved or deleted.

- `openlog-alert` reads it once an hour, one pod at a time (a lease in the database). One run reads at most 200 e-mails, 64 MiB and 80 seconds; when there are more, the next run follows at once.
- The position is the folder's `UIDVALIDITY` and the last UID. When the folder was made anew, reading starts again, and what is known already does not count twice. `POST /dmarc/read` with `from_start` does the same, for reports that came before their domain was proven.
- The password is encrypted with `OPENLOG_SECRETS_KEY`, bound to organization, user and server, and never shown. For another user or server it has to be entered again, so that nobody can have the stored one sent to a machine of their own. It moves to a new key when it is used.
- The server's name is resolved and checked when the connection is made. Private addresses are allowed where the operator lets [synthetic checks](config.md) reach them (`OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS`) and `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS` is off. Loopback, link-local and cloud metadata addresses never are.

**Limits for what strangers send.** An e-mail or file has at most 16 MiB, its reports unpack to at most 32 MiB together and, above 1 MiB, to at most 200 times their size; 10 reports per file, 20 000 records per report, 50 parts and 5 levels per e-mail. XML with a document type declaration is refused, so there are no entities. A report covers at most 8 days.

## 3. What follows from them

A message passes DMARC when SPF or DKIM passed for the domain in `From`, as the receiver evaluated it.

| Rule | Severity | When |
|---|---|---|
| `openlog.dmarc-unauthorized-source` | high | an address sent more than `min_messages` (default 10) failing messages in 7 days and no message from it passed in 30. One finding per address |
| `openlog.dmarc-ready-for-reject` | low | the policy is `none` or `quarantine`, there are reports on at least 10 of the last 14 days, and every message of every legitimate sender passed. Legitimate is who passed at least once in 30 days, and who is allowed |
| `openlog.dmarc-mailbox-unreadable` | low | the mailbox could not be read twice or more in a row |

They are states ([security.md](security.md) §2) and close by themselves. **Without a report in the last 3 days nothing opens or closes for a domain**: silence shows nothing.

When more than 20 addresses of a domain would be findings, as in a forged campaign, 20 are, and one more finding stands for the others. Those that are open already keep their place, so findings do not change with the order of the day.

**Allowed senders** are addresses or networks (at most a /16, or /32 for IPv6) per domain: forwarders and mailing lists, which break SPF and often DKIM. They are never reported, and the stricter policy is not proposed while they fail, because it would stop their messages.

Names and owners of addresses come from [what openlog finds out about addresses](security.md#13-addresses), a few new ones each time the page is opened.

## 4. API

Permissions are those of [findings](security.md#3-permissions); `POST /dmarc/reports` needs `security.reports.ingest` (admin, owner, and the key role `findings_writer`). Audit log: `security.dmarc.settings.update`, `.read`, `.upload`, `.source.allow`, `.source.delete`.

| Endpoint | What |
|---|---|
| `GET /security/dmarc` | mailbox, how it was last read, and the domains |
| `PUT /security/dmarc/settings` | mailbox and limit |
| `POST /security/dmarc/read` | read now, or from the start |
| `POST /security/dmarc/reports` | a report file |
| `GET /security/dmarc/domains/{domain}` | senders of a domain (at most 200) and the allowed ones |
| `POST /security/dmarc/domains/{domain}/allowed`, `DELETE /security/dmarc/allowed/{id}` | allowed senders |

Metric: `openlog_security_dmarc_runs_total` by result.

## 5. What was tested

Unit tests cover the limits of §2; integration tests cover the life of reports and findings with PostgreSQL and a small IMAP server that refuses every command which could change a mailbox. By hand, a mailbox of Dovecot 2.4 in a container was read, and its
e-mails were still unread afterwards. **Not tested:** the mailboxes of the large providers, and reports from real receivers.

Not built: forensic reports (`ruf=`), TLS reports, OAuth for IMAP.
