// MSW handlers for authentication and the management API (docs/contracts/api.md)
// with in-memory data. The session cookie is emulated by `mockAuth`: in the
// browser (dev:mock, Playwright) the state lives in sessionStorage, so reloads
// keep the session and tests can end it; in Vitest it lives in memory and
// `resetMockAccounts()` runs after every test.
import { http, HttpResponse, type HttpResponseResolver } from "msw";
import type { ApiKey, ApiKeyRole, AuditEvent, AuthConfig, Invitation, LicenseKey, Member, Session } from "@/api/account";
import { customKeyProblem } from "@/api/licenseKeyValue";
import type { Role } from "@/api/roles";
import { formatTs } from "./fixtures";

export const MOCK_EMAIL = "admin@openlog.local";
export const MOCK_PASSWORD = "openlog-dev-password";
/** The code the mock accepts as the second factor, and its secret. */
export const MOCK_CODE = "123456";
const MOCK_SECRET = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP";
export const MOCK_API_KEY = "ola_mock-read-only-api-key";
export const MOCK_INVITE_TOKEN = "oli_mock-invitation";
export const MOCK_VERIFY_TOKEN = "olv_mock-verification";
export const MOCK_DEFAULT_ORG_ID = "0f7b3c1e-5a2d-4c1b-9e8f-00000000000a";
export const MOCK_STAGING_ORG_ID = "0f7b3c1e-5a2d-4c1b-9e8f-00000000000b";
const SESSION_KEY = "openlog.mock.session";

const RANK: Record<Role, number> = { viewer: 1, member: 2, admin: 3, owner: 4 };
/** Roles an API key may carry; "owner" is not one of them (D-133). */
const KEY_ROLES: readonly string[] = ["viewer", "member", "admin", "findings_writer", "scanner", "security_reader", "build_writer"];

type Code = "invalid_argument" | "unauthenticated" | "permission_denied" | "not_found" | "already_exists" | "failed_precondition";
const STATUS: Record<Code, number> = {
  invalid_argument: 400,
  unauthenticated: 401,
  permission_denied: 403,
  not_found: 404,
  already_exists: 409,
  failed_precondition: 409,
};
const fail = (code: Code, message: string) => HttpResponse.json({ error: { code, message } }, { status: STATUS[code] });
const noContent = () => new HttpResponse(null, { status: 204 });

/** Invitation of the "Default" organization to an address in its SSO-claimed domain (openlog.local, mocks/sso.ts). */
export const MOCK_SSO_INVITE_TOKEN = "oli_mock-sso-invitation";
/** Invitation of the "Staging" organization to an address in the domain claimed by "Default". */
export const MOCK_SSO_EXTERNAL_INVITE_TOKEN = "oli_mock-sso-external-invitation";

/** Claimed-domain redirection (D-089): the enabled SSO connection an e-mail domain routes to, registered by mocks/sso.ts. */
export interface MockClaimedDomain {
  organizationName: string;
  connectionName: string;
  protocol: "oidc" | "saml";
  allowExternalInvitations: boolean;
}
let claimedDomain: (email: string) => MockClaimedDomain | null = () => null;
export function setMockClaimedDomainPolicy(fn: (email: string) => MockClaimedDomain | null): void {
  claimedDomain = fn;
}
const claimedError = (email: string, c: MockClaimedDomain) =>
  fail("failed_precondition", `the e-mail domain ${email.split("@")[1] ?? ""} uses single sign-on of the organization "${c.organizationName}"; continue with single sign-on`);

const MOCK_INVITES: Record<string, { organization_name: string; email: string; same: boolean }> = {
  [MOCK_INVITE_TOKEN]: { organization_name: "Default", email: "new@example.com", same: true },
  [MOCK_SSO_INVITE_TOKEN]: { organization_name: "Default", email: "new.hire@openlog.local", same: true },
  [MOCK_SSO_EXTERNAL_INVITE_TOKEN]: { organization_name: "Staging", email: "contractor@openlog.local", same: false },
};

/** The `sso` object of an invitation lookup (internal/sso InvitationRedirect). */
function invitationSso(inv: { email: string; same: boolean }) {
  const c = claimedDomain(inv.email);
  if (!c || (!inv.same && c.allowExternalInvitations)) return null;
  return { claim: c, json: { required: true, organization_name: c.organizationName, connection_name: c.connectionName, protocol: c.protocol, same_organization: inv.same } };
}

