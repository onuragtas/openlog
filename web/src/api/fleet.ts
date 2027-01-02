// Fleet (agent updates) API: docs/contracts/api.md "Fleet (agent updates)". Query factories follow
// queries.ts; mutations are plain async functions for useMutation. The server enforces permissions.
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";
import { api, expectOk, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];
export type FleetPolicy = S["FleetPolicy"];
export type FleetPolicyInput = S["FleetPolicyInput"];
export type FleetSummary = S["FleetSummary"];
export type FleetHost = S["FleetHost"];
export type FleetRollout = S["FleetRollout"];
export type FleetOverride = S["FleetOverride"];
export type MaintenanceWindow = S["MaintenanceWindow"];
export type FleetMode = S["FleetMode"];
export type FleetTarget = S["FleetTarget"];
export type FleetChannel = S["FleetChannel"];
export type FleetUpdateState = S["FleetUpdateState"];
export type FleetRolloutState = S["FleetRolloutState"];
export type FleetHostStatus = FleetHost["status"];
export type FleetPHPAgentMode = S["FleetPHPAgentMode"];
export type FleetPHPAgentPolicy = S["FleetPHPAgentPolicy"];
export type FleetHostPHPAgent = S["FleetHostPHPAgent"];
export type FleetPHPRuntime = S["FleetPHPRuntime"];
export type FleetPHPOverride = S["FleetPHPOverride"];
export type FleetPHPStatus = FleetHostPHPAgent["status"];
export type FleetPHPAccess = S["FleetPHPAccess"];
export type FleetPHPPoolAccess = S["FleetPHPPoolAccess"];
export type FleetJavaAgentMode = S["FleetJavaAgentMode"];
export type FleetJavaAgentPolicy = S["FleetJavaAgentPolicy"];
export type FleetHostJavaAgent = S["FleetHostJavaAgent"];
export type FleetHostProfiler = S["FleetHostProfiler"];
export type FleetJavaJVM = S["FleetJavaJVM"];
export type FleetJavaOverride = S["FleetJavaOverride"];
export type FleetJavaStatus = FleetHostJavaAgent["status"];

/** While a rollout is active the page follows it closely; otherwise it refreshes slowly. */
export const ACTIVE_REFRESH_MS = 3_000;
const IDLE_REFRESH_MS = 30_000;

export const fleetSummaryQuery = () =>
  queryOptions({
    queryKey: ["fleet", "summary"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/fleet/summary", { signal })),
    refetchInterval: (q) => (q.state.data?.current_rollout?.state === "active" ? ACTIVE_REFRESH_MS : IDLE_REFRESH_MS),
  });

export const fleetPolicyQuery = () =>
  queryOptions({
    queryKey: ["fleet", "policy"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/fleet/policy", { signal })),
  });

export const fleetRolloutsQuery = () =>
  queryOptions({
    queryKey: ["fleet", "rollouts"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/fleet/rollouts", { params: { query: { limit: 10 } }, signal })).rollouts,
    refetchInterval: IDLE_REFRESH_MS,
  });

export interface FleetHostFilter {
  q?: string;
  version?: string;
  state?: string;
}

export const FLEET_HOSTS_PAGE = 500;

export const fleetHostsQuery = (f: FleetHostFilter) =>
  infiniteQueryOptions({
    queryKey: ["fleet", "hosts", f.q ?? "", f.version ?? "", f.state ?? ""],
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET("/api/v1/fleet/hosts", {
          params: {
            query: {
              q: f.q || undefined,
              version: f.version || undefined,
              state: (f.state || undefined) as FleetUpdateState | undefined,
              limit: FLEET_HOSTS_PAGE,
              cursor: pageParam || undefined,
            },
          },
          signal,
        }),
      ),
    initialPageParam: "",
    getNextPageParam: (last) => last.next_cursor ?? undefined,
    refetchInterval: IDLE_REFRESH_MS,
  });

/**
 * One host's fleet entry (agent sync report), or null when the host never synced. `q` matches host_id substrings, so the
 * exact host is picked from the result. Callers without fleet access get an error and simply show nothing.
 */
export const fleetHostQuery = (hostId: string) =>
  queryOptions({
    queryKey: ["fleet", "host", hostId],
    queryFn: async ({ signal }) => {
      const page = unwrap(await api.GET("/api/v1/fleet/hosts", { params: { query: { q: hostId, limit: 50 } }, signal }));
      return page.hosts.find((h) => h.host_id === hostId) ?? null;
    },
    refetchInterval: IDLE_REFRESH_MS,
    retry: false,
  });

export async function saveFleetPolicy(policy: FleetPolicyInput): Promise<FleetPolicy> {
  return unwrap(await api.PUT("/api/v1/fleet/policy", { body: policy }));
}

export async function setHostOverride(hostId: string, action: "hold" | "pin", version?: string): Promise<FleetOverride> {
  return unwrap(await api.PUT("/api/v1/fleet/hosts/{host_id}/override", { params: { path: { host_id: hostId } }, body: { action, version } }));
}

export async function clearHostOverride(hostId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/fleet/hosts/{host_id}/override", { params: { path: { host_id: hostId } } }));
}

/** Per-host PHP agent mode instead of the policy's (php-agent.md §7.3). */
export async function setHostPHPAgentMode(hostId: string, mode: FleetPHPAgentMode): Promise<FleetPHPOverride> {
  return unwrap(await api.PUT("/api/v1/fleet/hosts/{host_id}/php-agent", { params: { path: { host_id: hostId } }, body: { mode } }));
}

export async function clearHostPHPAgentMode(hostId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/fleet/hosts/{host_id}/php-agent", { params: { path: { host_id: hostId } } }));
}

/** Per-host Java agent mode instead of the policy's (java-agent.md §2). */
export async function setHostJavaAgentMode(hostId: string, mode: FleetJavaAgentMode): Promise<FleetJavaOverride> {
  return unwrap(await api.PUT("/api/v1/fleet/hosts/{host_id}/java-agent", { params: { path: { host_id: hostId } }, body: { mode } }));
}

export async function clearHostJavaAgentMode(hostId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/fleet/hosts/{host_id}/java-agent", { params: { path: { host_id: hostId } } }));
}

export async function pauseRollout(id: string): Promise<FleetRollout> {
  return unwrap(await api.POST("/api/v1/fleet/rollouts/{id}/pause", { params: { path: { id } } }));
}

export async function resumeRollout(id: string): Promise<FleetRollout> {
  return unwrap(await api.POST("/api/v1/fleet/rollouts/{id}/resume", { params: { path: { id } } }));
}

/** Skips the remaining soak times: the rollout moves to its last wave (100 %). */
export async function deployRolloutNow(id: string): Promise<FleetRollout> {
  return unwrap(await api.POST("/api/v1/fleet/rollouts/{id}/deploy-now", { params: { path: { id } } }));
}

export async function rollbackFleet(toVersion: string): Promise<FleetRollout> {
  return unwrap(await api.POST("/api/v1/fleet/rollback", { body: { to_version: toVersion } }));
}
