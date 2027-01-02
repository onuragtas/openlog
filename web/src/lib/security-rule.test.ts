import { describe, expect, it } from "vitest";
import type { SecurityRuleForm, SecurityRulePreview } from "@/api/security";
import { addGroup, addMark, addRow, completeSamples, emptyForm, extractedNames, linePieces, markName, newRow, pastedLines, removeName, replaceRow, ruleId, sourceChoice, timesOf, withSample, withSource } from "./security-rule";

const row = (v: string) => ({ ...newRow("log"), values: [v] });

describe("conditions", () => {
  it("drops a set and a group that is left empty, and keeps the order of the groups", () => {
    let g = addGroup(addGroup([], "except", row("x")), "all", row("a"));
    expect(g.map((x) => x.kind)).toEqual(["all", "except"]);
    g = addGroup(g, "any", row("b"));
    expect(g.map((x) => x.kind)).toEqual(["all", "any", "except"]);
    g = addRow(addRow(g, 0, row("a2")), 1, row("b2"));
    expect(g[0]!.sets).toHaveLength(1);
    expect(g[0]!.sets[0]!.rows).toHaveLength(2);
    expect(g[1]!.sets).toHaveLength(2);
    g = replaceRow(g, { group: 2, set: 0, row: 0 }, null);
    expect(g.map((x) => x.kind)).toEqual(["all", "any"]);
  });

  it("starts anew when other events are read, and not when only the program changes", () => {
    const f: SecurityRuleForm = { ...emptyForm(), service: "sshd", extract: [{ pattern: "x (?P<user>.)", names: ["user"] }], item: "{user}" };
    expect(sourceChoice(f)).toBe("ssh");
    expect(withSource(f, "sudo")).toMatchObject({ service: "sudo", item: "{user}" });
    expect(withSource(f, "process_creation")).toMatchObject({ source: "process_creation", service: "", item: "", extract: [] });
  });
});

describe("values of a line", () => {
  const line = { text: "refused order 12 by bob", parts: [{ kind: "field" as const, name: "user", start: 20, end: 23 }] };

  it("keeps what a pattern found in the line when one more is marked", () => {
    const list = addMark([{ pattern: "by (?P<user>\\S+)", names: ["user"] }], line, { name: "order_no", start: 14, end: 16 });
    expect(list).toEqual([{ pattern: "", names: ["user", "order_no"], line: line.text, marks: [{ name: "user", start: 20, end: 23 }, { name: "order_no", start: 14, end: 16 }] }]);
    expect(extractedNames({ ...emptyForm(), extract: list })).toEqual(["user", "order_no"]);
    expect(removeName(list, "user")[0]).toMatchObject({ names: ["order_no"], marks: [{ name: "order_no" }] });
  });

  it("only stops naming a value in a pattern that has others", () => {
    expect(removeName([{ pattern: "(?P<a>x) (?P<b>y)", names: ["a", "b"] }], "a")).toEqual([{ pattern: "(?:x) (?P<b>y)", names: ["b"] }]);
    expect(removeName([{ pattern: "(?P<a>x)", names: ["a"] }], "a")).toEqual([]);
  });

  it("shows a value inside the text of a condition as the value", () => {
    const pieces = linePieces("order 12 by bob", [{ kind: "condition", name: "message", start: 0, end: 15 }, { kind: "field", name: "user", start: 12, end: 15 }]);
    expect(pieces.map((p) => [p.text, p.kind])).toEqual([["order 12 by ", "condition"], ["bob", "field"]]);
  });
});

it("makes names and ids of what people write", () => {
  expect(markName("Müşteri No 2")).toBe("musteri_no");
  expect(ruleId("Ödeme İSTEĞİ reddedildi!", [])).toBe("custom.odeme-istegi-reddedildi");
  expect(ruleId("A b", ["custom.a-b", "custom.a-b-2"])).toBe("custom.a-b-3");
  expect(ruleId(" ?! ", [])).toBe("");
});

it("counts the reported event among the repeated ones", () => {
  expect(timesOf({ count: 4, same_events: true })).toBe(5);
  expect(timesOf({ count: 4, same_events: false })).toBe(4);
});

it("takes the samples it was not given from the preview, and never overrules the person", () => {
  const t = (expect: "match" | "clean", message: string) => ({ expect, program: "app", message });
  const preview = { lines: [], run: { suggested_tests: [t("match", "a"), t("clean", "b")] } } as unknown as SecurityRulePreview;
  expect(completeSamples(emptyForm(), preview).tests.map((x) => x.message)).toEqual(["a", "b"]);
  expect(completeSamples({ ...emptyForm(), tests: [t("match", "mine")] }, preview).tests.map((x) => x.message)).toEqual(["mine", "b"]);
  expect(withSample([t("match", "a")], t("match", "a"), "clean")).toEqual([t("clean", "a")]);
});

it("takes one line per line, and not more than the server does", () => {
  expect(pastedLines(" a \n\n b")).toEqual([{ program: "", message: "a" }, { program: "", message: "b" }]);
  expect(pastedLines("x\n".repeat(50))).toHaveLength(20);
});
