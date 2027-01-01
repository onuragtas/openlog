# Contract: Blocking an address at the firewall (D-178)

A person can block an address on the internet at the organization's firewall, from a finding or by hand.

This file is binding for the tables of `migrations/postgres/0148_security_blocks.sql`, the package `internal/firewall`, the files `blocks.go`, `firewalls.go` and `blocker.go` of `internal/security`, and the API `/api/v1/security/blocks`, `/api/v1/security/firewalls` and
`/api/v1/public/blocklists/{token}`. PostgreSQL auth mode only. How to set it up is in [operations/blocking.md](../operations/blocking.md).

## 1. What always holds

1. **A person approves every block.** Nothing in openlog blocks on its own: no rule, no schedule, no AI, no API key.
2. **Every block ends by itself**, after 7 days at most. The table refuses a longer one.
3. **Only at the firewall.** Agents, the sensor and the scanner take no commands, as before.
4. **openlog changes one list that an administrator created**, and in it only the entries that carry its own mark. It never writes rules.
5. Not knowing is a no: when the addresses of the organization's hosts cannot be looked up, nothing is blocked.

## 2. Firewalls

None are set up at first. An organization can have 5.

| `kind` | What openlog does | Secret |
|---|---|---|
| `feed` | offers the addresses at `/api/v1/public/blocklists/{token}` as text, one per line. It connects to nothing | the token, stored as SHA-256 and shown once |
| `pfsense` | changes the addresses and descriptions of one alias of the type `host` through [pfSense-pkg-RESTAPI](https://pfrest.org) v2 | API key |
| `cloudflare` | changes the items of one [custom list](https://developers.cloudflare.com/waf/tools/lists/) of the kind `ip` | API token with *Account Filter Lists: Edit* |

Another kind is one file in `internal/firewall` that implements `Firewall`: `Apply` makes the marked entries equal to a plan, `Check` reads without changing.

**Secrets** are encrypted with `OPENLOG_SECRETS_KEY`, bound to organization, firewall and destination: with another address or account the key has to be entered again. No answer, log line or error contains one. `openlog-alert rotate-secrets` includes them.

**Outbound connections** go where synthetic checks may go: without `OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS` to public addresses only, checked when connecting, and never to openlog's own databases, internal ports or link-local addresses. `https` only, no proxy, no redirect, TLS 1.2 or later; a CA certificate can be
given, and checking cannot be switched off.

**The mark** is the description (pfSense) or comment (Cloudflare) `openlog:<8 characters of the firewall's id> until <time>`. An entry without the mark is somebody else's. If it is an address that is to be blocked, it is left alone, also afterwards (`foreign`).

pfSense can only apply everything that waits. Before writing openlog looks at `GET /firewall/apply`; when something other than aliases waits there, it changes nothing and reports that. The id of an alias is a position that can move, so the name is sent with the change, and pfSense refuses it for another alias.
Between reading the alias and writing it, an entry that somebody adds at the same moment can be lost; that is a fraction of a second.

**A feed** answers `text/plain`. `family=4` or `6` limits it; `empty=placeholder` puts `192.0.2.1` into an empty list. 60 requests a minute and address, 10 with an unknown token. An address whose time is over is left out at once, whether or not a worker runs.

## 3. Who

| What | Needs |
|---|---|
| see blocks and firewalls | `security.read` |
| end a block | `security.write`: admins and owners, from a phone too, and API keys with the role admin |
| block, renew, set up firewalls, change protected addresses | `security.block`: an admin or owner: in a browser, or on a device after a [step-up](api.md#step-up-on-a-device) (D-181). API keys are refused |

Blocking and renewing also need what deleting an organization needs: the password and, with two-factor sign-in, a code; for an account without a password a session of the last 10 minutes. Wrong passwords are counted per person. On a device the step-up, which takes the same and holds for ten minutes, stands for it.

`security.Store.BlockLink` gives the address of the page where somebody approves blocking an address of a finding (`/security/findings/{id}?block=<address>`), for a button in a message. The page offers only addresses that the finding names, whatever the link says. `BlockAddress` is the one function that blocks. It takes an actor and refuses one
that is not a person.

## 4. What is never blocked

Checked when somebody asks (`POST /security/blocks/check`) and again when the block is made. Every refusal has a `code` and says why.

| `code` | Refused |
|---|---|
| `invalid`, `range` | anything but one IPv4 or IPv6 address |
| `private`, `reserved` | private, loopback, link-local, shared (100.64.0.0/10), documentation, multicast and other special ranges |
| `yourself` | the address the person is connected from; for IPv6 its /64 |
| `protected` | the organization's list, at most 200 addresses and ranges. Adding one ends the blocks it covers |
| `proxy`, `dns` | Cloudflare, Fastly and Google's load balancers; public DNS servers. The ranges are in `internal/firewall/guard.go`, as of January 2027. Other CDNs are not in it |
| `openlog` | the addresses of this installation: its network interfaces, its public names and `OPENLOG_API_TRUSTED_PROXIES` |
| `scanner` | the addresses entered for the scanner |
| `own_host` | an address that a host of the organization reported in the last 7 days. An address in front of a NAT is not known to the host: protect it |
| `firewall` | the address of a firewall, and the one that last fetched a list |
| `own_domain` | what a proven domain of the scanner resolves to |

At most 200 blocks are active.

## 5. Life of a block

`expires_at` is fixed when the block is made. A block ends as `expired`, `unblocked`, `renewed` (another approval replaced it) or `protected`. Each of its firewalls has a state:

| `state` | Meaning | Next |
|---|---|---|
| `pending` | not there yet | `applied`, `foreign`, `removing` |
| `applied` | there | `gone`, `removing` |
| `foreign` | somebody else has the address in the list | `gone`, `removed` |
| `gone` | somebody took it out at the firewall. openlog does not put it back | `removed` |
| `removing` | the block has ended and it is still there | `removed` |
| `removed`, `abandoned` | gone; or the firewall was deleted in openlog first | |

`GET /security/blocks?state=active` also lists blocks that have ended and are still at a firewall.

**The worker** runs in `openlog-api` on the leader, every 5 seconds. Each firewall is leased to one process (`lease_until`, 3 minutes, by the clock of the database), so that two never write at the same time; what is to be done stands in the rows, so a restart loses nothing. Only rows that are still as the plan
saw them are updated: an unblock during a change is carried out next.

**Reconciling.** While something is blocked the list is compared every 5 minutes. Entries with the mark that openlog does not know are taken out. Missing ones become `gone`.

**Failures** are repeated after 30 seconds, doubling to 15 minutes. From the third on the finding `openlog.firewall-failed` (medium, source `openlog`) is open, and it closes with the next success. For a feed the failure is that something has changed and was not fetched within `fetch_minutes` and 5 minutes more.
Metric: `openlog_security_firewall_syncs_total{kind, result}`.

**Switching a firewall off** takes its entries out. Its place (address, alias, account, list) cannot change while something is there. Deleting it with entries there needs `force` and answers which ones a person has to take out.

## 6. Messages and records

Channels and routing are those of findings ([security.md](security.md) §6), without PagerDuty and Opsgenie. The webhook event is `security.block`, the rule `openlog.address-block`. There is one message per block, per unblock by a person, and per step that fails three times. A block that ends on time sends none.

Audit log: `security.block.create`, `.expire`, `.end` (unblocked, renewed or protected), `security.block.protected.update`, `security.firewall.create`, `.update`, `.delete`, `.token.create`, `.token.revoke`. The history of the finding shows blocks as well.

## 7. Storage

| Table | Holds |
|---|---|
| `security_firewalls` | firewalls, their encrypted key or the hash of their token, and how the last attempt went |
| `security_blocks`, `security_block_targets` | blocks and their state per firewall; 400 days after the end |
| `security_block_settings` | protected addresses |

All of it except the secrets is in the organization's data export.

## 8. Limits

- A firewall does not cut connections that are open already.
- The clients were tested against programs that follow the published APIs, not against a real pfSense or Cloudflare account.
