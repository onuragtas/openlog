// MSW handlers of the learning rules and the expected entries (internal/api/security_learning.go, docs/contracts/security.md §4.1). One
// learned user carries markup, because names come from the hosts.
import { http, HttpResponse } from "msw";
import type { SecurityExpectable, SecurityExpectedEntry, SecurityExpectedInput, SecurityLearnedEntry, SecurityLearning } from "@/api/security";
import { mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, json, mockExpectFinding, noContent } from "./security";

const API = "/api/v1/security";
const HOUR = 3_600_000;
const DAY = 24 * HOUR;
const SSH = "openlog.ssh-login-new-source";
const SUDO = "openlog.sudo-new-user";
const OUT = "openlog.sensor-outbound";

interface Db {
  strict: Record<string, string>; // rule -> severity
  ended: string[]; // "rule/host"
  learned: SecurityLearnedEntry[];
  expected: SecurityExpectedEntry[];
  seq: number;
}

const HOSTS = [
  { host_id: HOST_IDS.web, host_name: "web-1" },
  { host_id: HOST_IDS.db, host_name: "db-1.shop.internal" },
];

function seed(): Db {
  const ago = (ms: number) => formatTs(Date.now() - ms);
  const learned = (rule_id: string, id: string, over: Partial<SecurityLearnedEntry>): SecurityLearnedEntry => ({
    id, rule_id, ...HOSTS[0]!, value: "", user: "", source: "", target_user: "", program: "", destination: "", port: 0, tool: "", first_seen_at: ago(2 * DAY), last_seen_at: ago(HOUR), occurrences: 1,
    reported: false, expected: false, ...over,
  });
  return {
    strict: {},
    ended: [],
    learned: [
      learned(SSH, "l1", { user: "ada", source: "192.0.2.10", value: "192.0.2.10", occurrences: 12 }),
      learned(SSH, "l2", { user: "<b>mallory</b>", source: "203.0.113.9", value: "203.0.113.9" }),
      learned(SSH, "l3", { ...HOSTS[1]!, source: "198.51.100.4", value: "198.51.100.4", occurrences: 0, reported: true }),
      learned(SUDO, "l4", { user: "ci", target_user: "root", value: "ci as root", occurrences: 40 }),
      learned(OUT, "l5", { program: "/opt/app/server", destination: "203.0.113.7", port: 443, expected: true }),
    ],
    expected: [],
    seq: 0,
  };
}

let db = seed();
export function resetMockLearning(): void {
  db = seed();
}
export const mockExpected = (): readonly SecurityExpectedEntry[] => db.expected;
export const mockLearningEnds = (): readonly string[] => db.ended;

const learningFor = (hostId: string): SecurityLearning => {
  const until = formatTs(Date.now() + 5 * DAY);
  const ends = (rule: string, host: string) => db.ended.some((e) => ["/", `${rule}/`, `/${host}`, `${rule}/${host}`].includes(e));
  const hosts = HOSTS.filter((h) => !hostId || h.host_id === hostId).map((h) => ({
    ...h,
    rules: [SSH, SUDO].map((rule_id) => ({ rule_id, since: formatTs(Date.now() - 2 * DAY), until: ends(rule_id, h.host_id) ? formatTs(Date.now() - 1000) : until, learning: !ends(rule_id, h.host_id), ended_early: ends(rule_id, h.host_id) })),
  }));
  const rule = (rule_id: string, title: string, severity: string, expected_kind: string) => {
    const learning = hosts.filter((h) => h.rules.some((r) => r.rule_id === rule_id && r.learning)).length;
    const on = rule_id in db.strict;
    return { rule_id, title, severity: on ? db.strict[rule_id]! : severity, days: 7, expected_kind, strict: on, reports: rule_id !== OUT, hosts_learning: learning, hosts_learned: rule_id === OUT ? 1 : hosts.length - learning, next_until: learning ? until : null, last_until: learning ? until : null };
  };
  return {
    rules: [rule(SSH, "SSH login from a new source", "high", "ssh_login"), rule(SUDO, "Unexpected use of sudo", "medium", "sudo"), rule(OUT, "Connection that is not on the allowlist", "high", "")],
    hosts,
    immediate: [
      { rule_id: "openlog.ssh-success-after-failures", title: "SSH login after repeated failures", severity: "critical", category: "" },
      { rule_id: "openlog.sudo-refused", title: "sudo was refused", severity: "high", category: "" },
    ],
    hosts_without_log: hostId && hostId !== HOST_IDS.worker ? [] : [{ host_id: HOST_IDS.worker, host_name: "worker-1", rules: [] }],
  };
};

