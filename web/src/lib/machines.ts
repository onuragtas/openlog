// What the list of machines without an agent computes in the browser (docs/contracts/discovery.md §4). The mobile console does the same
// in mobile/lib/src/machines.dart, with the same examples in its tests.
import type { Machine, MachineState } from "@/api/machines";

/** The filter, in the order of the buttons. "" = all without an agent. */
export const MACHINE_FILTERS = ["", "new", "install", "cannot_install", "not_ours", "ignored", "closed"] as const;
export type MachineFilter = (typeof MACHINE_FILTERS)[number];

export const MACHINE_DECISIONS = ["install", "cannot_install", "not_ours", "ignored", "new"] as const satisfies readonly MachineState[];

/** The server sends at most this many on one page. */
export const MACHINE_PAGE_SIZES = [25, 50, 100];

/** Which installation fits: the guess decides, and without one Linux. null = there is no agent for it. */
export function installTarget(m: Pick<Machine, "guess">): "linux" | "windows" | null {
  switch (m.guess?.system) {
    case "windows":
      return "windows";
    case "freebsd":
    case "network_device":
    case "printer":
      return null;
    default:
      return "linux";
  }
}

/** The name an installation is waited for: that of the DNS without its domain, which is what a host usually calls itself. */
export function installName(m: Pick<Machine, "name">): string {
  return m.name.split(".")[0] ?? "";
}

/** The end of the day that somebody chose, in their time zone; null when it is no date or over. */
export function ignoreUntil(date: string, now = Date.now()): string | null {
  const at = new Date(`${date}T23:59:59`);
  return Number.isNaN(at.getTime()) || at.getTime() <= now ? null : at.toISOString();
}
