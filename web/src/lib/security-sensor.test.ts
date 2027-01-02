// The same example values as mobile/test/security_sensor_test.dart.
import { describe, expect, it } from "vitest";
import type { SecurityOutboundProposal } from "@/api/security";
import { attackTechniques, batches, decisionOn, hostByText, learningUntil, proposalKey, remoteAddress, sensorDocsUrl, sensorProblem, udpLearningUntil, splitProposals } from "./security-sensor";

const AT = "2026-12-01T10:00:00.000000000Z";
const proposal = (program: string, tool = "", over: Partial<SecurityOutboundProposal> = {}): SecurityOutboundProposal => ({
  host_id: "", program, destination: "internal", port: 443, hosts: 2, tool, first_seen_at: AT, last_seen_at: AT, ...over,
});

it("finds the techniques among the tags", () => {
  expect(attackTechniques(["attack.persistence", "attack.t1098.004", "attack.T1059", "attack.t1059", "cve.2026.0001", "attack.t10"])).toEqual(["T1098.004", "T1059"]);
  expect(attackTechniques(undefined)).toEqual([]);
});

it("says why a sensor is degraded, and only then", () => {
  expect(sensorProblem({ state: "degraded", reason: "no BTF", shedding_reason: "cpu" })).toBe("no BTF");
  expect(sensorProblem({ state: "degraded", reason: "", shedding_reason: "cpu" })).toBe("cpu");
  expect(sensorProblem({ state: "degraded" })).toBe("");
  expect(sensorProblem({ state: "ok", reason: "no BTF" })).toBe("");
});

it("learns only while the end is ahead", () => {
  const now = Date.parse("2026-12-01T12:00:00Z");
  expect(learningUntil({ learning_until: "2026-12-02T10:00:00Z" }, now)).toBe("2026-12-02T10:00:00Z");
  expect(learningUntil({ learning_until: AT }, now)).toBeNull();
  expect(learningUntil({ learning_until: null }, now)).toBeNull();
  // UDP is said only when it is the one that is still learned. Older servers say nothing of it.
  expect(udpLearningUntil({ learning_until: AT, udp_learning_until: "2026-12-02T10:00:00Z" }, now)).toBe("2026-12-02T10:00:00Z");
  expect(udpLearningUntil({ learning_until: "2026-12-02T10:00:00Z", udp_learning_until: "2026-12-02T10:00:00Z" }, now)).toBeNull();
  expect(udpLearningUntil({ learning_until: AT }, now)).toBeNull();
});

describe("proposals", () => {
  it("keeps programs that do what they are told apart", () => {
    const rows = [proposal("/usr/bin/app"), proposal("/usr/bin/curl", "download"), proposal("/bin/sh", "shell"), proposal("/usr/sbin/ntpd")];
    const { proposed, single } = splitProposals(rows);
    expect(proposed.map((p) => p.program)).toEqual(["/usr/bin/app", "/usr/sbin/ntpd"]);
    expect(single.map((p) => p.program)).toEqual(["/usr/bin/curl", "/bin/sh"]);
  });

  it("are decided exactly as they were received", () => {
    const p = proposal("/usr/bin/app", "", { host_id: "h1", destination: "203.0.113.0/24", port: 0, hosts: 1 });
    expect(decisionOn(p, "reject")).toEqual({ host_id: "h1", program: "/usr/bin/app", destination: "203.0.113.0/24", port: 0, decision: "reject" });
    expect(proposalKey(p)).not.toBe(proposalKey({ ...p, port: 443 }));
    expect(proposalKey(p)).toBe(proposalKey({ ...p, protocol: "" }));
    expect(proposalKey(p)).not.toBe(proposalKey({ ...p, protocol: "udp" }));
    expect(decisionOn({ ...p, protocol: "udp" }, "allow")).toMatchObject({ protocol: "udp" });
  });

  it("are sent at most 500 at a time", () => {
    expect(batches(Array.from({ length: 1001 }, (_, i) => i)).map((b) => b.length)).toEqual([500, 500, 1]);
    expect(batches([])).toEqual([]);
  });
});

it("finds a host by its id or by a name only it has", () => {
  const sensors = [{ host_id: "h1", host_name: "web-1" }, { host_id: "h2", host_name: "db-1" }, { host_id: "h3", host_name: "db-1" }];
  expect(hostByText(" h2 ", sensors)).toBe("h2");
  expect(hostByText("WEB-1", sensors)).toBe("h1");
  expect(hostByText("db-1", sensors)).toBeNull();
  expect(hostByText("web", sensors)).toBeNull();
});

it("writes an address with its port", () => {
  expect(remoteAddress("203.0.113.7", 443)).toBe("203.0.113.7:443");
  expect(remoteAddress("2001:db8::1", 443)).toBe("[2001:db8::1]:443");
  expect(remoteAddress("203.0.113.7", 0)).toBe("203.0.113.7");
  expect(remoteAddress("203.0.113.7", 443, "")).toBe("203.0.113.7:443");
  expect(remoteAddress("2001:db8::1", 443, "udp")).toBe("[2001:db8::1]:443/udp");
});

it("links the guide in the language of the console", () => {
  expect(sensorDocsUrl("en")).toBe("https://github.com/onuragtas/openlog/blob/master/docs/guide/security-sensor.md");
  expect(sensorDocsUrl("tr")).toBe("https://github.com/onuragtas/openlog/blob/master/docs/tr/guide/security-sensor.md");
});
