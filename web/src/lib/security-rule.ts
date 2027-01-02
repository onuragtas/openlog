// Pure helpers of the form for writing a rule (docs/contracts/security.md §4.2, D-197). The server turns a form into YAML and back; here is only what a
// person changes in it.
import type { SecurityRuleExtract, SecurityRuleForm, SecurityRuleGroup, SecurityRuleMark, SecurityRulePreview, SecurityRulePreviewLine, SecurityRuleRow, SecurityRuleTest } from "@/api/security";

export type RuleSource = SecurityRuleForm["source"];
export type RuleGroupKind = SecurityRuleGroup["kind"];
export type RuleComparison = SecurityRuleRow["comparison"];

/** What a rule can read, as a person would say it. The first four are all the log. */
export const SOURCE_CHOICES = ["ssh", "sudo", "program", "any_program", "process_creation", "network_connection", "file_event", "database_activity"] as const;
export type SourceChoice = (typeof SOURCE_CHOICES)[number];

export function sourceChoice(f: Pick<SecurityRuleForm, "source" | "service">): SourceChoice {
  if (f.source !== "log") return f.source;
  if (f.service === "sshd") return "ssh";
  if (f.service === "sudo") return "sudo";
  return ["", "auth", "syslog"].includes(f.service) ? "any_program" : "program";
}

/** Another source has other fields, so the conditions and everything taken from the event start anew when the kind of event changes. */
export function withSource(f: SecurityRuleForm, choice: SourceChoice): SecurityRuleForm {
  const log = choice === "ssh" || choice === "sudo" || choice === "program" || choice === "any_program";
  const source: RuleSource = log ? "log" : choice;
  const service = choice === "ssh" ? "sshd" : choice === "sudo" ? "sudo" : choice === "program" ? "app" : "";
  if (source === f.source) return { ...f, service };
  return { ...f, source, service, conditions: [{ kind: "all", sets: [{ rows: [newRow(source)] }] }], extract: [], item: "", learn: null, repeat: null, tests: [] };
}

/** Fields of a log line that a condition can test, besides those that were taken out of it. */
const LOG_FIELDS = ["message", "program", "host.name", "unit", "command", "file.path"];
/** Fields of the events of the sensor; false: different in every event, so it cannot be in a title or an identity. */
const EVENT_FIELDS: Record<Exclude<RuleSource, "log">, Record<string, boolean>> = {
  process_creation: { Image: true, CommandLine: false, User: true, LogonUser: true, ParentImage: true, StartedBy: true, CurrentDirectory: false, Tool: true, Root: true, Container: true, Deleted: true, Socket: true },
  network_connection: { Image: true, User: true, Destination: true, DestinationIp: true, DestinationPort: true, Protocol: true, DestinationScope: true, Listed: true, Tool: true, Container: true },
  file_event: { TargetFilename: true, Change: true, FileCategory: true, Owner: true, Mode: true, Package: true, User: true, Account: true, Detail: true },
  database_activity: { Operation: true, Command: true, Role: true, Client: true, Database: true, Table: true, Object: true, Sensitive: true, Decoy: true },
};

const YES_NO = ["true", "false"];
/** Fields with a few possible values, which are chosen and not typed. */
export const FIELD_VALUES: Record<string, readonly string[]> = {
  Root: YES_NO, Container: YES_NO, Deleted: YES_NO, Socket: YES_NO, Sensitive: YES_NO,
  Tool: ["shell", "interpreter", "download"],
  StartedBy: ["person", "job", "package"],
  Protocol: ["tcp", "udp"],
  DestinationScope: ["external", "internal", "loopback"],
  Listed: ["c2", "hijacked", "tor"],
  Change: ["added", "modified", "removed", "key_added", "key_changed", "key_removed", "account_shell", "account_group"],
  FileCategory: ["sshd", "pam", "sudoers", "cron", "systemd", "preload", "authorized_keys", "suid", "accounts", "profile", "watched", "programs"],
  Operation: ["write", "read", "schema", "privilege", "connect", "refused", "settings"],
};

const unique = <T,>(list: readonly T[]): T[] => [...new Set(list)];

/** Names of the values that are taken out of a line. */
export function extractedNames(f: SecurityRuleForm): string[] {
  return unique(f.extract.flatMap((x) => (x.marks?.length ? x.marks.map((m) => m.name) : x.names)));
}

