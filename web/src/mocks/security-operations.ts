// MSW handlers of watching the watcher (internal/api/security_operations.go, docs/contracts/security-operations.md): coverage, changes that weaken
// the protection, exceptions by pattern, known ports, the kept log lines and the import. Names and lines carry markup, because hosts send them.
import { http, HttpResponse } from "msw";
import type { SecurityCoverage, SecurityCoverageArea, SecurityExceptionPattern, SecurityExceptionPatternInput, SecurityImportFile, SecurityPort, SecurityPortInput, SecurityProtectionChange } from "@/api/security";
import { mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, mockExpectFinding, noContent } from "./security";

const json = async <T,>(request: Request) => (await request.json()) as T;

const API = "/api/v1/security";
const HOUR = 3_600_000;
const DAY = 24 * HOUR;
const HOSTS: Record<string, string> = { [HOST_IDS.web]: "web-1", [HOST_IDS.db]: "db-1.shop.internal", [HOST_IDS.worker]: "worker-1" };
export const MOCK_CHANGE_IDS = { rule: "c0000000-0000-4000-8000-000000000001", channel: "c0000000-0000-4000-8000-000000000002" };

interface Db {
  channels: number;
  changes: SecurityProtectionChange[];
  patterns: SecurityExceptionPattern[];
  ports: SecurityPort[];
  imported: SecurityImportFile[];
  allowed: { id: string; every_host: boolean; note: string }[];
  seq: number;
}

const ago = (ms: number) => formatTs(Date.now() - ms);

function seed(): Db {
  const change = (id: string, kind: string, name: string, over: Partial<SecurityProtectionChange>): SecurityProtectionChange => ({
    id, kind, name, target: "", at: ago(HOUR), actor_email: "admin@openlog.local", actor_api_key_name: "", actor_ip: "192.0.2.14", can_undo: true, told_channels: 2, undone_at: null, undone_by_email: "", ...over,
  });
  const port = (id: string, over: Partial<SecurityPort>): SecurityPort => ({
    id, host_id: HOST_IDS.web, host_name: "web-1", protocol: "tcp", port: 443, program: "/usr/sbin/nginx", state: "learned", first_seen_at: ago(20 * DAY), last_seen_at: ago(HOUR), decided_by_email: "", note: "", ...over,
  });
  return {
    channels: 0,
    changes: [
      change(MOCK_CHANGE_IDS.rule, "rule_off", "openlog.ssh-success-after-failures", { target: "openlog.ssh-success-after-failures" }),
      change(MOCK_CHANGE_IDS.channel, "channel_changed", "<b>ops</b>", { at: ago(5 * HOUR), can_undo: false, actor_email: "", actor_api_key_name: "terraform", told_channels: 0 }),
      change("c0000000-0000-4000-8000-000000000003", "threshold_raised", "critical", { at: ago(2 * DAY), can_undo: false, undone_at: ago(DAY), undone_by_email: "grace@example.com", told_channels: 1 }),
      change("c0000000-0000-4000-8000-000000000004", "from_a_newer_server", "x", { at: ago(3 * DAY), can_undo: false }),
    ],
    patterns: [],
    ports: [
      port("p1", { host_id: "", host_name: "", port: 9100, program: "/usr/bin/node_exporter", state: "expected", decided_by_email: "admin@openlog.local", note: "Monitoring" }),
      port("p2", {}),
      port("p3", { host_id: HOST_IDS.db, host_name: "db-1.shop.internal", port: 0, program: "image:postgres", state: "reported" }),
    ],
    imported: [],
    allowed: [],
    seq: 0,
  };
}

let db = seed();
export function resetMockOperations(): void {
  db = seed();
}
export const mockOperations = (): Db => db;

