import { expect, it } from "vitest";
import type { AlertIncident } from "@/api/alerts";
import i18n from "@/i18n";
import { chartWindow, incidentRanges, incidentTitle } from "./incidents";

const inc = (i: Partial<AlertIncident>) =>
  ({ rule_name: "High CPU", summary: "system.cpu.utilization avg over 5m is 0.94 (> 0.9) on web-1", value: 0.94, threshold: 0.9, subject: "web-1", measure: { metric: "system.cpu.utilization", aggregation: "avg", operator: "gt", unit: "percent" }, ...i }) as AlertIncident;

it("says in the reader's language what happened where", () => {
  const en = i18n.getFixedT("en");
  const tr = i18n.getFixedT("tr");
  expect(incidentTitle(inc({}), en, "en")).toBe("web-1: CPU 94% (limit 90%)");
  expect(incidentTitle(inc({}), tr, "tr")).toBe("web-1: CPU %94 (sınır %90)");
  expect(incidentTitle(inc({ subject: "", value: 1, threshold: 5, measure: { metric: "queue.workers", aggregation: "min", operator: "lt", unit: "" } }), en, "en")).toBe("queue.workers 1 (at least 5)");
  expect(incidentTitle(inc({ subject: "api", value: 812, threshold: 500, measure: { metric: "p95_ms", aggregation: "", operator: "gt", unit: "ms" } }), en, "en")).toBe("api: p95 duration 812 ms (limit 500 ms)");
  // No value to compare: the host and the rule.
  expect(incidentTitle(inc({ measure: null, rule_name: "Host stopped reporting" }), en, "en")).toBe("web-1: Host stopped reporting");
  // An older server sends neither.
  expect(incidentTitle(inc({ measure: undefined, subject: undefined }), en, "en")).toBe("system.cpu.utilization avg over 5m is 0.94 (> 0.9) on web-1");
});

it("fills in the time of the links and of the chart", () => {
  const opened = Date.parse("2026-12-31T03:00:00Z");
  const min = 60_000;
  const ms = (r: { from: string; to: string }) => [(Number(r.from) - opened) / min, (Number(r.to) - opened) / min];
  const at = { opened_at: "2026-12-31T03:00:00.123456789Z", resolved_at: null };
  const late = incidentRanges({ opened_at: "2026-12-31T03:00:00Z" }, opened + 300 * min);
  expect(ms(late.around)).toEqual([-15, 15]);
  expect(ms(late.before)).toEqual([-24 * 60, 60]);
  // Nothing is asked about the future.
  expect(ms(incidentRanges({ opened_at: "2026-12-31T03:00:00Z" }, opened + 2 * min).around)).toEqual([-15, 2]);
  expect(chartWindow(at)).toEqual({ from: opened + 123 - 60 * min, to: null });
  expect(chartWindow({ ...at, resolved_at: "2026-12-31T04:00:00Z" }).to).toBe(opened + 75 * min);
});
