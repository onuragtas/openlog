// Sudden changes that openlog finds without a rule: docs/contracts/alerting.md §8, api.md "Anomalies" (D-204).
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];
export type Anomaly = S["Anomaly"];
export type AnomalyDetail = S["AnomalyDetail"];
export type AnomalyArea = S["AnomalyArea"];
export type AnomalySignal = S["AnomalySignal"];
export type AnomalyUnit = S["AnomalyUnit"];
export type AnomalyCoverage = S["AnomalyCoverage"];
export type AnomalySettings = S["AnomalySettings"];
export type AnomalySettingsInput = S["AnomalySettingsInput"];
export type AnomalyExpectedScope = S["AnomalyExpectedScope"];

export const ANOMALY_AREAS: readonly AnomalyArea[] = ["service", "web", "host", "log"];
export const ANOMALY_PAGE = 50;

export interface AnomalyFilter {
  state: "active" | "ended" | "all";
  area?: AnomalyArea;
  offset?: number;
  limit?: number;
}

export const anomaliesQuery = (f: AnomalyFilter) =>
  queryOptions({
    queryKey: ["anomalies", "list", f.state, f.area ?? "", f.offset ?? 0, f.limit ?? ANOMALY_PAGE],
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/v1/anomalies", { params: { query: { state: f.state, area: f.area, limit: f.limit ?? ANOMALY_PAGE, offset: f.offset } }, signal })),
    refetchInterval: 60_000,
    placeholderData: keepPreviousData,
  });

export const anomalyQuery = (id: string) =>
  queryOptions({
    queryKey: ["anomalies", "one", id],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/anomalies/{id}", { params: { path: { id } }, signal })),
    refetchInterval: 60_000,
  });

export const anomalySettingsQuery = () =>
  queryOptions({
    queryKey: ["anomalies", "settings"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/anomalies/settings", { signal })),
  });

export async function updateAnomalySettings(input: AnomalySettingsInput): Promise<AnomalySettings> {
  return unwrap(await api.PUT("/api/v1/anomalies/settings", { body: input }));
}

export async function markAnomalyExpected(id: string, scope: AnomalyExpectedScope): Promise<Anomaly> {
  return unwrap(await api.POST("/api/v1/anomalies/{id}/expected", { params: { path: { id } }, body: { scope } }));
}
