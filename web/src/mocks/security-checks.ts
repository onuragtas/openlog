// Mock custom checks (docs/contracts/custom-checks.md): one that found something, one that does not run, one defined on its host and a
// database watch, with the server's rules about versions and about who may edit.
import { http, HttpResponse } from "msw";
import type { SecurityCheckDefinition, SecurityCheckDetail, SecurityCheckHost, SecurityCheckQuery, SecurityCheckState, SecurityCheckTemplate, SecurityCheckTest } from "@/api/security";
import { MOCK_EMAIL } from "./account";
import { formatTs, HOST_IDS } from "./fixtures";
import { admin, fail } from "./security";

const API = "*/api/v1/security/checks";
const MIN = 60_000;

const WALLET_SQL = `SELECT w.id, w.balance, coalesce(t.total, 0) AS total
FROM wallet w
LEFT JOIN (SELECT wallet_id, sum(amount) AS total FROM wallet_transaction GROUP BY wallet_id) t ON t.wallet_id = w.id
WHERE w.balance <> coalesce(t.total, 0)`;

const templates: SecurityCheckTemplate[] = [
  {
    id: "wallet-balance", name: { en: "Balance does not match its transactions", tr: "Bakiye işlemlerinin toplamını tutmuyor" },
    description: { en: "The balance of a wallet is the sum of its transactions.", tr: "Bir cüzdanın bakiyesi işlemlerinin toplamıdır." },
    severity: "critical", kind: "rows", columns: [{ name: "id" }, { name: "balance" }, { name: "total" }], operator: "", threshold: 0, interval_seconds: 300,
    sql: { postgresql: WALLET_SQL, mysql: WALLET_SQL },
  },
  {
    id: "sign-up-burst", name: { en: "Burst of sign-ups", tr: "Kayıt patlaması" }, description: { en: "Many more accounts than usual.", tr: "Her zamankinden çok hesap." },
    severity: "medium", kind: "number", columns: [{ name: "sign_ups" }], operator: ">", threshold: 200, interval_seconds: 600,
    sql: {
      postgresql: "SELECT count(*) AS sign_ups FROM app_user WHERE created_at > now() - interval '1 hour'",
      mysql: "SELECT count(*) AS sign_ups FROM app_user WHERE created_at > now() - interval 1 hour",
    },
  },
];

const state = (s: Partial<SecurityCheckState> = {}): SecurityCheckState => ({
  status: "waiting", error: "", error_text: null, last_run_at: null, last_success_at: null, duration_ms: 0, row_count: 0, truncated: false, value: null, rows: [], problems: [], last_line_at: null, ...s,
});

