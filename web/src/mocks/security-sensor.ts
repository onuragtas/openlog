// MSW handlers of the security sensor and the outbound allowlist (internal/api/security_sensor.go, docs/contracts/security-sensor.md):
// a sensor in every state, files, events and proposals, with the server's roles, checks and words. Some texts carry markup, because
// that is what an attacker on a host would send.
import { http, HttpResponse } from "msw";
import type { SecurityEvent, SecurityInbound, SecurityInboundSettings, SecurityOutbound, SecurityOutboundRuleInput, SecuritySensor, SecuritySensorDetail } from "@/api/security";
import { mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, json, MOCK_FINDING_IDS, noContent } from "./security";

const API = "*/api/v1/security";
const DAY = 86_400_000;
const HOUR = 3_600_000;

interface Db {
  sensors: SecuritySensorDetail[];
  events: SecurityEvent[];
  outbound: SecurityOutbound;
  inbound: SecurityInbound;
  /** Hosts whose next report becomes the baseline. */
  baselines: string[];
  seq: number;
}

function seed(): Db {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const sensor = (s: Partial<SecuritySensorDetail> & Pick<SecuritySensorDetail, "host_id" | "host_name">): SecuritySensorDetail => ({
    state: "ok", first_contact_at: ago(30 * DAY), last_contact_at: ago(20_000), status_at: ago(20_000), learning_until: ago(23 * DAY), open_findings: 0, version: "0.3.0", kernel: "6.8.0",
    started_at: Math.floor((now - 3 * DAY) / 1000), files: true, processes: true, connections: true, shedding: 0, lost: 0, lost_recent: 0, shed: 0, queue_events: 0, queue_bytes: 0, cpu_percent: 0.4,
    memory_bytes: 41_000_000, categories: [], changed_files: [], ...s,
  });
  let n = 0;
  const event = (e: Partial<SecurityEvent> & Pick<SecurityEvent, "kind" | "program">, ms: number): SecurityEvent => ({
    id: `ev${++n}`, at: ago(ms), host_id: HOST_IDS.web, command_line: "", parent: "", user: "root", login_user: "", remote_ip: "", remote_port: 0, container: false, count: 1, ...e,
  });
  const proposal = (program: string, p: Partial<SecurityOutbound["proposals"][number]> = {}) => ({
    host_id: "", program, destination: "internal", port: 443, hosts: 2, tool: "", first_seen_at: ago(20 * DAY), last_seen_at: ago(HOUR), ...p,
  });
  return {
    sensors: [
      sensor({
        host_id: HOST_IDS.db, host_name: "db-1.shop.internal", state: "degraded", connections: false, processes: false, reason: "the kernel has no BTF <b>6.1</b>", learning_until: null, lost: 12, queue_events: 340,
      }),
      sensor({
        host_id: HOST_IDS.web, host_name: "web-1.shop.internal", open_findings: 2, udp: true, udp_learning_until: formatTs(now + 5 * DAY),
        categories: [
          { category: "sshd", files: 3, baseline_at: ago(30 * DAY), last_at: ago(HOUR) },
          { category: "authorized_keys", files: 4, baseline_at: ago(30 * DAY), last_at: ago(HOUR) },
        ],
        changed_files: [
          { category: "authorized_keys", path: "/home/<i>bob</i>/.ssh/authorized_keys", type: "file", mode: "0600", owner: "bob", package: "", pristine: false, changed_at: ago(2 * HOUR) },
          { category: "sshd", path: "/etc/ssh/sshd_config", type: "file", mode: "0644", owner: "root", package: "openssh-server", pristine: false, changed_at: ago(5 * DAY) },
        ],
        checks: [
          { check: "databases", reported_at: ago(HOUR), completed_at: ago(HOUR), error: "", notes: [], open_findings: 2 },
          { check: "ssh", reported_at: ago(HOUR), completed_at: ago(HOUR), error: "", notes: ["sshd lets passwords in <b>by default</b>"], open_findings: 0 },
          { check: "packages", reported_at: ago(HOUR), completed_at: null, error: "there is no dpkg or rpm on this host to compare with", notes: [], open_findings: 0 },
          {
            check: "hardening", reported_at: ago(HOUR), completed_at: ago(HOUR), error: "", notes: [], open_findings: 0,
            controls: [
              { id: "firewall", ok: false, value: "none is set up <b>on the host</b>", title: { en: "A firewall is set up on the host", tr: "Sunucuda güvenlik duvarı kurulu" }, fix: "ufw allow ssh && ufw enable" },
              { id: "aslr", ok: true, value: "2", title: { en: "Addresses in memory are random (ASLR)", tr: "Bellek adresleri rastgele (ASLR)" }, fix: "sysctl: kernel.randomize_va_space=2" },
              { id: "perm_shadow", ok: true, value: "mode 640, owner 0", title: { en: "Only root can read /etc/shadow", tr: "/etc/shadow dosyasını yalnız root okuyabiliyor" }, fix: "chmod 640 /etc/shadow" },
              { id: "time", ok: true, value: "chrony.service", title: { en: "The clock is kept right", tr: "Saat eşitleniyor" }, fix: "timedatectl set-ntp true" },
            ],
          },
        ],
      }),
      sensor({ host_id: HOST_IDS.worker, host_name: "worker-1", state: "silent", last_contact_at: ago(2 * HOUR), udp: true, udp_learning_until: formatTs(now + 3 * DAY), learning_until: formatTs(now + 3 * DAY) }),
    ],
    events: [
      event({ kind: "process", program: "/usr/bin/curl", command_line: "curl -o /tmp/x https://example.com/<script>alert(1)</script>", parent: "/bin/bash", user: "root", login_user: "alice", count: 3 }, 60_000),
      event({ kind: "connection", program: "/usr/bin/curl", remote_ip: "203.0.113.7", remote_port: 443 }, 90_000),
      event({ kind: "connection", program: "/opt/app/server", remote_ip: "2001:db8::1", remote_port: 5432, user: "app", container: true }, 20 * 60_000),
      event({ kind: "connection", program: "/opt/app/server", remote_ip: "203.0.113.53", remote_port: 443, protocol: "udp" }, 25 * 60_000),
      event({ kind: "process", program: "/usr/bin/apt", command_line: "apt update" }, 3 * HOUR),
    ],
    outbound: {
      alerts_enabled: false, learned_counts: true, hosts_learning: 1, hosts_learned: 2,
      rules: [
        { id: "0b000000-0000-4000-8000-000000000001", host_id: "", program: "/usr/sbin/ntpd", destination: "any", port: 123, decision: "allow", note: "time <b>servers</b>", created_by_email: "grace@example.com", created_at: ago(4 * DAY) },
        { id: "0b000000-0000-4000-8000-000000000002", host_id: HOST_IDS.web, program: "/opt/old/agent", destination: "203.0.113.9", port: 0, decision: "reject", note: "", created_by_email: "", created_at: ago(9 * DAY) },
      ],
      proposals: [
        proposal("/opt/app/server", { port: 5432 }),
        proposal("/usr/lib/apt/methods/http", { destination: "any", port: 80, hosts: 2 }),
        proposal("/usr/sbin/rsyslogd", { host_id: HOST_IDS.web, destination: "203.0.113.20", port: 514, hosts: 1 }),
        proposal("/usr/bin/curl", { destination: "any", tool: "download" }),
        proposal("/usr/bin/python3", { host_id: HOST_IDS.web, destination: "203.0.113.30", hosts: 1, tool: "interpreter" }),
      ],
    },
    inbound: {
      alerts_enabled: false, expected: ["198.51.100.0/24"],
      seen: [
        { host_id: HOST_IDS.web, host_name: "web-1.shop.internal", program: "/usr/sbin/nginx", port: 443, connections: 420, unexpected: ["203.0.113.9", "2001:db8:1:2::/64"], unexpected_count: 2, last_at: ago(HOUR) },
        { host_id: HOST_IDS.db, host_name: "db-1.shop.internal", program: "", port: 22, connections: 3, unexpected: [], unexpected_count: 0, last_at: ago(HOUR) },
      ],
    },
    baselines: [],
    seq: 10,
  };
}

