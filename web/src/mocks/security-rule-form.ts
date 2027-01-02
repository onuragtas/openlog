// MSW handlers of writing a rule with a form (internal/api/security_rule_form.go, docs/contracts/security.md §4.2, §4.3). A small stand-in for the rule
// engine over invented logs: it compares for real, so that the page can be tried, and knows fewer things than the server does.
import { http, HttpResponse } from "msw";
import type {
  SecurityRuleExtract,
  SecurityRuleForm,
  SecurityRuleMark,
  SecurityRulePreview,
  SecurityRulePreviewExample,
  SecurityRulePreviewInput,
  SecurityRulePreviewLine,
  SecurityRulePreviewRun,
  SecurityRuleProblem,
  SecurityRuleReason,
  SecurityRuleRecentLine,
  SecurityRuleRow,
  SecurityRuleTest,
} from "@/api/security";
import { HOST_IDS } from "./fixtures";
import templates from "./rule-templates.json";
import { admin, fail } from "./security";

const API = "*/api/v1/security/rules";
const MIN = 60_000;

interface StoredEvent {
  /** Minutes ago. */
  ago: number;
  host: "web" | "db";
  program: string;
  message: string;
  event?: Record<string, string>;
}

const log = (ago: number, host: "web" | "db", program: string, message: string): StoredEvent => ({ ago, host, program, message });
const EVENTS: StoredEvent[] = [
  ...[3, 4, 5, 6, 7, 8, 9].map((m, i) => log(m, "web", "sshd", `Failed password for invalid user ${["admin", "test", "oracle"][i % 3]} from 203.0.113.7 port ${50100 + i} ssh2`)),
  log(2, "web", "sshd", "Accepted password for deploy from 203.0.113.7 port 50112 ssh2"),
  ...[120, 1500, 2900, 4400].map((m) => log(m, "db", "sshd", "Accepted publickey for backup from 198.51.100.24 port 41022 ssh2: ED25519 SHA256:x3f")),
  ...[55, 700, 3100].map((m) => log(m, "web", "sshd", "Accepted publickey for alice from 192.0.2.10 port 50022 ssh2: ED25519 SHA256:k9q")),
  ...[31, 400, 2200].map((m) => log(m, "web", "sudo", "alice : TTY=pts/0 ; PWD=/home/alice ; USER=root ; COMMAND=/usr/bin/systemctl restart nginx")),
  ...[14, 18, 90, 610, 1300, 5200].map((m, i) => log(m, "web", "shop", `payment refused: order ${1200 + i} user=customer${i % 3}@example.com amount=${20 + i}.00 from 198.51.100.${30 + (i % 3)}`)),
  ...[10, 11, 13, 21, 44, 80].map((m, i) => log(m, "web", "shop", `payment accepted: order ${1300 + i} user=customer${i}@example.com amount=${30 + i}.00`)),
  ...[200, 1640, 3080].map((m) => log(m, "db", "backup", "nightly run finished, 412 files, removed 3 old copies")),
  ...[600, 4000].map((m) => ({ ago: m, host: "web" as const, program: "", message: "nmap -p- 192.0.2.0/24", event: { Image: "/usr/bin/nmap", User: "bob", CommandLine: "nmap -p- 192.0.2.0/24", StartedBy: "person" } })),
  { ago: 30, host: "web", program: "", message: "curl https://example.com", event: { Image: "/usr/bin/curl", User: "deploy", CommandLine: "curl https://example.com", StartedBy: "job" } },
  { ago: 75, host: "db", program: "", message: "/usr/lib/postgresql/16/bin/postgres connected to 203.0.113.7:443", event: { Image: "/usr/lib/postgresql/16/bin/postgres", User: "postgres", Destination: "203.0.113.7", DestinationPort: "443", DestinationScope: "external", Protocol: "tcp" } },
  { ago: 300, host: "web", program: "", message: "/etc/cron.d/backup changed (content): file, owner root:root, mode 0644", event: { TargetFilename: "/etc/cron.d/backup", Change: "modified", FileCategory: "cron", Owner: "root" } },
];

