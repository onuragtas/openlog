// Machines on the organization's networks that have no agent (docs/contracts/discovery.md, D-179).
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { ListState } from "@/lib/list";
import { api, unwrap } from "./client";
import type { components, operations } from "./schema.gen";

type S = components["schemas"];

export type Machine = S["Machine"];
export type MachineList = S["MachineList"];
export type MachineState = S["MachineState"];
export type DiscoveryStatus = S["DiscoveryStatus"];
export type MachineDecision = operations["decideMachines"]["requestBody"]["content"]["application/json"];
export type MachineSort = NonNullable<NonNullable<operations["listMachines"]["parameters"]["query"]>["sort"]>;

export const MACHINES_KEY = ["machines"] as const;

export const machinesQuery = (filter: { state?: string; q?: string }, list: ListState<MachineSort>) =>
  queryOptions({
    queryKey: ["machines", "list", filter, list],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/machines", { params: { query: { ...filter, ...list } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: 60_000,
  });

export const hostsWithoutSensorQuery = () =>
  queryOptions({
    queryKey: ["machines", "without-sensor"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/machines/without-sensor", { signal })),
  });

export const decideMachines = async (body: MachineDecision) => unwrap(await api.PUT("/api/v1/machines/state", { body }));

export const updateDiscoverySettings = async (body: { alert_new: boolean }) => unwrap(await api.PUT("/api/v1/machines/settings", { body }));