let db = seed();

/** Restores the seed data (Vitest). */
export function resetMockSensors(): void {
  db = seed();
}
export function mockOutbound(): SecurityOutbound {
  return db.outbound;
}
export function mockInbound(): SecurityInbound {
  return db.inbound;
}
export function mockBaselines(): readonly string[] {
  return db.baselines;
}

const DESTINATION = /^(internal|any|\d{1,3}(\.\d{1,3}){3}(\/\d{1,2})?|[0-9a-f:]*:[0-9a-f:]*(\/\d{1,3})?)$/;

/** The checks of the server, in its words. */
function refuse(r: SecurityOutboundRuleInput): Response | null {
  if (!r.program?.trim()) return fail("invalid_argument", "program: must be 1-512 bytes");
  if (!(r.port >= 0 && r.port <= 65535)) return fail("invalid_argument", "port: must be between 0 and 65535; 0 is every port");
  if (r.decision !== "allow" && r.decision !== "reject") return fail("invalid_argument", "decision: must be allow or reject");
  if (!DESTINATION.test(r.destination)) return fail("invalid_argument", "destination: must be an address, a network such as 203.0.113.0/24, internal or any");
  return null;
}

const same = (a: { host_id?: string; program: string; destination: string; port: number; protocol?: string }, b: { host_id?: string; program: string; destination: string; port: number; protocol?: string }) =>
  (a.host_id ?? "") === (b.host_id ?? "") && a.program === b.program && a.destination === b.destination && a.port === b.port && (a.protocol ?? "") === (b.protocol ?? "");

