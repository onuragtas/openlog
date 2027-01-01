# Alerts on business rules

Some of the worst failures look healthy: no error, no slow request, and money that does not add up. Describe what must always be true, and let
openlog tell you when it is not.

There are two ways here. Prefer the first: it needs no access to a database. A third one, [checks on your own data](/guide/custom-checks), opens a security finding that names the rows, and
also says who writes to a database.

| | The application reports it | A query checks it |
|---|---|---|
| Good for | something that happens: "a refund above the order", "no order for 30 minutes" | something that is so: "paid, but without a payment" |
| Needs | traces, logs or metrics you already send | a read-only database role on one host |
| You set up | an OQL alert in openlog | a few lines in the infra agent's `config.yaml`, and an alert |

## With OQL

An alert of the type **OQL** runs any [OQL](/contracts/oql) query with one number as its result over the last minutes. Examples:

```sql
-- orders stopped: alert when the value is below 1 over 30 minutes
SELECT count(*) FROM Transaction WHERE service.name = 'shop' AND transaction.name = 'POST /orders'

-- something your code logs when a rule is broken: alert above 0
SELECT count(*) FROM Log WHERE service.name = 'billing' AND body LIKE '%refund exceeds order%'
```

Without an event the first query is `0`, so it also fires when the service is down. If you sample traces, count a metric or a log instead of transactions.

## With a SQL check

The infra agent runs a query that **must return no rows**, and sends how many it returned. Each row is one violation. PostgreSQL, MySQL 8 and MariaDB
are supported.

### 1. Create a role that can read only what the query needs

```sql
-- PostgreSQL
CREATE ROLE openlog_check LOGIN PASSWORD '<password>';
GRANT SELECT (id, paid, created_at) ON orders TO openlog_check;
GRANT SELECT (id, order_id) ON payments TO openlog_check;

-- MySQL, MariaDB
CREATE USER 'openlog_check'@'127.0.0.1' IDENTIFIED BY '<password>';
GRANT SELECT (id, paid, created_at) ON shop.orders TO 'openlog_check'@'127.0.0.1';
GRANT SELECT (id, order_id) ON shop.payments TO 'openlog_check'@'127.0.0.1';
```

Use this role for nothing else. The agent refuses a PostgreSQL superuser, a member of the roles that read server files or end sessions of others
(`pg_read_server_files`, `pg_signal_backend`…), and a MySQL user with `SUPER`, `FILE` or an administration privilege such as `root`.

### 2. Describe the check on the host

In `/etc/openlog-infra-agent/config.yaml`, on one host that reaches the database:

```yaml
sql_checks:
  - name: paid-without-payment
    engine: postgresql              # or mysql
    endpoint: 127.0.0.1:5432        # or unix:/var/run/postgresql/.s.PGSQL.5432
    database: shop
    username: openlog_check
    password: file:/etc/openlog-infra-agent/check.password   # or env:NAME
    interval: 5m                    # default, at least 30s
    timeout: 5s                     # default, at most 1m
    max_rows: 1000                  # default; counting stops here
    query: |
      SELECT o.id FROM orders o
      LEFT JOIN payments p ON p.order_id = o.id
      WHERE o.paid AND p.id IS NULL
        AND o.created_at > now() - interval '1 day'
        AND o.created_at < now() - interval '10 minutes'
```

Limit the time range, so that an index can serve the query, and leave out the last minutes, so that an order that is being paid is not a violation. On MySQL
every column of the query needs a name of its own; `SELECT 1` is enough.

Then restart the agent: `sudo systemctl restart openlog-infra-agent`.

### 3. Create two alerts

Both are of the type **metric threshold**, grouped by `attr.openlog.check.name`, with the aggregation `last` and a window of three intervals (15 minutes here):

| Metric | Condition | Says |
|---|---|---|
| `openlog.check.violations` | above `0` | the rule is broken, and how often |
| `openlog.check.up` | below `1` | the check could not run. Without this alert, a changed table or password looks like "all is well" |

A check that fails sends no number of violations, because `0` would be a lie. Its `error.type` says why: `sqlstate_42501` (PostgreSQL's code), `mysql_1142` (MySQL's
error number), `timeout`, `connection`, `password_unavailable`, `superuser_refused` or `privileged_role_refused`.

## What leaves the host

A number, the name of the check and the name of the database. Nothing else:

- The database counts the rows. Their contents reach neither openlog nor the agent.
- Statement, user and password are read from `config.yaml` on that host. They are not sent to openlog and cannot be set from openlog, so whoever takes over openlog
  cannot run SQL on your databases. ([Custom checks](/guide/custom-checks) can be written in openlog, but only where the configuration of the host allows it.)
- A database error is reported as its code, because its text can quote a value of your data.

## Limits

- The query runs in a read-only transaction, with a statement and lock timeout, over one connection that is closed afterwards. At most two checks run at a time.
- A read-only transaction refuses to change data. It does not stop a function that acts outside the database, so the grants of the role are what really limits a check.
- A query that reads a large table costs the database that much work every interval. Try it with `EXPLAIN` first, or run the check on a replica.
- The alert says how many rows broke the rule and not which. Run the query yourself to see them, or use a [custom check](/guide/custom-checks).
- Tested with PostgreSQL 16, MySQL 8.4 and MariaDB 11.4.
