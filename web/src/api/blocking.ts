// Addresses blocked at the organization's firewalls, and the firewalls (docs/contracts/blocking.md, D-178). Approving a block and setting up a firewall
// need an admin at a browser; the server asks for the password again.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { api, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];

export type SecurityBlock = S["SecurityBlock"];
export type SecurityBlockInput = S["SecurityBlockInput"];
export type SecurityBlockCheck = S["SecurityBlockCheck"];
export type SecurityBlockTarget = S["SecurityBlockTarget"];
export type SecurityFirewall = S["SecurityFirewall"];
export type SecurityFirewallInput = S["SecurityFirewallInput"];
export type SecurityFirewallKind = S["SecurityFirewallKind"];
export type SecurityFirewallList = S["SecurityFirewallList"];

/** Prefix of both lists: a block changes the counts of its firewall. */
export const BLOCKING_KEY = ["security", "blocking"] as const;
const REFRESH_MS = 15_000;

export const securityBlocksQuery = (state: "active" | "ended", page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: [...BLOCKING_KEY, "blocks", state, page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/blocks", { params: { query: { state, limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    refetchInterval: REFRESH_MS,
  });

export const securityFirewallsQuery = () =>
  queryOptions({
    queryKey: [...BLOCKING_KEY, "firewalls"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/firewalls", { signal })),
    refetchInterval: REFRESH_MS,
  });

export async function checkSecurityBlock(address: string): Promise<SecurityBlockCheck> {
  return unwrap(await api.POST("/api/v1/security/blocks/check", { body: { address } }));
}

export async function createSecurityBlock(input: SecurityBlockInput): Promise<SecurityBlock> {
  return unwrap(await api.POST("/api/v1/security/blocks", { body: input }));
}

export async function endSecurityBlock(id: string): Promise<SecurityBlock> {
  return unwrap(await api.POST("/api/v1/security/blocks/{id}/unblock", { params: { path: { id } } }));
}

export async function createSecurityFirewall(input: SecurityFirewallInput): Promise<SecurityFirewall> {
  return unwrap(await api.POST("/api/v1/security/firewalls", { body: input }));
}

export async function updateSecurityFirewall(id: string, input: SecurityFirewallInput): Promise<SecurityFirewall> {
  return unwrap(await api.PUT("/api/v1/security/firewalls/{id}", { params: { path: { id } }, body: input }));
}

export async function deleteSecurityFirewall(id: string, force: boolean): Promise<string[]> {
  return unwrap(await api.DELETE("/api/v1/security/firewalls/{id}", { params: { path: { id }, query: { force } } })).left_behind;
}

export async function checkSecurityFirewall(id: string): Promise<{ ok: boolean; error: string }> {
  return unwrap(await api.POST("/api/v1/security/firewalls/{id}/check", { params: { path: { id } } }));
}

export async function createSecurityFirewallToken(id: string): Promise<SecurityFirewall> {
  return unwrap(await api.POST("/api/v1/security/firewalls/{id}/token", { params: { path: { id } } }));
}

export async function revokeSecurityFirewallToken(id: string): Promise<SecurityFirewall> {
  return unwrap(await api.DELETE("/api/v1/security/firewalls/{id}/token", { params: { path: { id } } }));
}

export async function setSecurityProtected(list: string[]): Promise<string[]> {
  return unwrap(await api.PUT("/api/v1/security/firewalls/protected", { body: { protected: list } })).protected;
}
