import { expect, it } from "vitest";
import i18n from "@/i18n";
import { overviewOf } from "@/mocks/overview";
import type { OverviewItem } from "@/api/overview";
import { assignColors, changeLine, itemLine, moveSection, OVERVIEW_SECTIONS, overviewRange, shortTime, shownSections, statusText, toggleSection, wideSections } from "./overview";
import { bandPath, linePath, niceMax } from "./mini-chart";

const en = i18n.getFixedT("en");
const tr = i18n.getFixedT("tr");

// mobile/test/overview_test.dart has the same values.
it("says how long ago in the shortest way", () => {
  const M = 60_000;
  expect([10_000, 18 * M, 59 * M, 90 * M, 47 * 60 * M, 50 * 60 * M].map((v) => shortTime(v, en))).toEqual(["now", "18 min", "59 min", "2 h", "47 h", "2 days"]);
});

it("says what each line is about in both languages and where it leads", () => {
  const data = overviewOf("24h", "busy", true);
  const now = Date.parse(data.generated_at.slice(0, 23) + "Z");
  const lines = data.first.items.map((x) => itemLine(x, now, en, "en"));
  expect(lines.map((l) => l.title)).toEqual([
    "frontend: response time is 2.4 times the normal",
    "web-1: CPU 94% (limit 90%)",
    "Attack on web-1: SSH password login after repeated failures: root from 203.0.113.7",
    "Check is failing: Catalog API",
    "db-1: /var/lib/postgresql is 92% full",
    "Unexpected use of sudo: bob as root",
    "Job has not reported: Invoice sync",
    "Checkout availability: 82% of the error budget is used",
    "db-1: memory 91% (limit 90%)",
  ]);
  expect(lines[0]!.detail).toContain("began 3 min after frontend 1.9.4 was deployed");
  expect(lines[4]!.detail).toBe("Full in 2 days at this rate");
  expect(lines[8]!.detail).toContain("grace@example.com is on it");
  expect(lines.map((l) => l.target.to)).toEqual(["/anomalies/$id", "/alerts/incidents/$incidentId", "/security/attacks/$id", "/synthetics/$checkId", "/hosts/$hostId", "/security/findings/$id", "/jobs/$monitorId", "/slos/$sloId", "/alerts/incidents/$incidentId"]);
  expect(itemLine(data.first.items[0]!, now, tr, "tr").title).toBe("frontend: cevap süresi normalin 2,4 katı");
  expect(changeLine(data.changes.items[1]!, tr, "tr")).toMatchObject({ title: "web-1: 12 paket güncellendi", detail: "curl, nginx, openssl ve 9 tane daha", target: { search: { tab: "changes" } } });
});

it("counts a line that stands for many, and does not stop at a kind it does not know", () => {
  const base = overviewOf("24h", "busy", true).first.items[3]!;
  const many: OverviewItem = { ...base, kind: "finding", id: "", count: 300, names: ["web-1", "web-2", "web-3", "web-4"], reason: "" };
  expect(itemLine(many, 0, en, "en")).toMatchObject({ title: "300 findings are critical or due", detail: "web-1, web-2, web-3 and 297 more", target: { to: "/security/findings" } });
  expect(itemLine({ ...base, kind: "weather", title: "Rain" }, 0, en, "en").title).toBe("Rain");
});

it("is calm when all is well and honest when something is not known", () => {
  const text = (s: Parameters<typeof overviewOf>[1], admin = true) => {
    const d = overviewOf("24h", s, admin);
    return statusText(d, Date.parse(d.generated_at.slice(0, 23) + "Z"), en, "en");
  };
  expect(text("calm")).toEqual({ headline: "Everything is fine", detail: "No open incidents, nothing failing, nothing overdue." });
  expect(text("partial")).toEqual({ headline: "Nothing needs you, but not everything is known", detail: "The security sensor of web-2 has been silent for 2 h." });
  expect(text("failed").detail).toBe("Could not be read just now: disks.");
  expect(text("busy").headline).toBe("8 things need you");
  expect(text("busy", false).detail).not.toMatch(/finding|attack|sensor/);
  expect(text("new").headline).toBe("No data yet");
});

it("orders the sections, leaves out what has nothing to show and widens what stands alone", () => {
  const all = overviewOf("24h", "busy", true);
  const layout = { order: ["weather", ...OVERVIEW_SECTIONS], hidden: [] as string[] };
  expect(shownSections(layout, all)).toEqual([...OVERVIEW_SECTIONS]);
  expect(shownSections(undefined, overviewOf("24h", "busy", false))).not.toContain("security");
  expect(shownSections(undefined, overviewOf("24h", "calm", true))).not.toContain("first");
  const moved = moveSection(toggleSection(layout, "checks"), 7, 1);
  expect(moved).toEqual({ order: ["weather", "checks", "first", "changes", "anomalies", "machines", "applications", "security"], hidden: ["checks"] });
  expect([...wideSections(["first", "changes", "anomalies", "machines", "applications"])]).toEqual(["anomalies"]);
  expect([...wideSections(["first", "anomalies", "machines"])].sort()).toEqual(["anomalies", "first", "machines"]);
  expect([...wideSections(["machines", "applications", "security", "checks"], (s) => s === "applications")].sort()).toEqual(["applications", "machines"]);
  expect([overviewRange("7d"), overviewRange("15m"), overviewRange(undefined)]).toEqual(["7d", "24h", "24h"]);
});

it("gives a host one color, and never the same to two hosts of a chart", () => {
  const charts = [["a", "b", "c"], ["c", "d", "e"], ["f", "g", "a"], ["h", "i", "b"]];
  const colors = assignColors(charts);
  for (const c of charts) expect(new Set(c.map((x) => colors.get(x))).size).toBe(c.length);
});

it("draws gaps as gaps and rounds the axis", () => {
  const id = (v: number) => v;
  expect(linePath([1, 2, null, 3], id, id)).toBe("M0.0 1.0L1.0 2.0M3.0 3.0l0.01 0");
  expect(bandPath([1, null, 1, 1], [2, null, 2, 2], id, id).match(/M/g)).toHaveLength(2);
  expect([0, 0.0081, 0.94, 1240, 7.2].map((v) => niceMax(v))).toEqual([1, 0.01, 1, 2000, 10]);
  expect(niceMax(3_000_000, true)).toBe(5 * 1024 * 1024);
});
