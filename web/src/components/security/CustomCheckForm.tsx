// Writing a custom check (docs/contracts/custom-checks.md §7): a query with a test that shows its rows and opens no finding, or a watch
// over the log of a database. Only for a signed-in admin; the page does not mount it for anybody else.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, X } from "lucide-react";
import { useId, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { hostsQuery } from "@/api/queries";
import {
  createSecurityCheck,
  SECURITY_LISTS_KEY,
  securityCheckHostsQuery,
  securityCheckTemplatesQuery,
  testSecurityCheck,
  updateSecurityCheck,
  type SecurityCheck,
  type SecurityCheckDefinition,
  type SecurityCheckQuery,
  type SecurityCheckWatch,
} from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { SECURITY_SEVERITIES } from "@/lib/security";
import { CHECK_KINDS, CHECK_OPERATORS, checkId, COLUMN_MASKS, databaseOptions, decoyTablesText, lines, localText, MAX_COLUMNS, parseDecoyTables } from "@/lib/security-checks";
import { CheckResult } from "./CheckResult";

const AREA = "w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs";

interface FormProps {
  check: SecurityCheck | null;
  onDone: () => void;
}

/** What both forms share: the name, the id of a new check, saving and its error. */
function CheckForm({ check, name, setName, definition, children, after, onDone, ready }: FormProps & { name: string; setName: (v: string) => void; definition: () => SecurityCheckDefinition; children: ReactNode; after?: ReactNode; ready: boolean }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [ownId, setOwnId] = useState<string | null>(null);
  const newId = ownId ?? checkId(name);
  const save = useMutation({
    mutationFn: () => (check ? updateSecurityCheck(check.id, check.version, definition()) : createSecurityCheck(newId, definition())),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone();
    },
  });
  return (
    <form
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="check-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-name`} label={t("security.checks.form.name")} hint={definition().query ? t("security.checks.form.nameHint") : undefined}>
          <Input id={`${id}-name`} required maxLength={200} value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        {!check && (
          <Field id={`${id}-id`} label={t("security.checks.form.id")} hint={t("security.checks.form.idHint")}>
            <Input id={`${id}-id`} required maxLength={100} pattern="[a-z0-9][a-z0-9._\-]*" className="font-mono" value={newId} onChange={(e) => setOwnId(e.target.value)} />
          </Field>
        )}
      </div>
      {children}
      <div className="flex flex-wrap items-center gap-2">
        <WriteGuard>
          <Button type="submit" disabled={save.isPending || !ready || !name.trim()}>
            {check ? t("security.checks.form.save") : t("security.checks.form.create")}
          </Button>
        </WriteGuard>
        {after}
        <Button type="button" variant="ghost" onClick={onDone}>
          {t("common.cancel")}
        </Button>
        <FormError error={save.error} />
      </div>
    </form>
  );
}

const EMPTY_QUERY: SecurityCheckQuery = { kind: "rows", database: "", sql: "", columns: [{ name: "id", mask: "" }], allowed_rows: 0, operator: ">", threshold: 0, interval_seconds: 300, timeout_seconds: 5 };

