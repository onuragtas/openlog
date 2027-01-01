// Host identity API: docs/contracts/host-identity.md, api.md "Host identity".
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";
import { api, expectOk, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];
export type HostIdentityMode = S["HostIdentityMode"];
export type HostIdentityOverview = S["HostIdentityOverview"];
export type HostIdentityHost = S["HostIdentityHost"];
export type HostIdentityKey = S["HostIdentityKey"];
export type HostIdentityFailure = S["HostIdentityFailure"];
export type HostIdentityState = "pending" | "unapproved" | "failing" | "revoked";
export type HostIdentityDecision = "approve" | "reject" | "revoke";

const REFRESH_MS = 30_000;

export const hostIdentityOverviewQuery = () =>
  queryOptions({
    queryKey: ["host-identity", "overview"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/host-identity", { signal })),
    refetchInterval: REFRESH_MS,
    // An older server, or static authentication, has no such endpoint: the section is simply not shown.
    retry: false,
  });

export const hostIdentitiesQuery = (state: HostIdentityState | "", q: string) =>
  infiniteQueryOptions({
    queryKey: ["host-identity", "hosts", state, q],
    queryFn: async ({ pageParam, signal }) =>
      unwrap(
        await api.GET("/api/v1/host-identity/hosts", {
          params: { query: { state: state || undefined, q: q || undefined, limit: 50, cursor: pageParam || undefined } },
          signal,
        }),
      ),
    initialPageParam: "",
    getNextPageParam: (last) => last.next_cursor ?? undefined,
    refetchInterval: REFRESH_MS,
  });

export const hostIdentityHostQuery = (hostId: string) =>
  queryOptions({
    queryKey: ["host-identity", "host", hostId],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/host-identity/hosts/{host_id}", { params: { path: { host_id: hostId } }, signal })),
    refetchInterval: REFRESH_MS,
    retry: false,
  });

export async function setHostIdentityMode(mode: HostIdentityMode): Promise<HostIdentityOverview> {
  return unwrap(await api.PUT("/api/v1/host-identity", { body: { mode } }));
}

/** The fingerprint names the key the decision is about: one that appeared meanwhile is never approved by accident. */
export async function decideHostKey(hostId: string, decision: HostIdentityDecision, fingerprint: string): Promise<HostIdentityHost> {
  const init = { params: { path: { host_id: hostId } }, body: { fingerprint } };
  switch (decision) {
    case "approve":
      return unwrap(await api.POST("/api/v1/host-identity/hosts/{host_id}/approve", init));
    case "reject":
      return unwrap(await api.POST("/api/v1/host-identity/hosts/{host_id}/reject", init));
    case "revoke":
      return unwrap(await api.POST("/api/v1/host-identity/hosts/{host_id}/revoke", init));
  }
}

export async function forgetHostIdentity(hostId: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/host-identity/hosts/{host_id}", { params: { path: { host_id: hostId } } }));
}
