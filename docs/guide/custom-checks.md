# Checks on your own data

Some attacks leave no trace in a system log: somebody changes a balance with SQL, pays themselves, or makes themselves an administrator. Only you know what must always be true
in your data. Tell openlog, and it opens a [security finding](/contracts/security) when it is not.

There are two kinds, both under **Security → Custom checks**:

| | Query | Database watch |
|---|---|---|
| Says | something is wrong in the data, and which rows | who wrote, changed rights or connected, within a minute or two |
| Needs | a read-only account on the database | the audit log of the database, collected by openlog |
| Works with | PostgreSQL, MySQL 8, MariaDB | PostgreSQL (pgaudit), MariaDB (server_audit) |

The examples are about a shop with wallets and payouts. Put in your own names. If you only need to know *how many* rows break a rule, and as a metric, see [Alerts on business rules](/guide/business-rules).

## Queries

### 1. Create an account that can read only what the checks need

```sql
-- PostgreSQL
CREATE ROLE openlog_check LOGIN PASSWORD '<password>';
GRANT SELECT (id, balance) ON wallet TO openlog_check;
GRANT SELECT (wallet_id, amount) ON wallet_transaction TO openlog_check;

-- MySQL, MariaDB
CREATE USER 'openlog_check'@'127.0.0.1' IDENTIFIED BY '<password>';
GRANT SELECT (id, balance) ON shop.wallet TO 'openlog_check'@'127.0.0.1';
GRANT SELECT (wallet_id, amount) ON shop.wallet_transaction TO 'openlog_check'@'127.0.0.1';
```

Leave out names, e-mail addresses, IBANs and passwords: what this account cannot read, nobody can read through openlog. An administrator's account is refused.

### 2. Let a host offer the database

In `/etc/openlog-infra-agent/config.yaml` of one host that reaches the database:

```yaml
custom_checks:
  databases:
    - name: shop                      # the name you will see in openlog
      engine: postgresql              # or mysql (also MariaDB)
      endpoint: 127.0.0.1:5432        # or unix:/var/run/postgresql/.s.PGSQL.5432
      database: shop
      username: openlog_check
      password: file:/etc/openlog-infra-agent/check.password   # or env:NAME
      sql_from_openlog: true          # queries you write in openlog may run here
```

