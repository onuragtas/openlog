// MSW handlers of DMARC reports and the origin of programs (internal/api/security_dmarc.go, security_origin.go), with the server's roles, checks and words.
// Some texts carry markup: whoever sends a report or names a service chooses them.
import { http, HttpResponse } from "msw";
import type { Dmarc, DmarcDomainDetail, DmarcInput, Origin, OriginInput, OriginProgram, SecurityBuild } from "@/api/security-origin";
import { mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, json, noContent } from "./security";

const API = "*/api/v1/security";
const DAY = 86_400_000;
const HOUR = 3_600_000;

interface Db {
  dmarc: Dmarc;
  details: Record<string, DmarcDomainDetail>;
  origin: Origin;
  programs: OriginProgram[];
  builds: SecurityBuild[];
  /** What was asked of the mailbox: from the start or not. */
  reads: boolean[];
  seq: number;
}

function seed(): Db {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const shop = {
    domain: "shop.example", policy: "none", sub_policy: "", percent: 100, reports: 41, reporters: 4, from: ago(30 * DAY), to: ago(DAY), current: true, messages: 12_400, passed: 12_340, sources: 4,
    unauthorized: 1, ready_for_reject: false,
  };
  const source = (address: string, messages: number, passed: number, s: Partial<DmarcDomainDetail["sources"][number]> = {}) => ({
    address, name: "", owner: "", messages, spf_passed: passed, dkim_passed: passed, passed, last_seen_at: ago(DAY), allowed: false, unauthorized: false, ...s,
  });
  const build = (n: number, ms: number, b: Partial<SecurityBuild> = {}): SecurityBuild => ({
    id: `b${n}`, job: "acme/shop", build: String(n), commit: "0123456789abcdef0123", built_at: ago(ms), received_at: ago(ms), accepted: false, note: "", sent_by: "ci", ...b,
  });
  const program = (p: Partial<OriginProgram> & Pick<OriginProgram, "name" | "verdict">): OriginProgram => ({
    host_id: HOST_IDS.web, host_name: "web-1.shop.internal", kind: "program", reference: p.name, hash: "a".repeat(64), used_by: [], size: 1_000_000, skipped: "", since: ago(2 * HOUR), reported_at: ago(60_000),
    build: null, previous_build: null, ...p,
  });
  return {
    dmarc: {
      min_messages: 10, secrets_configured: true,
      mailbox: {
        host: "imap.shop.example", username: "dmarc@shop.example", folder: "INBOX", password_set: true, password_unreadable: false, last_read_at: ago(20 * 60_000), last_ok_at: ago(20 * 60_000), last_error: "",
        next_read_at: ago(-40 * 60_000), last_result: { mails: 5, added: 3, duplicate: 1, old: 0, no_report: 0, full: 0, unproven: 1, unproven_domains: ["other.example"] },
      },
      domains: [
        { ...shop, domain: "news.example", policy: "quarantine", messages: 900, passed: 900, sources: 1, unauthorized: 0, ready_for_reject: true },
        { ...shop, domain: "quiet.example", policy: "", reports: 0, reporters: 0, from: null, to: null, current: false, messages: 0, passed: 0, sources: 0, unauthorized: 0 },
        shop,
      ],
    },
    details: {
      "shop.example": {
        domain: shop,
        sources: [
          source("198.51.100.66", 48, 0, { unauthorized: true }),
          source("192.0.2.10", 12_000, 12_000, { name: "mail.shop.example", owner: "<b>Example Net</b>" }),
          source("192.0.2.40", 340, 339, { dkim_passed: 0 }),
          source("203.0.113.5", 12, 1, { allowed: true }),
        ],
        allowed: [{ id: "a1", network: "203.0.113.0/24", note: "mailing list", created_by_email: "owner@example.com", created_at: ago(9 * DAY) }],
      },
    },
    origin: { state: "preview", paths: ["/opt/*/*"], image_prefixes: ["registry.example.com/shop/"], verdicts: { unknown: 1, changed: 1, match: 1, outside: 1, unchecked: 1 }, hosts: 2, silent_hosts: 1, builds: 2, last_build_at: ago(DAY), builds_silent: false },
    programs: [
      program({ name: "/opt/shop/api", verdict: "changed", used_by: ["shop-api.service"], previous_build: build(41, 2 * DAY) }),
      program({ name: "/opt/tool/<b>run</b>", verdict: "unknown", used_by: ["tool.service"], hash: "b".repeat(64) }),
      program({ name: "/opt/py/python3", verdict: "unchecked", hash: "", skipped: "interpreter", used_by: ["report.service"] }),
      program({ name: "registry.example.com/shop/web", reference: "registry.example.com/shop/web:42", kind: "image", verdict: "match", used_by: ["web-1"], build: build(42, DAY), host_id: HOST_IDS.db, host_name: "db-1.shop.internal" }),
      program({ name: "/usr/local/bin/exporter", verdict: "outside", used_by: ["exporter.service"] }),
    ],
    builds: [{ ...build(42, DAY), artifacts: 3 }, { ...build(41, 2 * DAY), artifacts: 2 }],
    reads: [],
    seq: 0,
  };
}

let db = seed();
export const resetMockOrigin = () => void (db = seed());
export const mockOrigin = () => db;