/** What the sensor wrote down about one finding; the others have nothing. */
const evidence = (id: string) =>
  id !== MOCK_FINDING_IDS.login
    ? []
    : [
        {
          at: formatTs(Date.now() - HOUR), trigger: "socket", program: "/usr/bin/bash", pid: 51, truncated: true,
          sections: [
            { name: "process", lines: ["process 51, user www-data, since 2027-01-01 10:00:00: bash -i", "started by 50, user www-data: php-fpm"] },
            { name: "connections", lines: ["tcp connected 192.0.2.7:49153 with 203.0.113.9:4444 bash (process 51) <img src=x>"] },
          ],
        },
      ];

export const securitySensorHandlers = [
  http.get(`${API}/findings/:id/evidence`, admin(({ params }) => HttpResponse.json({ packages: evidence(String(params.id)) }))),
  http.get(`${API}/inbound`, admin(() => HttpResponse.json(db.inbound))),
  http.put(`${API}/inbound`, admin(async ({ request }) => {
    const input = await json<SecurityInboundSettings>(request);
    const expected = input.expected ?? [];
    const bad = expected.find((e) => !/^(any .+|[0-9a-f.:]+(\/\d+)?( .+)?)$/i.test(e.trim()));
    if (bad !== undefined) return fail("invalid_argument", `expected: "${bad}" is not an address, a network or any`);
    Object.assign(db.inbound, { alerts_enabled: input.alerts_enabled, expected: expected.map((e) => e.trim()) });
    return HttpResponse.json({ alerts_enabled: db.inbound.alerts_enabled, expected: db.inbound.expected });
  })),
  http.get(`${API}/sensors`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const text = (p.get("q") ?? "").trim().toLowerCase();
    const offset = Number(p.get("offset") ?? 0);
    const limit = Number(p.get("limit") ?? 50);
    const rows = db.sensors.filter((s) => s.host_name.toLowerCase().includes(text) || s.host_id.toLowerCase().includes(text)).sort((a, b) => a.host_name.localeCompare(b.host_name));
    const page = rows.slice(offset, offset + limit).map((s): SecuritySensor => ({ ...s, categories: undefined, changed_files: undefined }) as SecuritySensor);
    return HttpResponse.json({ sensors: page, total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.get(`${API}/sensors/:hostId`, admin(({ params }) => {
    const s = db.sensors.find((x) => x.host_id === params.hostId);
    return s ? HttpResponse.json(s) : fail("not_found", "not found");
  })),
  http.delete(`${API}/sensors/:hostId`, admin(({ params }) => {
    if (!db.sensors.some((x) => x.host_id === params.hostId)) return fail("not_found", "not found");
    db.sensors = db.sensors.filter((x) => x.host_id !== params.hostId);
    return noContent();
  })),
  http.post(`${API}/sensors/:hostId/baseline`, admin(({ params }) => {
    if (!db.sensors.some((x) => x.host_id === params.hostId)) return fail("not_found", "not found");
    db.baselines.push(String(params.hostId));
    return noContent();
  })),
  http.get(`${API}/events`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    if (!p.get("host_id")) return fail("invalid_argument", "host_id is required");
    const kinds = (p.get("kind") || "process,connection").split(",");
    const text = (p.get("q") ?? "").toLowerCase();
    const limit = Number(p.get("limit") ?? 50);
    const to = Number(p.get("to") ?? Date.now());
    const from = Number(p.get("from") ?? to - HOUR);
    const rows = db.events.filter((e) => {
      const at = Date.parse(e.at);
      const found = e.command_line.toLowerCase().includes(text) || e.program.toLowerCase().includes(text) || e.user === text || e.remote_ip === text;
      return e.host_id === p.get("host_id") && kinds.includes(e.kind) && found && at >= from && at < to;
    });
    return HttpResponse.json({ events: rows.slice(0, limit), has_more: rows.length > limit });
  })),

  http.get(`${API}/outbound`, admin(() => HttpResponse.json(db.outbound))),
  http.post(`${API}/outbound/rules`, admin(async ({ request }) => {
    const rules = (await json<{ rules: SecurityOutboundRuleInput[] }>(request)).rules ?? [];
    if (rules.length === 0 || rules.length > 500) return fail("invalid_argument", "rules: between 1 and 500 at once");
    for (const r of rules) {
      const refused = refuse(r);
      if (refused) return refused;
    }
    const o = db.outbound;
    for (const r of rules) {
      o.rules = o.rules.filter((x) => !same(x, r));
      o.rules.push({ ...r, id: `0b000000-0000-4000-8000-${String(++db.seq).padStart(12, "0")}`, host_id: r.host_id ?? "", note: r.note ?? "", created_by_email: mockUser().email, created_at: formatTs(Date.now()) });
      o.proposals = o.proposals.filter((x) => !same(x, r));
    }
    o.rules.sort((a, b) => a.program.localeCompare(b.program));
    return HttpResponse.json(o);
  })),
  http.delete(`${API}/outbound/rules/:id`, admin(({ params }) => {
    if (!db.outbound.rules.some((x) => x.id === params.id)) return fail("not_found", "not found");
    db.outbound.rules = db.outbound.rules.filter((x) => x.id !== params.id);
    return noContent();
  })),
  http.put(`${API}/outbound/alerts`, admin(async ({ request }) => {
    const { enabled, learned_counts } = await json<{ enabled: boolean; learned_counts?: boolean }>(request);
    if (typeof enabled !== "boolean") return fail("invalid_argument", "enabled is required");
    db.outbound.alerts_enabled = enabled;
    db.outbound.learned_counts = learned_counts ?? true;
    return noContent();
  })),
];
