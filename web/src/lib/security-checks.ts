// What the custom check screens compute (docs/contracts/custom-checks.md): ids, lists that are typed one per line, and the texts the
// server sends in both languages.
import type { SecurityCheckDefinition, SecurityCheckHost, SecurityCheckState, SecurityCheckWatch } from "@/api/security";

export const CHECK_KINDS = ["rows", "number", "events"] as const;
export const CHECK_OPERATORS = [">", ">=", "<", "<=", "=", "!="] as const;
export const COLUMN_MASKS = ["", "partial", "hash"] as const;
export const MAX_COLUMNS = 8;

/** The guide, in the language of the console. */
export const checksDocsUrl = (language: string): string => `https://github.com/onuragtas/openlog/blob/master/docs/${language.startsWith("tr") ? "tr/" : ""}guide/custom-checks.md`;

/** The id of a new check: its name in the letters an id may have. */
export function checkId(name: string): string {
  return name
    .toLowerCase()
    .replace(/ı/g, "i")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 60)
    .replace(/-+$/, "");
}

export const lines = (text: string): string[] => text.split("\n").map((x) => x.trim()).filter(Boolean);

/** A decoy table and who is expected to read it, on one line: "bank_accounts_old backup@local". */
export const decoyTablesText = (tables: SecurityCheckWatch["decoy_tables"]): string => (tables ?? []).map((x) => [x.name, ...(x.readers ?? [])].join(" ")).join("\n");

export const parseDecoyTables = (text: string): NonNullable<SecurityCheckWatch["decoy_tables"]> =>
  lines(text).map((line) => {
    const [name = "", ...readers] = line.split(/[\s,]+/).filter(Boolean);
    return { name, readers };
  });

export const localText = (text: { en: string; tr: string } | null | undefined, lang: string): string | undefined => (text ? (lang === "tr" ? text.tr : text.en) : undefined);

export const checkStatusVariant = (status: string) =>
  status === "ok" ? ("success" as const) : status === "violated" ? ("destructive" as const) : status === "waiting" ? ("muted" as const) : ("warning" as const);

/** One entry per database that a host offers. The value keeps both names apart whatever is in them. */
export const databaseOptions = (hosts: readonly SecurityCheckHost[]) =>
  hosts.flatMap((h) => h.databases.map((d) => ({ value: JSON.stringify([h.host_id, d.name]), hostId: h.host_id, database: d.name, engine: d.engine, allowed: d.remote_sql, online: h.online, label: `${h.host_name || h.host_id} · ${d.name}` })));

export const databaseOf = (d: SecurityCheckDefinition): string => d.query?.database ?? d.watch?.database ?? "";

/** Samples of a result as a table: the columns of the definition, and a row for each. */
export const resultRows = (state: SecurityCheckState): string[][] => state.rows.map((r) => r.values).filter((v) => v.length > 0);
