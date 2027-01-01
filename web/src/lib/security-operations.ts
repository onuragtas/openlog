// What the coverage page, the protection list and the import need to know besides the texts (docs/contracts/security-operations.md, D-185).
// The mobile console has the same in mobile/lib/src/security_operations.dart; the tests of both use the same examples.
import type { SecurityCoverage, SecurityCoverageArea, SecurityImportFile, SecurityImportReport } from "@/api/security";

/** Where an area is set up. One that is not here has no page of its own: the hosts below say what is missing. */
export const AREA_LINKS: Record<string, string> = {
  channels: "/alerts/channels",
  sensors: "/security/sensors",
  processes: "/security/sensors",
  connections: "/security/outbound",
  ports: "/security/learning",
  setup: "/security/sensors",
  backups: "/security/sensors",
  decoy_files: "/security/sensors",
  decoy_ssh: "/security/settings",
  vulnerabilities: "/vulnerabilities",
  databases: "/security/checks",
  custom_checks: "/security/checks",
  scan_network: "/security/scanner",
  scan_web: "/security/scanner",
  scan_github: "/security/scanner",
  scan_image: "/security/scanner",
  code_scans: "/security/rules",
  outside: "/security/settings",
  inbound: "/security/settings",
  dmarc: "/security/dmarc",
  program_origin: "/security/origin",
  machines: "/inventory/machines",
  review: "/security/settings",
  blocking: "/security/settings",
  host_identity: "/fleet",
};

/** An area that still wants something from a person: first what protects, then what is a bonus, and last what is there. */
export function areaGroups(areas: readonly SecurityCoverageArea[]): { group: "todo" | "optional" | "on"; areas: SecurityCoverageArea[] }[] {
  const group = (a: SecurityCoverageArea) => (a.state === "on" && a.reason === "" ? "on" : a.optional ? "optional" : "todo");
  return (["todo", "optional", "on"] as const).map((g) => ({ group: g, areas: areas.filter((a) => group(a) === g) })).filter((g) => g.areas.length > 0);
}

/** Nobody is told about anything: the one gap that makes every other one worse. */
export const nobodyIsTold = (c: SecurityCoverage) => c.areas.some((a) => a.id === "channels" && a.state !== "on");

export const IMPORT_FORMAT = "openlog-security-import";
const IMPORT_LISTS = ["exceptions", "expected", "outbound", "ports", "decoy_users", "notes"] as const;

/** Reads the text of a file far enough to send it. What is in it is judged by the server. */
export function parseImport(text: string): SecurityImportFile | "empty" | "not_json" | "other_format" {
  if (!text.trim()) return "empty";
  let v: unknown;
  try {
    v = JSON.parse(text);
  } catch {
    return "not_json";
  }
  if (typeof v !== "object" || v === null || (v as { format?: unknown }).format !== IMPORT_FORMAT) return "other_format";
  return v as SecurityImportFile;
}

/** The lists of a report that hold something, in the order of the contract, and lists a newer server knows after them. */
export function importCounts(report: SecurityImportReport): [string, number][] {
  const known: readonly string[] = IMPORT_LISTS;
  const keys = [...known, ...Object.keys(report.added).filter((k) => !known.includes(k))];
  return keys.map((k): [string, number] => [k, report.added[k] ?? 0]).filter(([, n]) => n > 0);
}

/** The names a person typed, one per line or separated by commas. */
export const decoyNames = (text: string) => [...new Set(text.split(/[\s,;]+/).filter(Boolean))];

/** The commands that switch the system log of a host on. */
export const SYSTEM_LOG_COMMAND = "sudo openlog-infra-agent -configure -system-log on\nsudo systemctl restart openlog-infra-agent";

export interface PatternScope {
  rule_id: string;
  host_id: string;
  item: string;
}

/** Comes close to switching a rule off: everything it finds on every host, or several rules at once. The same as in the server (exception_patterns.go). */
export const wideScope = (p: PatternScope) => p.rule_id.includes("*") || (!p.host_id && p.item.trim().replace(/^\*+|\*+$/g, "") === "");

/** Whether the server would take the name of the rule. */
export const ruleNamed = (rule: string) => rule.trim().replaceAll("*", "").length >= 3;

/** The port of an entry as a person reads it: 0 stands for the high ports, which a program takes anew at every start. */
export const portText = (p: { protocol: string; port: number }) => `${p.protocol} ${p.port === 0 ? "> 32767" : p.port}`;
/** What listens: the image of a container without its mark, or the path of a program. */
export const portProgram = (program: string) => program.replace(/^image:/, "");
