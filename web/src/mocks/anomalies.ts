// MSW handlers for sudden changes (docs/contracts/alerting.md §8): a bad deployment that slowed a service, raised its errors and the CPU under it,
// a site whose visitors fell and came back, and a level that stayed.
import { http, HttpResponse } from "msw";
import type { Anomaly, AnomalyDetail, AnomalySettings, AnomalySettingsInput } from "@/api/anomalies";
import type { Role } from "@/api/roles";
import { authenticate } from "./account";
import { MOCK_ALERT_IDS } from "./alerts";
import { formatTs, HOST_IDS } from "./fixtures";

const MIN = 60_000;
const RANK: Record<Role, number> = { viewer: 1, member: 2, admin: 3, owner: 4 };
const id = (n: number) => `a0000000-0000-4000-8000-${String(n).padStart(12, "0")}`;
export const MOCK_ANOMALY_IDS = { slow: id(1), errors: id(2), cpu: id(3), visitors: id(4), logs: id(5) };

const fail = (status: number, code: string, message: string) => HttpResponse.json({ error: { code, message } }, { status });

interface State {
  list: (Anomaly & { why: string[] })[];
  settings: AnomalySettings;
}

function seed(): State {
  const now = Math.floor(Date.now() / (5 * MIN)) * 5 * MIN;
  const ago = (m: number) => formatTs(now - m * MIN);
  const base = { state: "active" as const, severity: "warning" as const, last_seen_at: ago(2), ended_at: null, end_reason: null, incident_id: null, expected: false, deployment: null, related: [] as string[] } satisfies Partial<Anomaly>;
  const deployment = { service: "checkout", version: "1.4.2", previous_version: "1.4.1", at: ago(48) };
  const checkout = { type: "service", id: "checkout", name: "checkout", environment: "production" } as const;
  return {
    list: [
      { ...base, id: id(1), area: "service", subject: checkout, signal: "response_time", direction: "up", value: 1240, normal_low: 120, normal_high: 410, ratio: 5.2, unit: "ms", started_at: ago(45), deployment,
        incident_id: MOCK_ALERT_IDS.incidents.cpu, related: [id(2), id(3)], why: ["season_weekly", "sudden", "after_deployment", "began_first"] },
      { ...base, id: id(2), area: "service", subject: checkout, signal: "error_rate", direction: "up", severity: "critical", value: 23.4, normal_low: 0, normal_high: 5.6, ratio: 39, unit: "percent", started_at: ago(40), deployment,
        incident_id: MOCK_ALERT_IDS.incidents.cpu, related: [id(1), id(3)], why: ["season_weekly", "sudden", "busy", "after_deployment"] },
      { ...base, id: id(3), area: "host", subject: { type: "host", id: HOST_IDS.web, name: "web-1", environment: "" }, signal: "cpu", direction: "up", value: 94, normal_low: 0, normal_high: 52, ratio: 3.5, unit: "percent",
        started_at: ago(40), deployment, incident_id: MOCK_ALERT_IDS.incidents.cpu, related: [id(1), id(2)], why: ["season_daily", "sudden", "after_deployment"] },
      { ...base, id: id(4), area: "web", subject: { type: "site", id: "shop-web", name: "shop-web", environment: "production" }, signal: "visitors", direction: "down", state: "ended", severity: "critical", value: 212,
        normal_low: 96, normal_high: 420, ratio: 0.1, unit: "count", started_at: ago(26 * 60), last_seen_at: ago(25 * 60), ended_at: ago(25 * 60 - 15), end_reason: "recovered", why: ["season_weekly", "sudden", "busy"] },
      { ...base, id: id(5), area: "log", subject: { type: "program", id: "nginx", name: "nginx", environment: "" }, signal: "log_lines", direction: "up", state: "ended", value: 5200, normal_low: 20, normal_high: 1900,
        ratio: 8.4, unit: "per_minute", started_at: ago(4 * 1440), last_seen_at: ago(2 * 1440), ended_at: ago(2 * 1440), end_reason: "new_level", why: ["season_daily", "sudden"] },
    ],
    settings: {
      enabled: true, areas: ["service", "web", "host", "log"], sensitivity: "normal", notify: "all", updated_at: null, updated_by_email: "",
      muted: [{ subject: { type: "host", id: HOST_IDS.worker, name: "worker-1", environment: "" }, signal: "cpu", created_at: ago(9 * 1440), created_by_email: "grace@example.com" }],
    },
  };
}

