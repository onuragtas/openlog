// The same values as mobile/test/security_operations_test.dart.
import { expect, it } from "vitest";
import type { SecurityCoverageArea } from "@/api/security";
import { areaGroups, decoyNames, importCounts, parseImport, portProgram, portText, ruleNamed, wideScope } from "./security-operations";

const area = (id: string, state: SecurityCoverageArea["state"], reason = "", optional = false): SecurityCoverageArea => ({ id, state, reason, optional, on: 0, total: 0 });

it("puts what needs somebody before what is a bonus and what is there", () => {
  const groups = areaGroups([area("ports", "on"), area("sensors", "on", "some_hosts"), area("decoy_ssh", "waiting", "not_set", true), area("connections", "off", "switched_off")]);
  expect(groups.map((g) => [g.group, g.areas.map((a) => a.id)])).toEqual([
    ["todo", ["sensors", "connections"]],
    ["optional", ["decoy_ssh"]],
    ["on", ["ports"]],
  ]);
});

it("knows an exception that is nearly a switched-off rule", () => {
  expect(wideScope({ rule_id: "openlog.sudo-refused", host_id: "", item: "" })).toBe(true);
  expect(wideScope({ rule_id: "openlog.sudo-refused", host_id: "", item: " * " })).toBe(true);
  expect(wideScope({ rule_id: "openlog.sudo-*", host_id: "h1", item: "ci" })).toBe(true);
  expect(wideScope({ rule_id: "openlog.sudo-refused", host_id: "h1", item: "" })).toBe(false);
  expect(wideScope({ rule_id: "openlog.sudo-refused", host_id: "", item: "ci*" })).toBe(false);
  expect([ruleNamed("*"), ruleNamed("a*b"), ruleNamed("openlog.*")]).toEqual([false, false, true]);
});

it("reads a file only as far as it has to", () => {
  expect(parseImport(" ")).toBe("empty");
  expect(parseImport("{")).toBe("not_json");
  expect(parseImport("[]")).toBe("other_format");
  expect(parseImport('{"format":"other"}')).toBe("other_format");
  expect(parseImport('{"format":"openlog-security-import","version":1}')).toEqual({ format: "openlog-security-import", version: 1 });
  expect(importCounts({ added: { notes: 1, newer: 2, exceptions: 3, ports: 0 }, problems: [], accepted_findings: 0, saved: false })).toEqual([["exceptions", 3], ["notes", 1], ["newer", 2]]);
});

it("reads names and ports as people write them", () => {
  expect(decoyNames("svc-old, svc-archive\n\nsvc-old")).toEqual(["svc-old", "svc-archive"]);
  expect([portText({ protocol: "tcp", port: 443 }), portText({ protocol: "udp", port: 0 })]).toEqual(["tcp 443", "udp > 32767"]);
  expect([portProgram("image:postgres"), portProgram("/usr/sbin/nginx")]).toEqual(["postgres", "/usr/sbin/nginx"]);
});