interface SessionState {
  signedIn: boolean;
  csrf: string;
}
const SIGNED_OUT: SessionState = { signedIn: false, csrf: "" };
let memory: SessionState = SIGNED_OUT;
let storage: Storage | null = null;

export const mockAuth = {
  /** Keeps the emulated session in `s` (the browser's sessionStorage). */
  persistIn(s: Storage): void {
    storage = s;
  },
  get(): SessionState {
    if (storage) {
      try {
        const raw = storage.getItem(SESSION_KEY);
        return raw ? (JSON.parse(raw) as SessionState) : SIGNED_OUT;
      } catch {
        return SIGNED_OUT;
      }
    }
    return memory;
  },
  set(s: SessionState): void {
    memory = s;
    if (storage) {
      try {
        storage.setItem(SESSION_KEY, JSON.stringify(s));
      } catch {
        // ignore
      }
    }
  },
  signIn(): SessionState {
    const s = { signedIn: true, csrf: `mock-csrf-${Math.random().toString(36).slice(2)}` };
    mockAuth.set(s);
    return s;
  },
  signOut(): void {
    mockAuth.set(SIGNED_OUT);
  },
};

interface MockOrg {
  id: string;
  tenant_id: string;
  name: string;
  role: Role;
  created_at: string;
  language: "" | "en" | "tr";
}

function seed() {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const day = 86_400_000;
  const user = { id: "7c1e2d9a-3b4f-4e5a-8b6c-000000000001", email: MOCK_EMAIL, name: "Ada Admin", email_verified: true, language: "auto" as "auto" | "en" | "tr" };
  const actions = ["license_key.create", "member.role_change", "invitation.create", "api_key.revoke", "user.login", "fleet.policy.update"];
  const audit: AuditEvent[] = Array.from({ length: 60 }, (_, i) => ({
    id: 60 - i,
    actor_email: i % 3 === 0 ? "grace@example.com" : user.email,
    actor_api_key: null,
    action: actions[i % actions.length]!,
    target_type: "object",
    target_id: `t-${60 - i}`,
    details: { n: 60 - i },
    ip: "203.0.113.20",
    created_at: ago((i + 1) * 3_600_000),
  }));
  return {
    user,
    orgs: [
      { id: MOCK_DEFAULT_ORG_ID, tenant_id: "default", name: "Default", role: "owner", created_at: ago(40 * day), language: "" },
      { id: MOCK_STAGING_ORG_ID, tenant_id: "staging", name: "Staging", role: "viewer", created_at: ago(12 * day), language: "" },
    ] as MockOrg[],
    members: [
      { user_id: user.id, email: user.email, name: user.name, role: "owner", joined_at: ago(40 * day), two_factor: false },
      { user_id: "7c1e2d9a-3b4f-4e5a-8b6c-000000000002", email: "grace@example.com", name: "Grace Hopper", role: "admin", joined_at: ago(30 * day), two_factor: true },
      { user_id: "7c1e2d9a-3b4f-4e5a-8b6c-000000000003", email: "linus@example.com", name: "Linus", role: "viewer", joined_at: ago(3 * day), two_factor: false },
    ] as Member[],
    invitations: [
      { id: "inv-1", email: "new@example.com", role: "member", invited_by_email: user.email, created_at: ago(day), expires_at: formatTs(now + 6 * day), expired: false, last_sent_at: null, send_count: 0 },
      { id: "inv-2", email: "late@example.com", role: "viewer", invited_by_email: user.email, created_at: ago(9 * day), expires_at: ago(2 * day), expired: true, last_sent_at: null, send_count: 0 },
    ] as Invitation[],
    audit,
    config: { mode: "postgres", signup_enabled: false, password_min_length: 8, email_enabled: false, email_verification_required: false, captcha: null, sso_enabled: true } as AuthConfig,
    licenseKeys: [
      { id: "lk-1", name: "production hosts", prefix: "olk_9f3c2a71", custom: false, created_by_email: user.email, created_at: ago(20 * day), last_used_at: ago(45_000), revoked_at: null },
      { id: "lk-2", name: "old staging", prefix: "olk_77aa01b3", custom: false, created_by_email: "grace@example.com", created_at: ago(35 * day), last_used_at: ago(9 * day), revoked_at: ago(8 * day) },
    ] as LicenseKey[],
    customKeyValues: new Set<string>(),
    apiKeys: [
      {
        id: "ak-1", name: "grafana", prefix: "ola_5d1e0c9a", role: "viewer", scope: "read", created_by_user_id: "7c1e2d9a-3b4f-4e5a-8b6c-000000000002",
        created_by_email: "grace@example.com", created_at: ago(15 * day), last_used_at: ago(3_600_000), expires_at: null, revoked_at: null,
      },
      {
        id: "ak-2", name: "terraform", prefix: "ola_b82f14d6", role: "admin", scope: "write", created_by_user_id: user.id,
        created_by_email: user.email, created_at: ago(6 * day), last_used_at: ago(2 * 3_600_000), expires_at: null, revoked_at: null,
      },
    ] as ApiKey[],
    sessions: [
      { id: "s-current", created_at: ago(2 * 3_600_000), last_seen_at: ago(10_000), expires_at: formatTs(now + 7 * day), ip: "127.0.0.1", user_agent: "Mozilla/5.0 (this browser)", current: true, kind: "browser", device_name: "" },
      { id: "s-2", created_at: ago(3 * day), last_seen_at: ago(5 * 3_600_000), expires_at: formatTs(now + 4 * day), ip: "203.0.113.20", user_agent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) Gecko/20100101 Firefox/130.0", current: false, kind: "browser", device_name: "" },
      // A phone, so the row the mobile console produces is visible in mock mode and not only in production.
      { id: "s-3", created_at: ago(9 * day), last_seen_at: ago(20 * 60_000), expires_at: formatTs(now + 81 * day), ip: "203.0.113.44", user_agent: "openlog-mobile/1.0 (iOS 18.2)", current: false, kind: "device", device_name: "Onur's iPhone" },
    ] as Session[],
    seq: 100,
    twoFactor: { enabled: false, pending: null as string | null, left: 0 },
    twoFactorRequired: false,
  };
}

