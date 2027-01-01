// DMARC reports (docs/contracts/dmarc.md) and where running programs come from (docs/contracts/program-origin.md), D-176. Like security.ts:
// everything needs an admin, and the server enforces it.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { api, expectOk, unwrap } from "./client";
import type { components, operations } from "./schema.gen";
import { SECURITY_REFRESH_MS } from "./security";

type S = components["schemas"];

export type Dmarc = S["SecurityDmarc"];
export type DmarcMailbox = S["SecurityDmarcMailbox"];
export type DmarcDomain = S["SecurityDmarcDomain"];
export type DmarcDomainDetail = S["SecurityDmarcDomainDetail"];
export type DmarcSource = DmarcDomainDetail["sources"][number];
export type DmarcResult = S["SecurityDmarcResult"];
export type DmarcInput = operations["updateSecurityDmarc"]["requestBody"]["content"]["application/json"];

export const dmarcQuery = () =>
  queryOptions({
    queryKey: ["security", "dmarc"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/dmarc", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const dmarcDomainQuery = (domain: string) =>
  queryOptions({
    queryKey: ["security", "dmarc", "domain", domain],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/dmarc/domains/{domain}", { params: { path: { domain } }, signal })),
  });

export async function updateDmarc(body: DmarcInput): Promise<Dmarc> {
  return unwrap(await api.PUT("/api/v1/security/dmarc/settings", { body }));
}

export async function readDmarcMailbox(fromStart: boolean): Promise<void> {
  expectOk(await api.POST("/api/v1/security/dmarc/read", { body: { from_start: fromStart } }));
}

/** Sends the file as it is: the server tells XML, gzip, zip and a saved e-mail apart. */
export async function uploadDmarcReport(file: Blob): Promise<DmarcResult> {
  return unwrap(
    await api.POST("/api/v1/security/dmarc/reports", {
      body: file as unknown as string,
      bodySerializer: (b) => b as unknown as Blob,
      headers: { "Content-Type": "application/octet-stream" },
    }),
  );
}

export async function allowDmarcSource(domain: string, network: string, note: string): Promise<DmarcDomainDetail> {
  return unwrap(await api.POST("/api/v1/security/dmarc/domains/{domain}/allowed", { params: { path: { domain } }, body: { network, note } }));
}

export async function deleteDmarcSource(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/dmarc/allowed/{id}", { params: { path: { id } } }));
}

export type Origin = S["SecurityOrigin"];
export type OriginState = S["SecurityOriginState"];
export type OriginProgram = S["SecurityOriginProgram"];
export type OriginInput = operations["updateSecurityOrigin"]["requestBody"]["content"]["application/json"];
export type OriginFilter = NonNullable<operations["listSecurityOriginPrograms"]["parameters"]["query"]>;
export type SecurityBuild = S["SecurityBuild"];

export const originQuery = () =>
  queryOptions({
    queryKey: ["security", "origin"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/origin", { signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const originProgramsQuery = (f: OriginFilter) =>
  queryOptions({
    queryKey: ["security", "origin", "programs", f],
    queryFn: async ({ signal }) =>
      unwrap(await api.GET("/api/v1/security/origin/programs", { params: { query: { host_id: f.host_id, verdict: f.verdict, q: f.q, limit: f.limit, offset: f.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: SECURITY_REFRESH_MS,
  });

export const buildsQuery = () =>
  queryOptions({
    queryKey: ["security", "builds"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/builds", { params: { query: { limit: 10 } }, signal })),
    refetchInterval: SECURITY_REFRESH_MS,
  });

export async function updateOrigin(body: OriginInput): Promise<Origin> {
  return unwrap(await api.PUT("/api/v1/security/origin/settings", { body }));
}

export async function acceptOrigin(reason: string): Promise<{ accepted: number }> {
  return unwrap(await api.POST("/api/v1/security/origin/accept", { body: { reason } }));
}
