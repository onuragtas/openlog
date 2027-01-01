// The same values as mobile/test/security_learning_test.dart.
import { expect, it } from "vitest";
import { expectedText, expectedUntil, learningState, learningUntil, widerNetwork } from "./security-learning";

it("says what a rule does now", () => {
  const r = { strict: false, reports: true, hosts_learning: 0, hosts_learned: 0 };
  expect(learningState(r)).toBe("waiting");
  expect(learningState({ ...r, hosts_learned: 3 })).toBe("learned");
  expect(learningState({ ...r, hosts_learned: 3, hosts_learning: 1 })).toBe("learning");
  expect(learningState({ ...r, hosts_learning: 1, reports: false })).toBe("silent");
  expect(learningState({ ...r, hosts_learning: 1, strict: true })).toBe("strict");
  expect(learningUntil([{ last_until: "2027-01-08T10:00:00Z" }, { last_until: null }, { last_until: "2027-01-09T09:00:00.5Z" }])).toBe("2027-01-09T09:00:00.5Z");
  expect(learningUntil([])).toBeNull();
});

it("writes an entry down", () => {
  expect(expectedText({ kind: "ssh_login", user: "ada", network: "192.0.2.0/24" })).toBe("ada @ 192.0.2.0/24");
  expect(expectedText({ kind: "ssh_login", user: "", network: "192.0.2.1" })).toBe("* @ 192.0.2.1");
  expect(expectedText({ kind: "sudo", user: "ci", target_user: "root", command: "/usr/bin/apt-get *" })).toBe("ci → root: /usr/bin/apt-get *");
  expect(expectedText({ kind: "sudo", user: "ci" })).toBe("ci → *: *");
  expect(widerNetwork("192.0.2.77")).toBe("192.0.2.0/24");
  expect(widerNetwork("192.0.2.0/24")).toBeNull();
  expect(widerNetwork("2001:db8:1:2::/64")).toBeNull();
});

it("ends an entry with the day", () => {
  const now = new Date(2027, 0, 5, 12).getTime();
  expect(expectedUntil("", now)).toBe("");
  expect(expectedUntil("2027-01-05", now)).toBe(new Date(2027, 0, 5, 23, 59, 59).toISOString());
  expect(expectedUntil("2027-01-04", now)).toBeNull();
  expect(expectedUntil("soon", now)).toBeNull();
});
