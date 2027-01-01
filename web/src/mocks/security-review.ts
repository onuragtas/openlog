// MSW handlers for reviews of findings with AI (internal/api/security_review.go, docs/contracts/security-review.md). A review that is asked
// for starts at the next poll and is done at the one after. Its texts hold markup, because a model may repeat what an attacker wrote.
import { http, HttpResponse } from "msw";
import type { SecurityOwnReviewer, SecurityQuestion, SecurityReview, SecurityReviewer, SecurityReviewNote, SecurityReviewNoteInput, SecurityReviewSettings, SecurityReviewSettingsInput } from "@/api/security-review";
import { mockUser } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail, json, MOCK_FINDING_IDS, noContent } from "./security";

const API = "*/api/v1/security";

const MODELS = [
  { id: "claude-opus-5-6", name: "Claude Opus 5.6" },
  { id: "claude-opus-5-5", name: "Claude Opus 5.5" },
  { id: "claude-sonnet-5-6", name: "Claude Sonnet 5.6" },
  { id: "claude-haiku-5-5", name: "Claude Haiku 5.5" },
];

const seedSettings = (): SecurityReviewSettings => ({
  enabled: false,
  active: false,
  automatic: false,
  questions: false,
  model: MODELS[0]!.id,
  language: "en",
  daily_limit: 20,
  used_today: 0,
  api_key_set: false,
  api_key_set_at: null,
  api_key_set_by_email: "",
  api_key_unreadable: false,
  consent_version: 0,
  required_consent_version: 2,
  consent_email: "",
  consent_at: null,
  models: MODELS,
  secrets_configured: true,
  gateway: false,
  provider: "api",
  own: { set_up: true, available: true, problem: "no_reviewer", reviewers: [], consent_version: 0, required_consent_version: 1, consent_email: "", consent_at: null },
});

/** The installation has a reviewer in this state. */
export function setMockReviewer(state: string, patch: Partial<SecurityReviewer> = {}, own: Partial<SecurityOwnReviewer> = {}): void {
  const reviewer: SecurityReviewer = { instance: "4c910fa7e020", version: "0.1.166", tool: "claude-code", tool_version: "2.1.352", state, connected: true, last_seen_at: formatTs(Date.now()), last_job_at: null, test: null, ...patch };
  db.settings.own = { ...db.settings.own!, problem: state === "ready" ? "" : state, reviewers: [reviewer], ...own };
}

const question = (n: number, patch: Partial<SecurityQuestion> = {}): SecurityQuestion => ({
  id: `5ec60000-0000-4000-8000-${String(n).padStart(12, "0")}`,
  question: `who logged in to web-${n} last night?`,
  follows_id: "",
  channel: "ops",
  asked_by_email: mockUser().email,
  asked_at: formatTs(Date.now() - n * 3_600_000),
  finished_at: formatTs(Date.now() - n * 3_600_000 + 40_000),
  status: "done",
  model: MODELS[0]!.id,
  answer: "Only deploy, at 01:12 from the office.\n<b>412</b> attempts from 203.0.113.9 failed.",
  facts: [{ text: "deploy logged in with a key at 01:12.", checks: [1], supported: true }],
  warnings: [],
  error_code: "",
  error: "",
  checks: 2,
  requests: 3,
  input_tokens: 21_000,
  cached_tokens: 12_000,
  output_tokens: 900,
  ...patch,
});

/** As if people had asked n questions; the newest one met a log line that speaks to the reader, the second failed. */
export function askMockQuestions(n: number): void {
  db.questions = Array.from({ length: n }, (_, i) => question(i + 1, i === 0 ? { warnings: ["instructions_in_data"] } : i === 1 ? { status: "failed", answer: "", facts: [], error_code: "limit" } : {}));
}

const seed = () => ({ questions: [] as SecurityQuestion[], settings: seedSettings(), reviews: [] as SecurityReview[], notes: [] as SecurityReviewNote[], next: 1, sentReads: 0 });
let db = seed();

export function resetMockReviews(): void {
  db = seed();
}

/** Switched on, with a key. */
export function enableMockReviews(patch: Partial<SecurityReviewSettings> = {}): void {
  Object.assign(db.settings, { enabled: true, active: true, api_key_set: true, api_key_set_by_email: mockUser().email, api_key_set_at: formatTs(Date.now()), consent_version: 2, consent_email: mockUser().email, consent_at: formatTs(Date.now()) }, patch);
}

/** How often what was sent was read; each is an audit event. */
export const mockSentReads = () => db.sentReads;

