# Contract: Custom checks (D-175)

An organization defines checks about its own business and databases, and gets [security findings](security.md) from them: a **query** that a host runs on its
own database, and a **watch** over the audit log of a database. The definitions are data of the organization. openlog itself knows nothing about any business.

This file is binding for the tables `security_check*` and `security_database_streams` (`migrations/postgres/0141_security_custom_checks.sql`), the packages
`libs/release/customcheck`, `internal/security` (`check*.go`, `database_watch.go`), `internal/checksync` and `agents/infra/internal/customcheck`, and the API
`/api/v1/security/checks`. PostgreSQL auth mode only. How to set it up is in the [guide](../guide/custom-checks.md).

## 1. Principles

- **The owner of the host decides.** openlog offers a query; whether it runs is in the configuration of the host and cannot be changed from openlog. Off by default,
  per database, with a database account of its own.
- **openlog never changes a database.** A query runs in a read-only transaction. What a database needs for a watch is set up by a person who copies it from the guide.
- **Only named columns leave the host**, masked there.
- **A check that does not run is not clean.** An error, a timeout, silence and an audit that is off are findings, and none of them closes another finding.

## 2. Configuration of the host

`custom_checks` in the configuration of the infra agent. Without a database nothing runs and nothing is sent.

| Key | Meaning |
|---|---|
| `databases[].name` | what a definition calls it, `a-z0-9_.-` |
| `databases[].engine`, `endpoint`, `database`, `username`, `password`, `tls` | as in `sql_checks`; `engine: mysql` is also MariaDB |
| `databases[].sql_from_openlog` | `true` lets queries that were written in openlog run here. Default `false` |
| `databases[].values` | `shown` (default): the named columns as the definition masks them. `masked`: at most the last four characters. `none`: only how many rows there were |
| `databases[].max_timeout` | upper limit of the statement timeout, at most and by default 30 s |
| `definitions` | absolute path of a file with checks that are defined on this host. Their SQL is never sent |

The configuration is read at the start of the agent. One that is wrong stops the agent from starting, as everywhere else in this file.

## 3. Queries

| Kind | The query returns | Finding |
|---|---|---|
| `rows` | rows that should not exist; more than `allowed_rows` are reported | one state; closes when the query is clean |
| `number` | one row; its first column is compared: reported while `number operator threshold` holds | one state; closes when it no longer holds |
| `events` | things that happened. Must contain `{since}` | one event per row, told apart by the first column; a person closes it |

`{since}` is replaced with the start of the last run whose result openlog has taken, less 15 minutes, as `2027-01-05 10:00:00` in UTC; at the first run it is one hour ago, and it never goes back more than 7 days.
A row that is seen again changes nothing.

**How it runs** (PostgreSQL, MySQL 8, MariaDB): one connection, one statement, in a read-only transaction whose time zone is UTC, with a statement and lock timeout (`timeout_seconds`, default 5, at most 30).
The query is a subquery of `SELECT <named columns> … LIMIT`: every value is cut to 200 characters, reading stops at 1000 rows (100 for `events`), and other columns never leave the
database. A PostgreSQL superuser, a member of a role that reads files or ends sessions, and a MySQL user with `SUPER`, `FILE` or an administration privilege are refused. At
most two queries run at a time on a host. `interval_seconds` is 60 to 86400, default 300.

**What leaves the host:** how many rows there were, and of at most 7 rows (100 for `events`) up to 8 named columns. `mask` of a column is empty, `partial` (the last four characters of
a value with at least eight) or `hash` (an HMAC with a key that stays on the host). In a column without a mask, e-mail addresses, IBANs and payment card numbers are
masked all the same. Each row also carries an HMAC of its first column. The text of a database error can quote a value, so only its code is sent.

The name of a column does not protect it: whoever writes the query can write `SELECT password AS id`. The rights of the database account are what limits a query.

## 4. Exchange with the host

