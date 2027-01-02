import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { FleetHostProfiler } from "@/api/fleet";
import { ProfilerPanel } from "./ProfilerPanel";

// mobile/test/host_profiler_test.dart has the same examples.
const base: FleetHostProfiler = { version: "0.1.177", behind: false, managed: "fleet", mode: "update", active: true, state: "installed", detail: "", update: null };
const text = (p: Partial<FleetHostProfiler>) => {
  const { unmount } = render(<ProfilerPanel profiler={{ ...base, ...p }} agentVersion="0.1.177" />);
  const s = screen.getByTestId("profiler-panel").textContent ?? "";
  unmount();
  return s;
};

describe("ProfilerPanel", () => {
  it("shows the version, and nothing more while all is well", () => {
    const s = text({});
    expect(s).toContain("0.1.177");
    expect(s).toContain("Running");
    expect(s).not.toContain("Older than");
  });

  it("says that it is behind, and why", () => {
    const held = text({ version: "0.1.164", behind: true, active: false, state: "held", detail: "the service is disabled on this host" });
    expect(held).toContain("Older than the infra agent (0.1.177)");
    expect(held).toContain("Not running");
    expect(held).toContain("is disabled on this host");
    expect(held).not.toContain("within a few minutes");
    expect(text({ version: "0.1.164", behind: true, managed: "package" })).toContain("within a few minutes");
  });

  it("says which version was taken back", () => {
    const s = text({ version: "0.1.176", behind: true,
      update: { operation: "rollback", version: "0.1.177", state: "rolled_back", error: "the service is not running", changed_at: "" } });
    expect(s).toContain("0.1.177 did not run");
    expect(s).toContain("the service is not running");
    const failed = text({ behind: true, state: "error", detail: "no space left", update: { operation: "upgrade", version: "0.1.177", state: "failed", error: "no space left", changed_at: "" } });
    expect(failed).toContain("The update to 0.1.177 did not work.");
    expect(failed.match(/no space left/g)).toHaveLength(1);
  });

  it("admits that an older infra agent does not say the version", () => {
    expect(text({ version: null, managed: "package", state: "unmanaged" })).toContain("Version not reported");
  });
});
