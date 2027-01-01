// MSW handlers of the machines without an agent (internal/api/machines.go, docs/contracts/discovery.md). Some texts carry markup, because
// a machine on the network writes its own name and page title.
import { http, HttpResponse } from "msw";
import type { DiscoveryStatus, Machine, MachineDecision } from "@/api/machines";
import { authenticate, mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, json } from "./security";

const API = "*/api/v1/machines";
const DAY = 86_400_000;

interface Db {
  machines: Machine[];
  discovery: DiscoveryStatus;
}

function seed(): Db {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  let n = 0;
  const machine = (m: Partial<Machine> & Pick<Machine, "address">): Machine => ({
    id: `3a000000-0000-4000-8000-${String(++n).padStart(12, "0")}`, addresses: [m.address], mac: "", vendor: "", name: "", gateway: false, ports: [], evidence: {}, guess: null,
    seen_by: [{ host_id: HOST_IDS.web, host_name: "web-1.shop.internal", network: "", via: "neighbor", interface: "eth0", last_seen_at: ago(60_000) }],
    first_seen_at: ago(9 * DAY), last_seen_at: ago(n * 60_000), probed_at: null, state: "new", reason: "", until: null, decided_by_email: "", decided_at: null, host_id: "", closed_at: null, ...m,
  });
  return {
    machines: [
      machine({
        address: "10.0.0.50", addresses: ["10.0.0.50", "10.0.0.9"], mac: "52:54:00:12:34:56", vendor: "QEMU/KVM", name: "build-7.shop.example.com", probed_at: ago(DAY),
        ports: [{ port: 22, via: "probe", last_seen_at: ago(DAY) }, { port: 443, via: "probe", last_seen_at: ago(DAY) }],
        evidence: { ssh_banner: "SSH-2.0-OpenSSH_9.2p1 Debian-2", http_title: "<b>Build</b>", tls_names: ["build.example.com"] },
        guess: { system: "linux", certainty: "likely", reason: "ssh_banner", detail: "SSH-2.0-OpenSSH_9.2p1 Debian-2" },
        seen_by: [
          { host_id: HOST_IDS.web, host_name: "web-1.shop.internal", network: "", via: "neighbor", interface: "eth0", last_seen_at: ago(60_000) },
          { host_id: "", host_name: "", network: "10.0.0.0/24", via: "probe", interface: "", last_seen_at: ago(DAY) },
        ],
      }),
      machine({ address: "10.0.0.1", mac: "00:11:22:00:00:01", gateway: true, guess: { system: "network_device", certainty: "possible", reason: "gateway", detail: "" } }),
      machine({ address: "10.0.0.77", mac: "6a:11:22:33:44:55", vendor: "random" }),
      machine({ address: "10.0.0.90", state: "not_ours", reason: "printer of the landlord", decided_by_email: "grace@example.com", decided_at: ago(3 * DAY) }),
      machine({ address: "10.0.0.91", host_id: HOST_IDS.db, closed_at: ago(DAY) }),
    ],
    discovery: { alert_new: false, last_run_at: ago(120_000), last_error: "", reporting_hosts: 2, learning_until: formatTs(now + 3 * DAY) },
  };
}

let db = seed();

/** Restores the seed data (Vitest). */
export function resetMockMachines(): void {
  db = seed();
}
/** What the server holds, to change before a test. */
export function mockMachines(): Db {
  return db;
}

/** Everybody who may read hosts. */
const signedIn = (fn: (request: Request) => Response) => ({ request }: { request: Request }) => {
  const ctx = authenticate(request);
  return ctx instanceof Response ? ctx : fn(request);
};

export const machineHandlers = [
  http.get(`${API}/without-sensor`, admin(() => HttpResponse.json({ hosts: [{ host_id: HOST_IDS.worker, host_name: "worker-1", last_seen_at: formatTs(Date.now() - 30_000) }], linux_hosts: 4 }))),
  http.get(API, signedIn((request) => {
    const p = new URL(request.url).searchParams;
    const states = (p.get("state") ?? "").split(",").filter(Boolean);
    const text = (p.get("q") ?? "").toLowerCase();
    const closed = states.includes("closed");
    const offset = Number(p.get("offset") ?? 0);
    const limit = Number(p.get("limit") ?? 50);
    const open = db.machines.filter((m) => !m.host_id);
    const rows = db.machines
      .filter((m) => !!m.host_id === closed && (closed || states.length === 0 || states.includes(m.state)) && `${m.addresses.join(" ")} ${m.name} ${m.mac}`.toLowerCase().includes(text))
      .sort((a, b) => (p.get("sort") === "address" ? a.address.localeCompare(b.address, undefined, { numeric: true }) : a.last_seen_at.localeCompare(b.last_seen_at)) * (p.get("dir") === "asc" ? 1 : -1));
    const by_state: Record<string, number> = { new: 0, install: 0, cannot_install: 0, not_ours: 0, ignored: 0 };
    for (const m of open) by_state[m.state] = (by_state[m.state] ?? 0) + 1;
    return HttpResponse.json({ machines: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length, by_state, closed: db.machines.length - open.length, discovery: db.discovery });
  })),
  http.put(`${API}/state`, admin(async ({ request }) => {
    const b = await json<MachineDecision>(request);
    if (b.state === "cannot_install" && !b.reason) return fail("invalid_argument", "reason: say why no agent can be installed");
    if (b.state === "ignored" && !(Date.parse(b.until ?? "") > Date.now())) return fail("invalid_argument", "until: must be a date in the next year");
    const hit = db.machines.filter((m) => b.ids?.includes(m.id));
    if (hit.length === 0) return fail("not_found", "not found");
    for (const m of hit) Object.assign(m, { state: b.state, reason: b.reason ?? "", until: b.until ?? null, decided_by_email: b.state === "new" ? "" : mockUser().email });
    return HttpResponse.json({ changed: hit.length });
  })),
  http.put(`${API}/settings`, admin(async ({ request }) => {
    const b = await json<{ alert_new: boolean }>(request);
    db.discovery = { ...db.discovery, alert_new: !!b.alert_new };
    return HttpResponse.json(db.discovery);
  })),
];