function seed() {
  const now = Date.now();
  const ago = (ms: number) => formatTs(now - ms);
  const query = (q: Partial<SecurityCheckQuery>): SecurityCheckQuery => ({ kind: "rows", database: "shop", sql: WALLET_SQL, columns: [{ name: "id" }], interval_seconds: 300, timeout_seconds: 5, ...q });
  const check = (id: string, definition: SecurityCheckDefinition, more: Partial<SecurityCheckDetail>): SecurityCheckDetail => ({
    id, type: definition.watch ? "database_watch" : "query", origin: "console", enabled: true, version: 1, definition, host_name: "db-1", state: state(), open_findings: 0,
    created_by_email: MOCK_EMAIL, updated_by_email: MOCK_EMAIL, created_at: ago(9 * 24 * 60 * MIN), updated_at: ago(2 * 24 * 60 * MIN), runs: [],
    versions: [{ version: 1, definition, restored_from: null, created_by_email: MOCK_EMAIL, created_at: ago(9 * 24 * 60 * MIN) }], ...more,
  });
  const wallet: SecurityCheckDefinition = { name: "Balance does not match its transactions", severity: "critical", remediation: "Stop payouts of these wallets.", host_id: HOST_IDS.db, query: query({ columns: [{ name: "id" }, { name: "balance" }, { name: "total" }] }) };
  return {
    checks: [
      check("wallet-balance", wallet, {
        version: 2, open_findings: 1,
        state: state({ status: "violated", last_run_at: ago(3 * MIN), last_success_at: ago(3 * MIN), duration_ms: 41, row_count: 2, rows: [{ values: ["17", "120.50", "20.50"] }, { values: ["<b>18</b>", "5.00", "0"] }] }),
        runs: [
          { version: 2, status: "violated", error: "", row_count: 2, value: null, runs: 12, first_at: ago(58 * MIN), last_at: ago(3 * MIN), duration_ms: 41 },
          { version: 2, status: "ok", error: "", row_count: 0, value: null, runs: 540, first_at: ago(2 * 24 * 60 * MIN), last_at: ago(63 * MIN), duration_ms: 38 },
        ],
        versions: [
          { version: 2, definition: wallet, restored_from: null, created_by_email: MOCK_EMAIL, created_at: ago(2 * 24 * 60 * MIN) },
          { version: 1, definition: { ...wallet, query: query({ sql: "SELECT id FROM wallet WHERE balance < 0" }) }, restored_from: null, created_by_email: MOCK_EMAIL, created_at: ago(9 * 24 * 60 * MIN) },
        ],
      }),
      check("new-administrator", { name: "New administrator", severity: "high", host_id: HOST_IDS.db, query: query({ kind: "events", sql: "SELECT id FROM app_user WHERE role_changed_at > '{since}'" }) }, {
        state: state({ status: "error", error: "sqlstate_42501", error_text: { en: "The database account may not read one of these tables or columns.", tr: "Veritabanı hesabının bu tablolardan ya da kolonlardan birini okuma yetkisi yok." }, last_run_at: ago(4 * MIN), last_success_at: ago(190 * MIN) }),
      }),
      check("host.1f2e3d4c5b.open-refunds", { name: "Refunds nobody approved", severity: "medium", host_id: HOST_IDS.db, query: query({ sql: "" }) }, {
        origin: "host", created_by_email: "", updated_by_email: "", state: state({ status: "ok", last_run_at: ago(MIN), last_success_at: ago(MIN), duration_ms: 12 }),
      }),
      check("shop-database", {
        name: "Shop database", host_id: HOST_IDS.db,
        watch: { engine: "postgresql", database: "shop", container: "", inspect: "shop", tables: ["public.wallet", "public.payout"], writers: ["shop_app@10.0.0.11"], clients: ["openlog_check@127.0.0.1"], decoy_roles: ["reporting_old"], decoy_tables: [{ name: "public.bank_accounts_old", readers: ["backup@local"] }], quiet_minutes: 30 },
      }, {
        state: state({ status: "violated", last_run_at: ago(2 * MIN), last_success_at: ago(2 * MIN), last_line_at: ago(MIN), problems: [{ code: "table_not_audited", subject: "public.payout", text: { en: "writes to this table are not audited", tr: "bu tabloya yazma denetlenmiyor" } }] }),
      }),
    ] as SecurityCheckDetail[],
    tests: new Map<string, SecurityCheckTest>(),
  };
}

let db = seed();
export function resetMockChecks(): void {
  db = seed();
}

const hosts = (): SecurityCheckHost[] => [
  {
    host_id: HOST_IDS.db, host_name: "db-1", agent_version: "0.1.164", last_seen_at: formatTs(Date.now() - 10_000), online: true,
    databases: [{ name: "shop", engine: "postgresql", remote_sql: true, values: "shown" }, { name: "blog", engine: "mysql", remote_sql: true, values: "shown" }, { name: "ledger", engine: "postgresql", remote_sql: false, values: "none" }],
  },
];

const find = (id: unknown) => db.checks.find((c) => c.id === id);
const gone = () => fail("not_found", "not found");

