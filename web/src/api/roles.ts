import type { components } from "./schema.gen";

export type Role = components["schemas"]["Role"];

export const ROLES: readonly Role[] = ["owner", "admin", "member", "viewer"];

const RANK: Record<Role, number> = { viewer: 1, member: 2, admin: 3, owner: 4 };

export type Permission =
  | "license_keys.list"
  | "api_keys.list"
  | "api_keys.create"
  | "api_keys.create_writing"
  | "org.update"
  | "members.manage"
  | "invitations.manage"
  | "license_keys.manage"
  | "api_keys.revoke_any"
  | "browser_keys.list"
  | "browser_keys.manage"
  | "source_maps.list"
  | "source_maps.manage"
  | "symbols.manage"
  | "audit.read"
  | "fleet.manage"
  | "updates.request"
  | "alerts.write"
  | "alerts.manage"
  | "cloud_connections.manage"
  | "disk_space.read"
  | "security.read"
  | "security.write";

/** Mirrors internal/auth/roles.go. The server enforces permissions; the UI only hides actions. */
const MIN_ROLE: Record<Permission, Role> = {
  "license_keys.list": "member",
  "api_keys.list": "member",
  "api_keys.create": "member",
  // An API key above viewer changes configuration, so only admins and owners may create one (D-133).
  "api_keys.create_writing": "admin",
  "org.update": "admin",
  "members.manage": "admin",
  "invitations.manage": "admin",
  "license_keys.manage": "admin",
  "api_keys.revoke_any": "admin",
  "browser_keys.list": "member",
  // A browser key is public, but issuing one decides which application name a public page may write under
  // and how much it may send, so only admins and owners manage them (rum.md §3).
  "browser_keys.manage": "admin",
  "source_maps.list": "member",
  // Uploading a map decides how every browser stack of an application reads, so it stays with an admin.
  "source_maps.manage": "admin",
  // The same decision for a mobile crash's stack, and the caller is usually a build machine with an API key.
  "symbols.manage": "admin",
  "audit.read": "admin",
  "fleet.manage": "admin",
  "updates.request": "admin",
  // Alerting: members create rules/mutes (and change their own) and work on incidents; admins manage all + channels.
  "alerts.write": "member",
  "alerts.manage": "admin",
  // A cloud connection stores provider credentials and spends money at the provider, so only admins and
  // owners may change one; every role may read them (D-135).
  "cloud_connections.manage": "admin",
  // The ClickHouse disks belong to the operator, not to a tenant: in a multi-tenant install their free space is
  // nobody else's business, so reading takes an admin and changing the levels an owner (server-side).
  "disk_space.read": "admin",
  // Findings say where the organization is weak, so members and viewers do not see them (D-161).
  "security.read": "admin",
  "security.write": "admin",
};

export function atLeast(role: Role | null | undefined, min: Role): boolean {
  return !!role && RANK[role] >= RANK[min];
}

export function can(role: Role | null | undefined, permission: Permission): boolean {
  return atLeast(role, MIN_ROLE[permission]);
}

/** Roles `actor` may give a member whose role is `from`; only owners grant or remove "owner". */
export function assignableRoles(actor: Role | null | undefined, from: Role): Role[] {
  if (!can(actor, "members.manage")) return [];
  if (from === "owner" && actor !== "owner") return [];
  return ROLES.filter((r) => r !== "owner" || actor === "owner");
}