let db = seed();

export function resetMockAnomalies(): void {
  db = seed();
}

/** A day-shaped curve that leaves its range when the change began. */
function detail(a: State["list"][number]): AnomalyDetail {
  const started = Date.parse(a.started_at), step = 5 * MIN;
  const until = a.ended_at ? Date.parse(a.ended_at) + 2 * 60 * MIN : Date.now();
  const mid = a.ratio > 0 ? a.value / a.ratio : a.normal_high / 2;
  const series: AnomalyDetail["series"] = [];
  for (let t = Math.max(started - 6 * 60 * MIN, until - 3 * 1440 * MIN), i = 0; t < until; t += step, i++) {
    const wave = 1 + 0.12 * Math.sin(i / 11);
    const out = t >= started && (!a.ended_at || t < Date.parse(a.ended_at));
    const peak = a.direction === "down" ? a.normal_low * 0.2 : Math.max(a.value, a.normal_high * 1.3);
    series.push({
      t: formatTs(t),
      value: i === 20 ? null : (out ? peak : mid * wave) * (1 + 0.06 * Math.sin(i * 1.7)),
      normal_low: a.normal_low * wave,
      normal_high: a.normal_high * wave,
    });
  }
  const { why, ...rest } = a;
  return { ...rest, series, step_seconds: 300, why, related_anomalies: a.related.flatMap((r) => db.list.filter((x) => x.id === r)) };
}

const end = (a: Anomaly) => {
  if (a.state === "active") Object.assign(a, { state: "ended", ended_at: formatTs(Date.now()), end_reason: "expected" });
  a.expected = true;
};

export const anomalyHandlers = [
  http.get("*/api/v1/anomalies", ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const q = new URL(request.url).searchParams;
    const state = q.get("state") ?? "active", area = q.get("area"), limit = Number(q.get("limit") ?? 50), offset = Number(q.get("offset") ?? 0);
    const all = db.list.filter((a) => (state === "all" || a.state === state) && (!area || a.area === area));
    return HttpResponse.json({
      anomalies: all.slice(offset, offset + limit),
      total: all.length,
      has_more: offset + limit < all.length,
      coverage: db.settings.enabled
        ? { watched: 42, learning: 3, learning_until: formatTs(Date.now() + 9 * 60 * MIN), skipped: 0, state: "ok", checked_at: formatTs(Date.now() - 3 * MIN) }
        : { watched: 0, learning: 0, learning_until: null, skipped: 0, state: "off", checked_at: null },
    });
  }),
  http.get("*/api/v1/anomalies/settings", ({ request }) => {
    const ctx = authenticate(request);
    return ctx instanceof Response ? ctx : HttpResponse.json(db.settings);
  }),
  http.put("*/api/v1/anomalies/settings", async ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    if (RANK[ctx.role] < RANK.admin) return fail(403, "permission_denied", "requires role admin");
    const input = (await request.json()) as AnomalySettingsInput;
    const same = (a: { subject: { type: string; id: string; environment?: string }; signal: string | null }) => JSON.stringify([a.subject.type, a.subject.id, a.subject.environment ?? "", a.signal]);
    db.settings = { ...db.settings, ...input, muted: db.settings.muted.filter((m) => input.muted.some((x) => same(x) === same(m))), updated_at: formatTs(Date.now()), updated_by_email: "admin@openlog.local" };
    return HttpResponse.json(db.settings);
  }),
  http.get("*/api/v1/anomalies/:id", ({ request, params }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const a = db.list.find((x) => x.id === params.id);
    return a ? HttpResponse.json(detail(a)) : fail(404, "not_found", "no such anomaly");
  }),
  http.post("*/api/v1/anomalies/:id/expected", async ({ request, params }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    if (RANK[ctx.role] < RANK.member) return fail(403, "permission_denied", "requires role member");
    const a = db.list.find((x) => x.id === params.id);
    if (!a) return fail(404, "not_found", "no such anomaly");
    const { scope } = (await request.json()) as { scope: string };
    end(a);
    if (scope !== "once") {
      const signal = scope === "signal" ? a.signal : null;
      db.list.filter((x) => x.subject.id === a.subject.id && x.subject.type === a.subject.type && (!signal || x.signal === signal)).forEach(end);
      db.settings.muted.push({ subject: a.subject, signal, created_at: formatTs(Date.now()), created_by_email: "admin@openlog.local" });
    }
    return HttpResponse.json(a);
  }),
];
