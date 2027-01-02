// What the lines of the start page say and where they lead (docs/contracts/api.md "Overview", D-205). The phone says the same
// (mobile/lib/src/overview.dart).
import type { TFunction } from "i18next";
import type { Overview, OverviewChange, OverviewItem, OverviewLayout, OverviewRange } from "@/api/overview";
import { formatNumber, formatPercent, formatValue } from "@/lib/format";
import { incidentTitle } from "@/lib/incidents";
import { findingTitle } from "@/lib/rule-text";

export const OVERVIEW_RANGES: readonly OverviewRange[] = ["1h", "24h", "7d"];
export const OVERVIEW_SECTIONS = ["first", "changes", "anomalies", "machines", "applications", "security", "checks"] as const;
export type OverviewSection = (typeof OVERVIEW_SECTIONS)[number];
export const isOverviewSection = (s: string): s is OverviewSection => (OVERVIEW_SECTIONS as readonly string[]).includes(s);

/** The range of the address; another page's 15 minutes or a custom range has no counterpart here. */
export const overviewRange = (v: unknown): OverviewRange => (OVERVIEW_RANGES.includes(v as OverviewRange) ? (v as OverviewRange) : "24h");

/** Where a line leads. */
export interface Target {
  to: string;
  params?: Record<string, string>;
  search?: Record<string, unknown>;
}

export const parseTs = (s: string): number => Date.parse(s.replace(/(\.\d{3})\d+/, "$1"));

const MINUTE = 60_000;

/** "18 min", "3 h", "2 days": how long something takes or is ago. */
export function shortTime(ms: number, t: TFunction): string {
  const m = Math.floor(Math.max(0, ms) / MINUTE);
  if (m < 1) return t("overview.time.now");
  if (m < 60) return t("overview.time.minutes", { n: m });
  if (m < 48 * 60) return t("overview.time.hours", { n: Math.round(m / 60) });
  return t("overview.time.days", { count: Math.round(m / 1440) });
}

/** The time of day, with the date when it was not today. */
export function clock(ms: number, now: number, locale: string): string {
  const today = new Date(ms).toDateString() === new Date(now).toDateString();
  return new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit", hour12: false, ...(today ? {} : { day: "numeric", month: "short" }) }).format(ms);
}

export const list = (names: readonly string[], locale: string) => new Intl.ListFormat(locale, { type: "conjunction" }).format(names);

function someOf(names: readonly string[], count: number, t: TFunction, locale: string): string {
  const shown = names.slice(0, 3);
  if (shown.length === 0) return "";
  return count > shown.length ? t("overview.first.more", { names: shown.join(", "), count: count - shown.length }) : list(shown, locale);
}

export interface Line {
  title: string;
  detail: string;
  target: Target;
}

const SIGNALS = ["response_time", "requests", "error_rate", "visitors", "page_views", "page_load", "browser_errors", "cpu", "memory", "disk", "network_in", "network_out", "log_lines", "log_errors"] as const;

export function signalName(signal: string, t: TFunction): string {
  return (SIGNALS as readonly string[]).includes(signal) ? t(`overview.anomalies.signals.${signal as (typeof SIGNALS)[number]}`) : signal;
}

export function signalValue(v: number | null, unit: string, t: TFunction, locale: string): string {
  if (v === null) return "–";
  switch (unit) {
    case "ms":
      return formatValue(v, "ms", locale);
    case "percent":
      return formatPercent(v / 100, locale, 1);
    case "bytes_per_second":
      return formatValue(v, "bytesPerSec", locale);
    case "per_minute":
      return t("overview.anomalies.perMinute", { value: formatNumber(v, locale) });
    default:
      return formatNumber(v, locale);
  }
}

type Anomaly = NonNullable<OverviewItem["anomaly"]>;

/** How far from the normal: "2.4 times" upwards, "78 % below" downwards. */
export function anomalyTitle(a: Anomaly, t: TFunction, locale: string): string {
  const name = a.subject.name;
  const signal = signalName(a.signal, t);
  if (a.ratio === null) return `${name}: ${signal}`;
  return a.direction === "down"
    ? t("overview.first.anomalyDown", { name, signal, share: formatPercent(1 - a.ratio, locale) })
    : t("overview.first.anomalyUp", { name, signal, ratio: new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(a.ratio) });
}