function change(c: SecurityCheckDetail, definition: SecurityCheckDefinition, restored: number | null) {
  c.version += 1;
  c.definition = definition;
  c.updated_at = formatTs(Date.now());
  c.state = state();
  c.versions = [{ version: c.version, definition, restored_from: restored, created_by_email: MOCK_EMAIL, created_at: c.updated_at }, ...c.versions];
  return HttpResponse.json(c);
}

export const securityCheckHandlers = [
  http.get(API, admin(() => HttpResponse.json({ checks: db.checks.map(({ runs: _runs, versions: _versions, ...c }) => c), can_manage: true }))),
  http.get(`${API}/hosts`, admin(() => HttpResponse.json({ hosts: hosts() }))),
  http.get(`${API}/templates`, admin(() => HttpResponse.json({ templates }))),
  http.post(`${API}/tests`, admin(async ({ request }) => {
    const input = (await request.json()) as { host_id: string; query: SecurityCheckQuery };
    const test: SecurityCheckTest = { id: `test-${db.tests.size + 1}`, status: "queued", created_at: formatTs(Date.now()), columns: input.query.columns };
    db.tests.set(test.id, {
      ...test, status: "done",
      result: state({ status: "violated", last_run_at: formatTs(Date.now()), duration_ms: 9, row_count: 1, value: input.query.kind === "number" ? 212 : null, rows: [{ values: input.query.columns.map((_, i) => String(41 + i)) }] }),
    });
    return HttpResponse.json(test, { status: 202 });
  })),
  http.get(`${API}/tests/:id`, admin(({ params }) => {
    const test = db.tests.get(String(params.id));
    return test ? HttpResponse.json(test) : gone();
  })),
  http.post(API, admin(async ({ request }) => {
    const { id, definition } = (await request.json()) as { id: string; definition: SecurityCheckDefinition };
    if (find(id)) return fail("invalid_argument", "id: a check with this id exists");
    const at = formatTs(Date.now());
    const c: SecurityCheckDetail = {
      id, type: definition.watch ? "database_watch" : "query", origin: "console", enabled: true, version: 1, definition, host_name: "db-1", state: state(), open_findings: 0, created_by_email: MOCK_EMAIL,
      updated_by_email: MOCK_EMAIL, created_at: at, updated_at: at, runs: [], versions: [{ version: 1, definition, restored_from: null, created_by_email: MOCK_EMAIL, created_at: at }],
    };
    db.checks.push(c);
    return HttpResponse.json(c, { status: 201 });
  })),
  http.get(`${API}/:id`, admin(({ params }) => {
    const c = find(params.id);
    return c ? HttpResponse.json(c) : gone();
  })),
  http.put(`${API}/:id`, admin(async ({ params, request }) => {
    const c = find(params.id);
    if (!c) return gone();
    const { version, definition } = (await request.json()) as { version: number; definition: SecurityCheckDefinition };
    if (c.origin === "host") return fail("invalid_argument", "check: is defined in a file on its host");
    return version === c.version ? change(c, definition, null) : fail("failed_precondition", "somebody else changed this check in the meantime; load it again");
  })),
  http.post(`${API}/:id/restore`, admin(async ({ params, request }) => {
    const c = find(params.id);
    const { version } = (await request.json()) as { version: number };
    const old = c?.versions.find((v) => v.version === version);
    return c && old ? change(c, old.definition, version) : gone();
  })),
  http.put(`${API}/:id/enabled`, admin(async ({ params, request }) => {
    const c = find(params.id);
    if (!c) return gone();
    c.enabled = ((await request.json()) as { enabled: boolean }).enabled;
    return new HttpResponse(null, { status: 204 });
  })),
  http.delete(`${API}/:id`, admin(({ params }) => {
    const before = db.checks.length;
    db.checks = db.checks.filter((c) => c.id !== params.id);
    return before === db.checks.length ? gone() : new HttpResponse(null, { status: 204 });
  })),
];
