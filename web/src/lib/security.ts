// Pure helpers of the Security screens (docs/contracts/security.md, D-161).
import type { SecurityAddress, SecurityDeployment, SecurityFinding, SecurityFindingsFilter, SecuritySeverity, SecuritySubject, SecurityTimelineEvent } from "@/api/security";

/** Severities in the order the screens show them: most serious first. */
export const SECURITY_SEVERITIES: readonly SecuritySeverity[] = ["critical", "high", "medium", "low", "info"];
/** Severities that have a fix target; info has none. */
export const FIX_SEVERITIES = ["critical", "high", "medium", "low"] as const;

/** Status filter of the list. "active" (what still needs work) is the default and stays out of the address. */
export const STATUS_FILTERS = ["active", "open", "acknowledged", "accepted", "resolved", "all"] as const;
export type StatusFilter = (typeof STATUS_FILTERS)[number];
export const FINDING_KINDS = ["event", "state"] as const;
export type FindingKind = (typeof FINDING_KINDS)[number];

/** The server sends at most 200 rows of a page and changes at most 200 findings at once, so the 250 of other lists is not offered. */
export const SECURITY_PAGE_SIZES = [25, 50, 100];

/** The filters of /security/findings as they are in the address. */
export interface FindingsSearch {
  status?: Exclude<StatusFilter, "active">;
  severity?: SecuritySeverity;
  source?: string;
  kind?: FindingKind;
  overdue?: boolean;
  q?: string;
  /** Only what was found on one subject; the host page links here with type host. Both or neither. */
  subject_type?: string;
  subject_id?: string;
  /** Only the findings of one rule; the list of rules links here. */
  rule_id?: string;
}

const oneOf = <T extends string>(values: readonly T[], v: unknown): T | undefined => values.find((x) => x === v);
const text = (v: unknown, max: number): string | undefined => {
  const s = typeof v === "string" ? v.trim() : typeof v === "number" ? String(v) : "";
  return s === "" ? undefined : s.slice(0, max);
};

/** Normalizes the untrusted address of the findings list. */
export function parseFindingsSearch(s: Record<string, unknown>): FindingsSearch {
  const status = oneOf(STATUS_FILTERS, s.status);
  const subjectType = text(s.subject_type, 64);
  const subjectId = text(s.subject_id, 512);
  return {
    status: status === "active" ? undefined : status,
    severity: oneOf(SECURITY_SEVERITIES, s.severity),
    source: text(s.source, 200),
    kind: oneOf(FINDING_KINDS, s.kind),
    overdue: s.overdue === true || s.overdue === "true" ? true : undefined,
    q: text(s.q, 200),
    rule_id: text(s.rule_id, 200),
    ...(subjectType && subjectId ? { subject_type: subjectType, subject_id: subjectId } : {}),
  };
}

/** The filters as the API takes them. */
export function findingsFilter(s: FindingsSearch): SecurityFindingsFilter {
  const status = s.status ?? "active";
  return {
    status: status === "active" ? "open,acknowledged" : status === "all" ? undefined : status,
    severity: s.severity,
    source: s.source,
    kind: s.kind,
    overdue: s.overdue,
    q: s.q,
    rule_id: s.rule_id,
    subject_type: s.subject_type,
    subject_id: s.subject_id,
  };
}

export function securitySeverityVariant(severity: string): "destructive" | "warning" | "muted" | "outline" {
  switch (severity) {
    case "critical":
    case "high":
      return "destructive";
    case "medium":
      return "warning";
    case "low":
      return "muted";
    default:
      return "outline";
  }
}

/** The periods of the report (internal/security/report.go). */
export const REPORT_DAYS = [30, 90, 365] as const;
export type ReportDays = (typeof REPORT_DAYS)[number];
export const parseReportDays = (v: unknown): ReportDays | undefined => REPORT_DAYS.find((d) => String(d) === String(v) && d !== 30);

/** How long a fix took, in the one unit that says enough: "40 minutes", "26 hours", "2.5 days". */
export function formatFixTime(seconds: number | null, locale: string): string {
  if (seconds === null) return "–";
  const [value, unit] = seconds < 3600 ? [Math.max(1, Math.round(seconds / 60)), "minute"] : seconds < 48 * 3600 && seconds % 86_400 !== 0 ? [Math.round(seconds / 3600), "hour"] : [seconds / 86_400, "day"];
  return new Intl.NumberFormat(locale, { style: "unit", unit: unit as string, unitDisplay: "long", maximumFractionDigits: 1 }).format(value as number);
}

