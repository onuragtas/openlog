// MSW handlers for the settings of the installation (internal/api/installation.go).
import { http, HttpResponse } from "msw";
import type { InstallationPatch, InstallationSettings } from "@/api/installation";
import { authenticate } from "./account";

const API = "*/api/v1/installation";

function initial(): InstallationSettings {
  return {
    can_manage: true,
    secrets_available: true,
    signup: { open: true, allowed: true },
    heartbeat: { set: false, host: "", source: "default", checked_at: "2026-09-13T10:00:00Z", last_success_at: null, problem: "", error: "" },
    notices: {
      organization_name: "Default",
      here: true,
      channel_ids: [],
      channels: [
        { id: "ch-slack", name: "Ops Slack", type: "slack", enabled: true },
        { id: "ch-mail", name: "On-call mail", type: "email", enabled: false },
      ],
    },
    backup: {
      available: true,
      enabled: true,
      at: "02:30",
      keep_days: 7,
      s3: null,
      sources: { enabled: "default", at: "default", keep_days: "default", s3: "default" },
      last_success_at: "2026-09-13T02:30:00Z",
      last_file: "daily-20260913T023000Z-0.9.0.dump",
      size_bytes: 5_242_880,
      error: "",
      copy_last_success_at: null,
      copy_error: "",
      warning: "",
      last_request: null,
      recipients: [],
      can_encrypt: true,
      encrypted: false,
      encryption_warning: "",
      restore_test: {
        enabled: true,
        last_success_at: "2026-09-13T02:31:00Z",
        last_attempt_at: "2026-09-13T02:31:00Z",
        file: "daily-20260913T023000Z-0.9.0.dump",
        tables: 182,
        rows: 25686,
        seconds: 21,
        error: "",
        warning: "",
      },
      security_logs: { enabled: false, last_success_at: null, error: "" },
    },
    updater: { interval: "1h0m0s", maintenance_window: "", interval_source: "default", maintenance_window_source: "default" },
  };
}

let state = initial();

/** Resets the settings; over replaces some of them (tests). */
export function resetMockInstallation(over: Partial<InstallationSettings> = {}): void {
  state = { ...initial(), ...over };
}

export const installationHandlers = [
  http.get(`${API}/settings`, ({ request }) => {
    const ctx = authenticate(request);
    return ctx instanceof Response ? ctx : HttpResponse.json(state);
  }),
  http.patch(`${API}/settings`, async ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const p = (await request.json()) as InstallationPatch;
    const next = structuredClone(state);
    if (p.heartbeat_url !== undefined) {
      const host = p.heartbeat_url ? new URL(p.heartbeat_url).host : "";
      next.heartbeat = { ...next.heartbeat, set: host !== "", host, source: host ? "console" : "default" };
    }
    if (p.signup_open !== undefined) next.signup = { ...next.signup, open: p.signup_open };
    if (p.notices) next.notices = { ...next.notices, here: true, channel_ids: p.notices.channel_ids };
    if (p.backup) {
      const { s3, restore_test, security_logs, ...rest } = p.backup;
      next.backup = { ...next.backup, ...rest };
      if (next.backup.restore_test && restore_test !== undefined) next.backup.restore_test.enabled = restore_test;
      if (next.backup.security_logs && security_logs !== undefined) next.backup.security_logs.enabled = security_logs;
      if (s3 === null) next.backup.s3 = null;
      else if (s3) next.backup.s3 = { url: s3.url, region: s3.region ?? "", access_key_id: s3.access_key_id ?? "", secret_set: !!s3.secret_access_key || !!next.backup.s3?.secret_set };
    }
    if (p.updater && next.updater) {
      next.updater = { ...next.updater, interval: p.updater.interval || "1h0m0s", maintenance_window: p.updater.maintenance_window ?? "", interval_source: "console" };
    }
    state = next;
    return HttpResponse.json(state);
  }),
  http.post(`${API}/heartbeat/test`, ({ request }) => {
    const ctx = authenticate(request);
    return ctx instanceof Response ? ctx : HttpResponse.json({ ok: true, error: "", problem: "" });
  }),
  http.post(`${API}/backup/key`, ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const key = { public_key: "age1mockpublickey", private_key: "AGE-SECRET-KEY-1MOCK" };
    return HttpResponse.json({ ...key, key_file: `# public key: ${key.public_key}\n${key.private_key}\n` });
  }),
  http.post(`${API}/backup/test`, ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const at = new Date().toISOString();
    state = {
      ...state,
      backup: { ...state.backup, last_request: { state: "done", message: "daily-now.dump (5242880 bytes), restored as a test: 182 tables, 25686 rows", requested_at: at, finished_at: at } },
    };
    return HttpResponse.json({ state: "pending", message: "", requested_at: at, finished_at: null }, { status: 202 });
  }),
  http.post(`${API}/backup/run`, ({ request }) => {
    const ctx = authenticate(request);
    if (ctx instanceof Response) return ctx;
    const at = new Date().toISOString();
    state = { ...state, backup: { ...state.backup, last_request: { state: "done", message: "daily-now.dump (5242880 bytes)", requested_at: at, finished_at: at } } };
    return HttpResponse.json({ state: "pending", message: "", requested_at: at, finished_at: null }, { status: 202 });
  }),
];