export function coverage(): SecurityCoverage {
  const area = (id: string, state: SecurityCoverageArea["state"], reason = "", over: Partial<SecurityCoverageArea> = {}): SecurityCoverageArea => ({ id, state, reason, on: 0, total: 0, optional: false, ...over });
  const host = (host_id: string, missing: number, over: Partial<SecurityCoverage["hosts"][number]>): SecurityCoverage["hosts"][number] => ({
    host_id, host_name: HOSTS[host_id]!, sensor: "ok", system_log: true, files: true, processes: true, connections: true, learning: false, decoy_files: false, missing, ...over,
  });
  return {
    areas: [
      db.channels > 0 ? area("channels", "on", "", { on: db.channels }) : area("channels", "waiting", "no_channel"),
      area("sensors", "on", "some_hosts", { on: 2, total: 3 }),
      area("system_log", "on", "some_hosts", { on: 2, total: 3 }),
      area("processes", "on", "some_hosts", { on: 2, total: 3 }),
      area("connections", "off", "switched_off"),
      area("ports", "on", "", { on: 3, total: 3 }),
      area("decoy_ssh", "waiting", "not_set", { optional: true }),
      area("vulnerabilities", "on"),
      area("scan_network", "waiting", "no_scanner", { optional: true }),
      area("host_identity", "on", "observe", { on: 2 }),
      area("from_a_newer_server", "waiting", "something_new", { optional: true }),
    ],
    hosts: [
      host(HOST_IDS.worker, 5, { sensor: "none", system_log: false, files: false, processes: false, connections: false }),
      host(HOST_IDS.web, 0, { learning: true, decoy_files: true }),
      host(HOST_IDS.db, 0, {}),
    ],
    techniques: [
      { id: "T1059.004", name: "Command and Scripting Interpreter: Unix Shell", tactics: ["execution"], state: "waiting", rules: ["openlog.sensor-web-account-shell"] },
      { id: "T1110", name: "Brute Force", tactics: ["credential_access"], state: "on", rules: ["openlog.ssh-success-after-failures"] },
    ],
    rules: [
      { id: "openlog.ssh-success-after-failures", title: "SSH password login after repeated failures", severity: "critical", state: "on", reason: "", tags: ["attack.t1110"] },
      { id: "openlog.sensor-web-account-shell", title: "Shell started by a web account", severity: "high", state: "waiting", reason: "no_data", tags: ["attack.t1059.004"] },
    ],
    evaluated_at: ago(0),
  };
}

const LINES = [
  "Accepted publickey for ada from 192.0.2.10 port 50022 ssh2",
  "Failed password for invalid user <b>oracle</b> from 203.0.113.7 port 41122 ssh2",
  "ci : TTY=unknown ; PWD=/srv ; USER=root ; COMMAND=/usr/bin/systemctl restart shop",
];
const log = Array.from({ length: 130 }, (_, i) => ({ ms: i * 10 * 60_000, host_id: i % 3 === 0 ? HOST_IDS.db : HOST_IDS.web, program: i % 3 === 2 ? "sudo" : "sshd", text: LINES[i % 3]! }));

const page = (request: Request, limit: number) => {
  const p = new URL(request.url).searchParams;
  return { p, offset: Number(p.get("offset") ?? 0), limit: Number(p.get("limit") ?? limit) };
};
/** A rule with a star covers two findings here, and any other one. */
const covered = (x: { rule_id: string }) => (x.rule_id.includes("*") ? 2 : 1);

