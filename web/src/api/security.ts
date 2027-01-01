// Security findings, exceptions, log rules, scans and settings (docs/contracts/security.md, D-161). Query factories follow
// queries.ts; mutations are plain async functions for useMutation. Everything here needs an admin; the server enforces it.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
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

type FindingsQuery = NonNullable<operations["listSecurityFindings"]["parameters"]["query"]>;
export type SecurityFindingsFilter = Pick<FindingsQuery, "status" | "severity" | "source" | "kind" | "overdue" | "q">;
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
