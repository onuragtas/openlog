// Mock of blocking an address at the firewall (docs/contracts/blocking.md, D-178). Like the server it asks for the password, refuses what is never
// blocked and hands out the address of a list once.
import { http, HttpResponse } from "msw";
import type { SecurityBlock, SecurityBlockInput, SecurityFirewall, SecurityFirewallInput } from "@/api/blocking";
import { MOCK_PASSWORD } from "./account";
import { formatTs } from "./fixtures";
import { admin, fail, json } from "./security";

const API = "*/api/v1/security";
const HOUR = 3_600_000;
const at = (ms: number) => formatTs(Date.now() + ms);

const wall = (over: Partial<SecurityFirewall>): SecurityFirewall => ({
  id: "f1000000-0000-4000-8000-000000000001", kind: "pfsense", name: "Edge", enabled: true, url: "https://fw.example.com", alias: "openlog_block", ca_certificate: "", account_id: "", list: "", fetch_minutes: 0,
  key_set: true, key_set_at: at(-48 * HOUR), key_set_by_email: "admin@openlog.local", key_unreadable: false, token_set: false, token_set_at: null, last_fetch_at: null, last_fetch_address: "",
  last_ok_at: at(-60_000), last_error: "", failing_since: null, active: 1, removing: 0, ...over,
});

const seed = () => ({
  firewalls: [
    wall({}),
    wall({ id: "f1000000-0000-4000-8000-000000000002", kind: "feed", name: "Branch office", url: "", alias: "", fetch_minutes: 60, key_set: false, key_set_at: null, key_set_by_email: "", token_set: true, token_set_at: at(-48 * HOUR), last_fetch_at: at(-20 * 60_000), last_fetch_address: "192.0.2.1", active: 0 }),
  ],
  blocks: [
    {
      id: "b1000000-0000-4000-8000-000000000001", address: "203.0.113.77", reason: "Tries passwords", finding_id: "", finding_title: "", created_by_email: "admin@openlog.local", created_at: at(-2 * HOUR), expires_at: at(22 * HOUR),
      ended_at: null, end_reason: "", ended_by_email: "", firewalls: [{ firewall_id: "f1000000-0000-4000-8000-000000000001", name: "Edge", kind: "pfsense", state: "applied", changed_at: at(-2 * HOUR), error: "" }],
    },
    {
      id: "b1000000-0000-4000-8000-000000000002", address: "203.0.113.78", reason: "Scans the shop", finding_id: "", finding_title: "", created_by_email: "admin@openlog.local", created_at: at(-50 * HOUR), expires_at: at(-26 * HOUR),
      ended_at: at(-26 * HOUR), end_reason: "expired", ended_by_email: "", firewalls: [{ firewall_id: "f1000000-0000-4000-8000-000000000001", name: "Edge", kind: "pfsense", state: "removed", changed_at: at(-26 * HOUR), error: "" }],
    },
  ] as SecurityBlock[],
  protected: ["198.51.100.0/24"] as string[],
  n: 10,
});
let db = seed();

export function resetMockBlocking(): void {
  db = seed();
}
export const mockBlocking = () => db;

const REFUSED: Record<string, [string, string, string]> = {
  "10.0.0.1": ["private", "", "this is a private address; a block at the firewall is for addresses on the internet"],
  "203.0.113.5": ["own_host", "web-1", "this address belongs to one of your hosts (web-1)"],
};
const feedUrl = () => `https://apm.resoft.org/api/v1/public/blocklists/olb_${String(db.n++).padStart(8, "0")}`;
const find = (id: unknown) => db.firewalls.find((f) => f.id === id);
const fill = (f: SecurityFirewall, b: Partial<SecurityFirewallInput>) =>
  Object.assign(f, { name: b.name ?? f.name, enabled: b.enabled ?? true, url: b.url ?? "", alias: b.alias ?? "", ca_certificate: b.ca_certificate ?? "", account_id: b.account_id ?? "", list: b.list ?? "", fetch_minutes: b.fetch_minutes ?? 0 });

