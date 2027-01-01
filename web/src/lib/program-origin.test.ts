import { describe, expect, it } from "vitest";
import { passShare } from "./dmarc";
import { buildLabel, buildStep, lines, verdictVariant, wrongCount } from "./program-origin";

// mobile/test/program_origin_test.dart uses the same values.
describe("origin of programs", () => {
  it("counts what is or would be a finding", () => {
    expect(wrongCount({ verdicts: { unknown: 2, changed: 1, waiting: 5, match: 9 } })).toBe(3);
    expect(wrongCount({ verdicts: {} })).toBe(0);
    expect(["changed", "unknown", "match", "waiting", "outside", "odd"].map(verdictVariant)).toEqual(["destructive", "destructive", "success", "warning", "muted", "muted"]);
  });

  it("names a build", () => {
    const b = { id: "1", job: "acme/shop", build: "42", commit: "0123456789abcdef", built_at: "", received_at: "", accepted: false, note: "", sent_by: "" };
    expect(buildLabel(b)).toBe("acme/shop #42 (0123456789ab)");
    expect(buildLabel({ ...b, commit: "" })).toBe("acme/shop #42");
  });

  it("reads one entry per line or comma", () => {
    expect(lines(" /opt/*/*\n\n/srv/**, /opt/*/* ")).toEqual(["/opt/*/*", "/srv/**"]);
  });

  it("writes the step of every CI without a backslash, which YAML, a shell and Groovy read differently", () => {
    for (const ci of ["github", "gitlab", "jenkins"] as const)
      for (const kind of ["files", "image"] as const) {
        const step = buildStep(ci, kind, "https://apm.resoft.org");
        expect(step).not.toContain("\\");
        expect(step).toContain('"https://apm.resoft.org/api/v1/security/builds"');
        expect(step).toContain(kind === "files" ? "sha256sum" : "RepoDigests");
      }
    expect(buildStep("github", "files", "https://x")).toContain("${{ secrets.OPENLOG_BUILD_KEY }}");
  });
});

describe("DMARC", () => {
  it("never rounds a failure away", () => {
    expect(passShare(9_999, 10_000)).toBe("99.9%");
    expect(passShare(10, 10)).toBe("100%");
    expect(passShare(0, 0)).toBe("–");
  });
});