export function conditionFields(f: SecurityRuleForm): string[] {
  return f.source === "log" ? unique([...LOG_FIELDS.slice(0, 1), ...extractedNames(f), ...LOG_FIELDS.slice(1)]) : Object.keys(EVENT_FIELDS[f.source]);
}

/** What a title or an identity may contain. */
export function templateFields(f: SecurityRuleForm): string[] {
  return f.source === "log"
    ? unique([...extractedNames(f), "program", "host.name"])
    : Object.entries(EVENT_FIELDS[f.source])
        .filter(([, stable]) => stable)
        .map(([name]) => name);
}

export const newRow = (source: RuleSource): SecurityRuleRow =>
  source === "log"
    ? { field: "message", comparison: "contains", values: [""], not: false }
    : { field: Object.keys(EVENT_FIELDS[source])[0]!, comparison: source === "database_activity" ? "equals" : "ends_with", values: [source === "database_activity" ? "write" : ""], not: false };

/** A row about another field keeps what was typed, unless the new field offers its values. */
export function withField(row: SecurityRuleRow, field: string): SecurityRuleRow {
  const choices = FIELD_VALUES[field];
  if (choices) return { ...row, field, comparison: "equals", values: [choices[0]!] };
  return FIELD_VALUES[row.field] ? { ...row, field, comparison: "contains", values: [""] } : { ...row, field };
}

export const emptyForm = (): SecurityRuleForm => ({
  id: "", title: "", description: "", severity: "medium", source: "log", service: "", conditions: [{ kind: "all", sets: [{ rows: [newRow("log")] }] }], extract: [], finding_title: "", item: "",
  remediation: "", learn: null, repeat: null, references: [], tags: [], false_positives: [], tests: [], other: {},
});

// ---- changing conditions ----

export interface Place {
  group: number;
  set: number;
  row: number;
}

/** Replaces one row; null takes it away, and with it a set and a group that is left empty. */
export function replaceRow(groups: SecurityRuleGroup[], at: Place, row: SecurityRuleRow | null): SecurityRuleGroup[] {
  return groups
    .map((g, gi) =>
      gi !== at.group
        ? g
        : {
            ...g,
            sets: g.sets
              .map((s, si) => (si !== at.set ? s : { rows: s.rows.flatMap((r, ri) => (ri !== at.row ? [r] : row ? [row] : [])) }))
              .filter((s) => s.rows.length > 0),
          },
    )
    .filter((g) => g.sets.length > 0);
}

/** Adds a row where the kind of group wants it: to the one set of "all", and as another alternative of the others. */
export function addRow(groups: SecurityRuleGroup[], group: number, row: SecurityRuleRow): SecurityRuleGroup[] {
  return groups.map((g, i) => (i !== group ? g : g.kind === "all" && g.sets[0] ? { ...g, sets: [{ rows: [...g.sets[0].rows, row] }] } : { ...g, sets: [...g.sets, { rows: [row] }] }));
}

/** Groups stand in the order in which they are read: all, any, except. */
export function addGroup(groups: SecurityRuleGroup[], kind: RuleGroupKind, row: SecurityRuleRow): SecurityRuleGroup[] {
  const order: RuleGroupKind[] = ["all", "any", "except"];
  const at = groups.findIndex((g) => order.indexOf(g.kind) > order.indexOf(kind));
  const next = { kind, sets: [{ rows: [row] }] };
  return at < 0 ? [...groups, next] : [...groups.slice(0, at), next, ...groups.slice(at)];
}

// ---- values of a line ----