/** The share of the fixed findings that were fixed before they were due; null = none had a target. */
export const onTimeShare = (x: { fixed_with_target: number; fixed_in_time: number }) => (x.fixed_with_target === 0 ? null : x.fixed_in_time / x.fixed_with_target);

/** "web-1" for a host, "image: acme/shop:1.2" for anything else a scanner looks at. */
export function subjectText(s: SecuritySubject): string {
  const name = s.name || s.id;
  return s.type === "host" ? name : `${s.type}: ${name}`;
}

/** The changes a finding's status allows; the server leaves any other out of `changed`. Ending an exception is revoking it. */
export function allowedActions(status: SecurityFinding["status"]) {
  return {
    acknowledge: status === "open",
    resolve: status !== "resolved",
    reopen: status === "acknowledged" || status === "resolved",
    accept: status !== "resolved",
  };
}

/** The address of a reference when it may become a link: http and https only, whatever a scanner sent. */
export function safeReference(ref: string): string | null {
  if (!/^https?:\/\//i.test(ref)) return null;
  try {
    const url = new URL(ref);
    return url.protocol === "http:" || url.protocol === "https:" ? ref : null;
  } catch {
    return null;
  }
}

/** How far a timeline looks to either side; the server takes 1m to 24h. */
export const TIMELINE_WINDOWS = ["15m", "1h", "6h", "24h"] as const;
export type TimelineWindow = (typeof TIMELINE_WINDOWS)[number];

/** Details that are shown as something else (a badge), or that say nothing when they are empty, false or zero. */
const SHOWN_ELSEWHERE = ["during_deployment", "new", "group_id"];

/** The details of a timeline event that are worth a line, in a fixed order. */
export function timelineDetails(e: SecurityTimelineEvent): { key: string; value: string }[] {
  return Object.entries(e.details)
    .filter(([k, v]) => !SHOWN_ELSEWHERE.includes(k) && v !== "" && v !== "false" && !(v === "0" && (k === "answered" || k === "refused")))
    .sort(([a], [b]) => (a < b ? -1 : 1))
    .map(([key, value]) => ({ key, value }));
}

/** "shop 1.4.0 → 1.5.0" */
export function deploymentText(d: Pick<SecurityDeployment, "service" | "version" | "previous_version">): string {
  return `${d.service} ${d.previous_version ? `${d.previous_version} → ${d.version}` : d.version}`;
}

// ---- Accepting a risk ----

const DAY_MS = 86_400_000;
export const MAX_EXCEPTION_DAYS = 90;
export const EXCEPTION_PRESETS = [7, 30, 90] as const;
/** Kept off the 90 days, so that a request that takes a moment, or a clock a little ahead, is not refused. */
const LIMIT_MARGIN_MS = 5 * 60_000;

/** Value of <input type="date"> `days` from now, in local time. */
export function dateInDays(days: number, now: number): string {
  const d = new Date(now + days * DAY_MS);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export type ExpiryProblem = "required" | "past" | "tooFar";

/** When an exception that runs through `date` (local) ends; the last allowed day ends with the limit rather than at midnight. */
export function exceptionExpiry(date: string, now: number, maxDays = MAX_EXCEPTION_DAYS): { at: string } | { problem: ExpiryProblem } {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
  if (!m) return { problem: "required" };
  if (date > dateInDays(maxDays, now)) return { problem: "tooFar" };
  const end = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), 23, 59, 59).getTime();
  if (Number.isNaN(end) || end <= now) return { problem: "past" };
  return { at: new Date(Math.min(end, now + maxDays * DAY_MS - LIMIT_MARGIN_MS)).toISOString() };
}

/** What a new rule starts from: complete, so that it is accepted as it stands and shows where the samples go. */
export const RULE_STARTER = String.raw`title: Backup account signed in over SSH
id: custom.backup-account-login
description: The account "backup" signed in over SSH. It should only be used by local jobs.
level: high
logsource:
  product: linux
  service: sshd
detection:
  selection:
    message|contains|all: ['Accepted ', ' for backup from ']
  condition: selection
openlog:
  finding: 'Account backup signed in from {ip}'
  item: '{ip}'
  remediation: Check who signed in, then remove the SSH key of the account.
  extract:
    - ' for backup from (?P<ip>\S+) port '
  tests:
    - {os: debian, expect: match, program: sshd, message: 'Accepted publickey for backup from 192.0.2.10 port 50022 ssh2'}
    - {os: debian, expect: clean, program: sshd, message: 'Accepted publickey for alice from 192.0.2.10 port 50022 ssh2'}
`;

