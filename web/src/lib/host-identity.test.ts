import { describe, expect, it } from "vitest";
import type { HostIdentityHost } from "@/api/host-identity";
import { groupFingerprint, hostIdentityVerdict } from "./host-identity";

const NOW = Date.parse("2027-01-01T12:00:00Z");
const host = (over: Partial<HostIdentityHost> = {}): HostIdentityHost => ({
  host_id: "h1", host_name: "web-1", fingerprint: "ab".repeat(32), status: "active", enrolled_at: "2026-12-01T00:00:00Z", enrolled_from: "",
  last_verified_at: "2027-01-01T11:59:00Z", approved_at: null, approved_by_email: null, revoked_at: null, other_keys: [], failures: [], ...over,
});
const key = (status: string) => ({ fingerprint: "cd".repeat(32), status, requests: 1, first_seen_at: "2027-01-01T10:00:00Z", last_seen_at: "2027-01-01T11:00:00Z", last_address: "" });
const failure = (last_at: string) => ({ reason: "unsigned", requests: 1, first_at: last_at, last_at, last_address: "" });

describe("hostIdentityVerdict", () => {
  it.each([
    ["off", "off", host({ other_keys: [key("pending")] })],
    ["none", "observe", null],
    ["verified", "enforce", host()],
    ["verified", "observe", host({ other_keys: [key("rejected"), key("replaced")] })],
    ["verified", "observe", host({ failures: [failure("2026-12-31T11:59:00Z")] })],
    ["failing", "observe", host({ failures: [failure("2026-12-31T12:01:00Z")] })],
    ["pending", "enforce", host({ status: "revoked", other_keys: [key("pending")] })],
    ["revoked", "enforce", host({ status: "revoked", failures: [failure("2027-01-01T11:00:00Z")] })],
    ["waiting", "enforce", host({ last_verified_at: null })],
  ] as const)("%s", (want, mode, h) => {
    expect(hostIdentityVerdict(mode, h, NOW)).toBe(want);
  });
});

it("groups a fingerprint", () => {
  expect(groupFingerprint("abcdef0123")).toBe("abcd ef01 23");
});
