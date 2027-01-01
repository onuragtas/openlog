import { describe, expect, it } from "vitest";
import { allowedActions, dateInDays, exceptionExpiry, findingsFilter, MAX_EXCEPTION_DAYS, parseFindingsSearch, safeReference, subjectText, timelineDetails } from "./security";

const NOW = new Date(2027, 0, 1, 12, 0, 0).getTime();
const DAY = 86_400_000;

describe("findings search", () => {
  it("shows what needs work by default", () => {
    expect(findingsFilter(parseFindingsSearch({}))).toMatchObject({ status: "open,acknowledged", severity: undefined, overdue: undefined });
    expect(findingsFilter({ status: "all" }).status).toBeUndefined();
    expect(findingsFilter({ status: "resolved" }).status).toBe("resolved");
  });

  it("drops what the address should not hold", () => {
    expect(parseFindingsSearch({ status: "active", severity: "catastrophic", kind: "x", overdue: "yes", q: "  ", source: 7 })).toEqual({
      status: undefined, severity: undefined, kind: undefined, overdue: undefined, q: undefined, source: "7",
    });
    expect(parseFindingsSearch({ q: "a".repeat(500) }).q).toHaveLength(200);
  });
});

describe("exceptionExpiry", () => {
  it("runs to the end of the chosen day", () => {
    expect(exceptionExpiry("2027-01-08", NOW)).toEqual({ at: new Date(2027, 0, 8, 23, 59, 59).toISOString() });
  });

  it("never asks for more than 90 days", () => {
    const last = exceptionExpiry(dateInDays(MAX_EXCEPTION_DAYS, NOW), NOW);
    if (!("at" in last)) throw new Error("the 90th day must be allowed");
    expect(Date.parse(last.at)).toBeLessThan(NOW + 90 * DAY);
    expect(Date.parse(last.at)).toBeGreaterThan(NOW + 89.9 * DAY);
    expect(exceptionExpiry(dateInDays(91, NOW), NOW)).toEqual({ problem: "tooFar" });
  });

  it("refuses the past and nothing at all", () => {
    expect(exceptionExpiry(dateInDays(8, NOW), NOW, 7)).toEqual({ problem: "tooFar" });
    expect(exceptionExpiry("2026-12-31", NOW)).toEqual({ problem: "past" });
    expect(exceptionExpiry("", NOW)).toEqual({ problem: "required" });
  });
});

describe("safeReference", () => {
  it("only lets http and https become links", () => {
    expect(safeReference("https://example.com/a?b=c")).toBe("https://example.com/a?b=c");
    expect(safeReference("HTTP://example.com")).toBe("HTTP://example.com");
    for (const bad of ["javascript:alert(1)", " javascript:alert(1)", "data:text/html,x", "//example.com", "example.com", "https://", "java\nscript:alert(1)//https://x"]) {
      expect(safeReference(bad), bad).toBeNull();
    }
  });
});

it("knows which changes a status allows", () => {
  expect(allowedActions("open")).toEqual({ acknowledge: true, resolve: true, reopen: false, accept: true });
  expect(allowedActions("accepted")).toMatchObject({ acknowledge: false, reopen: false, resolve: true });
  expect(allowedActions("resolved")).toEqual({ acknowledge: false, resolve: false, reopen: true, accept: false });
});

it("names a subject", () => {
  expect(subjectText({ type: "host", id: "abc", name: "web-1" })).toBe("web-1");
  expect(subjectText({ type: "image", id: "shop/web:1", name: "" })).toBe("image: shop/web:1");
});

it("shows the details of a timeline event that say something", () => {
  // The mobile console's timelineDetails is tested with the same values.
  const details = { user: "root", during_deployment: "true", new: "true", group_id: "ff", answered: "0", refused: "3", rollback: "false", tool: "", count: "0" };
  expect(timelineDetails({ details } as never)).toEqual([
    { key: "count", value: "0" },
    { key: "refused", value: "3" },
    { key: "user", value: "root" },
  ]);
});