export function anomalyBadge(a: Anomaly, t: TFunction, locale: string): string {
  if (a.state === "ended") return t("overview.anomalies.over");
  if (a.ratio === null) return signalName(a.signal, t);
  return a.direction === "down"
    ? t("overview.anomalies.down", { share: formatPercent(1 - a.ratio, locale) })
    : t("overview.anomalies.up", { ratio: new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(a.ratio) });
}

function dueText(item: OverviewItem, now: number, t: TFunction): string {
  if (item.overdue) return t("overview.first.due.overdue");
  if (!item.due_at) return "";
  const due = parseTs(item.due_at);
  if (new Date(due).toDateString() === new Date(now).toDateString()) return t("overview.first.due.today");
  return due - now < 36 * 60 * MINUTE ? t("overview.first.due.tomorrow") : "";
}

/** A line of "first these". */
export function itemLine(item: OverviewItem, now: number, t: TFunction, locale: string): Line {
  const many = item.count > 1;
  const names = someOf(item.names, item.count, t, locale);
  const details: string[] = [];
  const since = item.since ? parseTs(item.since) : undefined;
  const done = (title: string, target: Target): Line => {
    if (item.deployment && since !== undefined) {
      const d = item.deployment;
      details.push(t("overview.first.after", { time: shortTime(since - parseTs(d.at), t), service: d.service, version: d.version }));
    }
    if (item.taken) details.push(item.taken_by ? t("overview.first.takenBy", { name: item.taken_by }) : t("overview.first.taken"));
    return { title, detail: details.filter(Boolean).join(" · "), target };
  };
  const full = item.full_at ? t("overview.first.full", { time: shortTime(parseTs(item.full_at) - now, t) }) : "";
  const began = since !== undefined ? t("overview.first.since", { time: clock(since, now, locale) }) : "";

  switch (item.kind) {
    case "incident": {
      if (many) {
        details.push(names, began);
        return done(t("overview.first.incidents", { count: item.count, name: item.incident?.rule_name ?? "" }), { to: "/alerts/incidents" });
      }
      details.push(began, full);
      return done(item.incident ? incidentTitle(item.incident, t, locale) : item.name, { to: "/alerts/incidents/$incidentId", params: { incidentId: item.id } });
    }
    case "anomaly":
      if (many || !item.anomaly) {
        details.push(names);
        return done(t("overview.first.anomalies", { count: item.count }), { to: "/anomalies" });
      }
      details.push(began);
      return done(anomalyTitle(item.anomaly, t, locale), { to: "/anomalies/$id", params: { id: item.id } });
    case "attack":
      details.push(many ? names : began);
      return many
        ? done(t("overview.first.attacks", { count: item.count }), { to: "/security/attacks" })
        : done(t("overview.first.attack", { name: item.name, title: findingTitle(item, locale) }), { to: "/security/attacks/$id", params: { id: item.id } });
    case "finding":
      if (many) {
        details.push(names, item.overdue ? dueText(item, now, t) : "");
        return done(t("overview.first.findings", { count: item.count }), { to: "/security/findings" });
      }
      details.push(item.name, dueText(item, now, t));
      return done(findingTitle(item, locale), { to: "/security/findings/$id", params: { id: item.id } });
    case "host_silent":
      details.push(many ? names : began);
      return many ? done(t("overview.first.hostsSilent", { count: item.count }), hostsBy("last_seen", "asc")) : done(t("overview.first.hostSilent", { name: item.name }), hostTarget(item.id));
    case "disk":
      details.push(many ? names : "", full);
      return many
        ? done(t("overview.first.disks", { count: item.count }), hostsBy("disk"))
        : done(t("overview.first.disk", { name: item.name, mount: item.mountpoint, used: formatPercent(item.value, locale) }), hostTarget(item.id));
    case "check":
      details.push(many ? names : item.reason);
      return many
        ? done(t("overview.first.checks", { count: item.count }), { to: "/synthetics" })
        : done(t("overview.first.check", { name: item.name }), { to: "/synthetics/$checkId", params: { checkId: item.id } });
    case "job":
      details.push(many ? names : began);
      return many
        ? done(t("overview.first.jobs", { count: item.count }), { to: "/jobs" })
        : done(t(`overview.first.job.${item.reason === "failed" ? "failed" : "late"}`, { name: item.name }), { to: "/jobs/$monitorId", params: { monitorId: item.id } });
    case "backup":
      details.push(began);
      return done(t(`overview.first.backup.${item.reason === "restore_test" ? "restore_test" : "late"}`), { to: "/settings/server" });
    case "slo":
      details.push(names);
      return many
        ? done(t("overview.first.slos", { count: item.count }), { to: "/slos" })
        : done(t("overview.first.slo", { name: item.name, used: formatPercent(item.value, locale) }), { to: "/slos/$sloId", params: { sloId: item.id } });
    default: // a kind of a newer server
      return done(item.title || item.name || item.kind, { to: "/alerts/incidents" });
  }
}