/** A name as the server takes it: "Client IP" becomes client_ip. */
export function markName(s: string): string {
  return asciiLetters(s.toLowerCase())
    .replace(/[^a-z]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .slice(0, 40);
}

/** Takes one more value out of a line. What a pattern already finds in this line stays. */
export function addMark(list: SecurityRuleExtract[], line: Pick<SecurityRulePreviewLine, "text" | "parts">, mark: SecurityRuleMark): SecurityRuleExtract[] {
  const found = line.parts.filter((p) => p.kind === "field").map(({ name, start, end }) => ({ name, start, end }));
  const at = list.findIndex((x) => x.line === line.text || (x.names.length > 0 && found.length > 0 && x.names.every((n) => found.some((f) => f.name === n))));
  const old = list[at];
  const before = old?.line === line.text ? (old.marks ?? []) : old ? found : [];
  const marks = [...before.filter((m) => m.name !== mark.name && (m.end <= mark.start || m.start >= mark.end)), { name: mark.name, start: mark.start, end: mark.end }];
  const next: SecurityRuleExtract = { pattern: "", names: marks.map((m) => m.name), line: line.text, marks };
  return at < 0 ? [...list, next] : list.map((x, i) => (i === at ? next : x));
}

/** Forgets a value. The pattern of a line that has others still finds its place, and only no longer names it. */
export function removeName(list: SecurityRuleExtract[], name: string): SecurityRuleExtract[] {
  return list.flatMap((x) => {
    if (!x.names.includes(name)) return [x];
    const names = x.names.filter((n) => n !== name);
    if (names.length === 0) return [];
    if (x.marks?.length) return [{ ...x, names, marks: x.marks.filter((m) => m.name !== name) }];
    return [{ ...x, names, pattern: x.pattern.replaceAll(`(?P<${name}>`, "(?:") }];
  });
}

export interface TextPiece {
  text: string;
  kind: "" | "condition" | "field";
  name: string;
}

/** Cuts a line into pieces for highlighting. A value inside the text of a condition is shown as the value. */
export function linePieces(text: string, parts: readonly { kind: "condition" | "field"; name: string; start: number; end: number }[]): TextPiece[] {
  const at = (i: number) => parts.find((p) => p.kind === "field" && p.start <= i && i < p.end) ?? parts.find((p) => p.start <= i && i < p.end);
  const edges = unique([0, text.length, ...parts.flatMap((p) => [p.start, p.end])])
    .filter((i) => i >= 0 && i <= text.length)
    .sort((a, b) => a - b);
  return edges.slice(0, -1).map((from, i) => {
    const p = at(from);
    return { text: text.slice(from, edges[i + 1]), kind: p?.kind ?? "", name: p?.name ?? "" };
  });
}

// ---- name and id ----

const LETTERS: Record<string, string> = { ı: "i", ş: "s", ğ: "g", ç: "c", ö: "o", ü: "u", ß: "ss", æ: "ae", ø: "o" };
const asciiLetters = (s: string) =>
  s
    .replace(/[ışğçöüßæø]/g, (c) => LETTERS[c]!)
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "");

/** The id of a new rule, from its name, and not one that exists. */
export function ruleId(title: string, taken: readonly string[]): string {
  const slug = asciiLetters(title.toLocaleLowerCase("en"))
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 80)
    .replace(/-+$/, "");
  if (slug === "") return "";
  const base = `custom.${slug}`;
  let id = base;
  for (let i = 2; taken.includes(id); i++) id = `${base}-${i}`;
  return id;
}

// ---- repeated events ----

/** "At least N times" counts the reported event; the rule counts those before it. */
export const timesOf = (r: { count: number; same_events: boolean }) => (r.same_events ? r.count + 1 : r.count);

// ---- samples ----

const sampleKey = (t: SecurityRuleTest) => JSON.stringify([t.program ?? "", t.message ?? "", t.line ?? "", t.event ?? null]);

/** What was said about a line: that it should match, or that it should not. */
export const expectedOf = (tests: readonly SecurityRuleTest[], sample: SecurityRuleTest) => tests.find((t) => sampleKey(t) === sampleKey(sample))?.expect;

/** Marks a line as one that should or should not match; what was said about it before is replaced. */
export function withSample(tests: SecurityRuleTest[], sample: SecurityRuleTest, expect: SecurityRuleTest["expect"]): SecurityRuleTest[] {
  return [...tests.filter((t) => sampleKey(t) !== sampleKey(sample)), { ...sample, expect }];
}

/** A rule carries a sample that matches and one that does not. What the person did not choose comes from the preview, which has tried them. */
export function completeSamples(form: SecurityRuleForm, preview: SecurityRulePreview): SecurityRuleForm {
  const tests = [...form.tests];
  const offers = [...(preview.run?.suggested_tests ?? []), ...preview.lines.filter((l) => l.reports).map((l) => l.test)];
  for (const expect of ["match", "clean"] as const) {
    const offer = offers.find((t) => t.expect === expect);
    if (offer && !tests.some((t) => t.expect === expect)) tests.push(offer);
  }
  return { ...form, tests };
}

/** Lines somebody pasted, as the preview takes them. The program is read from the line, or is that of the rule. */
export const pastedLines = (text: string) =>
  text
    .split("\n")
    .map((l) => l.trim())
    .filter((l) => l !== "")
    .slice(0, 20)
    .map((message) => ({ program: "", message }));
