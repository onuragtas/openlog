# Contract: Host identity (v1)

A license key says which organization a request belongs to. It says nothing about the machine: `host.id` is what the
sender claims, and anybody holding the key can claim any host. This contract gives every infra agent a key of its own and
binds it to `(organization, host.id)`, so that ingest can tell the two apart (D-160). How to turn it on is in
[the guide](../operations/host-identity.md).

Shared implementation of the wire format, used by the agent and by ingest: Go package
`github.com/onuragtas/openlog/libs/release/hostidentity` (Apache-2.0). Backend: `internal/hostidentity`.

## 1. The key

- Ed25519, created on the agent's first start in `<state_dir>/identity/<16 hex>.key` (directory `0700`, file `0600`). It is
  written to a temporary file, synced and linked into place, so a complete file appears at once or not at all, and of two
  processes starting together one wins. Updates keep `state_dir`, and with it the key.
- The file name is derived from the host id. A clone that was given its own machine id finds no key under it and creates one
  instead of carrying the image's key into its new identity.
- The private key never leaves the machine and is never logged. The agent logs and prints the **fingerprint**: SHA-256 of the
  public key, 64 hex digits. `openlog-infra-agent -identity` prints it.
- When the key cannot be stored, or `host.id` does not survive a restart, the agent sends unsigned requests and says so in its
  log. A key that is lost at the next start would lock the host out.
- A damaged file is renamed to `*.corrupt` and replaced; the new key then needs an approval (§4).
- `host.identity: off` in the agent's configuration turns signing off.
- A component that runs next to the infra agent and has to sign as the same host reads this file (`hostidentity.Load`). A host has
  one key.

## 2. The signature

One header on `POST /v1/metrics`, `/v1/logs`, `/v1/traces`, `/v1/openlog/agent/sync` and `/v1/openlog/agent/checks` ([custom-checks.md](custom-checks.md) §4):

```
Openlog-Host-Identity: v1.<host id>.<public key>.<unix ms>.<nonce>.<signature>
```

Host id, public key (32 bytes), nonce (16 random bytes) and signature (64 bytes) are unpadded base64url. The signature covers
these lines, joined by `\n` without one at the end:

```
openlog-host-identity-v1
<method>
<path>
<sha256 of the license key, hex>
<host id, base64url>
<public key, base64url>
<unix ms>
<nonce, base64url>
<sha256 of the body, hex>
```

- **The digest is of the uncompressed body.** Gateways and proxies may remove or redo `Content-Encoding`; the decoded bytes are what
  both ends agree on and what ingest acts on. Ingest already limits the decompressed size, for signed and unsigned requests alike.
- **The path is the route below the configured endpoint** (`/v1/logs`), so a proxy may serve ingest under a prefix.
- **The license key**, hashed without surrounding blanks, ties a request to one organization: it cannot be handed to another one.
- **Signed when sent**, once per attempt. The disk buffer holds payloads without signatures, so a batch from a two-day outage carries
  the time it is sent at.
- mTLS was not chosen because a proxy usually ends the TLS connection. A proxy that changes the decoded body breaks the
  signature (`bad_signature`).
- gRPC requests are never verified: a gRPC handler does not see the bytes that were sent. The infra agent uses OTLP/HTTP only.
  Profiles are not signed either.

## 3. What ingest checks

In this order, for a request that carries the header, in the modes `observe` and `enforce`:

| Check | Reason when it fails |
|---|---|
| Exactly one header that can be read | `malformed` |
| The time is within 5 minutes of ingest's clock, either way | `clock_skew` |
| The signature matches the request | `bad_signature` |
| The host id is bound to this key; an unbound host id is bound to it now (§4) | `key_mismatch`, `host_limit` (100 000 hosts per organization) |
| The key is not revoked | `revoked` |
| The nonce is new | `replay` |
| Every `host.id` in the payload, or the sync's `host_id`, is the signed one | `payload_mismatch` |

No request binds a host, causes a reload or uses up a nonce before its signature was verified.

**Replays.** Each ingest replica remembers the nonces it accepted for as long as their time is acceptable, and refuses a second one.
The replicas do not share that memory. **With N replicas a captured request can therefore be accepted once by each of the
others, and once more by a replica that restarted, until 5 minutes after the time it was signed at** (the clock tolerance; up to 10
minutes for a host whose clock is ahead). After that no replica accepts it. Such a replay can only repeat data the host
really sent. A shared store was rejected: it would add a database write to every request, for a window in which an attacker can
duplicate a batch and nothing else. The memory is bounded (2 million requests); when it is full the older half is dropped early
and `openlog_host_identity_replay_evictions_total` grows.