let db = seed();

/** Restores the seed data and signs out (Vitest setup). */
export function resetMockAccounts(): void {
  db = seed();
  mockAuth.signOut();
}

/** Changes the emulated GET /auth/config (tests; reset by resetMockAccounts). */
export function setMockAuthConfig(patch: Partial<AuthConfig>): void {
  db.config = { ...db.config, ...patch };
}

/** Members of the organization (APM error inbox assignees, mocks/apm.ts). */
export function mockMembers(): Member[] {
  return db.members;
}

/** The signed-in mock user. */
export function mockUser(): { id: string; email: string; name: string } {
  return db.user;
}

/** Role of the signed-in mock user in the default organization (tests; reset by resetMockAccounts). */
export function setMockRole(role: Role): void {
  db.orgs[0]!.role = role;
}

/** Marks the signed-in mock user unverified (tests). */
export function setMockEmailVerified(verified: boolean): void {
  db.user = { ...db.user, email_verified: verified };
}

/** The mock user's second factor, and whether the default organization lets nobody in without one (tests). */
export function setMockTwoFactor(state: { enabled: boolean; required?: boolean }): void {
  db.twoFactor = { enabled: state.enabled, pending: null, left: state.enabled ? 10 : 0 };
  db.twoFactorRequired = state.required ?? false;
}
const recoveryCodes = () => Array.from({ length: 10 }, () => hex(16).replace(/(.{4})(?=.)/g, "$1-"));
const blocked = () => db.twoFactorRequired && !db.twoFactor.enabled;

const hex = (n: number) => Array.from({ length: n }, () => Math.floor(Math.random() * 16).toString(16)).join("");
const nextId = (prefix: string) => `${prefix}-${++db.seq}`;

interface Ctx {
  org: MockOrg;
  role: Role;
  kind: "session" | "api_key";
}

/** Emulates internal/auth Service.Authenticate: API key bearer or session + CSRF + organization header. */
export function authenticate(request: Request): Ctx | Response {
  const authz = request.headers.get("authorization") ?? "";
  if (authz.toLowerCase().startsWith("bearer ")) {
    if (authz.slice(7).trim() !== MOCK_API_KEY) return fail("unauthenticated", "invalid API key");
    return { org: db.orgs[0]!, role: "viewer", kind: "api_key" };
  }
  const state = mockAuth.get();
  if (!state.signedIn) return fail("unauthenticated", "missing credentials");
  const orgId = request.headers.get("x-openlog-org-id");
  const org = orgId ? db.orgs.find((o) => o.id === orgId) : db.orgs[0];
  if (!org) return fail("permission_denied", "you are not a member of this organization");
  if (!["GET", "HEAD", "OPTIONS"].includes(request.method) && request.headers.get("x-csrf-token") !== state.csrf) {
    return fail("permission_denied", "missing or invalid CSRF token");
  }
  return { org, role: org.role, kind: "session" };
}