// ---- openlog-scanner (docs/contracts/scanner.md, D-162) ----

export const SCAN_KINDS = ["host", "domain", "image", "github", "network"] as const;

/** The server sends at most 100 runs at once. */
export const SCAN_JOB_PAGE_SIZES = [20, 50, 100] as const;

/** Colour of how a run ended. Only a complete one is good news: the others leave findings as they were. */
export function scanVariant(status: string): "success" | "warning" | "destructive" | "muted" {
  return status === "complete" ? "success" : status === "partial" ? "warning" : status === "failed" ? "destructive" : "muted";
}

/** A scanner asks for work every minute, or reports every half minute while it scans; after ten minutes of silence it is away. */
export const SCANNER_AWAY_MS = 10 * 60_000;

export function scannerIsAway(lastSeenAt: string, now = Date.now()): boolean {
  return now - Date.parse(lastSeenAt) > SCANNER_AWAY_MS;
}

type ScannerState = { last_seen_at: string; key_revoked?: boolean; engines: { scan: string; ready: boolean }[] };

/** Whether a scan waits for an engine that no connected scanner has, such as OpenVAS where it was not installed. Without a scanner that says
 * what it can do the page already tells that, so this stays false. */
export function scanHasNoEngine(scan: string, scanners: ScannerState[], now = Date.now()): boolean {
  const live = scanners.filter((s) => !s.key_revoked && s.engines.length > 0 && !scannerIsAway(s.last_seen_at, now));
  return live.length > 0 && !live.some((s) => s.engines.some((e) => e.scan === scan && e.ready));
}

/** Reads a field that holds several values, separated by commas. */
export function splitList(text: string): string[] {
  return text
    .split(",")
    .map((x) => x.trim())
    .filter((x) => x !== "");
}

/** Status filter of the attacks; "active" is the default and stays out of the address. An attack has no accepted risk of its own. */
export const ATTACK_STATUS_FILTERS = ["active", "open", "acknowledged", "resolved", "all"] as const;
export type AttackStatusFilter = (typeof ATTACK_STATUS_FILTERS)[number];

/** Normalizes the untrusted address of the attacks list. */
export const parseAttackStatus = (v: unknown): AttackStatusFilter => oneOf(ATTACK_STATUS_FILTERS, v) ?? "active";

/** The filter as the API takes it. */
export function attackStatuses(s: AttackStatusFilter): string | undefined {
  return s === "active" ? "open,acknowledged" : s === "all" ? undefined : s;
}

/** What a finding can have in its context, in the order it is shown (docs/contracts/security.md §12). The phone shows the same order. */
export const CONTEXT_KEYS = [
  "known_exploited", "command_line", "process", "process_chain", "parent", "user", "target_user", "login_user", "login_method", "login_address", "login_at", "login_other_addresses",
  "remote_address", "remote_port", "container", "image", "systemd_unit", "file", "file_owner", "package", "sha256", "directory", "pid", "parent_pid",
] as const;

/** Ports as a person writes them, "22, 443"; null when one of them is none. The phone reads them the same way. */
export function parsePorts(text: string): number[] | null {
  const out: number[] = [];
  for (const part of text.split(/[\s,;]+/).filter(Boolean)) {
    const n = Number(part);
    if (!/^\d+$/.test(part) || n < 1 || n > 65535) return null;
    if (!out.includes(n)) out.push(n);
  }
  return out.sort((a, b) => a - b);
}

/** The open ports of an address, those that are not meant to be open first. */
export function exposedPorts(a: { ports: readonly number[] }, allowed: readonly number[]): { port: number; allowed: boolean }[] {
  return [...a.ports].map((port) => ({ port, allowed: allowed.includes(port) })).sort((x, y) => Number(x.allowed) - Number(y.allowed) || x.port - y.port);
}

/** Who an address belongs to, in one line: its name, its network and where that is registered. */
export function addressOwner(a: SecurityAddress): string {
  return [a.hostname, a.asn ? [`AS${a.asn}`, a.network_name].filter(Boolean).join(" ") : "", a.country].filter(Boolean).join(" · ");
}
