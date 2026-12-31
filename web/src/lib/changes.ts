// Pure helpers of the Changes tab (docs/contracts/api.md "Inventory changes", D-159).
import type { InventoryChangeCategory, InventoryChangeKind } from "@/api/changes";

export const CHANGE_CATEGORIES: InventoryChangeCategory[] = [
  "package", "listening_port", "user", "systemd_unit", "discovered_service", "container", "kernel_module", "mount", "network_interface", "os", "hardware", "launchd_service", "windows_service",
];
export const CHANGE_KINDS: InventoryChangeKind[] = ["added", "removed", "changed"];
/** Days to look back; changes are kept for 90. */
export const CHANGE_DAYS = [1, 7, 30, 90] as const;

type Data = Record<string, unknown> | null | undefined;

function text(value: unknown): string {
  if (value === null || value === undefined || value === "") return "–";
  if (Array.isArray(value)) return value.length ? value.map(text).join(", ") : "–";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

export interface FieldChange {
  field: string;
  from?: string;
  to?: string;
}

/** What to show of a change: the fields that differ, or every field of an item that came or went. */
export function fieldChanges(before: Data, after: Data): FieldChange[] {
  if (!before || !after) {
    const only = after ?? before ?? {};
    return Object.entries(only)
      .map(([field, v]) => ({ field, [after ? "to" : "from"]: text(v) }) as FieldChange)
      .filter((f) => (f.to ?? f.from) !== "–");
  }
  return [...new Set([...Object.keys(before), ...Object.keys(after)])]
    .sort()
    .filter((field) => JSON.stringify(before[field]) !== JSON.stringify(after[field]))
    .map((field) => ({ field, from: text(before[field]), to: text(after[field]) }));
}

/** "dpkg:nginx" → "nginx": the manager is only there to make the key unique. */
export function packageName(key: string): string {
  return key.slice(key.indexOf(":") + 1);
}