type Info = Parameters<HttpResponseResolver>[0];
type Handler = (ctx: Ctx, info: Info) => Response | Promise<Response>;

/** Authenticated management handler; `min` requires a session with at least that role. */
function authed(min: Role | null, fn: Handler): HttpResponseResolver {
  return (info) => {
    const ctx = authenticate(info.request);
    if (ctx instanceof Response) return ctx;
    if (min) {
      if (ctx.kind !== "session") return fail("permission_denied", "this operation requires a signed-in user; API keys are read-only");
      if (RANK[ctx.role] < RANK[min]) return fail("permission_denied", `your role (${ctx.role}) does not allow this operation`);
    }
    return fn(ctx, info);
  };
}

function sessionOnly(fn: Handler): HttpResponseResolver {
  return authed(null, (ctx, info) => (ctx.kind === "session" ? fn(ctx, info) : fail("permission_denied", "this operation requires a signed-in user; API keys are read-only")));
}

async function body<T>(request: Request): Promise<Partial<T>> {
  try {
    return ((await request.json()) as Partial<T>) ?? {};
  } catch {
    return {};
  }
}

function me(ctx: Ctx) {
  const session = ctx.kind === "session";
  return {
    auth: ctx.kind,
    user: session ? db.user : null,
    // The bearer key of authenticate() is read-only (MOCK_API_KEY); sessions have no key.
    api_key: session ? null : { id: "ak-mock", name: "mock api key", role: "viewer" },
    organization: blocked() ? null : { id: ctx.org.id, tenant_id: ctx.org.tenant_id, name: ctx.org.name },
    role: blocked() ? null : ctx.role,
    organizations: session ? db.orgs.map((o) => ({ id: o.id, tenant_id: o.tenant_id, name: o.name, role: o.role, language: o.language, two_factor_setup_required: blocked() })) : [],
    two_factor: session ? { enabled: db.twoFactor.enabled, available: true, recovery_codes_left: db.twoFactor.left } : null,
    csrf_token: session ? mockAuth.get().csrf : null,
  };
}

const param = (info: Info, name: string) => String(info.params[name] ?? "");

const API = "*/api/v1";

