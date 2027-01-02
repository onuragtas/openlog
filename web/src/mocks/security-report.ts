// MSW handler of the security report (internal/api/security_report.go, docs/contracts/security.md §17, D-195). It is made of what the other mocks hold.
import { http, HttpResponse } from "msw";
import type { SecurityFinding, SecurityFixTimes, SecurityReport, SecuritySeverity } from "@/api/security";
import { mockUser } from "./account";
import { mockBlocking } from "./blocking";
import { formatTs } from "./fixtures";
import { admin, fail, mockCompliance, mockExceptions, mockFindings, row } from "./security";
import { attack } from "./security-attacks";
import { coverage, mockOperations } from "./security-operations";

const DAY = 86_400;
const SEVERITIES: SecuritySeverity[] = ["critical", "high", "medium", "low", "info"];
const TARGETS: Record<string, number> = { critical: 1, high: 7, medium: 30, low: 90 };

function report(days: number): SecurityReport {
  const now = Date.now();
  const open = mockFindings()
    .filter((f) => f.status === "open" || f.status === "acknowledged")
    .sort((a, b) => SEVERITIES.indexOf(a.severity) - SEVERITIES.indexOf(b.severity));
  const overdue = open.filter((f) => f.overdue);
  const count = (list: { severity: string }[]) => Object.fromEntries(SEVERITIES.map((s) => [s, list.filter((x) => x.severity === s).length]));
  const more = days / 30; // a longer period has more in it
  const times = (severity: SecuritySeverity, fixed: number, median: number | null, inTime: number, handled: number): SecurityFixTimes => ({
    severity, fix_days: TARGETS[severity] ?? null, opened: fixed + handled + open.filter((f) => f.severity === severity).length, closed: fixed + handled, fixed, fixed_median_seconds: median, fixed_with_target: TARGETS[severity] ? fixed : 0,
    fixed_in_time: inTime, handled, handled_median_seconds: handled ? 3 * 3600 : null, open: open.filter((f) => f.severity === severity).length, overdue: overdue.filter((f) => f.severity === severity).length,
  });
  const by_severity = [times("critical", 2 * more, 20 * 3600, 2 * more - 1, 3), times("high", 9 * more, 3.5 * DAY, 7 * more, 4), times("medium", 14 * more, 12 * DAY, 14 * more, 0), times("low", 0, null, 0, 0), times("info", 1, 40 * 60, 0, 0)];
  const sum = (k: "opened" | "closed" | "fixed" | "fixed_with_target" | "fixed_in_time" | "handled" | "open" | "overdue") => by_severity.reduce((n, x) => n + x[k], 0);
  const { findings: _f, timeline: _t, ...a } = attack();
  const patterns = mockOperations().patterns.filter((x) => !x.ended_at);
  const blocks = mockBlocking().blocks.filter((b) => !b.ended_at);
  const c = coverage();
  const compliance = mockCompliance();
  return {
    generated_at: formatTs(now), from: formatTs(now - days * DAY * 1000), to: formatTs(now), days, organization: "Default", generated_by: { email: mockUser().email, api_key_name: "" },
    findings: {
      by_status: Object.fromEntries(["open", "acknowledged", "accepted", "resolved"].map((s) => [s, mockFindings().filter((f) => f.status === s).length])),
      by_severity: count(open), worst: open.slice(0, 2).map((f) => row(f) as unknown as SecurityFinding), overdue_total: overdue.length, overdue: overdue.map((f) => row(f) as unknown as SecurityFinding),
    },
    fix_times: {
      by_severity,
      total: {
        fix_days: null, opened: sum("opened"), closed: sum("closed"), fixed: sum("fixed"), fixed_median_seconds: 6.2 * DAY, fixed_with_target: sum("fixed_with_target"), fixed_in_time: sum("fixed_in_time"), handled: sum("handled"),
        handled_median_seconds: 3 * 3600, open: sum("open"), overdue: sum("overdue"),
      },
    },
    attacks: { total: 1, open: a.status === "resolved" ? 0 : 1, by_severity: count([a]), items: [a] },
    exceptions: { total: mockExceptions().length, items: mockExceptions() },
    exception_patterns: { total: patterns.length, items: patterns },
    blocks: { total: blocks.length, items: blocks },
    compliance: {
      frameworks: compliance.frameworks.map((f) => {
        const n = (s: string) => f.controls.filter((x) => x.status === s).length;
        return { id: f.id, name: f.name, total: f.total, open_findings: n("open_findings"), no_open_findings: n("no_open_findings"), not_monitored: f.total - n("open_findings") - n("no_open_findings") };
      }),
      unmapped_open: compliance.unmapped_open,
    },
    coverage: { areas: c.areas, hosts: c.hosts.length, hosts_fully_seen: c.hosts.filter((h) => h.missing === 0).length, rules: c.rules.length, rules_on: c.rules.filter((x) => x.state === "on").length },
    backup: { last_success_at: formatTs(now - 5 * 3600_000), tested_at: formatTs(now - 3 * DAY * 1000), problem: "" },
  };
}

export const securityReportHandlers = [
  http.get("/api/v1/security/report", admin(({ request }) => {
    const days = Number(new URL(request.url).searchParams.get("days") ?? 30);
    return [30, 90, 365].includes(days) ? HttpResponse.json(report(days)) : fail("invalid_argument", "days must be 30, 90 or 365");
  })),
];
