// The attack made of two findings of mocks/security.ts, what is looked up about addresses, and linked Telegram accounts (D-174).
import { http, HttpResponse } from "msw";
import type { SecurityAddressSettings, SecurityAddressSettingsInput, SecurityExposure, SecurityExposureInput, SecurityAttack, SecurityAttackDetail, SecurityTelegram } from "@/api/security";
import { mockUser } from "./account";
import { formatTs } from "./fixtures";
import { admin, changeMockFindings, fail, json, MOCK_ATTACK_ID, mockFindings, noContent } from "./security";

const API = "*/api/v1/security";
const HOUR = 3_600_000;

interface MockState {
  addresses: SecurityAddressSettings;
  exposure: SecurityExposure;
  telegram: SecurityTelegram;
}

function seed(): MockState {
  const now = Date.now();
  const list = (id: string, name: string, kind: string, entries: number, licence: string, more: Partial<SecurityAddressSettings["lists"][number]> = {}) => ({
    list: id, name, kind, enabled: true, home: "https://example.com/list", licence, entries, synced_at: formatTs(now - HOUR), error: "", ...more,
  });
  return {
    addresses: {
      lookups: true, lookups_allowed: true, secrets_configured: true,
      abuseipdb: { key_set: false, key_set_at: null, key_set_by_email: "", key_unreadable: false, used_today: 0, error: "" },
      lists: [
        list("feodo", "abuse.ch Feodo Tracker", "c2", 5, "CC0"),
        list("spamhaus-drop", "Spamhaus DROP", "hijacked", 1700, "© The Spamhaus Project", { error: "HTTP 503 Service Unavailable" }),
        list("tor-exits", "Tor exits", "tor", 0, "Published by the Tor Project for this purpose", { enabled: false, synced_at: null }),
      ],
    },
    exposure: {
      enabled: true, allowed: true, index_url: "https://internetdb.shodan.io", addresses: [], allowed_ports: [22, 80, 443],
      results: [
        { address: "192.0.2.10", host_id: "host-web-1", name: "web-1", source: "host", asked_at: formatTs(now - HOUR), answered_at: formatTs(now - HOUR), known: true, ports: [22, 443, 5432], cves: [], tags: [], error: "" },
        { address: "192.0.2.20", host_id: "host-db-1", name: "<b>db-1</b>", source: "host", asked_at: formatTs(now - HOUR), answered_at: null, known: false, ports: [], cves: [], tags: [], error: "the index answered 503" },
      ],
    },
    telegram: {
      channels: [{ id: "c4a00000-0000-4000-8000-000000000001", name: "Ops chat", bot: "openlog_ops_bot", listening: true, last_poll_at: formatTs(now), error: "", ignored: 3 }],
      links: [{ user_id: "7c1e2d9a-3b4f-4e5a-8b6c-000000000002", email: "grace@example.com", telegram_name: "<b>@grace</b>", linked_at: formatTs(now - 48 * HOUR), allowed: false, mine: false }],
    },
  };
}

let state = seed();

export function resetMockAttacks(): void {
  state = seed();
}

/** Somebody sends the code to the bot (tests). */
export function useMockTelegramCode(): void {
  state.telegram.links.push({ user_id: mockUser().id, email: mockUser().email, telegram_name: "@me", linked_at: formatTs(Date.now()), allowed: true, mine: true });
}

/** No channel has buttons (tests). */
export function setMockTelegram(next: Partial<SecurityTelegram>): void {
  state.telegram = { ...state.telegram, ...next };
}

