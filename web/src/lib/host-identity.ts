// What a host's identity amounts to, in one word. mobile/lib/src/host_identity.dart computes the same from the same
// fields; the two tests share their examples.
import type { HostIdentityHost, HostIdentityMode } from "@/api/host-identity";

export type HostIdentityVerdict = "off" | "none" | "pending" | "revoked" | "failing" | "verified" | "waiting";

const DAY_MS = 86_400_000;

/**
 * off: the organization does not check signatures. none: no key is bound. pending: another key waits for a decision.
 * failing: a check failed in the last 24 hours. waiting: the key is accepted and has not been used since.
 */
export function hostIdentityVerdict(mode: HostIdentityMode, host: HostIdentityHost | null | undefined, now: number): HostIdentityVerdict {
  if (mode === "off") return "off";
  if (!host) return "none";
  if (host.other_keys.some((k) => k.status === "pending")) return "pending";
  if (host.status === "revoked") return "revoked";
  if (host.failures.some((f) => now - Date.parse(f.last_at) < DAY_MS)) return "failing";
  return host.last_verified_at ? "verified" : "waiting";
}

/** A fingerprint in groups of four, as `openlog-infra-agent -identity` output is compared by eye. */
export function groupFingerprint(fp: string): string {
  return fp.replace(/(.{4})(?=.)/g, "$1 ");
}
