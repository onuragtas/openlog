import { expect, it } from "vitest";
import { usesTimeRange } from "./page-range";

it("offers the time range only where it changes something", () => {
  for (const path of ["/logs", "/traces", "/hosts/h1", "/hosts/h1/integrations/d/i", "/apm", "/kubernetes", "/integrations", "/containers", "/containers/c1", "/dashboards/d1", "/databases"]) expect(usesTimeRange(path), path).toBe(true);
  for (const path of ["/vulnerabilities", "/vulnerabilities/CVE-1", "/slos", "/jobs/j1", "/synthetics/s1", "/hosts", "/hosts/", "/alerts/incidents", "/traces/abc", "/operator", "/dashboards"]) expect(usesTimeRange(path), path).toBe(false);
  expect(usesTimeRange("/hosts/h1", "changes")).toBe(false);
  expect(usesTimeRange("/hosts/h1", "logs")).toBe(true);
  expect(usesTimeRange("/hosts/h1/integrations/d/i", "changes")).toBe(true);
});