const newReview = (findingId: string): SecurityReview => ({
  id: `5ec40000-0000-4000-8000-${String(db.next++).padStart(12, "0")}`,
  finding_id: findingId,
  status: "queued",
  automatic: false,
  requested_by_email: mockUser().email,
  requested_at: formatTs(Date.now()),
  started_at: null,
  finished_at: null,
  model: db.settings.model,
  language: db.settings.language,
  verdict: "",
  confidence: 0,
  summary: "",
  reasons: [],
  todo: [],
  warnings: [],
  stated_verdict: "",
  stated_confidence: 0,
  suggested_note: null,
  error_code: "",
  error: "",
  checks: 0,
  requests: 0,
  input_tokens: 0,
  cached_tokens: 0,
  output_tokens: 0,
});

export const MOCK_ANSWER: Partial<SecurityReview> = {
  status: "done",
  verdict: "suspicious",
  confidence: 47,
  summary: "Most likely a test. One SSH session of deploy ran one command, and echo only printed the text <img src=x onerror=alert(1)>.",
  reasons: [
    { text: "deploy logged in with a key from 198.51.100.7 and stayed for 26 seconds.", checks: [1, 2], supported: true },
    { text: "Nothing was downloaded.", checks: [2], supported: true },
    { text: "The same address attacked other hosts.", checks: [], supported: false },
  ],
  todo: ["Ask the owner of the account deploy whether that was them.", "If not, replace the key."],
  warnings: ["unsupported_reasons", "a_warning_of_tomorrow"],
  stated_verdict: "suspicious",
  stated_confidence: 70,
  suggested_note: { scope: "address", scope_value: "198.51.100.7", text: "198.51.100.7 is the office." },
  checks: 2,
  requests: 3,
  input_tokens: 41_250,
  cached_tokens: 30_000,
  output_tokens: 2_100,
};

/** Moves the review one step at each poll. */
function advance(r: SecurityReview | undefined) {
  if (r?.status === "queued") Object.assign(r, { status: "running", started_at: formatTs(Date.now()), checks: 1 });
  else if (r?.status === "running") Object.assign(r, MOCK_ANSWER, { finished_at: formatTs(Date.now()) });
}

const listFor = (findingId: string) => ({
  active: db.settings.active,
  problem: db.settings.provider === "own" ? db.settings.own!.problem : "",
  used_today: db.settings.used_today,
  daily_limit: db.settings.daily_limit,
  reviews: db.reviews.filter((r) => r.finding_id === findingId),
  notes: db.notes.filter((n) => n.scope === "organization"),
});

const noteFrom = (input: Partial<SecurityReviewNoteInput>, id: string, before?: SecurityReviewNote): SecurityReviewNote => ({
  id,
  scope: input.scope ?? "organization",
  scope_value: input.scope_value ?? "",
  host_name: input.scope === "host" && input.scope_value === HOST_IDS.web ? "web-1" : "",
  text: input.text ?? "",
  suggested: before?.suggested ?? input.suggested ?? false,
  created_by_email: mockUser().email,
  created_at: before?.created_at ?? formatTs(Date.now()),
  updated_at: formatTs(Date.now()),
});