**Cost.** Ingest caches the organization's mode and all its bindings for 30 seconds, one query per organization and replica, so invented
host ids cause no queries. A key that does not match the cached binding causes a reload, at most every 5 seconds, so an approval
works before the cache expires. Verified hosts, other keys and failed checks are written in batches every 10 seconds.

**PostgreSQL down.** The cached state keeps being served, enforcement included, for `OPENLOG_AUTH_CACHE_MAX_STALE` (15 minutes) after
its last successful load. After that, or without a cached state, signed requests and unsigned host data get `503` with `Retry-After`,
in every mode, as an unknown license key does; agents keep their data. A host that is not bound yet gets `503` in `enforce` and is
accepted unverified in `observe`. Requests without a signature and without host data need no state and are not affected.

## 4. Binding, and what happens to it

The first valid signature for an unbound host id binds the key (trust on first use). From then on another key for that host id is not
accepted: it is recorded, up to 20 undecided ones per host, and waits for an administrator.

| Situation | Outcome |
|---|---|
| Two first requests with different keys at the same time, on any replicas | The primary key of `host_identities` decides. One key is bound, the other waits |
| Reinstalled host, same machine id, `state_dir` gone | New key, waits. The agent keeps its data in the disk buffer and delivers it after the approval |
| Reinstalled host with a new machine id | A new host with a new key. The old one stays bound until it is forgotten |
| Restored backup of the same machine that contains `state_dir` | Same key, nothing to do |
| Restored backup from before the first start | New key, waits |
| Clone with its own machine id | New host id, new key: a new host |
| Clone with the same machine id, image made before the agent's first start | Two keys for one host id: the second waits, which is how the duplicate shows |
| Clone with the same machine id **and** `state_dir` | **Not detectable**: both machines hold the same key and are verified as the same host. Remove `/etc/machine-id` and `state_dir` from images |
| A node agent and a host agent on one machine | Same host id, two state directories: the second one waits. Run one of them, or turn `host.identity` off in one |
| An agent older than this contract, or a rollback to one, on a bound host | Unsigned host data: counted in `observe`, refused in `enforce`. Forget the host, or go back to `observe` |