export const accountHandlers = [
  http.get(`${API}/auth/config`, () => HttpResponse.json(db.config)),

  http.post(`${API}/auth/signup`, async ({ request }) => {
    if (!db.config.signup_enabled) return fail("permission_denied", "sign-up is disabled on this server");
    const b = await body<{ email: string; password: string; name: string; organization_name: string; captcha_token?: string }>(request);
    const email = (b.email ?? "").trim().toLowerCase();
    if (!/^[^@\s]+@[^@\s]+$/.test(email)) return fail("invalid_argument", "a valid email address is required");
    if ((b.password ?? "").length < 8) return fail("invalid_argument", "password must be at least 8 characters");
    if (!b.organization_name?.trim()) return fail("invalid_argument", "organization name is required");
    if (db.config.captcha && !b.captcha_token) return fail("invalid_argument", "complete the CAPTCHA");
    const claim = claimedDomain(email);
    if (claim) return claimedError(email, claim);
    if (email === MOCK_EMAIL) return fail("already_exists", "an account with this email already exists");
    db.user = { ...db.user, email, name: b.name ?? "", email_verified: !db.config.email_verification_required };
    mockAuth.signIn();
    return HttpResponse.json(me({ org: db.orgs[0]!, role: "owner", kind: "session" }), { status: 201 });
  }),

  http.post(`${API}/auth/verify-email`, async ({ request }) => {
    const { token } = await body<{ token: string }>(request);
    if (token !== MOCK_VERIFY_TOKEN) return fail("not_found", "the verification link is invalid, already used or expired");
    db.user = { ...db.user, email_verified: true };
    return noContent();
  }),

  http.post(`${API}/auth/verify-email/resend`, sessionOnly(() => {
    if (db.user.email_verified) return fail("failed_precondition", "your e-mail address is already confirmed");
    return noContent();
  })),

  http.post(`${API}/invitations/:id/resend`, authed("admin", (_ctx, info) => {
    const inv = db.invitations.find((i) => i.id === param(info, "id"));
    if (!inv) return fail("not_found", "invitation not found, already accepted or revoked");
    const now = Date.now();
    inv.expires_at = formatTs(now + 7 * 86_400_000);
    inv.expired = false;
    if (db.config.email_enabled) {
      inv.last_sent_at = formatTs(now);
      inv.send_count += 1;
    }
    return HttpResponse.json({ invitation: inv, token: `oli_${hex(48)}`, email_sent: db.config.email_enabled });
  })),

  http.get(`${API}/audit-log`, authed("admin", (_ctx, { request }) => {
    const url = new URL(request.url);
    const limit = Math.min(Number(url.searchParams.get("limit") ?? 100), 500);
    const actor = url.searchParams.get("actor")?.toLowerCase();
    const action = url.searchParams.get("action");
    const from = url.searchParams.get("from");
    const offset = Number(url.searchParams.get("cursor") ?? 0);
    const matching = db.audit.filter(
      (e) => (!actor || e.actor_email.toLowerCase().includes(actor)) && (!action || e.action.startsWith(action)) && (!from || Date.parse(e.created_at) >= Date.parse(from)),
    );
    const events = matching.slice(offset, offset + limit);
    const next = offset + limit < matching.length && events.length === limit ? String(offset + limit) : null;
    return HttpResponse.json({ events, next_cursor: next });
  })),

  http.post(`${API}/auth/login`, async ({ request }) => {
    const { email, password } = await body<{ email: string; password: string }>(request);
    if (!email || !password) return fail("invalid_argument", "email and password are required");
    if (email.trim().toLowerCase() !== MOCK_EMAIL || password !== MOCK_PASSWORD) return fail("unauthenticated", "invalid email or password");
    if (db.twoFactor.enabled) {
      db.twoFactor.pending = `olq_${hex(48)}`;
      return HttpResponse.json(
        { error: { code: "two_factor_required", message: "enter the code of your authenticator app", pending_token: db.twoFactor.pending, expires_at: formatTs(Date.now() + 300_000) } },
        { status: 401 },
      );
    }
    mockAuth.signIn();
    return HttpResponse.json(me({ org: db.orgs[0]!, role: db.orgs[0]!.role, kind: "session" }));
  }),

  http.post(`${API}/auth/login/code`, async ({ request }) => {
    const b = await body<{ pending_token: string; code: string }>(request);
    if (!db.twoFactor.pending || b.pending_token !== db.twoFactor.pending) return fail("unauthenticated", "this sign-in has expired; enter your password again");
    if (b.code !== MOCK_CODE) return HttpResponse.json({ error: { code: "two_factor_code_wrong", message: "wrong code" } }, { status: 401 });
    db.twoFactor.pending = null;
    mockAuth.signIn();
    return HttpResponse.json(me({ org: db.orgs[0]!, role: db.orgs[0]!.role, kind: "session" }));
  }),

  http.post(`${API}/auth/two-factor`, sessionOnly(async (_ctx, { request }) => {
    const b = await body<{ password: string }>(request);
    if (b.password !== MOCK_PASSWORD) return fail("permission_denied", "current password is incorrect");
    return HttpResponse.json({ secret: MOCK_SECRET, otpauth_uri: `otpauth://totp/openlog:${MOCK_EMAIL}?secret=${MOCK_SECRET}&issuer=openlog` });
  })),

  http.post(`${API}/auth/two-factor/confirm`, sessionOnly(async (_ctx, { request }) => {
    const b = await body<{ code: string }>(request);
    if (b.code !== MOCK_CODE) return fail("invalid_argument", "wrong code; check that the clock of the phone is right and try the next code");
    db.twoFactor = { enabled: true, pending: null, left: 10 };
    return HttpResponse.json({ recovery_codes: recoveryCodes() });
  })),

  http.post(`${API}/auth/two-factor/disable`, sessionOnly(async (_ctx, { request }) => {
    const b = await body<{ password: string; code: string }>(request);
    if (b.password !== MOCK_PASSWORD || b.code !== MOCK_CODE) return fail("permission_denied", "wrong code; wait for the next one and try again");
    db.twoFactor = { enabled: false, pending: null, left: 0 };
    return noContent();
  })),

  http.post(`${API}/auth/two-factor/recovery-codes`, sessionOnly(async (_ctx, { request }) => {
    const b = await body<{ password: string; code: string }>(request);
    if (b.password !== MOCK_PASSWORD || b.code !== MOCK_CODE) return fail("permission_denied", "wrong code; wait for the next one and try again");
    return HttpResponse.json({ recovery_codes: recoveryCodes() });
  })),

  http.delete(`${API}/members/:userId/two-factor`, authed("admin", (_ctx, info) => {
    const m = db.members.find((x) => x.user_id === param(info, "userId"));
    if (!m?.two_factor) return fail("failed_precondition", "this member has no two-factor sign-in");
    m.two_factor = false;
    return noContent();
  })),

  http.get(`${API}/auth/me`, authed(null, (ctx) => HttpResponse.json(me(ctx)))),

  http.get(`${API}/version`, authed(null, () =>
    HttpResponse.json(
      {
        version: "0.1.0-mock",
        commit: "mock",
        date: "",
        latest_available: null,
        update_check: "disabled",
        updater: {
          engine: "compose",
          mode: "notify",
          state: "up_to_date",
          message: "0.1.0-mock is the newest release on channel stable",
          message_code: "up_to_date_newest",
          message_params: { version: "0.1.0-mock", channel: "stable" },
          current_version: "0.1.0-mock",
          checked_at: "2026-09-13T10:00:00Z",
        },
      },
      { headers: { "X-Openlog-Version": "0.1.0-mock" } },
    ),
  )),

  http.post(`${API}/auth/logout`, sessionOnly(() => {
    mockAuth.signOut();
    return noContent();
  })),

  http.post(`${API}/auth/password`, sessionOnly(async (_ctx, { request }) => {
    const b = await body<{ current_password: string; new_password: string }>(request);
    if (b.current_password !== MOCK_PASSWORD) return fail("permission_denied", "current password is incorrect");
    if ((b.new_password ?? "").length < 8) return fail("invalid_argument", "password must be at least 8 characters");
    return noContent();
  })),

  http.get(`${API}/orgs/current`, authed(null, (ctx) => HttpResponse.json({ ...ctx.org, role: ctx.role, two_factor_required: db.twoFactorRequired }))),

  http.patch(`${API}/orgs/current`, authed("admin", async (ctx, { request }) => {
    const b = await body<{ name?: string; language?: string; two_factor_required?: boolean }>(request);
    if (b.name === undefined && b.language === undefined && b.two_factor_required === undefined) return fail("invalid_argument", "name, language or two_factor_required is required");
    if (b.two_factor_required !== undefined) {
      if (b.two_factor_required && !db.twoFactor.enabled) return fail("failed_precondition", "set up two-factor sign-in for yourself first");
      db.twoFactorRequired = b.two_factor_required;
    }
    if (b.name !== undefined) {
      const name = b.name.trim();
      if (!name) return fail("invalid_argument", "name is required");
      ctx.org.name = name;
    }
    if (b.language !== undefined) {
      if (!["", "en", "tr"].includes(b.language)) return fail("invalid_argument", 'language must be one of "", en, tr');
      ctx.org.language = b.language as MockOrg["language"];
    }
    return HttpResponse.json({ ...ctx.org, role: ctx.role, two_factor_required: db.twoFactorRequired });
  })),

  http.patch(`${API}/auth/me`, sessionOnly(async (ctx, { request }) => {
    const language = (await body<{ language?: string }>(request)).language;
    if (language !== "auto" && language !== "en" && language !== "tr") return fail("invalid_argument", 'language must be one of "auto", en, tr');
    db.user.language = language;
    return HttpResponse.json(me(ctx));
  })),

  http.get(`${API}/members`, sessionOnly(() => HttpResponse.json({ members: db.members }))),

  http.patch(`${API}/members/:userId`, authed("admin", async (ctx, info) => {
    const role = (await body<{ role: Role }>(info.request)).role;
    const target = db.members.find((m) => m.user_id === param(info, "userId"));
    if (!target) return fail("not_found", "member not found");
    if (!role || !(role in RANK)) return fail("invalid_argument", "role must be one of owner, admin, member, viewer");
    if ((target.role === "owner" || role === "owner") && ctx.role !== "owner") return fail("permission_denied", "only owners can grant or remove the owner role");
    if (target.role === "owner" && role !== "owner" && db.members.filter((m) => m.role === "owner").length <= 1) {
      return fail("failed_precondition", "an organization must keep at least one owner");
    }
    target.role = role;
    const revoked = db.apiKeys.filter((k) => k.created_by_user_id === target.user_id && !k.revoked_at && k.role !== "viewer" && RANK[role] < (k.role === "member" ? RANK.member : RANK.admin));
    for (const k of revoked) k.revoked_at = formatTs(Date.now());
    return HttpResponse.json({ revoked_api_keys: revoked });
  })),

  http.delete(`${API}/members/:userId`, sessionOnly((ctx, info) => {
    const id = param(info, "userId");
    const target = db.members.find((m) => m.user_id === id);
    if (!target) return fail("not_found", "member not found");
    if (id !== db.user.id) {
      if (RANK[ctx.role] < RANK.admin) return fail("permission_denied", `your role (${ctx.role}) does not allow this operation`);
      if (target.role === "owner" && ctx.role !== "owner") return fail("permission_denied", "only owners can remove an owner");
    }
    if (target.role === "owner" && db.members.filter((m) => m.role === "owner").length <= 1) {
      return fail("failed_precondition", "an organization must keep at least one owner");
    }
    db.members = db.members.filter((m) => m.user_id !== id);
    return noContent();
  })),

  http.get(`${API}/invitations`, authed("admin", () => HttpResponse.json({ invitations: db.invitations }))),

  http.post(`${API}/invitations`, authed("admin", async (ctx, { request }) => {
    const b = await body<{ email: string; role: Role }>(request);
    const email = (b.email ?? "").trim().toLowerCase();
    if (!/^[^@\s]+@[^@\s]+$/.test(email)) return fail("invalid_argument", "a valid email address is required");
    if (!b.role || !(b.role in RANK)) return fail("invalid_argument", "role must be one of owner, admin, member, viewer");
    if (b.role === "owner" && ctx.role !== "owner") return fail("permission_denied", "only owners can invite owners");
    if (db.members.some((m) => m.email === email)) return fail("already_exists", "this user is already a member");
    if (db.invitations.some((i) => i.email === email)) return fail("already_exists", "a pending invitation for this email already exists");
    const now = Date.now();
    const sent = db.config.email_enabled;
    const invitation: Invitation = {
      id: nextId("inv"), email, role: b.role, invited_by_email: db.user.email, created_at: formatTs(now), expires_at: formatTs(now + 7 * 86_400_000),
      expired: false, last_sent_at: sent ? formatTs(now) : null, send_count: sent ? 1 : 0,
    };
    db.invitations.unshift(invitation);
    return HttpResponse.json({ invitation, token: `oli_${hex(48)}`, email_sent: sent }, { status: 201 });
  })),

  http.delete(`${API}/invitations/:id`, authed("admin", (_ctx, info) => {
    const before = db.invitations.length;
    db.invitations = db.invitations.filter((i) => i.id !== param(info, "id"));
    return db.invitations.length === before ? fail("not_found", "not found") : noContent();
  })),

  http.post(`${API}/invitations/lookup`, async ({ request }) => {
    const { token } = await body<{ token: string }>(request);
    const inv = MOCK_INVITES[token ?? ""];
    if (!inv) return fail("not_found", "invitation is invalid or has expired");
    return HttpResponse.json({
      organization_name: inv.organization_name, email: inv.email, role: "member", expires_at: formatTs(Date.now() + 86_400_000), user_exists: false,
      sso: invitationSso(inv)?.json ?? null,
    });
  }),

  http.post(`${API}/invitations/accept`, async ({ request }) => {
    const b = await body<{ token: string; password: string; name: string }>(request);
    const inv = MOCK_INVITES[b.token ?? ""];
    if (!inv) return fail("not_found", "invitation is invalid or has expired");
    const sso = invitationSso(inv);
    if (sso) return claimedError(inv.email, sso.claim);
    if ((b.password ?? "").length < 8) return fail("invalid_argument", "password must be at least 8 characters");
    mockAuth.signIn();
    return HttpResponse.json(me({ org: db.orgs[0]!, role: db.orgs[0]!.role, kind: "session" }));
  }),

  http.get(`${API}/license-keys`, authed("member", () => HttpResponse.json({ license_keys: db.licenseKeys }))),

  http.post(`${API}/license-keys`, authed("admin", async (_ctx, { request }) => {
    const b = await body<{ name: string; key?: string | null }>(request);
    const name = b.name?.trim();
    if (!name) return fail("invalid_argument", "name is required");
    if (typeof b.key === "string") {
      // Imported value: same rules as the API (docs/contracts/api.md); only a "hash" is kept.
      const value = b.key.trim();
      const problem = customKeyProblem(value);
      if (problem) return fail("invalid_argument", problem === "length" ? "key must be 16–256 characters" : "key may contain only printable ASCII characters without spaces, quotes or backslashes");
      if (db.customKeyValues.has(value)) return fail("already_exists", "this key value is already in use; choose another value");
      db.customKeyValues.add(value);
      const license_key: LicenseKey = { id: nextId("lk"), name, prefix: value.slice(0, Math.min(8, Math.floor(value.length / 2))), custom: true, created_by_email: db.user.email, created_at: formatTs(Date.now()), last_used_at: null, revoked_at: null };
      db.licenseKeys.unshift(license_key);
      return HttpResponse.json({ license_key, key: null }, { status: 201 });
    }
    const key = `olk_${hex(48)}`;
    const license_key: LicenseKey = { id: nextId("lk"), name, prefix: key.slice(0, 12), custom: false, created_by_email: db.user.email, created_at: formatTs(Date.now()), last_used_at: null, revoked_at: null };
    db.licenseKeys.unshift(license_key);
    return HttpResponse.json({ license_key, key }, { status: 201 });
  })),

  http.delete(`${API}/license-keys/:id`, authed("admin", (_ctx, info) => {
    const k = db.licenseKeys.find((x) => x.id === param(info, "id"));
    if (!k) return fail("not_found", "not found");
    k.revoked_at ??= formatTs(Date.now());
    return noContent();
  })),

  http.get(`${API}/api-keys`, authed("member", () => HttpResponse.json({ api_keys: db.apiKeys }))),

  http.post(`${API}/api-keys`, authed("member", async (ctx, { request }) => {
    const b = await body<{ name: string; role?: string; expires_at: string | null }>(request);
    const name = b.name?.trim();
    if (!name) return fail("invalid_argument", "name is required");
    // An absent role means viewer, so older clients keep creating read-only keys; a writing one needs an admin or owner.
    const role = b.role ?? "viewer";
    if (!KEY_ROLES.includes(role)) return fail("invalid_argument", "role must be one of viewer, member, admin, findings_writer, scanner, security_reader, build_writer");
    if (role !== "viewer" && RANK[ctx.role] < RANK.admin) return fail("permission_denied", `your role (${ctx.role}) does not allow creating a key that can write`);
    const key = `ola_${hex(48)}`;
    const api_key: ApiKey = {
      id: nextId("ak"), name, prefix: key.slice(0, 12), role: role as ApiKeyRole, scope: role === "viewer" || role === "security_reader" ? "read" : "write",
      created_by_user_id: db.user.id, created_by_email: db.user.email,
      created_at: formatTs(Date.now()), last_used_at: null, expires_at: b.expires_at ? formatTs(Date.parse(b.expires_at)) : null, revoked_at: null,
    };
    db.apiKeys.unshift(api_key);
    return HttpResponse.json({ api_key, key }, { status: 201 });
  })),

  http.delete(`${API}/api-keys/:id`, authed("member", (ctx, info) => {
    const k = db.apiKeys.find((x) => x.id === param(info, "id"));
    if (!k) return fail("not_found", "not found");
    if (k.created_by_user_id !== db.user.id && RANK[ctx.role] < RANK.admin) return fail("permission_denied", "only the key's creator or an admin can revoke it");
    k.revoked_at ??= formatTs(Date.now());
    return noContent();
  })),

  http.get(`${API}/sessions`, sessionOnly(() => HttpResponse.json({ sessions: db.sessions }))),

  http.delete(`${API}/sessions/:id`, sessionOnly((_ctx, info) => {
    const id = param(info, "id");
    if (!db.sessions.some((s) => s.id === id)) return fail("not_found", "session not found");
    db.sessions = db.sessions.filter((s) => s.id !== id);
    if (id === "s-current") mockAuth.signOut();
    return noContent();
  })),
];
