// What an incident page says and where it leads (docs/contracts/alerting.md "Incident titles", D-167).
import type { TFunction } from "i18next";
import type { AlertIncident } from "@/api/alerts";
import { ANOMALY_UNITS, anomalyNormal, anomalySignal, anomalyValue } from "@/lib/anomalies";
import { formatPercent, formatValue } from "@/lib/format";

const parse = (s: string) => Date.parse(s.replace(/(\.\d{3})\d+/, "$1"));

/** Metrics that have a name people use; the others are shown as they are called. */
const METRIC_NAMES = {
  "system.cpu.utilization": "cpu",
  "system.memory.utilization": "memory",
  "system.filesystem.utilization": "disk",
  error_rate: "errorRate",
  throughput: "throughput",
  apdex: "apdex",
  errors: "errors",
  avg_ms: "avg",
  p95_ms: "p95",
  p99_ms: "p99",
} as const;

/** A value of the incident in its unit; "–" without one. */
export function incidentValue(inc: Pick<AlertIncident, "measure" | "change">, v: number | null, locale: string): string {
  if (v === null) return "–";
  if (inc.change) {
    const u = ANOMALY_UNITS[inc.change.unit];
    return formatValue(v * u.factor, u.kind, locale);
  }
  if (inc.measure?.unit === "percent") return formatPercent(v, locale, 1);
  return inc.measure?.unit === "ms" ? formatValue(v, "ms", locale) : new Intl.NumberFormat(locale, { maximumFractionDigits: 4 }).format(v);
}

/** What was measured, by the name people use; undefined for a rule without a value. */
export function incidentMetric(inc: Pick<AlertIncident, "measure">, t: TFunction): string | undefined {
  const metric = inc.measure?.metric;
  const known = METRIC_NAMES[metric as keyof typeof METRIC_NAMES];
  return known ? t(`alerts.incident.metrics.${known}`) : metric;
}

/**
 * "web-1: CPU 94% (limit 90%)", with the value it opened with, as the notification says it. Without a compared value it names the
 * rule, and an older server sends no parts, so its own sentence has to do.
 */
export function incidentTitle(inc: AlertIncident, t: TFunction, locale: string): string {
  const c = inc.change;
  if (c && inc.value !== null) {
    const title = t("alerts.incident.changeTitle", { signal: anomalySignal(c.signal, t), value: anomalyValue(inc.value, c.unit, t, locale), normal: anomalyNormal(c, t, locale) });
    return inc.subject ? `${inc.subject}: ${title}` : title;
  }
  const m = inc.measure;
  if (m && inc.value !== null && inc.threshold !== null) {
    const title = t(m.operator === "lt" || m.operator === "lte" ? "alerts.incident.titleBelow" : "alerts.incident.title", {
      metric: incidentMetric(inc, t) ?? m.metric,
      value: incidentValue(inc, inc.value, locale),
      limit: incidentValue(inc, inc.threshold, locale),
    });
    return inc.subject ? `${inc.subject}: ${title}` : title;
  }
  if (inc.subject) return `${inc.subject}: ${inc.rule_name}`;
  return inc.summary || inc.rule_name;
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;

const custom = (from: number, to: number) => ({ range: undefined, from: String(from), to: String(to) });

/** The time ranges of the links: the logs around the moment it opened, and the changes of the day before it. */
export function incidentRanges(inc: Pick<AlertIncident, "opened_at">, now: number) {
  const opened = parse(inc.opened_at);
  return {
    around: custom(opened - 15 * MINUTE, Math.max(opened, Math.min(now, opened + 15 * MINUTE))),
    // The inventory is a snapshot now and then, so a change is often recorded some time after it was made.
    before: custom(opened - 24 * HOUR, Math.max(opened, Math.min(now, opened + HOUR))),
  };
}

/** What the chart shows: an hour before it opened until a while after it ended, or until now. The history is kept for 30 days. */
export function chartWindow(inc: Pick<AlertIncident, "opened_at" | "resolved_at">): { from: number; to: number | null } {
  const from = parse(inc.opened_at) - HOUR;
  const to = inc.resolved_at ? parse(inc.resolved_at) + 15 * MINUTE : null;
  return { from: to !== null ? Math.max(from, to - 30 * 24 * HOUR) : from, to };
}