Decisions, by a signed-in admin or owner (on a phone after a [step-up](api.md#step-up-on-a-device)), each in the audit log:

- **Approve** another key: it becomes the host's key, the previous one is kept as `replaced` and refused.
- **Reject** another key: it stops asking for attention. It was not accepted before either.
- **Revoke** the bound key: refused from then on. The host id stays bound, so nobody can bind it anew without an approval.
- **Forget** the host: the binding and its records are deleted, and the next key that signs is bound. For machines that are gone and for
  going back to an older agent.

The fingerprint is part of every decision about a key, so a key that appeared after somebody looked cannot be approved by accident.

## 5. Modes, and what counts as host data

Per organization (`organizations.host_identity_mode`), changed on the Fleet page or with `PUT /api/v1/host-identity`:

| Mode | Signed request | Unsigned host data of a bound host |
|---|---|---|
| `off` | not checked, nothing is bound | accepted |
| `observe` (default, also after an upgrade) | checked, bound, counted; always accepted | accepted and counted (`unsigned`) |
| `enforce` | refused when a check fails | refused (`unsigned`) |

`host.id` alone does not make telemetry host data: language agents send it to say where an application runs. For an unsigned sender,
over HTTP or gRPC, **host data** is:

- everything of a resource with `openlog.entity.type` (it creates or updates a host record);
- metrics and logs of a resource without `service.name`;
- metrics named `system.*`, `container.*` or `k8s.*`, whoever sends them;
- log records whose event name starts with `openlog.` (inventory, database monitoring);
- an agent sync: it changes the host's fleet entry, and its answer carries the host's integration settings (passwords only as §8 says).

Everything else passes in every mode: spans, profiles, and the metrics and logs of an application that names its service, with or without
`host.id`. So does host data of a host id that is not bound, and data without `host.id`. An OpenTelemetry Collector that sends `system.*`
with the `host.id` of a machine that also runs the infra agent is refused in `enforce`; that is the case this contract exists for.

Refusals in `enforce`:

- A signed request that fails a check is refused as a whole: `403`, reason `host_identity` in the `ErrorInfo` (`error.code` for sync), and
  the header `Openlog-Host-Identity-Refused: <reason>`.
- From an unsigned request only the host data is removed; the rest is accepted and the removed items are reported as OTLP partial success.
  When nothing is left the answer is the same `403` with reason `unsigned`.
- The agent keeps refused data in its disk buffer and tries again after `Retry-After` (60 seconds; after `replay` right away, with a new
  signature), except for `payload_mismatch`, which can never succeed. When the buffer is full the oldest data goes first.

## 6. For the rest of the backend

```go
// internal/hostidentity
func VerifiedHost(ctx context.Context) (hostID string, ok bool)
```

`ok` is true only when the request carried a valid, fresh signature of the active key of `hostID` and names no other host, in `observe` and
in `enforce`. `false` means "not proven", not "forged". Ingest writes the same answer into the Kafka record header
`openlog-verified-host` ([kafka.md](kafka.md)), where consumers read it with `queue.HeaderValue`. **Anything that treats data as evidence
about a machine must require it**, whatever the organization's mode is.

`openlog-processor` writes it down per log record (`logs.host_verified`: 1 proven, 2 not proven, 0 written by an older version), after comparing the
record's `host.id` with the header once more. Security findings take it from there ([security.md](security.md) §1).

**Security data** (`openlog.security.*`, [security-sensor.md](security-sensor.md)) is refused without a proven host in **every** mode: `403` with the reason of the failed
check, `unsigned`, or `identity_off` when the organization's mode is `off`. Other records of such a request are accepted as §5 says.

Another key that waits, failed checks and hosts that sign and then go silent are findings (`openlog.host-key-pending`, `openlog.host-identity-mismatch`,
`openlog.host-silent`).

Metrics of `openlog-ingest`:

| Metric | Meaning |
|---|---|
| `openlog_host_identity_requests_total{mode,result}` | Checked requests: `verified`, `enrolled` or the reason |
| `openlog_host_identity_cache_total{result}` | `hit`, `miss`, `stale`, `unavailable` |
| `openlog_host_identity_replay_entries`, `openlog_host_identity_replay_evictions_total` | The replay memory and early drops |
| `openlog_host_identity_observations_dropped_total` | Records lost because too many were waiting |

Tables: `host_identities`, `host_identity_candidates`, `host_identity_failures` ([postgres.md](postgres.md#host-identity-0111-host-identity)).
API: [api.md](api.md#host-identity).

## 7. Threat model

| Attacker has | Can | Cannot, in `enforce` |
|---|---|---|
| A license key | Send application telemetry, host data for host ids nobody bound, and bind such host ids | Send host data, inventory or a sync for a bound host, or read its integration settings through a sync. Integration passwords in no mode (§8) |
| A license key, before the real host's agent signed once | Bind the host id first | Do it unnoticed: the real agent's key shows as waiting, and its fingerprint is the one on the machine |
| A recorded request | Repeat it unchanged within the window of §3 | Change it, send it later, to another route or to another organization |
| The network between agent and openlog, without TLS | The above, and drop requests | Remove the signature: the request is then unsigned host data |
| Root on the host | Everything the host can: read the key and sign | Speak for another host. Revoke the key and approve a new one after the machine is clean |
| A copy of the openlog database | Read public keys | Sign: only public keys are stored |
| An administrator's session | Approve a key, change the mode | Do it without an audit entry |

What it does not cover:

- **It proves the sender, not the content.** A compromised machine signs false data correctly.
- **Data that is not host data stays unproven**, including application logs and `process.*` metrics that name a bound host and a
  `service.name`. `host.name` is never checked. Use §6 where it matters.
- **In `enforce` a sync for an unbound host id is answered**, with the organization-wide integration settings, but without those that have a
  password (§8). Whoever holds the license key can still read the others: endpoints and user names.
- **For up to 30 seconds after a host was bound or a mode was changed**, other replicas may still act on the previous state.
- **`observe` protects nothing.** It shows what `enforce` would refuse.

## 8. Passwords

Settings with a password leave openlog only in the answer to a sync that is **proven** (§6) and comes from a host that **an administrator
approved**, in every mode. A bound key is not enough: whoever holds a license key can bind a host id nobody has used (D-166).

- Hosts bound before this rule existed count as approved (`host_identities.secrets_allowed`, migration 0119). Look through them once on the Fleet
  page and forget what you do not know.
- Approving is the same decision as in §4, with the fingerprint of the key in force. Approving another key includes it. Revoking and forgetting end
  it; a host that is bound again after that needs a new approval.
- Another host gets its settings without those that have a password. A setting that is switched off is sent without its password, because
  leaving it out would switch the integration on.
- An agent that reports the full settings as applied keeps them, whatever its state is: nothing is sent, nothing is taken away.
- With the mode `off`, or `host.identity: off` in the agent, nothing can be proven, so no password is sent. Put it into the agent's `config.yaml`.
- `GET /api/v1/integrations/settings?host_id=` says why in `host.passwords_withheld`. Metric: `openlog_agent_sync_integrations_config_total{result="withheld"}`.

A password also does not follow a changed address. openlog asks for it again when a setting's endpoint, host, integration or match changes. The agent
uses a password with an endpoint set in openlog only when both are in the same setting, unless the endpoint is on the host itself
(loopback or a unix socket) or is the one `config.yaml` names.