`POST /v1/openlog/agent/checks` on ingest, license key as for OTLP. The request has to be signed by the host it names ([host-identity.md](host-identity.md)), and an administrator has to have
approved that host; otherwise the answer is `403` (`host_identity`, `host_not_approved`) in every identity mode. Types: `libs/release/customcheck`.

- The host sends the databases it offers, the checks of its own file without their SQL, and results. It gets the checks for it when their revision changed, and queries to test.
- It asks every 15 s when a database allows queries from openlog (every 5 s for ten minutes after a test), else every 60 s, and right after a run.
- A query for a database that does not allow it is not sent; the host gets a placeholder and refuses it, so that the console can say why.
- A result is kept on the host until openlog has taken it. openlog ignores one that is older than the last, of another version, or of a check that is switched off.

## 5. Database watches

A watch says what is normal on one database: sensitive `tables`, `writers` and `clients` as `role@client`, `decoy_roles`, and `decoy_tables` with their expected readers. `openlog-alert` reads the log of
the database, which the infra agent collects like any other ([security.md](security.md) §5: the same cursor, overlap and search for late lines), and turns it into events of the category `database_activity`.
[Rules](security.md) decide about them, so a built-in rule can be switched off and an organization can write its own:

| Field | Values |
|---|---|
| `Operation` | `write`, `read` (decoys only), `schema`, `privilege`, `connect`, `refused` (decoys only), `settings` |
| `Sensitive`, `Allowed` | `true`, `false` |
| `Decoy` | `role`, `table` or empty |
| `Role`, `Client`, `Database`, `Table`, `Object`, `Command`, `Engine`, `Watch` | who, from where, what |

| Rule | Severity | Reported |
|---|---|---|
| `openlog.database-write` | critical | a write to a sensitive table by anybody but a writer |
| `openlog.database-change` | critical | a change of the schema, of rights or of accounts by anybody but a writer |
| `openlog.database-client` | critical | a connection by anybody but a writer or client; replication included |
| `openlog.database-decoy` | critical | any use of a decoy account, refused ones included, and any access to a decoy table by anybody but its readers |
| `openlog.database-audit-changed` | critical | a setting of the audit was changed |

**What is read.** PostgreSQL: lines of pgaudit, `connection authorized`, `FATAL` of a decoy account and changed `log_*` and `pgaudit.*` parameters, from the journal, a file or a named container. The line has to begin with
`%m [%p] %q%u@%d %h ` or contain `user=%u,db=%d,client=%h `. Other forms are not guessed: a program name that the client chooses (`%a`) could imitate the fields. MariaDB: lines of the plugin
`server_audit`, with the events `CONNECT` and `TABLE`. MySQL has no free audit log that openlog reads.

A client is an address, a network, a host name, `local` (a unix socket) or `*`. The evidence of a finding is rebuilt from the parts above; a statement or value that is in the log is not copied into it. Lines from before the watch
was created or switched on are not judged.

## 6. When the audit is off

With `inspect`, the agent looks at the database every five minutes through an entry of `custom_checks.databases`. The statements are in the agent, so this works without `sql_from_openlog`.

| Code | Meaning | Rule |
|---|---|---|
| `audit_missing`, `audit_off` | pgaudit or server_audit is not loaded, or switched off | `openlog.database-audit-off` (critical) |
| `audit_classes`, `connections_off` | schema and privilege changes, table access or connections are left out | the same |
| `audit_role`, `table_not_audited`, `decoy_table_not_audited` | `pgaudit.role` or its rights on a table are missing | the same |
| `audit_override` | a role or database has an audit setting of its own; the name is its subject | the same |
| `line_prefix` | the log does not say who, where and from where; also found in the lines themselves, without `inspect` | the same |
| `table_missing`, `decoy_table_missing`, `decoy_role_missing`, `decoy_role_nologin` | the watch names something that is not there | `openlog.database-audit-setup` (medium) |
| `decoy_role_privileged` | the bait opens something: a right, a membership, an administrator's attribute | the same |
| `values_in_log` | the audit log holds statements | the same |