export const securityOperationsHandlers = [
  http.get(`${API}/coverage`, admin(() => HttpResponse.json(coverage()))),
  http.get(`${API}/protection/changes`, admin(({ request }) => {
    const { offset, limit } = page(request, 20);
    return HttpResponse.json({ changes: db.changes.slice(offset, offset + limit), total: db.changes.length, has_more: offset + limit < db.changes.length });
  })),
  http.post(`${API}/protection/changes/:id/undo`, admin(({ params }) => {
    const c = db.changes.find((x) => x.id === params.id);
    if (!c) return fail("not_found", "not found");
    if (!c.can_undo) return fail("failed_precondition", "this cannot be undone");
    Object.assign(c, { can_undo: false, undone_at: ago(0), undone_by_email: mockUser().email });
    return HttpResponse.json(c);
  })),
  http.get(`${API}/exception-patterns`, admin(({ request }) => {
    const { p, offset, limit } = page(request, 50);
    const rows = db.patterns.filter((x) => (x.ended_at !== null) === (p.get("state") === "ended"));
    return HttpResponse.json({ patterns: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.post(`${API}/exception-patterns/preview`, admin(async ({ request }) => {
    const n = covered(await json<SecurityExceptionPatternInput>(request));
    return HttpResponse.json({ findings: n, examples: ["SSH password login after repeated failures: root from 203.0.113.7", "sudo was refused"].slice(0, n) });
  })),
  http.post(`${API}/exception-patterns`, admin(async ({ request }) => {
    const b = await json<SecurityExceptionPatternInput>(request);
    if (!b.owner_user_id) return fail("invalid_argument", "owner_user_id: is required");
    const x: SecurityExceptionPattern = {
      id: `x${++db.seq}`, rule_id: b.rule_id, host_id: b.host_id ?? "", host_name: HOSTS[b.host_id ?? ""] ?? "", item: b.item || "*", reason: b.reason, origin: "manual", owner_user_id: b.owner_user_id, owner_email: mockUser().email,
      created_by_email: mockUser().email, created_at: ago(0), expires_at: b.expires_at, ended_at: null, end_reason: "", last_used_at: null, findings: covered(b),
    };
    db.patterns.unshift(x);
    return HttpResponse.json({ pattern: x, accepted: x.findings }, { status: 201 });
  })),
  http.delete(`${API}/exception-patterns/:id`, admin(({ params }) => {
    const x = db.patterns.find((y) => y.id === params.id && !y.ended_at);
    if (!x) return fail("not_found", "not found");
    Object.assign(x, { ended_at: ago(0), end_reason: "revoked" });
    return noContent();
  })),
  http.post(`${API}/findings/:id/allow`, admin(async ({ request, params }) => {
    const b = await json<{ every_host: boolean; note: string }>(request);
    db.allowed.push({ id: String(params.id), ...b });
    return HttpResponse.json({ closed: mockExpectFinding(String(params.id), b.note) ? 1 : 0 });
  })),
  http.get(`${API}/ports`, admin(({ request }) => {
    const { p, offset, limit } = page(request, 50);
    const q = (p.get("q") ?? "").toLowerCase();
    const rows = db.ports.filter((x) => (!p.get("state") || x.state === p.get("state")) && (!p.get("host_id") || !x.host_id || x.host_id === p.get("host_id")) && `${x.port} ${x.program} ${x.host_name} ${x.note}`.toLowerCase().includes(q));
    return HttpResponse.json({ ports: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.post(`${API}/ports`, admin(async ({ request }) => {
    const b = await json<SecurityPortInput>(request);
    const host_id = b.host_id ?? "";
    db.ports = db.ports.filter((x) => !(x.host_id === host_id && x.port === b.port && x.program === b.program));
    const x: SecurityPort = { id: `n${++db.seq}`, host_id, host_name: HOSTS[host_id] ?? "", protocol: b.protocol ?? "tcp", port: b.port, program: b.program, state: "expected", first_seen_at: ago(0), last_seen_at: ago(0), decided_by_email: mockUser().email, note: b.note ?? "" };
    db.ports.unshift(x);
    return HttpResponse.json(x, { status: 201 });
  })),
  http.delete(`${API}/ports/:id`, admin(({ params }) => {
    if (!db.ports.some((x) => x.id === params.id)) return fail("not_found", "not found");
    db.ports = db.ports.filter((x) => x.id !== params.id);
    return noContent();
  })),
  http.get(`${API}/log`, admin(({ request }) => {
    const { p, offset, limit } = page(request, 100);
    const to = p.get("to") ?? ago(0);
    const q = (p.get("q") ?? "").toLowerCase();
    const rows = log.filter((l) => (!p.get("host_id") || l.host_id === p.get("host_id")) && l.text.toLowerCase().includes(q));
    const lines = rows.slice(offset, offset + limit).map(({ ms, ...l }) => ({ ...l, host_name: HOSTS[l.host_id]!, at: formatTs(Date.parse(to) - ms) }));
    return HttpResponse.json({ lines, has_more: offset + limit < rows.length, keep_days: 90, to });
  })),
  http.post(`${API}/import`, admin(async ({ request }) => {
    const { file, dry_run } = await json<{ file: SecurityImportFile; dry_run: boolean }>(request);
    const problems: { list: string; index: number; problem: string }[] = [];
    const added: Record<string, number> = {};
    for (const [list, rows] of Object.entries(file as Record<string, unknown>)) {
      if (!Array.isArray(rows)) continue;
      added[list] = rows.filter((r: { host?: string }, index) => {
        const ok = !r.host || Object.values(HOSTS).includes(r.host);
        if (!ok) problems.push({ list, index, problem: `no host is called ${r.host}` });
        return ok;
      }).length;
    }
    if (!dry_run) db.imported.push(file);
    return HttpResponse.json({ added, problems, accepted_findings: added.exceptions ?? 0, saved: !dry_run });
  })),
];
