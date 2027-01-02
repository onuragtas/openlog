// Security findings, exceptions, rules, scans and settings (docs/contracts/security.md, D-161), and the security sensor with its
// outbound allowlist (docs/contracts/security-sensor.md, D-163). Query factories follow
// queries.ts; mutations are plain async functions for useMutation. Everything here needs an admin; the server enforces it.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
import type { ReportDays } from "@/lib/security";
import { batches } from "@/lib/security-sensor";
import { resolveRange, type RangeSpec } from "@/lib/time";
import { api, expectOk, unwrap } from "./client";
import type { components, operations } from "./schema.gen";

type S = components["schemas"];

export type SecuritySeverity = S["SecuritySeverity"];
export type SecurityFindingStatus = S["SecurityFindingStatus"];
export type SecuritySubject = S["SecuritySubject"];
export type SecurityFinding = S["SecurityFinding"];
export type SecurityFindingDetail = S["SecurityFindingDetail"];
export type SecurityFindingList = S["SecurityFindingList"];
export type SecurityHistoryEntry = S["SecurityHistoryEntry"];
export type SecurityFindingStatusInput = S["SecurityFindingStatusInput"];
export type SecurityException = S["SecurityException"];
export type SecurityExceptionInput = S["SecurityExceptionInput"];
export type SecurityRule = S["SecurityRule"];
export type SecurityRuleList = S["SecurityRuleList"];
export type SecuritySettings = S["SecuritySettings"];
export type SecurityScan = S["SecurityScan"];
export type SecurityDeployment = S["SecurityDeployment"];
export type SecurityTimeline = S["SecurityTimeline"];
export type SecurityTimelineEvent = S["SecurityTimelineEvent"];
export type SecurityTimelineSource = S["SecurityTimelineSource"];
export type SecuritySensor = S["SecuritySensor"];
export type SecuritySensorDetail = S["SecuritySensorDetail"];
export type SecurityEvent = S["SecurityEvent"];
export type SecurityOutbound = S["SecurityOutbound"];
export type SecurityOutboundRule = SecurityOutbound["rules"][number];
export type SecurityOutboundProposal = SecurityOutbound["proposals"][number];
export type SecurityAddress = S["SecurityAddress"];
export type SecurityAddressSettings = S["SecurityAddressSettings"];
export type SecurityExposure = S["SecurityExposure"];
export type SecurityExposureInput = S["SecurityExposureInput"];
export type SecurityExposedAddress = S["SecurityExposedAddress"];
export type SecurityAddressSettingsInput = S["SecurityAddressSettingsInput"];
export type SecurityAttack = S["SecurityAttack"];
export type SecurityAttackDetail = S["SecurityAttackDetail"];
export type SecurityAttackStatusInput = S["SecurityAttackStatusInput"];
export type SecurityTelegram = S["SecurityTelegram"];
export type SecurityTelegramCode = S["SecurityTelegramCode"];
export type SecurityOutboundRuleInput = S["SecurityOutboundRuleInput"];

type FindingsQuery = NonNullable<operations["listSecurityFindings"]["parameters"]["query"]>;
export type SecurityFindingsFilter = Pick<FindingsQuery, "status" | "severity" | "source" | "kind" | "overdue" | "q" | "subject_type" | "subject_id" | "rule_id">;
export type SecurityFindingSort = NonNullable<FindingsQuery["sort"]>;

/** Lists refresh once a minute. A finding itself never does: every read of one is an audit event. */
export const SECURITY_REFRESH_MS = 60_000;

/** Prefix of every query here except a single finding, so that refreshing the lists after a change does not read findings again. */
export const SECURITY_LISTS_KEY = ["security"] as const;