function add(x: Partial<SecurityExpectable>, reason: string, origin: SecurityExpectedEntry["origin"], expires_at: string | null): SecurityExpectedEntry {
  const e: SecurityExpectedEntry = {
    kind: x.kind ?? "ssh_login", id: `e${++db.seq}`, host_id: x.host_id ?? "", host_name: HOSTS.find((h) => h.host_id === x.host_id)?.host_name ?? "", user: x.user ?? "", network: x.network ?? "", target_user: x.target_user ?? "",
    command: x.command ?? "", reason, origin, created_by_email: mockUser().email, created_at: formatTs(Date.now()), expires_at, ended_at: null, last_used_at: null,
  };
  db.expected.unshift(e);
  return e;
}

export const securityLearningHandlers = [
  http.get(`${API}/learning`, admin(({ request }) => HttpResponse.json(learningFor(new URL(request.url).searchParams.get("host_id") ?? "")))),
  http.post(`${API}/learning/end`, admin(async ({ request }) => {
    const b = await json<{ rule_id: string; host_id: string }>(request);
    db.ended.push(`${b.rule_id ?? ""}/${b.host_id ?? ""}`);
    return noContent();
  })),
  http.put(`${API}/rules/:id/mode`, admin(async ({ request, params }) => {
    const b = await json<{ strict: boolean; severity: string }>(request);
    const id = String(params.id);
    if (id !== SSH && id !== SUDO) return fail("invalid_argument", "rule: this rule has no strict mode");
    if (b.strict) db.strict[id] = b.severity || (id === SSH ? "high" : "medium");
    else delete db.strict[id];
    return noContent();
  })),
  http.get(`${API}/learned`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const text = (p.get("q") ?? "").toLowerCase();
    const offset = Number(p.get("offset") ?? 0);
    const limit = Number(p.get("limit") ?? 50);
    const rows = db.learned.filter((e) => e.rule_id === p.get("rule_id") && (!p.get("host_id") || e.host_id === p.get("host_id")) && `${e.user} ${e.value} ${e.program} ${e.destination} ${e.host_name}`.toLowerCase().includes(text));
    return HttpResponse.json({ entries: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.post(`${API}/learned/remove`, admin(async ({ request }) => {
    const ids = (await json<{ ids: string[] }>(request)).ids ?? [];
    const before = db.learned.length;
    db.learned = db.learned.filter((e) => !ids.includes(e.id));
    return HttpResponse.json({ removed: before - db.learned.length });
  })),
  http.get(`${API}/expected`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const offset = Number(p.get("offset") ?? 0);
    const limit = Number(p.get("limit") ?? 50);
    const rows = db.expected.filter((e) => (e.ended_at !== null) === (p.get("state") === "ended"));
    return HttpResponse.json({ entries: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.post(`${API}/expected`, admin(async ({ request }) => {
    const b = await json<SecurityExpectedInput>(request);
    if (!b.reason) return fail("invalid_argument", "reason: is required");
    if (b.command && !b.command.startsWith("/")) return fail("invalid_argument", "command: must begin with the full path, such as /usr/bin/apt-get *");
    const e = add(b, b.reason, b.finding_id ? "finding" : "manual", b.expires_at || null);
    for (const l of db.learned) if (l.user === e.user && (!e.host_id || e.host_id === l.host_id)) l.expected = true;
    return HttpResponse.json({ entries: [e], closed_findings: b.finding_id && mockExpectFinding(b.finding_id, b.reason) ? 1 : 0 }, { status: 201 });
  })),
  http.post(`${API}/expected/import`, admin(async ({ request }) => {
    const b = await json<{ text: string; reason: string; dry_run: boolean }>(request);
    const errors: { line: number; message: string }[] = [];
    const entries: SecurityExpectable[] = [];
    (b.text ?? "").split("\n").forEach((line, i) => {
      if (!line.trim()) return;
      const [user = "", network = "", host = "*"] = line.split(",").map((x) => x.trim());
      const found = HOSTS.find((h) => h.host_name === host || h.host_id === host);
      if (host !== "*" && !found) errors.push({ line: i + 1, message: `no host is called ${host}` });
      else entries.push({ kind: "ssh_login", user: user === "*" ? "" : user, network, host_id: found?.host_id ?? "" });
    });
    const saved = !b.dry_run && errors.length === 0 && entries.length > 0;
    return HttpResponse.json({ entries: saved ? entries.map((x) => add(x, b.reason ?? "", "import", null)) : entries, errors, saved, closed_findings: 0 });
  })),
  http.delete(`${API}/expected/:id`, admin(({ params }) => {
    const e = db.expected.find((x) => x.id === params.id && !x.ended_at);
    if (!e) return fail("not_found", "not found");
    e.ended_at = formatTs(Date.now());
    return noContent();
  })),
];
