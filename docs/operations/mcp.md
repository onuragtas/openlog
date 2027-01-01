# MCP server (`openlog-mcp`)

`openlog-mcp` lets AI tools — Claude Code, Cursor, and anything else that speaks the
[Model Context Protocol](https://modelcontextprotocol.io) — query an openlog installation: run OQL,
look at APM services, read log records, check alert incidents and SLO error budgets, and review security
findings. Every tool is **read-only** (D-126).

The server is a front end of the query API, not of the databases. Each tool call is one or two
requests to `/api/v1` carrying **your API key**, so everything the API enforces applies unchanged:
the key authenticates with its own role, the tenant of every ClickHouse query comes
from that key alone, and the queries run as the read-only ClickHouse user with the organization's
limits ([api.md](../contracts/api.md#authentication), [config.md](../contracts/config.md)). The
process itself needs no ClickHouse, PostgreSQL or Kafka access, and it stores nothing.

## 1. An API key

Create one in the web UI under **Settings → API keys**, or with `openlog-admin bootstrap`
(`OPENLOG_BOOTSTRAP_API_KEY`). The key looks like `ola_…` and is shown only once.

An API key belongs to one organization and carries a role — `viewer` (the default), `member` or
`admin` ([api.md "Roles"](../contracts/api.md#roles), D-133). Every tool here only ever calls read
endpoints, so a `viewer` key is enough for everything but the security tools: `list_findings`, `get_finding`,
`finding_timeline`, `host_changes`, `list_vulnerabilities`, `list_attacks`, `get_attack`, `list_allowed` and `program_origin` need `security.read`. For those create a key with the role
`security_reader`: it reads what a viewer reads and the findings, and cannot change anything. Do not use an `admin` key here; a tool on your machine that is talked into
something by the text of a finding could read the key from its configuration and call the API with it. Give the key an expiry. Ingest license keys
(`olk_…`) are **not** API keys and do not work here.

## 2. Transports

| Transport | For | Key |
|---|---|---|
| `stdio` (default) | a local CLI or editor that starts the binary itself | `OPENLOG_MCP_API_KEY` |
| `http` (streamable HTTP at `/mcp`) | a shared or remote server | each request's `Authorization: Bearer ola_…`, else `OPENLOG_MCP_API_KEY` where it may be shared |

In `http` the caller's own key is used for that session, so one deployment serves several
organizations without mixing them; a request with no usable key is refused with `401` before a session starts.

`OPENLOG_MCP_API_KEY` answers callers without a key only when the server listens on a loopback address
(`OPENLOG_MCP_HTTP_ADDR=127.0.0.1:8092`) or when you set `OPENLOG_MCP_SHARED_KEY=true`. On any other address everybody who
reaches the port would read with it. **If you upgrade** a server that listens on `:8092` and relies on its own key, callers without one get `401` and
the log says so at start: let them send a key of their own, or set `OPENLOG_MCP_SHARED_KEY=true` when the network in front of it is enough protection.

 Put TLS in front of it as for the API (the binary serves plain HTTP).

Variables: [config.md → `openlog-mcp`](../contracts/config.md#openlog-mcp).

```sh
# local, against a stack on this machine
OPENLOG_MCP_API_KEY=ola_… openlog-mcp

# remote, listening on :8092, keys per request
OPENLOG_MCP_TRANSPORT=http OPENLOG_MCP_API_URL=https://openlog.example.com openlog-mcp
```

With `-transport http` the admin server of every openlog binary is served too
(`OPENLOG_ADMIN_ADDR`, `:9464`): `/healthz`, `/readyz` (checks that the openlog API answers and that
the MCP port listens) and `/metrics` with `openlog_mcp_tool_calls_total{tool,result}` and
`openlog_mcp_tool_duration_seconds{tool}`. The `stdio` transport starts no listener, and logs go to
stderr in both (stdout carries the protocol).

## 3. Tools

All read-only, all scoped to the key's organization.

| Tool | Arguments | Answers |
|---|---|---|
| `run_oql` | `query`, `from`/`to`, `variables` | an OQL aggregate: single row, facets, timeseries or histogram ([oql.md](../contracts/oql.md)) |
| `oql_schema` | `event_type` | event types, attributes, functions, keywords; with `event_type` also the live attribute keys of the last hour |
| `list_services` | `from`/`to`, `namespace`, `environment`, `q` | APM services with their RED metrics (requests, throughput, errors, error rate, latency percentiles, Apdex) |
| `service_summary` | `service`, `from`/`to`, `namespace`, `environment`, `transaction`, `limit` | one service's RED totals and series plus its transactions by time consumed |
| `list_incidents` | `state`, `rule_id`, `severity`, `limit`, `cursor` | alert incidents, newest first, with counts by state |
| `get_incident` | `id` | one incident with its timeline and notification deliveries |
| `search_logs` | `from`/`to`, `q`, `filters`, `order`, `limit`, `columns`, `cursor` | individual log records ([api.md “Fields”](../contracts/api.md#fields) filter conditions) |
| `list_slos` | `status` | SLOs with their error budget over the rolling window |
| `slo_status` | `id`, `step` | one SLO's budget, multi-window burn rates and burndown series ([slo.md](../contracts/slo.md)) |
| `list_findings` | `status`, `severity`, `subject_id`, `rule_id`, `q`, `overdue`, `limit`, `offset` | security findings, most severe first; open and acknowledged by default ([security.md](../contracts/security.md)) |
| `get_finding` | `id` | one finding with evidence and history; written to the audit log |
| `finding_timeline` | `id`, `at`, `before`, `after`, `source`, `limit` | what else is known around it; written to the audit log ([security.md](../contracts/security.md) §9) |
| `host_changes` | `host_id`, `from`/`to`, `category`, `kind`, `q`, `relevance`, `limit`, `offset` | what changed on a host between inventory snapshots |
| `list_vulnerabilities` | `host_id` or `severity`, `service`, `limit`, `offset` | vulnerable packages, what to fix first at the top; with `service` (`*` for all) the libraries inside applications |
| `list_attacks` | `status`, `host_id`, `limit`, `offset` | findings that belong together, joined into attacks; open and acknowledged by default |
| `get_attack` | `id` | one attack with its findings in order of time; written to the audit log |
| `list_allowed` | `what` (`logins`, `connections`, `exceptions`), `limit`, `offset` | what people said is normal or accepted |
| `program_origin` | `host_id`, `verdict`, `q`, `limit`, `offset` | what runs and whether the CI built it ([program-origin.md](../contracts/program-origin.md)) |

Ranges default to the last hour. `OPENLOG_MCP_MAX_ROWS` (100) caps every `limit`, so a model cannot
pull an unbounded result into its context. The organization's query limits still apply: a query that
is too expensive comes back as `resource_exhausted`, a slow one as `timeout` — narrow the range or add
filters.

**Text from hosts and logs is untrusted.** Somebody who breaks into a host, or only sends it a request, chooses part of what a log line, a
path or a user name says, and can address the model with it. The five security tools therefore answer
`{"notice": "…", "untrusted_data": {…}}`, and the server tells the model on connect to treat all such text as data. That lowers the risk and does
not remove it. What limits the damage is that no tool can change anything: an AI tool can neither acknowledge nor resolve a finding. Look twice when you
also give the same session tools that can write or reach the internet.

`list_slos` and `slo_status` need an openlog running with PostgreSQL authentication
(`OPENLOG_AUTH_MODE=postgres`); with `static` they answer `404`, as the endpoints do.

## 4. Claude Code

Per project, in `.mcp.json` of the repository (or `claude mcp add`):

```json
{
  "mcpServers": {
    "openlog": {
      "command": "openlog-mcp",
      "env": {
        "OPENLOG_MCP_API_URL": "https://openlog.example.com",
        "OPENLOG_MCP_API_KEY": "ola_…"
      }
    }
  }
}
```

A remote server instead:

```json
{
  "mcpServers": {
    "openlog": {
      "type": "http",
      "url": "https://openlog-mcp.example.com/mcp",
      "headers": { "Authorization": "Bearer ola_…" }
    }
  }
}
```

`/mcp` in Claude Code lists the server and its tools once it connects.

## 5. Cursor

`.cursor/mcp.json` in the project (or `~/.cursor/mcp.json` for every project):

```json
{
  "mcpServers": {
    "openlog": {
      "command": "openlog-mcp",
      "env": {
        "OPENLOG_MCP_API_URL": "https://openlog.example.com",
        "OPENLOG_MCP_API_KEY": "ola_…"
      }
    }
  }
}
```

```json
{
  "mcpServers": {
    "openlog": {
      "url": "https://openlog-mcp.example.com/mcp",
      "headers": { "Authorization": "Bearer ola_…" }
    }
  }
}
```

Settings → MCP shows the server and lets you enable single tools.

## 6. Users in several organizations

An API key belongs to one organization, so nothing has to be selected. A key of a user who is a member
of several organizations can be pinned with `OPENLOG_MCP_ORG_ID` (stdio) or the header
`X-Openlog-Org-Id` (http); it must name the key's organization, otherwise the API answers `403`.

## 7. Troubleshooting

| Symptom | Cause |
|---|---|
| `openlog rejected the API key` | wrong, revoked or expired key, or an ingest license key (`olk_…`) |
| `401` that names `OPENLOG_MCP_SHARED_KEY` | the caller sent no key, and the server's own is not shared on this address (§2) |
| `openlog refused the request` | the key's role does not allow the endpoint, or the organization does not have the feature (SLOs need postgres auth mode) |
| `cannot reach the openlog API at …` | `OPENLOG_MCP_API_URL` wrong or unreachable; it is the **base** URL, without `/api/v1` |
| `resource_exhausted` / `timeout` | the query hit the organization's ClickHouse limits — shorter range, more filters |
| the client shows no tools | check stderr of the process; with `http`, `curl -sS -H 'Authorization: Bearer ola_…' https://…/mcp` must not answer `401` |
