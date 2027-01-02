# Contract: Alerting (M2, D-030)

Rules evaluate telemetry of one organization, open **incidents** and deliver **notifications** to Slack, e-mail
(SMTP), generic webhooks (HMAC-signed), Microsoft Teams, PagerDuty, Opsgenie and Telegram; **routing rules** (§5.6) decide
which channels an incident reaches. Plan: [10-m2.md §1](../plan/10-m2.md), cluster rule:
[04-cluster.md](../plan/04-cluster.md) (Alert row). HTTP API: [api.md](api.md#alerting) /
[openapi.yaml](openapi.yaml) (tag `alerts`). Tables: [postgres.md](postgres.md#alerting-0004-alerting-0088-alert-routing).
Configuration: [config.md](config.md#openlog-alert). Code: `internal/alert`, `cmd/openlog-alert`, `internal/api/alerts.go`.

## 1. Components

| Component | Runs in | Does |
|---|---|---|
| Rule/channel/mute/incident API | `openlog-api` (every pod) | CRUD, preview, test send, incident actions. Encrypts channel secrets |
| Evaluator | `openlog-alert` (N replicas) or `openlog-allinone` (`OPENLOG_ALERT_ENABLED=true`) | Leases rules, evaluates them on schedule, writes state transitions, incidents and outbox rows in **one transaction** |
| Dispatcher | same processes as the evaluator | Claims outbox rows (`FOR UPDATE SKIP LOCKED`), delivers them, retries, writes the delivery log |

All state is in PostgreSQL (D-006): an `openlog-alert` pod can be killed at any time. Telemetry in ClickHouse is only
read, and only through the tenant-scoped query layer (`internal/api/query`): the evaluator builds a `query.Scope` from
`organizations.tenant_id` of the rule's organization (never from rule content); every filter value and attribute key is
a bound query parameter. The only ClickHouse writes are the evaluation history (§3.6), which is not needed for evaluation, and the values that §8 compares.

## 2. Rules

### 2.1 Common fields

| Field | Type | Default | Notes |
|---|---|---|---|
| `name` | string | required | 1–200 chars |
| `description` | string | `""` | ≤ 2000 chars |
| `type` | enum | required | `metric_threshold`, `log_match`, `no_data`, `discovery`, `apm` (§2.6), `apm_no_data` (§2.7), `apm_error` (§2.9), `oql` (§2.10), `slo_burn` (§2.11), `anomaly` (§2.12), `inventory_change` (§2.13) |
| `severity` | enum | `warning` | `critical`, `warning`, `info` |
| `enabled` | bool | `true` | |
| `interval_seconds` | int | `60` | 10–3600, evaluation period |
| `for_seconds` | int | `0` | 0–86400, the condition must hold this long before firing (`pending`). Ignored for `discovery`, `apm_error` and `inventory_change` |
| `recovery_for_seconds` | int | `0` | 0–86400, the recovery condition must hold this long before the incident resolves |
| `condition` | object | required | per type, §2.2–2.6 |
| `channel_ids` | uuid[] | `[]` | ≤ 20 channels of the same organization |
| `renotify_interval_seconds` | int | `0` | 0 = off, else 300–604800: repeat the notification while the incident is open and not acknowledged |
| `flapping` | object | `{"enabled": true, "transitions": 4, "window_seconds": 3600, "hold_seconds": 600}` | §3.4 |
| `runbook_url` | string | `""` | `http(s)` URL, ≤ 2000 chars |
| `labels` | map | `{}` | ≤ 20 pairs; keys `^[a-zA-Z0-9_.-]{1,64}$`, values ≤ 256 chars; added to incident labels |

`version` (read-only) increases on every change. Validation errors → `400 invalid_argument` with the field path
(`condition.threshold: required`).

**Filters** (`filters`, ≤ 20, AND-ed): `{"field": F, "op": OP, "values": ["…"]}`.
`F` ∈ `host.id`, `host.name`, `service.name`, `attr.<key>` (data point / log record attribute), `resource.<key>`
(resource attribute, e.g. `resource.env`). `OP` ∈ `eq`, `neq` (exactly one value), `in`, `not_in` (1–100 values),
`contains` (one value, case-insensitive substring). Values ≤ 1024 bytes, keys `^[A-Za-z0-9_.\-/]{1,128}$`.

**Group by** (`group_by`, ≤ 5): `host` (labels `host.id`, `host.name`), `service` (`service.name`), `attr.<key>`,
`resource.<key>`. Each distinct group is a separate **series** ("multi-dimensional"). Empty = one series for everything
that matches. At most `OPENLOG_ALERT_MAX_SERIES_PER_RULE` (1000) series per evaluation; more → evaluation `error`
(`too many series`), state unchanged.

**Target selection** is expressed with filters: one host (`host.id eq …`), a tag (`resource.env eq prod`) or all hosts
(no host filter) — combined with `group_by: ["host"]` for one series per host.

### 2.2 `metric_threshold`

```json
{"metric": "system.cpu.utilization", "aggregation": "avg", "series_aggregation": "sum",
 "window_seconds": 60, "filters": [{"field": "attr.cpu.mode", "op": "not_in", "values": ["idle"]}],
 "group_by": ["host"], "operator": "gt", "threshold": 0.9, "recovery_threshold": 0.8, "missing_data": "keep"}
```

| Field | Default | Notes |
|---|---|---|
| `metric` | required | metric name (gauges and sums; histograms use `count`/`sum` of their `value` column only) |
| `aggregation` | `avg` | per underlying time series over the window: `avg`, `min`, `max`, `sum`, `last`, `count`, `rate`, `p50`, `p95`, `p99` |
| `series_aggregation` | `avg` (`sum` for `rate`, `count`) | across the time series of one group: `avg`, `sum`, `min`, `max`. Ignored for percentiles |
| `window_seconds` | `300` | 10–21600 |
| `operator` | required | `gt`, `gte`, `lt`, `lte` |
| `threshold` | required | finite number |
| `recovery_threshold` | `null` (= `threshold`) | hysteresis; must not be on the breaching side (`gt/gte`: ≤ threshold, `lt/lte`: ≥ threshold) |
| `missing_data` | `keep` | §3.3 |

Aggregation math over the window `[end − window, end)` (raw `openlog.metrics`):
- `avg` = Σvalue / count, `min`, `max`, `sum`, `count`, `last` = value with the greatest timestamp, per time series
  (`series_id`), then `series_aggregation` across the series of the group.
- `rate` (per second): cumulative monotonic sums: sum of positive consecutive differences (a counter reset counts as 0)
  divided by the window; delta sums: Σvalue / window. Then `series_aggregation` (default `sum`).
- `p50`/`p95`/`p99`: `quantile` over all raw points of the group (not per series).

### 2.3 `log_match`

```json
{"query": "timeout", "severity_min": "ERROR", "filters": [], "group_by": ["host"],
 "window_seconds": 300, "operator": "gte", "threshold": 5, "recovery_threshold": null}
```
Value = number of log records in the window whose body contains `query` (case-insensitive; empty = any) with
`severity_number ≥ severity_min` (OTel names or a number; empty = any). Inventory events are excluded like in the logs
API. A group without matching records has value `0` (so `lt` conditions work and firing groups recover).

### 2.4 `no_data`

```json
{"signal": "host", "metric": "", "filters": [{"field": "resource.env", "op": "eq", "values": ["prod"]}],
 "group_by": ["host"], "window_seconds": 300, "lookback_seconds": 86400}
```
- `signal`: `host` (any telemetry: `openlog.hosts.last_seen`), `metric` (requires `metric`), `log`.
- `group_by` is required (`host` or `service`; `host` only for `signal=host`).
- Expected series = groups with data within `lookback_seconds` (600–604800, > window). Value = seconds since the last
  data point. Breaching when value ≥ `window_seconds` (60–86400). Recovers when data arrives again. A series older than
  the lookback disappears and its incident resolves with reason `expired`.

### 2.5 `discovery`

```json
{"event": "service_disappeared", "filters": [{"field": "host.name", "op": "eq", "values": ["web-1"]}],
 "match": "redis", "window_seconds": 900, "lookback_seconds": 86400}
```
Uses inventory items (semantic-conventions §3). `event`:
- `service_disappeared`: a `discovered_service` key (`<rule_id>:<instance>`) present on a host during
  `(end − lookback, end − window]` is absent from every snapshot of that host in `(end − window, end]`, and the host did
  report a snapshot in `(end − window, end]` (a silent host is a `no_data` case). Resolves when the service is seen again
  or when the key is older than the lookback (`expired`).
- `port_opened`: a `listening_port` key present in `(end − window, end]` was not present during
  `(end − lookback, end − window]` although the host reported snapshots then (new hosts do not fire). Resolves once the
  key is older than one window (the change is no longer new).

`match` (optional) is a case-insensitive substring of the item key. `window_seconds` 300–86400 must be ≥ the agent's
inventory interval; `lookback_seconds` > window, ≤ 604800. Series labels: `host.id`, `host.name`, `service` or `port`.
Value = 1 while the event condition holds. `for_seconds` is ignored; `interval_seconds` default for this type is 300.

### 2.6 `apm`

Conditions on the APM rollup of [apm.md](apm.md) §4/§10 (`apm_transactions_1m`, read through the query layer):
```json
{"service_name": "checkout", "service_namespace": null, "environment": "prod", "transaction_type": "",
 "transaction_name": "", "metric": "p95_ms", "group_by": ["transaction"], "window_seconds": 300,
 "min_requests": 10, "operator": "gt", "threshold": 800, "recovery_threshold": 600, "missing_data": "keep"}
```
| Field | Default | Notes |
|---|---|---|
| `service_name` | required | exact `service.name` |
| `service_namespace`, `environment` | `null` | `null` = all (aggregated), a string (also `""`) = exact match (apm.md §1) |
| `transaction_type`, `transaction_name` | `""` | `""` = all transactions |
| `metric` | required | `throughput` (requests/min), `error_rate` (0..1), `errors`, `avg_ms`, `p50_ms`, `p95_ms`, `p99_ms`, `apdex` (apm.md §4 definitions, weighted, histogram quantiles) |
| `group_by` | `[]` | `environment`, `transaction` (labels `environment`, `transaction.type`, `transaction.name`) |
| `window_seconds` | `300` | 60–21600, rounded up to whole minutes; windows end at the last complete minute |
| `min_requests` | `0` | a series with fewer (weighted) requests in the window has no value (missing data), avoiding alerts on a handful of requests |
| `operator`, `threshold`, `recovery_threshold`, `missing_data` | | as §2.2 |

Apdex uses the service's configured T (`apm_service_settings`, exact namespace/environment, then the service wildcard,
else `OPENLOG_APM_DEFAULT_APDEX_T`) resolved per series at evaluation time. Without requests `error_rate`, latency and
Apdex have no value; `throughput` and `errors` are 0. Series labels always include `service.name`.

### 2.7 `apm_no_data`

A service stopped reporting transactions (the no-data semantics of §2.4 on the APM rollup `apm_transactions_1m`):
```json
{"service_name": "checkout", "service_namespace": null, "environment": "prod", "group_by": [],
 "window_seconds": 600, "lookback_seconds": 86400}
```
| Field | Default | Notes |
|---|---|---|
| `service_name` | `""` | exact `service.name`; `""` = every service (one series per service) |
| `service_namespace`, `environment` | `null` | `null` = all, a string (also `""`) = exact match (apm.md §1) |
| `group_by` | `[]` | `namespace`, `environment`: additional series dimensions (labels `service.namespace`, `environment`) |
| `window_seconds` | `600` | 60–86400, rounded up to whole minutes |
| `lookback_seconds` | `86400` | 600–604800, > window, rounded up to whole minutes |

- Expected series = services (per group) with at least one transaction minute within the lookback. Value = seconds
  from the end of the last minute with transactions to the end of the last complete minute before the window end
  (a service that reported in the last complete minute has value 0). Breaching when value ≥ `window_seconds`;
  recovers when transactions arrive again; a series older than the lookback resolves as `expired`.
- Series labels: `service.name`, plus `service.namespace`/`environment` when grouped or fixed by the condition. Series
  key: `service.name=…[|service.namespace=…][|environment=…]`.
- `for_seconds` applies; `interval_seconds` default 60. Entry spans with `sample_weight = 0` do not count (apm.md §4).

### 2.9 `apm_error`

Event rule on the error inbox ([apm.md](apm.md) §3.4): a **new error group** appeared, or a resolved group **regressed**.
```json
{"event": "new_group", "service_name": "checkout", "service_namespace": null, "environment": "prod",
 "match": "timeout", "window_seconds": 300, "min_count": 5}
```
| Field | Default | Notes |
|---|---|---|
| `event` | required | `new_group` · `regressed` |
| `service_name` | `""` | exact `service.name`; `""` = every service |
| `service_namespace`, `environment` | `null` | `null` = all, a string (also `""`) = exact match |
| `match` | `""` | case-insensitive substring of the error type or the normalized message |
| `window_seconds` | `300` | 60–86400, rounded up to whole minutes |
| `min_count` | `0` | `new_group` only: weighted occurrences within the window at least (avoids alerting on a single occurrence); 400 with `regressed` |

- `new_group`: groups (`apm_error_groups`) whose first occurrence is within `[end − window, end)`, excluding ignored
  groups. `regressed`: first runs regression detection on the resolved groups in scope (reopening them, apm.md §3.4),
  then reports the groups with `regressed_at` within the window. Needs PostgreSQL (evaluation error otherwise).
- One series per group: key `error.group_id=<16 hex>`; labels `service.name`, `service.namespace`, `environment`,
  `error.group_id`, `error.type`, `error.message`. Value 1 while the event is in the window; the series then
  disappears and resolves as `expired` (like `discovery`). `for_seconds` is ignored; `interval_seconds` default 60.
- Preview (`Range`) is approximate: `new_group` uses first-seen times without `min_count`; `regressed` uses the stored
  `regressed_at` (no detection).
- Summary: `new error group in checkout (prod): TimeoutError: upstream timed out after <n>ms` /
  `error group regressed in …`.

### 2.10 `oql`

Threshold on an OQL query ([oql.md](oql.md), D-065; `0021_alert_oql`):
```json
{"query": "SELECT percentile(duration.ms, 95) FROM Transaction WHERE service.name = 'checkout' FACET transaction.name",
 "window_seconds": 300, "operator": "gt", "threshold": 800, "recovery_threshold": 600, "missing_data": "keep"}
```
| Field | Default | Notes |
|---|---|---|
| `query` | required | exactly one number column; no `TIMESERIES`, `SINCE`/`UNTIL`, `COMPARE WITH`, `histogram` or `{{variables}}` (`400` with the position) |
| `window_seconds` | `300` | 60–21600; the query range is `[end − window, end)` |
| `operator`, `threshold`, `recovery_threshold`, `missing_data` | | as §2.2 |

- Without `FACET` one series (key `*`); with `FACET` one series per group, labels = facet attribute names (as written) →
  values, key `name=value|…`. Without `LIMIT` at most `OPENLOG_ALERT_MAX_SERIES_PER_RULE` groups are read (more →
  evaluation error `too many series`); a `LIMIT` keeps the top groups by value.
- Raw data is always read (no Metric rollup). A group without events has no value (missing data), except `count`,
  `sum`, `uniqueCount` and `rate` without `FACET`, which are `0`.
- Preview (`Range`) is exact: one query assigns every event to each window that contains it (`arrayJoin`), so windows may
  overlap; `window_seconds / step` must be at most 720.
- Summary: `<column> over 5m is 912 (> 800) (transaction.name=GET /cart)`. `interval_seconds` default 60.

### 2.11 `slo_burn`

Multi-window multi-burn-rate alerting on the error budget of one SLO ([slo.md](slo.md) §3, D-125;
`0087_slo`):
```json
{"slo_id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
 "windows": [{"name": "fast", "factor": 14.4, "long_seconds": 3600, "short_seconds": 300},
             {"name": "slow", "factor": 6, "long_seconds": 21600, "short_seconds": 1800}],
 "min_requests": 0}
```
| Field | Default | Notes |
|---|---|---|
| `slo_id` | required | an SLO of the organization (api.md [Service level objectives](api.md#service-level-objectives)) |
| `windows` | the two above | 1–4 pairs; `name` `^[a-z0-9_-]{1,32}$` (unique), `factor` > 0 and ≤ 1000, `long_seconds` 300–86400, `short_seconds` 60–`long_seconds` (default `long/12`), both rounded up to whole minutes |
| `min_requests` | `0` | a window whose long window has fewer (weighted) requests has no value |

- Value = `max over the windows of min(burn rate over long, burn rate over short) / factor`, so the comparison
  is fixed at `gte 1`: the factors carry the configuration and 1 means "burning at the configured rate". The
  burn rate is `(bad / requests) / (1 − objective)` over the window (slo.md §2), from `apm_transactions_1m`
  with the SLO's SLI (availability, or latency from the duration histogram).
- Requiring **both** windows means a burst that already stopped does not fire and a fixed incident recovers
  within the short window. Windows end at the last complete minute.
- One series per rule, key `slo.id=<uuid>`; labels `slo.id`, `slo.name`, `slo.window` (the window that
  produced the value), `service.name` and, when the SLO fixes them, `service.namespace`/`environment`.
- Without a value (no window has requests, or all are below `min_requests`) the missing-data behaviour is
  `keep`. `for_seconds` applies; `interval_seconds` default 60.
- Needs PostgreSQL for the definition: without it (or after the SLO was deleted) the evaluation is an error,
  the state is unchanged. Deleting an SLO does not delete its rules.
- Summary: `error budget of Checkout availability burns 21.6× too fast over 1h and 5m (≥ 14.4×)`.

### 2.12 `anomaly`

A **baseline** condition (D-129, `0089_alert_anomaly`): the signal is compared with the distribution of its own
recent history instead of with a fixed number — what a static threshold cannot do once hundreds of services each
have their own normal level.

```json
{"signal": "metric", "metric": "system.cpu.utilization", "aggregation": "avg", "series_aggregation": "avg",
 "filters": [], "group_by": ["host"], "window_seconds": 300, "seasonality": "daily", "lookback_days": 7,
 "direction": "upper", "sensitivity": 3, "min_samples": 3, "min_deviation": 0}
```

| Field | Default | Notes |
|---|---|---|
| `signal` | `metric` | `metric` (the §2.2 selector) or `apm` (the §2.6 selector) |
| `metric` | required | metric name (`signal=metric`) or an APM metric of §2.6 (`signal=apm`) |
| `aggregation` | `avg` | `signal=metric`: `avg`, `min`, `max`, `sum`, `count`, `last` — `rate` and percentiles need raw points, which the rollup does not keep |
| `series_aggregation` | `avg` (`sum` for `sum`/`count`) | across the time series of one group, as §2.2 |
| `filters`, `group_by` | `[]` | `signal=metric`: `host.id`, `service.name`, `attr.<key>` (the rollup has no host name or resource attributes, so series carry `host.id` only); `signal=apm`: `group_by` `environment`/`transaction`, no filters |
| `service_name`, `service_namespace`, `environment`, `transaction_type`, `transaction_name`, `min_requests` | | `signal=apm` only, as §2.6 |
| `window_seconds` | `300` | 60–21600, rounded up to whole minutes; must divide the season so the baseline windows cover the same slot |
| `seasonality` | `daily` | `none` (the preceding windows), `hourly`, `daily`, `weekly` |
| `lookback_days` | `7` | 1–28; gives `lookback / season` baseline samples, at most 200 (the most recent ones) |
| `direction` | `upper` | which side of the band alerts: `upper`, `lower`, `both` |
| `sensitivity` | `3` | half the band width in standard deviations, 0.5–20 |
| `min_samples` | `3` | 2–50; a series with fewer baseline samples has no value (missing data). `lookback_days` must give at least this many |
| `min_deviation` | `0` | absolute deviation below which nothing alerts (noise floor for signals that idle near a constant) |

- **Baseline.** The current window `[end − window, end)` is compared with the windows of the same seasonal slot,
  `[end − m·season − window, end − m·season)` for `m = 1 … samples`. Centre and scale are the **median** and
  `1.4826 × MAD` (median absolute deviation, scaled to estimate σ for normal data), not mean and standard
  deviation: an alerting history contains the previous incidents, and one past spike would raise a mean and
  inflate a standard deviation for the whole lookback, so the band would swallow the next real anomaly. The
  scale is never below 1 % of the baseline level.
- **Value.** `deviation ÷ (sensitivity × σ)`, so the comparison is fixed at `gte 1`: 0 = inside the band, 1 =
  exactly at its edge, 2 = twice as far out; the deviation is 0 on the side the `direction` does not watch or
  below `min_deviation`. A history without any variation reports a large finite ratio (every movement is an
  anomaly) — use `min_deviation` to keep such a signal quiet. `for_seconds` applies; `interval_seconds`
  default 60; missing-data behaviour is `keep`.
- **Data.** Only the 1-minute rollups are read (`metrics_1m`, `apm_transactions_1m`, apm.md §8), and only the
  minutes the seasonal slots need — a daily 7-day baseline reads 8 × window minutes per series, not 7 days.
- Series keys and labels are those of the underlying selector plus `anomaly.baseline` (the median at that
  evaluation) and `anomaly.direction` (`above`/`below`).
- **Preview** (`Range`) simulates every step end the same way. A preview whose range and lookback together
  would read more than 8000 minutes per series uses fewer (the most recent) baseline samples and is reported
  as `approximate`.
- Summary: `system.cpu.utilization avg over 5m is 6σ above the daily baseline 0.41 (≥ 3σ) (host.id=…)`.

### 2.13 `inventory_change`

```json
{"category": "listening_port", "key_pattern": "tcp:0.0.0.0:*", "kinds": ["added"], "unexplained_only": false,
 "filters": [{"field": "host.name", "op": "eq", "values": ["web-1"]}], "window_seconds": 900}
```
Fires for a recorded inventory change (api.md "Inventory changes", D-159, `0110_alert_inventory_change`): a new port, user, unit or
package, or one that changed or went. It reads `inventory_changes`, so it knows what the comparison knows: nothing for a host's first
snapshot, nothing for a restart, one change for a package upgrade.

- `category` (required): a category of that section. One rule watches one category.
- `key_pattern`: case-insensitive text in the item key. `*` stands for any text, and a pattern that has one must match the whole key. Empty
  matches every item. Keys look like `tcp:0.0.0.0:22`, `dpkg:openssl`, `sshd.service`, `deploy`.
- `kinds`: any of `added`, `removed`, `changed`; default all.
- `unexplained_only`: leave out what a package installation, upgrade or removal explains. That explanation rests on names (api.md), so a rule meant
  to catch an attacker should leave this off.
- `filters`: `host.id`, `host.name`, `resource.<key>`, as for `discovery`.
- `window_seconds` 300–86400, default 900. The window goes by when the change was **recorded**, not by the time of its snapshot, so that one
  found late still alerts. The incident resolves as `expired` when the change leaves the window.
- Parts that an upgrade folded into its package row do not fire on their own. They are in the row's `related`.
- Labels: `host.id`, `host.name`, `category`, `item`, `change`; one series per change. More changes than one evaluation may have series become
  one series per host with their number, because an upgrade of the whole fleet is no reason to say nothing.
- Value ≥ 1 while the condition holds. `for_seconds` is ignored; `interval_seconds` default 60.
- Summary: `listening port tcp:0.0.0.0:4444 added on web-1`.

The alert comes at most one snapshot, one minute of comparison and one evaluation after the change.

### 2.8 Recommended templates

A catalog of prebuilt rules (code: `internal/alert/templates.go`) for hosts (`host_cpu_high`, `host_memory_high`,
`host_disk_full`, `host_not_reporting`, `service_disappeared`), containers (`container_restarts`, `container_cpu_high`,
`container_unhealthy`), APM services (`apm_error_rate`, `apm_apdex_low`, `apm_latency_p95`, `apm_service_silent`),
Kubernetes (`k8s_pod_crashloop`, `k8s_pod_not_ready`, `k8s_node_not_ready`, `k8s_workload_replicas_unavailable`; code
`internal/alert/templates_k8s.go`, metrics of semantic-conventions §7.4), synthetic checks (`synthetic_check_failing`,
`synthetic_certificate_expiring`; code `internal/alert/templates_synthetics.go`) and integrations (nginx, Redis, MySQL, PostgreSQL; metric names of semantic-conventions §6). `GET /alerts/templates` lists
them with `en`/`tr` names, descriptions and parameters (`kind` number/duration/host/instance/service/environment/synthetic_check/text,
`unit`, `required`, `default`, `min`/`max`). `POST /alerts/templates/{id}/render` `{"params", "language", "name",
"channel_ids"}` returns a validated `RuleInput` (label `openlog.template=<id>`) that is previewed and created with the
normal rule endpoints; nothing is stored by rendering.

- Targets: host templates filter `host.id` when `host_id` is given (else all hosts, one series per host). Integration
  templates select one instance (`host_id` + `discovery_id` + `instance` → `resource.openlog.discovery.id/instance`
  filters, one series per host) or, without an instance, every instance of the integration
  (`resource.openlog.integration.id eq <id>`, grouped by `host` and `resource.openlog.discovery.instance`). APM
  templates take `service_name` and optional `environment`.
- Ratio thresholds (`redis_memory_high`: `ratio` × `redis.maxmemory`, `postgresql_connections_high`: `ratio` ×
  `postgresql.connection.max`) need one instance and resolve the reference's latest value in the last hour at render
  time (through the tenant-scoped query layer); missing or `0` → `409 failed_precondition`. The rule keeps the
  resolved number (re-render after changing the server setting).
- `container_restarts` alerts when the Docker restart count grew by at least `restarts` within the window
  (`rate` > (`restarts` − 0.5) / window).
- Synthetics templates (category `synthetics`) take an optional `check_id` (`attr.check.id eq`; empty = every check,
  so a rule written once covers the checks added later) and `check_name` for the rule name, and are grouped by
  `attr.check.name` and `attr.location` — the runs carry no host or service (D-132). `synthetic_check_failing`
  (`synthetics.check.success`, `avg`/`min` < `threshold` ratio, default 1 = any failed run) treats **missing data as
  breaching**: a check that stopped running is not a check that is passing. `synthetic_certificate_expiring`
  (`synthetics.certificate.expiry`, `last`/`min` < days, default 14) keeps missing data as it was — a window without a
  run says nothing about a certificate — and covers every `https` and `tls` check, which read the certificate on the
  handshake they already make (D-140).
- Kubernetes templates (category `kubernetes`) take optional `cluster_name` (`resource.k8s.cluster.name eq`) and
  `namespace` (`attr.k8s.namespace.name eq`; not on `k8s_node_not_ready`) and are always grouped by
  `resource.k8s.cluster.name` plus the object: `k8s_pod_crashloop` (`openlog.k8s.pod.status` with
  `attr.openlog.k8s.pod.reason eq CrashLoopBackOff`, `last`/`sum` > 0, per namespace and pod, missing data ok),
  `k8s_pod_not_ready` (`attr.openlog.k8s.pod.ready eq false`, phase not `Succeeded`/`Failed`, for 5 min),
  `k8s_node_not_ready` (`k8s.node.condition` with `attr.condition eq Ready`, `last`/`min` < 1 per `attr.k8s.node.name`,
  for 2 min: false and unknown alert), `k8s_workload_replicas_unavailable` (`openlog.k8s.workload.unavailable`, `min` over
  the window > 0 per namespace, kind and name; optional `kind` filter).
- Unknown or out-of-range parameters → `400` with `params.<key>`; unknown template → `404`.

## 3. Evaluation semantics

### 3.1 Schedule and alignment
- Each rule has a stable phase `φ = fnv32a(rule_id) mod interval` (seconds) so rules spread over the interval (jitter).
- An evaluation at wall time `now` covers the window ending at
  `end = floor((now − delay − φ) / interval) · interval + φ` with `delay = OPENLOG_ALERT_EVALUATION_DELAY` (15 s, lets
  the processor catch up). Windows are aligned: every pod computes the same `end`.
- `next_eval_at = end + interval + delay`. An evaluation whose `end` is not newer than the stored `last_eval_end` is
  skipped (idempotent across pods). Missed windows are not back-filled; if the previous evaluation is older than
  `2 × interval + delay`, a `pending` series restarts its `for` timer.

### 3.2 State machine (per series)

```
          breach               breach for ≥ for_seconds
   ok ───────────▶ pending ───────────────────────────▶ firing ──▶ (incident open)
   ▲                 │ no breach                          │ recovered for ≥ recovery hold
   └─────────────────┴───────────────────────────────────┘──▶ resolved (incident) → ok
```
- *breach*: `value OP threshold`. *recovered*: `NOT (value OP recovery_threshold)`. Between the two (hysteresis band)
  a firing series stays firing and a pending series returns to ok.
- `for_seconds = 0`: ok → firing directly. Entering firing opens **one incident** and enqueues one `opened`
  notification per enabled channel of the rule.
- Recovery hold = `recovery_for_seconds`, raised to `flapping.hold_seconds` while the series is flapping. A breach during
  the hold cancels it without a new incident or notification.
- Incident states: `open` → `acknowledged` (user) → `resolved` (auto or user). Resolve reasons: `recovered`, `manual`,
  `no_data` (missing_data=`ok`), `expired`, `rule_disabled`, `rule_deleted`, `rule_changed`.
- A manual resolve of a still-breaching series returns the series to `ok`: it goes through `pending` again and may open
  a new incident.
- Changing a rule's `type` or `condition`, disabling or deleting it resolves its open incidents (reason above) and clears
  its series state. Other edits (name, severity, channels, `for`) keep state.

### 3.3 Missing data (`metric_threshold`)
A series known to the state table (pending/firing/recovering) but absent from the current window:
`keep` (default) leaves the state unchanged; if absent for longer than `max(1h, 10 × window)` it resolves as `expired`.
`ok` treats it as recovered (incident resolves with reason `no_data`). `breach` treats it as breaching (value `null`).
`log_match` groups without records have value 0; `no_data`/`discovery`/`inventory_change` define absence themselves.

### 3.4 Flapping protection
The last 10 transitions into firing are kept per series. When `flapping.enabled` and at least `flapping.transitions`
(2–20) happened within `flapping.window_seconds` (300–86400), the series is **flapping**: its current incident is kept
open until the series has been recovered continuously for `flapping.hold_seconds` (60–86400), so a flapping signal
produces one incident and one pair of notifications. Timeline event `flapping` marks the start.

### 3.5 Budgets and limits
- Per pod: at most `OPENLOG_ALERT_MAX_CONCURRENT_EVALUATIONS` (16) evaluations at a time, per tenant at most
  `OPENLOG_ALERT_TENANT_MAX_CONCURRENT` (4) and `OPENLOG_ALERT_TENANT_EVALUATIONS_PER_MINUTE` (600, token bucket). An
  evaluation over budget is `throttled` and retried after one second (it keeps its window).
- Every ClickHouse query has `max_execution_time` = `OPENLOG_ALERT_QUERY_TIMEOUT` (20 s).
- `OPENLOG_ALERT_MAX_RULES_PER_ORG` (1000) rules per organization (API, `409 failed_precondition`).

### 3.6 Evaluation history (ClickHouse `alert_evaluations`)

With `OPENLOG_ALERT_EVALUATION_HISTORY=true` (default) every evaluation that **committed** (§4 fencing: at most one set of
rows per rule window) is summarized in `openlog.alert_evaluations` (`schema/clickhouse/0007_alert_evaluations.sql`):

| Column | Rule row (`series_key = ''`) | Series row |
|---|---|---|
| `tenant_id`, `rule_id`, `rule_type` | rule | rule |
| `evaluated_at` | end of the evaluated window (§3.1) | same |
| `labels` | `{}` | series labels |
| `value` | number of firing series | series value (`NULL` = no value) |
| `state` | `firing` if any series fires, else `pending` if any is pending, else `ok` | state after the evaluation (`ok`, `pending`, `firing`) |
| `result` | `ok` or `error` (an error evaluation has only the rule row) | `ok` |
| `duration_ms` | evaluation duration | same |

- **Write path:** independent of the processor. Each evaluator buffers rows and inserts them every 5 s (or per 10 000
  rows) directly into `alert_evaluations_local` of the shard `cityHash64(tenant_id, rule_id)` selects (D-018, the
  processor's direct-insert writer; all rows of a rule are on one shard). A failed batch is retried with the same
  insert deduplication token (never duplicated); while ClickHouse is unavailable at most 100 000 rows are buffered per
  pod and the oldest are dropped (`openlog_alert_evaluation_rows_total{result="dropped"}`). Rows buffered in a pod that
  dies are lost (a gap in the history; state and incidents are unaffected). SIGTERM flushes.
- TTL 30 days (`ttl_only_drop_parts`, daily partitions).
- **API:** `GET /api/v1/alerts/rules/{id}/evaluations?from&to` (viewer and API keys; default the last 24 h, at most
  30 days; `404` for a rule of another organization). Rows are bucketed to at most 500 points (`step_seconds` ≥ 10):
  per series the latest value in the bucket and the worst state (`firing` > `pending` > `ok`); per bucket of rule rows
  `firing_series` (maximum), `evaluations`, `errors`, `duration_ms` (latest) and `max_duration_ms`. At most 50 series
  (most non-ok buckets first); `truncated` when series or rows (50 000) were cut. Read through the tenant-scoped query
  layer (`query.AlertEvaluations`).

## 4. Rule ownership (leases)

Table `alert_rule_leases` (one row per rule, created with the rule) and `alert_evaluators` (heartbeats).
Every `OPENLOG_ALERT_LEASE_RENEW_INTERVAL` (10 s) each evaluator:
1. upserts its heartbeat; `live` = evaluators seen within `OPENLOG_ALERT_LEASE_TTL` (30 s);
2. renews its leases: `UPDATE … SET lease_until = now() + ttl WHERE owner = me` (disabled rules are released);
3. computes its fair share `ceil(enabled_rules / live)`;
4. above the share: releases the excess (latest `next_eval_at` first; `owner = ''`, `lease_until = -infinity`);
5. below the share: claims expired leases, oldest `next_eval_at` first:
   `SELECT … WHERE lease_until < now() ORDER BY next_eval_at LIMIT n FOR UPDATE SKIP LOCKED` → set owner, lease.

Timestamps use the database clock. A new pod gets its share within about two renew intervals; a dead pod's rules move
after the TTL; a stopping pod (SIGTERM) releases its leases and heartbeat at once.

**Fencing.** An evaluation commits only if, inside its transaction, the lease row (locked `FOR UPDATE`) still has
`owner = me AND lease_until > now() AND (last_eval_end IS NULL OR last_eval_end < end)` and the rule row still has the
evaluated `version` and `enabled = true`. Otherwise the whole transaction (series state, incidents, events, outbox rows)
is discarded (`openlog_alert_evaluations_total{result="lease_lost"|"stale"}`). The API locks the same lease row before
changing a rule or an incident, so both serialize. Two pods can therefore never both transition a series; the partial
unique index `alert_incidents_open_uniq (rule_id, series_key) WHERE state <> 'resolved'` is a second guard.

## 5. Notifications

### 5.1 Outbox and delivery
Rows in `alert_notifications` are inserted in the evaluation (or API) transaction that caused them:

| `kind` | When | Idempotency key |
|---|---|---|
| `opened` | series enters firing | `<incident_id>:opened:<channel_id>` |
| `acknowledged` | a user acknowledges the incident; only for channels that show who is on it (`pagerduty`, `opsgenie`, `telegram`) | `<incident_id>:acknowledged:<channel_id>` |
| `resolved` | incident resolved (any reason) | `<incident_id>:resolved:<channel_id>` |
| `renotify` | open, unacknowledged incident after `renotify_interval_seconds` since the last notification | `<incident_id>:renotify:<n>:<channel_id>` |
| `test` | `POST /alerts/channels/{id}/test` (sent synchronously by the API) | `test:<notification_id>` |
| `finding` | a severe security event opens or reopens ([security.md](security.md) §6); no incident | `finding:<finding_id>:<reopen count>:<channel_id>`, of the worst one in the message |
| `finding` | the verdict of a review with AI, event `security.review` ([security-review.md](security-review.md) §7); no incident | `finding-review:<review_id>:<channel_id>` |
| `finding` | an answer in a Telegram chat, to a pressed *Review with AI* (`security.review`) or a question (`security.answer`). `reply.message_id` is the message it answers; a mute does not hold it back | `reply-review:<review_id>`, `reply-question:<question_id>` |
| `security_digest` | the daily digest of findings; no incident | `security-digest:<org_id>:<unix time>:<channel_id>` |
| `finding`, event `security.block` | an address was blocked or unblocked at the firewall, or a firewall could not be updated ([blocking.md](blocking.md) §6); no incident, not to `pagerduty` and `opsgenie` | `block:<what>:<id>:<channel_id>` |
| `system` | a problem of openlog itself begins, gets worse or is over ([server-health.md](../operations/server-health.md)); events `system.notice` and `system.resolved` with the same `incident.id`; no incident | `system:<episode>:<level or resolved>:…:<channel_id>` |

The key is `UNIQUE` (`INSERT … ON CONFLICT DO NOTHING`) and sent to receivers (§5.3). Channels of `opened` = the
channels of the routing rule that matches the incident, else the enabled rule channels when the incident opens
(§5.6; stored on the incident); `acknowledged`/`resolved`/`renotify` go to the same channels.

Dispatchers (every `openlog-alert` pod, `OPENLOG_ALERT_DISPATCH_WORKERS` workers) claim due rows
(`status = pending AND next_attempt_at <= now()`, oldest first, `FOR UPDATE SKIP LOCKED`), set `status = sending`,
`claimed_until = now() + delivery timeout + 30 s`, deliver, then in one transaction write the attempt to
`alert_delivery_attempts`, the outcome to the row and an incident timeline event. Rules:
- **Ordering:** a row is not claimed while an older row of the same incident and channel is `pending`/`sending`.
  `acknowledged`/`resolved`/`renotify` are sent only if the `opened` row of that channel was `delivered`; otherwise
  they become `suppressed` (a receiver never gets a resolve without the opening message).
- **Retries:** network errors, timeouts, `408`, `429` (honouring `Retry-After`, ≤ 1 h), `5xx` and SMTP `4xx` are retried
  with exponential backoff and ±20 % jitter: 10 s, 30 s, 1 m, 2 m, 5 m, 10 m, 20 m, 30 m, then every 30 m. Other `4xx`
  and SMTP `5xx` fail at once. After `OPENLOG_ALERT_DELIVERY_MAX_ATTEMPTS` (10) attempts or 24 h the row is `failed`
  (give-up), with timeline event `notification_failed`.
- **Pod death:** a `sending` row whose `claimed_until` passed is returned to `pending` by any dispatcher. Delivery is
  therefore at-least-once: a duplicate is possible only if a process dies (SIGKILL/OOM/power) after the receiver accepted
  the message and before the outcome commit (milliseconds). SIGTERM finishes in-flight deliveries first. Webhook
  receivers deduplicate with `X-Openlog-Idempotency-Key`; e-mails carry a deterministic `Message-ID` that mail clients
  deduplicate. Evaluations are exactly-once by fencing (§4), so a pod death never creates a second incident or outbox row.
- Deleted or disabled channel → row `failed` (`channel deleted` / `channel disabled`) without attempts.
- Rows and attempts are kept 30 days after they finish (pruned by the evaluator loop).

### 5.2 Mute windows
`alert_mutes`: `starts_at`, `ends_at` (≤ 90 days apart), optional `rule_ids`, `matchers`
(`{"label", "op": "eq|neq|contains", "value"}` on incident labels; AND-ed). Checked by the dispatcher at delivery time:
- a matching `opened` row is postponed to the mute's end (timeline `notification_muted`); when it comes due and the
  incident is already resolved it is `suppressed` (and so is its `resolved` row);
- `resolved` rows are postponed like `opened` rows; `renotify` and `acknowledged` rows during a mute are `suppressed`
  (they are state updates, so postponing them is pointless).
Evaluation, incidents and the timeline are not affected by mutes. Incidents show `muted: true` while a mute matches.

**Recurring mutes.** A mute with `schedule` repeats; `starts_at`/`ends_at` of the input are then ignored:
```json
{"name": "nightly batch", "rule_ids": [], "matchers": [],
 "schedule": {"timezone": "Europe/Istanbul", "days": ["mon", "tue", "wed", "thu", "fri"], "start_time": "22:00",
              "end_time": "06:00", "from": null, "until": null}}
```
| Field | Notes |
|---|---|
| `timezone` | IANA name (default `UTC`) |
| `days` | `mon` … `sun` (stored deduplicated, Monday first) — or instead `rrule`: the RFC 5545 subset `FREQ=WEEKLY;BYDAY=MO,TU,…` (no ordinals) or `FREQ=DAILY`, optional `RRULE:` prefix and `INTERVAL=1`; stored normalized with the derived `days`. Other parts (`COUNT`, `UNTIL`, `BYHOUR`, …) → `400` |
| `start_time`, `end_time` | local `HH:MM`; `end_time` ≤ `start_time` means the next day (max. 23 h 59 min); equal → `400` |
| `from`, `until` | optional RFC3339 / unix ms bounds; `from` defaults to now; occurrences are clipped to `[from, until)` |
| `exdates` | optional, ≤ 366 local dates (`YYYY-MM-DD` or RFC 5545 `YYYYMMDD`) on which no occurrence **starts** (EXDATE subset); stored sorted and deduplicated |
| `holiday_calendar_ids` | optional, ≤ 10 holiday calendars of the organization whose dates are exceptions too (`400` for an unknown id) |

**Monthly rules.** `rrule` also accepts `FREQ=MONTHLY` with `BYMONTHDAY=1,15,-1` (±1..31; `-1` = last day; a day a
month does not have is skipped), `BYDAY=MO,TU` (every such weekday), ordinals `BYDAY=1MO,-1FR` (first Monday, last
Friday; ±1..5) and `BYSETPOS=±1..31` (positions in the month's set of days matching `BYMONTHDAY`/`BYDAY`, e.g.
`FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1` = last weekday). `BYMONTHDAY` and `BYDAY` together restrict each other
(`BYDAY=FR;BYMONTHDAY=13`). Duplicate parts, ordinals outside `MONTHLY`, `BYSETPOS` without `BYDAY`/`BYMONTHDAY` → `400`.
Monthly schedules store `days: []` and the normalized rule.

**Holiday calendars** (`alert_holiday_calendars`, `/alerts/holiday-calendars`): named date sets (≤ 1000 dates:
`YYYY-MM-DD` for one date, `MM-DD` or `--MM-DD` for every year) managed by admins and owners, read by every role. Dates
are local dates in each mute's time zone. Calendar edits apply to referencing mutes from their next check; a calendar
referenced by a mute cannot be deleted (`409 failed_precondition`).

- **Occurrences** start on every selected local date at `start_time` and end at `end_time` (same or next date). They
  keep local wall-clock times across DST changes (a 01:00–04:00 occurrence lasts 2 h on the night clocks go forward,
  4 h when they go back). A local time that does not exist (DST gap) moves forward by the gap (02:30 → 03:30); an
  ambiguous local time is the later instant (after the clocks went back). An occurrence whose converted end is not
  after its start is skipped.
- **Exceptions** skip occurrences that start on an exception date (exdate or holiday); an overnight occurrence that
  started the evening before still runs into the exception date. The next occurrence is searched up to 800 days ahead.
- Responses carry `upcoming` (up to 5 current/next occurrences with exceptions applied); `POST /alerts/mutes/preview`
  `{"schedule"}` returns the same for an unsaved schedule.
- A mute is active inside an occurrence (end exclusive); matching `opened`/`resolved` rows are postponed to the end of
  the **current occurrence**. Creating a mute whose schedule has no occurrence after now → `400`.
- Responses: `starts_at`/`ends_at` = the current or next occurrence (the last one after `until`), `schedule` as
  stored (`null` for one-off mutes), `active`. `GET /mutes` keeps recurring mutes until 7 days after `until`.
- Storage and mixed versions: `alert_mutes.schedule` (jsonb). `starts_at`/`ends_at` hold the current or next occurrence;
  dispatchers move them to the next occurrence once a minute after an occurrence ended, so dispatchers of an older
  version (which ignore `schedule`) mute during the same occurrences. Monthly rules and exceptions are ignored by
  dispatchers older than `0015_alert_holiday_calendars`: during a rolling upgrade they do not mute monthly schedules
  (empty `days`) and mute on exception dates.

### 5.3 Payloads

Common event fields (webhook body; the other formats render the same data):
```json
{"version": "1", "event": "incident.opened", "idempotency_key": "…:opened:…", "notification_id": "…",
 "sent_at": "2026-09-13T10:00:05.000000000Z",
 "organization": {"id": "…", "name": "Default"},
 "rule": {"id": "…", "name": "High CPU", "type": "metric_threshold", "severity": "critical",
          "runbook_url": "", "url": "https://openlog.example.com/alerts/rules/…"},
 "incident": {"id": "…", "state": "open", "url": "https://openlog.example.com/alerts/incidents/…",
              "summary": "system.cpu.utilization avg over 1m is 0.93 (> 0.9) on web-1", "value": 0.93,
              "threshold": 0.9, "labels": {"host.id": "…", "host.name": "web-1"},
              "opened_at": "…", "acknowledged_at": null, "resolved_at": null, "resolve_reason": null}}
```
`event` ∈ `incident.opened`, `incident.acknowledged`, `incident.resolved`, `incident.renotify`, `test`. Links use
`OPENLOG_PUBLIC_URL` (omitted when unset). Values in summaries are rounded to 4 significant digits.

**Generic webhook** — `POST` to the channel URL, `Content-Type: application/json`, `User-Agent: openlog-alert/<version>`,
`X-Openlog-Event`, `X-Openlog-Delivery: <notification_id>`, `X-Openlog-Idempotency-Key`,
`X-Openlog-Timestamp: <unix seconds>` and, when the channel has an HMAC secret,
`X-Openlog-Signature: sha256=<hex(HMAC-SHA256(secret, timestamp + "." + body))>`. Receivers must recompute the HMAC over
the raw body, compare in constant time and reject timestamps older than 5 minutes. 2xx = delivered. Redirects are not
followed.

**Slack** (incoming webhook) — `{"text": "<fallback>", "blocks": [header ("🔴 FIRING: High CPU" / "✅ RESOLVED: …"),
section with summary, section fields (Severity, Rule, Labels, Opened/Resolved), context (value vs threshold),
actions button "Open incident" (when a public URL is set)]}`. Success = HTTP 200.

**Microsoft Teams** (Workflows "When a Teams webhook request is received" or legacy incoming webhook) —
`{"type": "message", "attachments": [{"contentType": "application/vnd.microsoft.card.adaptive", "content":
{"type": "AdaptiveCard", "version": "1.4", "body": [TextBlock title (attention/good colour), TextBlock summary,
FactSet (Severity, Rule, State, Value, Threshold, labels…)], "actions": [Action.OpenUrl "Open incident"]}}]}`.
Success = HTTP 200/202.

**PagerDuty** (Events API v2) — `POST` to `https://events.pagerduty.com/v2/enqueue` (`region: eu` →
`https://events.eu.pagerduty.com/v2/enqueue`), the integration key as `routing_key`:
```json
{"routing_key": "…", "event_action": "trigger", "dedup_key": "openlog-<incident id>",
 "client": "openlog", "client_url": "https://openlog.example.com/alerts/incidents/…",
 "payload": {"summary": "FIRING: High CPU — system.cpu.utilization avg over 1m is 0.93 (> 0.9) on web-1",
             "severity": "critical", "source": "web-1", "component": "checkout", "group": "Default",
             "class": "metric_threshold", "timestamp": "2026-09-13T10:00:00.000000000Z",
             "custom_details": {"rule": "High CPU", "rule_type": "metric_threshold", "severity": "critical",
                                "state": "open", "value": "0.93", "threshold": "0.9", "organization": "Default",
                                "host.name": "web-1", "incident_id": "…", "incident_url": "…", "runbook_url": "…"}},
 "links": [{"href": "…", "text": "Open incident"}, {"href": "…", "text": "Alert rule"}]}
```
- **Lifecycle:** `incident.opened` and `incident.renotify` → `trigger`, `incident.acknowledged` → `acknowledge`,
  `incident.resolved` → `resolve`. The `dedup_key` is `openlog-<incident id>` for every notification of one incident,
  so updates land on the PagerDuty alert the trigger opened (a re-notification updates it instead of opening a second
  one). `acknowledge` and `resolve` carry only `routing_key`, `event_action` and `dedup_key`.
- **Severity:** `critical` → `critical`, `warning` → `warning`, `info` → `info` (anything else `warning`).
- `source` is the incident's `host.name`, else `service.name`, else `host.id`, else the organization; `component` is
  `service.name` when the incident has one; internal `alert.*` labels are not sent as details.
- A **test** notification triggers and resolves at once (`dedup_key` `openlog-test-<notification id>`), so testing a
  channel leaves no open PagerDuty incident. Success = 2xx (`202 Accepted`).

**Opsgenie** (Alerts API) — `POST` to `https://api.opsgenie.com/v2/alerts` (`region: eu` →
`https://api.eu.opsgenie.com/v2/alerts`), header `Authorization: GenieKey <api key>`:
```json
{"message": "FIRING: High CPU", "alias": "openlog-<incident id>", "description": "<summary + details>",
 "priority": "P1", "source": "openlog", "entity": "web-1", "tags": ["openlog", "severity:critical", "payments"],
 "responders": [{"type": "team", "name": "ops"}],
 "details": {"rule": "High CPU", "value": "0.93", "threshold": "0.9", "host.name": "web-1", "incident_url": "…"}}
```
- **Lifecycle:** create on `incident.opened`/`incident.renotify`, then
  `POST /v2/alerts/<alias>/acknowledge?identifierType=alias` and `POST /v2/alerts/<alias>/close?identifierType=alias`
  with a `{"user", "source", "note"}` body. The `alias` is `openlog-<incident id>`, so Opsgenie deduplicates
  re-notifications into the alert the create opened.
- **Priority:** `critical` → `P1`, `warning` → `P3`, `info` → `P5`, overridden by `config.opsgenie.priority`
  (`P1` … `P5`). `message` is truncated to 130 characters, `description` to 15 000.
- `tags` are `openlog`, `severity:<severity>` and the configured tags (≤ 18, Opsgenie allows 20 in total);
  `responders` are the configured teams, users, escalations or schedules (`type` + `name` or `id`).
- A **test** notification creates and closes the alert at once. Success = 2xx (`202 Accepted`).

**Telegram** (Bot API, D-158) — `POST` to `https://api.telegram.org/bot<bot token>/sendMessage`. The user guide is
[Alerts on Telegram](/guide/telegram-alerts).
```json
{"chat_id": -1001234567890, "message_thread_id": 42, "link_preview_options": {"is_disabled": true},
 "text": "🔴 [openlog] FIRING: High CPU\nsystem.cpu.utilization avg over 1m is 0.93 (> 0.9) on web-1\n\nOrganization: Default\nSeverity: critical\n…"}
```
- **Config:** `config.telegram.chat_id` (string, required: a numeric id, negative for groups and channels, or `@channel`) and
  `message_thread_id` (optional topic of a group) and `buttons` (off by default). The secret is `bot_token`.
- **Send-only without buttons:** `sendMessage` is the only method called. `getUpdates` is not used, so nothing written to
  the bot reaches openlog. A **test** sends one message.
- **Buttons** (`buttons: true`, D-174) stand under security findings: *Acknowledge* and *Open*, and *Acknowledge all* for an attack (what it had when the message was sent, not what joined later) or a message of several. openlog then reads the bot with `getUpdates` (long polling, messages and pressed buttons only):
  - **Who.** A person of the organization who linked their Telegram account: a code from Security → Settings, good for 10 minutes and one use, sent to the bot as `/link <code>`, in private or in the channel's chat. Only its hash is stored. The link does
    nothing once the person may not change findings any more; that is checked at every press.
  - **Where.** Only in the chat of the channel. Everything else is ignored without an answer and counted (`ignored` of `GET /security/telegram`, `openlog_telegram_updates_total{result}`).
  - **What.** Acknowledging findings, the commands `/status` (open findings by severity, silent hosts) and `/findings` (the 10 worst open ones), `/help`, and where the organization switched them on, a button that asks for a [review with AI](security-review.md) and questions to Claude (`/ask`, `/sor`; [security-review.md](security-review.md) §10). Nothing else, and nothing on any host. Every change is in the audit log with the openlog user and the note "from Telegram".
  - **One reader per bot.** Telegram gives the updates of a bot to one program. Of all `openlog-alert` pods one holds the lease (`telegram_bots`, 90 s). When another program reads the same bot, or it has a webhook, Telegram answers `409`, and Security → Settings
    says so.
  - **Nothing from before.** When nobody has read the bot for 10 minutes, what waits there is thrown away unread, and commands older than 2 minutes are not answered. Switching buttons off ends the reading within seconds.
  - The data behind a button is `v1:<action>:<id>`. It is no secret: what counts is who presses. A link Telegram refuses, such as one to an internal name, is left out of the buttons and stays in the text.
- **Lifecycle:** every event is a new message: `FIRING`, `ACKNOWLEDGED`, `STILL FIRING`, `RESOLVED`.
- **Plain text:** there is no `parse_mode`, and line breaks, control characters and text-direction overrides inside a value become
  spaces, so text from a monitored host is neither formatting nor a line of its own. Link previews are off.
- **Limit:** 4096 UTF-16 code units, as Telegram counts them. A longer text is cut, ends with
  `… [truncated: longer than Telegram's 4096-character limit]`, and keeps the incident link after it.
- **Errors:** `429` is retried after `parameters.retry_after` of the answer (else the `Retry-After` header; at most 24 h). `5xx`,
  network errors and a `200` without `"ok": true` are retried. Other statuses are permanent; the error carries Telegram's
  description and what to do.
- **Token:** it is part of the URL, so transport errors are stored without the URL and with any copy of the token removed.
  It must match `<digits>:<20–100 of A–Z a–z 0–9 _ ->`, so it cannot change the request path.
- **Mixed versions:** a dispatcher older than `0108_alert_telegram` fails the rows of a telegram channel. Create the first one
  after every `openlog-alert` pod is upgraded.

**E-mail** — `multipart/alternative` (plain text + HTML), `Subject: [openlog] FIRING critical: High CPU (web-1)` /
`RESOLVED …`, `Message-ID: <sha256(idempotency_key)[:32]@openlog>`, resolve and renotify mails carry `In-Reply-To` and
`References` of the opening mail (threading). Channel config: `to` (1–50 addresses) and optional SMTP override
(`smtp.host`, `port`, `username`, `from`, `tls`), password as a secret; without an override the global
`OPENLOG_SMTP_*` server is used. `tls`: `starttls` (default, required), `tls` (implicit TLS, port 465), `none`
(plaintext, authentication refused). Only `PLAIN` auth over TLS.

### 5.4 Channel secrets
Secret fields: `url` (slack, teams, webhook), `hmac_secret` (webhook), `smtp_password` (email),
`routing_key` (pagerduty, the Events API v2 integration key), `api_key` (opsgenie), `bot_token`
(telegram). They are encrypted with AES-256-GCM before they reach PostgreSQL:
- key: `OPENLOG_SECRETS_KEY` = base64 of 32 random bytes (`openssl rand -base64 32`); previous keys for reading in
  `OPENLOG_SECRETS_KEY_PREVIOUS` (comma-separated).
- stored value: `ol1:<key id>:<base64(12-byte nonce ‖ ciphertext ‖ tag)>`, key id = first 8 hex chars of
  `sha256(key)`, additional authenticated data = `org_id + "/" + channel_id` (a ciphertext copied to another row does not
  decrypt).
- The API never returns secrets after creation: responses carry `secret_hints` (`https://hooks.slack.com/…/•••f3a9`,
  `•••••• (set)`). `PUT` keeps omitted secret fields. A webhook created without `hmac_secret` gets a generated one,
  returned once as `generated_secrets.hmac_secret`.
- Without `OPENLOG_SECRETS_KEY` the API answers channel writes and test sends with `409 failed_precondition`; the
  dispatcher fails rows of channels it cannot decrypt (`cannot decrypt channel secrets`) after retries.

**Rotation:** (1) deploy with the new key in `OPENLOG_SECRETS_KEY` and the old one in `OPENLOG_SECRETS_KEY_PREVIOUS`
(API and alert pods); (2) run `openlog-alert rotate-secrets` once (re-encrypts every channel with the current key,
idempotent, prints counts); (3) remove the old key. `openlog-alert rotate-secrets -check` reports rows still using other
keys.

### 5.5 Egress
Webhook, Slack and Teams URLs must be `https://` (webhooks may use `http://`). PagerDuty and Opsgenie channels have
no URL: they always reach the provider's public `https://` endpoint of their `region` (`us`/`eu`). Telegram channels
always reach `https://api.telegram.org`; the address is deliberately not a setting. With
`OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS=true` (recommended for SaaS) connections to loopback, private, link-local and
unspecified addresses are refused at dial time (DNS rebinding safe), also for SMTP overrides.

### 5.6 Routing rules

`alert_routing_rules` (`0088_alert_routing`, D-127) is an **ordered list per organization** that decides which
channels an incident reaches when it opens. Without routing rules nothing changes: the incident is delivered to the
enabled channels of its rule (`channel_ids`, §2.1).

```json
{"name": "critical payments to on-call", "position": 0, "enabled": true, "is_default": false,
 "channel_ids": ["…pagerduty…"],
 "match": {"severities": ["critical"], "services": ["checkout"], "rule_types": ["apm", "metric_threshold"],
           "labels": [{"label": "env", "op": "eq", "value": "prod"}],
           "time_window": {"timezone": "Europe/Istanbul", "days": ["mon", "tue", "wed", "thu", "fri"],
                           "start_time": "09:00", "end_time": "18:00"}}}
```

| Field | Notes |
|---|---|
| `name` | 1–200 characters |
| `position` | evaluation order, 0 first (0–100); ties keep the stored order. `POST /alerts/routing-rules/reorder` sets the whole order at once |
| `enabled` | default `true`; a disabled route is skipped |
| `is_default` | the **default route**: it matches every incident and is evaluated after all other routes. At most one per organization (`409 failed_precondition`), and its `match` must be empty |
| `channel_ids` | 1–20 channels of the organization (unknown id → `400`); disabled channels of a matching route are dropped |
| `match.severities` | `critical`, `warning`, `info`; empty = any |
| `match.services` | exact `service.name` of the incident labels; empty = any |
| `match.rule_types` | rule types of §2.1, `security_finding` and `security_digest` ([security.md](security.md) §6), `system` (problems of openlog itself), `sudden_change` (§8); empty = any |
| `match.labels` | ≤ 20 matchers `{"label", "op": "eq\|neq\|contains", "value"}` on incident labels (the operators of §5.2), AND-ed |
| `match.time_window` | local window: IANA `timezone` (default `UTC`), `days` (empty = every day), `start_time`/`end_time` `HH:MM`; `end_time` ≤ `start_time` means the next day |

**Matching** happens once, when the incident opens (at its window end, §3.1), with the incident's severity, rule
type, `service.name` label and all its labels (rule labels included, §6). The parts of a `match` are AND-ed; an
empty part matches everything.

**Order:** the first **enabled** route whose match applies wins — not the most specific one — then the default
route. Without a match and without a default route the incident goes to the channels of its rule, so a routing
mistake never silently drops an alert. The chosen channels are stored on the incident (`channel_ids`), so
`acknowledged`, `resolved` and `renotify` follow the incident, not the routing rules (editing a route does not move
open incidents).

At most `100` routing rules per organization (`409 failed_precondition`). Evaluators cache an organization's
routing rules for 5 seconds; a failed load is logged and the rule's own channels are used for that evaluation.

## 6. Incidents

`alert_incidents` rows keep `rule_name`, `rule_type`, `severity`, `labels`, `summary`, `threshold`, `value` (at open),
`last_value`, `opened_at`, `acknowledged_at/by`, `resolved_at/by`, `resolve_reason`, `channel_ids`. Timeline
(`alert_incident_events`, ordered): `opened`, `flapping`, `acknowledged`, `note`, `renotified`, `changed` (§8.4), `resolved`,
`notification_delivered`, `notification_failed`, `notification_suppressed`, `notification_muted`. Incidents are kept when
their rule is deleted (`rule_id` becomes null). Resolved incidents older than 400 days are pruned.

Incident labels = series labels + rule `labels` + `alert.severity`, `alert.rule_name`.

**Title (D-167).** `summary` is one English sentence, written when the incident opens, and notifications carry it. For the consoles the API also takes the incident apart, so
that each can say it in the reader's language ("web-1: CPU 94% (limit 90%)"): `subject` is what it happened on, from the series' own labels, and `measure` is
`{"metric", "aggregation", "operator", "unit"}` for `metric_threshold` and `apm` rules, `null` for the others. With `unit` `percent` the values are shares of one. Both
are derived when an incident is read, so older incidents have them too. An incident of §8 has `change` instead of a `measure`: what changed, its normal range and the id of the anomaly.

The incident page shows the rule's own evaluation history (§3.6) of the series with the threshold, from an hour before the incident opened. Its links carry the time: the logs of
15 minutes before and after, and the host's inventory changes of the day before.

## 7. API roles

| Operation | viewer | member | admin, owner |
|---|:-:|:-:|:-:|
| Read rules, rule types, incidents, channels (masked), mutes, routing rules, delivery log; rule preview | ✓ | ✓ | ✓ |
| Create rules; update, enable/disable, delete **own** rules | | ✓ | ✓ |
| Acknowledge, resolve, add notes to incidents | | ✓ | ✓ |
| Create mutes; update/delete **own** mutes | | ✓ | ✓ |
| Render templates (`/alerts/templates/{id}/render`), mute schedule preview | ✓ | ✓ | ✓ |
| Call a sudden change normal (§8.6) | | ✓ | ✓ |
| Update/delete any rule or mute; settings of sudden changes; channels create/update/delete/test; routing rules create/update/delete/reorder; holiday calendars create/update/delete | | | ✓ |

The same rows hold for an API key, which carries a role of its own (D-133): a `member` key creates rules and
mutes and works on incidents, an `admin` key changes any rule or mute and manages channels. A key owns nothing,
so a rule or mute created with one can afterwards be changed only through the admin rule. Sessions send CSRF as
usual; bearer requests do not. Every write is in the audit log
(`alert.rule.{create,update,delete,enable,disable}`, `alert.channel.{create,update,delete,test}`,
`alert.mute.{create,update,delete}`, `alert.routing_rule.{create,update,delete,reorder}`,
`alert.holiday_calendar.{create,update,delete}`, `alert.incident.{acknowledge,resolve}`). Not available with
`OPENLOG_AUTH_MODE=static`.

## 8. Sudden changes (D-204)

openlog finds sudden changes by itself. Nobody writes a rule: every service, web site, host and program that writes logs is compared with its own past, every
five minutes. This is the same idea as the `anomaly` rule type (§2.12), and the two share their statistics (`internal/baseline`); a rule is for one value that
somebody cares about, with limits of their own. Code: `internal/anomaly`. Guide: [Sudden changes](../guide/sudden-changes.md).

### 8.1 What is watched

| Area | Values | Direction | From |
|---|---|---|---|
| `service` | `response_time` (95th percentile, ms), `requests` (a minute), `error_rate` (percent) | up; `requests` also down | `apm_transactions_1m` |
| `web` | `visitors` (people with a page view in five minutes), `page_views` (a minute), `page_load` (75th percentile, ms), `browser_errors` (a minute) | up; `visitors` and `page_views` also down | `rum_page_views_1m`, `analytics_events`, `apm_errors_1m` |
| `host` | `cpu` (not idle), `memory` (used), `disk` (fullest file system), all in percent; `network_in`, `network_out` (busiest interface, bytes a second) | up | `metrics_1m` |
| `log` | `log_lines`, `log_errors` (severity ERROR and above), a minute | up; `log_lines` also down, when nearly nothing is left | `logs` |

A service is its name, namespace and environment; a program is the `service.name` of a line, else its journal identifier, command, log file or container. `visitors` needs
analytics on the browser key ([analytics.md](analytics.md) §1.1). At most 300 programs, those with the most lines, and 5000 values an organization; what is left out is counted in `coverage.skipped`.

### 8.2 When something is reported

A value is reported when all of this holds:

1. **It is outside the normal range.** The range is the median ± 3 robust σ (1.4826 × MAD) of the values around the same time: of the same weekday in the last four weeks when at least three are known
   (`season_weekly`), else of the last days of the same kind, working day or weekend (`season_daily`, three are needed), else of everything known and the last three hours, with a wider range
   (`season_recent`). σ is never below what chance alone does: a Poisson count for events (weighted when requests are sampled), a binomial share for error rates, and the error of a percentile of so many requests.
2. **It is worth a word.** Floors apply to the change itself, whatever the statistics say, for example: response time × 1.7 and 50 ms more; requests × 2 or ÷ 2 and 10 a minute; error rate + 5 points and 10 failed requests in
   five minutes (+ 2 points from 1000 requests); CPU + 25 points; log lines × 4. `response_time` needs 30 requests in the five minutes, `page_load` 20 page loads. The list is `Signals` in `internal/anomaly/signals.go`.
3. **It was sudden.** Most of the way was made since the hour before. What drifts over hours is not reported. Neither is a holiday that nobody entered, on which the morning traffic does not fall but never comes. The exception is nothing at all
   for an hour in which 500 events were expected.
4. **It lasts.** Two times five minutes when it is far outside (half as far again as the edge), else three. CPU, memory and disk always need three, network traffic six.

Nothing is reported while less than a day is known of a subject (`coverage.learning`, `learning_until`). Nor what happened at this time on two of the last comparable days: that is how a nightly backup, and a new level, become normal. What was reported twice
in two weeks is reported a third time only when it is 1.3 times worse or critical, and the same change within two hours after its end is the same story.

It is over after a quarter of an hour well inside the range (70% of the way to the edge), and not before 20 minutes. Each time it leaves the range again in between, that time doubles, up to two hours. `end_reason`: `recovered`, `new_level` (it stayed, and the last days make it the normal one),
`expected`, `no_data` (nothing for six hours), `off`.

**Missing data is not zero.** A count without rows is a zero only when something else of the organization arrived in the same five minutes; otherwise nobody knows, and nothing may begin for two more rounds, because buffered data is still coming in. The same holds after a start of openlog.
When nothing arrives from a service or program and none of its hosts reports either, the silent host is what is wrong, and §2.4 says that.

**Maintenance, clocks, holidays.** While a mute (§5.2) without rule ids matches the labels (§8.5), nothing begins; if it still goes on afterwards it is reported then. In the two weeks after clocks change in Europe, North America, Australia or Chile, the hour before and after count as well,
because nobody tells openlog where the users are. On a day of a holiday calendar (§5.2) fewer requests, visitors or page views are not reported, all ranges are half as wide again, and that day is not part of the past of ordinary days. The days are those of the time zones of the
mutes that use a calendar; without one, half a day on either side counts too.

**Sensitivity** `low`, `normal`, `high`: 4, 3 and 2.5 σ, and floors × 1.5, 1 and 0.7.

### 8.3 Where it runs, and what it costs

In the process that evaluates alerts. `anomaly_state` has one row an organization with a lease (15 minutes), so each is looked at by one process, five minutes after five minutes plus 90 seconds for data to arrive, spread over two minutes. Two organizations are looked at side by side,
each for at most two minutes.

The five-minute values are kept in ClickHouse in `anomaly_points` for 35 days ([schema](https://github.com/onuragtas/openlog/blob/master/schema/clickhouse/0180_anomaly_points.sql)): comparing with 28 days every hour would read a whole month of `metrics_1m`, where a month of a series lies together. One insert
every five minutes. In memory there are the last five hours of each value and the hours around now of ten earlier days, 5 KB a value.

On the first start, or after more than two days without it, the last four weeks are read once from the rollups, a day at a time, the newest first, with two seconds between them. That takes a minute or two and then it compares; `coverage.state` is `starting` until then.

| Measured (one node, 29 days of data) | 10 services, 6 hosts | 300 services, 200 hosts |
|---|---:|---:|
| History, once | 46 M rows, 3 s | 1.7 G rows, 75 s |
| Every five minutes | 4 queries, 0.35 M rows, 50 ms | 4 queries, 11 M rows, 150 ms |
| First of an hour, more | 1 query, 0.4 M rows | 1 query, 12 M rows, 0.3 s |
| Largest query, memory | 36 MB (history), 12 MB after | 503 MB (history), 106 MB after |

With web sites there are two queries more, and when something begins three to six. An organization that sends nothing is looked at every 15 minutes.

**It says when it cannot keep up:** `coverage.state` is `behind` when the last look is older than 20 minutes or failed, and both consoles show it. Metrics: `openlog_anomaly_lag_seconds` (above 300 it is too slow), `openlog_anomaly_turns_total{result}`, `openlog_anomaly_turn_duration_seconds`, `openlog_anomaly_watched_values`, `openlog_anomalies_total{area}`.
A look that fails is tried again after 1, 2, 4 and up to 60 minutes; a day of the history that fails three times is left out.

### 8.4 One story, one incident

Changes that began within 30 minutes of each other belong together when they are about the same service (as a service, as a web site or as a program of that name), about a service or program and a host it runs on, or about two services of which one calls the other
in the last two hours. They get one incident and one message. What began first comes first, and at the same moment the host before the service before the site before the log. What begins later and belongs to it joins the incident: a timeline entry `changed` and no message. Five or more unrelated
stories within a quarter of an hour are one incident too.

A deployment ([apm.md](apm.md) §12) of the service, of a service on the host or of one that the site calls, up to 45 minutes before, is named.

### 8.5 Incidents, routing, messages

The incident has no rule: `rule_type` `sudden_change`, `rule_id` null, and `change` with what the consoles say. Everything else is that of any incident: timeline, acknowledging, mutes, the outbox. Severity is `warning`; it is `critical` when at least 80% of the requests (from 60 a minute), visitors (30) or page views (30) are gone, or 20% of
at least 60 requests a minute fail. An incident that becomes critical is sent once more (`renotify`).

Labels: `anomaly.area`, `anomaly.signal`, `anomaly.direction`, and `service.name`, `service.namespace`, `environment`, `host.id`, `host.name` or `log.program`. Routing rules (§5.6) match on them and on the rule type. Without a matching route it goes to **every enabled channel**, PagerDuty and Opsgenie only when it is critical.

`notify` of the settings: `all` (default), `big` (critical, or three times or a third of the usual value), `none` (only listed). The texts are in the language of the channel, else of the organization; webhooks and on-call services get English unless the channel says otherwise, and `change` with the numbers. The first message in an organization
explains what this is and where to turn it down.

### 8.6 "This is normal"

`POST /anomalies/{id}/expected`, in both consoles, and two buttons under the message in Telegram channels that have buttons (§5.3), for linked people:

- `once` ends it. The same value and direction is not reported for a week unless it goes 1.3 times further.
- `signal` and `subject` also put the value, or the whole subject, into `muted` of the settings, where it can be taken out again.

Its incident closes with `expected` when nothing else in it goes on.

### 8.7 API and roles

`GET /anomalies`, `GET /anomalies/{id}` (the curve with the range of every point, computed when it is read), `GET /anomalies/settings`: every role. `POST …/expected`: member and above. `PUT /anomalies/settings`: admin and owner. Audit log: `anomaly.expected`, `anomaly.settings.update`.
Anomalies are kept for 400 days after their end, like incidents.

### 8.8 What it does not notice

- What gets worse slowly, over hours or days, and a drop of less than half.
- A drop in CPU, memory, disk or network traffic, and fewer errors.
- A service or site with little traffic that stops: below 10 requests a minute, 15 visitors in five minutes or 8 page views a minute nothing is said about less.
- That everything stops, when nothing else reports: with one site and no host there is no witness. Use a synthetic check or a `no_data` rule.
- One slow endpoint among many, one full file system that is not the fullest, one of several instances.
- What happens every day at the same time, from the third day on.
- Anything in the first day of a subject, and for about 15 minutes after openlog started.

Rules stay the tool for limits that must hold.

### 8.9 Measured on made-up curves

`go test ./internal/anomaly -run Backtest -v` makes curves with daily and weekly seasons, noise, small counts, bursts, drift, restarts, gaps of openlog itself, a holiday and a change of clocks, and walks over eight weeks of them. 40 runs each (`OPENLOG_BACKTEST_SEEDS=40`).

**False alarms** a value and week, by sensitivity from the fourth week on. 14 of 28 curves had none at any sensitivity: `requests` (busy shop), `requests` (small service), `requests` (tiny service), `requests` (busy shop, holiday nobody entered), `requests` (restarts at deployments), `response_time` (busy shop), `error_rate` (busy shop), `error_rate` (small service), `page_views` (web site), `browser_errors` (web site, errors in bursts), `cpu` (job every hour), `memory` (slowly filling), `disk` (slowly filling, log rotation), `log_lines` (chatty program). The others:

| Value | Curve | week 1 | weeks 2-3 | later: low | normal | high |
|---|---|---:|---:|---:|---:|---:|
| `requests` | office tool, empty at weekends | 0.00 | 0.00 | 0.00 | 0.00 | 0.01 |
| `requests` | busy shop, clocks change | 0.00 | 0.00 | 0.00 | 0.00 | 0.01 |
| `requests` | growing by half in 4 weeks | 0.00 | 0.00 | 0.00 | 0.00 | 0.17 |
| `requests` | jobs at random times | 2.10 | 1.07 | 0.80 | 0.80 | 0.80 |
| `requests` | restless shop with crawlers | 1.70 | 0.94 | 1.03 | 1.09 | 1.45 |
| `response_time` | restless service | 0.40 | 0.61 | 0.24 | 0.65 | 0.85 |
| `response_time` | small service | 0.00 | 0.00 | 0.00 | 0.00 | 0.02 |
| `visitors` | web site | 0.00 | 0.00 | 0.00 | 0.00 | 0.04 |
| `page_load` | web site | 0.00 | 0.00 | 0.00 | 0.00 | 0.03 |
| `cpu` | web server | 0.00 | 0.03 | 0.00 | 0.01 | 0.04 |
| `cpu` | backup at 02:00, job on Sundays | 1.00 | 0.50 | 0.00 | 0.00 | 0.00 |
| `cpu` | short spikes | 0.00 | 0.00 | 0.03 | 0.03 | 0.03 |
| `network_in` | transfers now and then | 0.33 | 0.45 | 0.45 | 0.45 | 0.45 |
| `log_errors` | errors in bursts | 0.00 | 0.00 | 0.00 | 0.00 | 0.05 |

Mean over all 28 curves from the fourth week on: 0.09 (low), 0.11 (normal), 0.14 (high) a value and week. The curves at the top of the list really do change suddenly: jobs at random times and crawlers that double the traffic.

**Delay** from the moment something changes to the report, with the 90 seconds for data but without the up to two minutes by which organizations are spread, between 09:00 and 21:00 of the curve:

| Change | Value | Curve | seen | median | 95% |
|---|---|---|---:|---:|---:|
| no requests at all | `requests` | busy shop | 100% | 12 min | 14 min |
| no requests at all | `requests` | small service | 66% | 17 min | 95 min |
| 70% fewer requests | `requests` | busy shop | 95% | 16 min | 19 min |
| 40% fewer requests | `requests` | busy shop | 5% | 20 min | 46 min |
| 3 times the requests | `requests` | busy shop | 100% | 12 min | 17 min |
| 3 times the requests | `requests` | small service | 92% | 13 min | 25 min |
| no visitors at all | `visitors` | web site | 100% | 12 min | 18 min |
| response time doubled | `response_time` | busy shop | 98% | 15 min | 19 min |
| response time 4 times | `response_time` | small service | 81% | 13 min | 30 min |
| 10% of requests fail | `error_rate` | busy shop | 100% | 11 min | 14 min |
| 30% of requests fail | `error_rate` | small service | 86% | 12 min | 15 min |
| page load 3 times | `page_load` | web site | 100% | 12 min | 16 min |
| CPU at 95% | `cpu` | web server | 100% | 16 min | 19 min |
| memory +40 | `memory` | slowly filling | 67% | 17 min | 29 min |
| 10 times the log lines | `log_lines` | chatty program | 100% | 12 min | 14 min |
| 50 errors a minute in the log | `log_errors` | errors in bursts | 100% | 11 min | 14 min |

Made-up noise is kinder than the real one. These numbers say how the floors were chosen, not what an installation will see; no real traffic was replayed.

## 9. Metrics (`openlog-alert` admin `/metrics`)

| Metric | Labels |
|---|---|
| `openlog_alert_evaluations_total` | `result` = `ok`, `error`, `throttled`, `lease_lost`, `stale`, `skipped` |
| `openlog_alert_evaluation_duration_seconds` (histogram) | `type` |
| `openlog_alert_evaluation_lag_seconds` (histogram) | — (start time − `next_eval_at`) |
| `openlog_alert_rules_owned` (gauge) | — |
| `openlog_alert_lease_changes_total` | `change` = `claimed`, `released`, `lost` |
| `openlog_alert_evaluators_live` (gauge) | — |
| `openlog_alert_transitions_total` | `to` = `pending`, `firing`, `ok`, `resolved` |
| `openlog_alert_notifications_total` | `channel_type`, `result` = `delivered`, `retry`, `failed`, `suppressed`, `muted` |
| `openlog_alert_delivery_duration_seconds` (histogram) | `channel_type` |
| `openlog_alert_outbox_pending` (gauge) | — |
| `openlog_alert_evaluation_rows_total` | `result` = `written`, `dropped` (§3.6) |
| `openlog_alert_evaluation_write_errors_total` | — (failed inserts, retried) |
| `openlog_anomaly_…`, `openlog_anomalies_total` | §8.3 |

## 10. Not in M2
Mute schedules beyond the §5.2 subset (yearly rules, `INTERVAL` > 1, RRULE `COUNT`/`UNTIL`, `RDATE`); evaluation
history for previews. PagerDuty and Opsgenie channels and routing rules arrived in M3 (§5.3, §5.6, D-127), the Telegram channel with D-158.