export const hostTarget = (hostId: string, tab?: string): Target => ({ to: "/hosts/$hostId", params: { hostId }, search: tab ? { tab } : {} });
/** The hosts list in an order of its own (lib/list.ts). */
export const hostsBy = (sort: string, dir = "desc"): Target => ({ to: "/hosts", search: { list: `hosts~${sort}~${dir}~50~0` } });
export const serviceTarget = (s: { service_name?: string; service_namespace: string; environment: string }, name = s.service_name ?? "", tab?: string): Target => ({
  to: "/apm/services/$service",
  params: { service: name },
  search: { ns: s.service_namespace || undefined, env: s.environment || undefined, tab },
});

const SERVICE_UNITS = ["systemd_unit", "windows_service", "launchd_service"];

/** A line of "what changed". */
export function changeLine(c: OverviewChange, t: TFunction, locale: string): Line {
  const names = someOf(c.names, c.host_count > 1 ? c.host_count : c.count, t, locale);
  switch (c.kind) {
    case "deployment":
      return {
        title: t(c.rollback ? "overview.changes.rollback" : "overview.changes.deployment", { name: c.name, version: c.version }),
        detail: [c.previous_version && t("overview.changes.from", { version: c.previous_version }), c.environment].filter(Boolean).join(" · "),
        target: serviceTarget(c, c.name),
      };
    case "openlog_update":
      return { title: t("overview.changes.openlog", { version: c.version }), detail: c.previous_version ? t("overview.changes.from", { version: c.previous_version }) : "", target: { to: "/settings/server" } };
    case "agent_update":
      return { title: t("overview.changes.agents", { version: c.version }), detail: t("overview.changes.agentCount", { count: c.count }), target: { to: "/fleet" } };
    case "host_new":
      return { title: t("overview.changes.hostNew", { name: c.name }), detail: "", target: hostTarget(c.host_id) };
    case "host_gone":
      return { title: t("overview.changes.hostGone", { name: c.name }), detail: t("overview.changes.hostGoneHint"), target: hostTarget(c.host_id) };
    case "incident_ended":
      return {
        title: t("overview.changes.incident", { name: c.incident ? incidentTitle(c.incident, t, locale) : c.name }),
        detail: t("overview.changes.lasted", { time: shortTime(c.duration_seconds * 1000, t) }),
        target: c.incident ? { to: "/alerts/incidents/$incidentId", params: { incidentId: c.incident.id } } : { to: "/alerts/incidents" },
      };
    case "inventory": {
      const group = SERVICE_UNITS.includes(c.category) ? "service" : c.category === "package" || c.category === "container" || c.category === "user" || c.category === "listening_port" ? c.category : "other";
      const kind = c.change_kind === "added" || c.change_kind === "removed" ? c.change_kind : "changed";
      const what = t(`overview.changes.inventory.${group}.${kind}`, { count: c.count });
      return {
        title: `${c.host_count > 1 ? t("overview.changes.hosts", { count: c.host_count }) : c.name}: ${what}`,
        detail: names,
        target: c.host_count > 1 ? { to: "/hosts" } : hostTarget(c.host_id, "changes"),
      };
    }
    default:
      return { title: c.name || c.kind, detail: "", target: { to: "/hosts" } };
  }
}

const COUNTS = ["incident", "anomaly", "attack", "finding", "host_silent", "disk", "check", "job", "backup", "slo"] as const;
const PARTS = ["hosts", "incidents", "anomalies", "disks", "security", "checks", "jobs", "slos", "backup"] as const;