export const securityOriginHandlers = [
  http.get(`${API}/dmarc`, admin(() => HttpResponse.json(db.dmarc))),
  http.put(`${API}/dmarc/settings`, admin(async ({ request }) => {
    const b = await json<DmarcInput>(request);
    const min = b.min_messages ?? 0;
    if (min < 1) return fail("invalid_argument", "min_messages: must be between 1 and 1000000");
    const old = db.dmarc.mailbox;
    const m = b.mailbox;
    if (m && !m.password && !(old?.password_set && old.host === m.host && old.username === m.username))
      return fail("invalid_argument", "mailbox.password: enter the password: none is stored for this user on this server");
    db.dmarc = {
      ...db.dmarc,
      min_messages: min,
      mailbox: m ? { ...(old ?? seed().dmarc.mailbox!), host: m.host, username: m.username, folder: m.folder ?? "INBOX", password_set: true, last_error: "" } : null,
    };
    return HttpResponse.json(db.dmarc);
  })),
  http.post(`${API}/dmarc/read`, admin(async ({ request }) => {
    db.reads.push((await json<{ from_start?: boolean }>(request)).from_start ?? false);
    return new HttpResponse(null, { status: 202 });
  })),
  http.post(`${API}/dmarc/reports`, admin(async ({ request }) => {
    const text = await request.text();
    if (!text.includes("<feedback")) return fail("invalid_argument", "file: there is no DMARC aggregate report in it");
    return HttpResponse.json({ mails: 0, added: 1, duplicate: 0, old: 0, no_report: 0, full: 0, unproven: 0, unproven_domains: [] });
  })),
  http.get(`${API}/dmarc/domains/:domain`, admin(({ params }) => {
    const d = db.details[String(params.domain)];
    return d ? HttpResponse.json(d) : fail("not_found", "not found");
  })),
  http.post(`${API}/dmarc/domains/:domain/allowed`, admin(async ({ params, request }) => {
    const d = db.details[String(params.domain)];
    const b = await json<{ network: string; note?: string }>(request);
    if (!d) return fail("invalid_argument", "domain: is not a domain this organization has proven");
    if (!b.network || !/^[0-9a-f.:]+(\/\d+)?$/.test(b.network)) return fail("invalid_argument", "network: must be an address or a network such as 192.0.2.0/24");
    d.allowed.push({ id: `n${++db.seq}`, network: b.network.includes("/") ? b.network : `${b.network}/32`, note: b.note ?? "", created_by_email: mockUser().email, created_at: formatTs(Date.now()) });
    for (const s of d.sources) if (s.address === b.network) Object.assign(s, { allowed: true, unauthorized: false });
    return HttpResponse.json(d);
  })),
  http.delete(`${API}/dmarc/allowed/:id`, admin(({ params }) => {
    for (const d of Object.values(db.details)) d.allowed = d.allowed.filter((a) => a.id !== params.id);
    return noContent();
  })),

  http.get(`${API}/origin`, admin(() => HttpResponse.json(db.origin))),
  http.put(`${API}/origin/settings`, admin(async ({ request }) => {
    const b = await json<OriginInput>(request);
    if (!b.state) return fail("invalid_argument", "state: must be off, preview or on");
    if (b.state !== "off" && !b.paths?.length && !b.image_prefixes?.length) return fail("invalid_argument", "paths: say which programs or images have to come from the CI first");
    if (b.state === "on" && db.origin.builds === 0) return fail("invalid_argument", "state: no build has arrived yet, so nothing could be recognized; add the step to your CI first and use the preview");
    db.origin = { ...db.origin, state: b.state, paths: b.paths ?? [], image_prefixes: b.image_prefixes ?? [] };
    return HttpResponse.json(db.origin);
  })),
  http.get(`${API}/origin/programs`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const verdicts = (p.get("verdict") ?? "").split(",").filter(Boolean);
    const text = (p.get("q") ?? "").toLowerCase();
    const offset = Number(p.get("offset") ?? 0);
    const limit = Number(p.get("limit") ?? 50);
    const rows = db.programs.filter(
      (x) => (!p.get("host_id") || x.host_id === p.get("host_id")) && (!verdicts.length || verdicts.includes(x.verdict)) && `${x.reference} ${x.used_by.join(" ")}`.toLowerCase().includes(text),
    );
    return HttpResponse.json({ programs: rows.slice(offset, offset + limit), total: rows.length, has_more: offset + limit < rows.length });
  })),
  http.post(`${API}/origin/accept`, admin(async ({ request }) => {
    const reason = (await json<{ reason: string }>(request)).reason?.trim();
    if (!reason) return fail("invalid_argument", "reason: is required");
    if (db.origin.state !== "preview") return fail("invalid_argument", "state: what runs can be accepted only in the preview");
    let n = 0;
    for (const x of db.programs)
      if (x.verdict === "unknown" || x.verdict === "changed") {
        n++;
        Object.assign(x, { verdict: "match", build: { ...db.builds[0]!, accepted: true, note: reason, sent_by: mockUser().email } });
      }
    db.origin = { ...db.origin, verdicts: { ...db.origin.verdicts, unknown: 0, changed: 0, match: (db.origin.verdicts.match ?? 0) + n } };
    return HttpResponse.json({ accepted: n });
  })),
  http.get(`${API}/builds`, admin(() => HttpResponse.json({ builds: db.builds, total: db.builds.length, has_more: false }))),
];
