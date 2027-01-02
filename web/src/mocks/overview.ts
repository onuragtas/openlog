// The start page (internal/api/overview.go): a shop with one slow service after a deployment, a disk that fills up and a sensor that went
// silent. `overviewMock.scenario`, or `openlog.mock.overview` in localStorage for the browser, picks another day.
import { http, HttpResponse, type HttpResponseResolver } from "msw";
import type { Overview, OverviewFleetChart, OverviewItem, OverviewLayout } from "@/api/overview";
import type { AlertIncident } from "@/api/alerts";
import { authenticate } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { MOCK_ALERT_IDS } from "./alerts";
import { MOCK_SYNTHETIC_IDS as CHECK_IDS } from "./synthetics";
import { MOCK_JOB_IDS as MONITOR_IDS } from "./jobs";
import { MOCK_SLO_IDS as SLO_IDS } from "./slos";
import { MOCK_ATTACK_ID, MOCK_FINDING_IDS } from "./security";

const MIN = 60_000;
const HOUR = 60 * MIN;
const DAY = 24 * HOUR;
const RANGES = { "1h": [HOUR, MIN], "24h": [DAY, 15 * MIN], "7d": [7 * DAY, 2 * HOUR] } as const;
const SECTIONS = ["first", "changes", "anomalies", "machines", "applications", "security", "checks"];

export type OverviewScenario = "busy" | "calm" | "partial" | "new" | "failed" | "bare";

export const overviewMock: { scenario: OverviewScenario; layout: OverviewLayout; puts: OverviewLayout[]; reset: () => void } = {
  scenario: "busy",
  layout: { order: [...SECTIONS], hidden: [] },
  puts: [],
  reset() {
    this.scenario = "busy";
    this.layout = { order: [...SECTIONS], hidden: [] };
    this.puts = [];
  },
};

/** The same numbers every time: a wave over the day with a little noise. */
function wave(times: readonly number[], base: number, swing: number, seed: number, noise = 0.06): number[] {
  return times.map((t, i) => {
    const day = Math.sin(((t / DAY) * 2 - 0.75 + seed * 0.03) * Math.PI);
    const jitter = Math.sin(i * 12.9898 * (seed + 1)) * 0.6 + Math.sin(i * 4.1 + seed) * 0.4;
    return Math.max(0, base + swing * day + base * noise * jitter);
  });
}

const sig = (v: number) => Number(v.toPrecision(4));

const incidentOf = (x: Partial<AlertIncident>): AlertIncident => ({
  id: "", rule_id: "r", rule_name: "High CPU", rule_type: "metric_threshold", severity: "critical", state: "open", series_key: "", labels: {}, summary: "", value: 0.94, last_value: 0.95, threshold: 0.9,
  flapping: false, muted: false, opened_at: "", acknowledged_at: null, acknowledged_by_email: null, resolved_at: null, resolved_by_email: null, resolve_reason: null, channel_ids: [], subject: "web-1",
  measure: { metric: "system.cpu.utilization", aggregation: "avg", operator: "gt", unit: "percent" }, ...x,
});

