import { expect, it } from "vitest";
import i18n from "@/i18n";
import { activeGroup, isActive, NAV } from "./nav";

const items = NAV.flatMap((n) => ("group" in n ? n.items : [n]));

it("has the overview and the incidents first, in nine entries, and every label in both languages", () => {
  expect(NAV).toHaveLength(9);
  expect(NAV[0]).toMatchObject({ to: "/overview" });
  expect(NAV[1]).toMatchObject({ to: "/alerts/incidents" });
  for (const lng of ["en", "tr"]) for (const i of items) expect(i18n.exists(i.label, { lng, fallbackLng: [] }), `${lng} ${i.label}`).toBe(true);
});

it("selects exactly one entry for a page, and opens its group", () => {
  const selected = (path: string) => items.filter((i) => isActive(i, path)).map((i) => i.to);
  expect(selected("/alerts/incidents/42")).toEqual(["/alerts/incidents"]);
  expect(selected("/alerts/rules/new")).toEqual(["/alerts/rules"]);
  expect(selected("/alerts/mutes")).toEqual(["/alerts/rules"]);
  expect(selected("/hosts/h1")).toEqual(["/hosts"]);
  expect(activeGroup("/hosts/h1")).toBe("infrastructure");
  expect(activeGroup("/alerts/channels")).toBe("manage");
  expect(activeGroup("/alerts/incidents")).toBeUndefined();
});
