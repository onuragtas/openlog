// MSW handlers for the host identity API (docs/contracts/api.md "Host identity") with three hosts: one verified, one with
// a replacement key waiting, one whose unsigned data was counted.
import { http, HttpResponse } from "msw";
import type { HostIdentityHost, HostIdentityMode } from "@/api/host-identity";
import { authenticate } from "./account";

const API = "*/api/v1/host-identity";
const fp = (c: string) => c.repeat(64).slice(0, 64);
const ago = (min: number) => new Date(Date.now() - min * 60_000).toISOString();

const host = (over: Partial<HostIdentityHost> & Pick<HostIdentityHost, "host_id" | "host_name" | "fingerprint">): HostIdentityHost => ({
  status: "active", enrolled_at: ago(60 * 24 * 20), enrolled_from: "192.0.2.10", last_verified_at: ago(1), approved_at: null, approved_by_email: null,
  revoked_at: null, passwords_allowed: true, other_keys: [], failures: [], ...over,
});

function seed(): { mode: HostIdentityMode; hosts: HostIdentityHost[] } {
  return {
    mode: "observe",
    hosts: [
      host({ host_id: "9f3c2a71d4b84e0f8a6b1c2d3e4f5a6b", host_name: "web-1", fingerprint: fp("a1") }), // mocks/fixtures.ts
      host({
        host_id: "h-reinstalled", host_name: "db-1", fingerprint: fp("b2"), last_verified_at: ago(300),
        other_keys: [{ fingerprint: fp("c3"), status: "pending", requests: 42, first_seen_at: ago(240), last_seen_at: ago(2), last_address: "192.0.2.11" }],
        failures: [{ reason: "key_mismatch", requests: 42, first_at: ago(240), last_at: ago(2), last_address: "192.0.2.11" }],
      }),
      host({
        host_id: "h-unsigned", host_name: "queue-1", fingerprint: fp("d4"), passwords_allowed: false,
        failures: [{ reason: "unsigned", requests: 7, first_at: ago(90), last_at: ago(5), last_address: "192.0.2.12" }],
      }),
    ],
  };
}

let db = seed();
export function resetMockHostIdentity(): void {
  db = seed();
}

const fail = (status: number, code: string, message: string) => HttpResponse.json({ error: { code, message } }, { status });
const isPending = (h: HostIdentityHost) => h.other_keys.some((k) => k.status === "pending");

function overview() {
  return {
    mode: db.mode,
    counts: {
      active: db.hosts.filter((h) => h.status === "active").length,
      revoked: db.hosts.filter((h) => h.status === "revoked").length,
      unapproved: db.hosts.filter((h) => h.status === "active" && !h.passwords_allowed).length,
      pending: db.hosts.filter(isPending).length,
      failing: db.hosts.filter((h) => h.failures.length > 0).length,
      unenrolled: 1,
    },
  };
}

function admin(request: Request): Response | null {
  const ctx = authenticate(request);
  if (ctx instanceof Response) return ctx;
  if (ctx.kind !== "session" || !["admin", "owner"].includes(ctx.role)) return fail(403, "permission_denied", "your role does not allow this operation");
  return null;
}

export const hostIdentityHandlers = [
  http.get(API, () => HttpResponse.json(overview())),
  http.put(API, async ({ request }) => {
    const denied = admin(request);
    if (denied) return denied;
    db.mode = ((await request.json()) as { mode: HostIdentityMode }).mode;
    return HttpResponse.json(overview());
  }),
  http.get(`${API}/hosts`, ({ request }) => {
    const p = new URL(request.url).searchParams;
    const state = p.get("state");
    const q = (p.get("q") ?? "").toLowerCase();
    const hosts = db.hosts.filter(
      (h) =>
        (state !== "pending" || isPending(h)) && (state !== "unapproved" || (h.status === "active" && !h.passwords_allowed)) && (state !== "failing" || h.failures.length > 0) && (state !== "revoked" || h.status === "revoked") &&
        (h.host_name.toLowerCase().includes(q) || h.host_id.includes(q)),
    );
    return HttpResponse.json({ hosts, next_cursor: null });
  }),
  http.get(`${API}/hosts/:hostId`, ({ params }) => HttpResponse.json({ mode: db.mode, host: db.hosts.find((h) => h.host_id === params.hostId) ?? null })),
  http.delete(`${API}/hosts/:hostId`, ({ request, params }) => {
    const denied = admin(request);
    if (denied) return denied;
    db.hosts = db.hosts.filter((h) => h.host_id !== params.hostId);
    return new HttpResponse(null, { status: 204 });
  }),
  http.post(`${API}/hosts/:hostId/:decision`, async ({ request, params }) => {
    const denied = admin(request);
    if (denied) return denied;
    const { fingerprint } = (await request.json()) as { fingerprint: string };
    const h = db.hosts.find((x) => x.host_id === params.hostId);
    if (!h) return fail(404, "not_found", "no such host or key");
    if (params.decision === "revoke") {
      if (h.fingerprint !== fingerprint) return fail(409, "failed_precondition", "the host's key changed; reload and try again");
      h.status = "revoked";
      h.revoked_at = ago(0);
      return HttpResponse.json(h);
    }
    if (params.decision === "approve" && h.fingerprint === fingerprint && h.status === "active") {
      Object.assign(h, { passwords_allowed: true, approved_at: ago(0), approved_by_email: "owner@example.com" });
      return HttpResponse.json(h);
    }
    const key = h.other_keys.find((k) => k.fingerprint === fingerprint);
    if (!key) return fail(404, "not_found", "no such host or key");
    if (params.decision === "reject") {
      key.status = "rejected";
      return HttpResponse.json(h);
    }
    h.other_keys = h.other_keys.filter((k) => k !== key);
    h.other_keys.push({ ...key, fingerprint: h.fingerprint, status: "replaced", requests: 0 });
    Object.assign(h, { fingerprint, status: "active", enrolled_at: ago(0), approved_at: ago(0), approved_by_email: "owner@example.com", last_verified_at: null, revoked_at: null, passwords_allowed: true });
    h.failures = h.failures.filter((f) => !["key_mismatch", "revoked"].includes(f.reason));
    return HttpResponse.json(h);
  }),
];