export const blockingHandlers = [
  http.get(`${API}/blocks`, admin(({ request }) => {
    const past = new URL(request.url).searchParams.get("state") === "ended";
    const blocks = db.blocks.filter((b) => (b.ended_at !== null) === past);
    return HttpResponse.json({ blocks, total: blocks.length, has_more: false });
  })),
  http.post(`${API}/blocks/check`, admin(async ({ request }) => {
    const { address = "" } = await json<{ address: string }>(request);
    const no = REFUSED[address];
    return HttpResponse.json({ address, allowed: !no, code: no?.[0] ?? "", detail: no?.[1] ?? "", message: no?.[2] ?? "" });
  })),
  http.post(`${API}/blocks`, admin(async ({ request }) => {
    const b = (await json<SecurityBlockInput>(request)) as SecurityBlockInput;
    if (b.password !== MOCK_PASSWORD) return fail("permission_denied", "current password is incorrect");
    const old = db.blocks.find((x) => x.address === b.address && !x.ended_at);
    if (old && !b.renew) return fail("failed_precondition", "this address is already blocked; renew the block instead");
    if (old) Object.assign(old, { ended_at: at(0), end_reason: "renewed" });
    const block: SecurityBlock = {
      id: `b1000000-0000-4000-8000-${String(db.n++).padStart(12, "0")}`, address: b.address, reason: b.reason, finding_id: b.finding_id ?? "", finding_title: b.finding_id ? "A finding" : "", created_by_email: "admin@openlog.local",
      created_at: at(0), expires_at: at((b.duration_hours ?? 24) * HOUR), ended_at: null, end_reason: "", ended_by_email: "",
      firewalls: db.firewalls.filter((f) => b.firewall_ids.includes(f.id)).map((f) => ({ firewall_id: f.id, name: f.name, kind: f.kind, state: "pending", changed_at: at(0), error: "" })),
    };
    db.blocks.unshift(block);
    return HttpResponse.json(block, { status: 201 });
  })),
  http.post(`${API}/blocks/:id/unblock`, admin(({ params }) => {
    const b = db.blocks.find((x) => x.id === params.id);
    if (!b) return fail("not_found", "not found");
    Object.assign(b, { ended_at: at(0), end_reason: "unblocked", ended_by_email: "admin@openlog.local" });
    return HttpResponse.json(b);
  })),
  http.get(`${API}/firewalls`, admin(() =>
    HttpResponse.json({ firewalls: db.firewalls, protected: db.protected, secrets_configured: true, max_firewalls: 5, max_active_blocks: 200, max_duration_hours: 168, default_duration_hours: 24, has_password: true }),
  )),
  http.post(`${API}/firewalls`, admin(async ({ request }) => {
    const b = await json<SecurityFirewallInput>(request);
    const feed = b.kind === "feed";
    const f = fill(wall({ id: `f1000000-0000-4000-8000-${String(db.n++).padStart(12, "0")}`, kind: b.kind, key_set: !feed, token_set: feed, last_ok_at: null, active: 0 }), b);
    db.firewalls.push(f);
    return HttpResponse.json(feed ? { ...f, feed_url: feedUrl() } : f, { status: 201 });
  })),
  http.put(`${API}/firewalls/protected`, admin(async ({ request }) => {
    db.protected = (await json<{ protected: string[] }>(request)).protected ?? [];
    return HttpResponse.json({ protected: db.protected });
  })),
  http.put(`${API}/firewalls/:id`, admin(async ({ params, request }) => {
    const f = find(params.id);
    return f ? HttpResponse.json(fill(f, await json<SecurityFirewallInput>(request))) : fail("not_found", "not found");
  })),
  http.delete(`${API}/firewalls/:id`, admin(({ params, request }) => {
    const f = find(params.id);
    if (!f) return fail("not_found", "not found");
    const left = f.active > 0 ? ["203.0.113.77"] : [];
    if (left.length > 0 && new URL(request.url).searchParams.get("force") !== "true") return fail("failed_precondition", "addresses are still blocked there. Switch the firewall off and wait until they are gone");
    db.firewalls = db.firewalls.filter((x) => x !== f);
    return HttpResponse.json({ left_behind: left });
  })),
  http.post(`${API}/firewalls/:id/check`, admin(() => HttpResponse.json({ ok: true, error: "" }))),
  http.post(`${API}/firewalls/:id/token`, admin(({ params }) => {
    const f = find(params.id);
    return f ? HttpResponse.json({ ...f, feed_url: feedUrl() }, { status: 201 }) : fail("not_found", "not found");
  })),
  http.delete(`${API}/firewalls/:id/token`, admin(({ params }) => {
    const f = find(params.id);
    return f ? HttpResponse.json(Object.assign(f, { token_set: false, token_set_at: null })) : fail("not_found", "not found");
  })),
];
