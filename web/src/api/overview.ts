// The start page (docs/contracts/api.md "Overview", D-205).
import { keepPreviousData, queryOptions, type QueryClient } from "@tanstack/react-query";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];

export type Overview = S["Overview"];
export type OverviewItem = S["OverviewItem"];
export type OverviewChange = S["OverviewChange"];
export type OverviewStatus = S["OverviewStatus"];
export type OverviewCompared = S["OverviewCompared"];
export type OverviewFleetChart = S["OverviewFleetChart"];
export type OverviewAnomalyChart = S["OverviewAnomalyChart"];
export type OverviewLayout = S["OverviewLayout"];
export type OverviewRange = "1h" | "24h" | "7d";

export const overviewQuery = (range: OverviewRange) =>
  queryOptions({
    queryKey: ["overview", range],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/overview", { params: { query: { range } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: 60_000,
  });

export const overviewLayoutQuery = () =>
  queryOptions({
    queryKey: ["overview-layout"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/users/me/overview", { signal })),
    staleTime: 60_000,
  });

export async function putOverviewLayout(body: OverviewLayout): Promise<OverviewLayout> {
  return unwrap(await api.PUT("/api/v1/users/me/overview", { body }));
}

export const setOverviewLayout = (client: QueryClient, layout: OverviewLayout) => client.setQueryData(overviewLayoutQuery().queryKey, layout);