export function attack(): SecurityAttackDetail {
  const findings = mockFindings().filter((f) => f.attack_id === MOCK_ATTACK_ID).sort((a, b) => a.first_seen_at.localeCompare(b.first_seen_at));
  const has = (s: string) => findings.some((f) => f.status === s);
  const summary: SecurityAttack = {
    id: MOCK_ATTACK_ID, status: has("open") ? "open" : has("acknowledged") ? "acknowledged" : "resolved", severity: "critical", base_severity: "high", raised_by: ["hosts", "phases"],
    title: findings[0]?.title ?? "", host_ids: [...new Set(findings.map((f) => f.subject.id))], hosts: [...new Set(findings.map((f) => f.subject.name ?? f.subject.id))], phases: ["access", "execution"],
    finding_count: findings.length, open_finding_count: findings.filter((f) => f.status === "open" || f.status === "acknowledged").length,
    first_seen_at: findings.map((f) => f.first_seen_at).sort()[0]!, last_seen_at: findings.map((f) => f.last_seen_at).sort().at(-1)!,
  };
  const timeline = findings
    .flatMap((f) => (f.evidence.length ? f.evidence : [{ at: f.last_seen_at, text: "" }]).map((e) => ({ at: e.at, finding_id: f.id, severity: f.severity, subject: f.subject, title: f.title, text: e.text, phase: "access" })))
    .sort((a, b) => a.at.localeCompare(b.at));
  return { ...summary, findings, timeline };
}

export const securityAttackHandlers = [
  http.get(`${API}/attacks`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const { findings: _f, timeline: _t, ...a } = attack();
    const attacks = (!p.get("status") || p.get("status")!.split(",").includes(a.status)) && (!p.get("host_id") || a.host_ids.includes(p.get("host_id")!)) ? [a] : [];
    return HttpResponse.json({ attacks, total: attacks.length, has_more: false });
  })),
  http.get(`${API}/attacks/:id`, admin(({ params }) => (params.id === MOCK_ATTACK_ID ? HttpResponse.json(attack()) : fail("not_found", "not found")))),
  http.post(`${API}/attacks/:id/status`, admin(async ({ params, request }) => {
    if (params.id !== MOCK_ATTACK_ID) return fail("not_found", "not found");
    const b = await json<{ status: string; note: string }>(request);
    if (!["open", "acknowledged", "resolved"].includes(b.status ?? "")) return fail("invalid_argument", "status: must be open, acknowledged or resolved");
    changeMockFindings(attack().findings.map((f) => f.id), b.status!, b.note);
    return HttpResponse.json(attack());
  })),
  http.get(`${API}/addresses`, admin(() => HttpResponse.json(state.addresses))),
  http.put(`${API}/addresses`, admin(async ({ request }) => {
    const b = await json<SecurityAddressSettingsInput>(request);
    if (b.abuseipdb_key && !/^[A-Za-z0-9]{40,128}$/.test(b.abuseipdb_key)) return fail("invalid_argument", "abuseipdb_key: this is not an AbuseIPDB key");
    const abuseipdb =
      b.abuseipdb_key === undefined
        ? state.addresses.abuseipdb
        : { key_set: b.abuseipdb_key !== "", key_set_at: b.abuseipdb_key ? formatTs(Date.now()) : null, key_set_by_email: b.abuseipdb_key ? mockUser().email : "", key_unreadable: false, used_today: 0, error: "" };
    state.addresses = { ...state.addresses, lookups: !!b.lookups, abuseipdb };
    return HttpResponse.json(state.addresses);
  })),
  http.get(`${API}/exposure`, admin(() => HttpResponse.json(state.exposure))),
  http.put(`${API}/exposure`, admin(async ({ request }) => {
    const b = await json<SecurityExposureInput>(request);
    if (b.addresses?.some((a) => a.startsWith("10."))) return fail("invalid_argument", "addresses: \"10.0.0.1\" is not one public IP address");
    state.exposure = { ...state.exposure, enabled: !!b.enabled, addresses: b.addresses ?? [], allowed_ports: b.allowed_ports ?? [] };
    return HttpResponse.json(state.exposure);
  })),
  http.get(`${API}/telegram`, admin(() => HttpResponse.json(state.telegram))),
  http.post(`${API}/telegram/code`, admin(async ({ request }) => {
    const b = await json<{ channel_id: string }>(request);
    if (!state.telegram.channels.some((c) => c.id === b.channel_id)) return fail("invalid_argument", "channel_id: choose a Telegram channel that is switched on and has buttons");
    return HttpResponse.json({ command: "/link ABCDE-23456", expires_at: formatTs(Date.now() + 600_000) }, { status: 201 });
  })),
  http.delete(`${API}/telegram/links/:user`, admin(({ params }) => {
    state.telegram.links = state.telegram.links.filter((l) => l.user_id !== params.user);
    return noContent();
  })),
];