/** The sentence at the top: a headline, and what it is about. */
export function statusText(o: Overview, now: number, t: TFunction, locale: string): { headline: string; detail: string } {
  const s = o.status;
  const gaps: string[] = s.gaps.flatMap((g) => (g.kind === "sensor_silent" ? [t("overview.status.sensor", { count: g.count, name: g.name, time: g.since ? shortTime(now - parseTs(g.since), t) : "" })] : []));
  const unread = s.gaps.filter((g) => g.kind === "unread").map((g) => ((PARTS as readonly string[]).includes(g.name) ? t(`overview.status.parts.${g.name as (typeof PARTS)[number]}`) : g.name));
  if (unread.length > 0) gaps.push(t("overview.status.unread", { parts: list(unread, locale) }));
  switch (s.state) {
    case "attention": {
      const counts = s.counts.flatMap((c) => ((COUNTS as readonly string[]).includes(c.kind) ? [t(`overview.status.counts.${c.kind as (typeof COUNTS)[number]}`, { count: c.count })] : []));
      const rest = gaps.length > 0 ? "" : o.first.total > s.total ? t("overview.status.taken") : t("overview.status.rest");
      return { headline: t("overview.status.attention", { count: s.total }), detail: [`${counts.join(", ")}.`, rest, ...gaps].filter(Boolean).join(" ") };
    }
    case "partial":
      return { headline: t("overview.status.partial"), detail: gaps.join(" ") };
    case "new":
      return { headline: t("overview.status.new"), detail: [t("overview.status.newDetail"), ...gaps].join(" ") };
    default:
      return { headline: t("overview.status.ok"), detail: o.first.total > 0 ? t("overview.status.taken") : t("overview.status.okDetail") };
  }
}

// ---- layout ----

/** The sections to show, in order. One that the server does not send is left out, and so is a list with nothing in it: the sentence says so. */
export function shownSections(layout: OverviewLayout | undefined, o: Overview): OverviewSection[] {
  const order = layout?.order ?? [...OVERVIEW_SECTIONS];
  return order.filter(isOverviewSection).filter((s) => !layout?.hidden.includes(s) && !!o[s] && !((s === "first" || s === "changes") && o[s].state === "empty"));
}

/**
 * Two sections share a row. One that is alone in its row, because of the order or what is hidden, is as wide as the page, and so is one
 * that only says a sentence (`flat`): next to a tall one it would be an empty box.
 */
export function wideSections(sections: readonly OverviewSection[], flat: (s: OverviewSection) => boolean = () => false): Set<OverviewSection> {
  const wide = new Set<OverviewSection>();
  let open: OverviewSection | undefined;
  for (const s of sections) {
    if (s === "anomalies" || flat(s)) {
      wide.add(s);
      if (open) wide.add(open);
      open = undefined;
    } else open = open ? undefined : s;
  }
  if (open) wide.add(open);
  return wide;
}

/** Moves a section in the whole order. Entries this console does not know stay where they are. */
export function moveSection(layout: OverviewLayout, from: number, to: number): OverviewLayout {
  const order = [...layout.order];
  const [x] = order.splice(from, 1);
  if (x === undefined) return layout;
  order.splice(Math.max(0, Math.min(order.length, to)), 0, x);
  return { ...layout, order };
}

export const toggleSection = (layout: OverviewLayout, s: string): OverviewLayout => ({
  ...layout,
  hidden: layout.hidden.includes(s) ? layout.hidden.filter((x) => x !== s) : [...layout.hidden, s],
});

/**
 * Colors by name, so that a host has the same one in every chart. There are six; two hosts share one only when no chart shows both.
 */
export function assignColors(charts: readonly (readonly string[])[]): Map<string, number> {
  const out = new Map<string, number>();
  for (const chart of charts) {
    for (const id of chart) {
      if (out.has(id)) continue;
      const taken = new Set(charts.filter((c) => c.includes(id)).flatMap((c) => c.map((x) => out.get(x))));
      let slot = [1, 2, 3, 4, 5, 6].find((n) => !taken.has(n) && ![...out.values()].includes(n));
      slot ??= [1, 2, 3, 4, 5, 6].find((n) => !taken.has(n)) ?? 1;
      out.set(id, slot);
    }
  }
  return out;
}
