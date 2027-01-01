// Security findings, exceptions, rules, scans and settings (docs/contracts/security.md, D-161), and the security sensor with its
// outbound allowlist (docs/contracts/security-sensor.md, D-163). Query factories follow
// queries.ts; mutations are plain async functions for useMutation. Everything here needs an admin; the server enforces it.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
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
export type SecuritySensor = S["SecuritySensor"];
export type SecuritySensorDetail = S["SecuritySensorDetail"];
export type SecurityEvent = S["SecurityEvent"];
export type SecurityOutbound = S["SecurityOutbound"];
export type SecurityOutboundRule = SecurityOutbound["rules"][number];
export type SecurityOutboundProposal = SecurityOutbound["proposals"][number];
export type SecurityOutboundRuleInput = S["SecurityOutboundRuleInput"];

type FindingsQuery = NonNullable<operations["listSecurityFindings"]["parameters"]["query"]>;
export type SecurityFindingsFilter = Pick<FindingsQuery, "status" | "severity" | "source" | "kind" | "overdue" | "q" | "subject_type" | "subject_id">;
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

export const securitySettingsQuery = () =>
  queryOptions({
    queryKey: ["security", "settings"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/settings", { signal })),
  });

export async function updateSecuritySettings(input: SecuritySettings): Promise<SecuritySettings> {
  return unwrap(await api.PUT("/api/v1/security/settings", { body: input }));
}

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

export async function setSecurityOutboundAlerts(enabled: boolean): Promise<void> {
  expectOk(await api.PUT("/api/v1/security/outbound/alerts", { body: { enabled } }));
}