const SERVICES: Record<string, string[] | null> = { "": null, auth: null, syslog: null, sshd: ["sshd", "sshd-session"] };
const programsOf = (f: SecurityRuleForm) => (f.source !== "log" ? null : f.service in SERVICES ? SERVICES[f.service]! : [f.service]);
const jsPattern = (p: string) => p.replaceAll("(?P<", "(?<");

function patternOf(x: SecurityRuleExtract): SecurityRuleExtract {
  if (!x.line || !x.marks?.length) return { pattern: x.pattern, names: x.names };
  const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&").replace(/\d+/g, "\\d+");
  const marks = [...x.marks].sort((a, b) => a.start - b.start);
  let from = Math.max(0, x.line.lastIndexOf(" ", marks[0]!.start - 2) + 1);
  let out = from === 0 ? "^" : "";
  for (const m of marks) {
    const value = x.line.slice(m.start, m.end);
    const next = x.line[m.end] ?? "";
    out += `${escape(x.line.slice(from, m.start))}(?P<${m.name}>${/^[\d.]+\.\d+$/.test(value) ? "[0-9A-Fa-f.:]+" : /\s/.test(value) ? ".+?" : next && !/[\s\w]/.test(next) && !value.includes(next) ? `[^\\s${next === "]" ? "\\]" : next}]+` : "\\S+"})`;
    from = m.end;
  }
  return { pattern: out, names: marks.map((m) => m.name) };
}

function recognise(text: string): SecurityRuleMark[] {
  const out: SecurityRuleMark[] = [];
  for (const [kind, name, re] of [
    ["address", "src_ip", /\b(?:\d{1,3}\.){3}\d{1,3}\b/d],
    ["user", "user", /(?:for (?:invalid user )?|user=)([\w.@-]+)/d],
    ["value", "amount", /amount=([\d.]+)/d],
    ["path", "path", /(?:^|[\s=])(\/[\w./-]+)/d],
  ] as const) {
    const m = re.exec(text);
    const at = m?.indices?.[1] ?? m?.indices?.[0];
    if (at && !out.some((x) => x.start < at[1] && at[0] < x.end)) out.push({ kind, name, start: at[0], end: at[1] });
  }
  return out.sort((a, b) => a.start - b.start);
}

function holds(row: SecurityRuleRow, fields: Record<string, string>): boolean {
  const v = fields[row.field];
  const found =
    v !== undefined &&
    row.values.some((x) => {
      const [a, b] = [v.toLowerCase(), x.toLowerCase()];
      if (row.comparison === "equals") return a === b;
      if (row.comparison === "contains") return a.includes(b);
      if (row.comparison === "starts_with") return a.startsWith(b);
      if (row.comparison === "ends_with") return a.endsWith(b);
      return new RegExp(x, row.comparison === "regex" ? "" : "i").test(v);
    });
  return found !== row.not;
}

const fill = (template: string, fields: Record<string, string>) => template.replace(/\{([A-Za-z_.]+)\}/g, (_, n: string) => fields[n] ?? "");