export function overviewOf(range: keyof typeof RANGES, scenario: OverviewScenario, admin: boolean): Overview {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const [span, step] = RANGES[range];
  const first = Math.floor(now / step) * step + step - span;
  const times = Array.from({ length: span / step }, (_, i) => first + i * step);
  const calm = scenario !== "busy";
  const since = (ms: number) => times.map((t) => (t >= now - ms ? (t - (now - ms)) / ms : -1));

  const item = (x: Partial<OverviewItem>): OverviewItem => ({
    kind: "incident", severity: "critical", id: "", name: "", count: 1, names: [], since: null, reason: "", rule_id: "", title: "", host_id: "", mountpoint: "", value: null, full_at: null, due_at: null,
    overdue: false, taken: false, taken_by: "", incident: null, anomaly: null, deployment: null, ...x,
  });
  const deployment = { service: "frontend", version: "1.9.4", previous_version: "1.9.3", at: ago(21 * MIN) };
  const anomalies: NonNullable<Overview["anomalies"]>["items"] = [
    {
      anomaly: { id: "an-1", area: "service", subject: { type: "service", id: "frontend", name: "frontend", environment: "prod" }, signal: "response_time", direction: "up", state: "active", severity: "critical", value: 480, normal_low: 170, normal_high: 220, ratio: 2.4, unit: "ms", started_at: ago(18 * MIN), ended_at: null },
      series: [],
    },
    {
      anomaly: { id: "an-2", area: "web", subject: { type: "site", id: "shop", name: "shop", environment: "prod" }, signal: "visitors", direction: "down", state: "active", severity: "warning", value: 11, normal_low: 40, normal_high: 60, ratio: 0.22, unit: "count", started_at: ago(16 * MIN), ended_at: null },
      series: [],
    },
    {
      anomaly: { id: "an-3", area: "log", subject: { type: "program", id: "nginx", name: "nginx", environment: "" }, signal: "log_errors", direction: "up", state: "ended", severity: "warning", value: 41, normal_low: 2, normal_high: 9, ratio: 7.4, unit: "per_minute", started_at: ago(7 * HOUR), ended_at: ago(6 * HOUR) },
      series: [],
    },
  ];
  anomalies.forEach((x, k) => {
    const a = x.anomaly;
    const mid = (a.normal_low! + a.normal_high!) / 2;
    const half = (a.normal_high! - a.normal_low!) / 2;
    const t = Array.from({ length: 73 }, (_, i) => now - (72 - i) * 10 * MIN);
    const normal = wave(t, mid, mid * 0.2, k, 0.01);
    const from = Date.parse(a.started_at);
    const to = a.ended_at ? Date.parse(a.ended_at) : Infinity;
    x.series = t.map((at, i) => ({ t: at, normal_low: sig(Math.max(0, normal[i]! - half)), normal_high: sig(normal[i]! + half), value: sig(at >= from - 5 * MIN && at <= to ? a.value! * (1 + Math.sin(i) * 0.04) : normal[i]! + half * 0.5 * Math.sin(i * 1.7)) }));
  });

  const items: OverviewItem[] = [
    item({ kind: "anomaly", id: "an-1", name: "frontend", since: ago(18 * MIN), anomaly: anomalies[0]!.anomaly, deployment }),
    item({ kind: "incident", id: MOCK_ALERT_IDS.incidents.cpu, name: "web-1", host_id: HOST_IDS.web, since: ago(14 * MIN), incident: incidentOf({ opened_at: ago(14 * MIN) }) }),
    ...(admin ? [item({ kind: "attack", id: MOCK_ATTACK_ID, name: "web-1", names: ["web-1"], title: "SSH password login after repeated failures: root from 203.0.113.7", rule_id: "openlog.ssh-success-after-failures", since: ago(2 * HOUR) })] : []),
    item({ kind: "check", id: CHECK_IDS.down, name: "Catalog API", reason: "connection refused", since: ago(38 * MIN) }),
    item({ kind: "disk", severity: "critical", id: HOST_IDS.db, host_id: HOST_IDS.db, name: "db-1", mountpoint: "/var/lib/postgresql", value: 0.92, full_at: formatTs(now + 2 * DAY + 3 * HOUR) }),
    ...(admin ? [item({ kind: "finding", severity: "warning", id: MOCK_FINDING_IDS.hostile, name: "web-1", title: "Unexpected use of sudo: bob as root", rule_id: "openlog.sudo-new-user", since: ago(6 * HOUR), due_at: formatTs(now + 30 * MIN) })] : []),
    item({ kind: "job", severity: "warning", id: MONITOR_IDS.late, name: "Invoice sync", reason: "late", since: ago(5 * HOUR) }),
    item({ kind: "slo", severity: "warning", id: SLO_IDS.availability, name: "Checkout availability", value: 0.82 }),
    item({ kind: "incident", severity: "warning", id: MOCK_ALERT_IDS.incidents.disk, name: "db-1", since: ago(3 * HOUR), taken: true, taken_by: "grace@example.com", incident: incidentOf({ rule_name: "High memory usage", subject: "db-1", state: "acknowledged", value: 0.91, measure: { metric: "system.memory.utilization", aggregation: "avg", operator: "gt", unit: "percent" }, opened_at: ago(3 * HOUR) }) }),
  ];

  const change = (x: Partial<Overview["changes"]["items"][number]>): Overview["changes"]["items"][number] => ({
    kind: "inventory", at: "", name: "", host_id: "", host_count: 1, environment: "", service_namespace: "", version: "", previous_version: "", rollback: false, category: "", change_kind: "", count: 1, names: [],
    duration_seconds: 0, incident: null, ...x,
  });
  const changes = [
    change({ kind: "deployment", at: deployment.at, name: "frontend", environment: "prod", version: "1.9.4", previous_version: "1.9.3" }),
    change({ at: ago(4 * HOUR), name: "web-1", host_id: HOST_IDS.web, category: "package", change_kind: "changed", count: 12, names: ["curl", "nginx", "openssl"] }),
    change({ kind: "incident_ended", at: ago(9 * HOUR), name: "shop", duration_seconds: 480, incident: incidentOf({ id: MOCK_ALERT_IDS.incidents.old, rule_name: "Synthetic check failing", subject: "Catalog API", measure: null, state: "resolved", opened_at: ago(9 * HOUR + 8 * MIN), resolved_at: ago(9 * HOUR) }) }),
    change({ kind: "agent_update", at: ago(11 * HOUR), version: "0.1.185", previous_version: "0.1.184", count: 6 }),
    change({ at: ago(13 * HOUR), name: "web-1", host_id: HOST_IDS.web, category: "container", change_kind: "added", count: 2, names: ["shop-cache-1", "shop-web-3"] }),
    change({ kind: "host_new", at: ago(20 * HOUR), name: "worker-3", host_id: HOST_IDS.worker }),
    change({ at: ago(22 * HOUR), host_count: 5, category: "os", change_kind: "changed", count: 5, names: ["db-1", "web-1", "web-2"] }),
    change({ kind: "openlog_update", at: ago(23 * HOUR), version: "0.1.185", previous_version: "0.1.184" }),
  ].filter((c) => now - Date.parse(c.at) < span);

  const names = { web: [HOST_IDS.web, "web-1"], db: [HOST_IDS.db, "db-1"], worker: [HOST_IDS.worker, "worker-1"], build: ["build-1", "build-1"] } as const;
  const chart = (rows: [keyof typeof names, number, number][], restTop: number, scale = 1): OverviewFleetChart => {
    const rest = wave(times, restTop * 0.55, restTop * 0.1, 9);
    return {
      hosts: rows.map(([h, base, swing], k) => ({ host_id: names[h][0], host_name: names[h][1], values: wave(times, base * scale, swing * scale, k + base * 10).map(sig) })),
      rest_count: 9,
      rest_low: rest.map((v) => sig(v * 0.35 * scale)),
      rest_high: rest.map((v) => sig(v * 1.6 * scale)),
    };
  };
  const cpu = chart([["web", 0.52, 0.18], ["build", 0.41, 0.05], ["db", 0.33, 0.1]], 0.2);
  const spike = since(14 * MIN);
  if (!calm) cpu.hosts[0]!.values = cpu.hosts[0]!.values.map((v, i) => (spike[i]! >= 0 ? 0.94 : v));
  const disk = chart([["db", 0.9, 0], ["web", 0.61, 0], ["worker", 0.55, 0]], 0.42);
  disk.hosts.forEach((h, k) => (h.values = times.map((t) => sig((k === 0 ? 0.92 - ((now - t) / DAY) * 0.035 : k === 1 ? 0.61 : 0.55) + 0.001 * Math.sin(t / HOUR)))));

  const compared = (base: number, swing: number, seed: number, total: (v: number[]) => number, before = 0.93): NonNullable<Overview["applications"]["requests"]> => {
    const values = wave(times, base, swing, seed).map(sig);
    const previous = wave(times, base * before, swing * before, seed + 4).map(sig);
    return { value: sig(total(values)), previous: sig(total(previous)), values, previous_values: previous };
  };
  const mean = (v: number[]) => v.reduce((a, b) => a + b, 0) / v.length;
  const p95 = compared(190, 30, 2, mean, 0.97);
  const slow = since(20 * MIN);
  if (!calm) {
    p95.values = p95.values.map((v, i) => (slow[i]! >= 0 ? 480 : v));
    p95.value = 241;
  }
  const visits = compared(range === "1h" ? 5 : range === "24h" ? 52 : 430, range === "1h" ? 1 : range === "24h" ? 26 : 200, 3, (v) => Math.round(v.reduce((a, b) => a + b, 0)), 1.06);
  for (const list of [visits.values, visits.previous_values]) list.forEach((v, i) => (list[i] = Math.round(v!)));
  visits.values[visits.values.length - 1] = null;
  const service = (service_name: string, p95_ms: number, error_rate: number) => ({ service_name, service_namespace: "shop", environment: "prod", requests: 12_000, p95_ms, error_rate });
  const bars = (bad: number[]) => Array.from({ length: 30 }, (_, i) => (bad.includes(i) ? 0.4 : 1));
  const days = Array.from({ length: 30 }, (_, i) => new Date(now - (29 - i) * DAY).toISOString().slice(0, 10));
  const gaps: Overview["status"]["gaps"] = admin && (scenario === "busy" || scenario === "partial") ? [{ kind: "sensor_silent", name: "web-2", count: 1, since: ago(2 * HOUR) }] : [];

  const out: Overview = {
    range, from: formatTs(first), to: formatTs(now), generated_at: formatTs(now), step_seconds: step / 1000, times, unread: [], new: false,
    status: { state: "ok", total: 0, counts: [], gaps },
    first: { state: "empty", total: 0, items: [] },
    changes: { state: changes.length ? "ok" : "empty", total: changes.length, items: changes },
    anomalies: { state: "ok", total: calm ? 0 : 2, items: calm ? [] : anomalies, coverage: { watched: 214, learning: 12, learning_until: formatTs(now + 3 * DAY) } },
    machines: {
      state: "ok", running: 12, silent: 0, containers: 41, cpu, memory: chart([["db", 0.78, 0.04], ["build", 0.66, 0.08], ["worker", 0.58, 0.03]], 0.5), disk,
      network: chart([["web", 5.2, 2.4], ["db", 2.9, 1.1], ["build", 1.8, 0.5]], 0.9, 1_000_000),
      disks: [
        { host_id: HOST_IDS.db, host_name: "db-1", mountpoint: "/var/lib/postgresql", used: 0.92, full_at: formatTs(now + 2 * DAY + 3 * HOUR) },
        { host_id: "build-1", host_name: "build-1", mountpoint: "/", used: 0.81, full_at: formatTs(now + 19 * DAY) },
        { host_id: HOST_IDS.web, host_name: "web-1", mountpoint: "/", used: 0.61, full_at: null },
        { host_id: HOST_IDS.worker, host_name: "worker-1", mountpoint: "/", used: 0.55, full_at: null },
      ],
    },
    applications: {
      state: "ok", services: 9, requests: compared(1240, 380, 1, mean), error_rate: compared(0.008, 0.002, 5, mean, 1.02), p95_ms: p95, visits,
      slowest: [service("frontend", calm ? 192 : 480, 0.021), service("checkout", 310, 0.004), service("catalog", 96, 0)],
      failing: [service("frontend", 480, 0.021), service("checkout", 310, 0.004)],
      new_errors: 2,
      new_error_groups: [
        { group_id: "9f3c2a71d4b84e0f", service_name: "frontend", service_namespace: "shop", environment: "prod", error_type: "TimeoutError", message: "payment gateway did not answer in 3000 ms", first_seen: ago(19 * MIN), count: 214 },
        { group_id: "1b7c2a71d4b84e0f", service_name: "checkout", service_namespace: "shop", environment: "prod", error_type: "PaymentDeclined", message: "card was declined", first_seen: ago(5 * HOUR), count: 9 },
      ],
    },
    checks: {
      state: "ok", synthetics_total: 8, synthetics_failing: calm ? 0 : 1,
      synthetics: [
        { id: CHECK_IDS.down, name: "Catalog API", passing: calm, uptime: 0.962, bars: bars(calm ? [7] : [7, 29]) },
        { id: CHECK_IDS.up, name: "Checkout health", passing: true, uptime: 0.9993, bars: bars([]) },
        { id: "c3", name: "DNS example.com", passing: true, uptime: 1, bars: bars([]) },
      ],
      jobs_total: 5, jobs_failing: calm ? 0 : 1,
      jobs: [
        { id: MONITOR_IDS.late, name: "Invoice sync", status: calm ? "ok" : "late", last_at: ago(29 * HOUR) },
        { id: MONITOR_IDS.ok, name: "Nightly backup", status: "ok", last_at: ago(7 * HOUR) },
      ],
      slos_total: 2,
      slos: [
        { id: SLO_IDS.availability, name: "Checkout availability", objective: 99.9, used: calm ? 0.31 : 0.82, met: true },
        { id: SLO_IDS.latency, name: "Catalog latency", objective: 99, used: 0.12, met: true },
      ],
      backup: admin ? { last_success_at: ago(9 * HOUR), tested_at: ago(3 * DAY), problem: "" } : null,
    },
  };
  if (admin)
    out.security = {
      state: "ok", critical: calm ? 0 : 1, high: 3, overdue: calm ? 0 : 1, due_soon: calm ? 0 : 1, attacks: calm ? 0 : 1, hosts: 12, without_sensor: calm ? 0 : 1, silent_sensors: gaps.length, silent_names: gaps.length ? ["web-2"] : [],
      days, opened: days.map((_, i) => (i * 7) % 5 === 0 ? 3 : (i * 3) % 4 === 1 ? 1 : 0), fixed: days.map((_, i) => ((i * 5) % 7 === 2 ? 4 : i % 6 === 0 ? 1 : 0)),
    };
  if (!calm) {
    const open = items.filter((x) => !x.taken);
    const counts = new Map<string, number>();
    for (const x of open) counts.set(x.kind, (counts.get(x.kind) ?? 0) + x.count);
    out.status = { state: "attention", total: open.length, counts: [...counts].map(([kind, count]) => ({ kind, count })), gaps };
    out.first = { state: "ok", total: items.length, items };
  }
  if (scenario === "partial") out.status.state = gaps.length ? "partial" : "ok";
  if (scenario === "failed") {
    out.unread = ["services", "traffic", "disks", "network"];
    out.status = { ...out.status, state: "partial", gaps: [{ kind: "unread", name: "disks", count: 1, since: null }] };
    out.applications = { ...out.applications, state: "failed" };
    out.machines = { ...out.machines, network: null, disks: [] };
  }
  if (scenario === "new" || scenario === "bare") {
    const none = { services: 0, requests: null, error_rate: null, p95_ms: null, visits: null, slowest: [], failing: [], new_errors: 0, new_error_groups: [] };
    out.applications = { state: "empty", ...none };
    out.checks = { state: "empty", synthetics_total: 0, synthetics_failing: 0, synthetics: [], jobs_total: 0, jobs_failing: 0, jobs: [], slos_total: 0, slos: [], backup: null };
    if (out.security) out.security = { ...out.security, state: "empty" };
    delete out.anomalies;
  }
  if (scenario === "new") {
    out.new = true;
    out.status.state = "new";
    out.changes = { state: "empty", total: 0, items: [] };
    out.machines = { state: "empty", running: 0, silent: 0, containers: null, cpu: null, memory: null, disk: null, network: null, disks: [] };
  }
  return out;
}