export const securityReviewHandlers = [
  http.get(`${API}/review-settings`, admin(() => HttpResponse.json(db.settings))),
  http.put(`${API}/review-settings`, admin(async ({ request }) => {
    const input = await json<SecurityReviewSettingsInput>(request);
    const s = db.settings;
    if (input.api_key === "") Object.assign(s, { api_key_set: false, api_key_set_at: null, api_key_set_by_email: "" });
    else if (input.api_key) {
      if (!/^[\w.-]{20,300}$/.test(input.api_key)) return fail("invalid_argument", "api_key: this is not an API key");
      Object.assign(s, { api_key_set: true, api_key_set_at: formatTs(Date.now()), api_key_set_by_email: mockUser().email });
    }
    const provider = input.provider ?? s.provider;
    const own = s.own!;
    if (provider === "own") {
      if (input.enabled && !own.set_up) return fail("failed_precondition", "the reviewer is not set up in this installation");
      if (input.enabled && own.consent_version < 1 && input.consent_version !== 1) return fail("invalid_argument", "consent_version: agree to version 1 of the text about what is sent first");
      if (input.consent_version === 1) Object.assign(own, { consent_version: 1, consent_email: mockUser().email, consent_at: formatTs(Date.now()) });
      Object.assign(s, { provider, enabled: input.enabled, active: input.enabled, automatic: input.automatic, questions: input.questions ?? s.questions, model: input.model, language: input.language, daily_limit: input.daily_limit });
      return HttpResponse.json(s);
    }
    s.provider = "api";
    if (input.enabled && !s.api_key_set) return fail("invalid_argument", "api_key: enter the API key of your Anthropic account first");
    if (input.enabled && s.consent_version < 2 && input.consent_version !== 2) return fail("invalid_argument", "consent_version: agree to version 2 of the text about what is sent to Anthropic first");
    if (input.consent_version === 2 && s.consent_version < 2) Object.assign(s, { consent_version: 2, consent_email: mockUser().email, consent_at: formatTs(Date.now()) });
    Object.assign(s, { enabled: input.enabled, automatic: input.automatic, questions: input.questions ?? s.questions, model: input.model, language: input.language, daily_limit: input.daily_limit });
    s.active = s.enabled && s.api_key_set;
    return HttpResponse.json(s);
  })),
  http.post(`${API}/review-settings/test`, admin(() => {
    if (db.settings.provider === "own") {
      const r = db.settings.own!.reviewers[0]!;
      r.test = { requested_at: formatTs(Date.now()), finished_at: formatTs(Date.now()), ok: r.state === "ready", error_code: r.state === "ready" ? "" : r.state, model: "claude-opus-5-6", milliseconds: 2_400 };
      return HttpResponse.json({ ok: false, pending: true, model: "", milliseconds: 0, error_code: "", error: "" });
    }
    return HttpResponse.json({ ok: true, model: db.settings.model, milliseconds: 1_230, error_code: "", error: "" });
  })),
  http.get(`${API}/findings/:id/reviews`, admin(({ params }) => {
    const out = HttpResponse.json(listFor(String(params.id)));
    advance(db.reviews.find((r) => r.finding_id === params.id));
    return out;
  })),
  http.post(`${API}/findings/:id/reviews`, admin(({ params }) => {
    const id = String(params.id);
    if (!Object.values(MOCK_FINDING_IDS).includes(id)) return fail("not_found", "not found");
    if (!db.settings.active) return fail("failed_precondition", "reviews with AI are switched off");
    if (db.reviews.some((r) => r.finding_id === id && (r.status === "queued" || r.status === "running"))) return fail("failed_precondition", "this finding is being reviewed already");
    db.settings.used_today++;
    db.reviews.unshift(newReview(id));
    return HttpResponse.json(listFor(id), { status: 202 });
  })),
  http.get(`${API}/findings/:id/reviews/:review`, admin(({ params }) => {
    const r = db.reviews.find((x) => x.id === params.review && x.finding_id === params.id);
    if (!r) return fail("not_found", "not found");
    db.sentReads++;
    return HttpResponse.json({
      ...r,
      steps: [
        { n: 0, tool: "", input: {}, output: "Check 0, the finding: …", failed: false, at: r.requested_at },
        { n: 1, tool: "search_logs", input: { contains: "deploy" }, output: '{"lines":[{"program":"sudo","text":"DB_PASSWORD=*** <b>x</b>"}]}', failed: false, at: r.requested_at },
      ],
    });
  })),
  http.get(`${API}/questions`, admin(({ request }) => {
    const p = new URL(request.url).searchParams;
    const [limit, offset] = [Number(p.get("limit") ?? 10), Number(p.get("offset") ?? 0)];
    return HttpResponse.json({ questions: db.questions.slice(offset, offset + limit), total: db.questions.length, has_more: offset + limit < db.questions.length });
  })),
  http.get(`${API}/questions/:id`, admin(({ params }) => {
    const x = db.questions.find((q) => q.id === params.id);
    if (!x) return fail("not_found", "not found");
    db.sentReads++;
    return HttpResponse.json({ ...x, steps: [{ n: 1, tool: "logins", input: { host_id: "h1" }, output: '{"logins":["<i>deploy</i>"]}', failed: false, at: x.asked_at }] });
  })),
  http.get(`${API}/review-notes`, admin(() => HttpResponse.json({ notes: db.notes, max_notes: 500 }))),
  http.post(`${API}/review-notes`, admin(async ({ request }) => {
    const n = noteFrom(await json<SecurityReviewNoteInput>(request), `5ec50000-0000-4000-8000-${String(db.next++).padStart(12, "0")}`);
    db.notes.unshift(n);
    return HttpResponse.json(n, { status: 201 });
  })),
  http.put(`${API}/review-notes/:id`, admin(async ({ params, request }) => {
    const i = db.notes.findIndex((n) => n.id === params.id);
    if (i < 0) return fail("not_found", "not found");
    db.notes[i] = noteFrom(await json<SecurityReviewNoteInput>(request), String(params.id), db.notes[i]);
    return HttpResponse.json(db.notes[i]);
  })),
  http.delete(`${API}/review-notes/:id`, admin(({ params }) => {
    db.notes = db.notes.filter((n) => n.id !== params.id);
    return noContent();
  })),
];
