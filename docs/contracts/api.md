# Contract: Query and management API (M1)

Base path `/api/v1`. JSON responses. Times accepted as RFC3339 or unix milliseconds; returned as RFC3339 with nanoseconds (UTC).
Machine-readable spec: [openapi.yaml](openapi.yaml). Data model: [postgres.md](postgres.md).

Errors: HTTP status + `{"error": {"code": "invalid_argument", "message": "…"}}`. Codes: `invalid_argument` (400),
`unauthenticated` (401), `permission_denied` (403), `not_found` (404), `already_exists` (409),
`failed_precondition` (409), `resource_exhausted` (429, with `Retry-After`), `internal` (500),
`unavailable` (503, with `Retry-After`; when its message says the database schema is behind the build, a migration was skipped or failed rather than a backend being down — run `openlog-migrate` and retry, see [releases-updates.md](releases-updates.md) §6), `storage_unavailable` (503, with `Retry-After` and `"retryable": true`: a
telemetry query could not read data from storage, typically parts on S3 after tiered storage; retry later or query a
more recent range, [config.md](config.md) "ClickHouse read-only user and per-tenant query limits"), `timeout` (504).

## Lists

A list that can outgrow a page takes `sort`, `dir` (`asc` or `desc`), `limit` and `offset`, and answers with `has_more`. Sorting happens on the server, because a browser can only sort the page it was sent. `sort` is one of the
names that list documents, and anything else is `400`: the name selects a column and never reaches a statement. Each column has a natural direction when `dir` is absent. There is no total, because counting a grouped list means reading all of it: `has_more` is known by asking for one row more
than a page. `offset` stops at 100000, since ClickHouse reads and discards everything before it, and past that a filter is the better tool. Logs and traces page with a `cursor` instead, because they change while being read. A row can repeat or be skipped between pages when new data arrives. The console keeps a list's sort and page in the address, in one `list` parameter, so a link opens the same view.

## Authentication

`OPENLOG_AUTH_MODE=postgres` (default). Every endpoint except the public ones below needs one of:

