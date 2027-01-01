// Vulnerabilities (docs/contracts/api.md "Vulnerabilities", D-142): read-only, like every other telemetry
// read. Query factories follow queries.ts.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];

export type VulnGroup = S["VulnGroup"];
export type VulnFinding = S["VulnFinding"];
export type VulnSeverity = S["VulnSeverity"];
export type VulnCatalogStatus = S["VulnCatalogStatus"];
export type ServiceVuln = S["ServiceVuln"];
export type ServicePackage = S["ServicePackage"];
export type ServicePackageReport = S["ServicePackageReport"];

/** The matcher runs hourly, so the screens refresh slowly. */
export const VULN_REFRESH_MS = 5 * 60_000;

export type VulnCoverage = S["VulnCoverage"];
export type VulnCoverageSummary = S["VulnCoverageSummary"];
export type VulnAnswer = S["VulnAnswer"];

export type VulnSort = "priority" | "severity" | "epss" | "advisory" | "score" | "hosts";

export const vulnerabilitiesQuery = (severity: VulnSeverity | undefined, list: ListState<VulnSort>, q = "") =>
  queryOptions({
    queryKey: ["vulnerabilities", "list", severity ?? "", q, list],
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/v1/vulnerabilities", { params: { query: { ...list, ...(severity ? { severity } : {}), ...(q ? { q } : {}) } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: VULN_REFRESH_MS,
  });

export type VulnWork = S["VulnWork"];
export type VulnWorkNote = S["VulnWorkNote"];
export type VulnWaiting = S["VulnWaiting"];

/** The findings as work to do (D-167): what to do now, or one of the counted groups. The server decides the order. */
export const vulnerabilityWorkQuery = (waiting: VulnWaiting | undefined, page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["vulnerabilities", "work", waiting ?? "", page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/vulnerabilities/work", { params: { query: { limit: page.limit, offset: page.offset, ...(waiting ? { waiting } : {}) } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: VULN_REFRESH_MS,
  });

export const vulnerabilityWorkItemQuery = (id: string) =>
  queryOptions({
    queryKey: ["vulnerabilities", "work-item", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/vulnerabilities/work/{id}", { params: { path: { id } }, signal })),
  });

export type VulnFindingSort = "priority" | "severity" | "epss" | "score" | "advisory" | "package" | "host" | "version" | "ecosystem";

export const vulnerabilityQuery = (id: string, list: ListState<VulnFindingSort>) =>
  queryOptions({
    queryKey: ["vulnerabilities", "one", id, list],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/vulnerabilities/{id}", { params: { path: { id }, query: { ...list } }, signal })),
    placeholderData: keepPreviousData,
    enabled: id !== "",
  });

export const hostVulnerabilitiesQuery = (hostId: string, list: ListState<VulnFindingSort>) =>
  queryOptions({
    queryKey: ["vulnerabilities", "host", hostId, list],
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/v1/hosts/{host_id}/vulnerabilities", { params: { path: { host_id: hostId }, query: { ...list } }, signal })),
    enabled: hostId !== "",
    placeholderData: keepPreviousData,
  });

/** What the catalog holds: an empty list means something different when the feed never synced. */
export const vulnerabilityCatalogQuery = () =>
  queryOptions({
    queryKey: ["vulnerabilities", "catalog"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/vulnerabilities/catalog/status", { signal })),
    retry: false,
  });

// ---- Libraries of applications (docs/contracts/apm.md §14, D-164) ----

export type ServiceVulnSort = "priority" | "severity" | "score" | "epss" | "package" | "service" | "first_seen";

export interface ServiceVulnFilter {
  service?: string;
  /** Exact when given: "" is a service without one. */
  namespace?: string;
  environment?: string;
  severity?: VulnSeverity;
}

export const serviceVulnerabilitiesQuery = (filter: ServiceVulnFilter, list: ListState<ServiceVulnSort>) =>
  queryOptions({
    queryKey: ["vulnerabilities", "apps", filter, list],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/service-vulnerabilities", { params: { query: { ...list, ...filter } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: VULN_REFRESH_MS,
  });

export type ServicePackageSort = "name" | "ecosystem" | "hosts";

export const servicePackagesQuery = (scope: { service: string; namespace?: string; environment?: string }, q: string, list: ListState<ServicePackageSort>) =>
  queryOptions({
    queryKey: ["vulnerabilities", "packages", scope, q, list],
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET("/api/v1/apm/services/{service}/packages", {
          params: { path: { service: scope.service }, query: { ...list, namespace: scope.namespace, environment: scope.environment, ...(q ? { q } : {}) } },
          signal,
        }),
      ),
    placeholderData: keepPreviousData,
  });
