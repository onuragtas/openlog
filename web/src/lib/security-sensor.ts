// Pure helpers of the security sensor screens (docs/contracts/security-sensor.md, D-163). The mobile console has the same rules in
// mobile/lib/src/security_sensor.dart, tested with the same example values.
import type { SecurityOutboundProposal, SecurityOutboundRuleInput, SecuritySensor } from "@/api/security";
import { timeOf } from "@/lib/list";

const REPO_DOCS = "https://github.com/onuragtas/openlog/blob/master/docs";

/** The guide of the sensor, in the language of the console. */
export function sensorDocsUrl(language: string): string {
  return `${REPO_DOCS}/${language.startsWith("tr") ? "tr/" : ""}guide/security-sensor.md`;
}

/** Why a degraded sensor does not watch everything, in its own words; empty when it is not degraded or does not say. */
export function sensorProblem(s: Pick<SecuritySensor, "state" | "reason" | "shedding_reason">): string {
  return s.state === "degraded" ? s.reason || s.shedding_reason || "" : "";
}

/** When the host's outgoing connections have been learned, while that is still ahead. */
export function learningUntil(s: Pick<SecuritySensor, "learning_until">, now: number): string | null {
  return s.learning_until && (timeOf(s.learning_until) ?? 0) > now ? s.learning_until : null;
}

/** The same for outgoing UDP, which has a period of its own. Null while connections are learned too: they say it already. */
export function udpLearningUntil(s: Pick<SecuritySensor, "learning_until" | "udp_learning_until">, now: number): string | null {
  return learningUntil(s, now) ? null : learningUntil({ learning_until: s.udp_learning_until ?? null }, now);
}

/** What the sensor could watch, and whether it does. */
export const SENSOR_WATCHES = ["files", "processes", "connections"] as const;

// ---- Rules ----

/** "attack.t1098.004" → "T1098.004". Tactics and tags of other kinds are left out. */
export function attackTechniques(tags: readonly string[] | undefined): string[] {
  const out: string[] = [];
  for (const tag of tags ?? []) {
    const id = /^attack\.(t\d{4}(?:\.\d{3})?)$/i.exec(tag)?.[1]?.toUpperCase();
    if (id && !out.includes(id)) out.push(id);
  }
  return out;
}

// ---- Outbound allowlist ----

/** The most decisions the server takes at once. */
export const MAX_DECISIONS = 500;

/** Programs such as curl or a shell connect to whatever they are told to, so they are never part of "select all". */
export function splitProposals(proposals: readonly SecurityOutboundProposal[]): { proposed: SecurityOutboundProposal[]; single: SecurityOutboundProposal[] } {
  return { proposed: proposals.filter((p) => p.tool === ""), single: proposals.filter((p) => p.tool !== "") };
}

export function proposalKey(p: Pick<SecurityOutboundProposal, "host_id" | "program" | "destination" | "port" | "protocol">): string {
  return JSON.stringify([p.host_id, p.program, p.destination, p.port, p.protocol ?? ""]);
}

/** The decision about a proposal: what the server proposed, exactly as it sent it. */
export function decisionOn(p: SecurityOutboundProposal, decision: SecurityOutboundRuleInput["decision"]): SecurityOutboundRuleInput {
  return { host_id: p.host_id, program: p.program, destination: p.destination, port: p.port, ...(p.protocol ? { protocol: p.protocol } : {}), decision };
}

export function batches<T>(rows: readonly T[], size = MAX_DECISIONS): T[][] {
  const out: T[][] = [];
  for (let i = 0; i < rows.length; i += size) out.push(rows.slice(i, i + size));
  return out;
}

/**
 * The host.id a person meant by an id or a name. The server takes any text as a host, and a rule for a host that does not exist
 * covers nothing, so a name nobody has, or several hosts share, is null.
 */
export function hostByText(text: string, sensors: readonly Pick<SecuritySensor, "host_id" | "host_name">[]): string | null {
  const wanted = text.trim();
  if (sensors.some((s) => s.host_id === wanted)) return wanted;
  const named = sensors.filter((s) => s.host_name.toLowerCase() === wanted.toLowerCase());
  return named.length === 1 ? named[0]!.host_id : null;
}

// ---- Events ----

export const EVENT_KINDS = ["process", "connection"] as const;
export type EventKind = (typeof EVENT_KINDS)[number];
/** The list has no pages: it starts short and can be made as long as the server sends. */
export const EVENT_LIMITS = [50, 200] as const;

/** A port as people read it: "443" for TCP, which is the protocol unless another is named, and "443/udp". */
export function withProtocol(port: string | number, protocol?: string): string {
  return protocol ? `${port}/${protocol}` : String(port);
}

/** "203.0.113.7:443", "[2001:db8::1]:443", "203.0.113.7:443/udp". */
export function remoteAddress(ip: string, port: number, protocol?: string): string {
  if (!port) return ip;
  return `${ip.includes(":") ? `[${ip}]` : ip}:${withProtocol(port, protocol)}`;
}
