// MSW handlers for the security endpoints (internal/api/security.go, docs/contracts/security.md): findings of the log rules and of a
// scanner in every status, exceptions, rules, scans and settings, with the server's roles, transitions and limits. One finding carries
// markup and a javascript: reference, because that is what an attacker would send.
import { http, HttpResponse, type HttpResponseResolver } from "msw";
import type {
  SecurityException,
  SecurityFinding,
  SecurityFindingDetail,
  SecurityFindingStatus,
  SecurityHistoryEntry,
  SecurityRule,
  SecurityScan,
  SecuritySettings,
  SecurityScanJob,
  SecurityScanSettings,
  SecurityScanSettingsInput,
  SecurityScanner,
  SecurityScannerCode,
  SecurityScannerOptions,
  SecurityScannerOptionsInput,
  SecurityScanTarget,
  SecurityScanTargetInput,
  SecurityScanTargetUpdate,
  SecurityTimeline,
  SecurityTimelineEvent,
} from "@/api/security";
import type { components } from "@/api/schema.gen";
import { authenticate, mockMembers, mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { pageOf } from "./list";

const API = "*/api/v1/security";
const DAY = 86_400_000;
const HOUR = 3_600_000;
const GRACE_ID = "7c1e2d9a-3b4f-4e5a-8b6c-000000000002";

const STATUS = { invalid_argument: 400, permission_denied: 403, not_found: 404, failed_precondition: 409, already_exists: 409 } as const;
export const fail = (code: keyof typeof STATUS, message: string) => HttpResponse.json({ error: { code, message } }, { status: STATUS[code] });

const fid = (n: number) => `5ec00000-0000-4000-8000-${String(n).padStart(12, "0")}`;
export const MOCK_FINDING_IDS = { login: fid(1), hostile: fid(2), image: fid(3), sudo: fid(4), accepted: fid(5), resolved: fid(6), stale: fid(7) };
export const MOCK_ATTACK_ID = "a77ac000-0000-4000-8000-000000000001";
export const MOCK_EXCEPTION_ID = "5ece0000-0000-4000-8000-000000000001";

const BUILTIN_RULE = `title: SSH password login after repeated failures
id: openlog.ssh-success-after-failures
level: critical
logsource:
  product: linux
  service: sshd
detection:
  selection:
    message|startswith: 'Accepted password for '
  condition: selection
`;
const OWN_RULE = `title: Backup account signed in over SSH
id: custom.backup-account-login
level: high
logsource:
  product: linux
  service: sshd
detection:
  selection:
    message|contains|all: ['Accepted ', ' for backup from ']
  condition: selection
`;

interface MockSecurity {
  findings: SecurityFindingDetail[];
  exceptions: SecurityException[];
  rules: SecurityRule[];
  scans: SecurityScan[];
  settings: SecuritySettings;
  scanAvailable: boolean;
  scanSettings: SecurityScanSettings;
  scanOptions: SecurityScannerOptions;
  scanCode: SecurityScannerCode | null;
  scanners: NonNullable<SecurityScanner["scanners"]>;
  scanTargets: SecurityScanTarget[];
  scanJobs: SecurityScanJob[];
  /** Reads of a single finding: the server audits each one. */
  views: string[];
  seq: number;
}

function seed(): MockSecurity {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const opened = (ms: number, severity: string): SecurityHistoryEntry => ({ at: ago(ms), kind: "opened", actor_email: "", actor_api_key_name: "", note: "", details: { severity } });
  const finding = (f: Partial<SecurityFindingDetail> & Pick<SecurityFindingDetail, "id" | "title" | "severity" | "subject">): SecurityFindingDetail => {
    const openedAt = f.opened_at ?? ago(2 * HOUR);
    return {
      source: "rules", rule_id: "openlog.ssh-success-after-failures", kind: "event", item: "", status: "open", assignee_user_id: "", assignee_email: "",
      first_seen_at: openedAt, last_seen_at: ago(HOUR), occurrences: 1, opened_at: openedAt, due_at: formatTs(now + DAY), overdue: false, exception: null,
      description: "", remediation: "", references: [], scope: "", allow_kind: "", host_verified: null, reopen_count: 0, acknowledged_at: null, acknowledged_by_email: "",
      resolved_at: null, resolved_by_email: "", resolve_reason: "", evidence: [], history: [opened(2 * HOUR, f.severity)], ...f,
    };
  };
  const web = { type: "host", id: HOST_IDS.web, name: "web-1.shop.internal" };
  const exception: SecurityException = {
    id: MOCK_EXCEPTION_ID, finding_id: MOCK_FINDING_IDS.accepted, finding_title: "PermitRootLogin is enabled", finding_severity: "medium", subject: { ...web },
    reason: "Needed until the migration of the old backup job is finished.", owner_user_id: GRACE_ID, owner_email: "grace@example.com",
    created_by_email: "admin@openlog.local", created_at: ago(4 * DAY), expires_at: formatTs(now + 12 * DAY), ended_at: null, end_reason: "",
  };
  return {
    findings: [
      finding({
        id: MOCK_FINDING_IDS.login, title: "SSH password login after repeated failures: root from 203.0.113.7", severity: "critical", subject: web, item: "root from 203.0.113.0/24",
        blockable_addresses: ["203.0.113.7", "203.0.113.5"], host_verified: true, occurrences: 3, assignee_user_id: GRACE_ID, assignee_email: "grace@example.com",
        description: "An address failed to log in at least 5 times within 30 minutes and then succeeded with a password: a guessed or leaked password looks like this.",
        remediation: "Treat the account as taken over until its owner confirms the login: lock it, close its sessions, change the password and look at what was done.",
        references: ["https://attack.mitre.org/techniques/T1110/"],
        evidence: [
          { at: ago(2 * HOUR), text: "Failed password for root from 203.0.113.7 port 50112 ssh2", attributes: { user: "root", src_ip: "203.0.113.7" } },
          { at: ago(HOUR), text: "Accepted password for root from 203.0.113.7 port 50130 ssh2", attributes: { user: "root", src_ip: "203.0.113.7" } },
        ],
        attack_id: MOCK_ATTACK_ID,
        context: { user: "root", login_method: "password", remote_address: "203.0.113.7", remote_port: "50130", from_a_newer_server: "<u>new</u>" },
        addresses: [
          {
            address: "203.0.113.7", public: true, hostname: "<i>host</i>.example.net", asn: 64500, network: "203.0.113.0/24", network_name: "EXAMPLE-NET", country: "NL",
            lists: [{ list: "spamhaus-drop", kind: "hijacked" }], host: null, scanner: false, report: { score: 87, reports: 1200, last_reported_at: ago(HOUR), usage_type: "Data Center" }, checked_at: ago(HOUR),
          },
          { address: "10.0.0.7", public: false, hostname: "", asn: 0, network: "", network_name: "", country: "", lists: [], host: { type: "host", id: HOST_IDS.db, name: "db-1.shop.internal" }, scanner: true, report: null, checked_at: null },
        ],
      }),
      finding({
        // What an attacker controls ends up in every one of these texts.
        id: MOCK_FINDING_IDS.hostile, title: 'Unexpected use of sudo: <img src=x onerror="alert(1)"> as root', severity: "medium", subject: web, item: "<b>bob</b> as root",
        rule_id: "openlog.sudo-new-user", due_at: ago(DAY), overdue: true, opened_at: ago(31 * DAY), description: "**Not bold** [not a link](https://example.com)",
        references: ["https://example.com/advisory", "javascript:alert(document.cookie)"],
        evidence: [{ at: ago(31 * DAY), text: '<script>alert("evidence")</script> : TTY=pts/0 ; USER=root ; COMMAND=/bin/sh', attributes: { user: "<i>bob</i>" } }],
      }),
      finding({
        id: MOCK_FINDING_IDS.image, title: "libexample 1.2.3 is affected by CVE-2026-0001", severity: "high", kind: "state", source: "image-scan", rule_id: "CVE-2026-0001",
        subject: { type: "image", id: "registry.example.com/shop/web:1.8.2", name: "shop/web:1.8.2" }, item: "libexample", scope: "registry:shop", occurrences: 4,
        opened_at: ago(3 * DAY), due_at: formatTs(now + 4 * DAY), remediation: "Build the image again on a base image that has libexample 1.2.4.",
        references: ["https://example.com/CVE-2026-0001"],
      }),
      finding({
        id: MOCK_FINDING_IDS.sudo, title: "Unexpected use of sudo: alice as postgres", severity: "medium", status: "acknowledged", rule_id: "openlog.sudo-new-user", item: "alice as postgres",
        expectable: { kind: "sudo", host_id: HOST_IDS.db, host_name: "db-1.shop.internal", user: "alice", network: "", target_user: "postgres", command: "/usr/bin/psql -c 'select 1'" },
        subject: { type: "host", id: HOST_IDS.db, name: "db-1.shop.internal" }, host_verified: false, due_at: formatTs(now + 20 * DAY), acknowledged_at: ago(HOUR), acknowledged_by_email: "grace@example.com",
        attack_id: MOCK_ATTACK_ID,
        deployments: [{ service: "checkout", namespace: "shop", environment: "production", version: "1.5.0", previous_version: "1.4.0", at: ago(2 * HOUR) }],
      }),
      finding({
        id: MOCK_FINDING_IDS.accepted, title: "PermitRootLogin is enabled", severity: "medium", kind: "state", source: "config-scan", rule_id: "ssh-root-login", subject: web, status: "accepted",
        scope: "hosts", due_at: formatTs(now + 10 * DAY), exception,
      }),
      finding({
        id: MOCK_FINDING_IDS.resolved, title: "A local account was created: deploy", severity: "low", subject: web, status: "resolved", rule_id: "openlog.account-created",
        due_at: formatTs(now + 80 * DAY), resolved_at: ago(DAY), resolved_by_email: "grace@example.com", resolve_reason: "manual",
      }),
      finding({
        id: MOCK_FINDING_IDS.stale, title: "The scan of registry:shop is overdue", severity: "info", kind: "state", source: "openlog", rule_id: "scan-overdue",
        subject: { type: "scan", id: "image-scan registry:shop", name: "" }, due_at: null,
      }),
    ],
    exceptions: [
      exception,
      { ...exception, id: "5ece0000-0000-4000-8000-000000000002", reason: "First try", created_at: ago(40 * DAY), expires_at: ago(10 * DAY), ended_at: ago(10 * DAY), end_reason: "expired" },
    ],
    rules: [
      {
        id: "openlog.ssh-success-after-failures", title: "SSH password login after repeated failures", description: "An address failed to log in at least 5 times and then succeeded with a password.",
        severity: "critical", builtin: true, enabled: true, learn_days: 0, references: ["https://attack.mitre.org/techniques/T1110/"], false_positives: ["Somebody who mistyped their own password several times."],
        source: BUILTIN_RULE, open_findings: 1, error: "", updated_by_email: "", updated_at: null,
      },
      {
        id: "openlog.sudo-new-user", title: "Unexpected use of sudo", description: "A user ran a command with sudo who has not done so on this host before.", severity: "medium", builtin: true, enabled: true,
        learn_days: 7, references: [], false_positives: ["A new administrator."], source: "title: Unexpected use of sudo\nid: openlog.sudo-new-user\n", open_findings: 2, error: "", updated_by_email: "", updated_at: null,
      },
      {
        id: "custom.backup-account-login", title: "Backup account signed in over SSH", description: "", severity: "high", builtin: false, enabled: false, learn_days: 0, references: [], false_positives: [],
        source: OWN_RULE, open_findings: 0, error: "", updated_by_email: "admin@openlog.local", updated_at: ago(5 * DAY),
      },
      {
        // The rules above answer as an older server does: without category and tags.
        id: "openlog.sensor-ssh-key", title: "SSH key added to an account", description: "An authorized_keys file got a new key.", severity: "high", builtin: true, enabled: true, learn_days: 0, references: [],
        false_positives: [], source: "title: SSH key added to an account\nid: openlog.sensor-ssh-key\n", category: "file_event", tags: ["attack.persistence", "attack.t1098.004"], open_findings: 0, error: "",
        updated_by_email: "", updated_at: null,
      },
    ],
    scanAvailable: true,
    scanSettings: {
      enabled: false, window: { start: "01:00", end: "06:00", days: [0, 1, 2, 3, 4, 5, 6], timezone: "UTC" }, max_minutes: 120, min_qod: 70, source_addresses: [],
      consent_version: 0, consent_email: "", consent_at: null,
    },
    scanOptions: {
      nuclei_rate: 30, nuclei_updates: true, disabled_scans: [], ct_url: "https://crt.sh", secrets_configured: true,
      github: { api_url: "https://api.github.com", token_set: false, token_set_at: null, token_set_by_email: "", token_unreadable: false },
    },
    scanCode: null,
    scanners: [
      {
        id: "5ca00000-0000-4000-8000-000000000001", instance: "compose", version: "0.1.148", state: "", last_seen_at: formatTs(Date.now() - 30_000), enrolled: false, key_revoked: false,
        environment: { api_key: "", nuclei_rate: "10" },
        engines: [
          { scan: "openvas", name: "OpenVAS", version: "API 1", feed: "202612310547", ready: true, error: "" },
          { scan: "nuclei", name: "Nuclei", version: "v3.11.1", feed: "10.5.5", ready: false, error: "no templates" },
        ],
      },
    ],
    scanTargets: [
      {
        id: "7a000000-0000-4000-8000-000000000001", kind: "host", ref: "host-web-1", name: "web-1", address: "10.0.0.11", options: {}, enabled: true, interval_days: 7, verified_at: null,
        verify_method: "", verify_error: "", proof: null, created_by_email: "admin@example.com", created_at: ago(20 * DAY),
        scans: [{ scan: "openvas", next_run_at: ago(-5 * DAY), requested: false, last_status: "complete", last_finished_at: ago(2 * DAY), last_complete_at: ago(2 * DAY) }],
      },
      {
        id: "7a000000-0000-4000-8000-000000000002", kind: "domain", ref: "shop.example.com", name: "shop.example.com", address: "", options: {}, enabled: true, interval_days: 7, verified_at: null,
        verify_method: "", verify_error: "", proof: { record_name: "_openlog-scan.shop.example.com", url: "https://shop.example.com/.well-known/openlog-scan.txt", value: "openlog-scan=0123456789abcdef" },
        created_by_email: "admin@example.com", created_at: ago(DAY),
        scans: [
          { scan: "domain", next_run_at: ago(DAY), requested: false, last_status: "", last_finished_at: null, last_complete_at: null },
          { scan: "nuclei", next_run_at: ago(DAY), requested: false, last_status: "", last_finished_at: null, last_complete_at: null },
        ],
      },
    ],
    scanJobs: [
      {
        id: "7b000000-0000-4000-8000-000000000001", target_id: "7a000000-0000-4000-8000-000000000001", kind: "host", ref: "host-web-1", name: "web-1", scan: "openvas", status: "running",
        addresses: ["10.0.0.11"], instance: "compose", started_at: ago(4 * 60_000), deadline_at: ago(-60 * 60_000), finished_at: null, phase: "checking services", progress: 40, cancel_reason: "", error: "",
        findings: 0, suppressed: 2,
      },
      {
        id: "7b000000-0000-4000-8000-000000000002", target_id: "7a000000-0000-4000-8000-000000000001", kind: "host", ref: "host-web-1", name: "web-1", scan: "openvas", status: "partial",
        addresses: ["10.0.0.11"], instance: "compose", started_at: ago(DAY), deadline_at: ago(DAY - 60 * 60_000), finished_at: ago(DAY - 60 * 60_000), phase: "", progress: 70, cancel_reason: "",
        error: "stopped: the machine is under pressure: io pressure is 64% (limit 30%)", findings: 3, suppressed: 0,
      },
    ],
    scans: [
      { scanner: "image-scan", scope: "registry:shop", last_status: "failed", last_started_at: ago(30 * HOUR), last_finished_at: ago(30 * HOUR - 60_000), last_complete_at: ago(54 * HOUR), next_due_at: null, overdue: true },
      { scanner: "config-scan", scope: "hosts", last_status: "complete", last_started_at: ago(3 * HOUR), last_finished_at: ago(3 * HOUR - 60_000), last_complete_at: ago(3 * HOUR), next_due_at: formatTs(now + 23 * HOUR), overdue: false },
    ],
    settings: { fix_days: { critical: 1, high: 7, medium: 30, low: 90 }, channel_ids: [], digest_enabled: true, digest_hour: 8, digest_timezone: "UTC", notify_severity: "high", digest_daily: false, decoy_users: [], language: "", log_keep_days: 90 },
    views: [],
    seq: 100,
  };
}

let db = seed();

/** Turns the finding about sudo into one about a new port. */
export function mockPortFinding(): string {
  const f = db.findings.find((x) => x.id === MOCK_FINDING_IDS.sudo)!;
  Object.assign(f, { rule_id: "openlog.host-new-port", title: "New listening port: tcp 4444 by /tmp/x", item: "tcp 4444 by /tmp/x", allow_kind: "port", expectable: undefined });
  return f.id;
}

/** Closes a finding as "this is expected" does. */
export function mockExpectFinding(id: string, reason: string): boolean {
  const f = db.findings.find((x) => x.id === id);
  if (!f || f.status === "resolved") return false;
  Object.assign(f, { status: "resolved", resolved_at: formatTs(Date.now()), resolve_reason: "manual" });
  record(f, "resolved", `Expected: ${reason}`, { reason: "manual" });
  return true;
}

/** One control in every status; the real lists are longer (internal/security/compliance.go). */
export function mockCompliance(): components["schemas"]["SecurityCompliance"] {
  const check = (id: string, en: string, tr: string, x: { reason?: string; open?: number } = {}) => ({ id, title: { en, tr }, active: !x.reason, reason: x.reason ?? "", open: x.open ?? 0, accepted: 0 });
  const control = (id: string, en: string, tr: string, status: string, checks: ReturnType<typeof check>[], accepted = 0) => ({ id, title: { en, tr }, status, open: checks.reduce((n, c) => n + c.open, 0), accepted, checks });
  const vulns = check("host_vulnerabilities", "Known vulnerabilities in host packages", "Sunucu paketlerindeki bilinen açıklar", { open: 3 });
  const images = check("scan_image", "Scans of container images", "Container image taramaları", { reason: "outdated" });
  const inventory = check("host_inventory", "Host inventory and its changes", "Sunucu envanteri ve değişiklikleri");
  return {
    frameworks: [
      { id: "cis-v8", name: "CIS Controls v8", total: 153, controls: [
        control("1.1", "Know every server", "Her sunucuyu bil", "no_open_findings", [inventory]),
        control("7.5", "Scan internal systems for vulnerabilities", "İç sistemlerde açık tara", "open_findings", [vulns, images], 1),
        control("16.12", "Check source code for flaws", "Kaynak kodda hata ara", "not_monitored", [check("scan_code", "Scans of repositories", "Repo taramaları", { reason: "no_data" })]),
      ] },
      { id: "iso-27001-2022", name: "ISO/IEC 27001:2022 Annex A", total: 93, controls: [control("A.8.8", "Manage technical vulnerabilities", "Teknik açıkları yönet", "open_findings", [vulns, images])] },
    ],
    unmapped_open: 1,
    evaluated_at: formatTs(Date.now()),
  };
}

/** Restores the seed data (Vitest). */
/** A break-in as a timeline would show it: a probe that was answered, guessed passwords, the login, and what changed after it. */
function mockTimeline(f: SecurityFindingDetail, request: Request): SecurityTimeline {
  const span = { "15m": 15, "1h": 60, "6h": 360, "24h": 1440 }[new URL(request.url).searchParams.get("before") ?? "1h"] ?? 60;
  const at = Date.parse(f.last_seen_at);
  const min = (m: number) => formatTs(at + m * 60_000);
  const event = (m: number, e: Partial<SecurityTimelineEvent> & Pick<SecurityTimelineEvent, "source" | "type" | "relation">): SecurityTimelineEvent & { m: number } => ({
    m, time: min(m), until: null, not_before: null, title: "", severity: "", count: 1, service: "", address: "", trace_id: "", finding_id: "", details: {}, ...e,
  });
  const host = f.subject.type === "host";
  const all = [
    event(0, { source: "findings", type: "finding_event", relation: "this", title: f.evidence.at(-1)?.text ?? f.title, severity: f.severity, finding_id: f.id, details: { rule_id: f.rule_id } }),
    ...(host
      ? [
          event(-200, { source: "deployments", type: "deployment", relation: "service", title: "1.5.0", service: "checkout", details: { previous_version: "1.4.0", environment: "production", rollback: "false" } }),
          event(-42, { source: "requests", type: "request_probe", relation: "host", title: "/.env", until: min(-40), service: "checkout", address: "203.0.113.7", count: 31, trace_id: "5b8efff798038103d269b633813fc60c", details: { answered: "1", tool: "nikto/2.5" } }),
          event(-20, { source: "logins", type: "login_failed", relation: "address", title: "Failed password for root from 203.0.113.7 port 50112 ssh2", until: min(-11), count: 214, address: "203.0.113.7", details: { user: "root, admin" } }),
          event(4, { source: "errors", type: "error_group", relation: "host", title: '<img src=x onerror="alert(2)">', service: "checkout", count: 3, details: { error_type: "TypeError", new: "true", group_id: "00000000000000ff" } }),
          event(12, { source: "changes", type: "inventory_change", relation: "host", title: "tcp:0.0.0.0:4444", not_before: min(-48), details: { category: "listening_port", kind: "added", explained_by: "", during_deployment: "false" } }),
        ]
      : []),
  ].filter((e) => Math.abs(e.m) <= span);
  const count = (s: string) => all.filter((e) => e.source === s).length;
  const events = all.sort((a, b) => a.m - b.m).map(({ m: _, ...e }) => e);
  return {
    finding_id: f.id, at: min(0), from: min(-span), to: min(span), basis: "correlation", truncated: false, events,
    scope: { host_id: host ? f.subject.id : "", services: host ? ["checkout"] : [], addresses: host ? ["203.0.113.7"] : [] },
    sources: ["findings", "requests", "errors", "logins", "changes", "deployments", "host_events"].map((source) => ({
      source, count: count(source), truncated: false, message: "", status: source === "host_events" ? (host ? "unavailable" : "none") : host || source === "findings" ? "ok" : "none",
    })),
  };
}

export function resetMockSecurity(): void {
  db = seed();
}

/** The findings as they are now, for the attack made of them (mocks/security-attacks.ts). */
export const mockExceptions = () => db.exceptions.filter((x) => !x.ended_at);
export const mockFindings = (): SecurityFindingDetail[] => db.findings;

/** Ids of the findings that were opened, one entry per read, as the audit log would have them. */
export function mockFindingViews(): readonly string[] {
  return db.views;
}

export function mockSecuritySettings(): SecuritySettings {
  return db.settings;
}

type Info = Parameters<HttpResponseResolver>[0];

/** Every endpoint of this area needs an admin (internal/auth/roles.go security.read, security.write). */
export function admin(fn: (info: Info) => Response | Promise<Response>): HttpResponseResolver {
  return (info) => {
    const ctx = authenticate(info.request);
    if (ctx instanceof Response) return ctx;
    if (ctx.role !== "admin" && ctx.role !== "owner") return fail("permission_denied", `your role (${ctx.role}) does not allow this operation`);
    return fn(info);
  };
}

const idOf = (info: Info) => String(info.params.id ?? "");
export async function json<T>(request: Request): Promise<Partial<T>> {
  try {
    return ((await request.json()) as Partial<T>) ?? {};
  } catch {
    return {};
  }
}
export const noContent = () => new HttpResponse(null, { status: 204 });

const RANK: Record<string, number> = { info: 1, low: 2, medium: 3, high: 4, critical: 5 };
const FROM: Record<string, SecurityFindingStatus[]> = { acknowledged: ["open"], open: ["acknowledged", "resolved"], resolved: ["open", "acknowledged", "accepted"] };
const HISTORY_KIND: Record<string, string> = { acknowledged: "acknowledged", open: "reopened", resolved: "resolved" };

const LIST_KEYS = [
  "id", "source", "rule_id", "kind", "severity", "title", "subject", "item", "status", "assignee_user_id", "assignee_email", "first_seen_at", "last_seen_at", "occurrences", "opened_at", "due_at",
  "overdue", "exception", "attack_id",
] as const satisfies readonly (keyof SecurityFinding)[];
export const row = (f: SecurityFindingDetail) => Object.fromEntries(LIST_KEYS.map((k) => [k, f[k]]));

function record(f: SecurityFindingDetail, kind: string, note = "", details: Record<string, unknown> = {}) {
  f.history.unshift({ at: formatTs(Date.now()), kind, actor_email: mockUser().email, actor_api_key_name: "", note, details });
}

function endException(f: SecurityFindingDetail, reason: "revoked" | "replaced") {
  const e = db.exceptions.find((x) => x.finding_id === f.id && !x.ended_at);
  if (e) Object.assign(e, { ended_at: formatTs(Date.now()), end_reason: reason });
  f.exception = null;
}

/** Changes what the status allows to change, as the server does. */
export function changeMockFindings(ids: readonly string[], status: string, note = ""): string[] {
  const from = FROM[status] ?? [];
  const now = formatTs(Date.now());
  const changed = db.findings.filter((f) => ids.includes(f.id) && from.includes(f.status));
  for (const f of changed) {
    if (f.status === "accepted") endException(f, "revoked");
    if (status === "open" && f.status === "resolved") f.reopen_count += 1;
    Object.assign(f, {
      status: status,
      acknowledged_at: status === "acknowledged" ? now : status === "open" ? null : f.acknowledged_at,
      acknowledged_by_email: status === "acknowledged" ? mockUser().email : status === "open" ? "" : f.acknowledged_by_email,
      resolved_at: status === "resolved" ? now : null,
      resolved_by_email: status === "resolved" ? mockUser().email : "",
      resolve_reason: status === "resolved" ? "manual" : "",
      overdue: status === "resolved" ? false : !!f.due_at && Date.parse(f.due_at) < Date.now(),
    });
    record(f, HISTORY_KIND[status]!, note, status === "resolved" ? { reason: "manual" } : {});
  }
return changed.map((f) => f.id);
}

/** A stand-in for the rule compiler: enough of its checks, in its words, for the editor to show a refusal. */
function parseRule(source: string): { id: string; title: string; severity: string; description: string } | Response {
  const field = (name: string) => new RegExp(`^${name}:\\s*(.+)$`, "m").exec(source)?.[1]?.trim() ?? "";
  const id = field("id");
  if (!/^[a-z0-9][a-z0-9._-]{0,99}$/.test(id)) return fail("invalid_argument", "id: must match ^[a-z0-9][a-z0-9._-]{0,99}$");
  if (id.startsWith("openlog.")) return fail("invalid_argument", "id: ids that start with openlog. belong to the built-in rules");
  if (!field("title")) return fail("invalid_argument", "title: is required");
  const level = field("level");
  if (!["critical", "high", "medium", "low", "informational"].includes(level)) return fail("invalid_argument", "level: must be critical, high, medium, low or informational");
  if (!/^detection:/m.test(source)) return fail("invalid_argument", "detection.condition: is required and must be one expression");
  return { id, title: field("title"), severity: level === "informational" ? "info" : level, description: field("description") };
}

/** Mirrors the limits a server with OPENLOG_SAAS_MODE has (tests). */
export function setMockScannerAvailable(on: boolean): void {
  db.scanAvailable = on;
}

/** A machine runs the command of the code that is waiting (tests). */
export function connectMockScanner(instance: string): void {
  if (!db.scanCode) throw new Error("no code");
  db.scanners = [{ id: db.scanCode.id, instance, version: "0.1.157", state: "", last_seen_at: formatTs(Date.now()), engines: [], enrolled: true, key_revoked: false, environment: {} }, ...db.scanners];
  db.scanCode = null;
}

const findTarget = (id: unknown) => db.scanTargets.find((x) => x.id === id);

export const securityHandlers = [
  http.get(`${API}/scanner`, admin(() =>
    HttpResponse.json(
      db.scanAvailable
        ? {
            available: true, consent_version: 1, max_targets: 100, settings: db.scanSettings, options: db.scanOptions,
            pending_code: db.scanCode && { id: db.scanCode.id, created_by_email: db.scanCode.created_by_email, expires_at: db.scanCode.expires_at },
            scanners: db.scanners,
          }
        : { available: false, consent_version: 1, max_targets: 100 },
    ))),
  http.put(`${API}/scanner/settings`, admin(async ({ request }) => {
    const b = (await json<SecurityScanSettingsInput>(request)) as SecurityScanSettingsInput;
    if (b.enabled && db.scanSettings.consent_version < 1 && b.consent_version !== 1) return fail("invalid_argument", "consent_version: agree to version 1 of the text about what a scan does first");
    const consent = b.consent_version === 1 && db.scanSettings.consent_version < 1 ? { consent_version: 1, consent_email: mockUser().email, consent_at: formatTs(Date.now()) } : {};
    db.scanSettings = { ...db.scanSettings, ...b, consent_version: db.scanSettings.consent_version, ...consent };
    return HttpResponse.json(db.scanSettings);
  })),
  http.post(`${API}/scanner/codes`, admin(() => {
    db.scanCode = { id: crypto.randomUUID(), created_by_email: mockUser().email, expires_at: formatTs(Date.now() + 30 * 60_000) };
    return HttpResponse.json({ ...db.scanCode, code: `ole_${"0123456789abcdef".repeat(3)}` }, { status: 201 });
  })),
  http.delete(`${API}/scanner/codes/:id`, admin(({ params }) => {
    if (db.scanCode?.id !== params.id) return fail("not_found", "not found");
    db.scanCode = null;
    return new HttpResponse(null, { status: 204 });
  })),
  http.delete(`${API}/scanner/scanners/:id`, admin(({ params }) => {
    const before = db.scanners.length;
    db.scanners = db.scanners.filter((x) => x.id !== params.id);
    return before === db.scanners.length ? fail("not_found", "not found") : HttpResponse.json({ key_revoked: true });
  })),
  http.put(`${API}/scanner/options`, admin(async ({ request }) => {
    const b = (await json<SecurityScannerOptionsInput>(request)) as SecurityScannerOptionsInput;
    const url = b.github_api_url || "https://api.github.com";
    const old = db.scanOptions.github;
    if (b.github_token === undefined && old.token_set && url !== old.api_url) return fail("invalid_argument", `github_token: the stored token is for ${old.api_url} only`);
    const token = b.github_token === undefined ? old : { ...old, token_set: b.github_token !== "", token_set_at: b.github_token ? formatTs(Date.now()) : null, token_set_by_email: b.github_token ? mockUser().email : "" };
    db.scanOptions = { ...db.scanOptions, nuclei_rate: b.nuclei_rate || 30, nuclei_updates: b.nuclei_updates ?? true, disabled_scans: b.disabled_scans ?? [], ct_url: b.ct_url || "https://crt.sh", github: { ...token, api_url: url } };
    return HttpResponse.json(db.scanOptions);
  })),
  http.get(`${API}/scanner/candidates`, admin(() =>
    HttpResponse.json({ hosts: [{ host_id: "host-db-1", host_name: "db-1", addresses: ["10.0.0.12"] }], images: ["ghcr.io/acme/shop:1.4"], networks: [{ network: "10.0.0.0/24", hosts: 2 }] }))),
  http.get(`${API}/scanner/targets`, admin(() => HttpResponse.json({ targets: db.scanTargets }))),
  http.post(`${API}/scanner/targets`, admin(async ({ request }) => {
    const b = (await json<SecurityScanTargetInput>(request)) as SecurityScanTargetInput;
    if (db.scanTargets.some((x) => x.kind === b.kind && x.ref === b.ref)) return fail("already_exists", "this target exists already; a host is scanned on one address");
    const target: SecurityScanTarget = {
      id: crypto.randomUUID(), kind: b.kind, ref: b.ref, name: b.kind === "host" ? "db-1" : b.ref, address: b.address ?? "", options: b.options ?? {}, enabled: true, interval_days: b.interval_days ?? 7,
      verified_at: null, verify_method: "", verify_error: "", created_by_email: mockUser().email, created_at: formatTs(Date.now()), scans: [],
      proof: b.kind === "domain" ? { record_name: `_openlog-scan.${b.ref}`, url: `https://${b.ref}/.well-known/openlog-scan.txt`, value: "openlog-scan=0123456789abcdef" } : null,
    };
    db.scanTargets.push(target);
    return HttpResponse.json(target, { status: 201 });
  })),
  http.put(`${API}/scanner/targets/:id`, admin(async ({ params, request }) => {
    const target = findTarget(params.id);
    if (!target) return fail("not_found", "not found");
    return HttpResponse.json(Object.assign(target, (await json<SecurityScanTargetUpdate>(request)) as SecurityScanTargetUpdate));
  })),
  http.delete(`${API}/scanner/targets/:id`, admin(({ params }) => {
    db.scanTargets = db.scanTargets.filter((x) => x.id !== params.id);
    return new HttpResponse(null, { status: 204 });
  })),
  http.post(`${API}/scanner/targets/:id/verify`, admin(({ params }) => {
    const target = findTarget(params.id);
    if (!target) return fail("not_found", "not found");
    return HttpResponse.json(Object.assign(target, { verified_at: formatTs(Date.now()), verify_method: "dns" }));
  })),
  http.post(`${API}/scanner/targets/:id/run`, admin(({ params }) => {
    findTarget(params.id)?.scans.forEach((x) => (x.requested = true));
    return new HttpResponse(null, { status: 204 });
  })),
  http.get(`${API}/scanner/jobs`, admin(() => HttpResponse.json({ jobs: db.scanJobs, total: db.scanJobs.length, has_more: false }))),
  http.get(`${API}/scanner/jobs/:id/suppressed`, admin(() =>
    HttpResponse.json({
      events: [
        { rule_id: "acme.ssh-failure", host_id: "host-web-1", source_address: "10.0.0.5", at: formatTs(Date.now() - 60_000), text: "Failed password for invalid user OpenVASVT from 10.0.0.5 port 4 ssh2 <img src=x>" },
      ],
    }))),
  http.post(`${API}/scanner/jobs/:id/cancel`, admin(({ params }) => {
    const job = db.scanJobs.find((x) => x.id === params.id);
    if (job) job.cancel_reason = `stopped by ${mockUser().email}`;
    return new HttpResponse(null, { status: 204 });
  })),
  http.get(`${API}/findings`, admin(({ request }) => {
    const url = new URL(request.url);
    const p = url.searchParams;
    const among = (name: string, v: string) => !p.get(name) || p.get(name)!.split(",").includes(v);
    const text = (p.get("q") ?? "").toLowerCase();
    const rows = db.findings.filter(
      (f) => among("status", f.status) && among("severity", f.severity) && among("kind", f.kind) && among("source", f.source) && (p.get("overdue") !== "true" || f.overdue) &&
        among("rule_id", f.rule_id) && among("subject_type", f.subject.type) && among("subject_id", f.subject.id) &&
        [f.title, f.item, f.rule_id, f.subject.id, f.subject.name ?? ""].some((x) => x.toLowerCase().includes(text)),
    );
    const list = pageOf(url, rows, {
      severity: (f) => RANK[f.severity], last_seen: (f) => f.last_seen_at, first_seen: (f) => f.first_seen_at, due: (f) => f.due_at, title: (f) => f.title.toLowerCase(), subject: (f) => f.subject.name || f.subject.id,
    }, { sort: "severity", asc: ["due", "title", "subject"], limit: 50 });
    const active = db.findings.filter((f) => f.status === "open" || f.status === "acknowledged");
    const count = (xs: string[]) => xs.reduce<Record<string, number>>((n, x) => ({ ...n, [x]: (n[x] ?? 0) + 1 }), {});
    return HttpResponse.json({
      findings: list.rows.map(row), total: rows.length, has_more: list.has_more,
      summary: { by_status: count(db.findings.map((f) => f.status)), by_severity: count(active.map((f) => f.severity)), overdue: active.filter((f) => f.overdue).length, sources: [...new Set(db.findings.map((f) => f.source))].sort() },
    });
  })),
  http.post(`${API}/findings/status`, admin(async ({ request }) => {
    const b = await json<{ ids: string[]; status: string; note: string }>(request);
    const from = FROM[b.status ?? ""];
    if (!from) return fail("invalid_argument", "status: must be open, acknowledged or resolved");
    if (!b.ids?.length || b.ids.length > 200) return fail("invalid_argument", "ids: between 1 and 200 findings");
    return HttpResponse.json({ changed: changeMockFindings(b.ids, b.status!, b.note) });
  })),
  http.get(`${API}/findings/:id`, admin((info) => {
    const f = db.findings.find((x) => x.id === idOf(info));
    if (!f) return fail("not_found", "not found");
    db.views.push(f.id);
    return HttpResponse.json(f);
  })),
  http.get(`${API}/findings/:id/timeline`, admin((info) => {
    const f = db.findings.find((x) => x.id === info.params.id);
    if (!f) return fail("not_found", "not found");
    return HttpResponse.json(mockTimeline(f, info.request));
  })),
  http.put(`${API}/findings/:id/assignee`, admin(async (info) => {
    const f = db.findings.find((x) => x.id === idOf(info));
    if (!f) return fail("not_found", "not found");
    const userId = (await json<{ user_id: string }>(info.request)).user_id ?? "";
    const member = mockMembers().find((m) => m.user_id === userId);
    if (userId && !member) return fail("invalid_argument", "the user is not a member of this organization");
    Object.assign(f, { assignee_user_id: userId, assignee_email: member?.email ?? "" });
    record(f, "assigned", "", { assignee: member?.email ?? "" });
    return HttpResponse.json(f);
  })),
  http.post(`${API}/findings/:id/notes`, admin(async (info) => {
    const f = db.findings.find((x) => x.id === idOf(info));
    if (!f) return fail("not_found", "not found");
    const note = (await json<{ note: string }>(info.request)).note?.trim();
    if (!note) return fail("invalid_argument", "note: is required");
    record(f, "note", note);
    return HttpResponse.json(f);
  })),
  http.post(`${API}/findings/:id/exception`, admin(async (info) => {
    const f = db.findings.find((x) => x.id === idOf(info));
    if (!f) return fail("not_found", "not found");
    const b = await json<{ reason: string; owner_user_id: string; expires_at: string }>(info.request);
    if (!b.reason?.trim()) return fail("invalid_argument", "reason: is required");
    const owner = mockMembers().find((m) => m.user_id === b.owner_user_id);
    if (!owner) return fail("invalid_argument", "the user is not a member of this organization");
    const at = Date.parse(b.expires_at ?? "");
    if (!(at > Date.now() && at <= Date.now() + 90 * DAY)) return fail("invalid_argument", "expires_at: must be in the future and at most 90 days away");
    if (f.status === "resolved") return fail("failed_precondition", "the finding, exception or rule is not in a state that allows this");
    endException(f, "replaced");
    const e: SecurityException = {
      id: `5ece0000-0000-4000-8000-${String(++db.seq).padStart(12, "0")}`, finding_id: f.id, finding_title: f.title, finding_severity: f.severity, subject: f.subject, reason: b.reason.trim(),
      owner_user_id: owner.user_id, owner_email: owner.email, created_by_email: mockUser().email, created_at: formatTs(Date.now()), expires_at: formatTs(at), ended_at: null, end_reason: "",
    };
    db.exceptions.push(e);
    Object.assign(f, { status: "accepted", exception: e, overdue: false });
    record(f, "accepted", e.reason, { owner: owner.email, expires_at: e.expires_at });
    return HttpResponse.json(e, { status: 201 });
  })),

  http.get(`${API}/exceptions`, admin(({ request }) => {
    const url = new URL(request.url);
    const ended = url.searchParams.get("state") === "ended";
    const offset = Number(url.searchParams.get("offset") ?? 0);
    const limit = Number(url.searchParams.get("limit") ?? 50);
    const rows = db.exceptions
      .filter((x) => !!x.ended_at === ended)
      .sort((a, b) => (ended ? b.ended_at!.localeCompare(a.ended_at!) : a.expires_at.localeCompare(b.expires_at)));
    return HttpResponse.json({ exceptions: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.delete(`${API}/exceptions/:id`, admin((info) => {
    const e = db.exceptions.find((x) => x.id === idOf(info));
    if (!e) return fail("not_found", "not found");
    if (e.ended_at) return fail("failed_precondition", "the finding, exception or rule is not in a state that allows this");
    const f = db.findings.find((x) => x.id === e.finding_id)!;
    endException(f, "revoked");
    f.status = "open";
    record(f, "exception_revoked");
    return noContent();
  })),

  http.get(`${API}/rules`, admin(() =>
    HttpResponse.json({
      rules: db.rules,
      evaluation: [
        { stream: "builtin", evaluated_to: formatTs(Date.now() - 90_000), last_run_at: formatTs(Date.now() - 20_000), last_error: "" },
        { stream: "custom", evaluated_to: null, last_run_at: null, last_error: "" },
      ],
    }),
  )),
  http.post(`${API}/rules`, admin(async ({ request }) => {
    const source = (await json<{ source: string }>(request)).source ?? "";
    const r = parseRule(source);
    if (r instanceof Response) return r;
    if (db.rules.some((x) => x.id === r.id)) return fail("already_exists", "a rule with this id exists");
    const rule: SecurityRule = { ...r, builtin: false, enabled: true, learn_days: 0, references: [], false_positives: [], source, open_findings: 0, error: "", updated_by_email: mockUser().email, updated_at: formatTs(Date.now()) };
    db.rules.push(rule);
    return HttpResponse.json(rule, { status: 201 });
  })),
  http.put(`${API}/rules/:id/enabled`, admin(async (info) => {
    const r = db.rules.find((x) => x.id === idOf(info));
    if (!r) return fail("not_found", "not found");
    r.enabled = (await json<{ enabled: boolean }>(info.request)).enabled ?? r.enabled;
    return noContent();
  })),
  http.put(`${API}/rules/:id`, admin(async (info) => {
    const r = db.rules.find((x) => x.id === idOf(info) && !x.builtin);
    if (!r) return fail("not_found", "not found");
    const source = (await json<{ source: string }>(info.request)).source ?? "";
    const next = parseRule(source);
    if (next instanceof Response) return next;
    if (next.id !== r.id) return fail("invalid_argument", "id: cannot change: findings are kept by rule id");
    Object.assign(r, next, { source, updated_by_email: mockUser().email, updated_at: formatTs(Date.now()) });
    return HttpResponse.json(r);
  })),
  http.delete(`${API}/rules/:id`, admin((info) => {
    if (!db.rules.some((x) => x.id === idOf(info) && !x.builtin)) return fail("not_found", "not found");
    db.rules = db.rules.filter((x) => x.id !== idOf(info));
    return noContent();
  })),

  http.get(`${API}/scans`, admin(() => HttpResponse.json({ scans: db.scans }))),
  http.get(`${API}/compliance`, admin(() => HttpResponse.json(mockCompliance()))),
  http.get(`${API}/settings`, admin(() => HttpResponse.json(db.settings))),
  http.put(`${API}/settings`, admin(async ({ request }) => {
    const b = (await json<SecuritySettings>(request)) as SecuritySettings;
    for (const [severity, days] of Object.entries(b.fix_days)) if (!(days >= 1 && days <= 365)) return fail("invalid_argument", `fix_days.${severity}: must be between 1 and 365`);
    try {
      new Intl.DateTimeFormat("en", { timeZone: b.digest_timezone || "UTC" });
    } catch {
      return fail("invalid_argument", "digest_timezone: unknown IANA time zone");
    }
    db.settings = { ...db.settings, ...b, notify_severity: b.notify_severity ?? db.settings.notify_severity };
    return HttpResponse.json(db.settings);
  })),
];