const API = "*/api/v1";

function authed(resolver: (admin: boolean, info: Parameters<HttpResponseResolver>[0]) => Response | Promise<Response>): HttpResponseResolver {
  return (info) => {
    const ctx = authenticate(info.request);
    if (ctx instanceof Response) return ctx;
    return resolver(ctx.role === "owner" || ctx.role === "admin", info);
  };
}

function scenario(): OverviewScenario {
  try {
    return (localStorage.getItem("openlog.mock.overview") as OverviewScenario | null) ?? overviewMock.scenario;
  } catch {
    return overviewMock.scenario;
  }
}

export const overviewHandlers = [
  http.get(`${API}/overview`, authed((admin, { request }) => {
    const range = new URL(request.url).searchParams.get("range") ?? "24h";
    if (!(range in RANGES)) return HttpResponse.json({ error: { code: "invalid_argument", message: "range must be one of 1h, 24h, 7d" } }, { status: 400 });
    return HttpResponse.json(overviewOf(range as keyof typeof RANGES, scenario(), admin));
  })),
  http.get(`${API}/users/me/overview`, authed(() => HttpResponse.json(overviewMock.layout))),
  http.put(`${API}/users/me/overview`, authed(async (_, { request }) => {
    overviewMock.layout = (await request.json()) as OverviewLayout;
    overviewMock.puts.push(overviewMock.layout);
    return HttpResponse.json(overviewMock.layout);
  })),
];
