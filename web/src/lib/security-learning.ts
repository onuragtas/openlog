// What the consoles say about rules that learn (docs/contracts/security.md §4.1, D-183). The mobile console has the same in
// mobile/lib/src/security_learning.dart, tested with the same values.
import type { SecurityExpectable, SecurityLearning, SecurityLearningRule } from "@/api/security";

export const SSH_RULE = "openlog.ssh-login-new-source";
export const SUDO_RULE = "openlog.sudo-new-user";
export const OUTBOUND_RULE = "openlog.sensor-outbound";
export const PORT_RULE = "openlog.host-new-port";

/** strict: reports everything that is not expected. silent: reports nothing whatever it sees. waiting: no host sends what it reads. */
export type LearningState = "strict" | "silent" | "learning" | "learned" | "waiting";

export function learningState(r: Pick<SecurityLearningRule, "strict" | "reports" | "hosts_learning" | "hosts_learned">): LearningState {
  if (r.strict) return "strict";
  if (!r.reports) return "silent";
  if (r.hosts_learning > 0) return "learning";
  return r.hosts_learned > 0 ? "learned" : "waiting";
}

/** The rules a person has to know about, because they stay silent about what is new. */
export const stillLearning = (l: Pick<SecurityLearning, "rules">) => l.rules.filter((r) => learningState(r) === "learning");

/** When the last of the rules is done. */
export function learningUntil(rules: readonly Pick<SecurityLearningRule, "last_until">[]): string | null {
  return rules.reduce<string | null>((last, r) => (r.last_until && (!last || Date.parse(r.last_until) > Date.parse(last)) ? r.last_until : last), null);
}

/** What an entry covers, in a few words that are the same in every language: "ada @ 192.0.2.0/24", "ci → root: /usr/bin/apt-get *". */
export function expectedText(x: SecurityExpectable): string {
  const any = (v: string | undefined) => v || "*";
  if (x.kind === "sudo") return `${any(x.user)} → ${any(x.target_user)}: ${any(x.command)}`;
  return `${any(x.user)} @ ${any(x.network)}`;
}

/** The network around an address that a person most often means: the /24 of an IPv4 address and the /64 of an IPv6 one. */
export function widerNetwork(address: string): string | null {
  const v4 = /^(\d{1,3}\.\d{1,3}\.\d{1,3})\.\d{1,3}$/.exec(address);
  return v4 ? `${v4[1]}.0/24` : null;
}

/** An entry that holds through `date` (local); "" = without an end, null = not a day that is still to come. */
export function expectedUntil(date: string, now: number): string | null {
  if (!date) return "";
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
  if (!m) return null;
  const end = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), 23, 59, 59);
  return Number.isNaN(end.getTime()) || end.getTime() <= now ? null : end.toISOString();
}