export const securityFindingsQuery = (filter: SecurityFindingsFilter, list: ListState<SecurityFindingSort>) =>
  queryOptions({
    queryKey: ["security", "findings", filter, list],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/findings", { params: { query: { ...filter, ...list } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const securityFindingKey = (id: string) => ["security-finding", id] as const;

/**
 * One finding with its evidence. The server writes an audit event for every call ("who looked at this"), so it is read once per visit:
 * no interval, no focus or reconnect refetch, no auto-refresh. The answer is dropped when the screen closes, and opening it again is
 * another visit.
 */
export const securityFindingQuery = (id: string) =>
  queryOptions({
    queryKey: securityFindingKey(id),
    // Without the abort signal: a request that was sent is audited whether or not its answer is waited for.
    queryFn: async () => unwrap(await api.GET("/api/v1/security/findings/{id}", { params: { path: { id } } })),
    enabled: id !== "",
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

/** What happened around a finding. Audited like the finding itself, so it is read once per visit and window. */
export const securityTimelineQuery = (id: string, window: string) =>
  queryOptions({
    queryKey: ["security-timeline", id, window],
    queryFn: async () => unwrap(await api.GET("/api/v1/security/findings/{id}/timeline", { params: { path: { id }, query: { before: window, after: window } } })),
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

export async function setSecurityFindingStatus(input: SecurityFindingStatusInput): Promise<string[]> {
  return unwrap(await api.POST("/api/v1/security/findings/status", { body: input })).changed;
}

// ---- Attacks, addresses and Telegram accounts (docs/contracts/security.md §13 and §14, D-174). An older server answers 404. ----

export const securityAttacksQuery = (status: string | undefined, page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "attacks", status ?? "", page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/attacks", { params: { query: { status, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const securityAttackKey = (id: string) => ["security-attack", id] as const;

/** One attack. Audited like a finding, so it is read once per visit. */
export const securityAttackQuery = (id: string) =>
  queryOptions({
    queryKey: securityAttackKey(id),
    queryFn: async () => unwrap(await api.GET("/api/v1/security/attacks/{id}", { params: { path: { id } } })),
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

export async function setSecurityAttackStatus(id: string, input: SecurityAttackStatusInput): Promise<SecurityAttackDetail> {
  return unwrap(await api.POST("/api/v1/security/attacks/{id}/status", { params: { path: { id } }, body: input }));
}

export const securityAddressSettingsQuery = () =>
  queryOptions({
    queryKey: ["security", "addresses"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/addresses", { signal })),
  });

export async function updateSecurityAddressSettings(input: SecurityAddressSettingsInput): Promise<SecurityAddressSettings> {
  return unwrap(await api.PUT("/api/v1/security/addresses", { body: input }));
}

export const securityExposureQuery = () =>
  queryOptions({
    queryKey: ["security", "exposure"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/exposure", { signal })),
  });

export async function updateSecurityExposure(input: SecurityExposureInput): Promise<SecurityExposure> {
  return unwrap(await api.PUT("/api/v1/security/exposure", { body: input }));
}

/** While a code waits to be used, the answer is looked at often. */
export const securityTelegramQuery = (waiting: boolean) =>
  queryOptions({
    queryKey: ["security", "telegram"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/telegram", { signal })),
    refetchInterval: waiting ? 3_000 : SECURITY_REFRESH_MS,
  });

export async function createSecurityTelegramCode(channelId: string): Promise<SecurityTelegramCode> {
  return unwrap(await api.POST("/api/v1/security/telegram/code", { body: { channel_id: channelId } }));
}

export async function deleteSecurityTelegramLink(userId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/telegram/links/{user_id}", { params: { path: { user_id: userId } } }));
}

/** An empty user id clears the assignee. */
export async function assignSecurityFinding(id: string, userId: string): Promise<SecurityFindingDetail> {
  return unwrap(await api.PUT("/api/v1/security/findings/{id}/assignee", { params: { path: { id } }, body: { user_id: userId } }));
}

export async function addSecurityFindingNote(id: string, note: string): Promise<SecurityFindingDetail> {
  return unwrap(await api.POST("/api/v1/security/findings/{id}/notes", { params: { path: { id } }, body: { note } }));
}

export async function createSecurityException(findingId: string, input: SecurityExceptionInput): Promise<SecurityException> {
  return unwrap(await api.POST("/api/v1/security/findings/{id}/exception", { params: { path: { id: findingId } }, body: input }));
}

export const securityExceptionsQuery = (state: "active" | "ended", page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "exceptions", state, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/exceptions", { params: { query: { state, ...page } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function revokeSecurityException(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/exceptions/{id}", { params: { path: { id } } }));
}

export const securityRulesQuery = () =>
  queryOptions({
    queryKey: ["security", "rules"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/rules", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function createSecurityRule(source: string): Promise<SecurityRule> {
  return unwrap(await api.POST("/api/v1/security/rules", { body: { source } }));
}

export async function updateSecurityRule(id: string, source: string): Promise<SecurityRule> {
  return unwrap(await api.PUT("/api/v1/security/rules/{id}", { params: { path: { id } }, body: { source } }));
}

export async function deleteSecurityRule(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/rules/{id}", { params: { path: { id } } }));
}

export async function enableSecurityRule(id: string, enabled: boolean): Promise<void> {
  expectOk(await api.PUT("/api/v1/security/rules/{id}/enabled", { params: { path: { id } }, body: { enabled } }));
}

// ---- Writing a rule with a form (security.md §4.2, §4.3, D-197) ----

export type SecurityRuleForm = S["SecurityRuleForm"];
export type SecurityRuleGroup = S["SecurityRuleGroup"];
export type SecurityRuleRow = S["SecurityRuleRow"];
export type SecurityRuleSet = S["SecurityRuleSet"];
export type SecurityRuleMark = S["SecurityRuleMark"];
export type SecurityRuleExtract = S["SecurityRuleExtract"];
export type SecurityRuleTest = S["SecurityRuleTest"];
export type SecurityRuleProblem = S["SecurityRuleProblem"];
export type SecurityRuleConversion = S["SecurityRuleConversion"];
export type SecurityRulePreview = S["SecurityRulePreview"];
export type SecurityRulePreviewInput = S["SecurityRulePreviewInput"];
export type SecurityRulePreviewRun = S["SecurityRulePreviewRun"];
export type SecurityRulePreviewLine = S["SecurityRulePreviewLine"];
export type SecurityRulePreviewExample = S["SecurityRulePreviewExample"];
export type SecurityRuleReason = S["SecurityRuleReason"];
export type SecurityRuleLine = S["SecurityRuleLine"];
export type SecurityRuleRecentLine = S["SecurityRuleRecentLine"];

/** YAML to a form, a form to YAML, or a log line to a form to start from. */
export async function convertSecurityRule(body: { source: string; copy?: boolean } | { form: SecurityRuleForm } | { line: SecurityRuleLine }): Promise<SecurityRuleConversion> {
  return unwrap(await api.POST("/api/v1/security/rules/form", { body }));
}

export const securityRulePreviewQuery = (input: SecurityRulePreviewInput | null) =>
  queryOptions({
    queryKey: ["security-rule-preview", input],
    queryFn: async ({ signal }) => unwrap(await api.POST("/api/v1/security/rules/preview", { body: input!, signal })),
    enabled: input !== null,
    placeholderData: keepPreviousData,
    staleTime: Infinity,
    gcTime: 60_000,
    retry: false,
  });

export const securityRuleTemplatesQuery = (lang: "en" | "tr") =>
  queryOptions({
    queryKey: ["security-rule-templates", lang],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/rules/templates", { params: { query: { lang } }, signal })).templates,
    staleTime: Infinity,
    retry: false,
  });

export const securityRuleLinesQuery = (input: { q?: string; program?: string; hours: 1 | 24 | 168 }) =>
  queryOptions({
    queryKey: ["security-rule-lines", input],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/rules/lines", { params: { query: input }, signal })).lines,
    placeholderData: keepPreviousData,
    retry: false,
  });

export const securityScansQuery = () =>
  queryOptions({
    queryKey: ["security", "scans"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scans", { signal })).scans,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const securityComplianceQuery = () =>
  queryOptions({
    queryKey: ["security", "compliance"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/compliance", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const securitySettingsQuery = () =>
  queryOptions({
    queryKey: ["security", "settings"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/settings", { signal })),
  });

export async function updateSecuritySettings(input: SecuritySettings): Promise<SecuritySettings> {
  return unwrap(await api.PUT("/api/v1/security/settings", { body: input }));
}

// ---- openlog-scanner (docs/contracts/scanner.md, D-162) ----

export type SecurityScanner = S["SecurityScanner"];
export type SecurityScannerCode = S["SecurityScannerCode"];
export type SecurityScannerOptions = S["SecurityScannerOptions"];
export type SecurityScannerOptionsInput = S["SecurityScannerOptionsInput"];
export type SecurityScanSettings = S["SecurityScanSettings"];
export type SecurityScanSettingsInput = S["SecurityScanSettingsInput"];
export type SecurityScanTarget = S["SecurityScanTarget"];
export type SecurityScanTargetInput = S["SecurityScanTargetInput"];
export type SecurityScanTargetUpdate = S["SecurityScanTargetUpdate"];
export type SecurityScanKind = S["SecurityScanKind"];
export type SecurityScanJob = S["SecurityScanJob"];

/** A running scan moves every half minute. */
const SCANNER_REFRESH_MS = 15_000;

export const securityScannerQuery = () =>
  queryOptions({
    queryKey: ["security", "scanner", "status"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scanner", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function updateSecurityScanner(input: SecurityScanSettingsInput): Promise<SecurityScanSettings> {
  return unwrap(await api.PUT("/api/v1/security/scanner/settings", { body: input }));
}

export async function updateSecurityScannerOptions(input: SecurityScannerOptionsInput): Promise<SecurityScannerOptions> {
  return unwrap(await api.PUT("/api/v1/security/scanner/options", { body: input }));
}

export async function createSecurityScannerCode(): Promise<SecurityScannerCode> {
  return unwrap(await api.POST("/api/v1/security/scanner/codes", {}));
}

export async function deleteSecurityScannerCode(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/scanner/codes/{id}", { params: { path: { id } } }));
}

export async function removeSecurityScanner(id: string): Promise<{ key_revoked: boolean }> {
  return unwrap(await api.DELETE("/api/v1/security/scanner/scanners/{id}", { params: { path: { id } } }));
}

export const securityScanCandidatesQuery = () =>
  queryOptions({
    queryKey: ["security", "scanner", "candidates"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scanner/candidates", { signal })),
  });

export const securityScanTargetsQuery = () =>
  queryOptions({
    queryKey: ["security", "scanner", "targets"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scanner/targets", { signal })).targets,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function createSecurityScanTarget(input: SecurityScanTargetInput): Promise<SecurityScanTarget> {
  return unwrap(await api.POST("/api/v1/security/scanner/targets", { body: input }));
}

export async function updateSecurityScanTarget(id: string, input: SecurityScanTargetUpdate): Promise<SecurityScanTarget> {
  return unwrap(await api.PUT("/api/v1/security/scanner/targets/{id}", { params: { path: { id } }, body: input }));
}

export async function deleteSecurityScanTarget(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/scanner/targets/{id}", { params: { path: { id } } }));
}

export async function verifySecurityScanTarget(id: string): Promise<SecurityScanTarget> {
  return unwrap(await api.POST("/api/v1/security/scanner/targets/{id}/verify", { params: { path: { id } } }));
}

export async function runSecurityScanTarget(id: string): Promise<void> {
  expectOk(await api.POST("/api/v1/security/scanner/targets/{id}/run", { params: { path: { id } } }));
}

export const securityScanJobsQuery = (page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "scanner", "jobs", page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scanner/jobs", { params: { query: page }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SCANNER_REFRESH_MS,
  });

export async function cancelSecurityScanJob(id: string): Promise<void> {
  expectOk(await api.POST("/api/v1/security/scanner/jobs/{id}/cancel", { params: { path: { id } } }));
}

export const securityScanSuppressedQuery = (id: string) =>
  queryOptions({
    queryKey: ["security", "scanner", "suppressed", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/scanner/jobs/{id}/suppressed", { params: { path: { id } }, signal })).events,
  });
// ---- The security sensor ----

export const securitySensorsQuery = (q: string, page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "sensors", q, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/sensors", { params: { query: { q: q || undefined, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

/** The sensor of one host; a 404 means that the host has none, or that the server is older than the sensor. */
export const securitySensorQuery = (hostId: string) =>
  queryOptions({
    queryKey: ["security", "sensor", hostId],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/sensors/{host_id}", { params: { path: { host_id: hostId } }, signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function forgetSecuritySensor(hostId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/sensors/{host_id}", { params: { path: { host_id: hostId } } }));
}

export async function resetSecuritySensorBaseline(hostId: string): Promise<void> {
  expectOk(await api.POST("/api/v1/security/sensors/{host_id}/baseline", { params: { path: { host_id: hostId } } }));
}

/** Programs a host started and connections it opened in the range, newest first. An empty kind is both. */
export const securityEventsQuery = (hostId: string, filter: { kind: string; q: string; limit: number }, range: RangeSpec) =>
  queryOptions({
    queryKey: ["security", "events", hostId, filter, range],
    queryFn: async ({ signal }) => {
      const { from, to } = resolveRange(range, Date.now());
      return unwrap(
        await api.GET("/api/v1/security/events", {
          params: { query: { host_id: hostId, kind: filter.kind || undefined, q: filter.q || undefined, from: String(from), to: String(to), limit: filter.limit } },
          signal,
        }),
      );
    },
    placeholderData: keepPreviousData,
  });

export const securityOutboundQuery = () =>
  queryOptions({
    queryKey: ["security", "outbound"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/outbound", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

/** Stores decisions, as many at a time as the server takes, and answers with the allowlist as it is after the last of them. */
export async function decideSecurityOutbound(rules: readonly SecurityOutboundRuleInput[]): Promise<SecurityOutbound | undefined> {
  let latest: SecurityOutbound | undefined;
  for (const batch of batches(rules)) latest = unwrap(await api.POST("/api/v1/security/outbound/rules", { body: { rules: batch } }));
  return latest;
}

export async function deleteSecurityOutboundRule(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/outbound/rules/{id}", { params: { path: { id } } }));
}

export type SecurityInbound = S["SecurityInbound"];
export type SecurityInboundSettings = S["SecurityInboundSettings"];

/** Who is expected to connect from the internet, and what connected in the last day. */
export const securityInboundQuery = () =>
  queryOptions({
    queryKey: ["security", "inbound"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/inbound", { signal })),
    refetchInterval: false,
    meta: { autoRefresh: false },
  });

export async function updateSecurityInbound(input: SecurityInboundSettings): Promise<SecurityInboundSettings> {
  return unwrap(await api.PUT("/api/v1/security/inbound", { body: input }));
}

/** What the sensor wrote down around the times of a finding. Audited like the finding, so it is read once per visit. An older server answers 404: nothing is shown. */
export const securityEvidenceQuery = (id: string) =>
  queryOptions({
    queryKey: ["security-evidence", id],
    queryFn: async () => unwrap(await api.GET("/api/v1/security/findings/{id}/evidence", { params: { path: { id } } })),
    retry: false,
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

export async function setSecurityOutboundAlerts(input: { enabled: boolean; learned_counts?: boolean }): Promise<void> {
  expectOk(await api.PUT("/api/v1/security/outbound/alerts", { body: input }));
}

// ---- What the learning rules know, and what is expected (docs/contracts/security.md §4.1, D-183) ----

export type SecurityLearning = S["SecurityLearning"];
export type SecurityLearningRule = SecurityLearning["rules"][number];
export type SecurityLearningHost = S["SecurityLearningHost"];
export type SecurityLearnedEntry = S["SecurityLearnedEntry"];
export type SecurityExpectable = S["SecurityExpectable"];
export type SecurityExpectedEntry = S["SecurityExpectedEntry"];
export type SecurityExpectedInput = NonNullable<operations["addSecurityExpected"]["requestBody"]>["content"]["application/json"];
export type SecurityExpectedImport = operations["importSecurityExpected"]["responses"][200]["content"]["application/json"];

export const securityLearningQuery = (hostId?: string) =>
  queryOptions({
    queryKey: ["security", "learning", hostId ?? ""],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/learning", { params: { query: { host_id: hostId } }, signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function endSecurityLearning(what: { rule_id?: string; host_id?: string }): Promise<void> {
  expectOk(await api.POST("/api/v1/security/learning/end", { body: what }));
}

export async function setSecurityRuleMode(id: string, strict: boolean, severity: string): Promise<void> {
  expectOk(await api.PUT("/api/v1/security/rules/{id}/mode", { params: { path: { id } }, body: { strict, severity: severity as "" } }));
}

export const securityLearnedQuery = (ruleId: string, filter: { host_id?: string; q?: string }, page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "learned", ruleId, filter, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/learned", { params: { query: { rule_id: ruleId, host_id: filter.host_id, q: filter.q, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
  });

export async function removeSecurityLearned(ids: string[]): Promise<number> {
  return unwrap(await api.POST("/api/v1/security/learned/remove", { body: { ids } })).removed;
}

export const securityExpectedQuery = (state: "active" | "ended", page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "expected", state, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/expected", { params: { query: { state, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
  });

export async function addSecurityExpected(input: SecurityExpectedInput) {
  return unwrap(await api.POST("/api/v1/security/expected", { body: input }));
}

export async function importSecurityExpected(input: { text: string; reason: string; expires_at?: string; dry_run: boolean }): Promise<SecurityExpectedImport> {
  return unwrap(await api.POST("/api/v1/security/expected/import", { body: input }));
}

export async function endSecurityExpected(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/expected/{id}", { params: { path: { id } } }));
}

// ---- Custom checks (docs/contracts/custom-checks.md, D-175) ----

export type SecurityCheck = S["SecurityCheck"];
export type SecurityCheckDetail = S["SecurityCheckDetail"];
export type SecurityCheckDefinition = S["SecurityCheckDefinition"];
export type SecurityCheckQuery = S["SecurityCheckQuery"];
export type SecurityCheckWatch = S["SecurityCheckWatch"];
export type SecurityCheckState = S["SecurityCheckState"];
export type SecurityCheckHost = S["SecurityCheckHost"];
export type SecurityCheckTemplate = S["SecurityCheckTemplate"];
export type SecurityCheckTest = S["SecurityCheckTest"];

export const securityChecksQuery = () =>
  queryOptions({
    queryKey: ["security", "checks", "list"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/checks", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const securityCheckQuery = (id: string) =>
  queryOptions({
    queryKey: ["security", "checks", "one", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/checks/{id}", { params: { path: { id } }, signal })),
  });

export const securityCheckHostsQuery = () =>
  queryOptions({
    queryKey: ["security", "checks", "hosts"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/checks/hosts", { signal })).hosts,
  });

export const securityCheckTemplatesQuery = () =>
  queryOptions({
    queryKey: ["security", "checks", "templates"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/checks/templates", { signal })).templates,
    staleTime: Infinity,
  });

export async function createSecurityCheck(id: string, definition: SecurityCheckDefinition): Promise<SecurityCheckDetail> {
  return unwrap(await api.POST("/api/v1/security/checks", { body: { id, definition } }));
}

export async function updateSecurityCheck(id: string, version: number, definition: SecurityCheckDefinition): Promise<SecurityCheckDetail> {
  return unwrap(await api.PUT("/api/v1/security/checks/{id}", { params: { path: { id } }, body: { version, definition } }));
}

export async function restoreSecurityCheck(id: string, version: number): Promise<SecurityCheckDetail> {
  return unwrap(await api.POST("/api/v1/security/checks/{id}/restore", { params: { path: { id } }, body: { version } }));
}

export async function enableSecurityCheck(id: string, enabled: boolean): Promise<void> {
  expectOk(await api.PUT("/api/v1/security/checks/{id}/enabled", { params: { path: { id } }, body: { enabled } }));
}

export async function deleteSecurityCheck(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/checks/{id}", { params: { path: { id } } }));
}

/** Asks the host to run the query once, and waits for its answer. */
export async function testSecurityCheck(hostId: string, query: SecurityCheckQuery, pollMs = 1500): Promise<SecurityCheckTest> {
  let test = unwrap(await api.POST("/api/v1/security/checks/tests", { body: { host_id: hostId, query } }));
  while (test.status === "queued" || test.status === "running") {
    await new Promise((resolve) => setTimeout(resolve, pollMs));
    test = unwrap(await api.GET("/api/v1/security/checks/tests/{test_id}", { params: { path: { test_id: test.id } } }));
  }
  return test;
}

// ---- Watching the watcher (docs/contracts/security-operations.md, D-185). An older server answers 404. ----

export type SecurityExceptionPattern = S["SecurityExceptionPattern"];
export type SecurityExceptionPatternInput = S["SecurityExceptionPatternInput"];
export type SecurityProtectionChange = S["SecurityProtectionChange"];
export type SecurityCoverage = S["SecurityCoverage"];
export type SecurityCoverageArea = SecurityCoverage["areas"][number];
export type SecurityCoverageHost = SecurityCoverage["hosts"][number];
export type SecurityLog = S["SecurityLog"];
export type SecurityImportFile = S["SecurityImportFile"];
export type SecurityImportReport = S["SecurityImportReport"];

export const securityPatternsQuery = (state: "active" | "ended", page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "patterns", state, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/exception-patterns", { params: { query: { state, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function createSecurityPattern(input: SecurityExceptionPatternInput): Promise<{ accepted: number }> {
  return unwrap(await api.POST("/api/v1/security/exception-patterns", { body: input }));
}

/** How many open findings a pattern would accept; nothing is stored. */
export async function previewSecurityPattern(input: { rule_id: string; host_id: string; item: string }): Promise<{ findings: number; examples: string[] }> {
  return unwrap(await api.POST("/api/v1/security/exception-patterns/preview", { body: input }));
}

export async function endSecurityPattern(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/exception-patterns/{id}", { params: { path: { id } } }));
}

/** "This is expected" for a port or a connection; answers how many findings that closed. */
export async function allowSecurityFinding(id: string, input: { every_host: boolean; note: string }): Promise<number> {
  return unwrap(await api.POST("/api/v1/security/findings/{id}/allow", { params: { path: { id } }, body: input })).closed;
}

export const securityProtectionQuery = (page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "protection", page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/protection/changes", { params: { query: { limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function undoSecurityProtection(id: string): Promise<SecurityProtectionChange> {
  return unwrap(await api.POST("/api/v1/security/protection/changes/{id}/undo", { params: { path: { id } } }));
}

export type SecurityReport = S["SecurityReport"];
export type SecurityFixTimes = S["SecurityFixTimes"];

/** Not asked again by itself: a report says what was known when it was made. */
export const securityReportQuery = (days: ReportDays) =>
  queryOptions({
    queryKey: ["security", "report", days],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/report", { params: { query: { days } }, signal })),
    staleTime: 0,
  });

export const securityCoverageQuery = () =>
  queryOptions({
    queryKey: ["security", "coverage"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/coverage", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const SECURITY_LOG_PAGE = 100;

/** One page of the kept log lines. A further page is asked with the `to` of the first answer, so that lines that arrive meanwhile move nothing. */
export const securityLogQuery = (filter: { host_id?: string; q?: string; from: string; to?: string; offset: number }) =>
  queryOptions({
    queryKey: ["security", "log", filter],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/log", { params: { query: { host_id: filter.host_id, q: filter.q, from: filter.from, to: filter.to, limit: SECURITY_LOG_PAGE, offset: filter.offset } }, signal })),
    placeholderData: keepPreviousData,
  });

export async function importSecurity(file: SecurityImportFile, dryRun: boolean): Promise<SecurityImportReport> {
  return unwrap(await api.POST("/api/v1/security/import", { body: { file, dry_run: dryRun } }));
}

export type SecurityPort = S["SecurityPort"];
export type SecurityPortInput = NonNullable<operations["expectSecurityPort"]["requestBody"]>["content"]["application/json"];

export const securityPortsQuery = (filter: { state?: SecurityPort["state"]; host_id?: string; q?: string }, page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "ports", filter, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/ports", { params: { query: { state: filter.state, host_id: filter.host_id, q: filter.q, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
  });

export async function expectSecurityPort(input: SecurityPortInput): Promise<SecurityPort> {
  return unwrap(await api.POST("/api/v1/security/ports", { body: input }));
}

export async function removeSecurityPort(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/ports/{id}", { params: { path: { id } } }));
}