For MariaDB only the settings of the plugin are looked at. `quiet_minutes` reports a log that says nothing for that long (`openlog.database-audit-silent`, high); with `inspect` the agent's own connection makes a line every five minutes.

Two more findings are about checks of both types: `openlog.check-failed` (high; two failed runs in a row, one when the interval is 30 minutes or more, or more than 100 new events in a run) and
`openlog.check-silent` (high; no result for two intervals and ten minutes, at least 15 minutes, while ingest was listening). Both close by themselves. `error` is a SQLSTATE, a MySQL error number or `timeout`, `connection`, `not_allowed`,
`unknown_database`, `password_unavailable`, `superuser_refused`, `privileged_role_refused`, `not_one_row`, `no_value`, `not_a_number`, `too_many_rows`.

**Limit.** A superuser can switch the audit off for their own session (`SET pgaudit.role = ''`), and what they write then is not in the log. Their connection is, and so are the results of the queries. This raises the bar; it is no
guarantee.

## 7. API and permissions

Shapes in [openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml), under `/api/v1/security/checks`.

| Endpoint | Permission |
|---|---|
| `GET /security/checks`, `/{id}` (with versions and history), `/hosts`, `/templates` | `security.read` |
| `POST /security/checks`, `PUT`, `DELETE /{id}`, `POST /{id}/restore` | `security.checks.manage` |
| `POST /security/checks/tests`, `GET /tests/{test_id}` | `security.checks.manage`; only who asked can read the rows |
| `PUT /security/checks/{id}/enabled` | off: `security.write`. On: `security.checks.manage` |

`security.checks.manage` is for signed-in admins and owners, on a device after a [step-up](api.md#step-up-on-a-device) (D-181), and for no API key. So Terraform cannot create a check; to keep checks in version control, define them in the file on the host (§2).

- A `PUT` names the version that was edited; another one is refused with `409`. 50 versions are kept, and an old one can be restored.
- Checks from a file have ids that start with `host.` and are changed there. They can be switched off here, which stops the findings and not the query. One that leaves the file goes silent and is deleted here by a person.
- A test runs once, within seconds, opens no finding, and is forgotten after an hour. At most five wait at a time; one that no host takes within two minutes expires.
- An organization can have 200 checks.

Audit log: `security.check.create`, `.update`, `.restore`, `.enable`, `.disable`, `.delete` and `.test` (with the query).

## 8. What a stolen administrator account can read

Whoever controls an administrator's session in openlog, or openlog itself, can write any `SELECT` and read its result with "Test now": **everything that the database account of an entry with `sql_from_openlog: true` may read**,
seven rows of eight columns at a time. That needs a browser session, or a device and the password, and every test is in the audit log with its query. They cannot write, run a second statement, use another account or database, raise the limits above, or
reach a database whose entry does not allow it. Against somebody who controls openlog itself, the audit log is no protection.

So: give the account `SELECT` on the columns the checks need and on nothing else. Where even that is too much, leave `sql_from_openlog` off and keep the definitions in the file, or set `values: none`.

## 9. Storage and templates

| Table | Holds |
|---|---|
| `security_checks`, `security_check_versions` | definitions |
| `security_check_state`, `security_check_runs` | the newest result; results, equal ones in a row as one line (90 days) |
| `security_check_tests`, `security_check_hosts` | tests (an hour); what hosts offer (30 days after they last asked) |
| `security_database_streams` | how far the logs of databases were read |

Definitions are part of the organization's data export. The templates in `internal/security/check_templates` use the tables of an invented shop. Each has an example with rows that must and must not be reported, which is run on PostgreSQL and MariaDB.

Metric of ingest: `openlog_custom_check_requests_total`.

Tested with PostgreSQL 17 and pgaudit 17, and with MariaDB 11.4 and server_audit 1.4. Not tested with a managed database service.