function explain(f: SecurityRuleForm, e: Pick<StoredEvent, "program" | "message" | "event">, test: SecurityRuleTest): SecurityRulePreviewLine {
  const parts: SecurityRulePreviewLine["parts"] = [];
  const own: Record<string, string> = {};
  let found = f.extract.length === 0;
  for (const x of f.extract) {
    const m = new RegExp(jsPattern(x.pattern), "d").exec(e.message);
    if (!m) continue;
    found = true;
    for (const [name, at] of Object.entries(m.indices?.groups ?? {})) {
      if (!at) continue;
      own[name] = e.message.slice(...at);
      parts.push({ kind: "field", name, start: at[0], end: at[1] });
    }
    break;
  }
  const fields: Record<string, string> = e.event ?? { message: e.message, program: e.program, "host.name": "web-01", ...own };
  const rows: SecurityRulePreviewLine["rows"] = [];
  const reasons: SecurityRuleReason[] = [];
  const programs = programsOf(f);
  if (programs && !programs.includes(e.program)) reasons.push({ code: "program", field: "program", comparison: "", values: programs, got: e.program });
  if (!found) reasons.push({ code: "extract", field: "", comparison: "", values: [], got: "" });
  f.conditions.forEach((g, group) => {
    const sets = g.sets.map((s, set) =>
      s.rows.map((r, row) => {
        const ok = holds(r, fields);
        rows.push({ group, set, row, holds: ok });
        const at = r.values.map((v) => [e.message.toLowerCase().indexOf(v.toLowerCase()), v.length] as const).find(([i, n]) => i >= 0 && n > 0);
        if (ok && !r.not && g.kind !== "except" && at) parts.push({ kind: "condition", name: r.field, start: at[0], end: at[0] + at[1] });
        return { r, ok };
      }),
    );
    const one = sets.some((s) => s.every((x) => x.ok));
    if (one === (g.kind !== "except")) return;
    const blamed = sets.flat().filter((x) => x.ok === (g.kind === "except"));
    reasons.push(...blamed.map(({ r }) => ({ code: g.kind === "except" ? ("except" as const) : ("condition" as const), field: r.field, comparison: r.comparison, values: r.values, got: fields[r.field] ?? "" })));
  });
  const match = reasons.length === 0;
  const before = f.repeat && match ? f.repeat.count : 0;
  const enough = before === 0 || (test.before?.[0]?.repeat ?? 0) >= before;
  if (match && !enough) reasons.push({ code: "repeat", field: "", comparison: "", values: [], got: String(before) });
  return {
    program: e.program,
    text: e.message,
    match,
    reports: match && enough,
    parts,
    rows,
    reasons,
    fields: e.event ?? own,
    recognised: e.event ? [] : recognise(e.message),
    title: match ? fill(f.finding_title || f.title, fields) : "",
    item: match ? fill(f.item, fields) : "",
    test: { ...test, expect: match ? "match" : "clean", ...(before && f.repeat!.same_events ? { before: [{ program: e.program, message: e.message, repeat: before }] } : {}) },
  };
}

// ---- YAML ----

const q = (s: string) => (/^[\w./ @-]+$/.test(s) && s.trim() === s && !/^(true|false|null|\d+)$/.test(s) ? s : `'${s.replaceAll("'", "''")}'`);
const OPS = { equals: "", contains: "|contains", starts_with: "|startswith", ends_with: "|endswith", regex: "|re", regex_ignore_case: "|re|i" };

/** The forms behind the sources this mock has written: it does not read YAML. */
const known = new Map<string, SecurityRuleForm>();

function toYaml(f: SecurityRuleForm): string {
  const det: string[] = [];
  const cond: string[] = [];
  f.conditions.forEach((g) => {
    const names = g.sets.map((s, i) => {
      const name = { all: "selection", any: "one_of", except: "except" }[g.kind] + (i > 0 ? `_${i + 1}` : "");
      det.push(`  ${name}:`, ...s.rows.map((r) => `    ${r.field}${OPS[r.comparison]}: ${r.values.length === 1 ? q(r.values[0]!) : `[${r.values.map(q).join(", ")}]`}`));
      return name;
    });
    const all = names.length > 1 ? `(${names.join(" or ")})` : names[0]!;
    cond.push(g.kind === "except" ? `not ${all}` : all);
  });
  const own = [
    f.finding_title && `  finding: ${q(f.finding_title)}`,
    f.item && `  item: ${q(f.item)}`,
    f.remediation && `  remediation: ${q(f.remediation)}`,
    f.extract.length > 0 && `  extract:\n${f.extract.map((x) => `    - ${q(x.pattern)}`).join("\n")}`,
    f.learn && `  learn: {value: ${q(f.learn.value)}, days: ${f.learn.days}}`,
    f.repeat && `  correlate: {selection: ${f.repeat.same_events ? "selection" : "before"}, same: [${f.repeat.same.join(", ")}], count: ${f.repeat.count}, within: ${f.repeat.within_seconds}s}`,
    f.tests.length > 0 && `  tests:\n${f.tests.map((t) => `    - {expect: ${t.expect}, ${t.event ? `event: {${Object.entries(t.event).map(([k, v]) => `${k}: ${q(v)}`).join(", ")}}` : `program: ${q(t.program ?? "")}, message: ${q(t.message ?? "")}`}}`).join("\n")}`,
  ].filter(Boolean);
  const source = `title: ${f.title}\nid: ${f.id}\n${f.description ? `description: ${q(f.description)}\n` : ""}level: ${f.severity === "info" ? "informational" : f.severity}\nlogsource: {product: linux${f.service ? `, service: ${f.service}` : ""}${f.source === "log" ? "" : `, category: ${f.source}`}}\ndetection:\n${det.join("\n")}\n  condition: ${cond.join(" and ")}\n${own.length ? `openlog:\n${own.join("\n")}\n` : ""}`;
  known.set(source, f);
  return source;
}