Restart the agent: `sudo systemctl restart openlog-infra-agent`. Then approve the host in openlog if it is not yet approved (the host's page → **Host identity**; compare the fingerprint).

::: warning What `sql_from_openlog` means
Whoever gets into an administrator's account of openlog can then read everything the database account may read. They cannot change anything. Without this line, openlog never sends a query to
the database; use a file on the host instead (below).
:::

### 3. Write the check

**Security → Custom checks → New query**. Start from a template, put in your tables, and press **Test now**: the host runs the query once and shows the rows, without opening a finding.

| Kind | For | Example |
|---|---|---|
| Rows that should not exist | something that must never be so | a balance that is not the sum of its transactions |
| A number against a limit | too many, too few | more than 200 sign-ups in an hour |
| New events | something that happened and somebody should look at | a new administrator |

- Name the columns that may leave the host as evidence, such as an id and an amount. All others stay in the database. A column can be masked.
- Limit the time range so that an index can serve the query, and leave out the last minutes when two rows are written one after the other.
- For new events, write `created_at > '{since}'`. The agent puts in the time of its last run (UTC).
- Every column of the query needs a name; write `count(*) AS sign_ups`. In PostgreSQL use names in lower case.

The finding closes by itself when the query is clean again. An event is closed by a person.

### Or: keep the queries on the host

The SQL then never reaches openlog, and the file can be in your version control. openlog shows the check and its results, and cannot change it.

```yaml
# config.yaml
custom_checks:
  databases:
    - {name: shop, engine: postgresql, endpoint: "127.0.0.1:5432", database: shop, username: openlog_check, password: "file:/etc/openlog-infra-agent/check.password"}
  definitions: /etc/openlog-infra-agent/custom-checks.yaml
```

```yaml
# custom-checks.yaml
checks:
  - name: payout-without-request      # a-z 0-9 . _ -
    title: Payout without an approved request
    severity: critical                # critical, high, medium, low, info
    remediation: Stop the payout and ask the payments team.
    kind: rows                        # default; or number (operator, threshold), events ({since})
    database: shop
    columns: [{name: id}, {name: iban, mask: partial}]   # mask: partial or hash
    interval: 5m                      # default, at least 1m
    timeout: 5s                       # default, at most 30s
    allowed_rows: 0                   # rows you know and accept
    query: |
      SELECT p.id, p.iban FROM payout p
      LEFT JOIN payout_request r ON r.id = p.request_id AND r.status = 'approved' AND r.amount = p.amount
      WHERE r.id IS NULL
```

## Database watch

A query says that something is wrong, minutes later. A watch says who did it. It reads the audit log of the database and reports:

- a write to a sensitive table by anybody but your application,
- a change of the schema, of rights or of accounts,
- a connection from a client you did not name,
- any touch of a decoy: an account or a table that exists only as bait,
- and when the audit itself is switched off or goes silent.

### PostgreSQL

Install the package for your version, such as `postgresql-17-pgaudit` on Debian and Ubuntu or `pgaudit_17` on RHEL (from the PostgreSQL repository). Then, in `/etc/postgresql/17/main/conf.d/90-openlog-audit.conf` or at the end of `postgresql.conf`:

```ini
shared_preload_libraries = 'pgaudit'     # keep what is already there: 'pg_stat_statements, pgaudit'
pgaudit.log = 'ddl, role'                # changes of the schema, of rights and of accounts
pgaudit.role = 'openlog_audit'           # tables this role has rights on are audited
pgaudit.log_statement = off              # no statement, and so no value, in the log
pgaudit.log_parameter = off
log_connections = on
log_line_prefix = '%m [%p] %q%u@%d %h '  # who, which database, from where
```

Restart PostgreSQL once, in a quiet minute. Then, as an administrator in your database:

```sql
CREATE EXTENSION pgaudit;
CREATE ROLE openlog_audit NOLOGIN;      -- nobody signs in with it; its rights only mark the tables
GRANT INSERT, UPDATE, DELETE ON wallet, wallet_transaction, payout TO openlog_audit;
```

`TRUNCATE` is not audited by pgaudit in this mode. Make sure that only the owner of the tables has the right to it.

### MariaDB

In the server's configuration, then restart it:

```ini
[mariadb]
plugin_load_add = server_audit
server_audit_logging = ON
server_audit_events = CONNECT,TABLE       # no statements, and so no values
server_audit_output_type = file
server_audit_file_path = /var/log/mysql/server_audit.log
server_audit_excl_users = shop_app        # your application: its reads and writes would fill the log. Its connections are logged all the same
```

MySQL itself has no free audit log that openlog reads. Use queries there.

### Send the log to openlog

In the agent's `config.yaml`, on the host of the database:

```yaml
logs:
  enabled: true
  files:
    - path: /var/log/postgresql/*.log     # MariaDB: /var/log/mysql/server_audit.log
```

Such a log can hold more than openlog needs: the text of a failed statement, and so a customer's data. Keep that on the host:

```yaml
    - path: /var/log/postgresql/*.log
      include_lines:                     # shop is the name of the database
        - '@shop .*(AUDIT: |connection authorized: |FATAL: )'
        - 'LOG:  parameter "'
```

If the database logs to the journal, use `logs.journald.enabled: true`. If it runs in a container and prints its log, nothing is needed: name the container in the watch. A busy application without a connection pool writes one line for every connection.

### Decoys

Optional, and the best alarm there is: nobody has a reason to touch them. Use names that fit your system.

```sql
-- An account without any right. Leave its password where an intruder would look: an old .env file, a note, a forgotten job.
CREATE ROLE reporting_old LOGIN PASSWORD '<password>';

-- A table that looks worth stealing, with invented rows. Everybody may read it, because a refused read is not in the log.
CREATE TABLE bank_accounts_old (id int, holder text, iban text);
GRANT SELECT ON bank_accounts_old TO PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON bank_accounts_old TO openlog_audit;
```

On MariaDB, create the account and the table and leave out the last two lines; an account without rights cannot read the table there, but your application's can.

### Create the watch

**Security → Custom checks → New database watch**. The important fields:

- **Who may write:** your application as `role@client`, such as `shop_app@192.0.2.10`, `shop_app@192.0.2.0/24` or `shop_app@local` for a unix socket. Name the account of your migrations too.
- **Who may only connect:** backups, monitoring, the agent's own account `openlog_check@127.0.0.1`.
- **Look at the audit settings:** choose the database of `custom_checks`. The agent then checks every five minutes that the audit is on, complete, and that the decoys are in order. It works without `sql_from_openlog`.
- **Report silence after:** 30 minutes, when the line above is set.

Until the first line of the log has arrived, the watch says **No log arrives**: nothing is watched yet, even when the audit itself is in order.

In the first days you will see accounts you forgot. Add those you know; each of the others is a question worth asking.

## When a check does not run

It never counts as clean. After two failures in a row, or when nothing arrives for two intervals, you get a finding, and the list says why:

| Code | What to do |
|---|---|
| `not_allowed` | the host has no `sql_from_openlog: true` for this database |
| `sqlstate_42501`, `mysql_1142`, `mysql_1143` | the account lacks `SELECT` on a table or column |
| `sqlstate_42P01`, `mysql_1146` | a table does not exist; write its schema too |
| `sqlstate_57014`, `mysql_1969`, `mysql_3024`, `timeout` | the query is too slow; look at it with `EXPLAIN` |
| `superuser_refused`, `privileged_role_refused` | use an account that can only read |
| `not_one_row`, `no_value` | a number check needs exactly one row with a number; use `coalesce(…, 0)` |
| `host_not_approved` (in the agent's log) | approve the host in openlog |

## Limits

- A query shows that something is wrong, not who did it, and a clever intruder can write rows that satisfy it. Together with a watch it is much harder.
- A database superuser can hide what they do in their own session. Their connection is still reported.
- Writing a check and trying it also works in the mobile app, which asks for your password first. Switching one off needs no password.
- Tested with PostgreSQL 17 and MariaDB 11.4. Not tested with managed services such as RDS, where the log reaches you in another way.

The details are in the [contract](/contracts/custom-checks).