| Credential | How | Acts as | Notes |
|---|---|---|---|
| Session | cookie `openlog_session` from `POST /auth/login` | the user's role in the selected organization | `HttpOnly`, `SameSite=Strict`, `Path=/api`, `Secure` (unless `OPENLOG_COOKIE_SECURE=false`). Server-side in PostgreSQL; ends after `OPENLOG_SESSION_TTL` or `OPENLOG_SESSION_IDLE_TIMEOUT` of inactivity, on logout, on revocation, or when the password changes (other sessions) |
| API key | `Authorization: Bearer ola_…` | the key's own role in its organization: `viewer` (the default), `member` or `admin` (D-133) | Everything the role allows in [Roles](#roles) below: telemetry, organization configuration, alerting, dashboards, saved views. Identity and credentials (members, invitations, license keys, API keys), the machines of the installation (fleet, backend updates) and anything about a user's own account answer `403` whatever the role. Revocation is immediate |
| Device session | `Authorization: Bearer olm_…` from `POST /auth/device` | the signed-in person and their role, like a cookie session | For the mobile console ([11-mobile-console.md](../plan/11-mobile-console.md) §3.2). Same user, same role, same revocation — it is listed in `GET /sessions` with `kind: device` and revoked there — but a user-only operation (members, invitations, license/API/browser keys, source maps, fleet, backend updates, query limits, disk space, own-account management and more) answers `403` until the person proves themselves again on the device, for ten minutes or for that one request ([Step-up on a device](#step-up-on-a-device)). `POST /auth/logout` is allowed, because signing out only removes access. Needs no `X-CSRF-Token`. Ends after `OPENLOG_DEVICE_SESSION_TTL` or `OPENLOG_DEVICE_SESSION_IDLE_TIMEOUT` of inactivity, both longer than the browser's: a phone is opened when an alert arrives, which is after a long quiet stretch |

Ingest license keys (`olk_…`) are **not** API credentials, and API keys are not ingest credentials.

`openlog-mcp` ([mcp.md](../operations/mcp.md), D-126) is an API key client: it exposes the telemetry reads below
as Model Context Protocol tools for AI tools and adds no endpoint and no credential of its own.

**CSRF.** A cookie-authenticated request with a method other than `GET`/`HEAD`/`OPTIONS` must send the session's
token in `X-CSRF-Token` (returned as `csrf_token` by `/auth/login`, `/auth/signup`, `/invitations/accept` and
`GET /auth/me`); otherwise `403 permission_denied`. Bearer requests do not need it. Endpoints with a JSON body
require `Content-Type: application/json` (`400` otherwise), which also protects the unauthenticated sign-in
endpoints against cross-site form posts. The API never sends CORS headers.

**Organization.** The tenant of every telemetry query is taken **only** from the authenticated principal and
injected by the query layer; no endpoint accepts a tenant parameter. A user who belongs to several organizations
selects one per request with the header `X-Openlog-Org-Id: <organization id>`; without it the user's oldest
membership is used. A header naming an organization the user is not a member of → `403`. For API keys the header
is optional and must match the key's organization. A signed-in user without any membership gets `403` on
telemetry endpoints.

**Sign-in protection (D-169).** Failed attempts are counted in PostgreSQL, shared by all api pods, for three subjects at once: the account from one place,
the account from everywhere, and the address over all accounts. Over its limit a counter delays the next attempt, 30 s at first and twice as long each time up to
`OPENLOG_LOGIN_WINDOW`; the first one waits that long at once. The limits are `OPENLOG_LOGIN_MAX_FAILURES`, the same, and five times as many; counters run down by
themselves. Meanwhile the answer is `429 resource_exhausted`, even with the right password. An attempt is counted before the password is looked at and given back when it was right, under a row
lock, so attempts at the same time on several pods do not get past the limit either.

A place the account has signed in from in the last 90 days (the browser, by the cookie `openlog_session_browser`, or the address; the /64 of an IPv6 one) has only its own counter: guessing from elsewhere does not keep
the owner out. Changing or resetting the password forgets these places. The cookie is no credential, it only separates counters. What remains: signing in from a new place can take up to `OPENLOG_LOGIN_WINDOW` while
somebody is guessing, and may then have to be tried more than once. Checking the current password inside a session (password change, two-factor settings) has a counter of its own.

Unknown e-mails and wrong passwords return the same `401` with equal timing, and the same `429`. The client IP is the TCP peer, or the
right-most untrusted `X-Forwarded-For` hop when the peer is in `OPENLOG_API_TRUSTED_PROXIES`. For a request that carries a forwarding header and comes from a private or loopback address that is not
in that list, the limit per address does not apply, because it would stop everybody behind that proxy; the api logs a warning.

A failed sign-in is audited as `user.login_failed` in every organization of the account (`details.reason`: `password`, `two_factor_code` or `account_disabled`; `details.email`), at most 20 an hour per account; the last of them says
`more_not_listed`. For an address without an account there is an event without an organization and without what was typed (at most 100 an hour). Findings: [security.md](security.md) §4.

`OPENLOG_AUTH_MODE=static` (development/tests): the license keys of `OPENLOG_LICENSE_KEYS` authenticate the query
endpoints (`openlog-license-key` header or `Authorization: Bearer`) as `viewer`; only `GET /auth/config` and
`GET /auth/me` exist besides the telemetry endpoints (all other paths below → `404`).

## Roles

A role is carried by a membership **and** by an API key (D-133), and one matrix decides both: every handler
goes through the single gate `auth.Allow` (`internal/auth/roles.go`), nothing else compares a principal's kind
or role. **Key** below says whether an API key whose role reaches the row may perform it; an empty cell there
means the operation needs a signed-in user whatever the key's role.

| Operation | viewer | member | admin | owner | Key |
|---|:-:|:-:|:-:|:-:|:-:|
| Telemetry, `GET /orgs/current`, `GET /members`, `GET /fleet/*`, `GET /host-identity*`, `GET /onboarding` | ✓ | ✓ | ✓ | ✓ | ✓ |
| Own sessions, leave organization, own account (logout, password, language, personal data export) | ✓ | ✓ | ✓ | ✓ | |
| `GET /license-keys`, `GET /api-keys` | | ✓ | ✓ | ✓ | ✓ |
| `POST /api-keys`, revoke own API keys | | ✓ | ✓ | ✓ | |
| Alerting reads (`GET /alerts/*`) and rule preview | ✓ | ✓ | ✓ | ✓ | ✓ |
| Create alert rules and mutes, change/delete **own** rules and mutes, acknowledge/resolve/annotate incidents, call a sudden change normal (`POST /anomalies/{id}/expected`) | | ✓ | ✓ | ✓ | ✓ |
| APM error inbox: change status/assignee (`PATCH /apm/errors/groups`), comment, delete **own** comments | | ✓ | ✓ | ✓ | ✓ |
| Delete any error group comment | | | ✓ | ✓ | ✓ |
| Create, change and delete service level objectives (`/slos`) | | ✓ | ✓ | ✓ | ✓ |
| Security findings, exceptions, rules and settings, read and write (`/security/*`) | | | ✓ | ✓ | ✓ (`security_reader` reads only) |
| Decide about machines without an agent (`PUT /machines/*`), `GET /machines/without-sensor` | | | ✓ | ✓ | ✓ |
| Send scanner results (`POST /security/results`, `/security/results/sarif`) | | | ✓ | ✓ | ✓ (also `findings_writer`; `scanner` for the scan it holds) |
| Send DMARC reports (`POST /security/dmarc/reports`) | | | ✓ | ✓ | ✓ (also `findings_writer`) |
| Say what a CI built (`POST /security/builds`) | | | ✓ | ✓ | ✓ (also `build_writer`) |
| Choose what is scanned (`/security/scanner/settings`, `/options`, `/targets`), set up and remove a scanner (`/codes`, `/scanners`) | | | ✓ | ✓ | |
| Block an address at the firewall, set up firewalls, protected addresses (`POST /security/blocks`, `/security/firewalls`) | | | ✓ | ✓ | |
| Write custom checks, try their queries, switch one on (`/security/checks`) | | | ✓ | ✓ | |
| `GET /integrations/settings` | ✓ | ✓ | ✓ | ✓ | ✓ |
| OQL (`POST /query`, `POST /query/validate`, `GET /query/schema`), read dashboards (private ones: creator only), export | ✓ | ✓ | ✓ | ✓ | ✓ |
| Create, import and duplicate dashboards; change/delete **own** dashboards | | ✓ | ✓ | ✓ | ✓ |
| Change/delete any non-private dashboard | | | ✓ | ✓ | ✓ |
| `PATCH /orgs/current` (also the APM Apdex settings and the tail sampling policy), `GET /audit-log`, integration setting changes, any alert rule or mute, settings of sudden changes (`PUT /anomalies/settings`), alert channels and test sends | | | ✓ | ✓ | ✓ |
| Invitations, create/revoke license keys, revoke any API key, create an API key above `viewer`, change roles/remove members (not owners), host identity changes (`PUT /host-identity`, key decisions), fleet changes (`PUT /fleet/policy`, host overrides, pause/resume, deploy now, rollback), `POST /version/check` and `POST /version/update` (signed-in users only; with `OPENLOG_SIGNUP_ENABLED=true` only superadmins, whatever their role) | | | ✓ | ✓ | |
| Grant or remove the owner role, invite owners, remove owners, the organization's query limits | | | | ✓ | |

An organization always keeps at least one owner (`409 failed_precondition`).

`owner` is not an API key role: the owner-only operations are account and organization lifecycle and stay with
a human. A key also owns nothing — a dashboard, saved view, alert rule or mute created with a key has no
creator, so only admins (or an `admin` key) can change it afterwards; automation that must manage what it
creates wants an `admin` key. Denials say which rule refused: `this operation requires a signed-in user; API
keys cannot perform it` for a row without a **Key** mark, `this API key's role (viewer) does not allow this
operation` for a key whose role is too low, and `your role (viewer) does not allow this operation` for a
signed-in user.

## Auth endpoints

### `GET /api/v1/auth/config` (public)
`{"mode": "postgres", "signup_enabled": false, "password_min_length": 8, "email_enabled": false,
"email_verification_required": false, "captcha": null | {"provider": "turnstile|hcaptcha", "site_key"}}`.
`email_enabled`: invitation and verification e-mails are sent (SMTP and `OPENLOG_PUBLIC_URL` configured).
`captcha` only while sign-up is enabled.

### `POST /api/v1/auth/login` (public)
Body `{"email": "…", "password": "…"}`. `200` sets the session cookie and returns the **Me** object. `401` for any
wrong email/password combination, `429` when rate limited.

With two-factor sign-in on, the right password gives `401` with the code `two_factor_required` and
`{"error": {"code": "two_factor_required", "message": "…", "pending_token": "olq_…", "expires_at": "…"}}`, and no session. An older client shows the message.

### `POST /api/v1/auth/login/code` · `POST /api/v1/auth/device/code` (public) `{"pending_token", "code"}`
The second step: answers like `/auth/login` and `/auth/device`. `code` is a code of the app or a recovery code. `401 two_factor_code_wrong`: try another one; `401 unauthenticated`: the sign-in is
over (five minutes, five tries, used, the password changed, the account disabled) and starts again with the password. `429` after 5 wrong codes, counted like passwords. A token from `/auth/login` works only at the first address, one from `/auth/device` only at the second.

### `POST /api/v1/auth/signup` (public, `OPENLOG_SIGNUP_ENABLED=true`)
Body `{"email", "password", "name", "organization_name", "captcha_token"?}` → `201` + cookie + **Me**. Creates a new
organization (generated tenant id) owned by the new user. `403` when disabled, `409` when the email exists.
Abuse protection (D-045), in this order: `400` for invalid input (password policy 8–256 characters, not equal to
the e-mail); `429 resource_exhausted` after `OPENLOG_SIGNUP_MAX_PER_IP` attempts per client IP or
`OPENLOG_SIGNUP_MAX_PER_EMAIL` per address within `OPENLOG_SIGNUP_RATE_WINDOW`; with a CAPTCHA provider `400` when
`captcha_token` is missing or rejected (`503` when the provider cannot be reached); `400` for a blocked e-mail
domain. With `email_verification_required` the new user is signed in but `user.email_verified` is `false` and a
verification e-mail is sent (a failed send does not fail the sign-up; resend below). Until verified,
`POST /license-keys`, `POST /api-keys`, `POST /invitations` and invitation resends answer `403 permission_denied`
("confirm your e-mail address first"); everything else works.

### `POST /api/v1/auth/verify-email` (public) `{"token"}`
Token from the verification link (`/verify-email#token=olv_…`) → `204`; `404` when invalid, used or expired
(`OPENLOG_EMAIL_VERIFICATION_TTL`). Audit `user.email_verified`.

### `POST /api/v1/auth/verify-email/resend`
Signed-in, unverified user → `204` (new link; earlier links stay valid until they expire). `409` when already
verified or e-mail is not configured, `429` after 5 e-mails per hour, `503` when the e-mail cannot be sent.

### `GET /api/v1/auth/me`
**Me** object:
```json
{"auth": "session", "user": {"id": "…", "email": "ada@example.com", "name": "Ada", "email_verified": true, "language": "auto"},
 "api_key": null, "organization": {"id": "…", "tenant_id": "default", "name": "Default"}, "role": "owner",
 "organizations": [{"id": "…", "tenant_id": "default", "name": "Default", "role": "owner"}],
 "csrf_token": "…",
 "two_factor": {"enabled": true, "available": true, "recovery_codes_left": 10}}
```
A device session also gets `step_up` ([Step-up on a device](#step-up-on-a-device)).
For API keys: `"auth": "api_key"`, `user`/`csrf_token` `null`, `organizations: []`, `api_key: {"id", "name", "role"}`
(the key that authenticated the request) and `role` = that key's role — `viewer`, `member` or `admin` (D-133).
`api_key` is `null` for sessions.
`user.language` is the user's language preference: `"auto"` (the browser's) or `"en"`/`"tr"` (D-095). An entry of `organizations` has
the `language` of that organization (`""`, `"en"`, `"tr"`). The mobile app is shown in the user's language, without one in the organization's, and without that in the phone's.
`two_factor` is the caller's own second factor (`null` for API keys); `available`: it can be set up. An entry of `organizations` with `two_factor_setup_required: true` requires a second factor the user
does not have: this session cannot act there yet, and `organization` is `null` when that leaves none.

### `PATCH /api/v1/auth/me` `{"language": "auto" | "en" | "tr"}`
Signed-in users set their own language for the web UI and for e-mails sent to them → `200` **Me**. The web UI starts in
that language instead of the browser's (Settings → Profile; with a preference set, the header language switch updates
it too). `"auto"` removes the preference and keeps the request's `Accept-Language` as the account's stored language.
Other values → `400`; API keys → `403`. Audit `user.language_change` (`details.from`/`to`, no organization).

### `POST /api/v1/auth/logout`
Revokes the session and clears the cookie → `204`.

### `POST /api/v1/auth/password`
Body `{"current_password", "new_password", "code"?}` → `204`; revokes the user's other sessions. Wrong current password → `403`. With two-factor sign-in on, `code` is needed too
(`403 two_factor_code_required` without it).

## Two-factor sign-in

TOTP (RFC 6238: SHA-1, six digits, 30 s, one step of clock difference) and ten one-time recovery codes, per account (D-169). API keys get `403`; a device confirms each request ([Step-up on a device](#step-up-on-a-device)) and leaves `password` and `code` out. Single sign-on sessions are
not asked for a code, and accounts without a password cannot set it up. API keys and sessions that exist go on working.

- `POST /api/v1/auth/two-factor` `{"password"}` → `{"secret", "otpauth_uri"}`. Nothing is asked for yet. `409` when it is on already, and when the server has no `OPENLOG_SECRETS_KEY`.
- `POST /api/v1/auth/two-factor/confirm` `{"code"}` → `{"recovery_codes": […]}`, shown once. On from here. The setup is valid for 30 minutes.
- `POST /api/v1/auth/two-factor/disable` `{"password", "code"}` → `204`.
- `POST /api/v1/auth/two-factor/recovery-codes` `{"password", "code"}` → new codes; the old ones end.
- `DELETE /api/v1/members/{user_id}/two-factor` → `204`: an admin removes the second factor of a member who lost it (of an owner: an owner). `409` for somebody who is in another organization too, since the
  account is one for all of them; the operator has `openlog-admin reset-two-factor --email`.
- `PATCH /api/v1/orgs/current` `{"two_factor_required": true}` (signed-in admin or owner who has a second factor or uses single sign-on): sessions created with a password from then on act in the organization only
  while their user has a second factor (`403` otherwise). Older sessions go on until they end.

A code works once: its time step is stored, and only later ones are accepted. The secret is encrypted with `OPENLOG_SECRETS_KEY`, recovery codes are stored as hashes. Without the key, or with another one, a code of the app
gets `503` and a recovery code still works. Audit, in every organization of the account: `user.two_factor_enable`, `user.two_factor_disable`, `user.recovery_codes_renew`, `user.recovery_code_use`, `member.two_factor_reset`; `org.two_factor_requirement`.

## Step-up on a device

A device session lives for months, and whoever holds the phone or its token is the person as far as the server can tell. So a device session is refused what would do harm in the wrong hands: shutting people out, replacing
a key, running SQL on a host's database, switching protection off. For these operations the person proves themselves again on the device, with the password and the second factor (D-181, D-198). There are two kinds:

- **For ten minutes.** The operation answers `403 step_up_required`. One proof opens all of these in the organization.
- **Each time.** The operation answers `403 confirmation_required`, also while the session is elevated. These make something that outlives the ten minutes (a key, an invitation, a role) or change how the account is
  protected, and a phone taken out of somebody's hand is often still elevated. The person gets an e-mail about it, if the server sends any.

The app asks and sends the request again. Who may not do it anyway is refused as always (`403 permission_denied`) and is asked for nothing.

- `POST /api/v1/auth/device/elevation` `{"password", "code"?, "request"?}` → `200 {"available": true, "elevated_until": "…", "confirmation"?}`. `code` is needed with two-factor sign-in on. Only for device sessions: browsers and API keys get `403`.
  `request` is the method and path of the one request to confirm, such as `POST /api/v1/api-keys`. The answer then has a `confirmation`, which that request carries in the header `X-Openlog-Confirmation`. It is good for two
  minutes, in the same organization, and is used up by the request whatever its answer is. It stands for the `password` and `code` that some requests of a browser have in their body.
- `DELETE /api/v1/auth/device/elevation` → `204`: ends it now.
- **Me** has `"step_up": {"available": bool, "elevated_until": "…" | null}` for a device session. Older servers leave it out and refuse these operations to every device.

| Answer | When |
|---|---|
| `403 wrong_password` | the password is wrong. The session itself goes on |
| `403 two_factor_code_required`, `403 two_factor_code_wrong` | the code is missing, wrong or used |
| `403 permission_denied` | the organization requires two-factor sign-in, and the account has none. A request under `/api/v1/auth/` can still be confirmed, which is how one is set up; `elevated_until` is `null` then |
| `409 failed_precondition` | the account has no password |
| `429` | too many wrong passwords (`OPENLOG_LOGIN_MAX_FAILURES` in `OPENLOG_LOGIN_WINDOW`) or codes (5). Passwords are counted per device session, so that guessing on a stolen phone does not keep its owner from changing the password in a browser |

**What it is bound to.** One device session and one organization; proving oneself for another organization ends the first. It is kept on the server (`device_elevations`, `device_confirmations`, [postgres.md](postgres.md)), and using it
does not prolong it. It ends by itself after ten minutes, and at once by signing out, revoking the device, and any change of the password or the second factor.

**What it opens.** `Permission.StepUp` and `Permission.Fresh` in `internal/auth/roles.go`, next to the definition of the action. Both are off for a new action, and a test holds the lists.

| Action | Proof | Why |
|---|---|---|
| `security.block` | ten minutes | An attack is often answered from a phone. Every block is limited in time, listed and ended by any admin, and the addresses of the organization are refused ([blocking.md](blocking.md)). Here the step-up stands for the password that a browser sends with every block |
| `security.checks.manage` | ten minutes | Only `SELECT`, in a read-only transaction, on a database whose host allowed it ([custom-checks.md](custom-checks.md)); every test is in the audit log with its query |
| `security.review.manage` | ten minutes | The key goes in and never comes out. What is sent needs the same consent, with the whole text on the screen ([security-review.md](security-review.md)) |
| `security.scanner.setup`, `security.scanner.manage` | ten minutes | A code works once, for 30 minutes, and gives a key that can only take scans. A target takes the same consent and proof of ownership as on the web ([scanner.md](scanner.md)), and a stranger's address is refused whoever asks |
| `security.telegram.link` | ten minutes | Links only the caller's own account, which can then acknowledge findings |
| `operator.console` | ten minutes | The operator console, reading it too, because it names other people's organizations. Operators only, and what is done to an organization is in its audit log with a reason. In a support view every request takes the proof, so the view closes to a stolen phone with the ten minutes |
| `operator.scanner_permission` | ten minutes | Letting an organization use the scanner or the installation's reviewer. Operators only, with a reason in the organization's audit log. Includes the list of organizations, to find the one it is about |
| `invitations.manage`, `license_keys.manage`, `api_keys.revoke`, `browser_keys.manage`, `source_maps.manage` | ten minutes | Revoking only takes access away. A browser key is public: it is in every page that uses it |
| `fleet.manage`, `updates.request` | ten minutes | Policies, holds and the key of a host can be changed back, and only signed releases are installed |
| `query_limits.manage`, `disk_space.manage`, `support_access.manage`, `org_exports.read` | ten minutes | An owner's decisions about the whole organization. They can be taken back, and support access ends by itself |
| `alerts.direct`, `cloud_connections.manage`, `integration_settings.manage` | ten minutes | Channels, routing rules and holiday calendars, cloud connections, and the passwords of integrations: where alerts go and what openlog signs in with. An API key may still do these and is asked for nothing, because it was given that power on purpose (D-203). Rules, mutes and incidents stay as they are |
| `sso.manage` | ten minutes | Testing a connection, domains, removing a connection or a SCIM token |
| `account.manage` | ten minutes | Signing other sessions out, personal exports, calling off a deletion |
| `members.manage` | each time | Roles, removing somebody, resetting a second factor, requiring one. They decide who gets in from then on |
| `invitations.send` | each time | The link lets somebody in for days |
| `license_keys.create`, `api_keys.create`, `api_keys.create_writing`, `scim_tokens.create` | each time | They make credentials |
| `sso.change`, `sso.enforce` | each time | Who an identity provider lets in, with which role |
| `account.protect`, `account.delete` | each time | Password, second factor, recovery codes: this is how an account is taken over. The password changed on a device signs all other sessions out |
| `organization.delete`, also by an operator | each time | It deletes everything |
| Where the backups go and the keys they are encrypted for (`PATCH /installation/settings` with `backup.s3` or `backup.recipients`) | each time | The copies hold every account of the server, and go on long after the ten minutes |
| Plans, scheduled deletions, certificates and the status page (`/api/v1/admin/*`) | ten minutes | Operators only. Every change is in the audit log |
| `invitations.list`, `sso.read`, `account.use` | none | Reading what the person may see, their own sessions and language, and arranging their own start page. Apart from managing because API keys may not |
| `account.two_factor_confirm` | none | Finishes a setup that was confirmed. Takes a code of the new secret, which only that answer has shown |

API keys never get any of this, whatever their role.

**Accounts that only use single sign-on** sign in to the app at their identity provider ([Single sign-on on a device](#single-sign-on-on-a-device)). They have no password to prove themselves with, so `available` is `false`, and the app points to the web console. Counting the sign-in
itself, as a browser does for ten minutes, would prove little: the identity provider usually answers without asking anybody, because the browser of the phone is still signed in there. An account with both proves itself with the password.

**Audit log.** `device.elevate` (`details.request`: what was confirmed), `device.elevation_failed` (`details.reason`: `password` or `two_factor_code`) and `device.elevation_end`. Every change that comes from a device names it
(`details.device_name`), with `details.elevated: true` after a proof.

## Organization and members

### `GET /api/v1/orgs/current` · `PATCH /api/v1/orgs/current` `{"name"?, "language"?, "two_factor_required"?}`
`{"id", "tenant_id", "name", "role", "created_at", "language", "two_factor_required"}` (`role` = caller's role). `language` is the organization's
default e-mail language: `""` (none), `"en"` or `"tr"` (D-095). `PATCH` (admin, owner) needs at least one field; audit
`org.rename`, `org.language_change` (`details.from`/`to`).

### `GET /api/v1/members`
`{"members": [{"user_id", "email", "name", "role", "joined_at", "two_factor"}]}`; `two_factor` (has a second factor) only for signed-in admins and owners

### `PATCH /api/v1/members/{user_id}` `{"role"}` · `DELETE /api/v1/members/{user_id}`
`PATCH` → `200 {"revoked_api_keys": [API key]}` (older servers: `204`), `DELETE` → `204`. A user may always remove themselves (leave).

An API key keeps its own role when its creator loses theirs. So when a role goes down, the keys that person created in
the organization and that the new role may not hold are revoked in the same transaction: `admin` keys and the keys for
security data (`findings_writer`, `scanner`, `security_reader`, `build_writer`) below `admin`, `member` keys below `member`. Read-only
`viewer` keys stay. This also holds for role changes through SSO groups and SCIM. The answer lists the keys, and so does the `member.role_change` audit event
(`details.revoked_api_keys` is their number, `details.api_keys` names them).

Changes take effect **immediately on every API pod** (D-046): sessions are not cached — every request reads the
session and the membership/role of the selected organization from PostgreSQL — so the removed user's next request
with that organization gets `403` (without `X-Openlog-Org-Id` their next oldest membership is used, or none), and a
demoted user acts with the new role at once. Removing a member also revokes the API keys they created in that
organization (`details.revoked_api_keys` in the `member.remove` audit event). Their sessions stay valid for their
other organizations. In the same transaction as the membership (also for SCIM deactivation and deletion) their address
is removed from the organization's scheduled report recipient lists; a report left without recipients is disabled
(D-096). Audit `dashboard.report.recipient_remove` (`details.user_id`, `details.reports`, `details.disabled_reports`;
`details.via = "scim"`) and `details.report_recipient_removed` (count) on `member.remove`.

## Invitations

The inviter always gets a one-time token for the accept link `/invite#token=<token>` (web UI; the token stays in the
URL fragment). When e-mail is configured (`GET /auth/config` → `email_enabled`) the link is also e-mailed to the
invitee from `OPENLOG_SMTP_FROM`; `email_sent` in the response says whether that succeeded (a failed or rate-limited
e-mail never fails the request). Limits: 100 invitation e-mails per organization and 5 per invited address per hour.

**E-mail language.** Transactional e-mails (invitation, sign-up verification, SSO domain verification, usage
notifications) are rendered from `internal/mail/templates` as plain text + HTML in English or Turkish (D-085, D-095).
The language is the first of: (1) the recipient's language preference (`PATCH /auth/me`, when the address belongs to a
user), (2) the organization's default language (`PATCH /orgs/current`; organization e-mails only: invitations, domain
verification, usage notifications), (3) the stored request language — the supported language the `Accept-Language` of
the creating request prefers most (`q` values honoured): the inviter's for invitations (kept on resend, then the
resending admin's), the current request's for verification links and domain verification, and the account's language
at creation for usage notifications (`users.locale`, postgres.md) — and (4) English. Verification links are not
organization e-mails (preference, request language, account language). Scheduled dashboard reports use the report's
own `language`.

### `GET /api/v1/invitations?include_expired=` · `POST /api/v1/invitations` `{"email", "role"}` · `DELETE /api/v1/invitations/{id}`
List: `{"invitations": [{"id", "email", "role", "invited_by_email", "created_at", "expires_at", "expired", "last_sent_at", "send_count"}]}`
— pending invitations; with `include_expired=true` also expired ones that were neither accepted nor revoked.
Create → `201 {"invitation": {…}, "token": "oli_…", "email_sent": true}` (**token shown once**); `409` if the email
is already a member or has a pending invitation. Unverified sign-ups → `403`.

### `POST /api/v1/invitations/{id}/resend`
Issues a new token for an invitation that is neither accepted nor revoked (also an expired one), restarts its
validity (`OPENLOG_INVITATION_TTL`) and e-mails it when e-mail is configured → `200 {"invitation", "token", "email_sent"}`.
The previous link stops working. `404` when accepted, revoked or unknown; only owners resend owner invitations.
Audit `invitation.resend`.

### `POST /api/v1/invitations/lookup` (public) `{"token"}`
`{"organization_name", "email", "role", "expires_at", "user_exists"}`; `404` when invalid, used, revoked or expired.

### `POST /api/v1/invitations/accept` (public) `{"token", "password", "name", "code"?, "device_name"?}`
New user: creates the account with `password` (policy: 8–256 characters). Existing user (`user_exists`): `password`
must be their current password, and with two-factor sign-in `code` is needed (`403 two_factor_code_required`). Adds the membership, signs in (cookie) and returns **Me** with the user's default
organization (send `X-Openlog-Org-Id` to switch). With `device_name` the session is that of a device: `201` with the answer of `POST /auth/device` and no cookie.

## Ingest license keys

### `GET /api/v1/license-keys`
`{"license_keys": [{"id", "name", "prefix": "olk_1a2b3c4d", "custom": false, "created_by_email", "created_at", "last_used_at", "revoked_at"}]}`
(revoked keys included). `last_used_at` is updated at most once a minute and may lag by up to a minute per ingest pod.

### `POST /api/v1/license-keys` `{"name", "key"?}`
Without `key`: `201 {"license_key": {…, "custom": false}, "key": "olk_…"}` — **the key is shown only in this response**.

With `key` an existing value is **imported**, so senders that already use it (e.g. an `x-api-key` header configured
for another backend) keep working without being redeployed:
- Surrounding whitespace is trimmed; the value must be 16–256 characters of printable ASCII without spaces, quotes
  or backslashes (`[\x21-\x7e]` minus `"`, `'`, `\`), so it fits HTTP headers, gRPC metadata and `install.sh`.
  Otherwise `400 invalid_argument` (an empty `key` is also rejected; omit it to generate a key).
- Only `sha256(key)` and a display prefix revealing at most half of the value are stored.
- A value already used by **any** organization, active or revoked, fails with `409 already_exists`; the response
  does not say which organization has it.
- `201 {"license_key": {…, "custom": true}, "key": null}` (the caller already knows the value). Audit:
  `license_key.create` with `details.custom = true`.

### `DELETE /api/v1/license-keys/{id}`
Revokes → `204` (idempotent). Ingest pods keep accepting the key until their cache entry expires, i.e. for up to
`OPENLOG_AUTH_CACHE_TTL` (default 60 s).

## Browser keys

Public keys of the RUM browser SDK ([rum.md](rum.md) §3, D-136). PostgreSQL auth mode only. Reads need a
member (API keys allowed); creating, editing and revoking need a **signed-in** admin or owner, like every
other credential operation. Audit: `browser_key.{create,update,revoke}`.

**A browser key is not a secret.** It ships inside a web page, so everyone who can open the page has it.
It is a separate credential type from the ingest license key (`olb_` rather than `olk_`, its own table) and
authenticates exactly one endpoint, `POST /v1/rum`, whose payloads are rewritten to what the key is allowed
to say. What bounds it is capability, not confidentiality: an origin allowlist, a rate limit, a forced
application name, and revocation. The full threat model — what a copied key can and cannot do — is
[rum.md §3.5](rum.md).

**The value is readable.** Unlike every other credential here, a browser key is returned in full by the
read below (`key`), not only once at creation. That is not a convenience exception: the value ships inside
a web page, so everyone who can open the page already has it, and refusing to repeat it only forced an
operator to rotate a key the internet already knew. License keys, API keys and SSO client secrets are real
secrets, stay hash-only, and are still shown exactly once. Browser keys created before this was stored
return `key: ""` — their plaintext was never kept and cannot be recovered, so those can only be rotated.
The value never appears in the audit log, which records the prefix.

**Two kinds.** `kind` is `browser` (the default, and what a key without one is) or `mobile`. A browser key
carries `origins` and no `app_ids`; a mobile key carries `app_ids` — Android package names and iOS bundle
identifiers, sent in the `openlog-app-id` header — and no `origins`. Sending the allowlist that does not
belong to the kind is `400`, as is a `mobile` key without one. The two are **not equally strong**: a browser
cannot forge `Origin`, while an application declares its own identifier, so `app_ids` narrows casual reuse
rather than stopping a program ([rum.md §3.6](rum.md)).

### `GET /api/v1/browser-keys`
`{"browser_keys": [{"id", "name", "prefix": "olb_1a2b3c4d", "key": "olb_…", "service_name", "environment", "kind", "origins": [], "app_ids": [],
"rate_limit_per_minute", "sample_rate", "analytics_mode", "created_by_email", "created_at", "updated_at", "last_used_at",
"revoked_at"}]}` (revoked keys included). `key` is the value itself, and `""` on a key from before it was stored.

### `POST /api/v1/browser-keys`
Body: `{"name" (1–200), "service_name" (1–512), "environment"? (≤ 256), "origins" (1–50),
"rate_limit_per_minute"? (default 6000, 60–10000000), "sample_rate"? (default 1, 0 < x ≤ 1),
"analytics_mode"? (off, sessions or visitors; default visitors)}`. On
`PUT`, an omitted `analytics_mode` keeps the current value ([analytics.md](analytics.md) §1.1).

`201 {"browser_key": {…}, "key": "olb_…"}`. Unlike other credentials, the value is not only returned here: the read above returns it too.

`origins` are the origins the key may be used from, as the browser sends them: exact
(`https://app.example.com`, port included when it is not the scheme default) or a subdomain wildcard
(`https://*.example.com`, covering any subdomain depth). An **empty list is refused** (`400`): a key without
an allowlist accepts data from any website, and a blank field must not be the unsafe setting. `*` is refused
for the same reason. The value is always generated; browser keys cannot be imported.

### `PUT /api/v1/browser-keys/{id}`
Full replacement of the same fields → `200`. A revoked key is never edited back into service (`404`): its
value may still be cached in browsers that loaded the old page.

### `DELETE /api/v1/browser-keys/{id}`
Revokes → `204` (idempotent). Ingest pods keep accepting the key for up to `OPENLOG_AUTH_CACHE_TTL`
(default 60 s), and pages already loaded keep sending it until they are reloaded. The value stays
permanently unusable.

## Source maps

Documents that un-minify the stacks of browser applications ([rum.md](rum.md) §8). PostgreSQL auth mode
only, and only when `OPENLOG_SOURCE_MAPS_ENABLED` is on; otherwise these answer `404`. Reads need a member
(API keys allowed); uploading and deleting need a **signed-in** admin or owner.

**A map is keyed by the bundle file name, not by a release.** A RUM span carries no build identifier — the
ingest rebuilds the resource from an allowlist that has no `service.version`, and the browser key has no
such field ([rum.md](rum.md) §3.3). What a stack does carry is the content hash inside the file name
(`main.3f2a1b9c.js`), which identifies one build exactly; the error fingerprint strips it from the group key
so groups stay stable across deploys, but it survives verbatim in the stored stack. So a deploy uploads its
maps under the new hashed names, and nothing has to be told which release is current.

Symbolication happens **at read time**, in `GET /api/v1/apm/services/{service}/errors/{group_id}`:
`apm_error_groups` is a materialized view with no update path, so a resolved stack is never written back.
A frame resolves or it does not; an application with no maps, a map storage cannot return, or a frame from a
third-party bundle each leave that line exactly as it arrived.

### `GET /api/v1/source-maps`
`{"source_maps": [{"id", "app", "script", "size_bytes", "sha256", "created_by_email", "created_at",
"updated_at"}]}`, newest first. The document itself is never served back.

### `POST /api/v1/source-maps?app=&script=`
The **raw source map document as the body** (`Content-Type` is not inspected), at most 32 MiB. This is the
only endpoint in the product that takes a binary body: base64 inside JSON would cost a third more bytes for
a file a build produced.

`app` is the browser application (the browser key's `service_name`, 1–512). `script` is the generated file
name as a stack frame carries it — `main.3f2a1b9c.js`, no directory, query string or fragment; a path is
refused (`400`) rather than trimmed, because uploading `assets/main.js` and matching `main.js` later would
look like it worked.

`201 {"source_map": {…}}`. Uploading a script again **replaces** the map held for it, keeping the same id.
The document is parsed before it is stored: a map that is not Source Map v3, that uses `sections` (index
maps), or that decodes to no mappings is refused (`400`) while the person uploading can still fix it.

### `DELETE /api/v1/source-maps/{id}`
`204`, or `404` when the organization has no such map. Removes the row and the stored document.

## Crash symbols

What turns the stack of a mobile crash back into source ([mobile-crash.md](mobile-crash.md) §3). Unlike source maps these take an API
key, because the caller is a build machine. They share source maps' storage and `OPENLOG_SOURCE_MAPS_ENABLED`.

### `GET /api/v1/symbols`
Member and higher. `{"symbols": [{"id", "app", "kind", "key", "size_bytes", "sha256", "created_at", "updated_at"}]}`, newest first.

### `POST /api/v1/symbols?app=&kind=&key=`
Admin or owner. The body is the file: an R8 mapping with `kind=r8` and the version as `key`, or a table made by `openlog-symbols` with
`kind=native` and the image id as `key`, gzip allowed, at most 128 MiB. It is parsed before it is stored, and one that can't be read,
or has no functions, is `400`. Uploading again for the same key replaces the file and keeps the id. `201 {"symbol": {…}}`. Audit
`symbols.upload`.

### `DELETE /api/v1/symbols/{id}`
Admin or owner. `204`, or `404` when the organization has no such file. Audit `symbols.delete`.

## API keys

### `GET /api/v1/api-keys`
`{"api_keys": [{"id", "name", "prefix": "ola_…", "role": "viewer", "scope": "read", "created_by_user_id", "created_by_email", "created_at", "last_used_at", "expires_at", "revoked_at"}]}`
`role` is what the key may do (`viewer`, `member`, `admin`, `findings_writer`, `scanner`, `security_reader` or `build_writer`; [Roles](#roles), D-133). `scope` is derived from it
and kept for older clients: `read` for a `viewer` or `security_reader` key, `write` for the others.

### `POST /api/v1/api-keys` `{"name", "role"?, "expires_at"?}`
`201 {"api_key": {…}, "key": "ola_…"}` — **shown once**. `expires_at` (optional) must be in the future.
`role` is `viewer` (the default when it is absent, so older clients keep creating read-only keys), `member`,
`admin`, `findings_writer` (sends scanner results and DMARC reports and does nothing else, [security.md](security.md) §3), `scanner` (for `openlog-scanner` only, [scanner.md](scanner.md) §1), `security_reader` (reads what a viewer reads and the security findings, changes nothing; [security.md](security.md) §3) or `build_writer` (says what a CI built and does nothing else, [program-origin.md](program-origin.md) §2); anything else →
`400 invalid_argument` ("role must be one of viewer, member, admin, findings_writer, scanner, security_reader, build_writer"). A key above
`viewer` needs an admin or owner, and nobody creates a key more capable than their own role
(`403 permission_denied`). Audit `api_key.create` carries `details.role`.

### `DELETE /api/v1/api-keys/{id}`
Revokes → `204`; effective immediately.

## Sessions and audit log

### `GET /api/v1/sessions` · `DELETE /api/v1/sessions/{id}`
The caller's active sessions: `{"sessions": [{"id", "created_at", "last_seen_at", "expires_at", "ip", "user_agent", "current"}]}`.
Revoking the current session also clears the cookie.

### `GET /api/v1/audit-log?limit=&actor=&action=&from=&to=&cursor=`
Newest first (default 100, max 500): `{"events": [{"id", "actor_email", "actor_api_key": {"id", "name"} | null, "action", "target_type", "target_id", "details", "ip", "created_at"}], "next_cursor": "…" | null}`.
A change made with an API key has an empty `actor_email` and names the key in `actor_api_key` (no user is
invented for it; `actor_user_id` is NULL in the database, D-133); for a signed-in user `actor_api_key` is `null`.
`actor`: case-insensitive substring of the actor e-mail or of the key name; `action`: prefix (`member.` or `member.remove`);
`from` (inclusive) / `to` (exclusive): RFC3339 or unix ms; `cursor`: `next_cursor` of the previous page with the same
filters (`null` when the page was not full). Invalid values → `400`. Settings → Audit log in the web UI.
Actions: see [postgres.md](postgres.md#audit_log).

## Single sign-on

OIDC and SAML 2.0 sign-in per organization (D-077, D-088, D-089; operations guide [sso.md](../operations/sso.md), code
`internal/sso`). Postgres auth mode, `OPENLOG_SSO_ENABLED=true` (default) and `OPENLOG_PUBLIC_URL` required;
`GET /auth/config` reports `sso_enabled`.

**Model.** An organization has up to 10 connections (`oidc` or `saml`) and claims e-mail domains. The oldest connection
is the **default connection**; a verified domain routes sign-ins to its `connection_id` (`PUT /sso/domains/{id}`) or,
when unset, to the default connection, and a connection accepts only identities of the domains routed to it. A domain is
verified by a DNS TXT record `_openlog-verification.<domain>` = `openlog-domain-verification=<token>` or by a link
e-mailed to `admin|administrator|hostmaster|postmaster|webmaster@<domain>`; a verified domain belongs to one
organization. **Only identities whose e-mail address is in a verified domain of the connection's organization are
accepted** (sign-in, test and SCIM), so an organization admin's IdP cannot sign in as another company's user.

**Sign-in.** `POST /auth/sso/start` sets a per-sign-in binding cookie (`openlog_sso_<12 hex>`, HttpOnly,
SameSite=Lax, Path=/api/v1/sso, 10 min; the server stores only its SHA-256) and returns the IdP URL.
- OIDC: authorization code flow with PKCE S256, `state` (single use, 10 min) and `nonce`; discovery must match the
  issuer; ID token signature with the provider's JWKS (cached, refetched hourly and on an unknown `kid`), algorithms
  RS/PS/ES256–512 and EdDSA only, `aud` contains the client ID (`azp` required with several audiences), `exp`
  and `iat` with `OPENLOG_SSO_CLOCK_SKEW`. `email_verified=true` is required unless the connection turns it off.
  E-mail/groups missing from the ID token are read from UserInfo (same `sub`). IdP-initiated OIDC is not supported.
- SAML: HTTP-Redirect AuthnRequest (optionally signed), response at the ACS by HTTP-POST. Before signature checks the
  document must be a single `samlp:Response` without DTD with exactly one `Assertion`/`EncryptedAssertion` anywhere
  (XML signature wrapping). The response or the assertion must carry exactly one enveloped signature by an IdP
  metadata certificate (RSA/ECDSA SHA-256/384/512; SHA-1 refused; crewjam/saml + goxmldsig, validated element =
  parsed element). Required: issuer = IdP entity ID, `Destination`/`Recipient` = ACS URL, an `AudienceRestriction`
  with the SP entity ID, a bearer `SubjectConfirmation`, an `AuthnStatement`, `InResponseTo` = the outstanding
  request (SP-initiated), time conditions with the clock skew. Assertion IDs are stored until they expire (replay →
  `replay`). The ACS stores the verified identity on the sign-in and redirects (303) to
  `GET /sso/saml/complete?state=`, which requires the binding cookie (a cross-site POST does not carry SameSite
  cookies). IdP-initiated responses (no `InResponseTo`) are accepted only when the connection allows it; their
  RelayState must be one of `relay_state_allowlist` (else `/`).
- Completion: JIT creates the user (no password, e-mail verified) and the membership with the mapped role or
  `default_role` unless JIT is off (`not_member`) or SCIM deactivated the user (`deprovisioned`). With role mappings
  and a groups claim/attribute, non-owner roles are synchronized at every sign-in. The session is created like a
  password session plus `auth_method` (`oidc`/`saml`), the organization and the connection; its lifetime is the
  minimum of `OPENLOG_SESSION_TTL` and `session_max_age_seconds`.
- Every step answers `303`: to the UI path of the sign-in (`redirect`, relative, never `/api/…`), or to
  `/login?sso_error=<code>` with `expired`, `invalid_request`, `idp_error`, `invalid_response`, `replay`, `disabled`,
  `email_missing`, `email_not_verified`, `domain_not_verified`, `not_member`, `deprovisioned`, `account_disabled`,
  `unavailable`. Test sign-ins return to `/settings/sso?sso_test=ok|failed`. `Referrer-Policy: no-referrer`.

### Single sign-on on a device

The mobile app signs in at the identity provider in the phone's own browser (`ASWebAuthenticationSession`, Custom Tabs) and comes back with a code that only this app can use (D-202, code `internal/sso/device.go`):

1. The app makes a random secret, the `code_verifier`, keeps it in memory, and sends its SHA-256 with the e-mail address: `POST /auth/sso/device/start`. The answer is an address of this server with a ticket (once, 2 min).
2. The browser opens it (`GET /sso/device/begin`). From there it is an ordinary sign-in: the binding cookie, the state, the identity provider and every check above.
3. Instead of a session the browser gets a page: this device wants to sign in, as whom, in which organization. **Continue** leads to `openlog://sso?code=…` (once, 2 min), **Cancel** and failures to `openlog://sso?error=<code>` with the codes below or `cancelled`.
4. The app sends the code and the `code_verifier` to `POST /auth/sso/device` and gets its `olm_` token in the answer.

**Why a scheme of its own is enough.** Any app can register `openlog://`, and no app can claim the https address of a server that it has never heard of. So the redirect is taken to be readable: it carries no session, the code is worth nothing without the
secret, and one wrong secret uses it up. Another app that starts a sign-in of its own, hoping that the browser is still signed in, gets as far as the page that asks the person (RFC 8252 §8.6). The redirect is fixed in the code, and no request can change it.
Neither the address nor the secret nor a token is in any URL.

At the exchange the server looks again: the connection is enabled and unchanged, the account is not disabled and still a member. The session belongs to the connection like one in a browser: it ends when the connection is disabled, after the maximum session
age, and with a logout at the identity provider. Its lifetime is the minimum of `OPENLOG_DEVICE_SESSION_TTL` and `session_max_age_seconds`. `POST /auth/sso/logout` from a device brings the browser to `GET /sso/device/signed-out`, which leads back to the app; a provider that only takes a
form (`post`) cannot be opened from an app, which then says that the session there may still be open. Enforcement holds for `POST /auth/device` as for `/auth/login`.

**Sessions.** On every request an SSO session may act only in its organization (other `X-Openlog-Org-Id` → `403`),
only while the connection that created it still exists and is enabled (else `401`), and only until the maximum
session age (`401`). `POST /auth/logout` is local; single logout ends the IdP session as well.

**Single logout (D-088).** The IdP session of every SSO session is recorded at sign-in (SAML NameID, format,
qualifiers and `SessionIndex`; OIDC `sub`, `sid` and the ID token sealed like client secrets); a sign-in fails
(`unavailable`) when it cannot be recorded. `POST /auth/sso/logout` ("Sign out everywhere") revokes the caller's
session and the user's other sessions of the same connection first, clears the cookie, and returns where the browser
ends the IdP session:
- SAML (IdP metadata with a `SingleLogoutService`): a `LogoutRequest` (NameID, SessionIndex) signed with the SP key —
  HTTP-Redirect binding with a RSA-SHA256 query signature (`redirect_url`) or HTTP-POST with an enveloped signature
  (`post`). The IdP answers at `/sso/saml/{connection_id}/slo`; the `LogoutResponse` must be signed by an IdP
  metadata certificate, with issuer = IdP entity ID, `Destination` (when present) = SLO URL, a current `IssueInstant`
  and `InResponseTo` = the request (RelayState is a single-use state, `OPENLOG_SSO_LOGIN_TTL`) →
  `303 <redirect>?sso_logout=ok`, otherwise `?sso_logout=partial`.
- IdP-initiated: a `LogoutRequest` at `/sso/saml/{connection_id}/slo` (either binding) must be signed (query signature
  with RSA/ECDSA SHA-256/384/512, or exactly one enveloped signature; SHA-1 refused), come from the IdP entity ID with
  `Destination` = SLO URL, `IssueInstant` within 5 min plus clock skew and `NotOnOrAfter` not passed; its ID is kept in
  the replay cache (`replay`). It carries a `NameID` or an `EncryptedID` (decrypted with the SP key). The connection's
  active sessions with that NameID — restricted to the named `SessionIndex` values when the IdP sends any — are
  revoked, and a `LogoutResponse` signed with the SP key (`Success`, or `Responder` when a revocation failed) goes to the
  IdP's SingleLogoutService (`303` for HTTP-Redirect, an auto-submitting form with a hash-pinned
  `Content-Security-Policy` for HTTP-POST). Invalid requests end at `/login?sso_error=invalid_request` without a
  response and without revoking anything.
- OIDC (discovery with `end_session_endpoint`): `redirect_url` = the end session endpoint with `id_token_hint`,
  `client_id`, `post_logout_redirect_uri` = `/api/v1/sso/oidc/logout/callback` (register it at the IdP) and `state`;
  the callback sends the browser to `<redirect>?sso_logout=ok`.
- `redirect` must be `/login` or one of the connection's `logout_redirect_allowlist` paths (else `/login`). Without an
  IdP logout endpoint only the openlog sessions end (`redirect_url` and `post` null).

**Logout from the identity provider without the browser round trip (D-098).** Per connection (URIs in
`service_provider` of the addressed connection; refused requests are audited as `sso.logout_failed` and limited to 60
per client address per 10 min, valid ones are audited as `sso.logout` with `via`):
- SAML SOAP binding `POST /sso/saml/{connection_id}/slo/soap` (also in the SP metadata): a SOAP 1.1 envelope with
  exactly one `LogoutRequest` with one enveloped signature, checked like the front-channel request above (`Destination`
  optional: the SOAP or the SLO URL); answer `200` with a signed `LogoutResponse` in the SOAP body, else a `500` SOAP
  fault without details (`via` `idp_soap`).
- OIDC Back-Channel Logout 1.0 `POST /sso/oidc/{connection_id}/backchannel-logout` (form `logout_token`): a JWT
  signed with a key of the provider's JWKS (asymmetric algorithms), `iss` = issuer, `aud` ∋ client ID, `iat` within
  5 min plus clock skew, `exp` (when present) not passed, `events` with
  `http://schemas.openid.net/event/backchannel-logout`, no `nonce`, a `jti` (replay cache, `oidc-logout:<jti>`) and
  `sub` and/or `sid`. With `sid` the sessions of that IdP session end (and of `sub` when both are given), with `sub`
  only every session of the subject on the connection → `200`; refused → `400 {"error": "invalid_request",
  "error_description"}`; `503 temporarily_unavailable` when sessions could not be ended (`via` `oidc_backchannel`).
- OIDC Front-Channel Logout 1.0 `GET /sso/oidc/{connection_id}/frontchannel-logout?iss=…&sid=…` (register it with
  "session required"): `iss` must be the issuer and `sid` is required (the `SameSite=Strict` session cookie never
  reaches the provider's iframe); the sessions of `sid` end. An empty HTML page with `Cache-Control: no-cache,
  no-store` and `Content-Security-Policy … frame-ancestors <issuer origin>` (no `X-Frame-Options`); `400` without
  `iss`/`sid` or with another issuer (`via` `oidc_frontchannel`).

**IdP metadata trust (D-098).** Saving a SAML connection with `idp_metadata_url` needs a trust decision: metadata
signed by `metadata_signing_certificate_pem` (omitted: the pinned certificates of an unchanged URL; signed metadata
without a certificate pins its signer — compare `saml.metadata_signing_certificates`), or `allow_unsigned_metadata`
for unsigned metadata (else `400`). Signed metadata must carry exactly one enveloped signature on its root
(`EntityDescriptor`/`EntitiesDescriptor` with an `ID`, reference `#ID`, RSA/ECDSA SHA-256+, a pinned certificate valid
now), so wrapped or altered documents are refused.

**Claimed domains (D-089).** An address whose verified domain routes to an **enabled** connection does not create
password accounts: `POST /auth/signup` answers `409 failed_precondition` ("… uses single sign-on of the organization
…"; `/auth/sso/discover` names it), and `POST /invitations/accept` answers the same `409` for invitations of that
organization and — unless the connection has `allow_external_invitations` (default true) — of other organizations.
`POST /invitations/lookup` returns `sso` (`required`, `organization_name`, `connection_name`, `protocol`,
`same_organization`) so the UI offers "Continue with SSO" instead of the password form. An SSO sign-in accepts a
pending invitation of the connection's organization with the invited role (also with JIT off).

**Background refresh (D-088).** The api leader re-fetches, per enabled connection, the OIDC discovery document and JWKS
every 30 min (stored in `sso_connections.idp_cache` and used by every pod for up to an hour, unknown key ids still fetch
the JWKS) and the SAML metadata of `idp_metadata_url` at half its `cacheDuration`/remaining `validUntil` (15 min –
24 h, default 6 h). Changed metadata with the same entity ID replaces the stored copy without a new `config_version`
(audit `sso.connection.metadata_refresh`) only when it is signed by a pinned metadata signing certificate; unsigned
metadata with other signing certificates or endpoints, or metadata signed by a certificate that is not pinned, fails
the refresh and is kept as `saml.pending_metadata` (`reason` `changed`/`signer_changed`, audit
`sso.connection.metadata_pending`) until an administrator confirms it with `POST /sso/connections/{id}/metadata/accept`
(audit `sso.connection.metadata_accept`; a new signer is pinned). An invalid or missing signature on metadata with a
pinned certificate, a changed entity ID, expired metadata or an expired signing certificate fails the refresh. Failures back off 5 min → 1 h. `connection.health` reports `ok`, `warning` (1–2 failures, certificate
expiring within 30 days, metadata valid for less than 7 days), `error` (3 failures, expired certificate) or `unknown`.
Metrics: `openlog_sso_idp_refresh_total{protocol,result}`, `openlog_sso_idp_refresh_duration_seconds{protocol}`,
`openlog_sso_idp_refresh_failing_connections`.

**Enforcement.** Enforcement is a setting of a connection and applies to members whose verified e-mail domain routes to
it. With `enforce`, password sessions of those members cannot act in the organization (`403 permission_denied` "this organization requires single sign-on"), except break-glass owners
(owners listed in the connection's `break_glass_user_ids`). `POST /auth/login` with a correct password answers the same `403` when
every organization of the user requires SSO (a user in another organization still signs in, without access to the
enforcing one). Turning enforcement on (owner) requires an enabled connection whose current `config_version`
passed a test sign-in, a verified domain routed to it, at least one break-glass owner, and that the caller keeps access
(break-glass owner or SSO session of this connection) → else `409`. While enforced the connection cannot be
disabled or deleted, and its last verified domain can be neither removed nor routed elsewhere (`409`).

| Endpoint | Who | Notes |
|---|---|---|
| `POST /auth/sso/discover` `{"email"}` | public | `{"sso", "organization_name", "connection_name", "protocol", "enforced"}` of the routed connection; reveals only whether a domain uses SSO. 60 per IP per 10 min |
| `POST /auth/sso/start` `{"email", "redirect"?}` | public | `{"redirect_url"}` + binding cookie; `404` without an enabled connection for the domain; `503` IdP unreachable. 30 per IP per 10 min |
| `POST /auth/sso/device/start` `{"email", "code_challenge", "device_name"}` | public | `{"url", "expires_at"}`; `404` without an enabled connection for the domain. Shares the limit of `/auth/sso/start` |
| `GET /sso/device/begin?ticket=` · `GET /sso/device/signed-out` | public | For the phone's browser: `303` to the identity provider, or a page that leads back to the app |
| `POST /auth/sso/device` `{"code", "code_verifier"}` | public | `201` as `POST /auth/device`; `401` for a code that is unknown, used or expired, or a wrong verifier. 30 per IP per 10 min |
| `GET /sso/oidc/callback` · `POST /sso/saml/{connection_id}/acs` · `GET /sso/saml/complete` | public | See above; `303`, or the page of a sign-in on a device |
| `GET /sso/saml/{connection_id}/metadata` | public | SP metadata (`application/samlmetadata+xml`); the URL is the SP entity ID. Lists the ACS, the SLO service (both bindings), the signing certificate and the accepted encryption algorithms |
| `GET\|POST /sso/saml/{connection_id}/slo` · `GET /sso/oidc/logout/callback` | public | Single logout, see above; `303` or an HTML form |
| `POST /sso/saml/{connection_id}/slo/soap` · `POST /sso/oidc/{connection_id}/backchannel-logout` · `GET /sso/oidc/{connection_id}/frontchannel-logout` | public (identity provider) | Logout from the IdP, see above (D-098) |
| `GET /auth/sso/session` | signed-in user | `{"sso", "protocol", "connection_id", "connection_name", "idp_logout"}` |
| `POST /auth/sso/logout` `{"redirect"?}` | signed-in user | `{"protocol", "redirect_url", "post": {"url", "fields"}\|null, "revoked_sessions"}`; clears the session cookie |
| `GET /sso/connections` · `POST /sso/connections` `SSOConnectionInput` | admin, owner | SSOState `{"available", "secrets_encrypted", "scim_enabled", "email_verification_available", "domain_email_local_parts", "service_provider": {"oidc_redirect_uri", "oidc_post_logout_redirect_uri", "oidc_backchannel_logout_uri", "oidc_frontchannel_logout_uri", "scim_base_url", "saml_entity_id", "saml_acs_url", "saml_slo_url", "saml_slo_soap_url", "saml_metadata_url", "saml_certificate_pem"}, "connection": SSOConnection\|null, "connections": [SSOConnection]}`; `POST` → `201` with the new connection; ≤ 10 per organization |
| `GET\|PUT\|DELETE /sso/connections/{id}` · `POST /sso/connections/{id}/test` · `POST /sso/connections/{id}/test/start` · `PUT /sso/connections/{id}/enforcement` · `GET\|PUT /sso/connections/{id}/role-mappings` | admin, owner (enforcement: owner) | As the single-connection endpoints below, for one connection; `service_provider` holds its SAML values. `DELETE` ends its sessions and routes its domains to the default connection |
| `POST /sso/connections/{id}/refresh` | admin, owner | Refresh now; SSOState with the new `health`; 30 per connection per 10 min |
| `POST /sso/connections/{id}/metadata/accept` `{"digest"}` | admin, owner | Confirms `saml.pending_metadata` (the metadata is fetched again and must still carry that change); SSOState; `409` without that pending change; shares the refresh limit |
| `GET /sso/connection` · `PUT /sso/connection` · `DELETE /sso/connection` | admin, owner | Single-connection API (D-077) on the **default** connection; `PUT` creates it when there is none. `client_secret` omitted = keep, `""` = remove; SAML metadata is fetched from `idp_metadata_url` now (or pasted `idp_metadata_xml`); each save increments `config_version`. SSOConnection adds `default`, `logout_redirect_allowlist`, `allow_external_invitations`, `saml.idp_slo_url`, `saml.metadata_signing_certificates` (fingerprints), `saml.allow_unsigned_metadata`, `saml.pending_metadata` and `health`; SSOConnectionInput `saml.metadata_signing_certificate_pem` and `saml.allow_unsigned_metadata` (D-098) |
| `POST /sso/connection/test` | admin, owner | Server-side checks `{"ok", "checks": [{"name", "ok", "message"}]}` |
| `POST /sso/connection/test/start` | admin, owner | `{"redirect_url"}`; a real sign-in at the IdP that only records `last_test` (email, groups, resulting role) |
| `PUT /sso/enforcement` `{"enforce", "break_glass_user_ids"}` | owner | Safeguards above |
| `GET /sso/role-mappings` · `PUT /sso/role-mappings` `{"mappings": [{"group", "role"}]}` | admin, owner | Organization-wide mappings (SCIM, and sign-ins through connections without own mappings); `{"mappings", "connection_id"}`; `role` ∈ admin, member, viewer; ≤ 200; highest matching role wins |
| `GET /sso/domains` · `POST /sso/domains` `{"domain"}` · `PUT /sso/domains/{id}` `{"connection_id"}` · `DELETE /sso/domains/{id}` | admin, owner | ≤ 20 per organization; adding needs a confirmed e-mail address; `connection_id` null = default connection |
| `POST /sso/domains/{id}/verify` `{"method": "dns_txt"\|"email", "email_local_part"?}` | admin, owner | `409` when the TXT record is missing or another organization verified the domain; e-mail: 5 per domain per 10 min, link valid 24 h |
| `POST /sso/domains/verify-email` `{"token"}` | public | Token of the link `/sso/verify-domain#token=oldv_…` |
| `GET /scim/tokens` · `POST /scim/tokens` `{"name", "expires_at"?}` · `DELETE /scim/tokens/{id}` | admin, owner | `POST` returns `{"token", "secret"}` once (`ols_` + 48 hex); ≤ 20 active |

Audit actions: `sso.connection.create|update|delete|test|test_start|test_login|refresh|metadata_refresh|metadata_pending|metadata_accept`,
`sso.enforcement.update`, `sso.role_mappings.update`, `sso.domain.add|verify|remove|assign|verification_email`,
`sso.login`, `sso.login_failed` (reason), `sso.logout` (`via` `user`/`idp`/`idp_soap`/`oidc_backchannel`/`oidc_frontchannel`, revoked sessions), `sso.logout_complete`,
`sso.logout_failed`, `user.login_refused` (password sign-in refused by enforcement), `invitation.accept` with `via`
`sso`, `member.add` / `member.role_change` with `via` `sso_jit`, `sso_groups`, `scim`, `scim_groups`, and the SCIM
actions below.

## SCIM

SCIM 2.0 provisioning (RFC 7643/7644 subset, D-078, code `internal/scim`) at **`/api/scim/v2`** with
`Authorization: Bearer ols_…` (a SCIM token authenticates only these paths; API keys and sessions do not).
`OPENLOG_SCIM_ENABLED=true` (default). Responses are `application/scim+json`; errors use the SCIM error schema
(`status`, `scimType` `invalidFilter`, `invalidValue`, `invalidSyntax`, `invalidPath`, `noTarget`, `uniqueness`,
`mutability`, `tooMany`).

| Resource | Operations |
|---|---|
| `/ServiceProviderConfig`, `/ResourceTypes`, `/Schemas` | GET (patch and filter supported; no bulk, sort, ETag, password change) |
| `/Users` | GET (`filter=userName eq "…"` \| `externalId eq "…"`, `startIndex`, `count` ≤ 500), POST |
| `/Users/{id}` | GET, PUT, PATCH (`add`/`replace`/`remove`; paths `active`, `userName`, `externalId`, `displayName`, `name`, `name.givenName`, `name.familyName`, `emails`, `emails[primary eq true].value`, `emails[type eq "work"].value`; path-less object; other attributes accepted and ignored), DELETE |
| `/Groups` | GET (`filter=displayName eq "…"` \| `externalId eq "…"`, `excludedAttributes=members`), POST |
| `/Groups/{id}` | GET, PUT, PATCH (`displayName`, `externalId`, `members` add/replace/remove, `members[value eq "<id>"]` remove), DELETE |

Semantics: a SCIM user is the organization's membership of the openlog account with the primary e-mail (or
`userName`), which must be in a **verified domain** of the organization (`400 invalidValue` otherwise); the `id` is
the openlog user id. Creating an active user adds the membership (creating the account when the address is new,
role from SCIM groups or the connection's `default_role`, viewer without a connection). `active=false` (also the
strings `"False"`) or DELETE removes the membership immediately, revokes the user's SSO sessions bound to the
organization and the API keys they created in it; other sessions lose the organization on their next request. A
deactivated user is not re-added by JIT sign-in. Owners cannot be deactivated or deleted (`400 mutability`) and
their role is never changed. **E-mail change (D-089):** the primary (or first) address of `emails` in a PUT or PATCH —
or a changed `userName` when the previous `userName` was the account's address — becomes the openlog account's
address when it is valid (`400 invalidValue`), in a verified domain of the organization (`400 invalidValue`), not used
by another account (`409 uniqueness`), the current address is in a verified domain of the organization and the user
is not an owner (`400 mutability`); audit `scim.user.email_change` (`from`, `to`). Group members must be
provisioned users; group changes recompute the members' roles through the role mappings.
Audit actions: `scim.user.create|update|activate|deactivate|delete|email_change`, `scim.group.create|update|delete`
(actor `scim:<token name>`), `scim.token.create|revoke`.

## Version

### `GET /api/v1/version` (any authenticated principal, both auth modes)
`{"version", "commit", "date", "latest_available": {"version", "notes_url", "checked_at"} | null,
"update_check": "enabled|disabled|failed", "updater": {…} | null}`. `latest_available` is the newest verified
release of `OPENLOG_UPDATE_CHANNEL` when it is newer than the answering pod. `updater` is the status document of
`openlog-updater` (`engine`, `mode`, `state`: `off|error|up_to_date|available|waiting_for_maintenance_window|updating|succeeded|failed|rolled_back|rollback_failed`,
`current_version`, `target_version`, `steps[]`, `failed_versions[]`, `history[]`, …; see openapi `UpdaterStatus`).
`updater.message` is English; for fixed messages `updater.message_code` (`mode_off`, `update_available`,
`update_available_notify`, `waiting_for_window`, `updated`, `rolled_back`, `rollback_failed`, `failed_before_change`,
`up_to_date_newest`, `up_to_date_no_eligible`) and `updater.message_params` (strings: `version`, `from`, `to`,
`channel`, `details`) let clients translate it; both are absent in documents of older updaters and for free text
(clients show `message` then). `update_requests.latest` carries the same `message_code`/`message_params` when its
`message` is a fixed updater message (plus `error` for an appended English error).
`update_requests` (null in static mode): `{"can_request", "updater_listening", "updater_polled_at", "latest": UpdateRequest | null}`;
`can_request` = the caller may use the two endpoints below; `latest.requested_by_email` only when `can_request`.
`updater.notices[]` may carry `updater_outdated` / `updater_outdated_bundle` / `updater_outdated_kubernetes`
`{updater_version, running_version}` and `updater_self_update_failed` `{version, reason}` (D-120); `updater.updater_version`
is the updater's own version, `updater.self_update` its last self-update attempt. For a document without `updater_version`
(an updater older than 0.1.26) the api itself adds `updater_outdated` (Compose) or `updater_outdated_kubernetes` with
`updater_version: "< <running version>"`.
`updater.maintenance_window` (D-121) is the updater's `OPENLOG_UPDATER_MAINTENANCE_WINDOW`:
`{"spec": "sat,sun 02:00-05:00; mon-fri 03:00-04:00", "windows": [MaintenanceWindow], "open_now": false, "next_open_at": "2026-09-19T02:00:00Z"}`
(UTC; normalized `spec`, `""` = any time with `open_now: true`; `next_open_at` absent without windows or when they never
close). The api re-evaluates `open_now`/`next_open_at` at answer time; the field is absent in documents of older updaters.
On Kubernetes the chart's CronJob schedule decides when the updater runs.
Every API response (including errors and the UI) carries `X-Openlog-Version`.

### `POST /api/v1/version/check` (admin, owner; postgres auth mode)
"Check now": queues an update request `action=check` for `openlog-updater` and runs the api release check
immediately (`OPENLOG_UPDATE_CHECK=enabled`), then returns `200` with the `GET /version` body. At most one check
request per 30 s for the whole installation: `429 resource_exhausted` with `Retry-After` (seconds). Audit
`update.check_requested` (target `update_request`). API keys and lower roles → `403`. With
`OPENLOG_SIGNUP_ENABLED=true` organization admins and owners are not server operators: only superadmins (session users
with a verified e-mail in `OPENLOG_SUPERADMIN_EMAILS`) may call it, whatever their role in the current organization;
everyone else → `403`. Audit details of a superadmin request carry `"superadmin": true`.

### `POST /api/v1/version/update` `{"target_version", "ignore_maintenance_window"?: false}` (admin, owner)
"Update now": `202` with the queued `UpdateRequest` `{"id", "action": "apply", "target_version",
"ignore_maintenance_window", "state": "pending|running|done|failed|expired", "message", "requested_by_email",
"requested_at", "picked_at", "finished_at"}`. The updater installs the release also in `notify` mode, only when it
still selects `target_version`, and outside its maintenance window only with `ignore_maintenance_window: true`
(releases-updates.md §5.1). `400` invalid version; `409 failed_precondition` when the version is not newer than the
answering pod, no updater reports, `OPENLOG_UPDATER_MODE=off`, an update is running or an apply request is already
open; `429` within 30 s of the previous apply request. Audit `update.apply_requested` (`details.from`, `to`,
`ignore_maintenance_window`, `engine`). Progress: poll `GET /version` (`update_requests.latest`, `updater.state`,
`updater.steps`); the Compose updater picks requests up within `OPENLOG_UPDATER_REQUEST_POLL` (10 s), the Kubernetes
CronJob at its next run.

## Installation

Settings of the server itself (D-168, [server-health.md](../operations/server-health.md)). Allowed for who may use "Update now" (above). On a device the same
people read without a proof and change after a [step-up](#step-up-on-a-device); a `PATCH` with `backup.s3` or `backup.recipients`, which decides who gets a copy of every account, asks each time. Older
servers answer `404`, and those before D-201 refuse changes to every device.

### `GET /api/v1/installation/settings` · `PATCH /api/v1/installation/settings`
`{"can_manage", "secrets_available", "signup": {"open", "allowed"}, "heartbeat", "notices", "backup", "updater": {…} | null}` (openapi `InstallationSettings`). Every value has a source:
`default`, `console` or `environment`. The heartbeat address and the S3 secret key are write-only: the answer has `heartbeat.host` and
`backup.s3.secret_set`. `PATCH` changes what is in the body: `heartbeat_url` (`""` removes it), `signup_open` (`false` closes sign-up, `true`
opens it again and needs `OPENLOG_SIGNUP_ENABLED=true`), `notices.channel_ids` (channels of the current
organization, which is then the one that is told), `backup.{enabled, at, keep_days, s3}` (`s3: null` removes the copy; a changed address or access key needs
`secret_access_key` again), `backup.{recipients, restore_test, security_logs}` (D-188: public keys of age, `[]` = not encrypted; a private key is refused, and `409` while the `openlog-updater` that runs cannot encrypt), `updater.{interval, maintenance_window}`. `400` for an invalid value; `409 failed_precondition` when the environment sets the
value, `OPENLOG_SECRETS_KEY` is missing, or no updater reads the setting. Audit `installation_settings.update`.

Access follows "Update now" above, with one addition: on a server with more than one organization only superadmins may read or change these settings, also when
sign-up is not enabled. A backup holds the data of every organization, so the admin of one does not decide where it goes.

### `POST /api/v1/installation/heartbeat/test`
Requests the address once: `{"ok", "error", "problem"}`; `problem` says why the regular requests are held back. `409` without an address. Audit
`installation.heartbeat_tested`.

### `POST /api/v1/installation/backup/run`
`202` with `{"state": "pending", …}`; the result appears as `backup.last_request`. `409` when no Compose `openlog-updater` polls, `429` within 30 s of the last
one. Audit `installation.backup_requested`.

### `POST /api/v1/installation/backup/test` · `POST /api/v1/installation/backup/key`
`test` is `backup/run` with a restore into a throw-away database afterwards; the result is in `backup.last_request` and `backup.restore_test`. Audit `installation.restore_test_requested`.
`key` answers a new pair `{"public_key", "private_key", "key_file"}` that nothing stores, and changes no setting. Audit `installation.backup_key_created`, with the public key.

## Onboarding

### `GET /api/v1/onboarding` (any principal with an organization, both auth modes)
Inputs of the web UI's **Add data** page (`/add-data`), which builds copy-paste install commands in the browser.
`200` with `Cache-Control: no-store`; `401` unauthenticated, `403` without an organization. No secrets: license key values
are only returned once by `POST /api/v1/license-keys`, and a key the user pastes into the page never reaches the server.

```json
{"ui_url": {"url": "https://openlog.example.com", "source": "configured"},
 "otlp_http": {"url": "https://openlog.example.com:4318", "source": "derived_public_url"},
 "otlp_grpc": {"url": "https://openlog.example.com:4317", "source": "derived_public_url"},
 "server_version": "0.9.1", "agent_version": "0.9.2", "release_channel": "stable",
 "cors_enabled": false, "cors_allowed_origins": [], "auth_mode": "postgres",
 "organization": {"id": "…", "tenant_id": "default", "name": "Default"}, "role": "admin",
 "features": {"license_keys": true, "can_create_license_keys": true, "can_list_license_keys": true,
              "fleet_php_install": true, "tail_sampling": false},
 "agent_packages": {
   "node": {"name": "openlog-node", "version": "0.9.2", "registry": "missing",
            "registry_url": "https://www.npmjs.com/package/openlog-node/v/0.9.2",
            "release_asset_url": "https://github.com/onuragtas/openlog/releases/download/v0.9.2/openlog-node-0.9.2.tgz",
            "release_asset_sha256_url": "https://github.com/onuragtas/openlog/releases/download/v0.9.2/openlog-node-0.9.2.tgz.sha256"},
   "python": {"name": "openlog-agent", "version": "0.9.2", "registry": "unknown", …},
   "dotnet": {"name": "OpenLog.Agent", "version": "0.9.2", "registry": "available", …}}}
```

- `source`: `configured` (`OPENLOG_PUBLIC_URL`, `OPENLOG_INGEST_PUBLIC_URL`, `OPENLOG_INGEST_PUBLIC_GRPC_URL`),
  `derived_public_url` (scheme and host of `OPENLOG_PUBLIC_URL` with port 4318/4317), `derived_ingest_url` (gRPC: host of
  `OPENLOG_INGEST_PUBLIC_URL` with port 4317) or `derived_request` (scheme and host the browser used; a well-formed
  `X-Forwarded-Proto`/`X-Forwarded-Host` wins). The UI asks the user to confirm derived endpoints.
- `agent_version`: the newest verified release of `release_channel` when the release check found one, else the
  server's own release version; `null` for development builds (commands then use `latest` download URLs).
- `cors_enabled` / `cors_allowed_origins`: `OPENLOG_INGEST_CORS_ALLOWED_ORIGINS` of this api pod (browser OTLP/JSON logs).
- `features.can_create_license_keys`: signed-in admin or owner in postgres mode; `can_list_license_keys`:
  member or higher, API keys too; `fleet_php_install`: fleet endpoints exist (php-agent.md §7.3); `tail_sampling`:
  `OPENLOG_TAILSAMPLING_ENABLED`.

## Overview

### `GET /api/v1/overview?range=1h|24h|7d`
The start page of both consoles in one answer (D-205); `range` defaults to `24h`. Any role, and API keys. Shapes: `Overview` in [openapi.yaml](openapi.yaml).

| Part | What is in it |
|---|---|
| `status` | the sentence at the top, in parts. `state`: `attention`, `ok`, `partial` (nothing is known to be wrong, but not everything is known) or `new`. `counts` says what needs somebody, `gaps` what the page cannot answer for: a part that was not read, a security sensor that is silent |
| `first` | what needs somebody, ranked: incidents, sudden changes, attacks, findings that are critical or due within a day, hosts that sent nothing for 15 minutes, disks, failing checks, jobs, openlog's own backup, error budgets of which 75% are used |
| `changes` | deployments, updates of openlog and its agents, inventory changes that no package explains, hosts that came or went, incidents that ended |
| `anomalies` | sudden changes with the series of the first three, from `GET /api/v1/anomalies` of the same server; `t` of a point is unix milliseconds here. Left out by a server that does not have it |
| `machines` | counts, CPU, memory, fullest disk and network by host: the three busiest as lines, the others as the band between their lowest and highest; the fullest disks |
| `applications` | requests a minute, error rate and p95 of all services next to the period before, visits of browser applications, the slowest and most failing services, errors first seen in the range |
| `security` | open critical and high findings, attacks, overdue and due soon, hosts without a sensor, findings opened and fixed on each of the last 30 days. Left out for roles that may not read findings; nothing else in the answer mentions one either |
| `checks` | uptime checks with their history, jobs, error budgets, openlog's own backup (for who may see the settings of the installation) |

**One thing is one line.** An incident and the sudden change behind it, sudden changes that began together, an attack and its findings, an incident about a disk and its forecast, an incident about a host, check, job or SLO and the thing itself
are each one line. More than two lines of a kind become one that counts them; incidents are only joined by rule. What somebody took, or what is muted, comes last and is not counted. A line names the deployment that came at most 30 minutes before it, of the
same service or of one that runs on the host.

**When a disk is full** (`full_at`) is a straight line through the last 7 days, from what is used now. There is no answer with less than a day of history, without growth, for a use that goes up and down (correlation below 0.8), or for more than 60 days
ahead. A disk is worth a line in `first` when it is full within 7 days or over 95%.

**Times and values.** `times` are the starts of the buckets (1 minute, 15 minutes or 2 hours), and every `values` list has one entry for each, `null` = no data. The last bucket is not over yet: rates in it are of the part that is, and visits are `null`.

**When something cannot be read.** The parts are read next to each other, at most six at a time, each with a deadline of 6 seconds. One that fails is named in `unread`, its section has `state: failed`, and the rest is there. `empty` means that there
is nothing of this kind, such as no checks.

**What it costs.** Everything comes from rollups and from PostgreSQL. An answer is kept for 15 seconds (`1h`), 20 seconds (`24h`) or a minute (`7d`) for everybody of the organization who may see the same, and who asks meanwhile waits for it. Error budgets are
kept for two minutes, because their windows are long. Measured with 40 hosts, 12 services with 20 transactions each and 14 days of data on one ClickHouse: 21 statements; 0.15 s and 4 million rows for `24h`, 0.4 s and 21 million rows for `7d`.

### `GET`, `PUT /api/v1/users/me/overview`
`{"order": ["first", "changes", "anomalies", "machines", "applications", "security", "checks"], "hidden": []}`: how the caller arranged the page, kept per person and organization and the same on the web and the phone. `PUT` needs a signed-in person of any
role and no step-up on a device; an API key gets the usual order and `403` on `PUT`. What is not a section is dropped, and a section missing in `order` is put after the one it usually follows. The answer is the layout as it was kept.

## Hosts

### `GET /api/v1/hosts?q=&sort=&dir=&limit=&offset=&usage=`
`sort`: `name` (default), `os`, `agent`, `last_seen`, `cpu`, `memory`, `disk`, `load`. `q` is words that must all appear in the name, id, OS, architecture, agent version or a `key=value` resource attribute. A host with no usage figure sorts last in either direction. The list is sorted and searched in Go, because the usage lives in another table and the attributes are a map, so both are complete up to `OPENLOG_API_MAX_ROWS` hosts. The response carries `has_more` (see [Lists](#lists)).

Hosts seen in the last 24h, ordered by `host_name`, each with how busy it is right now.
```json
{"hosts": [{"host_id": "…", "host_name": "web-1", "os_description": "Ubuntu 24.04 LTS", "arch": "amd64",
            "agent_version": "0.1.0", "last_seen": "2026-09-13T10:00:00Z", "resource_attributes": {"env": "prod"},
            "usage": {"cpu": 0.34, "memory": 0.71, "disk": 0.88, "load1": 2.4, "load_per_cpu": 0.6}}]}
```

`usage` is the mean of the last 5 minutes of the same metrics the host's own charts draw
(`system.cpu.utilization` without its idle share, `system.memory.utilization` in the `used` state,
`system.filesystem.utilization`, `system.cpu.load_average.1m`), computed for the whole page in **one**
query. Two choices in it are deliberate: `disk` is the **fullest** filesystem rather than the mean over
mountpoints, because the mean hides the one partition that is about to fill up; and every field is `null`
rather than `0` when the host sent no such metric in the window, because an agent that stopped reporting
must not read as an idle machine. `usage=false` leaves the summary out.

### `GET /api/v1/hosts/{host_id}`
Single host object (same shape) or `404`.

Every `/hosts/{host_id}/…` endpoint (`metrics`, `inventory`, `services`) first checks that the host has a host record
in the caller's organization and returns `404 not_found` (`"host not found"`) otherwise. A host of another
organization is indistinguishable from an unknown one. Parameter errors (`400`) are reported before this check.

## Containers

Containers reported by the infra agent: cgroup metrics, `openlog.container.status` and `container.restarts` data points
(semantic-conventions.md §2 "Container metrics"), kept in the `containers` table (0009_containers, 30 days after the last
data point). A container is identified by `container_id` (64 hex); `reporting` is false when its last data point is older
than 5 minutes. Telemetry permissions (any role, API keys too); every query is tenant-scoped. `container_id` path
parameters that are not 64 hex characters → `400 invalid_argument`.

**Container object** (`Container`):
```json
{"container_id": "3f4e…", "name": "openlog-agents-orders-1", "image_name": "openlog-apmdemo/orders", "image_tags": ["1"],
 "runtime": "docker", "host_id": "…", "host_name": "docker-desktop", "compose_project": "openlog-agents",
 "compose_service": "orders", "k8s_pod_name": "", "k8s_namespace_name": "", "k8s_container_name": "",
 "state": "running", "health": "healthy", "started_at": "2026-09-14T09:00:00.5Z", "restart_count": 0,
 "first_seen": "…", "last_seen": "…", "reporting": true,
 "cpu_utilization": 0.012, "memory_usage": 18350080, "memory_limit": 8233447424,
 "cpu_sparkline": [[1757757600000, 0.011]], "memory_sparkline": [[1757757600000, 18350080]]}
```
`state` is the Docker state (`running`, `paused`, `restarting`, `exited`, `created`, `dead`) or `""` when the agent sends
none (no Docker API access); `health` is `healthy`/`unhealthy`/`starting` or `""`; `started_at` is `null` when unknown.
`cpu_utilization` (0..1 of the host), `memory_usage` and `memory_limit` (bytes; host memory when unlimited) are the latest
bucket of the range, `null` without data points.

### `GET /api/v1/containers?host_id=&compose_project=&compose_service=&state=&q=&from=&to=&limit=&sort=&dir=&offset=`
Containers with data in `[from, to]` (default last hour), ordered by compose project, compose service and name unless asked otherwise:
`{"containers": [Container…], "total": 12, "step": "120s", "has_more": false}`. `total` counts matches before the page; sparklines have
≈ 30 buckets of `step`. `sort`: `name`, `state` (as the status reads, so `not reporting` and `unhealthy` are their own groups), `image`, `compose` (service, then project), `host`, `last_seen`; `dir` alone sorts by `name`; see [Lists](#lists). The list is read up to 10000 rows, then filtered and sorted in Go and cut to a page, so its order and pages are complete only up to that many. CPU and memory come from metrics, read only for the rows of the page, so they can't be sorted. `compose_project`/`compose_service` are exact matches, present but empty = containers without
one; `state` is one of the states above or `unknown` (`400` otherwise); `q` (≤ 256 bytes) matches every whitespace-separated
term, case-insensitive, against id, name, image, tags, host, compose and Kubernetes names.

### `GET /api/v1/containers/groups?host_id=&state=&q=&from=&to=`
The same containers grouped by compose project and service. `running` counts reporting containers in state `running`;
`cpu_utilization` and `memory_usage` sum the latest values of reporting containers (`null` without data; not computed
above `OPENLOG_API_MAX_ROWS` containers).
```json
{"projects": [{"compose_project": "openlog-agents", "host_ids": ["…"], "containers": 9, "running": 9,
  "services": [{"compose_service": "orders", "containers": 1, "running": 1, "cpu_utilization": 0.01, "memory_usage": 18350080}]}]}
```

### `GET /api/v1/containers/{container_id}?from=&to=`
The container's latest record (the host it was seen on last) with stats over the range, plus `attributes` (data point
attributes of its latest status point), or `404`.

### `GET /api/v1/containers/{container_id}/timeseries?from=&to=&step=`
Chart series from raw data points (`step`: Go duration ≥ `10s`, default ≈ 300 points; 30-day retention), `404` for an
unknown container. Gauges are averaged per bucket; `network_*` and `blockio_*` are per-second rates of the cumulative
counters per series (resets clamp to 0), summed over series.
```json
{"container_id": "…", "host_id": "…", "step": "20s", "from": 1757757600000, "to": 1757761200000,
 "series": {"cpu_utilization": [[1757757600000, 0.01]], "memory_usage": [], "memory_limit": [], "network_receive": [],
            "network_transmit": [], "blockio_read": [], "blockio_write": []}}
```

### `GET /api/v1/containers/{container_id}/services?from=&to=`
APM services whose span resources carried this `container.id` (`apm_service_containers`, apm.md §1), with the RED object
over the range: `{"services": [{"service_name", "service_namespace", "environment", "first_seen", "last_seen", "apdex_t_ms", …ApmRed}]}`.

Container logs: `GET /api/v1/logs?container_id=…` (see Logs).

## Costs

Infrastructure cost estimates ([cost.md](cost.md), D-134): every host is priced from the cloud instance facts its agent
reported (semantic-conventions.md §1) against a static price table in the repository, and that price is split over the
services and containers on the host with the CPU and memory of the 1-minute rollup. Telemetry permissions (any role,
API keys too); every query is tenant-scoped. Enabled with `OPENLOG_COST_ENABLED` (default on); when it is off these
endpoints do not exist (`404 not_found`, `"no such endpoint"`).

**These numbers are estimates, not billing data.** They ignore committed-use and savings-plan discounts, enterprise
agreements, credits, taxes, licences, storage, network egress and support. Every response carries a `pricing` object
(`{"version", "updated", "currency", "note", "estimated": true, "override_file"?}`) so a number is never rendered
without its caveat; the UI shows the note. Use them to compare services and find idle capacity, never to reconcile
an invoice.

**How a host's cost is split** (cost.md §3 has the formula and its assumptions). Over the requested range each host
contributes `price per hour × hours it reported`, and that total decomposes into four buckets that always add up to it:

| Bucket | Meaning |
|---|---|
| `services` | containers linked to an APM service (`apm_service_containers`, apm.md §1) |
| `unallocated` | containers openlog sees but cannot link to a service |
| `unattributed` | host usage no container explains, e.g. a database running straight on the machine |
| `idle` | capacity nobody used at all |

Idle is **never** spread over the services: an idle machine is the finding, not a rounding error. A host whose instance
type is unknown is priced per vCPU and per GB; a host with neither instance facts nor capacity is reported with
`"priced": false` and counted in `unpriced_hosts` — never as costing nothing.

**Summary object** (`CostSummary`): `{"currency", "total", "services", "unallocated", "unattributed", "idle",
"idle_share", "per_hour", "hosts", "priced_hosts", "unpriced_hosts", "host_hours"}`. `per_hour` is the run rate
(`total / host_hours`), `idle_share` is `idle / total`.

**Host cost object** (`CostHost`): the host's identity and instance facts (`host_id`, `host_name`, `provider`,
`instance_type`, `region`, `zone`, `lifecycle`, `vcpus`, `memory_bytes`), `hours`, the resolved `price`
(`{"usd_per_hour", "source": "table"|"override"|"fallback"|"none", "note"?, "region_multiplier"}`), the four buckets,
`used_share`/`idle_share`, `oversubscribed` (the containers' shares summed above the host's usage and were scaled to
fit; the host total stays exact) and `priced`.

### `GET /api/v1/costs/summary?from=&to=`
`{"summary": CostSummary, "pricing": {…}, "from": 1757757600000, "to": 1757761200000}`.

### `GET /api/v1/costs/hosts?from=&to=&sort=&dir=&limit=&offset=`
`sort`: `cost` (default), `idle`, `host`, `instance`. A host without a price has no cost and no idle share, and sorts last in either direction. The response carries `has_more` (see [Lists](#lists)).

Hosts ordered by cost, most expensive first: `{"hosts": [CostHost…], "total": 12, "summary": CostSummary, "pricing": {…}}`.
`total` counts hosts before `limit`.

### `GET /api/v1/costs/services?from=&to=&sort=&dir=&limit=&offset=`
`sort`: `cost` (default), `containers`, `service`, `environment`. The response carries `has_more` (see [Lists](#lists)).

`{"services": [{"service_name", "service_namespace", "environment", "total", "hosts": ["…"], "containers": 3}…],
"total": 8, "summary": CostSummary, "pricing": {…}}`, ordered by cost. The same service name in two environments is
two rows.

### `GET /api/v1/costs/containers?host_id=&from=&to=&limit=`
`{"containers": [{"container_id", "container_name", "host_id", "host_name", "service_name", "total", "cpu_share",
"memory_share", "share"}…], "total": 40, "summary": CostSummary, "pricing": {…}}`, ordered by cost. `share` is the
fraction of its host the container holds; `service_name` is `""` when no service is linked.

### `GET /api/v1/costs/hosts/{host_id}?from=&to=`
One host's cost card, or `404` when the host has no record in the caller's organization:
`{"host": CostHost, "services": [CostService…], "containers": [CostContainer…], "pricing": {…}, "from", "to"}`.

### `GET /api/v1/costs/trend?from=&to=&step=`
Run rate over time: `{"step": "3600s", "points": [{"t": 1757757600000, "total": 0.42, "idle": 0.21}…], "pricing": {…},
"from", "to"}`. `step` is a Go duration of at least `1m` (default ≈ 400 points, capped at 400 buckets); each bucket is
priced from the minutes and usage of that bucket alone.

### `GET /api/v1/costs/prices`
The effective price table — the built-in table with the operator's override merged in — so a correction can be
confirmed without reading the container's filesystem: `{"version", "updated", "currency", "note", "reference_regions",
"sources", "instances", "region_multipliers", "fallback", "override_file"?, "overridden_keys"?}`.

## Kubernetes

Kubernetes clusters, nodes, workloads, pods and events reported by the infra agent in node and cluster mode
(semantic-conventions.md §7), kept in the entity tables `k8s_clusters`, `k8s_nodes`, `k8s_workloads` and `k8s_pods`
(schema 0040–0042, 30 days after the last data point). Telemetry permissions (any role, API keys too); every query is
tenant-scoped. Every endpoint accepts `from`/`to` (default last hour). Timestamps are RFC3339 strings, sparklines
`[[unix_ms, value], …]`, nullable numbers are `null` without data. String filters and path segments are at most 256 bytes
(`400 invalid_argument` otherwise).

- A cluster is identified by `cluster_uid` (resource `k8s.cluster.uid`, uid of `kube-system`) and named by `cluster_name`.
- `reporting`: the object's last data point is at most 5 minutes old (cluster agent interval 30 s).
- **Current objects**: counts of a cluster (nodes, pods, workloads) and the pods of a node or workload include only
  objects whose last point is at most 2 minutes older than the parent's last point, so deleted objects drop out after
  one collection and a cluster that stopped reporting keeps its last known counts.
- Workload `health`: `unknown` when not reporting; Deployment/StatefulSet/DaemonSet/ReplicaSet `healthy` when
  `available >= desired` (desired 0 → healthy), `unavailable` when `available == 0 < desired`, else `degraded`; Job
  `degraded` when `updated` (failed) > 0 and `available` (succeeded) < `desired`, else `healthy`; CronJob `healthy`.
- Pod `status`: `reason` (e.g. `CrashLoopBackOff`, `Evicted`) when set, else `phase`.
- Usage metrics: `cpu_usage` (cores) and `memory_working_set` (bytes) come from the node agents' kubelet metrics
  (`k8s.node.*`, `k8s.pod.*`, `k8s.container.*`, matched by resource `k8s.cluster.name` and attributes), allocatable
  resources and requests/limits from the cluster agent (matched by `cluster_uid`). "Latest" is the newest point in
  `[from, to]`; sums over nodes or pods include only values within 2 minutes of the newest one.

**Cluster object** (`KubernetesCluster`):
```json
{"cluster_uid": "5b1c…", "cluster_name": "prod", "version": "v1.31.2", "first_seen": "…", "last_seen": "…", "reporting": true,
 "nodes": 3, "nodes_ready": 3, "pods": {"Pending": 0, "Running": 41, "Succeeded": 2, "Failed": 0, "Unknown": 0},
 "pods_not_ready": 1, "workloads": 18, "workloads_unhealthy": 1, "namespaces": ["default", "kube-system", "shop"]}
```
`pods_not_ready` counts current `Running` pods that are not ready; `workloads_unhealthy` counts `degraded` and
`unavailable` workloads; `namespaces` lists every namespace with pods or workloads in the range.

### `GET /api/v1/kubernetes/clusters?from=&to=`
Clusters with data in the range, ordered by name: `{"clusters": [KubernetesCluster…]}`.

### `GET /api/v1/kubernetes/clusters/{cluster_uid}?from=&to=`
A cluster (any time within retention) or `404`, with `workloads_by_kind` (`[{"kind", "total", "healthy", "degraded",
"unavailable", "unknown"}]` over current workloads, by kind), `warning_events` (the latest 20 `Warning` events in the range,
newest first, Event objects below), `cpu_usage` / `memory_working_set` (sum of the latest `k8s.node.cpu.usage` /
`k8s.node.memory.working_set` over the nodes) and `allocatable_cpu` / `allocatable_memory` (sum of the latest
`k8s.node.allocatable_*`).

### `GET /api/v1/kubernetes/nodes?cluster_uid=&q=&from=&to=&limit=&sort=&dir=&offset=`
Nodes seen in the range, ordered by cluster name and node name unless asked otherwise: `{"nodes": [KubernetesNode…], "total": 3, "has_more": false}` (`total` before the page).
`sort`: `name`, `status` (starts with the worst), `kubelet`, `last_seen`, `cluster`; `dir` alone sorts by `name`; see [Lists](#lists). The list is read up to 10000 rows, then filtered and sorted in Go and cut to a page, so its order and pages are complete only up to that many. Usage, pod counts and the host are read only for the rows of the page, so they can't be sorted.
```json
{"cluster_uid": "…", "cluster_name": "prod", "node_name": "worker-1", "node_uid": "…", "ready": "true", "unschedulable": false,
 "roles": ["worker"], "kubelet_version": "v1.31.2", "os_image": "Ubuntu 24.04 LTS", "container_runtime": "containerd://1.7.22",
 "internal_ip": "10.0.0.11", "created_at": "2026-01-01T00:00:00Z", "allocatable_cpu": 4, "allocatable_memory": 16364216320,
 "allocatable_pods": 110, "cpu_usage": 0.82, "memory_working_set": 5242880000, "pods": 23, "host_id": "…", "host_name": "worker-1",
 "first_seen": "…", "last_seen": "…", "reporting": true, "conditions": [{"condition": "Ready", "status": "true"}]}
```
`ready` is `true`, `false` or `unknown`; `pods` counts current `Running` and `Pending` pods on the node; `host_id` /
`host_name` are the host whose resource attributes carry `k8s.cluster.name` and `k8s.node.name` of the node (`null` when
no node agent reports); `conditions` are the latest `k8s.node.condition` values (`true`/`false`/`unknown`, by name). `q`
matches every term against node name, uid, cluster name, roles, IP, kubelet version and OS image.

### `GET /api/v1/kubernetes/workloads?cluster_uid=&namespace=&kind=&health=&q=&from=&to=&limit=&sort=&dir=&offset=`
Workloads seen in the range, ordered by cluster name, namespace, kind and name unless asked otherwise:
`{"workloads": [KubernetesWorkload…], "total": 18, "step": "120s", "has_more": false}`. `sort`: `name`, `namespace`, `kind`, `health` (starts with the worst), `replicas` (ready ones; a CronJob has none and sorts last), `cluster`; `dir` alone sorts by `name`; see [Lists](#lists). The list is read up to 10000 rows, then filtered and sorted in Go and cut to a page, so its order and pages are complete only up to that many. Usage, sparklines, `pods` and `restarts` are read only for the rows of the page, so they can't be sorted. `kind` ∈ `Deployment`, `StatefulSet`, `DaemonSet`,
`Job`, `CronJob`, `ReplicaSet`, `Pod` (the cluster agent reports no `Pod` workloads, so it matches nothing); `health` ∈
`healthy`, `degraded`, `unavailable`, `unknown`; other values → `400`.
```json
{"cluster_uid": "…", "cluster_name": "prod", "namespace": "shop", "kind": "Deployment", "name": "orders", "uid": "…",
 "desired": 3, "ready": 2, "available": 2, "updated": 3, "health": "degraded", "pods": 3, "restarts": 7,
 "cpu_usage": 0.12, "memory_working_set": 314572800, "cpu_sparkline": [[1757757600000, 0.1]], "memory_sparkline": [],
 "created_at": "2026-09-01T10:00:00Z", "first_seen": "…", "last_seen": "…", "reporting": true}
```
`desired`/`ready`/`available`/`updated` per kind as in semantic-conventions §7.4; `pods` and `restarts` (sum of
`openlog.k8s.pod.restarts`) over the current pods of the workload; `cpu_usage` / `memory_working_set` sum the latest
`k8s.pod.cpu.usage` / `k8s.pod.memory.working_set` of its pods, sparklines sum the per-pod bucket averages (≈ 30 buckets of `step`).

### `GET /api/v1/kubernetes/workloads/{cluster_uid}/{namespace}/{kind}/{name}?from=&to=`
A workload (any time within retention) or `404`, plus `pod_list` (Pod objects of the workload seen in the range, at
most `OPENLOG_API_MAX_ROWS`), `hpa` (`{"name", "min_replicas", "max_replicas", "current_replicas", "desired_replicas"}`
of the HorizontalPodAutoscaler targeting it, latest `k8s.hpa.*` values, or `null`) and `attributes` (data point
attributes of its latest `openlog.k8s.workload.status` point). An unknown `kind` → `400`.

### `GET /api/v1/kubernetes/workloads/{cluster_uid}/{namespace}/{kind}/{name}/timeseries?from=&to=&step=`
`{"step": "20s", "from": 1757757600000, "to": 1757761200000, "series": {"cpu_usage": [], "memory_working_set": [],
"ready": [], "desired": [], "restarts": []}}` (`step` as for containers; `404` for an unknown workload). `cpu_usage` and
`memory_working_set` sum the per-pod bucket averages; `ready`/`desired` are the latest status values per bucket;
`restarts` sums the latest restart count per pod per bucket.

### `GET /api/v1/kubernetes/pods?cluster_uid=&namespace=&node=&workload_kind=&workload_name=&phase=&q=&from=&to=&limit=&sort=&dir=&offset=`
Pods seen in the range, ordered by cluster name, namespace and pod name unless asked otherwise: `{"pods": [KubernetesPod…], "total": 41, "has_more": false}`.
`sort`: `name`, `namespace`, `status` (as the status reads, so `not reporting` is its own group), `restarts`, `workload`, `node`, `ip` (by address), `age` (starts with the oldest), `cluster`; `dir` alone sorts by `name`; see [Lists](#lists). The list is read up to 10000 rows, then filtered and sorted in Go and cut to a page, so its order and pages are complete only up to that many. Usage is read only for the rows of the page, so it can't be sorted.
`phase` ∈ `Pending`, `Running`, `Succeeded`, `Failed`, `Unknown`; `workload_kind` as `kind` above; other values → `400`.
```json
{"cluster_uid": "…", "cluster_name": "prod", "namespace": "shop", "pod_name": "orders-7d9c-x2k", "pod_uid": "…",
 "node_name": "worker-1", "workload_kind": "Deployment", "workload_name": "orders", "phase": "Running", "ready": false,
 "reason": "CrashLoopBackOff", "status": "CrashLoopBackOff", "restarts": 7, "pod_ip": "10.244.1.17", "qos_class": "Burstable",
 "created_at": "…", "started_at": "…", "cpu_usage": 0.01, "memory_working_set": 52428800,
 "first_seen": "…", "last_seen": "…", "reporting": true}
```

### `GET /api/v1/kubernetes/pods/{pod_uid}?from=&to=`
A pod (any time within retention) or `404`, plus:
- `containers`: `[{"name", "container_id", "image", "ready", "restarts", "state", "reason", "known", "host_id", "cpu_usage",
  "memory_working_set", "cpu_request", "cpu_limit", "memory_request", "memory_limit"}]` from `openlog.k8s.pod.containers`;
  `known` is true (and `host_id` set) when the container is in the `containers` table (see Containers); usage from the
  latest `k8s.container.*` kubelet metrics, requests/limits from the cluster agent (`null` when unset).
- `labels`: `k8s.pod.label.*` attributes (prefix removed) of the latest status points of its known containers.
- `services`: `[{"service_name", "service_namespace", "deployment_environment"}]` whose spans carried one of its container ids (`apm_service_containers`).
- `host_id` / `host_name`: the node's host, or `null`.

### `GET /api/v1/kubernetes/pods/{pod_uid}/timeseries?from=&to=&step=`
`{"step", "from", "to", "series": {"cpu_usage": [], "memory_working_set": [], "network_receive": [], "network_transmit": [], "restarts": []}}`
(`404` for an unknown pod): kubelet gauges averaged per bucket, `network_*` per-second rates of `k8s.pod.network.io`
(resets clamp to 0), `restarts` the latest `openlog.k8s.pod.restarts` per bucket.

### `GET /api/v1/kubernetes/events?cluster_uid=&namespace=&type=&object_kind=&object_name=&object_uid=&reason=&from=&to=&limit=`
Kubernetes events (log records with `event_name` `k8s.event`, semantic-conventions §7.5) in the range, newest first:
`{"events": [KubernetesEvent…]}`. Updates of one event (same `k8s.event.uid`) are returned once, as the latest record.
`type` ∈ `Normal`, `Warning` (`400` otherwise); `limit` default 100, at most 1000.
```json
{"timestamp": "…", "type": "Warning", "reason": "BackOff", "message": "Back-off restarting failed container app",
 "count": 12, "namespace": "shop", "object_kind": "Pod", "object_name": "orders-7d9c-x2k", "object_uid": "…",
 "source": "kubelet", "cluster_uid": "…", "cluster_name": "prod"}
```

### `GET /api/v1/kubernetes/pods/{pod_uid}/events?from=&to=&type=&reason=&limit=`
The events whose involved object is the pod (`object_uid` = `pod_uid`; container events of the pod carry the same uid).

### `GET /api/v1/apm/services/{service_name}/kubernetes?namespace=&environment=&from=&to=`
Pods of an APM service seen in the range: pods whose `openlog.k8s.pod.containers` contain a container id linked to the
service since `from` (`apm_service_containers`), or whose uid spans of the service carried as resource `k8s.pod.uid` in the
range. `{"pods": [{"cluster_uid", "cluster_name", "namespace", "pod_name", "pod_uid", "workload_kind", "workload_name",
"node_name", "phase", "ready", "reporting"}]}`, ordered by cluster, namespace and pod name (at most 1000).

Pod logs: `GET /api/v1/logs?k8s_pod_uid=…` (see Logs).

## Metrics

### `GET /api/v1/metrics/names?host_id=&from=&to=`
`{"names": [{"name": "system.cpu.utilization", "type": "gauge", "unit": "1"}]}`

### `GET /api/v1/hosts/{host_id}/metrics?name=&from=&to=&step=&agg=&group_by=`

| Param | Default | Notes |
|---|---|---|
| `name` | required | metric name |
| `step` | auto (≈ 300 points) | Go duration, min `10s` |
| `agg` | `avg` for gauges, `rate` for monotonic sums, `last` for non-monotonic sums | `avg`, `min`, `max`, `sum`, `last`, `rate` |
| `group_by` | all attributes | comma-separated attribute keys; series are merged by these keys. `resource.<key>` (allowed keys below) groups by a resource attribute, reported as `resource.<key>` in `attributes` |
| `resource.<key>` | — | exact-match resource attribute filter (AND-ed, one value per key, at most 4) |

`rate` = per-second increase per series per step (counter resets clamp to 0), then summed across merged series.
Ranges longer than 6h read from the 1-minute rollup table, except requests with `resource.*` filters or groupings
(the rollup has no resource attributes), which read raw data points (30-day retention).

Allowed `resource.<key>` keys — integration instance identity, PostgreSQL entities and IIS sites/application pools
(semantic-conventions §6.1, §6.5, §6.8): `openlog.discovery.id`, `openlog.discovery.instance`, `openlog.integration.id`,
`service.instance.id`, `server.address`, `server.port`, `postgresql.database.name`, `postgresql.table.name`,
`postgresql.index.name`, for pg_stat_statements query resources `postgresql.queryid`, `postgresql.rolname`,
`db.query.text`, and `iis.site`, `iis.application_pool`. Any other key, an empty or
repeated value, or a value longer than 1024 bytes → `400 invalid_argument` (reported before the host check). Values are
bound query parameters. Integration panels select one instance with
`?resource.openlog.discovery.id=redis&resource.openlog.discovery.instance=/usr/bin/redis-server`.

```json
{"metric": {"name": "system.cpu.utilization", "type": "gauge", "unit": "1"}, "step": "60s",
 "series": [{"attributes": {"cpu.mode": "user"}, "points": [[1757757600000, 0.12]]}]}
```

### `GET /api/v1/metrics?from=&to=&q=&limit=` (Metrics Explorer, D-119)
Every metric with data points in the range, from any resource (not only infra agent hosts). Ranges up to 6h read raw data
points; longer ranges add the 1-minute rollup (gauges and sums; no description or temporality) to the raw points of the
last 6h. `q`: case-insensitive substring of the metric name **or** of any service that sent it; `limit` default 1000, max
5000 (`truncated`).
```json
{"metrics": [{"name": "http.server.request.duration", "type": "histogram", "unit": "s", "description": "…",
              "temporality": "cumulative", "monotonic": false, "last_seen": "…", "series": 42, "services": ["checkout"]}],
 "truncated": false}
```

### `GET /api/v1/metrics/{name}?from=&to=`
`MetricInfo` of one metric plus `attribute_keys` and `resource_keys` (as `GET /api/v1/fields/keys`, at most 500),
`aggregations` and `default_aggregation`. The name may contain `/`. No data points in the range → `404`.

### `POST /api/v1/metrics/query` `{"metric", "from"?, "to"?, "filters"?, "groups"?, "aggregation"?, "group_by"?, "step"?, "limit"?}`
Time series of one metric with the filter conditions of [Fields](#fields) (metric keys: `metric.name`, `metric.type`,
`unit`, `service.name`, `host.id`, `host.name`, `scope.name`, `value`, `attributes.<k>`, `resource.<k>`, bare keys).
`group_by`: at most 5 keys; each series' `attributes` maps the canonical form of each key (aliases resolved, `attr.k` → `attributes.k`; bare keys stay bare) to its value. `step`: Go duration ≥ 10s, default
≈ 300 points (at most 11000 points). `limit`: series, default 50, max 200 (`truncated`).

| Type | Aggregations (first = default) | Computation |
|---|---|---|
| gauge | `avg`, `min`, `max`, `sum`, `last`, `count` | per series per step, then over the group (`last` = sum of the series' last values) |
| monotonic sum | `rate`, `increase`, `sum`, `last` | cumulative: increase between consecutive steps per series (after a reset the new value), `rate` = increase / seconds; delta: sum of the points (`rate` / step) |
| non-monotonic sum | `last`, `avg`, `min`, `max`, `sum`, `count` | as gauges |
| histogram, exponential_histogram | `p95`, `p50`, `p75`, `p90`, `p99`, `avg`, `count`, `sum`, `rate` | per series the bucket counts' increase per step (cumulative) or their sum (delta), merged per group (series with another bucket layout are skipped); quantiles by linear interpolation inside the bucket (first bucket from 0 when its bound is positive, overflow bucket = largest bound); `avg` = sum / count, `rate` = count / second |
| summary | `avg`, `p50`, `p75`, `p90`, `p95`, `p99`, `count`, `sum` | quantiles: the stored quantile values of that level, averaged over the group's series (levels the data does not have give no points); count/sum increase per step |

Ranges longer than 6h read gauges and sums from the 1-minute rollup when every filter and `group_by` key is available
there (`attributes.<k>`, `metric.name`, `metric.type`, `unit`, `service.name`, `host.id`); otherwise raw data points
(30-day retention). Histograms and summaries always read raw data points, at most 200000 (series, step) rows
(`truncated`). An unknown metric → `200` with empty `series` and `metric.type` `""`; an aggregation not available for
the type → `400`.
```json
{"metric": {"name": "http.server.request.duration", "type": "histogram", "unit": "s", "temporality": "cumulative", "monotonic": false},
 "aggregation": "p95", "step": "60s", "truncated": false,
 "series": [{"attributes": {"resource.service.name": "checkout"}, "points": [[1757757600000, 0.182]]}]}
```

### `POST /api/v1/metrics/exemplars` `{"metric", "from"?, "to"?, "filters"?, "groups"?, "limit"?}`
The traces behind a metric's data points (D-130), so a spike in a chart opens as an actual trace. OTLP data points
carry exemplars — trace id, span id, the single measurement, its timestamp and the attributes the SDK dropped from the
metric's own attributes — and the processor stores them in `metric_exemplars` (schema `0092_metric_exemplars`) with the
identifying columns of their data point. `filters` and `groups` are therefore exactly the conditions of
`POST /api/v1/metrics/query` (same keys), so the exemplars always belong to the series the chart drew.

Results are **spread over the range**, not the first *n*: the range is divided into `limit` buckets (at least 10s each)
and the largest-valued exemplar of each bucket is returned, in time order. `limit` default 50, max 500. `total` counts
every matching exemplar in the range, not only the returned ones; `truncated` reports that more exist.

Retention: exemplars follow the **trace** retention (7 days by default), not the 30-day metric retention — an exemplar
is a pointer into a trace, and a longer retention would link to traces that no longer exist. Exemplars without a trace
id are not stored, and OTLP summary data points carry none, so a summary metric never returns any.
```json
{"exemplars": [{"timestamp": "2026-09-17T11:42:13.512000000Z", "value": 7.5,
                "trace_id": "5b8efff798038103d269b633813fc60c", "span_id": "eee19b7ec3c1b174",
                "service_name": "checkout", "attributes": {"http.route": "/pay"},
                "filtered_attributes": {"http.status_code": "500"}}],
 "total": 342, "truncated": true}
```

## Inventory and discovery

### `GET /api/v1/hosts/{host_id}/inventory?category=`
Items of the host's latest **complete** snapshot. A known host without a complete snapshot yet returns `200` with `snapshot_id: ""` and empty `items`.
```json
{"snapshot_id": "…", "snapshot_time": "…", "items": [{"category": "package", "key": "dpkg:openssl", "data": {"name": "openssl", "version": "3.0.13"}}]}
```

### `GET /api/v1/hosts/{host_id}/services`
Shortcut for `category=discovered_service`; `data` is the discovered service body.

### `GET /api/v1/hosts/{host_id}/changes?category=&kind=&explained=&q=&from=&to=&sort=&dir=&limit=&offset=`
What changed on the host (D-159, ClickHouse `inventory_changes`, 90 days). `from` defaults to 7 days before `to`. `category` is one of
the recorded categories below, `kind` is `added`, `removed` or `changed`, `explained` is `true` or `false`, `q` is text in the key or in
the parts of an upgrade. `sort`: `time` (default, newest first), `category`, `key`, `kind`. `limit` defaults to 100, at most 1000. The
response carries `has_more` (see [Lists](#lists)).
```json
{"host_id": "…", "changes": [{"time": "…", "previous_time": "…", "category": "package", "key": "dpkg:nginx", "kind": "changed",
  "old": {"name": "nginx", "version": "1.22.1-9"}, "new": {"name": "nginx", "version": "1.22.1-9+deb12u1"}, "explained_by": "dpkg:nginx",
  "related": [{"category": "systemd_unit", "key": "nginx.service", "kind": "changed", "old": {…}, "new": {…}}],
  "deployments": [{"service": "checkout", "version": "1.5.0", "previous_version": "1.4.0", "timestamp": "…", …}]}], "has_more": false}
```

#### Inventory changes
The api **leader** compares every host's consecutive complete snapshots once a minute. It runs there and not in the processor because a
snapshot is thousands of records spread over any number of Kafka batches, and only a reader of what is stored can tell when one is whole.
PostgreSQL auth mode only: static mode has no leader, and the list stays empty.

- **A change happened between `previous_time` and `time`**, the two snapshots. The agent sends one every hour and when ports, packages or
  units change. What appears and disappears between two snapshots is not seen.
- **Only complete snapshots are compared.** One whose items have not all arrived is waited for, 30 minutes at most, and then left out; the next
  one is compared with the last whole one. A host's first snapshot is where its history starts and records nothing. So does the first one
  after 7 days of silence, because the snapshot before it is no longer stored.
- **An empty category is "not collected"**, not "everything was removed". When it is back, it is compared with the last snapshot that had it.
  The price is that the removal of the last item of a category is not recorded. Services are the exception, because they are derived from what
  was collected.
- **Only configuration is compared, and only the compared fields are stored.** Process ids, counters, states, memory, CPU frequency, boot
  time and unit descriptions are not among them.

| Category | Compared | Left out |
|---|---|---|
| `package` | version, architecture | |
| `listening_port` | address, port, executable | a random port (32768 and above) that the same program moved |
| `user` | uid, gid, home, shell | |
| `systemd_unit` | path, enabled state, `ExecStart` | units without a file of their own: sessions, transient and template instances |
| `container` | image, image id, published ports, by Compose service or name | a redeploy of the same image, replicas, Kubernetes pods |
| `discovered_service` | version | a new instance name after a restart |
| `mount` | device, file system, `ro`/`noexec`/`nosuid`/`nodev` | container, session and snap mounts |
| `network_interface` | MAC, MTU, IPv4 addresses, IPv6 networks | container and VM interfaces |
| `os`, `hardware`, `kernel_module` | release, kernel, host name; CPU, board, BIOS; loaded modules | memory size |
| `launchd_service`, `windows_service` | program, path; start type, account | applications that merely run |

`process` is not recorded: what runs at the moment of an hourly sample is chance.

**`explained_by`** names the package item whose installation, upgrade or removal explains the change, and `""` says that nothing certain does.
A package explains itself, its units in the vendor directories, its system account, its ports and, for `base-files` and its like, the release.
The inventory does not say which files a package owns, so this rests on names: a unit in `/etc` is never explained, and a doubtful match is
left unexplained. It is a hint for reading the list and not proof of where a change came from: whoever is root can choose a name.

**An upgrade is one row.** The units, release and service version that an upgrade changes are in its `related` and have no row of their own. A
first installation does not fold: its unit, user and port stay visible, and so does a new port or user whatever caused it.

**`deployments`** are the deployments ([apm.md](apm.md) §12) of the host's services between 15 minutes before `previous_time` and 30 minutes after `time`,
at most 3. They are detected from `service.version`, so a host without APM has none. `during_deployment` says that a release usually changes this category:
such a change is listed after the others of its snapshot, and last with `sort=relevance`. It is never hidden and still alerts, because whoever can send
traces can make a deployment appear ([security.md](security.md) §10).

### `GET /api/v1/inventory/search?category=&q=&limit=`
Across all hosts' latest complete snapshots: items in `category` (required) whose key contains `q` (case-insensitive).
`{"items": [{"host_id": "…", "host_name": "…", "category": "package", "key": "dpkg:openssl", "data": {…}}], "has_more": false}`. `has_more` says more items match than `limit` let through. This list has no `offset`.

## Logs

### `GET /api/v1/logs?host_id=&service=&container_id=&compose_project=&compose_service=&k8s_pod_uid=&q=&severity_min=&trace_id=&span_id=&transaction=&transaction_service=&attr.<key>=&from=&to=&limit=&cursor=`
Excludes inventory events (`event.name` starting with `openlog.inventory.`). `q` is a case-insensitive substring match on body. Newest first.

**Paging.** Rows are ordered by (`timestamp`, row key) descending; the row key is a hash of the row's content
(observed timestamp, host, service, severity, trace/span ids, body, attributes). A full page returns
`next_cursor` (opaque string, else `null`); request the next (older) page with the same filters, `from` and `to` plus
`cursor=<next_cursor>`. The cursor holds the last row's timestamp (nanoseconds), row key and how many rows with that
exact position were already returned, so rows in the same nanosecond — even identical ones — are returned exactly once.
An invalid cursor → `400`. Clients that page by moving `to` still work (every response is still newest first).

`span_id` restricts to one span (lower-cased). `transaction` + `transaction_service` (both required together, `400`
otherwise) restrict to the traces with an entry span of that transaction in the range (at most 10000 traces; APM
"logs of this transaction").

`attr.<key>=<value>` is an exact-match filter on a log record attribute (AND-ed, one value per key, bound as a query
parameter). Allowed keys — the attributes the infra agent sets (semantic-conventions §4):
`openlog.log.source` (`file` / `journald` / `container`), `log.file.path`, `log.file.name`, `openlog.discovery.id`,
`openlog.systemd.unit`, `openlog.syslog.identifier`, `log.iostream` (`stdout` / `stderr`). Any other `attr.*` key, an empty or repeated value, or a value
longer than 1024 bytes → `400 invalid_argument`. Agent log records have an empty `service_name`, so host log views use
`host_id` plus these filters, e.g. `?host_id=…&attr.openlog.discovery.id=nginx&attr.log.file.path=/var/log/nginx/error.log`.
`container_id`, `compose_project` and `compose_service` are exact matches on the resource attributes `container.id`
(lower-cased), `docker.compose.project` and `docker.compose.service` of container logs (semantic-conventions §4).
`k8s_pod_uid` is an exact match on the resource attribute `k8s.pod.uid` of Kubernetes container logs (semantic-conventions §7.2).
```json
{"logs": [{"timestamp": "…", "severity_text": "ERROR", "severity_number": 17, "body": "…", "host_id": "…",
           "service_name": "…", "trace_id": "…", "span_id": "…", "attributes": {}, "resource_attributes": {}}],
 "next_cursor": "eyJ2IjoxLCJ0IjoxNzU3NzU3NjAwMDAwMDAwMDAwLCJrIjoiNDIiLCJuIjoxfQ"}
```

### `POST /api/v1/logs/query` `{"from"?, "to"?, "filters"?, "groups"?, "q"?, "transaction"?, "transaction_service"?, "order"?, "limit"?, "cursor"?, "columns"?, "include_record"?}`
Structured search of the Logs Explorer (D-118) with the filter conditions of [Fields](#fields). `from`/`to`: RFC3339 or
unix ms (default the last hour); `q`: case-insensitive body substring (≤ 1024 bytes); `order`: `desc` (default) or
`asc`; `limit` default 100, capped by `OPENLOG_API_MAX_ROWS`. Paging works as for `GET /api/v1/logs`: send the same body
with `cursor` = `next_cursor` (a cursor of the other order → `400`). `columns` (≤ 50 keys) are returned in `fields` as
strings — keys a record does not have are omitted; `include_record` adds `attributes` and `resource_attributes`.
`transaction` + `transaction_service` (both or neither, `400` otherwise) restrict to the traces of one APM transaction
exactly like `GET /api/v1/logs` (D-122). Inventory events are excluded. Unknown body fields → `400`.
```json
{"rows": [{"id": "1757757600123456789-9f3a…", "timestamp": "…", "observed_timestamp": "…", "severity_text": "ERROR",
           "severity_number": 17, "body": "…", "service_name": "checkout", "host_id": "…", "host_name": "…",
           "trace_id": "…", "span_id": "…", "fields": {"attributes.http.route": "/api/orders", "resource.k8s.pod.name": "checkout-7d9"},
           "attributes": {}, "resource_attributes": {}}],
 "next_cursor": null}
```
`id` identifies a row within a listing (timestamp and row key, with a suffix for identical rows).

### `POST /api/v1/logs/aggregate` `{"from"?, "to"?, "filters"?, "groups"?, "q"?, "transaction"?, "transaction_service"?, "step"?, "group_by"?, "limit"?}`
Record counts per time bucket for the same conditions (Logs Explorer histogram). `step`: Go duration ≥ 1s (at most 10000
buckets); default the smallest of 1s, 2s, 5s, 10s, 15s, 30s, 1m, 2m, 5m, 10m, 15m, 30m, 1h, 2h, 3h, 6h, 12h, 1d, 7d giving
at most 120 buckets. `group_by` (a filterable key) splits the counts into the `limit` (default 10, max 50) most frequent
values, ordered by frequency, plus one `other: true` series for all remaining values; a missing map key groups as `""`.
Buckets without records are omitted.
```json
{"step": "60s", "total": 1520,
 "series": [{"group": "ERROR", "other": false, "total": 120, "points": [[1757757600000, 4]]},
            {"group": "", "other": true, "total": 30, "points": [[1757757600000, 1]]}]}
```

### `POST /api/v1/logs/patterns` `{"from"?, "to"?, "filters"?, "groups"?, "q"?, "transaction"?, "transaction_service"?, "limit"?}`
The distinct messages behind the records matching the same conditions (Logs Explorer "Patterns", D-128): the processor
masks the variable parts of every log body into a template (`user <*> logged in from <*>`) and stores the template and
its id on the record, so this endpoint is a `GROUP BY` over the same filters as `POST /api/v1/logs/query`. Patterns are
ordered by record count, `limit` default 50, max 500 (`truncated` reports that more exist).

`pattern_id` is a 64-bit id **as a string** (JSON numbers lose precision above 2^53); it is also a filter key, so
`{"key": "pattern_id", "op": "=", "value": "<id>"}` on `POST /api/v1/logs/query` lists exactly the records of one
pattern. `count / total` is a pattern's share of the matching records. `severity` counts the records per
OpenTelemetry severity range and `sample` is the newest record of the pattern in the range.

`unclassified` counts matching records that have no pattern — an empty body, or a record stored before the
`0091_log_patterns` migration (there is no backfill; logs have a 14-day TTL). They are counted, never listed, because
they have no template.

A request whose only restriction is the time range **and** whose range is at least 6 hours is answered from the hourly
rollup (`log_patterns_1h`) and reports `rollup: true`: counts then cover the whole hours of the range, the sample
carries only its body, service and time, and `unclassified` is `0` (the rollup stores no record without a pattern).
Every filtered request and every shorter range reads the raw table exactly, so adding a filter never changes what the
counts mean.
```json
{"patterns": [{"pattern_id": "10748583442455546363", "template": "user <*> logged in from <*>", "count": 40012,
               "severity": {"unspecified": 0, "trace": 0, "debug": 0, "info": 39990, "warn": 0, "error": 22, "fatal": 0},
               "max_severity_number": 17, "services": ["checkout"],
               "first_seen": "…", "last_seen": "…",
               "sample": {"timestamp": "…", "body": "user 4711 logged in from 10.0.0.3", "service_name": "checkout",
                          "severity_text": "INFO", "severity_number": 9, "trace_id": ""}}],
 "total": 64512, "unclassified": 12, "rollup": false, "truncated": false}
```

## Fields

Attribute discovery of the query builders (Logs and Metrics Explorer, D-118). Any role and API keys (`telemetry.read`),
tenant-scoped like every telemetry endpoint; organization query limits apply (`422`/`429`), timeouts are `504`.

**Keys.** Filters, columns and `group_by` name data with one key syntax:

| Key | Reads |
|---|---|
| top-level field | logs: `timestamp`\*, `observed_timestamp`\*, `body`, `severity_text` (alias `severity`), `severity_number`, `service.name`, `host.id`, `host.name`, `trace_id`, `span_id`, `trace_flags`, `event.name`, `scope.name`; traces: `timestamp`\*, `name`, `kind`, `status_code`, `status_message`, `service.name`, `service.namespace`, `deployment.environment`, `host.id`, `trace_id`, `span_id`, `parent_span_id`, `duration_ns`, `duration_ms` (number), `http.status_code` (number), `is_entry` (bool), `error` (bool), `transaction.name`, `transaction.type`, `db.system`, `peer.name`, `scope.name` (the APM columns of apm.md; they shadow span attributes of the same name — use `attributes.<k>` for those); metrics: `metric.name`, `metric.type`, `unit`, `service.name`, `host.id`, `host.name`, `scope.name`, `value` |
| `attributes.<k>` (or `attr.<k>`) | record / span / data point attribute `k` |
| `resource.<k>` | resource attribute `k` |
| `body.<k>[.<k2>…]` | logs: value at that path of a JSON body (strings unquoted, other JSON values as their text; path elements `[A-Za-z0-9_-@$:]`, at most 8) |
| any other key | the record attribute when present, else the resource attribute |

\* display only (the time range filters them). Keys are 1–256 bytes without control characters; `tenant_id` is rejected.
Keys and values are always bound query parameters.

### `GET /api/v1/fields/keys?signal=logs|metrics|traces&from=&to=&q=&metric=&limit=`
Top-level fields first (`source: field`, `count`/`cardinality` null), then attribute and resource keys ordered by
frequency from the hourly key index `attribute_keys` (ClickHouse `0080_attribute_keys`: materialized views on the raw
tables count records per tenant, signal, metric, hour and key, with an approximate distinct value count and the share
of numeric / boolean values that gives `type`). When the index has no rows for the range (data written before the
migration), keys come from at most 20000 records of the last hour of the range and `sampled` is true. `signal=logs`
also returns top-level keys of JSON bodies (`source: body`, from at most 2000 records of the last 15 minutes whose body
starts with `{`). `q`: case-insensitive substring of the key; `metric` (metrics only): keys of that metric; `limit`
default 200, max 1000.
```json
{"keys": [{"key": "service.name", "name": "service.name", "source": "field", "type": "string", "count": null, "cardinality": null},
          {"key": "attributes.http.status_code", "name": "http.status_code", "source": "attribute", "type": "number", "count": 1520, "cardinality": 7},
          {"key": "resource.k8s.pod.name", "name": "k8s.pod.name", "source": "resource", "type": "string", "count": 1520, "cardinality": 12}],
 "sampled": false}
```

### `GET /api/v1/fields/values?signal=&key=&from=&to=&q=&metric=&filters=&groups=&body_q=&transaction=&transaction_service=&root_only=&limit=`
Most frequent values of `key` with counts, from at most 100000 matching records of the range (`sampled: true` when
the sample was full, counts are then relative). Map and JSON body keys count only records that have the key.
`filters`: URL-encoded JSON array of filter conditions (below), `groups`: URL-encoded JSON array of condition arrays
(OR of AND-groups); conditions on `key` itself are ignored so the other values stay visible. `q`: case-insensitive
substring of the value. The explorer's other conditions (D-122): `body_q` (logs: case-insensitive body substring),
`transaction` + `transaction_service` (logs, as `POST /logs/query`), `root_only=true` (traces). `total` is the number of
records counted (every value, not only the returned ones), so `count / total` is a value's share ("top values"). `type`
is `number` when every returned value parses as a number. `limit` default 50, max 1000.
`{"key": "attributes.http.route", "type": "string", "values": [{"value": "/api/orders", "count": 912}], "total": 1520, "sampled": false}`

**Filter conditions** (`filters`, `groups` of the POST endpoints below): `{"key", "op", "value"? , "values"?}`.

| `op` | Meaning |
|---|---|
| `=`, `!=` | equality (string; numeric for numeric top-level fields). A missing map key reads as `""` |
| `in`, `not_in` | `values`: 1–100 |
| `contains`, `not_contains` | case-insensitive substring; `%`, `_` and `\` are literal (same as OQL `CONTAINS`, D-122) |
| `like`, `not_like` | SQL `LIKE` (`%`, `_`; case-sensitive) |
| `regex`, `not_regex` | RE2 (ClickHouse `match`), at most 512 bytes, validated |
| `exists`, `not_exists` | map / JSON key present; top-level string field non-empty; no value |
| `>`, `>=`, `<`, `<=` | numeric; attribute values that are not numbers never match |

Values are strings, numbers or booleans of at most 1024 bytes (`trace_id`/`span_id` values are lower-cased).
`filters` are AND-ed; `groups` is an OR of AND-groups (`[[a, b], [c]]` = `(a AND b) OR c`) AND-ed with `filters`; an
empty group matches everything. At most 50 conditions and 10 groups. Invalid keys, ops or values → `400`.

## Saved views

Named Logs/Metrics Explorer states (PostgreSQL `saved_views`, `0080_saved_views`; D-118). PostgreSQL auth mode only
(`404` otherwise). Reads: any role and API keys — org-wide views and the caller's own private views (admins also see
private views whose creator was deleted). Writes: members and higher, API keys too (a key owns no view, D-133); changing or deleting another user's
view requires admin/owner and an org-wide (or orphaned) view. At most 500 views per organization (`409`).
Audit: `saved_view.{create,update,delete}`.

### `GET /api/v1/saved-views?signal=` · `POST /api/v1/saved-views` · `GET|PUT|DELETE /api/v1/saved-views/{id}`
Body of POST/PUT: `{"signal": "logs"|"metrics"|"traces", "name" (1–200 characters), "description"? (≤ 2000),
"visibility": "private"|"org", "state": {…}}`; `state` is a JSON object of at most 32 KiB stored as given (the web UI
keeps `filters`, `groups`, `q`, `columns`, `order`, `group_by` and the time range in it).
```json
{"id": "…", "signal": "logs", "name": "Checkout errors", "description": "", "visibility": "org",
 "state": {"filters": [{"key": "service.name", "op": "=", "value": "checkout"}], "columns": ["body"]},
 "created_by_user_id": "…", "created_by_email": "ada@example.com", "can_edit": true, "created_at": "…", "updated_at": "…"}
```

## Traces

### `POST /api/v1/traces/query` `{"from"?, "to"?, "filters"?, "groups"?, "root_only"?, "order"?, "sort"?, "limit"?, "cursor"?, "columns"?, "include_record"?}`
Structured span search of the Traces Explorer (D-122) with the filter conditions of [Fields](#fields) (signal
`traces`). `root_only`: spans without a parent span id. `order`, `limit`, `cursor`, `columns`, `include_record` as
`POST /api/v1/logs/query` (rows ordered by timestamp, ties by trace and span id). `sort`: `timestamp` (default) or
`duration` — the `limit` slowest spans in one page (`order` desc, no cursor, `next_cursor` null). Tenant-scoped with the
organization query limits (`422`/`429`, `504`). Open a row with `GET /traces/{trace_id}`.
```json
{"rows": [{"id": "1757757600123456789-7a1f…", "timestamp": "…", "trace_id": "…", "span_id": "…", "parent_span_id": "",
           "name": "GET /orders/{id}", "kind": "server", "status_code": "error", "status_message": "",
           "service_name": "checkout", "host_id": "…", "duration_ns": 412000000, "duration_ms": 412, "is_entry": true,
           "is_error": true, "http_status_code": 500, "transaction_name": "GET /orders/{id}",
           "fields": {"attributes.http.route": "/orders/{id}"}, "attributes": {}, "resource_attributes": {}}],
 "next_cursor": "…"}
```

### `POST /api/v1/traces/aggregate` `{"from"?, "to"?, "filters"?, "groups"?, "root_only"?, "step"?, "group_by"?, "limit"?}`
Span counts per bucket (`step`, `group_by`, `limit`, `series` exactly as `POST /api/v1/logs/aggregate`) plus the
duration percentiles of all matching spans per bucket in milliseconds (`latency`, not split by `group_by`; ClickHouse
`quantiles`, approximate on large buckets). Buckets without spans are omitted.
```json
{"step": "60s", "total": 1520, "series": [{"group": "checkout", "other": false, "total": 900, "points": [[1757757600000, 15]]}],
 "latency": {"p50": [[1757757600000, 12.5]], "p95": [[1757757600000, 180]], "p99": [[1757757600000, 410.2]]}}
```

### `GET /api/v1/traces/{trace_id}`
All spans of the trace ordered by start time, or `404`.
```json
{"trace_id": "…", "spans": [{"span_id": "…", "parent_span_id": "…", "name": "GET /users", "kind": "server",
  "service_name": "…", "start": "…", "duration_ns": 1234567, "status_code": "ok", "status_message": "",
  "attributes": {}, "resource_attributes": {}, "events": [{"timestamp": "…", "name": "…", "attributes": {}}]}]}
```

## APM

Application performance data derived from traces. Definitions (transactions, error groups, sampling weights,
latency histogram, Apdex, service map merge rules) are in [apm.md](apm.md); this section lists the endpoints.
Telemetry permissions (any role, API keys too) except `PUT …/settings`.

Common parameters: `from`/`to` (default last hour), `step` (Go duration ≥ `60s`, default ≈ 60 points, rounded up to
whole minutes; `400` below 60s). On `/apm/services/{service_name}/…`: `namespace`, `environment` — omitted = every
namespace/environment of the service, present (also empty) = exact match. Data is per minute: the first bucket starts
at `from` truncated to the minute. Durations are milliseconds; `throughput` is requests (or calls) per minute;
`error_rate` and `apdex` are 0..1; `avg_ms`, `p50_ms`, `p95_ms`, `p99_ms`, `apdex` are `null` without requests. All
counts are weighted by the sampling probability (apm.md §4).

**RED object** (`ApmRed`): `{"requests", "throughput", "errors", "error_rate", "avg_ms", "p50_ms", "p95_ms", "p99_ms", "apdex"}`.

### `GET /api/v1/apm/services?from=&to=&step=&namespace=&environment=&q=&sort=&dir=&limit=&offset=`
Services with spans since `from` (`q`: case-insensitive words, each found somewhere in the name, namespace, environment, language or version), ordered by name. `sort` = `name` (default) | `environment` | `throughput` | `error_rate` | `p95` | `apdex` | `last_seen`, see [Lists](#lists). Without `limit` the answer is every service, up to `OPENLOG_API_MAX_ROWS` in name order. The sort, the search and the page happen after that read, so they are complete only up to it. `environments` lists every environment seen, whatever `environment`, `q` and the page narrowed the rows to:
```json
{"step": "60s", "services": [{"service_name": "orders", "service_namespace": "shop", "environment": "prod",
  "language": "go", "version": "1.4.2", "last_seen": "…", "apdex_t_ms": 500, "requests": 5400, "throughput": 90,
  "errors": 27, "error_rate": 0.005, "avg_ms": 41.2, "p50_ms": 18.3, "p95_ms": 120.4, "p99_ms": 480.0, "apdex": 0.97,
  "sparkline": [[1757757600000, 88.0]]}]}
```

### `GET /api/v1/apm/agents?from=&to=&service=&namespace=&environment=&upgrade=`
Language agents reporting each service since `from` and how their versions compare with the newest release (D-124,
[agent-updates.md](../operations/agent-updates.md)). Language agents are application dependencies and never update
themselves; `upgrade` carries the command. A separate endpoint (not a field of `GET /apm/services`) so the services
list stays cheap and registry checks run only where commands are shown; `upgrade=false` omits them.
```json
{"release": {"catalog": "ok", "channel": "stable", "latest": "0.1.31", "oldest_supported": "0.1.20", "notes_url": "…"},
 "services": [{"service_name": "web", "service_namespace": "", "environment": "prod", "status": "unsupported",
   "agents": [{"kind": "node", "distro_name": "openlog", "sdk_name": "opentelemetry", "sdk_language": "nodejs",
     "status": "unsupported", "instances": 4, "last_seen": "…", "versions_truncated": false, "instrumentation_modules": [],
     "versions": [{"version": "0.1.31", "status": "ok", "instances": 1, "spans": 120, "last_seen": "…"},
                  {"version": "0.1.9", "status": "unsupported", "instances": 3, "spans": 900, "last_seen": "…"}],
     "upgrade": {"package": "openlog-node", "version": "0.1.31", "command": "npm install openlog-node@0.1.31", "lang": "sh",
       "registry": "available", "registry_url": "…", "release_asset_url": "…", "docs_url": "…", "docs_section": "", "notes": []}}]}]}
```
- **Detection** (hourly ClickHouse aggregate `apm_agent_versions_1h` of the span resource, 30 days, no backfill):
  `telemetry.distro.name` `openlog` + `telemetry.sdk.language` → `kind` `node`, `python`, `java`, `dotnet`, `go`
  (`unknown` for other languages); `openlog-php` → `php`; anything else → `third_party` (versions are
  `telemetry.sdk.version`, never compared). `instances`: distinct `service.instance.id`, else `host.id` (approximate;
  an instance that changed version counts under both). Versions newest first, at most 20 (`versions_truncated`).
  `instrumentation_modules` (Go): `gin`, `echo`, `grpc` recognised from span scopes.
- **Comparison**: `release.latest` is the newest verified release of the organization's fleet channel (`stable` without
  fleet management) from the release catalog; `release.oldest_supported` is `compatibility.oldest_supported_agent` of
  this backend's release manifest, else of the latest release. `status`: `unsupported` < floor, `outdated` < latest,
  else `ok`; `unknown` for development builds (`0.0.0…`), non-SemVer versions and whenever `release.catalog` is
  `disabled` (static auth mode) or `unavailable` (offline, not fetched yet; `latest` null). Python PEP 440
  pre-releases (`0.2.0rc1`) are compared as SemVer. Agent and service `status` = worst version status.
- **Upgrade** (null for `third_party`, `unknown` and without `latest`): `node` `npm install openlog-node@X`, `python`
  `pip install -U "openlog-agent==X"` (PEP 440), `dotnet` `dotnet add package OpenLog.Agent --version X` — each from
  the registry only when `registry` is `available` (the onboarding check), else the release asset (`notes`
  `registry_fallback`); `go` `go get github.com/onuragtas/openlog/agents/go@vX` + detected instrumentation modules and
  `go mod tidy` (`go_modules`); `java` jar download URL of the release (`java_fleet_auto`, `docs_section`
  "Distribution and updates" of java-agent.md); `php` `.deb` (amd64) of the release (`php_fleet_auto`: fleet
  installation with `php_agent.mode: auto`).

### `GET /api/v1/apm/services/{service_name}`
`404` when the service has no data within retention.
```json
{"service_name": "orders", "apdex_t_ms": 500, "apdex_t_default": true,
 "instances": [{"service_namespace": "shop", "environment": "prod", "first_seen": "…", "last_seen": "…", "version": "1.4.2",
                "language": "go", "sdk_name": "opentelemetry", "resource_attributes": {"host.id": "…"}}],
 "hosts": [{"host_id": "…", "host_name": "web-1", "first_seen": "…", "last_seen": "…", "known": true}]}
```
`known`: the host has a host record (`GET /hosts/{host_id}` works).

### `GET /api/v1/apm/services/{service_name}/overview?transaction=&type=`
`{"step": "60s", "apdex_t_ms": 500, "totals": ApmRed, "series": [{"t": 1757757600000, …ApmRed}]}`; `transaction`/`type`
restrict to one transaction. Buckets without requests are omitted.

### `GET /api/v1/apm/services/{service_name}/transactions?sort=&dir=&type=&limit=&offset=`
`sort` = `time` (default: most time consumed) | `throughput` | `avg` | `slowest` (p95) | `errors` | `error_rate` | `apdex` | `name`; `limit` default 100, max 1000, see [Lists](#lists). The p95 and the Apdex come out of histograms, so the server reads the `OPENLOG_API_MAX_ROWS` transactions that consumed the most time, sorts those and cuts the page: past that many in a range, the order is complete only up to them. `time_share` is of every transaction read, so a row says the same on any page.
`{"apdex_t_ms": 500, "has_more": false, "transactions": [{"transaction_type": "web", "transaction_name": "GET /orders/{id}", "time_consumed_ms", "time_share", "max_ms", …ApmRed}]}`

### `GET /api/v1/apm/services/{service_name}/transaction?name=&type=`
`name` required.
```json
{"transaction_name": "GET /orders/{id}", "transaction_type": "", "step": "60s", "apdex_t_ms": 500, "totals": ApmRed,
 "max_ms": 1840.2, "series": [ApmPoint], "histogram": [{"from_ms": 17.4, "to_ms": 19.0, "count": 42}],
 "slowest": [{"trace_id", "span_id", "timestamp", "duration_ms", "is_error", "http_status_code", "service_name", "transaction_name"}]}
```
`histogram` lists the non-empty latency buckets (apm.md §4.1); `slowest` the 10 slowest entry spans in the range.

### `GET /api/v1/apm/services/{service_name}/errors?limit=&offset=&status=&assignee=&q=&sort=&dir=` · `GET /api/v1/apm/errors?service=&namespace=&environment=&…`
Error inbox ([apm.md](apm.md) §3.4): groups with occurrences in the range (and, for resolved/ignored/assignee
filters, groups with a matching workflow state), most frequent first (`limit` default 50, max 500). The second form
spans every service. `status` = `all` (default) or a comma-separated list of `unresolved`, `resolved`, `ignored`;
`assignee` = `any` (default), `none`, `me`, or a user id; `q` substring of type/message/service/span name (≤ 256
bytes); `sort` = `count` (default), `last_seen`, `first_seen`, `type`, `service`, `status`, `assignee`, `comments`, see [Lists](#lists). Response adds `counts` per status (after `assignee`
and `q`), `truncated` (the candidates were capped, or there is another page), `capped`, `has_more` and `workflow` (`false` without PostgreSQL: every group unresolved, no mutations). Resolved
groups are checked for regressions (and reopened) on every read. The workflow fields live in PostgreSQL, so the server gathers the 2000 groups most frequent in the range and at most 500 from the workflow store, sorts those and cuts the page: `capped` says the first of those was hit, and a group past it is in no sort or page.
```json
{"step": "60s", "groups": [{"group_id": "9f3c2a71d4b84e0f", "error_type": "*errors.errorString",
  "message": "order <n>: inventory shard <n> unavailable", "count": 12, "total_count": 480, "first_seen": "…",
  "last_seen": "…", "last_trace_id": "…", "last_span_name": "GET /orders/{id}", "sparkline": [[1757757600000, 2]]}]}
```
`count` is in the range, `total_count`, `first_seen`, `last_seen` over retention. Every group also has
`service_name`, `service_namespace`, `environment` and the workflow fields `status`, `assignee`
(`{"user_id", "email", "name"}` or `null`), `resolved_at`, `resolved_in_version`, `resolved_by_email`,
`regressed_at`, `regression_count`, `comment_count`, `updated_at`, `updated_by_email`.

### `GET /api/v1/apm/services/{service_name}/errors/{group_id}`
`400` unless `group_id` is 16 hex digits, `404` for an unknown group. Group fields above plus `last_message` (raw),
`stacktrace` (newest sample), `last_span_id`, `series` (`[[ms, count]]`) and `samples` (newest 20 error spans in the
range: `{"trace_id", "span_id", "timestamp", "span_name", "transaction_name", "duration_ms", "message", "version", "host_id"}`),
the workflow fields above, `affected` (`{"versions", "hosts", "containers", "transactions"}`, each the top 20
`{"value", "name", "count", "first_seen", "last_seen"}` over retention; `name` = host or container name),
`comments` and `activity` (the group's audit events `{"action", "actor_email", "details", "created_at"}`, newest first,
at most 50) and `workflow`.

### `PATCH /api/v1/apm/errors/groups` `{"group_ids": [...], "status"?, "assignee_user_id"?, "resolved_in_version"?}`
Member, admin or owner, API keys with such a role too (`403` for viewers; CSRF as usual for sessions; `404` in static auth mode). 1–500
group ids (16 hex digits; unknown ids → `404`); at least one change. `status` `unresolved`/`resolved`/`ignored`;
`assignee_user_id` a member's id (`400` otherwise) or `""` to unassign; `resolved_in_version` (≤ 256 bytes) only with
`status: "resolved"`. Returns `{"groups": [{"group_id", "service_name", "service_namespace", "environment", …workflow fields}]}`.
Audit event `apm.error_group.update` per changed group.

### `GET /api/v1/apm/errors/groups/{group_id}/comments` · `POST …/comments` `{"body"}` · `DELETE …/comments/{comment_id}`
`{"comments": [{"id", "author_user_id", "author_email", "author_name", "body", "created_at"}]}`, oldest first. `POST`
(member+, body 1–4000 bytes, `201` with the comment; audit `apm.error_group.comment`); `DELETE` by the author or an
admin/owner (`204`, else `404`; audit `apm.error_group.comment_delete`).

### `GET /api/v1/apm/services/{service_name}/deployments?from=&to=&gap=`
`service.version` changes in the range ([apm.md](apm.md) §12), oldest first; `gap` 5m–24h (default 30m):
`{"gap_seconds": 1800, "deployments": [{"timestamp", "t": 1757757600000, "service_namespace", "environment", "version": "1.4.3", "previous_version": "1.4.2", "initial": false, "rollback": false}]}`

### `GET /api/v1/apm/services/{service_name}/deployments/compare?at=&window=`
`at` required (RFC3339 or ms, truncated to the minute, `400` unless in the past); `window` 5m–24h (default 30m).
`{"at", "window_seconds", "apdex_t_ms", "before": {"from", "to", …ApmRed}, "after": {"from", "to", …ApmRed}, "new_error_groups": [{"group_id", "error_type", "message", "first_seen", "total_count"}]}`
(`after` ends at now at the latest; new groups = first seen in `after`, top 20 by total count).

### `GET /api/v1/apm/services/{service_name}/databases?sort=&dir=&db_system=&limit=&offset=`
`sort` = `time` (default) | `calls` | `slowest` (avg) | `errors` | `error_rate` | `max` | `statement` | `database`, see [Lists](#lists). `time_share` is of the page.
`{"has_more": false, "queries": [{"db_system": "postgresql", "db_name": "orders", "db_operation": "SELECT", "statement": "SELECT … WHERE id = ?", "calls", "throughput", "errors", "error_rate", "avg_ms", "p95_ms", "max_ms", "time_consumed_ms", "time_share"}]}`

### `GET /api/v1/apm/db-queries?sort=&q=&service=&db_system=&environment=&limit=`
The same rows across every service, with `"services": ["orders", "billing"]` on each: what the **Databases** screen shows when there is no connection to the
database server. `q` matches part of the statement.

### `GET /api/v1/apm/db-queries/plans?statement=&db_system=&service=`
`{"plans": [{"plan", "service", "generic", "captured_at", "trace_id"}]}`: plans an agent captured for this normalized statement, newest first, at most 5
([apm.md](apm.md) §7.1). Empty unless an agent has explaining turned on.

### `GET /api/v1/apm/services/{service_name}/hosts`
`{"hosts": [...]}` (shape as in the service object).

### `GET /api/v1/apm/services/{service_name}/containers?from=`
Containers whose span resources carried `container.id` for the service since `from` (apm.md §1), newest first. `known`:
the container has infra agent data (Containers); `state`, `reporting` and the latest `cpu_utilization`, `memory_usage`,
`memory_limit` are set only then.
`{"containers": [{"container_id", "name", "host_id", "host_name", "first_seen", "last_seen", "known", "state", "reporting", "cpu_utilization", "memory_usage", "memory_limit"}]}`

### `GET /api/v1/apm/services/{service_name}/settings` · `PUT …/settings` `{"apdex_t_ms": 300}`
`{"service_name", "service_namespace", "environment", "apdex_t_ms", "is_default", "updated_at", "updated_by_email"}`.
The key is (`service_name`, `namespace`, `environment` query parameters, missing = `''`); a row with empty namespace and
environment applies to all of them unless a more specific row exists. `PUT` needs an admin or owner, an API key with
that role included (`403` otherwise; CSRF as usual for sessions; it is the same permission as `PATCH /orgs/current`),
`apdex_t_ms` an integer 1..600000 (`400`), writes the audit event
`apm.service_settings.update`; not available with `OPENLOG_AUTH_MODE=static` (`404`, `GET` returns the default).

### `GET /api/v1/apm/sampling` · `PUT /api/v1/apm/sampling` `{"policy": {…}, "version": 3}`
The organization's tail sampling policy ([apm.md](apm.md) §4.2, D-075):
`{"enabled": true, "policy": {"enabled", "baseline_ratio", "max_spans_per_second", "rules": [{"name", "type", "ratio", …}]}, "is_default", "version", "updated_at", "updated_by_email"}`.
`enabled` is `OPENLOG_TAILSAMPLING_ENABLED` of the api. `is_default` (version 0) when nothing is stored.
`PUT` requires an admin or owner, an API key with that role included (`403`; the same permission as `PATCH /orgs/current`), a valid policy (`400`: unknown fields, ratios outside 0..1, duplicate/reserved rule names, missing rule fields), and the version that was edited (`409 conflict` when the stored version differs). It writes the audit event `apm.tail_sampling.update` and returns the stored state. Not available with `OPENLOG_AUTH_MODE=static` (`404`; `GET` returns the keep-all default).

### `POST /api/v1/apm/sampling/preview` `{"policy": {…}, "window_minutes": 60}`
Estimates what a policy would keep of the traces stored in the last `window_minutes` (1..1440, default 60). At most 20 000 traces are examined, as a hash sample of trace ids; each weighs its adjusted count:
`{"window_minutes", "traces_examined", "sampled_fraction", "estimated_traces", "kept_trace_ratio", "kept_span_ratio", "rules": [{"name", "matched_trace_ratio", "kept_trace_ratio"}]}`
(the last entry is `baseline`). The rate limit is not simulated. Needs read access to telemetry.

### `GET /api/v1/apm/hosts/{host_id}/services?from=`
Services whose resources carried `host.id` since `from` (default 24h ago):
`{"services": [{"service_name", "service_namespace", "environment", "first_seen", "last_seen"}]}`. Unknown hosts → empty list.

### `GET /api/v1/apm/map/path?service=&transaction=&namespace=&environment=&from=&to=`
`service` and `transaction` required. `{"trace_count": 50, "nodes": ["service:frontend|shop|prod", …], "edges": ["service:frontend|shop|prod->db:postgresql/orders", …]}`:
ids of `GET /apm/map` used by up to 50 traces of the transaction ([apm.md](apm.md) §5.1).

### `GET /api/v1/apm/map?service=&namespace=&environment=`
```json
{"nodes": [{"id": "service:orders|shop|prod", "type": "service", "name": "orders", "service_namespace": "shop",
            "environment": "prod", "requests", "throughput", "error_rate", "avg_ms", "p95_ms", "apdex", "host_count": 2, "container_count": 3},
           {"id": "db:postgresql/orders", "type": "db", "name": "postgresql/orders", "service_namespace": "", "environment": "", …}],
 "edges": [{"id": "service:frontend|shop|prod->service:orders|shop|prod", "source": "…", "target": "…", "target_type": "service",
            "calls", "throughput", "errors", "error_rate", "avg_ms", "p95_ms"}]}
```
Node `type` ∈ `service`, `db`, `external`, `messaging`; dependency node RED is the sum of its incoming edges.
`host_count`/`container_count`: hosts and containers linked to a service node since `from` (0 for dependencies).
Without `service`, `namespace`/`environment` filter the whole map (sources and trace-linked targets). `service`
restricts the map to edges touching that service.

### `GET /api/v1/apm/traces?service=&namespace=&environment=&transaction=&type=&min_duration_ms=&max_duration_ms=&error=&attr.<key>=&sort=&dir=&limit=&offset=`
Entry spans in the range (`sort` = `timestamp` (default, newest first) | `duration`; `limit` default 50, max 500). It pages with `offset` and not with a `cursor` as `POST /traces/query` does, so a span arriving between two pages moves the rest by one. A transaction name or a status has no sort here. Without
`service`, one row per trace. `error` = `true`|`false`. `attr.<key>=<value>`: exact match on a span attribute (at most 10;
key ≤ 256 bytes, one value ≤ 1024 bytes; `400` otherwise). Open results with `GET /traces/{trace_id}` and correlated
logs with `GET /logs?trace_id=`.
`{"has_more": false, "traces": [{"trace_id", "span_id", "timestamp", "duration_ms", "is_error", "http_status_code", "service_name", "service_namespace", "environment", "transaction_type", "transaction_name"}]}`

## Fleet (agent updates)

Agent update policy, rollouts and agents of the caller's organization ([releases-updates.md](releases-updates.md)
§3–§4, tables: [postgres.md](postgres.md#fleet-agent-updates-0002_fleet)). Reads need any role (API keys too);
changes need a signed-in admin or owner (`403` otherwise, CSRF as usual). Not available with
`OPENLOG_AUTH_MODE=static` (`404`). Changes reach ingest within `OPENLOG_FLEET_POLICY_CACHE_TTL` and the rollout
controller within `OPENLOG_FLEET_CONTROLLER_INTERVAL`. Every change is written to the audit log (`fleet.*`).

### `GET /api/v1/fleet/policy` · `PUT /api/v1/fleet/policy`
```json
{"mode": "auto", "channel": "stable", "target": "latest", "pinned_version": null, "waves": [10, 50, 100],
 "wave_soak_minutes": 60, "halt_failure_rate": 0.05,
 "maintenance_windows": [{"days": ["sat", "sun"], "start": "02:00", "end": "05:00"}],
 "php_agent": {"mode": "manual", "version": "agent", "reload": "none", "exclude_bins": [], "changed_at": null},
 "java_agent": {"mode": "manual", "version": "agent", "changed_at": null},
 "is_default": false, "updated_at": "…", "updated_by_email": "…"}
```
`php_agent` controls installing the PHP agent through the infra agent ([php-agent.md](php-agent.md) §7.3): `mode`
`off` (fleet installations are removed) · `manual` (default: runtime inventory only) · `auto` (install and upgrade
where a supported PHP runtime is found); `version` `agent` (each host gets the PHP agent of its infra agent version)
or a SemVer version (must be a verified release when the catalog is loaded); `reload` `none` · `graceful` (PHP-FPM /
Apache reload after a change); `exclude_bins` globs (at most 50). Hosts follow the policy's `waves` and
`wave_soak_minutes` starting at the later of `changed_at` (set by the server when the section changes) and the
target's release time, and its maintenance windows. A `PUT` without `php_agent` keeps the stored section.

`java_agent` keeps `openlog-javaagent.jar` current through the infra agent ([java-agent.md](java-agent.md) §2):
`mode` `off` (fleet installations are removed once no JVM uses them) · `manual` (default: JVM inventory only) · `auto`
(install and upgrade the jar behind `link_path`); `version` `agent` or a SemVer version (verified release when the
catalog is loaded; pinning an older version within the rollback floor is the fleet-ordered rollback). Waves, soak time
and maintenance windows apply as for `php_agent`. A `PUT` without `java_agent` keeps the stored section.

`PUT` takes the policy fields and returns the stored policy. `400 invalid_argument`: unknown mode/channel/target,
`waves` not strictly increasing in 1..100 or not ending at 100 (1–20 waves), `wave_soak_minutes` outside 0..43200,
`halt_failure_rate` outside 0..1, bad windows (`days` ∈ `mon`…`sun`, empty = every day; `HH:MM`, `end` may be
`24:00`, `end <= start` spans midnight; at most 50), `target=pinned` without `pinned_version`, or a pinned version
that is not a verified release (checked when the release catalog is loaded). `pinned_version` is ignored (null)
for other targets; a leading `v` is removed.

### `GET /api/v1/fleet/summary`
Counts over agents that synced within `OPENLOG_FLEET_HOST_STALE_AFTER` (`total_hosts` counts all):
```json
{"total_hosts": 52, "active_hosts": 50, "update_capable": 46,
 "not_update_capable": [{"reason": "container", "hosts": 4}], "outdated": 30, "unsupported": 2,
 "in_progress": 3, "failed": 1, "held": 1, "pinned": 0,
 "versions": [{"version": "0.4.0", "hosts": 20, "latest": true, "outdated": false, "supported": true}],
 "latest": {"stable": {"version": "0.4.0", "channel": "stable", "released_at": "…", "notes_url": "…"}, "beta": null},
 "target": {"version": "0.4.0", …} | null, "oldest_supported_version": "0.2.0", "policy_mode": "auto",
 "update_available": true, "stale_after_seconds": 86400,
 "catalog": {"status": "ok|pending|error|disabled", "source": "…", "checked_at": "…", "last_success_at": "…",
             "error": "", "releases": 7, "warnings": []},
 "current_rollout": Rollout | null}
```
- `not_update_capable.reason` is the agent's `install_method` (`container`, `dev`, …; `unknown` when empty).
- `outdated`: running version below the policy target (`target=patch`: below the newest patch of its minor).
  `unsupported`: below `compatibility.oldest_supported_agent` of this backend's release (or of the newest stable
  release when this version is not in the catalog); unparsable versions are unsupported.
- `target` is null for `target=patch` or when the target is not in the catalog. `update_available` = `outdated > 0`
  (shown by the UI in `notify` mode).

### `GET /api/v1/fleet/hosts?version=&state=&q=&limit=&cursor=`
Ordered by host name then id; `limit` default 100, max 1000; `next_cursor` (opaque) or null. `version` matches
the reported version exactly, `state` the reported update state, `q` a substring of host name or id.
```json
{"hosts": [{"host_id": "…", "host_name": "web-1",
  "agent": {"name": "openlog-infra-agent", "version": "0.3.0", "commit": "…", "os": "linux", "arch": "amd64",
            "install_method": "tarball", "update_capable": true},
  "update": {"state": "failed", "from_version": "0.3.0", "to_version": "0.4.0", "error": "self-test failed", "changed_at": "…"},
  "first_seen_at": "…", "last_sync_at": "…", "rollout_id": "…" | null,
  "override": {"action": "pin", "version": "0.3.1", "updated_at": "…"} | null,
  "outdated": true, "supported": true, "status": "already_failed", "status_target": "0.4.0" | null,
  "php_agent": {"reported": true, "mode": "auto", "agent_mode": "auto", "source": "remote", "capable": true, "reason": "",
    "managed_by": "fleet", "version": "0.4.0" | null,
    "runtimes": [{"bin": "/usr/sbin/php-fpm8.2", "version": "8.2.29", "api": "20220829", "zts": false, "debug": false,
      "libc": "glibc", "scan_dir": "/etc/php/8.2/fpm/conf.d", "module": "20220829-nts-glibc", "supported": true,
      "enabled": true, "loaded": true, "excluded": false}],
    "update": {"operation": "upgrade", "version": "0.4.0", "state": "applied", "error": "", "changed_at": "…"} | null,
    "override": {"mode": "auto", "updated_at": "…"} | null, "status": "up_to_date", "status_target": "0.4.0" | null},
  "java_agent": {"reported": true, "mode": "auto", "agent_mode": "auto", "source": "remote", "capable": true, "reason": "",
    "managed": true, "version": "0.4.0" | null, "state": "restart_pending", "detail": "1 JVM(s) still run an older Java agent: …",
    "link_path": "/opt/openlog/openlog-javaagent.jar", "link_state": "managed",
    "jvms": [{"pid": 4242, "name": "java", "command": "java -jar shop.jar", "agent_path": "/opt/openlog/openlog-javaagent.jar",
      "loaded_version": "0.3.0", "managed": true, "restart_pending": true, "started_at": "…", "container": false}],
    "update": {"operation": "upgrade", "version": "0.4.0", "state": "applied", "error": "", "changed_at": "…"} | null,
    "override": {"mode": "auto", "updated_at": "…"} | null, "status": "up_to_date", "status_target": "0.4.0" | null},
  "ebpf_profiler": {"version": "0.1.164" | null, "behind": true, "managed": "package", "mode": "update", "active": false,
    "state": "held", "detail": "openlog-ebpf-profiler.service is disabled on this host, …",
    "update": {"operation": "upgrade", "version": "0.4.0", "state": "applied", "error": "", "changed_at": "…"} | null} | null}],
 "next_cursor": null}
```
`php_agent.status` is the PHP agent decision (same inputs as the sync response): `offer` (installs `status_target`
at its next sync), `up_to_date`, `mode_off`, `manual`, `not_reported` (agent too old to report PHP runtimes),
`not_capable` (no privileged pre-start step, container, no release keys), `managed_elsewhere` (installed by a
deb/rpm/apk package or by hand: never changed), `no_php`, `invalid_version`, `no_catalog`, `target_unavailable`,
`no_artifact`, `already_failed` (rolled back on the host), `not_in_wave`, `outside_window`. `update.state`:
`downloading`, `restarting`, `confirming` (health check pending), `applied`, `failed`, `rolled_back`, `uninstalled`.
`status` is the update decision for the host right now: `offer` (will get `status_target` on its next sync),
`not_in_wave`, `outside_window`, `hold`, `not_capable`, `up_to_date`, `already_failed`, `incompatible` (no upgrade
path from its version / below the rollback floor), `no_artifact` (platform), `rollout_paused`, `rollout_halted`,
`rollout_outdated`, `not_in_rollout`, `no_rollout`, `notify_only`, `mode_off`, `no_catalog`, `target_unavailable`,
`invalid_version`.

### `PUT /api/v1/fleet/hosts/{host_id}/override` `{"action": "hold"|"pin", "version"}` · `DELETE …/override`
`PUT` returns `{"action", "version", "updated_at"}`; `404` for a host that never synced; `400` for another action or
a pin version that is not a verified release. `DELETE` is idempotent (`204`). A pinned host moves to its version
(upgrade or, down to the rollback floor, rollback) regardless of waves, within maintenance windows, and is not part
of fleet rollouts.

### `PUT /api/v1/fleet/hosts/{host_id}/php-agent` `{"mode": "off"|"manual"|"auto"}` · `DELETE …/php-agent`
Enables (`auto`) or disables (`off`, removes a fleet installation) the PHP agent on one host regardless of the
policy's `php_agent.mode`; an `auto` override skips waves (maintenance windows still apply). `PUT` returns
`{"mode", "updated_at"}`; `404` for a host that never synced; `400` for another mode. `DELETE` is idempotent (`204`)
and returns the host to the policy. Audit `fleet.php_agent_override.set` (`details.mode`) /
`fleet.php_agent_override.delete`.

`java_agent.state` is what the host reports: `installed`, `staged` (download or hand-over in progress),
`restart_pending` (JVMs still run an older version — restart those applications to load the new one; Windows: the
link copy is locked), `unmanaged` (`link_path` is a jar the infra agent did not install; `detail` explains how to
adopt it), `error`, `not_found`; empty when not reported. `java_agent.status` is the decision (same inputs as the
sync response): `offer`, `up_to_date`, `mode_off`, `manual`, `not_reported`, `not_capable`, `invalid_version`,
`no_catalog`, `target_unavailable`, `no_artifact`, `already_failed`, `not_in_wave`, `outside_window`.

`ebpf_profiler` is the whole-host profiler, which the infra agent keeps at its own version
([ebpf-profiler.md](ebpf-profiler.md) §8); `null` when none is installed or the agent does not report it. `behind`: older
than the infra agent of the host. `managed`: `fleet` (the infra agent put this version there) or `package`. `state`:
`installed`, `staged`, `inactive` (not running), `held` (the host's owner stopped or disabled it, or gave it a unit file of
their own), `unmanaged` (the mode leaves it alone), `error`; `detail` explains it. `version` is `null` for a package next to
an infra agent up to 0.1.177.

### `PUT /api/v1/fleet/hosts/{host_id}/java-agent` `{"mode": "off"|"manual"|"auto"}` · `DELETE …/java-agent`
The host's Java agent mode instead of the policy's `java_agent.mode`; an `auto` override skips waves (maintenance
windows still apply). `PUT` returns `{"mode", "updated_at"}`; `404` for a host that never synced; `400` for another
mode. `DELETE` is idempotent (`204`). Audit `fleet.java_agent_override.set` (`details.mode`) /
`fleet.java_agent_override.delete`.

### `GET /api/v1/fleet/rollouts?limit=`
Newest first (default 20, max 100): `{"rollouts": [Rollout]}`.
```json
{"id": "…", "action": "upgrade", "from_version": "0.3.0", "to_version": "0.4.0", "targets": {},
 "waves": [10, 50, 100], "current_wave": 1, "wave_percent": 50, "wave_started_at": "…", "next_wave_at": "…" | null,
 "wave_soak_minutes": 60, "halt_failure_rate": 0.05, "state": "halted",
 "state_reason": "failure rate 4/30 reached the halt threshold 5%",
 "counters": {"pending": 20, "attempted": 30, "succeeded": 26, "failed": 3, "rolled_back": 1},
 "created_by_email": null, "created_at": "…", "updated_at": "…", "ended_at": null}
```
`to_version` is null for `target=patch` rollouts (per-minor `targets`). `created_by_email` null = created by the
rollout controller. `next_wave_at` is set for an active rollout that has further waves (the wave advances then if
the failure rate allows).

### `POST /api/v1/fleet/rollouts/{id}/pause` · `POST /api/v1/fleet/rollouts/{id}/resume`
Return the rollout. Pause: only `active` (`409 failed_precondition` otherwise). Resume: `paused` or `halted`; the
soak time of the current wave restarts, and for a halted rollout the failures so far are acknowledged (no longer
counted towards the halt threshold). `404` for unknown ids.

### `POST /api/v1/fleet/rollouts/{id}/deploy-now`
"Deploy now": returns the rollout moved to its last wave (100 %), `wave_started_at` = now, `next_wave_at` null.
Only an `active` rollout that is not in its last wave (`409 failed_precondition` otherwise). The halt threshold and
the policy's maintenance windows still apply; agents get the update at their next sync, and agents waiting for a
wave are told to sync every `OPENLOG_FLEET_ROLLOUT_SYNC_INTERVAL` (60 s). Audit `fleet.rollout.deploy_now`
(`details.from_wave`, `wave`, `percent`).

### `POST /api/v1/fleet/rollback` `{"to_version"}`
Creates a rollback rollout (`201`, Rollout) from the current upgrade rollout's target (or the newest running version)
down to `to_version`, with the policy's waves; it supersedes the open rollout. `400`: not a verified release or not
lower than that version. `409`: catalog unavailable, no agent runs a newer version, or `to_version` is below the
`rollback_floor` of the version rolled back from. The controller does not start a new upgrade to the version rolled
back from; a newer release does.

## Host identity

Whether a host's data is proven to come from it ([host-identity.md](host-identity.md)). Reads need any role (API keys too); changes need an admin
or owner, on a device after a [step-up](#step-up-on-a-device): API keys get `403`. Not available with `OPENLOG_AUTH_MODE=static` (`404`). Ingest
follows a change within 30 seconds.

### `GET /api/v1/host-identity` · `PUT /api/v1/host-identity` `{"mode": "off"|"observe"|"enforce"}`
```json
{"mode": "observe", "counts": {"active": 41, "revoked": 0, "unapproved": 2, "pending": 1, "failing": 2, "unenrolled": 3}}
```
`pending`: hosts for which another key waits for a decision. `unapproved`: hosts with an accepted key that get no integration passwords because
nobody approved them ([host-identity.md](host-identity.md) §8). `failing`: hosts with a failed check in the last 24 hours, which is what `enforce`
would refuse. `unenrolled`: agents that synced in the last 24 hours and have no key. Audit `host_identity.mode`.

### `GET /api/v1/host-identity/hosts?state=&q=&limit=&cursor=`
Hosts with a key, by host id. `state`: `pending`, `unapproved`, `failing`, `revoked` or absent for all; `q` a substring of host name or id; `limit` default 100, max
500; `next_cursor` or null.
```json
{"hosts": [{"host_id": "…", "host_name": "db-1", "fingerprint": "…64 hex…", "status": "active", "enrolled_at": "…", "enrolled_from": "192.0.2.10",
            "last_verified_at": "…" | null, "approved_at": "…" | null, "approved_by_email": "…" | null, "revoked_at": null, "passwords_allowed": true,
            "other_keys": [{"fingerprint": "…", "status": "pending", "requests": 42, "first_seen_at": "…", "last_seen_at": "…", "last_address": "192.0.2.11"}],
            "failures": [{"reason": "key_mismatch", "requests": 42, "first_at": "…", "last_at": "…", "last_address": "192.0.2.11"}]}],
 "next_cursor": null}
```
`other_keys` lists the pending ones first. Clients show a `reason` or `status` they do not know as it is.

### `GET /api/v1/host-identity/hosts/{host_id}`
`{"mode": "observe", "host": Host | null}`: `null` when no key is bound to the host id.

### `POST /api/v1/host-identity/hosts/{host_id}/approve` · `…/reject` · `…/revoke` `{"fingerprint"}`
Return the host. `reject` decides about one of `other_keys`, `revoke` about the host's own key, `approve` about either: one of
`other_keys` becomes the host's key, and the host's own key stays. Either way the host may receive integration passwords from then on. `400` when the fingerprint is not 64 hex
digits, `404` when the host has no such key, `409` when a key to revoke is no longer the host's. Audit `host_identity.approve`, `.reject`, `.revoke`.

### `DELETE /api/v1/host-identity/hosts/{host_id}`
Forgets the host's key and its records (`204`); the next key that signs for the host id is bound. Audit `host_identity.forget`.

## Integration settings

Endpoints and credentials of infra agent integrations (`nginx`, `redis`, `mysql`, `postgresql`, `docker`, `mssql`, `iis`) for all hosts
of the caller's organization or for one host, delivered to agents through sync ([releases-updates.md](releases-updates.md)
§3, table: [postgres.md](postgres.md#integration-settings-0008_integration_settings)). Same permissions as Fleet: reads
need any role (API keys too); changes need an admin or owner, an API key with that role included (`403` otherwise, CSRF as usual for sessions). Not available with
`OPENLOG_AUTH_MODE=static` (`404`). Changes reach agents within `OPENLOG_FLEET_POLICY_CACHE_TTL` plus one sync interval.
Every change is audited (`integration_setting.*`). `host_id` is the agent's host id (the `host_id` of `/hosts` and
`/fleet/hosts`, the `host.id` resource attribute).

IntegrationSetting:
```json
{"id": "…", "host_id": "…" | null, "integration": "redis",
 "match": {"port": 6380 | null, "container": "", "endpoint": "", "instance": ""},
 "enabled": true, "endpoint": "127.0.0.1:6380", "username": "default", "password_set": true,
 "database": "", "databases": [], "created_at": "…", "updated_at": "…", "updated_by_email": "admin@example.com"}
```
The password is write-only: it is never returned (`password_set` tells whether one is stored) or logged.

### `GET /api/v1/integrations/settings?host_id=`
Without `host_id`: every setting of the organization (all-hosts settings first, then by host id). With `host_id`: the
settings that apply to that host, in the order the agent applies them (all-hosts settings, then the host's; without a
match first; then by creation time), and the host's revisions:
```json
{"items": [IntegrationSetting],
 "host": {"host_id": "h1", "revision": "sha256:…", "applied_revision": "sha256:…", "applied_at": "…",
          "remote_config_disabled": false, "passwords_withheld": ""} | null}
```
- `revision`: the revision sync sends this host now. `applied_revision`: the revision the agent reported in its last
  sync (`""` = none yet, or the host never synced); `applied_at`: that sync's time (null when `applied_revision` is
  `""`). The agent runs the current settings when `applied_revision == revision`. A saved change is pending until the
  agent's next sync.
- `remote_config_disabled`: the agent reported `"disabled"` (remote config turned off in its config file).
- `passwords_withheld`: why settings with a password are not sent to this host: `identity_off`, `no_key` or `not_approved`
  ([host-identity.md](host-identity.md) §8); `""` when they are sent, or when none has a password.
- `400` for a `host_id` over 256 bytes.

### `POST /api/v1/integrations/settings` · `PUT /api/v1/integrations/settings/{id}` · `DELETE …/{id}`
```json
{"host_id": "h1" | null, "integration": "postgresql",
 "match": {"port": 5432, "container": "", "endpoint": "", "instance": ""},
 "enabled": true, "endpoint": "127.0.0.1:5432", "username": "monitor", "password": "…" | null,
 "database": "postgres", "databases": ["app"]}
```
`POST` → `201` IntegrationSetting; `PUT` → `200` (replaces every non-secret field: omitted fields become empty,
`enabled` defaults to true); `DELETE` → `204`. Only `integration` is required; `host_id` null or `""` = all hosts.
`password`: omitted or null keeps the stored password on `PUT` (none on `POST`), `""` clears it, a value replaces it;
changing to an integration without passwords clears it. `404` for an unknown id. A stored password is not sent to a new place: a
`PUT` that changes `endpoint`, `host_id`, `integration` or `match` and omits the password of a setting that has one is refused (`400`).

- `400 invalid_argument`: unknown integration; a non-empty field the integration does not use (nginx: `endpoint`;
  redis, mysql: `endpoint`, `username`, `password`; postgresql: also `database`, `databases`; docker: only `enabled` and
  `match`); nginx `endpoint` not an `http(s)` URL with a host; other endpoints not `host:port` or
  `unix:/absolute/path`; `match.port` outside 1–65535; a string over 512 bytes or with control characters;
  more than 64 `databases` or an empty entry; `host_id` over 256 bytes.
- `409 already_exists`: another setting has the same host scope, integration and match.
- `409 failed_precondition`: a password was given but `OPENLOG_SECRETS_KEY` is not configured.

## Cloud connections

Metrics of managed cloud services (AWS, Azure, GCP) of the caller's organization (PostgreSQL
`cloud_connections`, `0092_cloud_connections`; D-135). PostgreSQL auth mode only (`404` otherwise). Reads: any
role and API keys. Changes: admins and owners, an API key with the admin role included (`403` otherwise) — a
connection stores cloud credentials and spends money at the provider. At most 50 connections per organization
(`409`). Audit: `cloud_connection.{create,update,delete}`.

A connection names one cloud account, the **scopes** to cover (AWS regions, Azure subscriptions, GCP projects)
and the **services** to collect. The api **leader** polls every scope on its own schedule; the claim advances
the schedule row in the same statement, so a scope is never polled twice per interval — here a duplicate poll
is a duplicate bill at the provider. One scope failing never stops the others: each is its own schedule row
with its own status, error and backoff.

**Credentials are write-only.** They are stored encrypted (AES-256-GCM with `OPENLOG_SECRETS_KEY`, AAD
`org_id/id`, the same mechanism as integration settings) and never appear in a response, a log or an audit
detail; `credentials_set` says whether any are stored and `credentials_key_id` which key encrypted them.
Saving credentials while `OPENLOG_SECRETS_KEY` is unset is `409 failed_precondition`, and a connection without
stored credentials is never polled.

**The collected data points are ordinary metrics.** Every value is written to `metrics` with the same columns
and the same `series_id` the processor computes for OTLP data points, so the Metrics Explorer, the metric
alert rules ([alerting.md](alerting.md) §2.2) and dashboards use them with no new path, and `metrics_1m` keeps
them for 395 days ([apm.md](apm.md) §8). Naming and attributes:
[semantic-conventions.md](semantic-conventions.md) §9.

**Guardrails.** These provider APIs are billed per request and rate-limit hard, so one poll of one scope is
bounded by `max_metrics_per_poll` and `max_api_calls_per_poll`; throttling is retried with an exponential
backoff (the provider's `Retry-After` when it gives one); rejected credentials are **not** retried; and a
scope that keeps failing is polled exponentially less often, up to 30 minutes
([config.md](config.md#cloud-connections-api-allinone-d-135)). A poll that reached a cap, or that could not
read some services or resources, is recorded as `partial`, never `ok`.

### `GET /api/v1/cloud/providers`
The catalog the connection form is built from: what one scope is called, the credential fields to ask for
(`secret` fields are password inputs and are never prefilled) and the services that can be collected.
`secrets_configured` is false when `OPENLOG_SECRETS_KEY` is unset, in which case credentials cannot be saved.
```json
{"providers": [{"id": "aws", "scope_label": "region",
  "credentials": [{"key": "access_key_id", "required": true, "secret": false},
                  {"key": "secret_access_key", "required": true, "secret": true},
                  {"key": "session_token", "required": false, "secret": true}],
  "services": [{"id": "rds", "metrics": 8}, {"id": "s3", "metrics": 2}, {"id": "lambda", "metrics": 5}]}],
 "secrets_configured": true, "test_supported": true}
```
Services: AWS `rds`, `s3`, `lambda`, `sqs`, `dynamodb`, `elb`, `elasticache`; Azure `azure_sql`,
`azure_storage`, `azure_vm`, `azure_functions`, `azure_cosmos`; GCP `cloud_sql`, `gcs`, `cloud_functions`,
`pubsub`, `gce`.

### `GET /api/v1/cloud/connections` · `POST` · `GET|PUT|DELETE /api/v1/cloud/connections/{id}`
Body of POST/PUT: `{"name" (1–200), "provider": "aws"|"azure"|"gcp", "ingest_mode"?: "poll"|"push" (default
poll), "enabled"? (default true), "scopes" (1–50; letters, digits, -, _, .), "services" (1–50 ids of
the provider's catalog), "poll_interval_seconds"? (default 300, 60–86400), "max_metrics_per_poll"? (default
5000, 100–200000), "max_api_calls_per_poll"? (default 200, 1–5000), "credentials"? (the provider's fields;
omitted on PUT keeps the stored ones, and is required when the provider changes)}`.

`status` is the schedule row per scope: the last poll (straight from PostgreSQL) and when the next one is due.
`ingest_mode` is `poll` today; `push` is reserved for provider-side delivery and is stored but not collected,
so a connection can gain it without a migration.
```json
{"connections": [{"id": "…", "name": "Production AWS", "provider": "aws", "ingest_mode": "poll",
  "enabled": true, "scopes": ["eu-central-1", "us-east-1"], "services": ["rds", "lambda"],
  "poll_interval_seconds": 300, "max_metrics_per_poll": 5000, "max_api_calls_per_poll": 200,
  "credentials_set": true, "credentials_key_id": "a1b2c3d4",
  "created_by_email": "ada@example.com", "updated_by_email": "ada@example.com",
  "created_at": "…", "updated_at": "…",
  "status": [{"scope": "eu-central-1", "next_run_at": "…", "last_run_at": "…", "last_status": "ok",
              "last_error": "", "last_metrics": 412, "last_api_calls": 6, "last_duration_ms": 1830.4,
              "consecutive_errors": 0}]}],
 "secrets_configured": true, "test_supported": true}
```
- `400 invalid_argument`: an unknown provider or service, a service of another provider, an empty or
  oversized scope list, a value outside the bounds above, or a credential field the provider does not use
  (the field path is in the message, e.g. `credentials.tenant_id`).
- `409 failed_precondition`: the connection limit, or `OPENLOG_SECRETS_KEY` is not configured.

### `POST /api/v1/cloud/connections/test`
`{"connection_id"?, "provider"?, "scope"?, "credentials"?}` — makes one cheap provider call and stores
nothing. With `credentials` it tests what is being typed into the form; with `connection_id` alone it tests
the stored credentials, so an edit never has to re-send a secret (`scope` then defaults to the connection's
first scope). A credential the provider rejects is a **normal outcome**: `200` with `ok: false` and the
provider's message, so the form shows it inline. Only a malformed request (`400`), an unknown connection
(`404`) or a missing secrets key (`409`) is an error status.
```json
{"ok": false, "error": "aws: not authorized to perform cloudwatch:ListMetrics"}
```

### `GET /api/v1/cloud/connections/{id}/runs?scope=&limit=`
The recent polls, newest first (at most 200 are kept per connection): what each scope collected, how many
provider requests it cost, how often the provider throttled it and what failed, per service.
```json
{"connection": {…}, "runs": [
  {"id": 4711, "scope": "eu-central-1", "started_at": "…", "duration_ms": 1830.4, "status": "partial",
   "metrics": 412, "api_calls": 6, "throttled": 1,
   "error": "s3: 1 of 3 resources could not be read: AccessDenied: no permission",
   "services": [{"service": "rds", "metrics": 412, "error": ""},
                {"service": "s3", "metrics": 0, "error": "1 of 3 resources could not be read: AccessDenied: no permission"}]}]}
```

## Service level objectives

Targets, error budgets and burn rates of APM services (PostgreSQL `slos`, `0087_slo`; semantics and math:
[slo.md](slo.md), D-125). PostgreSQL auth mode only (`404` otherwise). Reads: any role and API keys
(telemetry). Writes: members and higher, API keys too; at most 200 SLOs per organization (`409`). Audit:
`slo.{create,update,delete}`. Budgets are computed at query time from `apm_transactions_1m`, so the
usual telemetry errors (`422`/`429` query limits, `504` timeout) apply.

### `GET /api/v1/slos?status=` · `POST /api/v1/slos` · `GET|PUT|DELETE /api/v1/slos/{id}`
Body of POST/PUT: `{"name" (1–200), "description"? (≤ 2000), "service_name", "service_namespace"?,
"environment"?, "sli_type": "availability"|"latency", "latency_threshold_ms"? (latency only, 1–600000),
"objective" (percent, 50 ≤ x < 100), "window_days": 7|28|30}`. `service_namespace`/`environment` are `null`
(every namespace/environment, aggregated) or an exact value, also `""` (apm.md §1).
The list adds the budget over each SLO's rolling window (ending at the last complete minute) unless
`status=false`; it is computed for at most 50 SLOs (`status_truncated`).
```json
{"slos": [{"id": "…", "name": "Checkout availability", "description": "", "service_name": "checkout",
  "service_namespace": null, "environment": "prod", "sli_type": "availability", "latency_threshold_ms": null,
  "objective": 99.9, "window_days": 28, "created_by_email": "ada@example.com", "updated_by_email": "ada@example.com",
  "created_at": "…", "updated_at": "…",
  "status": {"from": "…", "to": "…", "window_days": 28,
    "budget": {"requests": 1200000, "good": 1198800, "bad": 1200, "sli": 0.999, "budget_requests": 1200,
               "budget_consumed": 1200, "budget_remaining": 0, "remaining_ratio": 0, "burn_rate": 1, "met": true}}}],
 "status_truncated": false}
```

### `GET /api/v1/slos/{id}/results?step=`
Budget over the rolling window, the burn-rate windows of the `slo_burn` defaults (14.4× over 1 h/5 m, 6× over
6 h/30 m) and the burndown series (`step` ≥ `60s`, default ≈ 60 points, rounded up to whole minutes).
`remaining_ratio` of a point is the share of the **window's** budget left after that bucket, so the last point
equals `status.budget.remaining_ratio`; `sli` and `burn_rate` of a point are the bucket's own (null without
requests).
```json
{"slo": {…}, "status": {…}, "step": "600s",
 "burn": [{"name": "fast", "factor": 14.4, "long_seconds": 3600, "short_seconds": 300,
           "long": {…budget…}, "short": {…budget…}, "rate": 21.6, "ratio": 1.5, "breaching": true},
          {"name": "slow", "factor": 6, "long_seconds": 21600, "short_seconds": 1800, "long": {…}, "short": {…},
           "rate": 3.1, "ratio": 0.52, "breaching": false}],
 "series": [{"t": 1757757600000, "requests": 5400, "good": 5397, "bad": 3, "sli": 0.99944,
             "burn_rate": 0.55, "remaining_ratio": 0.92}]}
```

## Real user monitoring

Browser telemetry collected by the openlog browser SDK ([rum.md](rum.md), D-136): page views, Core Web
Vitals, sessions and their trace links. Reads are telemetry reads (any role, API keys too) and go through the
rollups of `0094_rum`. Key management is [Browser keys](#browser-keys).

**Browser errors are not here.** A JavaScript error is an error span of the browser application's service, so
it is already an APM error group with the same fingerprint, grouping, assignment and resolution state: the UI
links to `GET /api/v1/apm/errors?service=<app>`. A parallel inbox would mean two places to resolve one error.
For the same reason a browser application **appears under APM as a service** — with errors but no
transactions, throughput or Apdex, because page views are deliberately not entry spans.

### `GET /api/v1/rum/apps?from=&to=&sort=&dir=&limit=&offset=`
`{"apps": [{"app", "environment", "views", "sessions", "errors", "last_seen"}], "has_more"}`. `sort`: `views` (default), `sessions`, `errors`,
`last_seen`, `app`, `environment`. With no `limit` this is every application, up to `OPENLOG_API_MAX_ROWS`.

### `GET /api/v1/rum/overview?app=&environment=&from=&to=&step=`
The five vitals, the page view series and the totals:
```json
{"from": "…", "to": "…", "step": "60s",
 "vitals": [{"name": "lcp", "unit": "ms", "count": 1240, "p50": 1800, "p75": 2400, "p95": 3900, "avg": 2010,
             "good": 0.78, "needs_improvement": 0.17, "poor": 0.05, "rating": "good",
             "good_threshold": 2500, "poor_threshold": 4000}],
 "points": [{"t": 1757757600000, "views": 42, "avg_ms": 1210}],
 "totals": {"views": 1240, "sessions": 610, "errors": 12, "avg_ms": 1180}}
```
Percentiles are `null` without measurements. `rating` scores the **p75**, the percentile the Core Web Vitals
assessment is defined on, against the published thresholds ([rum.md](rum.md) §2.1); they are constants, not
settings. All five vitals are always returned, so a browser that reported none shows as "no data" rather than
disappearing.

### `GET /api/v1/rum/pages?app=&environment=&sort=&dir=&limit=&offset=&from=&to=`
`{"pages": [{"route", "views", "avg_ms", "p50_ms", "p75_ms", "p95_ms", "max_ms", "ttfb_avg_ms", "lcp_p75",
"errors"}], "has_more"}`. `errors` comes from the spans, so it reaches the 7 days of trace retention while views reach 30. `sort` is `views` (default), `slowest` (by total time consumed, like APM's "most time
consuming"), `avg`, `ttfb` or `route`. The percentiles and `lcp_p75` can't be sorted on: they are worked out after the page is
read. `limit` ≤ 1000. `route` is the normalized route ([rum.md](rum.md) §4), never a raw URL: the query
string and fragment never reach storage.

### `GET /api/v1/rum/vitals?app=&environment=&route=&from=&to=`
`{"from", "to", "vitals": [ … as above … ]}`, optionally for one route.

### `GET /api/v1/rum/sessions?app=&environment=&sort=&dir=&limit=&offset=&from=&to=`
`{"sessions": [{"session_id", "app", "environment", "started_at", "ended_at", "duration_ms", "page_views",
"errors", "entry_route", "exit_route", "device_type", "browser_name", "browser_version", "os_name",
"trace_id"}], "has_more"}`, newest first. `sort`: `last_seen` (default), `started`, `duration`, `page_views`, `errors`, `entry`, `browser`. With
`user_id`, the list is that person's newest 2000 sessions in the range, and pages stop there. A session is a visit, not a person ([rum.md](rum.md) §1.1).

### `GET /api/v1/rum/sessions/{session_id}?from=&to=`
`{"session": {…}, "events": [{"timestamp", "event", "name", "route", "duration_ms", "trace_id", "span_id",
"error_group_id", "status_code"}]}`. `event` is `page_view`, `vital`, `error` or `resource`;
`error_group_id` links an error to its APM error group. The timeline is read from the stored spans, so it is
bounded by the **trace** retention: an older session still has its summary and `trace_id`, but no events.
`404` when the session is unknown.

### `GET /api/v1/rum/releases?app=&environment=&from=&to=&gap=&sort=&dir=&limit=&offset=`
`{"releases": [{"version", "sessions", "error_sessions", "crashed_sessions", "capturing_sessions", "error_free_rate",
"crash_free_rate", "session_crash_free_rate", "first_seen", "last_seen"}], "deployments": […], "has_more"}`. `sort` pages `releases`: `last_seen` (default),
`first_seen`, `version` (by its numbers, so 1.10 is after 1.9), `crash_free` (a null rate is last either way), `error_free`, `sessions`, `error_sessions`.
`limit` is 200 by default and at most 1000. `deployments` is all of them on every page
([rum.md](rum.md) §2.7, [mobile-crash.md](mobile-crash.md) §5). Sessions come from an hourly rollup that reaches 30 days, so a
range starts at its first whole hour.

`session_crash_free_rate` is the share of sessions with no crash, among builds able to report one, and `null` for a version
with none: 100% would claim something nobody measured. `error_free_rate` counts every error and is `1` with no sessions.
`crash_free_rate` is the same number as `error_free_rate`: it never measured crashes, and stays for one release for older consoles.

### `GET /api/v1/rum/crashes?app=&environment=&from=&to=`
`{"crashes": [{"group_id", "type", "message", "kind", "count", "sessions", "last_version", "last_seen", "stack"}]}`, most
frequent first ([mobile-crash.md](mobile-crash.md) §6). Bounded by the 7-day trace retention, since the stack lives on the span.
`group_id` is the error group in the APM inbox, where it is assigned and resolved.

### `GET /api/v1/analytics/activity?app=&environment=&from=&to=`
`{"days": [{"date", "dau", "wau", "mau", "new_users", "stickiness"}], "collecting"}` ([analytics.md](analytics.md) §6).
The range defaults to 30 days and is at most 92. Counts are extrapolated by the sampling weight, so they are numbers
rather than integers. An application with no actors answers `collecting: false`.

### `GET /api/v1/analytics/retention?app=&environment=&grain=&from=&to=`
`{"grain", "cohorts": [{"cohort", "size", "periods": [{"period", "users", "rate"}]}], "collecting",
"sampling_changed"}`. `grain` is `day`, `week` (default) or `month`; period 0 is the cohort itself. The range is at
most 395 days. `sampling_changed` means some of the drop is people leaving the sample rather than the product.

### `POST /api/v1/analytics/erase` `{"app", "visitor_id" | "user_id"}`
Queues the deletion of one person's analytics data ([analytics.md](analytics.md) §7). Admin role, API keys allowed.
`202 {"id", "app", "status": "pending", "requested_at", "completed_at": null, "note"}`. The id is not written to the audit log.

### `GET /api/v1/analytics/erase/{id}`
The same object. `status` becomes `submitted` once the deletions are handed to ClickHouse, which applies them in the
background. The identifier on raw spans expires with the 7-day trace retention.

### `GET /api/v1/analytics/overview?app=&environment=&from=&to=`
`{"days": [{"date", "page_views", "events", "sessions"}], "totals": {"page_views", "events", "sessions"}, "collecting"}`.
At most 90 days, like the three below.

### `GET /api/v1/analytics/events?app=&environment=&name=&param=&from=&to=`
`{"events": [{"name", "count", "sessions", "users"}]}`, most frequent first, at most 200. Unlike the lists above these three analytics lists (events,
audience, acquisition) have no pages: with `days`, a row only the previous period has is added at the end, so a list holds up to 200 rows per period and a client
sorts and pages what it holds. With `name` and `param`
together, `name` in each row is a value of that parameter of that event. `(other)` holds what is past the key's bound on
distinct event names ([analytics.md](analytics.md) §4). `users` is 0 unless the key is in `visitors` mode.

### `GET /api/v1/analytics/compare?app=&environment=&days=`
`{"days", "current": {"from", "to"}, "previous": {"from", "to"}, "previous_partial", "collecting", "metrics": {"users": {"current", "previous", "change", "change_rate"}, …}}`. Metrics: `users`, `new_users`, `avg_daily_users`, `dau`, `wau`, `mau`, `stickiness`, `sessions`, `page_views`, `events`. `days` is 1–90, 28 by default ([analytics.md](analytics.md) §6.1).

### `GET /api/v1/analytics/audience?app=&environment=&by=&days=&from=&to=`
`{"by", "rows": [{"value", "sessions", "users"}]}`, with `previous_sessions` and `previous_users` when `days` is given, most sessions first, at most 200 rows and 90 days. `by` is `country` (the default), `device`, `model`, `os`,
`browser` or `version`. A session counts once, under its first event. An empty `value` means nobody reported it: `country` needs a header or a database
([rum.md](rum.md) §3.7), and `model` comes from the mobile SDKs only.

### `GET /api/v1/analytics/acquisition?app=&environment=&by=&from=&to=`
`{"by", "sources": [{"value", "sessions", "users"}]}`. `by` is `referrer` (default), `source`, `medium` or `campaign`.
An empty `value` is a direct visit.

### `GET /api/v1/analytics/funnel?app=&environment=&step=&step=&by=&window=&from=&to=`
`{"steps": [{"step", "sessions", "rate"}], "by", "window_seconds"}`. As the funnel below, but up to 90 days and a step
may also be a route. `by` is `session` (default, `window` 30m, at most 24h) or `user` (`window` 7d, at most 90d), which
follows one person across sessions; `sessions` in a step then counts people.

### `GET /api/v1/rum/funnel?app=&environment=&step=&step=&window=&from=&to=`
`{"steps": [{"step", "sessions", "rate"}], "window_seconds"}` ([rum.md](rum.md) §2.8). Between 2 and 6
`step` parameters, each a custom event name; `window` (default `30m`) is how long a session has to get from
the first step to the last.

**The steps are ordered.** `sessions` is the number that reached this step *and every step before it*, in
order and within the window — not the number that did this step at some point. `rate` is relative to the
first step. Bounded by the 7-day trace retention, like every read over the raw spans.

`session.user_id` and `session.country` are filled **here only** ([rum.md](rum.md) §3.7). Both live on the
spans rather than on the session rollup, so the list above — which reads the rollup — returns them empty
rather than running a second query per row. `user_id` is the last identity the session declared, because a
visit can sign in part-way through; `country` is the ISO 3166-1 alpha-2 code the server resolved from a
trusted proxy header, empty when none did. Both are empty once the session's spans have expired with the
trace retention, even though the summary survives.

## Metric correlation

### `GET /api/v1/metrics/correlate?from=&to=&baseline_from=&baseline_to=&host_id=&metric=&limit=`
Which series behaved differently in a window than they did before it (D-146). This is the question every
incident starts with and no chart answers: a dashboard shows what its author expected to matter, and the
metric that explains this outage is the one nobody put on it.

The comparison is deliberately simple, and both halves of it are returned so a person can check the result:

| | |
|---|---|
| window | the mean of each series over `from`–`to` (at most 6 hours; longer stops meaning "during the incident") |
| baseline | the mean over `baseline_from`–`baseline_to`, by default the four window-lengths before it — long enough to know what normal was, recent enough to be the same system |
| score | how many of the **baseline's own standard deviations** the difference is, so a series that always swings by 100 does not rank for swinging by 100 again |
| direction | `up` or `down`, reported separately from the strength: a request rate falling off a cliff is as interesting as one spiking |

A series needs at least three one-minute buckets on each side to be scored; one that appeared during the
window has no baseline to compare with. The denominator has a floor of one percent of the baseline's
magnitude, which keeps a perfectly flat series that moved by a rounding error from out-ranking one that
doubled, and a series that did not move at all scores 0 and is left out — "nothing happened here" is not a
correlation.

```json
{"from": "…", "to": "…", "baseline_from": "…", "baseline_to": "…", "series_compared": 4182,
 "correlations": [{"metric_name": "system.disk.io", "series_id": "12278…", "host_id": "…",
   "attributes": {"disk.io.direction": "read", "device": "nvme0n1"}, "unit": "By",
   "baseline_mean": 1048576, "window_mean": 83886080, "change_ratio": 79, "score": 41.2,
   "direction": "up", "points": 30}]}
```

It reads the 1-minute rollup, so the answer costs one query whatever the number of series, and it is scoped
to the caller's organization like every other metric read.

## Security findings

`/api/v1/security/*`: findings, exceptions, log rules, settings, and the results of external scanners. Reading and writing need an admin or
owner; every read of a finding's details is audited. PostgreSQL auth mode only. The behaviour is in [security.md](security.md), the
request and response shapes in `openapi.yaml`.

| Endpoint | What |
|---|---|
| `GET /security/findings` | one page: `status`, `severity`, `kind`, `source`, `rule_id`, `subject_type`, `subject_id`, `assignee_user_id`, `overdue`, `q`; `sort` (`severity` default, `last_seen`, `first_seen`, `due`, `title`, `subject`), `dir`, `limit` (50, max 200), `offset`. `q` also finds built-in rules by their Turkish titles |
| `GET /security/findings/{id}` | details, evidence, history |
| `GET /security/findings/{id}/timeline` | what else is known about the same host, service or address around it: `at`, `before`, `after` (`1h`, max `24h`), `source`, `limit` (300, max 1000); [security.md](security.md) §9 |
| `POST /security/findings/status` | `{"ids", "status": "open\|acknowledged\|resolved", "note"?}` for up to 200; answers the ids that changed |
| `PUT /security/findings/{id}/assignee` · `POST …/notes` · `POST …/exception` | assign, note, accept the risk |
| `GET /security/exceptions?state=active\|ended` · `DELETE /security/exceptions/{id}` | list, revoke |
| `GET /security/rules` · `POST` · `PUT /security/rules/{id}` · `PUT …/enabled` · `DELETE` | log rules |
| `POST /security/rules/form` · `GET /security/rules/templates` · `GET /security/rules/lines` | a rule as a form and back, and what to start one from; `security.write` ([security.md](security.md) §4.2) |
| `POST /security/rules/preview` | tries a rule with given lines and stored events, stores nothing; `security.write` ([security.md](security.md) §4.3) |
| `PUT /security/rules/{id}/mode` | strict mode of a rule and its severity ([security.md](security.md) §4.1) |
| `GET /security/learning` · `POST …/end` | which rules learn, per host until when, and which report from the start; end it for a rule, a host or everything |
| `GET /security/learned` · `POST …/remove` | what a rule (`rule_id`) has learned: `host_id`, `q`, `limit`, `offset`; remove entries |
| `GET /security/expected?kind=&state=active\|ended` · `POST` · `DELETE …/{id}` · `POST …/import` | expected logins and uses of sudo |
| `GET /security/exception-patterns?state=active\|ended` · `POST` · `POST …/preview` · `DELETE …/{id}` | exceptions for what a rule finds on one host or all; how many open findings one would accept ([security-operations.md](security-operations.md) §6) |
| `POST /security/findings/{id}/allow` | "this is expected" for a new port or connection, on its host or everywhere |
| `GET /security/ports` · `POST` · `DELETE …/{id}` | listening ports that are not new: `state`, `host_id`, `q`; expect one by hand, take one back ([security-operations.md](security-operations.md) §7) |
| `GET /security/protection/changes` · `POST …/{id}/undo` | changes that weakened the protection; undo one ([security-operations.md](security-operations.md) §5) |
| `GET /security/coverage` | what is watched, by area, host, rule and ATT&CK technique ([security-operations.md](security-operations.md) §13) |
| `GET /security/log` | lines about logins, sudo and accounts, kept longer than other logs: `host_id`, `q`, `from`, `to`, `limit`, `offset` ([security-operations.md](security-operations.md) §12) |
| `POST /security/import` | accepted risks, allowlists and notes from another tool ([security-operations.md](security-operations.md) §14) |
| `GET /security/settings` · `PUT` | fix targets, channels, digest, the severity that is sent at once |
| `GET /security/review-settings` · `PUT` · `POST …/test` | reviews with AI: settings, consent and key (goes in, never comes out); a test without data of the organization ([security-review.md](security-review.md)) |
| `POST /security/reviewer/poll` · `…/test` · `…/jobs/{id}/heartbeat` · `…/ask` · `…/finish` | `openlog-reviewer` only, with `OPENLOG_REVIEWER_TOKEN` ([security-review.md](security-review.md) §11) |
| `GET /security/findings/{id}/reviews` · `POST` · `GET …/{review_id}` | reviews of a finding; ask for one (`202`); one with what was sent |
| `GET /security/questions` · `GET …/{id}` | questions from Telegram and their answers; one with what was sent |
| `GET /security/review-notes` · `POST` · `PUT …/{id}` · `DELETE …/{id}` | facts that reviews are given |
| `GET /security/scans` | latest run per scanner and scope |
| `GET /security/attacks` · `GET …/{id}` · `POST …/{id}/status` | findings that belong to one attack: `status`, `host_id`; one of them with its findings and timeline; acknowledge, reopen or resolve all of them; [security.md](security.md) §14 |
| `GET /security/addresses` · `PUT` | what is looked up about public addresses, the AbuseIPDB key (goes in and never comes out) and the public lists; [security.md](security.md) §13 |
| `GET /security/exposure` · `PUT` | which ports of the own public addresses the internet reaches, and the settings of that; [security.md](security.md) §16 |
| `GET /security/telegram` · `POST …/code` · `DELETE …/links/{user_id}` | channels with buttons and linked accounts; a code to link the caller's own (signed-in people only); unlink; [alerting.md](alerting.md) §5.3 |
| `GET /security/scanner` · `PUT …/settings` | state of the scanner; settings and consent |
| `PUT /security/scanner/options` | what scanners take from the console; the GitHub token goes in and never comes out |
| `POST /security/scanner/codes` · `DELETE …/{id}` · `DELETE /security/scanner/scanners/{id}` | one-time code for a new scanner; remove a scanner and revoke its key |
| `GET /security/scanner/targets` · `POST` · `PUT …/{id}` · `DELETE …/{id}` · `POST …/{id}/verify` · `POST …/{id}/run` | targets, proof of a domain, scan now |
| `GET /security/scanner/candidates` | hosts with their addresses, images that containers run, and networks that hosts are in |
| `GET /security/scanner/jobs` · `POST …/{id}/cancel` · `GET …/{id}/suppressed` | scans; stop one; log lines it caused that were not reported |
| `POST /security/scanner/claim` · `POST /security/scanner/jobs/{id}/heartbeat` · `POST …/{id}/machines` · `POST …/{id}/facts` | `openlog-scanner` only: take work, report, send the machines of a discovery and the lists of what it saw |
| `POST /security/scanner/enroll` · `GET /security/scanner/config` | `openlog-scanner` only: exchange a code for its key (no login, limited per address); its settings |
| `GET /security/checks` · `GET …/{id}` · `GET …/hosts` · `GET …/templates` | custom checks with their last result; one with its versions and history; hosts that offer databases; queries to start from ([custom-checks.md](custom-checks.md)) |
| `POST /security/checks` · `PUT`, `DELETE …/{id}` · `POST …/{id}/restore` · `PUT …/{id}/enabled` | write a check; go back to an old version; switch it on or off |
| `POST /security/checks/tests` · `GET …/tests/{test_id}` | run a query once on a host, without a finding |
| `GET /security/compliance` | controls of CIS Controls v8, ISO/IEC 27001:2022 Annex A and the technical measures of KVKK with what watches them and what is open; [security.md](security.md) §11 |
| `GET /security/report` | a period on one page, with how fast findings were fixed: `days` is 30, 90 or 365; [security.md](security.md) §17 |
| `GET /security/blocks` · `POST` · `POST …/check` · `POST …/{id}/unblock` | blocked addresses (`state=active\|ended`, `limit`, `offset`); block one (password needed); may it be blocked; end a block; [blocking.md](blocking.md) |
| `GET /security/firewalls` · `POST` · `PUT …/{id}` · `DELETE …/{id}` · `POST …/{id}/check` · `POST`, `DELETE …/{id}/token` · `PUT …/protected` | where addresses are blocked; test the connection; the address of a fetched list; addresses that are never blocked |
| `GET /public/blocklists/{token}` | the blocked addresses as text, for a firewall; no login |
| `GET /security/sensors` · `GET`, `DELETE /security/sensors/{host_id}` · `POST …/baseline` | hosts with the security sensor; one of them with its files; remove; take the next report as the new state ([security-sensor.md](security-sensor.md)) |
| `GET /security/events?host_id=` | programs and connections of a host: `kind`, `q`, `from`, `to`, `limit` (50, max 200) |
| `GET /security/outbound` · `POST /security/outbound/rules` · `DELETE …/rules/{id}` · `PUT /security/outbound/alerts` | outbound allowlist, its proposals, and whether a connection outside it is a finding |
| `GET`, `PUT /security/inbound` | who is expected to connect to hosts from the internet (`{"alerts_enabled", "expected": ["ADDRESS [PORT] [HOST]"]}`), and what connected in the last 24 hours ([security-sensor.md](security-sensor.md) §6) |
| `GET /security/findings/{id}/evidence` | what the host looked like at the times of a finding, as its sensor wrote it down ([security-sensor.md](security-sensor.md) §11) |
| `GET /machines` | machines on the networks that have no agent ([discovery.md](discovery.md)): `state` (`new`, `install`, `cannot_install`, `not_ours`, `ignored`, or `closed`), `q`; `sort` (`last_seen` default, `first_seen`, `address`, `name`), `dir`, `limit` (50, max 200), `offset`. For everybody who reads telemetry |
| `PUT /machines/state` · `PUT /machines/settings` | decide about up to 200 machines: `{"ids", "state", "reason"?, "until"?}`; whether a new one is a finding: `{"alert_new"}` |
| `GET /machines/without-sensor` | Linux hosts that never had the security sensor |
| `POST /security/results` · `POST /security/results/sarif` | results of a scanner |

## Vulnerabilities

The vulnerable packages found on the caller's hosts (ClickHouse `host_vulnerabilities`, 90 days; the
advisory catalog in PostgreSQL `0097_vulnerabilities`; D-142). PostgreSQL auth mode only for the catalog
status (`404` otherwise). Reads only: a finding is produced by the matcher, and what a person does about it
happens on the host.

The inventory has known every installed package and its version since M1. What was missing was the other
half of the sentence — which of those versions are known to be vulnerable — and that half is a feed. openlog
downloads the OSV exports (osv.dev) of the ecosystems its hosts actually run, and the api **leader** matches
every host's packages against them (D-142, D-165):

| Step | What it means |
|---|---|
| release | derived per host from the `id` and `version_id` of its operating system: `Debian:12`, `Ubuntu:22.04`, `Alpine:v3.19`, `Rocky Linux:9`, `AlmaLinux:9`, `Red Hat:9`, `SUSE:15.6`, `openSUSE:15.6`, `Mageia:9`. The same package is patched at different versions on different releases. A distribution that is not among these is not guessed at, however much it resembles one that is |
| package | an advisory of Debian, Ubuntu, Alpine and SUSE names the **source package**, and is compared with the source's version, which the infra agent reports. Red Hat and its rebuilds name the installed packages; where they name only the source, that is used |
| version | compared in the ecosystem's own scheme — dpkg's `epoch:upstream-revision`, rpm's `rpmvercmp`, apk's suffixes, SemVer elsewhere. `1.2.3-4ubuntu0.2 < 1.2.3-4ubuntu0.3` is a fact about dpkg, not about strings |
| finding | one row per (host, advisory, source package): one upgrade fixes it, however many packages were built from the source. `packages` are the installed ones |
| resolution | the next match run that no longer finds the package vulnerable sets `resolved_at`; `first_seen` survives, because "since when" is the question about a vulnerability nobody has patched yet |

A distribution's advisory carries the **distribution's** fixed version, which is what makes "1.2.3-4+deb12u2
is patched" answerable at all; an upstream feed would report every backported fix as still vulnerable.

**What is left out, so that a finding means something.** Kernel headers, tools and documentation are not findings of the kernel. A module
stream (`nodejs:18`) is only compared with advisories for the same stream. A bulletin (DSA, USN) is dropped where the entry per CVE says the
same, and one that names no flaw, such as a new time zone database, always. A package from a software's own repository (nginx.org,
PostgreSQL, Docker) is compared with the distribution's fixes, and not with what the distribution says it has not fixed in its own build.

#### Whether there is a fix
`fix_state` says why `fixed_in` is or is not set. `fixed_in` is a version published for the host's release that needs no subscription the host lacks.

| `fix_state` | Meaning |
|---|---|
| `available` | `fixed_in` resolves it |
| `subscription` | the fix is for subscribers only: `subscription` is `Ubuntu Pro` (ESM) or `SUSE LTSS`, `subscription_fix` the version. A host with an ESM package installed has Ubuntu Pro, and gets `available` |
| `wont_fix` | Debian calls it `unimportant` (then the severity is `low`) or the release has reached its end of life |
| `none` | no fix is published. Ubuntu also decides not to fix some flaws, but the feed does not carry that, so it is not claimed here |

#### When an update changes nothing
A published fix is not always one that the host can install: "install the fixed version" then does nothing, however often it is run (D-182). `blocked` says why, and
`offered` is the newest version the host's repositories have.

| `blocked` | Meaning | How openlog knows |
|---|---|---|
| `dropped` | the distribution builds the newer source without this package, as Ubuntu 24.04 did with `libglapi-mesa` when mesa went from 24.2.8 to 25.2.8. The old one stays until it is removed | the package lists of the host: the distribution's own repositories have packages of the newer source for the same architecture, and not this one |
| `held` | `apt-mark hold`. `apt-get install` asks before it changes the package, and `apt-get upgrade` skips it | dpkg's status |
| `not_offered` | the repositories did not have the fix when the host last read their lists: the security repository is missing, the mirror is behind, or the lists are old | the package lists |
| `others_fixed` | another package of the source has the fix on this host. Either this one is no longer built, or the last update left it out, and only the repositories can tell which | the installed packages. Used where the agent does not report the package lists |

The infra agent reads apt's package lists (`/var/lib/apt/lists`) in the background, only when they changed and at most once an hour. It runs nothing and asks no repository. Lists that
apt keeps compressed, as in Docker's images, are not read, and neither are those of dnf, zypper and apk. Pins (`/etc/apt/preferences`) are not evaluated. An
older agent and an older server leave all of this out, and nothing else changes.

#### Coverage
An empty list is good news only for a host that could be checked. Every match run says how far that was, and both consoles show it.

| `status` | `reason` | |
|---|---|---|
| `covered` | | `fixed_only: true` for every distribution but Debian and Ubuntu: their feeds tell only of flaws that have a fix |
| `partial` | `old_agent` | the agent does not report source packages. Only packages called like their source are checked |
| `partial` | `incomplete_feed` | Rocky Linux: its export lacks part of the advisories, among them the one for OpenSSH's CVE-2024-6387 |
| `not_covered` | `unsupported_os` | no advisories for the distribution or release: CentOS Stream, Fedora, Amazon Linux, derivatives such as Linux Mint, Debian testing, Alpine edge, macOS, Windows |
| `not_covered` | `no_advisories` | a known release for which none are stored: the feed never synced, or no longer has it |
| `not_covered` | `no_packages`, `unknown_os`, `not_checked` | the snapshot has no package list or no operating system, or no run has seen the host yet |

A missing package list and missing advisories fix nothing, so the open findings of such a host stay open.

**How it compares.** On 2027-01-01 the packages of twelve images were matched by openlog and by Trivy 0.77 (pairs of CVE and installed package).
Both found the same on AlmaLinux 9.2, Alpine 3.18 and 3.21 and openSUSE 15.5. On Ubuntu 22.04 and 24.04 openlog misses 1 of 463 and 1 of 333, where
Ubuntu's entry leaves a release out, and shows 58 and 39 more, mostly flaws Ubuntu has decided to ignore. On Debian 12 it lacks the tracker's provisional
`TEMP-…` numbers. On Rocky Linux 9.2 it misses 62 of 711 because of the feed. On Red Hat 9.2 the 541 that only Trivy has are the ones without a
fix. A sample of this is a test (`internal/vuln/trivy_test.go`).

The feed URL is configurable ([config.md](config.md#vulnerabilities-api-allinone-d-142)): a mirror keeps the
download inside the network, and `off` disables downloading entirely for an air-gapped
installation, which fills the catalog itself and still gets matching.

### What to fix first
Severity rates what a flaw could do on any machine. The default order asks first whether it can happen on this one (D-159), and the server
computes it, so both consoles and the API agree:

| | Question | Where the answer comes from |
|---|---|---|
| 1 | `exploited`: is it used in attacks? | CISA's Known Exploited Vulnerabilities catalog (KEV). An advisory that covers several CVEs is exploited when one of them is |
| 2 | `running`: does a process of the package run here? | the host's inventory, by the executable's name in a system directory or through a discovered service; for a `linux-image-…` package, the booted kernel |
| 3 | `exposed`: does that process listen beyond the host itself? | the host's listening ports. Any address but loopback counts; a firewall in front of it is not seen |
| 4 | `severity` | the advisory |
| | then `epss` | FIRST's EPSS: the probability of exploitation within 30 days |

Each question outweighs all after it. The first three are `yes`, `no` or `unknown`, and **`unknown` never means `no`**: it sorts between the
two. `exploited` is unknown until the KEV feed was read once, and for an advisory without a CVE. `running` is unknown for every library,
because the inventory does not see what a process has loaded, for a process in a container, whose files are the image's, and for a package
that no running program could be tied to: `no` is only said of a kernel that is installed and not booted. `exposed` is unknown when a port
that is open to the network has no known owner, or systemd holds it for someone else. `evidence` says what the two rest on.

Both feeds are public and read with the advisories. `exploited: "no"` therefore says "not in the catalog of the last sync"; `feeds` of the
catalog status below says when that was.

### `GET /api/v1/vulnerabilities/work?waiting=&limit=&offset=` · `GET /api/v1/vulnerabilities/work/{id}`
The findings as work to do (D-167), which is what both consoles show first under Vulnerabilities. A person does not close a CVE but updates a package, and one update closes all of
them, so a row is **one package to update on some hosts**. The kernel is **one row per host**:

| `action` | When | `commands` |
|---|---|---|
| `update` | there is a fixed version | the package manager of the release, with the installed packages by name |
| `remove` | every affected package is one that the distribution no longer builds (`dropped`). `packages` names them, `dropped_in` is the version that is built without them, and `version_to` is empty | a simulation that shows what would go, and the removal |
| `reboot` | the newest installed kernel has none of the host's fixable flaws and is not the one running | `sudo reboot` |
| `update_reboot` | the running kernel has a fix that is not installed | the update, and the reboot on its own line |
| `remove_kernel` | only installed kernels that do not run have the flaws | |
| `subscription`, `no_fix` | listed only when a flaw in it is exploited: limit access to it, or accept the risk | none |

The order is `reason`: `exploited`, then `exposed` (a process of the package runs and listens beyond the host), then `critical` and `high`. What is not work
for now is counted in `waiting` and listed with `?waiting=`: `no_fix`, `subscription`, `old_kernels` and `low` (a fix, and nothing above medium). **An
exploited flaw is never among these.** `version_to` is the newest of the fixed versions, as the release orders them, because that one closes all.

openlog never runs `commands`; they are for copying. Package names come from the hosts, so a name that is not one is left out of them. An RPM host
reports one kernel version only, so a reboot that is missing there reads `update_reboot`, and the kernel has to be matched once after an upgrade of openlog
before `reboot` appears anywhere.

**Removing** takes along what depends on the package, so the first command only lists it (`apt-get -s remove`), and a person stops when something they need is there.
`sudo apt-get autoremove` also removes such a package when it was installed for another one and nothing needs it any more.

`notes` say why an update may change nothing and what to do then, each with its own `commands`. Those of a `blocked` reason carry the `packages` and the number of
`hosts` it was seen on; a package that is `dropped` is left out of the update's command. Without one of `not_offered` and `others_fixed` there is one piece of general
advice with `hosts: 0`: `check` shows what the repositories have, and `kept_back` explains what apt means when it leaves the kernel out. Ubuntu hands updates out step by
step (phasing); that holds back `apt-get upgrade`, and not the command of `update`, which names the packages.

An app shows an `action` it does not know by the package and the commands, and leaves out a note with a `reason` it does not know. Apps older than `remove` call it
an update, above the right commands.

`coverage` is the one below. Nobody may read an empty `work` as "nothing to do" while it counts hosts that are not covered. The row of an id also answers its
`hosts` (at most 500, each with the version it needs, what `blocked` it and the `evidence`) and its `vulnerabilities` (the first 100). `404` once nothing in it is open. `limit`
50 in the consoles, default and maximum 500. An older server answers `404` to both, and the consoles then show the list of CVEs.

### `GET /api/v1/vulnerabilities?severity=&host_id=&q=&sort=&dir=&limit=&offset=`
`q` is part of a package, an advisory or a CVE. `sort`: `priority` (default, the order above, then the most hosts), `severity`, `advisory`, `score`, `epss`, `hosts`. `limit` defaults to and stops at 1000. `severity_counts` is of the whole list and not of the page, and the response carries `has_more` (see [Lists](#lists)).

The open findings grouped by advisory. An advisory stands where its worst finding does, `running` and `exposed` are `yes` when they are on any
host and `no` only when they are on all, and `running_hosts` and `exposed_hosts` count the hosts. `severity_counts` is the fleet summary the header shows.
```json
{"vulnerabilities": [{"vuln_id": "DSA-5600-1", "cve": "CVE-2026-0001", "severity": "critical", "score": 9.8,
  "summary": "buffer overflow in libexample", "hosts": 12, "packages": ["libexample"],
  "first_seen": "…", "last_seen": "…", "exploited": "yes", "exploited_since": "2026-11-03", "ransomware": false,
  "epss": 0.9711, "epss_percentile": 0.998, "running": "yes", "exposed": "unknown", "running_hosts": 7, "exposed_hosts": 0}],
 "severity_counts": {"critical": 1, "high": 4, "medium": 9, "low": 2, "none": 0},
 "coverage": {"covered": 40, "partial": 2, "not_covered": 1,
  "gaps": [{"status": "not_covered", "reason": "unsupported_os", "release": "", "os_name": "Fedora Linux 43", "hosts": 1}]}}
```
`coverage` counts all hosts of the organization, whatever the filters, and lists those that are not covered in full by reason, at most 20 groups.

### `GET /api/v1/vulnerabilities/{id}?limit=&sort=&dir=&offset=` · `GET /api/v1/hosts/{host_id}/vulnerabilities?limit=&sort=&dir=&offset=`
The findings of one advisory, or of one host, which also answers its `coverage`: `host_name`, `package` and `packages`, the installed `version` and the
`fixed_in` that resolves it (`""` when there is none for this host, with `fix_state` saying why), the answers above and their `evidence`. `sort`: `priority` (default, then by package), `severity`, `score`, `epss`, `advisory`, `package`, `host`, `version` (as text), `ecosystem`. `limit` defaults to and stops at 1000; a larger one is cut to that rather than refused. The response carries `has_more` (see [Lists](#lists)).

The advisory also answers `advisory`, `{"cve", "severity", "score", "summary", "findings", "without_fix", "needs_subscription"}` and the answers above, over all of its open findings and whatever the page: the most serious severity and the highest score any host has. An advisory with no open finding is `404`. A page past the last one is `200` with no `findings`, because the advisory still exists.

### `GET /api/v1/service-vulnerabilities?service=&namespace=&environment=&ecosystem=&severity=&q=&sort=&dir=&limit=&offset=`

Open findings in the libraries of applications ([apm.md](apm.md) §14), what to fix first at the top. `loaded` is `yes` when the agent saw the library in use and `unknown` when it is only known to be
installed. `severity_counts` are of what the other filters leave. `limit` 100, at most 1000.

### `GET /api/v1/apm/services/{service}/packages?namespace=&environment=&q=&sort=&dir=&limit=&offset=`

The libraries a service runs with now, with their open findings. `reports` names the lists it is made from: host, runtime, time of the start, whether the list was cut, and `matched`: whether
openlog has advisories for the ecosystem. No reports means that nothing was sent, and not that nothing is wrong.

### `GET /api/v1/vulnerabilities/catalog/status`
What the catalog holds and when each ecosystem was last synced. This is what tells an empty list apart from
a feed that never synced: `{"vulnerabilities": 61234, "affected_ranges": 98211, "ecosystems": 3,
"last_synced_at": "…", "sources": [{"source": "osv", "ecosystem": "Debian", "synced_at": "…",
"count": 83420, "error": ""}], "feeds": [{"source": "kev", "synced_at": "…", "succeeded_at": "…", "count": 1883, "error": ""}]}`.
`feeds` are KEV and EPSS. `synced_at` is the last attempt and `succeeded_at` the last one that worked: after a failure what is stored stays in
use. A feed that is off or was never read is not in the list. `count` of `epss` is the scores kept, those of the CVEs the stored advisories name.

## Job monitoring

Cron and heartbeat monitors of the caller's organization (PostgreSQL `job_monitors` + `job_monitor_state`,
`0096_job_monitors`; the concluded runs in ClickHouse `job_runs`, 90 days; D-141). PostgreSQL auth mode only
(`404` otherwise). Reads: any role and API keys. Writes: members and higher, API keys too; at most 200
monitors per organization (`409`). Audit: `job_monitor.{create,update,delete,rotate_token}`.

This is the signal a metrics pipeline cannot produce, because it is about something that did **not** happen.
A backup script that stops running sends nothing at all — no logs, no spans, no metric that falls to zero —
and "no data" is indistinguishable from "the host is being rebuilt". A monitor writes the schedule down in
advance, so silence becomes a fact.

| `kind` | Schedule | Next run is due |
|---|---|---|
| `cron` | `cron` (five fields or a macro) read in `time_zone` | at the expression's next occurrence |
| `interval` | `interval_seconds` | that long after the last report |

A run is concluded by the ping that finishes it, or by the api **leader**'s sweeper when nothing arrives
within `grace_seconds` of the expected time (`missed`, or `overrun` when a start ping had arrived and no end
followed). The claim advances the state row in the same statement, so a missed run is concluded once even
while leadership moves between pods.

Every concluded run is also written as gauge data points, so **metric alert rules** ([alerting.md](alerting.md)
§2.2) and dashboards watch a job like any other signal:

| Metric | Unit | Value |
|---|---|---|
| `jobs.run.success` | `1` | `1` for a successful run, `0` for a failed or missed one |
| `jobs.run.missed` | `1` | `1` for a run that never reported; `max over 10m > 0` is the alert for a job that stopped running |
| `jobs.run.late` | `s` | Seconds past the expected time the run was concluded — the number that says "the nightly backup finishes later every week" before it starts failing |
| `jobs.run.duration` | `ms` | How long the run took, **only** when openlog saw both ends of it |

All carry the attributes `job.id`, `job.name` and `job.status`.

### `GET /api/v1/jobs/monitors?summary=` · `POST /api/v1/jobs/monitors` · `GET|PUT|DELETE /api/v1/jobs/monitors/{id}` · `POST /api/v1/jobs/monitors/{id}/rotate`
Body of POST/PUT: `{"name" (1–200), "description"? (≤ 1000), "kind"?: cron|interval (default cron),
"cron" (cron only: five fields or @yearly/@monthly/@weekly/@daily/@hourly), "time_zone"? (cron only: an IANA
name, default UTC), "interval_seconds" (interval only: 60–7776000), "grace_seconds"? (default 300, 0–86400),
"enabled"? (default true), "tags"? (≤ 10)}`. The response carries `ping_url` and `state`; `rotate` issues a
new token, and the old URL stops working at once.

```json
{"monitors": [{"id": "…", "name": "Nightly backup", "kind": "cron", "cron": "0 3 * * *",
  "time_zone": "Europe/Istanbul", "interval_seconds": 0, "grace_seconds": 900, "enabled": true,
  "tags": ["backup"], "ping_url": "https://openlog.example.com/api/v1/jobs/ping/olj_…",
  "state": {"status": "success", "last_ping_at": "…", "last_started_at": "…", "last_finished_at": "…",
            "last_duration_ms": 148000, "last_exit_code": 0, "last_message": "42 GB written",
            "expected_at": "…", "consecutive_failures": 0, "late": false},
  "summary": {"runs": 7, "failures": 0, "missed": 0, "avg_ms": 151000, "max_ms": 162000, "last_at": "…"}}]}
```

### `GET /api/v1/jobs/monitors/{id}/runs?from=&to=&limit=`
The concluded runs, newest first (`status`, `started_at`, `duration_ms`, `exit_code`, `late_seconds`,
`message`, `source`), with the same `summary` over the range. The range is at most 90 days, the run history's
retention.

### `GET|POST /api/v1/jobs/ping/{token}[/start|/fail]`
**Not authenticated.** The caller is a line in a crontab on a machine that has no openlog credentials; the
token in the URL identifies the monitor. `GET` is what `curl` and `wget` send by default; `POST` may carry
the job's output (≤ 4 KiB) and `?exit=<code>` reports the exit status — a non-zero code is a failure however
the event was spelled. `?msg=` is the output when sending a body is inconvenient. The answer is plain text
(`ok success next expected …`), because what the caller can do with it is print it into a log.

```sh
# the whole reporting line of a crontab entry
0 3 * * * /usr/local/bin/backup.sh; curl -fsS -m 10 --retry 3 "$OPENLOG_PING/$?" >/dev/null

# with a start ping, so an overrun (started, never finished) is visible
0 3 * * * curl -fsS "$OPENLOG_PING/start" >/dev/null; /usr/local/bin/backup.sh 2>&1 | tail -c 4000 | curl -fsS --data-binary @- "$OPENLOG_PING/$?" >/dev/null
```

**Threat model.** The ping URL is public by construction: it sits in crontabs, in CI configuration and in
process listings, and it is shown in openlog rather than hidden, because a URL nobody can re-read is a URL
nobody can fix. What a copy of it can do is report a run of **that one monitor** — reporting a success that
did not happen, which is the same outcome as the job simply not pinging, or reporting a failure, which makes
noise. It cannot read anything, write any other signal, or name another monitor. A leaked URL is replaced
with `rotate`. A wrong token and a deleted monitor answer the same `404`, so a probe cannot learn which
tokens exist.

## Synthetic monitoring

Scheduled outside-in checks of the caller's organization (PostgreSQL `synthetic_checks`,
`0090_synthetics`; the runs in ClickHouse `synthetic_runs`, 30 days; D-132, D-140). Four kinds, one row and
one schedule per location each:

| `type` | Addresses | Succeeds when |
|---|---|---|
| `http` | `url` | the status is one of `expected_status` and the body assertion holds |
| `tcp` | `target` (`host:port`) | the connection is accepted (nothing is written to the socket) |
| `dns` | `target` (a name) + `dns_record_type` | the name resolves, and every answer in `dns_expected` is among the records |
| `tls` | `target` (`host:port`) | the handshake completes, the chain and the name verify, and the certificate is not expiring within `tls_warning_days` |

A check addresses exactly one thing: an `http` check has a `url` and no `target`, every other kind a
`target` and no `url`; the fields of the other kinds are stored empty and the database repeats that as a
constraint. The `tls` check verifies against the system roots plus `OPENLOG_SYNTHETICS_CA_FILE` — there is
deliberately no per-check "skip verification", because a tls check that does not verify checks nothing. PostgreSQL auth mode only
(`404` otherwise). Reads: any role and API keys (telemetry). Writes: members and higher, API keys too; at most
100 checks per organization (`409`). Audit: `synthetic_check.{create,update,delete}`.

The api **leader** runs the due checks, one run per check, interval and location; the claim advances the
schedule row in the same statement, so a check never runs twice even while leadership moves between pods. A
check is a request the server makes on behalf of a member, so it is guarded: only public addresses unless
`OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS` (SSRF protection, checked per connection after DNS resolution),
a redirect cap and a response size cap ([config.md](config.md#synthetic-monitoring-api-allinone-d-132)). openlog's own databases and internal ports and the cloud metadata
service are refused in any case (`error_kind` `blocked`), and a failed `json_path` assertion does not say which value the response had.

**Secret header values.** The value of a header that can carry a credential is write-only. `headers` in a response has only well-known harmless headers (`Accept`, `Content-Type`, `User-Agent`,
`X-Api-Version` and the like); every other header that is set is named in `secret_headers`, without its value, whatever the caller's role. In a `PUT`, a
secret header that is left out (or sent as `""`) keeps its stored value, a value replaces it, and `secret_headers` lists the stored ones to keep: absent keeps all, `[]` removes them.
A stored value is not sent to a new place: when the scheme, host or port of `url` changes (other than from `http` to `https` on the same host), keeping one is refused with `400` until its value is entered again,
and a redirect to another host is followed without the secret headers. With `OPENLOG_SECRETS_KEY` the values are stored encrypted, bound to the check and its host;
without it they are hidden in the API but stored as they are. A check whose stored value cannot be decrypted fails with `error_kind` `request` and says why. `url` and `body` are shown to everybody who may read checks, so put no credential there.

Every run is also written as two gauge data points, so **metric alert rules** ([alerting.md](alerting.md)
§2.2) and dashboards watch a check like any other metric and the 1-minute rollup keeps it for 395 days
([apm.md](apm.md) §8):

| Metric | Unit | Value |
|---|---|---|
| `synthetics.check.success` | `1` | `1` for a successful run, `0` for a failed one; `avg` over a window is the uptime ratio |
| `synthetics.check.duration` | `ms` | Total run time, also recorded for a failed run |
| `synthetics.certificate.expiry` | `d` | Days left on the certificate the run saw, negative once expired. Emitted for `tls` checks **and** for `https` checks, which complete the same handshake anyway, so one rule ("below 14") covers the expiry of every endpoint that is checked at all |

They carry the attributes `check.id`, `check.name`, `check.type` and `location`, plus `url.full` and
`http.request.method` for an http check, `server.address` for the other kinds, `http.response.status_code`
when a response arrived and `error.kind` when the run failed (`dns`, `connect`, `tls`, `certificate`,
`record`, `timeout`, `blocked`, `redirect`, `status`, `assertion`, `body`, `request`).

### `GET /api/v1/synthetics/checks?summary=&from=&to=` · `POST /api/v1/synthetics/checks` · `GET|PUT|DELETE /api/v1/synthetics/checks/{id}`
Body of POST/PUT: `{"name" (1–200), "type"?: http|tcp|dns|tls (default http), "enabled"? (default
true), "url" (http only: http(s), ≤ 2048, no credentials or fragment), "target" (tcp and tls: host:port
with an explicit port; dns: the name to resolve; ≤ 512), "dns_record_type"? (dns only: A (default),
AAAA, CNAME, MX, NS, TXT), "dns_expected"? (dns only: ≤ 10 answers, empty = any answer),
"tls_warning_days"? (tls only: default 14, 0–365; 0 = only an expired certificate fails), "method"? (default GET; GET, HEAD, POST, PUT, PATCH, DELETE,
OPTIONS), "headers"? (≤ 20; Host, Content-Length, Connection, Transfer-Encoding and Upgrade are
rejected), "body"? (≤ 65536, only with a method that sends one), "expected_status"? (default [200], ≤ 10
codes of 100–599), "assertion_type"?: "none"|"contains"|"not_contains"|"json_path", "assertion_path"?
(json_path only: a dotted path such as data.items.0.status), "assertion_value"?, "timeout_ms"? (default
10000, 500–60000, not longer than the interval), "interval_seconds"? (default 300, 5–86400; the scheduler
claims due rows once a second, so 5 s is the floor), "locations"? (default ["local"])}`. `location` `local`
is the openlog server itself; the response's `locations` field lists the ones this installation offers.

`status` is the schedule row per location: the last outcome (the current state, straight from PostgreSQL)
and when the next run is due. The list adds `summary` per check over the range (`from`/`to`, default the
last 24 h) unless `summary=false`; `uptime` and the percentiles are `null` without runs in the range.
```json
{"checks": [{"id": "…", "name": "Checkout health", "type": "http", "enabled": true,
  "url": "https://shop.example.com/health", "method": "GET", "headers": {}, "secret_headers": ["Authorization"], "body": "",
  "expected_status": [200], "assertion_type": "contains", "assertion_path": "", "assertion_value": "ok",
  "target": "", "dns_record_type": "", "dns_expected": [], "tls_warning_days": 0,
  "timeout_ms": 10000, "interval_seconds": 300, "locations": ["local"],
  "created_by_email": "ada@example.com", "updated_by_email": "ada@example.com",
  "created_at": "…", "updated_at": "…",
  "status": [{"location": "local", "next_run_at": "…", "last_run_at": "…", "last_success": true,
              "last_status_code": 200, "last_duration_ms": 123.5, "last_error_kind": "", "last_error": ""}],
  "summary": {"from": "…", "to": "…", "step": "60s", "runs": 288, "failures": 3, "uptime": 98.96,
              "avg_ms": 120.4, "p50_ms": 110, "p95_ms": 240, "p99_ms": 480,
              "points": [{"t": 1757757600000, "runs": 12, "failures": 0, "uptime": 100, "p95_ms": 130}]}}],
 "locations": ["local"]}
```

### `GET /api/v1/synthetics/checks/{id}/results?from=&to=&step=&failures=`
Uptime and latency percentiles over the range (`from`/`to`, default the last 24 h; `step` ≥ `60s`, default
≈ 60 points, rounded up to whole minutes), the series behind them and the most recent failed runs
(`failures`, default 20, at most 200; `0` omits them).
```json
{"check": {…}, "summary": {…as above…},
 "failures": [{"timestamp": "…", "location": "local", "status_code": 503, "error_kind": "status",
               "error": "HTTP 503, expected 200", "duration_ms": 87.2}]}
```

## Database query performance

What runs on the database servers the infra agents monitor (**[db-monitoring.md](db-monitoring.md)**, D-138):
statement statistics per interval, the sampled sessions with their waits and blocking chains, and execution
plans. Telemetry reads (any role, API keys too). An instance is addressed by its `service.instance.id`
(`instance=`), a statement by its fingerprint. `from`/`to` default to the last hour.

### `GET /api/v1/db/instances?from=&to=&sort=&dir=&limit=&offset=`
```json
{"instances": [{"instance": "db1.internal:5432", "db_system": "postgresql", "host_id": "h-1", "host_name": "db1",
                "server_address": "db1.internal", "server_port": 5432, "calls": 423200, "throughput": 117.6,
                "total_time_ms": 1000000, "avg_ms": 2.36, "statements": 312, "errors": 0,
                "avg_active_sessions": 3.4, "top_wait": "Lock", "last_seen": "…"}]}
```
`avg_active_sessions` is the samples of the range divided by its sampling instants (`null` without session
sampling); `top_wait` is `CPU` when most samples were not waiting. `sort`: `time` (default), `calls`, `avg`, `aas`, `errors`, `statements`, `instance`,
`host`, `wait`, `last_seen`; a missing value is last either way. With no `limit` this is every instance. It is sorted after merging statement
statistics and session samples, which are read up to 500 instances each, so it is complete only up to those. `has_more` says whether there is another page.

### `GET /api/v1/db/queries?instance=&from=&to=&sort=&dir=&db=&q=&limit=&offset=`
`sort`: `time` (default), `calls`, `avg`, `rows`, `rows_per_call`, `errors`, `reads`, `statement`; `q` is a case-insensitive substring of the
statement; `limit` ≤ 1000. The response has `has_more`, and `time_share` is of the whole instance and not of the page.
```json
{"total_time_ms": 1000000,
 "queries": [{"fingerprint": "696841490555676800", "query_id": "-4242", "text": "UPDATE orders SET amount = ? WHERE id = ?",
              "db_names": ["shop"], "calls": 1200, "throughput": 0.33, "total_time_ms": 540000, "avg_ms": 450,
              "time_share": 0.54, "rows": 1200, "rows_per_call": 1, "rows_examined": 0, "errors": 0,
              "no_index_used": 0, "blocks_hit": 4800, "blocks_read": 24, "cache_hit_ratio": 0.995}]}
```

### `GET /api/v1/db/queries/{fingerprint}?instance=&from=&to=&step=`
One statement: its totals, the series (`step` ≥ 60 s), every distinct execution plan (newest first, `is_current`,
`plan_change`), the wait events of its samples and the APM services that run it (the normalized text is the join,
db-monitoring.md §4.1). `404 not_found` when the statement did not run on the instance in the range.
```json
{"from": "…", "to": "…", "step": "60s", "db_system": "postgresql", "query": {…as above…},
 "points": [{"t": 1757757600000, "calls": 20, "throughput": 0.33, "total_time_ms": 42, "avg_ms": 2.1, "rows": 20}],
 "plans": [{"plan_hash": "9066c2e27543bd21", "format": "json", "plan": "[{\"Plan\":…}]", "total_cost": 8.3,
            "db_name": "shop", "first_seen": "…", "last_seen": "…", "captures": 2, "is_current": true, "plan_change": false}],
 "waits": [{"type": "Lock", "event": "transactionid", "samples": 90, "share": 0.9}],
 "callers": [{"service_name": "checkout", "environment": "prod", "calls": 12000, "avg_ms": 3.1, "errors": 0}]}
```

### `GET /api/v1/db/activity?instance=&from=&to=&step=`
Average active sessions per wait type per step, the top wait events and the statements with the most samples.
```json
{"from": "…", "to": "…", "step": "60s",
 "series": [{"wait_type": "Lock", "points": [[1757757600000, 2.4]]}],
 "waits": [{"type": "Lock", "event": "transactionid", "samples": 1445, "share": 0.62}],
 "top_queries": [{"fingerprint": "…", "text": "UPDATE …", "samples": 1200, "avg_active_sessions": 2.1,
                  "top_wait": "Lock:transactionid"}]}
```

### `GET /api/v1/db/activity/waits?instance=&from=&to=&sort=&dir=&limit=&offset=`
Every wait event of the range, where `/db/activity` holds the top 20: `{"waits": [{"type", "event", "samples", "share"}], "has_more"}`. `sort`: `samples`
(default), `type`, `event`. `share` is of all the instance's samples in the range, where in `/db/activity` it is of the 20.

### `GET /api/v1/db/activity/queries?instance=&from=&to=&sort=&dir=&limit=&offset=`
Every statement the samples caught, where `/db/activity` holds the top 20: `{"queries": [{"fingerprint", "text", "samples", "avg_active_sessions",
"top_wait"}], "has_more"}`. `sort`: `samples` (default), `statement`, `wait`.

### `GET /api/v1/db/sessions?instance=&at=`
The latest sampling instant at or before `at` (unix ms, default now) within the last 5 minutes. `blocks` counts
the sessions waiting for this one, directly or through a chain. It has no pages, because a blocking chain can only be drawn over the whole sample: it holds the
1000 longest running sessions, and `has_more` is true when the sample had more.
```json
{"sampled_at": "…",
 "sessions": [{"session_id": "4700", "state": "idle in transaction", "wait_type": "Client", "wait_event": "ClientRead",
               "db_name": "shop", "user": "app", "application": "checkout", "client_address": "10.0.0.7",
               "duration_ms": 61000, "fingerprint": "", "text": "", "blocking_session_ids": [], "blocks": 2}]}
```

### `GET /api/v1/db/lookup?db_system=&statement=&from=&to=`
Instances whose statistics hold a normalized statement — the link from an APM database call to the server view.
```json
{"matches": [{"instance": "db1.internal:5432", "fingerprint": "…", "host_name": "db1", "calls": 967, "avg_ms": 0.2}]}
```

## Continuous profiling

Which function spent the time *inside* a slow span ([profiles.md](profiles.md)). Reads are telemetry reads
(any role, API keys too) and go through `profiles` (`0095_profiles`), where the call stack was already
expanded at ingest — so a flame graph is one aggregation, not five joins.

A **profile type is required** wherever values are summed, and is deliberately not defaulted to `cpu`:
nanoseconds and bytes do not add up, so a chart over an unstated type would be a number with no unit. Every
response repeats the `unit` the profile's own `ValueType` declared, so a chart never hard-codes "ns".

### `GET /api/v1/profiles/services?from=&to=&sort=&dir=&limit=&offset=`
`sort`: `samples` (default), `total`, `last_seen`, `service`, `environment`, `type`. With no `limit` it answers with everything up to `OPENLOG_API_MAX_ROWS`, and the response carries `has_more` (see [Lists](#lists)).

`{"services": [{"service", "environment", "type", "unit", "samples", "total", "last_seen"}]}`.

One entry per service, environment and profile type — this is what tells a caller which types the other two
endpoints will accept.

### `GET /api/v1/profiles/flame?service=&type=&environment=&host=&limit=&from=&to=`
```json
{"unit": "nanoseconds", "type": "cpu",
 "flame": {"name": "all", "value": 4200000,
           "children": [{"name": "main", "value": 4200000,
                         "children": [{"name": "handleRequest", "value": 3100000}]}]}}
```
The tree a flame graph draws, root first. Identical stacks are folded in ClickHouse; `limit` caps the
distinct stacks at 20000, ordered by value, so what falls off the end is the narrowest slivers.

### `GET /api/v1/profiles/functions?service=&type=&environment=&host=&limit=&from=&to=`
`{"unit", "type", "total", "functions": [{"function", "self", "samples"}]}`.

Functions ranked by **self time**: the value attributed to the innermost frame, which is the first question
asked of a profile. `total` is the sum of the rows returned, not of the window, so a percentage is of
something the caller can see.

## Alerting

Rules, incidents, notification channels, routing rules, mute windows and the delivery log of the caller's
organization. Semantics
(rule types, evaluation, state machine, notifications, payloads, secrets): [alerting.md](alerting.md); shapes:
[openapi.yaml](openapi.yaml) tag `alerts`; tables: [postgres.md](postgres.md#alerting-0004_alerting). Reads need any role
(API keys too); writes need the role in [Roles](#roles) — an API key whose role allows them writes too (CSRF as usual for sessions): members create rules and
mutes and change only those they created (`403 permission_denied` otherwise), work on incidents; admins and owners change
everything and manage channels. Not available with `OPENLOG_AUTH_MODE=static` (`404`). Every write is audited
(`alert.*`, alerting.md §7).

| Endpoint | Notes |
|---|---|
| `GET /api/v1/alerts/rule-types` | `{"types": [{"type", "available", "reason"}]}` |
| `GET /api/v1/alerts/rules?type=&enabled=` · `POST /api/v1/alerts/rules` | list ordered by name; create → `201` Rule. `409` at `OPENLOG_ALERT_MAX_RULES_PER_ORG` |
| `GET /api/v1/alerts/rules/{id}` | Rule + `series` (non-ok series states) |
| `PUT /api/v1/alerts/rules/{id}` · `DELETE …` | full replacement (optional `version` → `409` when stale); changing `type`/`condition` resolves open incidents (`rule_changed`); delete resolves them (`rule_deleted`), incidents are kept |
| `POST /api/v1/alerts/rules/{id}/enable` · `…/disable` | disable resolves open incidents (`rule_disabled`) |
| `POST /api/v1/alerts/rules/preview` `{"rule": RuleInput, "hours": 1..24}` | evaluates the unsaved definition over the last hours through the tenant-scoped query layer (viewer): `{"from", "to", "step_seconds", "operator", "threshold", "recovery_threshold", "unit", "series": [{"key", "labels", "points": [[ms, value\|null]], "transitions": [{"at", "state", "value"}], "incidents": [{"opened_at", "resolved_at", "peak"}]}], "truncated", "approximate"}` |
| `GET /api/v1/alerts/rules/{id}/evaluations?from=&to=` | evaluation history from ClickHouse (alerting.md §3.6; default last 24 h, ≤ 30 days, ≤ 500 buckets): `{"from", "to", "step_seconds", "evaluations": [{"at", "firing_series", "evaluations", "errors", "duration_ms", "max_duration_ms"}], "series": [{"series_key", "labels", "points": [[ms, value\|null, state]]}], "truncated"}` |
| `GET /api/v1/alerts/incidents?state=open,acknowledged&rule_id=&severity=&limit=&cursor=` | newest first (default 50, max 500), `next_cursor` (`null` on the last page; pass it as `cursor` for the next one), `counts {open, acknowledged, resolved (7 d)}` |
| `GET /api/v1/alerts/incidents/{id}` | Incident + `events` (timeline) + `deliveries` |
| `POST /api/v1/alerts/incidents/{id}/acknowledge` · `…/resolve` `{"note"?}` · `…/notes` `{"text"}` | ack is idempotent (`409` when resolved; stops re-notifications) and enqueues an `acknowledged` notification for the incident's PagerDuty/Opsgenie/Telegram channels (alerting.md §5.1); resolve enqueues resolve notifications; note → `201` event |
| `GET /api/v1/alerts/channels` · `POST` · `GET/PUT/DELETE /api/v1/alerts/channels/{id}` | types `slack`·`email`·`webhook`·`teams`·`pagerduty`·`opsgenie`·`telegram` (`config.telegram`: `chat_id`, optional `message_thread_id` and `buttons`); secrets are write-only (`url`, `hmac_secret`, `smtp_password`, `routing_key`, `api_key`, `bot_token`; `secret_hints` masked; omitted secret fields keep stored values; `generated_secrets` once on create); list carries `secrets_configured`. `409` without `OPENLOG_SECRETS_KEY` |
| `POST /api/v1/alerts/channels/{id}/test` | synchronous test send: `{"success", "status_code", "error", "duration_ms", "notification_id"}` (always `200` when the channel exists). PagerDuty and Opsgenie tests open and close the alert at once |
| `GET /api/v1/alerts/routing-rules` · `POST` · `GET/PUT/DELETE /api/v1/alerts/routing-rules/{id}` | ordered routing rules (alerting.md §5.6): `{name, position, enabled, is_default, channel_ids, match {severities, services, rule_types, labels, time_window}}`; reads any role, writes admin/owner. `409` for a second default route or at 100 rules |
| `POST /api/v1/alerts/routing-rules/reorder` `{"ids": [...]}` | admin/owner: sets the evaluation order; `ids` must list every routing rule of the organization exactly once (`400` otherwise) → the reordered list |
| `GET /api/v1/alerts/mutes?include_expired=` · `POST` · `PUT/DELETE /api/v1/alerts/mutes/{id}` | `starts_at`/`ends_at` (≤ 90 days), `rule_ids`, label `matchers`; `active` computed. Recurring: `schedule {timezone, days\|rrule, start_time, end_time, from, until}` (alerting.md §5.2); responses then carry the current or next occurrence in `starts_at`/`ends_at` |
| `POST /api/v1/alerts/mutes/preview` `{"schedule"}` | any role: validates an unsaved schedule, `{"occurrences": [{"starts_at", "ends_at"}]}` (≤ 5, exceptions applied). Mute responses carry the same list as `upcoming`; schedules accept `FREQ=MONTHLY` rules, `exdates` and `holiday_calendar_ids` (alerting.md §5.2) |
| `GET /api/v1/alerts/holiday-calendars` · `POST` · `GET/PUT/DELETE /api/v1/alerts/holiday-calendars/{id}` | named holiday date sets `{name, description, dates: ["YYYY-MM-DD" \| "MM-DD"]}` (≤ 1000) with `mute_count`; writes admin/owner; delete → `409` while mutes reference it |
| `GET /api/v1/alerts/templates?category=&integration=` | recommended rule templates (alerting.md §2.8): `{"templates": [{"id", "category", "integration", "rule_type", "severity", "metric", "reference_metric", "name": {en, tr}, "description", "params": [...]}]}` |
| `POST /api/v1/alerts/templates/{id}/render` `{"params", "language", "name", "channel_ids"}` | viewer (reads telemetry for ratio thresholds): `{"rule": RuleInput, "reference": {"metric", "value", "ratio"} \| null}`; `400` for invalid params, `404` unknown template, `409` when a ratio reference is missing or 0 |
| `GET /api/v1/alerts/deliveries?channel_id=&incident_id=&status=&limit=` | delivery log newest first (default 100, max 500) with `attempt_log` |

### Anomalies

Sudden changes that openlog finds without a rule ([alerting.md](alerting.md) §8, D-204). Settings and the curve are described there.

| Endpoint | Notes |
|---|---|
| `GET /api/v1/anomalies?state=active\|ended\|all&area=&limit=&offset=` | `{"anomalies", "has_more", "total", "coverage"}`; what goes on first, then the newest (default `active`, 50, at most 200). `coverage`: how many are watched and learning, until when, and whether the detection keeps up (`state`: `off`, `starting`, `ok`, `behind`) |
| `GET /api/v1/anomalies/{id}` | Anomaly + `series` `[{t, value, normal_low, normal_high}]` in steps of `step_seconds`, `why` (codes) and `related_anomalies` |
| `POST /api/v1/anomalies/{id}/expected` `{"scope": "once"\|"signal"\|"subject"}` | "this is normal"; member and above |
| `GET /api/v1/anomalies/settings` · `PUT` | `{enabled, areas, sensitivity, notify, muted: [{subject, signal}]}`; the write is a full replacement, admin and owner |

## Query language (OQL)

Language: [oql.md](oql.md). Any role and API keys (`telemetry.read`); the tenant comes from the principal as for every
telemetry endpoint. Available in both auth modes. Responses carry `Cache-Control: no-store`.

### `POST /api/v1/query` `{"query", "from"?, "to"?, "variables"?}`
`from`/`to` (RFC3339 or unix ms, both or neither) override `SINCE`/`UNTIL` (dashboards' time picker). `variables`:
`{"name": "value" | ["v1", "v2"]}` (§3 of oql.md). Result:
```json
{"kind": "single" | "facets" | "timeseries" | "histogram", "event_type": "Log",
 "columns": [{"name": "count(*)", "function": "count", "type": "number" | "string"}],
 "facets": ["service.name"],
 "rows": [{"facets": ["api"], "values": [42, null]}],
 "series": [{"facets": ["api"], "column": 0, "points": [[1757757600000, 42], [1757757660000, null]]}],
 "buckets": [{"from": 0, "to": 25, "count": 17}],
 "compare": {"offset_seconds": 86400, "rows": [], "series": [], "buckets": []} | null,
 "metadata": {"from": "…", "to": "…", "bucket_seconds": 60 | null, "rollup": false, "table": "logs",
              "rows_read": 123456, "bytes_read": 7890123, "elapsed_ms": 35, "queries": 1, "facet_limit": 10,
              "truncated": false, "warnings": ["attribute http.route is read from attributes['http.route']"]}}
```
- `single`: no `FACET`/`TIMESERIES`, one row without facets. `facets`: one row per group (ordered by the first column,
  descending; `truncated` = more groups than `LIMIT`). `timeseries`: one series per group × column, points
  `[bucket start ms, value]` for every bucket of the range. `histogram`: `buckets` only. Unused arrays are `[]`.
- `400 invalid_argument`: syntax/validation error (message `line L, column C: …`), range or size limits (oql.md §5).
- `422`/`429`/`504`: organization query limits and timeout (as other telemetry endpoints).

### `POST /api/v1/query/validate` `{"query", "variables"?}`
Parses and plans without reading ClickHouse (`200` also for invalid queries):
```json
{"valid": false, "event_type": "Log" | null, "kind": "facets" | null, "variables": ["host"],
 "errors": [{"message": "unknown attribute \"sevrity\" for Log", "offset": 30, "length": 7, "line": 1, "column": 31}],
 "warnings": [{"message": "…", "offset": 0, "length": 0, "line": 1, "column": 1}]}
```

### `GET /api/v1/query/schema?event_type=`
Event types with their attributes (`name`, `type`, `aliases`, `rollup`), `maps` (`attributes`, `resource`) and
`max_range_seconds`; functions (`name`, `signature`, `description`); keywords. With `event_type`, also the most frequent
map keys of the last hour (`attribute_keys`, `resource_keys`, ≤ 200 each) and, for `Metric`, `metric_names` (≤ 500).

## Dashboards

Custom dashboards of OQL widgets (`OPENLOG_AUTH_MODE=postgres` only; `404` otherwise). Table: [postgres.md](postgres.md#dashboards-0020_dashboards).
Reads: any role and API keys; `visibility: "private"` dashboards are visible only to their creator (and to admins once
the creator's account is deleted). Writes need the role in [Roles](#roles), API keys included (CSRF as usual for
sessions): members create, import and duplicate dashboards and change/delete their own; admins and owners
change/delete any `org` dashboard (`403` otherwise). A dashboard created with an API key has no creator, so only
admins (or an `admin` key) can change it afterwards (D-133). Every
write is audited (`dashboard.{create,update,delete,duplicate,import}`, target `dashboard`).

Dashboard:
```json
{"id": "…", "name": "Checkout", "description": "", "visibility": "org" | "private", "version": 3,
 "variables": [{"name": "host", "label": "Host", "type": "query" | "list" | "text",
                "query": "SELECT count(*) FROM Log FACET host.name LIMIT 100", "values": [], "default": [],
                "multi": true, "include_all": true}],
 "pages": [{"id": "…", "name": "Overview", "widgets": [
   {"id": "…", "title": "Errors", "visualization": "line" | "area" | "bar" | "table" | "billboard" | "pie" | "heatmap" | "markdown",
    "layout": {"x": 0, "y": 0, "w": 6, "h": 3}, "query": "SELECT count(*) FROM Log WHERE host.name IN ({{host}}) TIMESERIES",
    "markdown": "", "unit": "" | "number" | "percent" | "bytes" | "bytesPerSec" | "ms" | "s",
    "thresholds": [{"value": 100, "severity": "warning" | "critical"}], "options": {"stacked": false, "legend": true}}]}],
 "created_by_user_id": "…" | null, "created_by_email": "…", "created_at": "…", "updated_at": "…", "can_edit": true}
```
Validation (`400`): name 1–200 characters, description ≤ 2000; 1–20 pages (an empty list becomes one page "Page 1"),
page names 1–100; ≤ 100 widgets per page; layout on a 12-column grid (`0 ≤ x`, `1 ≤ w ≤ 12`, `x + w ≤ 12`, `0 ≤ y ≤ 10000`,
`1 ≤ h ≤ 50`); non-markdown widgets need a query that parses and validates (oql.md; variables may be unset), markdown
widgets ≤ 20 000 characters; ≤ 10 variables with unique names (`[A-Za-z_][A-Za-z0-9_]{0,63}`), `query` variables need an
OQL query with `FACET` (values = first facet), ≤ 200 `values`; ≤ 10 thresholds per widget. Widget and page ids are kept when
the input carries a valid id of the same dashboard, otherwise new ids are assigned.

### `GET /api/v1/dashboards?q=`
`{"dashboards": [{"id", "name", "description", "visibility", "page_count", "widget_count", "created_by_email",
"updated_at", "can_edit"}]}`, by name; `q` filters by name substring (case-insensitive).

### `POST /api/v1/dashboards` · `GET /api/v1/dashboards/{id}` · `PUT /api/v1/dashboards/{id}` · `DELETE /api/v1/dashboards/{id}`
Input: `{"name", "description", "visibility", "variables", "pages", "version"}` (`version` required on `PUT`: the
version that was read; `409 failed_precondition` when the dashboard changed meanwhile). `POST` → `201` Dashboard, `PUT`
→ `200` Dashboard (version + 1, whole document replaced), `DELETE` → `204`. Unknown or invisible id → `404`.

### `POST /api/v1/dashboards/{id}/widgets` `{"page_id"?, "widget"}`
Appends one widget below the existing ones of the page (default: first page; `layout.y` is recomputed) → `200`
Dashboard. Same permission as `PUT`.

### `POST /api/v1/dashboards/{id}/duplicate` `{"name"?}`
Copies a readable dashboard as a new dashboard of the caller (default name `"<name> (copy)"`, same visibility) → `201`.

### `GET /api/v1/dashboards/{id}/export` · `POST /api/v1/dashboards/import`
Export: `{"openlog_dashboard": 1, "name", "description", "variables", "pages": [{"name", "widgets": [widget without
id]}]}`. Import takes the same document (plus optional `"visibility"`), validates it like `POST` and answers `201`
Dashboard; unknown `openlog_dashboard` versions → `400`.

### Cross-widget filters
Clicking a facet value in a widget (table row, bar, pie slice, billboard, heatmap row or chart legend entry) adds a
dashboard filter `attribute = value` (several values of one attribute are separate filters and all must match). The web UI
keeps the filters in the URL (`filters`) and sends them with every widget query as `POST /api/v1/query`
`"filters": [{"attribute": "host.name", "value": "web-1", "event_type": "Log"}]` (≤ 10). Each filter is ANDed with the
widget query's `WHERE` at plan level (bound parameter) only where the widget's event type has the attribute; skipped
filters are listed in `metadata.ignored_filters` ([oql.md](oql.md) §7). Filters are not saved with the dashboard and do
not apply to share links or reports.

### Version history: `GET /api/v1/dashboards/{id}/versions` · `GET …/versions/{version}` · `POST …/versions/{version}/restore`
Every save (create, `PUT`, add widget, restore) stores the whole document as a new version; the newest 50 versions of a
dashboard are kept (D-086). Reads: whoever can read the dashboard.
List: `{"versions": [{"version", "author_user_id" | null, "author_email", "created_at", "restored_from" | null,
"page_count", "widget_count"}], "current_version", "can_restore"}`, newest first.
One version: the list entry plus `"document": {"name", "description", "visibility", "variables", "pages"}` (with page and
widget ids), `"current_version"`, `"previous_version"` (the next older stored version, or `null`), `"changes"` (diff from
the previous version to this one, `null` without one) and `"differences_from_current"` (diff from the current document to
this version, i.e. what a restore changes). Diff: `{"name", "description", "visibility", "variables": bool,
"pages_added" | "pages_removed" | "pages_renamed": [{"id", "name"}], "widgets_added" | "widgets_removed" |
"widgets_changed": [{"id", "title", "page", "fields"?: ["title" | "visualization" | "layout" | "query" | "markdown" |
"unit" | "thresholds" | "options" | "page"]}]}` (pages and widgets matched by id; `page` is the page name).
Restore `{"version"}` (the current version that was read; `409` when it changed) saves the stored document as a new
version with `restored_from` → `200` Dashboard. Same permission as `PUT`; the dashboard keeps its current visibility; page
and widget ids of the stored version are kept; a stored query that no longer validates → `400`. Unknown or pruned version
→ `404`. Audit: `dashboard.restore`. Saves by api pods of an older release (rolling upgrade) are missing from the history.

### Sharing settings: `GET /api/v1/dashboards/settings` · `PUT /api/v1/dashboards/settings` `{"share_links_enabled", "report_domains"?}`
Organization-wide: `{"share_links_enabled": false, "report_domains": [], "updated_at" | null, "can_edit"}`. Share links are
off by default. `report_domains` (≤ 20 domain names, lower-cased, a leading `@` is dropped) are the e-mail domains
scheduled reports may be sent to besides members. Reads: every role and API keys; `PUT`: signed-in admins and owners
(`403` otherwise). Disabling share links stops all existing links immediately (they are kept and work again when
re-enabled, unless expired or revoked). Audit: `dashboard.settings.update`.

### Share links: `GET /api/v1/dashboards/{id}/shares` · `POST /api/v1/dashboards/{id}/shares` · `DELETE /api/v1/dashboards/{id}/shares/{share_id}`
Read-only public links to one dashboard (D-087). Create: editors of the dashboard (same as `PUT`); list and revoke: editors
and admins/owners who can read the dashboard. `POST` `{"label"?, "expires_at", "range"}` or `{"label"?, "expires_at",
"from", "to"}`, optional `"variables": {"name": ["v", …]}`:
- `expires_at` is required, 5 minutes to 90 days ahead (links cannot be extended; create a new one);
- `range` is a relative range `<n>m`, `<n>h` or `<n>d` (1 minute – 31 days, ending at the time of each request); `from`/`to`
  is a fixed range (≤ 31 days);
- `variables` lock variable values (names of the dashboard's variables; `"*"` or no value = All); viewers cannot change them;
- ≤ 20 active links per dashboard; label ≤ 100 characters; share links disabled → `409 failed_precondition`.

→ `201` `{"id", "label", "range" | null, "from" | null, "to" | null, "variables", "created_by_email", "created_at",
"expires_at", "revoked_at" | null, "last_used_at" | null, "use_count", "active", "token", "path"}`. The token (`olds_` + 43
base64url characters, 256 random bits) is returned only in this response; only its SHA-256 hash is stored. `path` is the
web UI page `/shared/dashboards/{token}`. `GET` returns `{"shares": [same objects without token and path],
"share_links_enabled"}`, newest first; `DELETE` revokes (idempotent) → `200` share. `last_used_at` and `use_count` are
updated at most once a minute per link. Audit: `dashboard.share.create`, `dashboard.share.revoke`, and
`dashboard.share.access` (no actor, client IP) when a link is used after more than an hour without use.

A link stops working when it expires or is revoked, share links are disabled for the organization, its creator is no
longer a member of the organization, or the dashboard is deleted.

### Public share link endpoints (no authentication)
`GET /api/v1/public/dashboards/{token}` → `{"name", "description", "pages": [{"id", "name", "widgets": [{"id", "title",
"visualization", "layout", "markdown", "unit", "thresholds", "options"}]}], "variables": [{"name", "label", "values"}],
"time_range": {"range" | null, "from" | null, "to" | null}, "expires_at"}`. No query text, version, creator, e-mail
addresses, dashboard or organization ids or names are returned.
`GET /api/v1/public/dashboards/{token}/widgets/{widget_id}/result` → the result of the widget's stored query (shape of
`POST /api/v1/query`) for the link's time range and locked variables, run with the owning organization's tenant scope,
query limits and timeout; `metadata.table`, `rows_read` and `bytes_read` are blanked and `warnings` is empty. The request
takes no parameters: clients cannot run other queries or change the range, variables or filters. Markdown or unknown
widget → `404`; a stored query that no longer validates → `422`.
Unknown, expired, revoked or disabled links → `404 not_found` with one message for all cases. Rate limits (cluster-wide,
D-096): 600 requests per minute per client IP, 1200 per link, and once an IP has 30 failed lookups within a minute every
request of that IP is refused → `429 resource_exhausted` with `Retry-After`. The windows slide (previous minute weighted
by its unelapsed share + current minute) and are shared by all api pods through PostgreSQL (`rate_limit_counters`,
postgres.md): each pod decides requests far from a limit locally and writes its counts once a second, and writes
synchronously (exact enforcement) once its unwritten share reaches 1/8 of the remaining headroom — so with up to 8 pods
the limits are not exceeded, beyond that by at most (pods/8 − 1) × the remaining headroom. Failed lookups counted on
another pod are seen within about a second. When PostgreSQL is unreachable each pod counts on its own for 5 seconds
before retrying (limits then apply per pod); static auth mode (no PostgreSQL) always counts per pod. Every response carries
`Cache-Control: no-store`, `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'; base-uri 'none';
form-action 'none'`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex, nofollow`,
`X-Content-Type-Options: nosniff` and `Cross-Origin-Resource-Policy: same-origin`; no CORS headers. The web UI page
`/shared/dashboards/{token}` is served with `Referrer-Policy: no-referrer` and `X-Robots-Tag: noindex, nofollow` and shows
the dashboard read-only without navigation.

### Scheduled reports: `GET /api/v1/dashboards/{id}/reports` · `POST` · `PUT …/reports/{report_id}` · `DELETE …/reports/{report_id}`
E-mail summaries of a dashboard (D-087). Create: editors of the dashboard; list, change and delete: editors and
admins/owners who can read the dashboard. Input: `{"name"?, "frequency": "daily" | "weekly", "weekday"?: 0–6 (0 = Sunday;
weekly), "hour": 0–23, "minute"?: 0–59, "timezone"?: IANA time zone (default `"UTC"`), "recipients": ["…"] (1–20),
"language"?: "en" | "tr", "range"?: relative range (default `"24h"` daily, `"7d"` weekly), "variables"?: {…},
"enabled"?: true}`. Recipients must be members of the organization or in its `report_domains`; reports of a `private`
dashboard only go to its creator (`400` otherwise). ≤ 10 reports per dashboard. → `201`/`200` `{"id", "name", "frequency",
"weekday", "hour", "minute", "timezone", "recipients", "language", "range", "variables", "enabled", "created_by_email",
"created_at", "updated_at", "next_run_at" | null, "last_run": {"period", "status": "running" | "sent" | "partial" |
"failed" | "skipped", "error", "recipients", "started_at", "finished_at" | null} | null}`; `DELETE` → `204`. Audit:
`dashboard.report.{create,update,delete}`.

Sending (api leader, job `dashboard-reports`, checked every minute): a report is due when its latest scheduled local time
passed within the last 6 hours and after the report was created or last changed. The period (local date) is claimed in
`dashboard_report_runs` before anything is sent, so a period is sent at most once, also across leader changes (a crash
while sending is not retried). Removing a member removes their address from recipient lists at once (D-096). Recipients are checked again before sending (members who left and removed domains are
skipped). The stored queries of up to 50 widgets (markdown widgets are skipped) run server-side for
`[scheduled time − range, scheduled time)` with the organization's tenant scope, query limits and the report's variables.
The e-mail (subject, text and HTML in the report's language) shows single values, facet tables, and average/min/max/last
per timeseries series as simple HTML tables (≤ 20 rows per widget) with a link to the dashboard for that period
(`OPENLOG_PUBLIC_URL`). Without `OPENLOG_SMTP_HOST` runs are recorded as `failed`.
PNG chart images (D-097, [operations/reports.md](../operations/reports.md)): with `OPENLOG_RENDERER_URL` the leader signs
a render token for the report period and asks `openlog-renderer` (separate image, headless Chromium) for the images of
the web app's print view `/print/dashboard`. Widgets that got an image are shown as inline `image/png` parts
(`multipart/related`, `Content-ID: <widget-N@openlog>`, ≤ 1 MiB each, ≤ 10 MiB per e-mail) instead of their table; the
plain text part always carries the tables. A renderer error or timeout (`OPENLOG_RENDERER_TIMEOUT`), a widget whose query
failed or an image over the caps falls back to the table; the run is still `sent`.

### Report print view: `GET /api/v1/render/dashboard` · `GET /api/v1/render/dashboard/widgets/{widget_id}/result`
Internal endpoints for `openlog-renderer`; they exist only with `OPENLOG_RENDERER_URL`. Authentication:
`Authorization: Bearer olrt_…` render token only (sessions, API keys and share tokens are refused; the render token is
refused by every other endpoint). A token is `olrt_` + base64url(JSON claims) + `.` + base64url(HMAC-SHA256), signed with
a key derived from `OPENLOG_KEY_HASH_SECRET` (else `OPENLOG_SECRETS_KEY`), valid ≤ 10 minutes (the job uses 5), bound to
one organization and its tenant, one dashboard, one enabled scheduled report and the report period. Responses are those of
the share link endpoints (`SharedDashboard` with `time_range.from`/`to` = the report period, `expires_at` = token expiry;
the redacted OQL result) with the same headers. Invalid, expired or forged token → `401 unauthenticated`; deleted
dashboard, deleted or disabled report → `404`.

## Usage and plans

Usage metering, plan limits, quota status and billing ([usage.md](usage.md), D-079–D-081). Reads: every role of the
organization and API keys. Export: admin, owner. Plan assignment: superadmins only (`OPENLOG_SUPERADMIN_EMAILS`, a
session user with a verified e-mail address; organization membership not required). `period` is `current` (default),
`previous` or `YYYY-MM` (UTC calendar month); anything else → `400`. In static auth mode the default plan applies and
the admin and webhook endpoints do not exist.

### `GET /api/v1/usage?period=`
`{"organization": {"id","name","tenant_id"}, "period": {"id","start","end","data_until"}, "saas_mode", "plan":
{"id","name","description","limits","enforcement"}, "plan_assigned", "usage": {"signals": [{"signal","items","bytes",
"ingest_bytes","ingest_requests"}], "ingest_bytes", "hosts", "containers", "services", "active_hosts", "query":
{"queries","failed","read_rows","read_bytes","cpu_seconds","memory_bytes"}}, "stored": [{"signal","retention_days",
"bytes","compressed_bytes"}], "limits": [{"metric","used","limit","percent","level"}], "level", "ingest_blocked",
"projection": {"ingest_bytes","ingest_percent"?}, "can_manage_plan", "billing_enabled"}`. `plan` is the effective plan
(overrides applied); `limits` is evaluated at request time (`metric` `ingest_bytes`, `hosts`, `users`; `limit` 0 =
unlimited; `level` `ok`, `warning`, `exceeded`). `stored` covers each signal's effective retention up to now.

### `GET /api/v1/usage/daily?period=`
`{"period", "days": [{"day": "YYYY-MM-DD", "signals": […], "ingest_bytes", "hosts", "containers", "services", "query"}]}`
— days with any usage, ascending.

### `GET /api/v1/usage/top?period=&by=service|host&limit=`
`{"period", "by", "entries": [{"key", "items", "bytes", "bytes_by_signal": {"traces","logs","metrics"}}]}` ordered by
stored bytes; `limit` 1–100 (default 10).

### `GET /api/v1/usage/export?period=&format=csv|json`
Admin, owner. Attachment `openlog-usage-<tenant>-<period>.<format>`. CSV (`text/csv`): `tenant_id,period,day,metric,value`
long format (usage.md §9); JSON: `{"organization", "plan_id", "period", "totals", "days"}`.

### `GET /api/v1/usage/status`
Latest stored evaluation (every minute, api leader): `{"level", "ingest_blocked", "metrics": [QuotaMetric], "saas_mode",
"plan_id"?, "evaluated_at"?, "period_start"?}`; `{"level": "ok", "metrics": []}` before the first evaluation. Used by the
UI banner.

### `GET /api/v1/plans`
`{"plans": [Plan], "default"}` — the configured catalog. Each plan carries `trial_days` (`0` = no trials) and
`trial_fallback_plan` (the plan assigned when its trial ends; `""` for plans without trials).

### `GET /api/v1/usage/query-limits` · `PUT /api/v1/usage/query-limits` · `DELETE /api/v1/usage/query-limits`
ClickHouse query limits of the organization and where each comes from ([usage.md](usage.md) §4.5; postgres auth mode).
Read: every role and API keys. `PUT`/`DELETE`: superadmins; owners (session) only when `OPENLOG_SAAS_MODE` is off —
otherwise `403`. Response `{"defaults", "plan", "organization": {"max_memory_usage","max_rows_to_read","max_bytes_to_read",
"updated_at","updated_by"} | null, "environment": {…} | null, "effective", "sources": {"max_memory_usage": "default"|"plan"|
"organization"|"environment", …}, "can_manage", "refresh_seconds"}`; value objects carry the three settings (bytes, rows,
bytes; `0` = not set by openlog). `PUT` body `{"max_memory_usage"?, "max_rows_to_read"?, "max_bytes_to_read"?}` replaces
the organization setting: a number (`0`–`2^62`) sets the value, `null`/absent inherits; negative → `400`; all absent =
`DELETE`. Both answer the new state; other pods apply it within `refresh_seconds`. Audit `query_limits.update` /
`query_limits.delete`.

### `GET /api/v1/admin/orgs/{org}/plan` · `PUT /api/v1/admin/orgs/{org}/plan`
Superadmin. `{org}` is the organization id or tenant id (`404` when unknown). Response `{"organization", "plan_id",
"assigned", "overrides", "billing": {"provider","customer_id","subscription_id"}, "note", "updated_at", "updated_by",
"effective": Plan}`. `PUT` body `{"plan_id", "overrides"?, "billing"?, "note"?}`: unknown `plan_id`, invalid overrides or a
`retention_days` override longer than the longest plan retention → `400`. Absent `overrides`/`billing`/`note` keep the
stored values. Audit `plan.update`.

### `POST /api/v1/billing/webhooks/{provider}`
Public; the configured provider (`OPENLOG_BILLING_PROVIDER`) verifies the signature. Another or no provider → `404`;
invalid signature or an unmapped plan reference → `400`. `200 {"received": true, "changed"}`.

### Ingest: tenant quota (`429`)
In SaaS mode OTLP ingest answers `429` + `Retry-After` (gRPC `RESOURCE_EXHAUSTED` + `RetryInfo`) with a
`google.rpc.Status` message when the organization's monthly ingest quota is used up or its ingest rate limit is exceeded
(usage.md §4.4).

### Ingest: suspended organization (`403`) and host limit (`429`)
In SaaS mode (D-105) the `google.rpc.Status` body carries a `google.rpc.ErrorInfo` detail (`domain` `openlog`):

- Suspended organization: HTTP `403` / gRPC `PERMISSION_DENIED`, reason `org_suspended`, message
  `organization suspended: ingest is disabled …`. Not retryable by design (no `Retry-After`).
- License key of an organization scheduled for deletion or deleted (all modes, not only SaaS; D-115): HTTP `403` / gRPC
  `PERMISSION_DENIED`, reason `org_deleted`, message `organization deleted: this license key belonged to an organization
  that is scheduled for deletion or deleted; ingest is disabled`. Only keys revoked by the deletion itself get it
  (`license_key_tombstones`), during the grace period and for 365 days after the purge; keys a user revoked, unknown and
  missing keys stay `401` / `UNAUTHENTICATED`. Cached like an unknown key: after a cancellation the key works again
  within the negative cache TTL (10 s). Pods older than D-115 answer `401`.
- Plan host limit (`limits.hosts`): a request whose resources all carry `host.id` values beyond the limit gets HTTP
  `429` + `Retry-After: 300` / gRPC `RESOURCE_EXHAUSTED` + `RetryInfo`, reason `quota_exceeded`, message
  `quota_exceeded: host limit of N hosts …`. When the request also carries admitted hosts, only the resources of the
  rejected hosts are dropped and the response is `200` with OTLP partial success (`rejected_*` counts and the same
  message). Hosts active today or yesterday always keep reporting; resources without `host.id` are not limited.

## SaaS operations

Operator console, organization lifecycle and support access (D-105, D-106; operator guide
[saas.md](../operations/saas.md) §8–§11). Operators are superadmins (`OPENLOG_SUPERADMIN_EMAILS`, session users with a
verified address); every other caller gets `403 permission_denied` on `/api/v1/operator/*` except `GET /operator/me`.
Every operator action needs a `reason` (3–1000 characters) and writes an audit event with the operator as actor into the
**organization's** audit log. `{org}` is the organization id or tenant id. Available with `OPENLOG_AUTH_MODE=postgres`;
enforcement (suspension, limits, trials, flags) additionally needs `OPENLOG_SAAS_MODE=true`.

### `GET /api/v1/operator/me`
Any session. `{"operator": bool, "saas_mode": bool, "scanner_permission": bool}` (the UI shows the console only for operators). On a device `operator` is the same, and what operators do takes a [step-up](#step-up-on-a-device); older servers say `false` there. `scanner_permission`: it may list organizations
and allow them the scanner and the reviewer, after a [step-up](#step-up-on-a-device).

### `GET /api/v1/operator/orgs?q=&plan=&state=&sort=&dir=&limit=&offset=`
`q`: name, tenant id, organization id or member e-mail substring. `plan`: effective plan id. `state`: `active`,
`suspended`, `trial`, `flagged`. `sort`: `created` (default, newest first), `name`, `ingest`, `members`, `last_ingest`. `dir`: `asc` or `desc`, the column's own direction when absent.
`limit` 1–200 (50). Response `{"organizations": [OperatorOrg], "total", "saas_mode"}` with `id`, `tenant_id`, `name`,
`created_at`, `plan_id`, `plan_assigned`, `state`, `suspended_at`, `suspend_reason`, `trial_plan_id`, `trial_ends_at`,
`support_access_until`, `members`, `active_hosts` and `ingest_bytes` / `quota_level` (latest quota evaluation of the
current period), `last_ingest_at` (latest license key use), `open_flags`, `scanner_allowed`, `reviewer_allowed`.

### `GET /api/v1/operator/orgs/{org}`
`{"organization": OperatorOrg + {"member_list": [{user_id,email,name,role,joined_at,last_login_at,email_verified,disabled}] (≤ 500),
"pending_invitations", "keys": {license_keys_active, license_keys_revoked, api_keys_active, scim_tokens_active,
last_ingest_at}, "sso_connections": [{id,protocol,name,enabled,enforce,jit_enabled,last_test_ok}], "verified_domains",
"flags", "support_sessions", "support_access_granted_by"}, "plan": OrgPlan, "quota": UsageStatus|null, "lifecycle",
"audit": [50 newest events, without IP addresses], "usage": {"period", "days", "available"}, "saas_mode"}`. Never secrets,
key values, SSO configuration or IdP metadata. `usage.available=false` when ClickHouse cannot be read.

### Actions
All `POST` with `{"reason"}` (trial: see below):

| Path | Effect | Audit |
|---|---|---|
| `/operator/orgs/{org}/suspend` | Suspend (idempotent). Ingest `403 org_suspended`; members' mutating API requests `403 org_suspended` except sign-in/out, profile, sessions, support access and data export/deletion; queries keep working | `org.suspend` |
| `/operator/orgs/{org}/unsuspend` | Lift the suspension; `409` when not suspended | `org.unsuspend` |
| `/operator/orgs/{org}/allow-scanner`, `…/deny-scanner` | The organization may use openlog-scanner although the installation is open to others, or no longer ([scanner.md](scanner.md)) | `org.scanner.allow`, `org.scanner.deny` |
| `/operator/orgs/{org}/allow-reviewer`, `…/deny-reviewer` | The organization may use the installation's openlog-reviewer, which works with the operator's own account, or no longer ([security-review.md](security-review.md) §11) | `org.reviewer.allow`, `org.reviewer.deny` |
| `/operator/orgs/{org}/trial` | Body `{"plan_id"?, "days"? (1–365) \| "ends_at"?, "reason"}`. Without a running trial: assigns `plan_id` and starts its trial (`days`/`ends_at`, default the plan's `trial_days`). With one: moves its end (`days` are added to the current end) | `plan.update`, `trial.start` / `trial.extend` |
| `/operator/orgs/{org}/reset-quota-notifications` | Deletes the current period's `usage_notifications` so threshold e-mails can be sent again; `{"deleted","period"}` | `quota.notifications_reset` |
| `/operator/orgs/{org}/force-logout` | Revokes every active session of the members (all their organizations), not the operator's; `{"sessions_revoked"}` | `org.force_logout` |
| `/operator/orgs/{org}/resend-verification` | New verification e-mail to every unverified owner; `409` when none; `{"sent_to"}` | `org.owner_verification_resend` |

### Support sessions
- `POST /api/v1/operator/orgs/{org}/support-sessions` `{"reason"}` → `201 SupportSession` `{id, org_id, org_name,
  tenant_id, operator_email, reason, started_at, expires_at, ended_at}`. Requires support access granted by an owner
  (`403 support_access_required`); lasts `OPENLOG_SAAS_SUPPORT_SESSION_TTL`, never beyond the grant. Audit
  `support.session_start`.
- While open, the operator's UI sends `X-Openlog-Support-Session: <id>` on its API requests: the request acts as a
  **viewer** of that organization. Only for the operator's own session (the id is bound to user and session);
  mutating requests other than queries/previews → `403 support_read_only`; an ended/expired session or revoked access
  → `403 support_session_ended`. Every distinct request is audited as `support.request` (`method`, `path`; at most once a
  minute per path per api pod). `/api/v1/operator/*` ignores the header.
- `POST /api/v1/operator/support-sessions/{id}/views` `{"path"}` → `204`, audit `support.page_view` (UI navigation).
- `GET /api/v1/operator/support-sessions` → the operator's open sessions; `DELETE …/{id}` ends one (`support.session_end`).

### Abuse flags
`GET /api/v1/operator/flags?status=open|dismissed|actioned|all&limit=` → `{"flags": [{id, org_id, org_name, tenant_id,
kind (ingest_spike|new_org_hosts|ingest_source_ips), status, details, occurrences, first_seen_at, last_seen_at,
auto_suspended, resolved_by_email, resolved_at, resolution_note, org_suspended}]}`.
`POST /api/v1/operator/flags/{id}/resolve` `{"status": "dismissed"|"actioned", "note"}` → the flag; `404` when not open.
Audit `abuse_flag.resolve`.

### Organization side
- `GET /api/v1/orgs/current/saas` (any member, session) → `{"saas_mode", "suspended", "trial": {plan_id, plan_name,
  ends_at, fallback_plan_id}|null, "support_access": {until, granted_at}|null, "support_session": {id, operator_email,
  expires_at, org_name}|null (only inside a support view), "can_manage_support_access"}`.
- `PUT /api/v1/orgs/current/support-access` `{"duration": "24h"|"7d"}` (owners, own session, not in a support view) →
  the state above; audit `support_access.grant`. `DELETE` revokes it and ends open support sessions
  (`support_access.revoke`).

### Plan users limit
In SaaS mode creating an invitation (members + pending invitations), accepting one, SSO just-in-time provisioning and
SCIM provisioning beyond the effective `limits.users` fail: API `403 quota_exceeded` with the plan, limit and count;
SSO sign-in redirects with `?sso_error=user_limit`; SCIM answers `403`.

## Data export and deletion

Data subject requests (KVKK/GDPR; D-107, [saas.md](../operations/saas.md) §12). Postgres auth mode; every endpoint
except the download link needs a signed-in user (API keys are refused with `403`).

Destructive operations re-authenticate: `password` must be the user's current password (5 wrong attempts per
15 minutes, then `429`); users without a password (single sign-on) must use a session created within the last
10 minutes, otherwise `403` ("sign in again with single sign-on, then confirm within 10 minutes").

### `GET /api/v1/account/privacy`
`{"has_password", "data_export_enabled", "org_deletion_grace_seconds", "reauth_max_age_seconds", "org_deletions": [OrgDeletion]}`
— `org_deletions` are the scheduled or running deletions of organizations where the caller is an owner (those
organizations are no longer selectable, so this is where owners see and cancel them).

### `GET /api/v1/account/data-exports` · `POST /api/v1/account/data-exports`
Personal exports of the caller (newest 20) / request one (`202 {"export": DataExport}`; `409 failed_precondition` while
one is pending or running, `429` after 5 within 24 hours).

### `POST /api/v1/account/delete` `{"confirm_email", "password"?, "code"?}`
Deletes the caller's account (`204`, session cookie cleared). `400` when `confirm_email` is not the caller's address;
`409 failed_precondition` when the caller is the only owner of an organization (message names them). Confirmation
e-mail to the old address; installation-level audit `user.delete` with the pseudonym.

### `GET /api/v1/data-exports` · `POST /api/v1/data-exports` `{"from"?, "to"?, "signals"?: ["logs", "traces", "metrics"]}` (owner)
Organization exports (newest 50) / request one: without `signals` only PostgreSQL data; with signals `from`/`to` are
required and the range must not exceed `OPENLOG_DATA_EXPORT_MAX_RANGE` (`400`). `202 {"export": DataExport}`, same
`409`/`429` as personal exports. Audit `data_export.request`.

`DataExport`: `id`, `kind` (`organization`/`user`), `status` (`pending`, `running`, `completed`, `failed`, `expired`),
`signals`, `from`, `to`, `requested_by`, `size_bytes`, `telemetry_rows`, `truncated`, `error`, `created_at`,
`started_at`, `completed_at`, `expires_at`, `download_available`.

### `GET /api/v1/data-exports/{id}` · `GET /api/v1/data-exports/{id}/download`
One export / its ZIP archive (`application/zip`, `Content-Disposition: attachment`). Visible to owners of the export's
organization (current organization) and to the subject of a personal export; anything else is `404`. Audit
`data_export.download` for organization exports.

### `GET /api/v1/data-exports/download?token=` (public)
The archive through the e-mailed link until `expires_at` (`404` for unknown, expired or deleted archives). Responses
carry `Cache-Control: no-store` and `Referrer-Policy: no-referrer`.

### `POST /api/v1/orgs/current/deletion` `{"confirm_name", "password"?, "code"?}` (owner)
Schedules the current organization's deletion (`202 {"deletion": OrgDeletion}`): `confirm_name` must equal the
organization name (`400`), `409 already_exists` when already scheduled. Members lose access immediately, license and
SCIM keys are revoked; hard deletion after `OPENLOG_ORG_DELETION_GRACE`. Audit `org.deletion_schedule`; owners are
e-mailed.

`OrgDeletion`: `id`, `organization_id` (null once deleted), `organization_name`, `tenant_id`, `status` (`scheduled`,
`cancelled`, `deleting`, `completed`), `initiator` (`owner`/`operator`), `requested_at`, `purge_after`, `cancelled_at`,
`started_at`, `completed_at`, `cancellable`, `certificate_id`; operator views add `reason`, `requested_by_email`,
`last_error`.

### `POST /api/v1/org-deletions/{id}/cancel` (owner)
Cancels a `scheduled` deletion of an organization the caller owns (`200 {"deletion"}`); `404` for other ids, `403` when
an operator scheduled it, `409` once it is `deleting`. Keys revoked by the scheduling work again. Audit
`org.deletion_cancel`.

### `POST /api/v1/admin/orgs/{org}/deletion` `{"reason", "immediate"?: false}` (superadmin)
`{org}` is an organization id or tenant id. Schedules a deletion with a reason (1–1000 characters); `immediate` sets
`purge_after` to now. Owners are informed and cannot cancel. Installation-level audit `admin.org_deletion_schedule`.

### `GET /api/v1/admin/org-deletions?limit=` · `POST /api/v1/admin/org-deletions/{id}/cancel` (superadmin)
All deletions, newest first (default 100, max 500) / cancel a scheduled one (audit `admin.org_deletion_cancel`).

### `GET /api/v1/admin/deletion-certificates?subject_hash=&limit=` (superadmin)
`{"certificates": [{"id", "subject_type", "subject_hash", "initiator", "requested_at", "grace_ended_at", "started_at",
"completed_at", "postgres_rows", "clickhouse_rows", "verified"}]}`; `subject_hash` = hex sha256 of a tenant id or user id.

## Status page

Public status page (D-108, [saas.md](../operations/saas.md) §13); only with `OPENLOG_STATUS_PAGE_ENABLED` (else `404`).

### `GET /api/v1/status` (public)
`Cache-Control: public, max-age=30`, `Access-Control-Allow-Origin: *`. `503 unavailable` when PostgreSQL cannot be read.

```json
{"status": "operational", "checked_at": "…",
 "components": [{"id": "ingest", "status": "operational", "uptime_90d": 99.98,
                 "days": [{"date": "2026-06-17", "status": "no_data", "uptime": null}, …]}],
 "incidents": [StatusIncident], "maintenance": [StatusIncident], "history": [StatusIncident]}
```

Statuses: `operational`, `degraded`, `partial_outage`, `major_outage`, `maintenance`, `unknown` (no self-check within
5 minutes). Components `ingest`, `query_api`, `alerting`, `processing`; `days` has 90 entries (oldest first, status
`operational`/`degraded`/`outage`/`no_data`). `incidents`: open incidents; `maintenance`: scheduled or running windows;
`history`: resolved/completed within 14 days.

`StatusIncident`: `id`, `kind` (`incident`/`maintenance`), `title`, `status` (incident: `investigating`, `identified`,
`monitoring`, `resolved`; maintenance: `scheduled`, `in_progress`, `completed`), `impact` (`none`, `minor`, `major`,
`critical`), `components`, `starts_at`, `ends_at`, `created_at`, `updated_at`, `updates` (newest first: `id`, `status`,
`message`, `created_at`).

### `GET /api/v1/admin/status/incidents?limit=` · `POST /api/v1/admin/status/incidents` (superadmin)
List (`{"incidents", "components"}`) / create `{"kind", "title", "status", "impact"?, "components"?, "starts_at"?,
"ends_at"?, "message"?}` (`201 {"incident"}`; `400` for an invalid kind/status combination, unknown component, empty
title or `ends_at` before `starts_at`). Audit `status.incident_create` (installation level).

### `PATCH /api/v1/admin/status/incidents/{id}` · `POST …/{id}/updates` `{"status", "message"}` · `DELETE …/{id}` (superadmin)
Edit title, status, impact, components, `starts_at`, `ends_at` (`""` clears; `kind` is immutable) / append a timeline
entry and move to its status (`resolved`/`completed` set `ends_at`) / delete (`204`). Audit `status.incident_update`,
`status.incident_delete`.

## Edge cases (machine-readable spec: [openapi.yaml](openapi.yaml))

- Inventory without a complete snapshot: `snapshot_id: ""`, `snapshot_time: null`, empty `items`.
- Unknown host (no host record in the caller's organization, including another organization's host): `404 not_found` on `GET /hosts/{host_id}`, `/inventory`, `/services` and `/metrics`. An unknown **metric** on a known host is `200` with empty `series` and `metric.type`/`unit` = `""`.
- `/metrics/names?host_id=` and `/logs?host_id=` are filters, not host lookups: an unknown host gives empty lists (`200`).
- `attr.*` log filters outside the allowlist → `400` (see Logs).
- Inventory search omits `host_name` when the host is not in the hosts table.
- Malformed `trace_id` (not 32 hex chars) → `400 invalid_argument`.
- Unknown `/api/*` routes → `404` before authentication.
- `severity_min` accepts OTel severity names (`TRACE`…`FATAL`, plus `WARNING` as alias of `WARN`) or a number.
- `/metrics/names` has no `limit`; capped at `OPENLOG_API_MAX_ROWS`.
- For ranges longer than 6h, `step` is rounded up to whole minutes (rollup resolution).
- Non-`/api` paths serve the embedded UI when `OPENLOG_API_UI_ENABLED=true`.
- Every management response carries `Cache-Control: no-store`.