const line = (at: number): string => new Date(Date.now() - at).toISOString();
const row = (value: string): SecurityRuleRow => ({ field: "message", comparison: "contains", values: [value], not: false });
const base = (): SecurityRuleForm => ({
  id: "", title: "", description: "", severity: "medium", source: "log", service: "", conditions: [], extract: [], finding_title: "", item: "", remediation: "", learn: null, repeat: null, references: [], tags: [],
  false_positives: [], tests: [], other: {},
});

/** The rules the mock starts with, and a minimal reading of anything else. */
function toForm(source: string, copy: boolean): { form: SecurityRuleForm | null; reason: SecurityRulePreview["form_reason"] } {
  const had = known.get(source);
  if (had) return { form: had, reason: "" };
  const field = (name: string) => new RegExp(`^${name}:\\s*(.+)$`, "m").exec(source)?.[1]?.trim() ?? "";
  if (/condition:.*\bor\b.*\band\b.*\(/.test(source)) return { form: null, reason: "nested" };
  const texts = [...source.matchAll(/message\|(contains|startswith)(?:\|all)?:\s*(.+)$/gm)];
  if (!field("title") || (texts.length === 0 && !copy)) return { form: null, reason: "broken" };
  const rows = texts.flatMap((m) => [...m[2]!.matchAll(/'([^']+)'/g)].map((v) => ({ ...row(v[1]!), comparison: m[1] === "contains" ? ("contains" as const) : ("starts_with" as const) })));
  const level = field("level");
  const service = /service:\s*([\w-]+)/.exec(source)?.[1] ?? "sudo";
  return {
    form: { ...base(), id: copy ? "" : field("id"), title: field("title"), severity: (level === "informational" ? "info" : level || "medium") as SecurityRuleForm["severity"], service, conditions: [{ kind: "all", sets: [{ rows: rows.length ? rows : [row("COMMAND=")] }] }] },
    reason: "",
  };
}

function problemsOf(f: SecurityRuleForm): SecurityRuleProblem[] {
  const out: SecurityRuleProblem[] = [];
  const add = (code: string, field: string, message: string, place: SecurityRuleProblem["place"] = null) => out.push({ code, field, message, place });
  f.conditions.forEach((g, group) => g.sets.forEach((s, set) => s.rows.forEach((r, i) => r.values.some((v) => v === "") && add("value", "detection", "values must be 1-1024 bytes", { group, set, row: i }))));
  const plain = f.conditions.filter((g) => g.kind !== "except");
  if (plain.length === 0) add("conditions", "detection", "at least one condition is needed");
  else if (out.length === 0 && f.source === "log" && !plain.some((g) => g.sets.every((s) => s.rows.some((r) => r.field === "message" && r.values.every((v) => v.length >= 4))))) add("needs_text", "detection", "every way to match needs a text of at least 4 characters");
  const names = new Set(["program", "host.name", "unit", "command", "src_net", ...f.extract.flatMap((x) => x.names)]);
  if (f.source === "log" && [f.finding_title, f.item, f.learn?.value ?? ""].some((t) => [...t.matchAll(/\{([A-Za-z_.]+)\}/g)].some((m) => !names.has(m[1]!)))) add("placeholder_unknown", "openlog.finding", "a value is not extracted");
  if (f.learn && !f.learn.value) add("learn_value", "openlog.learn.value", "is required");
  if (f.repeat && f.repeat.same.length === 0) add("repeat_same", "openlog.correlate.same", "between 1 and 5 fields");
  return out;
}

function run(f: SecurityRuleForm, hours: number): SecurityRulePreviewRun {
  const now = Date.now();
  const seen = EVENTS.filter((e) => e.ago <= hours * 60 && (f.source === "log") === !e.event && (!e.event || (f.source === "process_creation" ? "CommandLine" in e.event : f.source === "network_connection" ? "Destination" in e.event : "TargetFilename" in e.event)));
  const all = seen.map((e) => ({ e, x: explain(f, e, e.event ? { expect: "clean", event: e.event } : { expect: "clean", program: e.program, message: e.message }) })).sort((a, b) => a.e.ago - b.e.ago);
  const matched = all.filter(({ x }) => x.match);
  // Good enough here: the events before are those of the same kind, or any that the other conditions describe.
  const earlier = (ago: number) => (f.repeat?.same_events === false ? seen.filter((o) => f.repeat!.sets.some((s) => s.rows.every((r) => holds(r, { message: o.message })))) : matched.map(({ e }) => e)).filter((o) => o.ago > ago && o.ago <= ago + f.repeat!.within_seconds / 60).length;
  const hits = matched.filter(({ e }) => !f.repeat || earlier(e.ago) >= f.repeat.count);
  const example = ({ e, x }: (typeof all)[number]): SecurityRulePreviewExample => ({ ...x, at: line(e.ago * MIN), host_id: HOST_IDS[e.host], host_name: e.host === "web" ? "web-01" : "db-01" });
  const groups = new Map<string, SecurityRulePreviewRun["groups"][number]>();
  for (const h of hits) {
    const x = example(h);
    const g = groups.get(x.host_id + x.item);
    if (g) Object.assign(g, { count: g.count + 1, first_at: x.at });
    else groups.set(x.host_id + x.item, { title: x.title, item: x.item, severity: f.severity, host_id: x.host_id, host_name: x.host_name, count: 1, first_at: x.at, last_at: x.at, message: "" });
  }
  const list = [...groups.values()];
  if (list[0]) list[0].message = `🟠 ${f.severity.toUpperCase()}: ${list[0].host_name}\n${list[0].title}\n${hits[0]!.e.message}\n${list[0].count} x`;
  const step = (hours * 60) / 24;
  const missed = all.filter(({ x }) => !x.match && (f.source !== "log" || (x.program === f.service || !f.service)));
  const suggested = [hits.find(({ x }) => x.test.expect === "match")?.x.test, missed[0] && { ...missed[0].x.test, expect: "clean" as const }].filter((t) => t !== undefined);
  return {
    from: line(hours * 60 * MIN), to: new Date(now).toISOString(), covered_from: line(hours * 60 * MIN), covered_to: new Date(now).toISOString(), limit: "", read: seen.length, matched: matched.length, reported: hits.length,
    findings: list.length, hosts: new Set(list.map((g) => g.host_id)).size, findings_per_day: Math.round((list.length * 24) / hours),
    verdict: hits.length === 0 ? "nothing" : f.learn ? "learning" : "fine",
    notes: f.learn ? [{ code: "learning", count: f.learn.days }] : [],
    buckets: Array.from({ length: 24 }, (_, i) => ({ at: line((24 - i) * step * MIN), count: hits.filter(({ e }) => e.ago <= (24 - i) * step && e.ago > (23 - i) * step).length })),
    examples: hits.slice(0, 20).map(example), groups: list.slice(0, 20), missed: missed.slice(0, 5).map(example), suggested_tests: suggested,
  };
}

const HEADER = /^(?:[A-Z][a-z]{2} [ \d]\d [\d:]{8}|\d{4}-\d\d-\d\dT\S+) \S+ ([^\s:[\]]+)(?:\[\d+\])?: ?(.*)$/;

export const securityRuleFormHandlers = [
  http.get(`${API}/templates`, admin(({ request }) => HttpResponse.json({ templates: new URL(request.url).searchParams.get("lang") === "tr" ? templates.tr : templates.en }))),
  http.get(`${API}/lines`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const text = (p.get("q") ?? "").toLowerCase();
    const program = (p.get("program") ?? "").toLowerCase();
    const shapes = new Map<string, SecurityRuleRecentLine>();
    for (const e of EVENTS.filter((x) => !x.event && x.ago <= Number(p.get("hours") ?? 24) * 60 && x.message.toLowerCase().includes(text) && (!program || x.program === program)).sort((a, b) => a.ago - b.ago)) {
      const shape = e.program + e.message.replace(/\d+|\S+@\S+|(?<=user )\w+/g, "#");
      const had = shapes.get(shape);
      if (had) had.similar++;
      else shapes.set(shape, { at: line(e.ago * MIN), host_id: HOST_IDS[e.host], host_name: e.host === "web" ? "web-01" : "db-01", program: e.program, message: e.message, similar: 1 });
    }
    return HttpResponse.json({ lines: [...shapes.values()] });
  })),
  http.post(`${API}/form`, admin(async ({ request }) => {
    const b = (await request.json()) as { source?: string; copy?: boolean; form?: SecurityRuleForm; line?: { program?: string; message?: string } };
    if (b.form) {
      const form = { ...b.form, extract: b.form.extract.map(patternOf) };
      return HttpResponse.json({ source: toYaml(form), form, form_reason: "", problems: problemsOf(form) });
    }
    if (b.line) {
      const message = b.line.message ?? "";
      const marks = recognise(message).filter((m) => m.name === "src_ip" || m.name === "user");
      const first = Math.min(message.length, ...recognise(message).map((m) => m.start));
      const text = message.slice(0, first).replace(/\s*(order )?\d+.*$|[\s:=]*(user|for)?[\s:=]*$/g, "").replace(/[\s:]+$/, "").slice(0, 60) || message.slice(0, 40);
      const names = marks.map((m) => `{${m.name}}`);
      const title = `${b.line.program ?? ""}: ${text}`;
      const form: SecurityRuleForm = {
        ...base(), title, service: b.line.program ?? "", conditions: [{ kind: "all", sets: [{ rows: [row(text)] }] }], extract: marks.length ? [patternOf({ pattern: "", names: [], line: message, marks })] : [],
        finding_title: [title, names.join(", ")].filter(Boolean).join(": "), item: names.join(" "), tests: [{ expect: "match", program: b.line.program, message }],
      };
      return HttpResponse.json({ source: toYaml(form), form, form_reason: "", problems: [] });
    }
    const { form, reason } = toForm(b.source ?? "", b.copy ?? false);
    return HttpResponse.json({ source: form && b.copy ? toYaml(form) : b.source, form, form_reason: reason, problems: [] });
  })),
  http.post(`${API}/preview`, admin(async ({ request }) => {
    const b = (await request.json()) as SecurityRulePreviewInput;
    if (![0, 1, 24, 168].includes(b.hours)) return fail("invalid_argument", "hours: must be one of [0 1 24 168]");
    const read = b.form ? { form: { ...b.form, extract: b.form.extract.map(patternOf) }, reason: "" as const } : toForm(b.source ?? "", false);
    const form = read.form;
    const problems = form ? problemsOf(form) : read.reason === "broken" ? [{ code: "yaml", field: "rule", message: "the mock cannot read this", place: null }] : [];
    const out: SecurityRulePreview = { source: b.form ? toYaml(form!) : (b.source ?? ""), form, form_reason: read.reason, problems, valid: problems.length === 0, lines: [], tests: [], run: null };
    for (const l of b.lines ?? []) {
      const m = HEADER.exec(l.message ?? "");
      const e = { program: m?.[1] ?? (l.program || form?.service || ""), message: m?.[2] ?? l.message ?? "" };
      out.lines.push(explain(form ?? base(), e, { expect: "clean", ...e }));
    }
    if (form && problems.length === 0) {
      out.tests = form.tests.map((t) => {
        const x = explain(form, { program: t.program ?? "", message: t.message ?? Object.entries(t.event ?? {}).map(([k, v]) => `${k}=${v}`).join(" "), event: t.event }, t);
        return { ...x, expect: t.expect, ok: x.reports === (t.expect === "match") };
      });
      if (out.tests.some((t) => !t.ok)) {
        out.valid = false;
        out.problems.push({ code: "tests", field: "openlog.tests", message: "a sample comes out differently", place: null });
      }
      if (b.hours > 0) out.run = run(form, b.hours);
    }
    return HttpResponse.json(out);
  })),
];