export function QueryCheckForm({ check, onDone }: FormProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const hosts = useQuery(securityCheckHostsQuery());
  const templates = useQuery({ ...securityCheckTemplatesQuery(), enabled: !check });
  const d = check?.definition;
  const [name, setName] = useState(d?.name ?? "");
  const [severity, setSeverity] = useState(d?.severity ?? "high");
  const [remediation, setRemediation] = useState(d?.remediation ?? "");
  const [description, setDescription] = useState(d?.description ?? "");
  const [query, setQuery] = useState<SecurityCheckQuery>({ ...EMPTY_QUERY, ...d?.query });
  const [template, setTemplate] = useState("");
  const [place, setPlace] = useState(d ? JSON.stringify([d.host_id, d.query?.database ?? ""]) : "");
  const options = databaseOptions(hosts.data ?? []);
  const chosen = options.find((o) => o.value === place);
  const [hostId = "", database = ""] = place ? (JSON.parse(place) as string[]) : [];
  const change = (patch: Partial<SecurityCheckQuery>) => {
    setQuery((q) => ({ ...q, ...patch }));
    test.reset();
  };
  const input = (): SecurityCheckQuery => {
    const columns = query.columns.map((c) => ({ ...c, name: c.name.trim() })).filter((c) => c.name);
    const common = { kind: query.kind, database, sql: query.sql, columns, interval_seconds: query.interval_seconds, timeout_seconds: query.timeout_seconds };
    if (query.kind === "number") return { ...common, operator: query.operator, threshold: query.threshold };
    return query.kind === "rows" ? { ...common, allowed_rows: query.allowed_rows } : common;
  };
  const test = useMutation({ mutationFn: () => testSecurityCheck(hostId, input()) });
  const sqlFor = (templateId: string, engine: string | undefined) => templates.data?.find((x) => x.id === templateId)?.sql[engine === "mysql" ? "mysql" : "postgresql"];

  const applyTemplate = (next: string) => {
    setTemplate(next);
    const x = templates.data?.find((v) => v.id === next);
    if (!x) return;
    setName(localText(x.name, lang)!);
    setDescription(localText(x.description, lang)!);
    setSeverity(x.severity);
    change({ kind: x.kind, columns: x.columns, operator: x.operator || ">", threshold: x.threshold, interval_seconds: x.interval_seconds, sql: sqlFor(next, chosen?.engine)! });
  };
  const choosePlace = (next: string) => {
    setPlace(next);
    test.reset();
    // The two engines write times differently. What somebody has changed already is theirs.
    const engine = options.find((o) => o.value === next)?.engine;
    if (template && (query.sql === sqlFor(template, "postgresql") || query.sql === sqlFor(template, "mysql"))) setQuery((q) => ({ ...q, sql: sqlFor(template, engine)! }));
  };
  const setColumn = (i: number, patch: Partial<SecurityCheckQuery["columns"][number]>) => change({ columns: query.columns.map((c, j) => (i === j ? { ...c, ...patch } : c)) });

  return (
    <CheckForm
      check={check}
      name={name}
      setName={setName}
      onDone={onDone}
      ready={!!hostId && !!query.sql.trim()}
      definition={() => ({ name: name.trim(), description, severity, remediation, host_id: hostId, query: input() })}
      after={
        <Button type="button" variant="outline" disabled={test.isPending || !chosen?.allowed || !query.sql.trim()} onClick={() => test.mutate()}>
          {test.isPending ? t("security.checks.test.running") : t("security.checks.test.run")}
        </Button>
      }
    >
      {!check && (
        <Field id={`${id}-template`} label={t("security.checks.form.template")} hint={t("security.checks.form.templateHint")}>
          <NativeSelect id={`${id}-template`} value={template} onChange={(e) => applyTemplate(e.target.value)}>
            <option value="">{t("security.checks.form.noTemplate")}</option>
            {templates.data?.map((x) => (
              <option key={x.id} value={x.id}>
                {localText(x.name, lang)}
              </option>
            ))}
          </NativeSelect>
        </Field>
      )}
      <Field id={`${id}-place`} label={t("security.checks.form.database")} hint={hosts.data?.length === 0 ? t("security.checks.form.noHosts") : t("security.checks.form.databaseHint")}>
        <NativeSelect id={`${id}-place`} required value={place} onChange={(e) => choosePlace(e.target.value)}>
          <option value="">{t("security.checks.form.choose")}</option>
          {place && !chosen && <option value={place}>{`${check?.host_name || hostId} · ${database}`}</option>}
          {options.map((o) => (
            <option key={o.value} value={o.value} disabled={!o.allowed}>
              {o.allowed ? o.label : t("security.checks.form.notAllowed", { name: o.label })}
            </option>
          ))}
        </NativeSelect>
      </Field>
      <Field id={`${id}-kind`} label={t("security.checks.form.kind")} hint={t(`security.checks.kindHints.${query.kind as "rows"}`)}>
        <NativeSelect id={`${id}-kind`} value={query.kind} onChange={(e) => change({ kind: e.target.value })}>
          {CHECK_KINDS.map((k) => (
            <option key={k} value={k}>
              {t(`security.checks.kinds.${k}`)}
            </option>
          ))}
        </NativeSelect>
      </Field>
      <Field id={`${id}-sql`} label={t("security.checks.form.sql")} hint={t("security.checks.form.sqlHint")}>
        <textarea id={`${id}-sql`} required rows={10} maxLength={16384} spellCheck={false} autoCapitalize="off" autoCorrect="off" className={AREA} value={query.sql} aria-describedby={`${id}-sql-hint`} onChange={(e) => change({ sql: e.target.value })} />
      </Field>
      <Section title={t("security.checks.form.columns")} description={t(`security.checks.columnHints.${query.kind as "rows"}`)}>
        {query.columns.map((c, i) => (
          <div key={i} className="flex flex-wrap items-center gap-2">
            <Input aria-label={t("security.checks.form.columnName", { n: i + 1 })} className="w-full font-mono sm:w-56" maxLength={63} value={c.name} onChange={(e) => setColumn(i, { name: e.target.value })} />
            <NativeSelect aria-label={t("security.checks.form.columnMask", { n: i + 1 })} className="w-auto" value={c.mask ?? ""} onChange={(e) => setColumn(i, { mask: e.target.value })}>
              {COLUMN_MASKS.map((m) => (
                <option key={m} value={m}>
                  {t(`security.checks.masks.${m === "" ? "none" : m}`)}
                </option>
              ))}
            </NativeSelect>
            <Button type="button" variant="ghost" size="icon" aria-label={t("security.checks.form.removeColumn", { n: i + 1 })} onClick={() => change({ columns: query.columns.filter((_, j) => j !== i) })}>
              <X aria-hidden="true" />
            </Button>
          </div>
        ))}
        {query.columns.length < MAX_COLUMNS && (
          <Button type="button" variant="outline" size="sm" className="w-fit" onClick={() => change({ columns: [...query.columns, { name: "", mask: "" }] })}>
            <Plus aria-hidden="true" />
            {t("security.checks.form.addColumn")}
          </Button>
        )}
      </Section>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {query.kind === "rows" && (
          <Field id={`${id}-allowed`} label={t("security.checks.form.allowedRows")} hint={t("security.checks.form.allowedRowsHint")}>
            <Input id={`${id}-allowed`} type="number" min={0} max={999} required value={query.allowed_rows ?? 0} onChange={(e) => change({ allowed_rows: Number(e.target.value) })} />
          </Field>
        )}
        {query.kind === "number" && (
          <Field id={`${id}-threshold`} label={t("security.checks.form.threshold")}>
            <div className="flex gap-2">
              <NativeSelect aria-label={t("security.checks.form.operator")} className="w-20" value={query.operator} onChange={(e) => change({ operator: e.target.value })}>
                {CHECK_OPERATORS.map((o) => (
                  <option key={o}>{o}</option>
                ))}
              </NativeSelect>
              <Input id={`${id}-threshold`} type="number" step="any" required value={query.threshold ?? 0} onChange={(e) => change({ threshold: Number(e.target.value) })} />
            </div>
          </Field>
        )}
        <Field id={`${id}-severity`} label={t("security.columns.severity")}>
          <NativeSelect id={`${id}-severity`} value={severity} onChange={(e) => setSeverity(e.target.value)}>
            {SECURITY_SEVERITIES.map((s) => (
              <option key={s} value={s}>
                {t(`security.severity.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-interval`} label={t("security.checks.form.interval")}>
          <Input id={`${id}-interval`} type="number" min={1} max={1440} required value={(query.interval_seconds ?? 300) / 60} onChange={(e) => change({ interval_seconds: Number(e.target.value) * 60 })} />
        </Field>
        <Field id={`${id}-timeout`} label={t("security.checks.form.timeout")}>
          <Input id={`${id}-timeout`} type="number" min={1} max={30} required value={query.timeout_seconds ?? 5} onChange={(e) => change({ timeout_seconds: Number(e.target.value) })} />
        </Field>
      </div>
      <Field id={`${id}-what`} label={t("security.detail.remediation")} hint={t("security.checks.form.remediationHint")}>
        <textarea id={`${id}-what`} rows={3} maxLength={4000} className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs" value={remediation} onChange={(e) => setRemediation(e.target.value)} />
      </Field>
      <FormError error={test.error} />
      {test.data && (
        <Section title={t("security.checks.test.title")} description={t("security.checks.test.hint")}>
          {test.data.result ? <CheckResult state={test.data.result} columns={test.data.columns} /> : <p className="text-sm">{t("security.checks.test.expired")}</p>}
        </Section>
      )}
    </CheckForm>
  );
}

const EMPTY_WATCH: SecurityCheckWatch = { engine: "postgresql", database: "", container: "", inspect: "", tables: [], writers: [], clients: [], decoy_roles: [], decoy_tables: [], quiet_minutes: 0 };

export function WatchForm({ check, onDone }: FormProps) {
  const { t } = useTranslation();
  const id = useId();
  const all = useQuery(hostsQuery());
  const offering = useQuery(securityCheckHostsQuery());
  const d = check?.definition;
  const first = { ...EMPTY_WATCH, ...d?.watch };
  const [name, setName] = useState(d?.name ?? "");
  const [hostId, setHostId] = useState(d?.host_id ?? "");
  const [watch, setWatch] = useState(first);
  const [text, setText] = useState({
    tables: (first.tables ?? []).join("\n"),
    writers: (first.writers ?? []).join("\n"),
    clients: (first.clients ?? []).join("\n"),
    decoyRoles: (first.decoy_roles ?? []).join("\n"),
    decoyTables: decoyTablesText(first.decoy_tables),
  });
  const engine = watch.engine === "mariadb" ? "mysql" : "postgresql";
  const inspectable = (offering.data ?? []).find((h) => h.host_id === hostId)?.databases.filter((x) => x.engine === engine) ?? [];
  const hosts = all.data ?? [];
  const list = (key: keyof typeof text, hint: string, placeholder: string) => (
    <Field id={`${id}-${key}`} label={t(`security.checks.watch.${key}`)} hint={hint}>
      <textarea id={`${id}-${key}`} rows={4} spellCheck={false} autoCapitalize="off" className={AREA} placeholder={placeholder} value={text[key]} aria-describedby={`${id}-${key}-hint`} onChange={(e) => setText({ ...text, [key]: e.target.value })} />
    </Field>
  );
  return (
    <CheckForm
      check={check}
      name={name}
      setName={setName}
      onDone={onDone}
      ready={!!hostId && !!watch.database.trim()}
      definition={() => ({
        name: name.trim(),
        host_id: hostId,
        watch: { ...watch, database: watch.database.trim(), container: watch.container?.trim(), tables: lines(text.tables), writers: lines(text.writers), clients: lines(text.clients), decoy_roles: lines(text.decoyRoles), decoy_tables: parseDecoyTables(text.decoyTables) },
      })}
    >
      <p className="text-sm text-muted-foreground">{t("security.checks.watch.intro")}</p>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <Field id={`${id}-host`} label={t("security.checks.watch.host")}>
          <NativeSelect id={`${id}-host`} required value={hostId} onChange={(e) => setHostId(e.target.value)}>
            <option value="">{t("security.checks.form.choose")}</option>
            {hostId && !hosts.some((h) => h.host_id === hostId) && <option value={hostId}>{check?.host_name || hostId}</option>}
            {hosts.map((h) => (
              <option key={h.host_id} value={h.host_id}>
                {h.host_name || h.host_id}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-engine`} label={t("security.checks.watch.engine")}>
          <NativeSelect id={`${id}-engine`} value={watch.engine} onChange={(e) => setWatch({ ...watch, engine: e.target.value, inspect: "" })}>
            <option value="postgresql">PostgreSQL (pgaudit)</option>
            <option value="mariadb">MariaDB (server_audit)</option>
          </NativeSelect>
        </Field>
        <Field id={`${id}-db`} label={t("security.checks.watch.database")} hint={t("security.checks.watch.databaseHint")}>
          <Input id={`${id}-db`} required maxLength={128} value={watch.database} onChange={(e) => setWatch({ ...watch, database: e.target.value })} />
        </Field>
        <Field id={`${id}-container`} label={t("security.checks.watch.container")} hint={t("security.checks.watch.containerHint")}>
          <Input id={`${id}-container`} maxLength={200} value={watch.container ?? ""} onChange={(e) => setWatch({ ...watch, container: e.target.value })} />
        </Field>
        <Field id={`${id}-inspect`} label={t("security.checks.watch.inspect")} hint={t("security.checks.watch.inspectHint")}>
          <NativeSelect id={`${id}-inspect`} value={watch.inspect ?? ""} onChange={(e) => setWatch({ ...watch, inspect: e.target.value })}>
            <option value="">{t("security.checks.watch.noInspect")}</option>
            {watch.inspect && !inspectable.some((x) => x.name === watch.inspect) && <option>{watch.inspect}</option>}
            {inspectable.map((x) => (
              <option key={x.name}>{x.name}</option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-quiet`} label={t("security.checks.watch.quiet")} hint={t("security.checks.watch.quietHint")}>
          <Input id={`${id}-quiet`} type="number" min={0} max={10080} required value={watch.quiet_minutes ?? 0} onChange={(e) => setWatch({ ...watch, quiet_minutes: Number(e.target.value) })} />
        </Field>
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        {list("tables", t("security.checks.watch.tablesHint"), "public.wallet\npublic.payout")}
        {list("writers", t("security.checks.watch.writersHint"), "shop_app@192.0.2.10")}
        {list("clients", t("security.checks.watch.clientsHint"), "openlog_check@127.0.0.1\nbackup@local")}
        {list("decoyRoles", t("security.checks.watch.decoyRolesHint"), "reporting_old")}
        {list("decoyTables", t("security.checks.watch.decoyTablesHint"), "public.bank_accounts_old backup@local")}
      </div>
    </CheckForm>
  );
}
