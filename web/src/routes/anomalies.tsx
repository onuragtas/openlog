// Sudden changes that openlog finds by itself (docs/contracts/alerting.md §8, D-204): the list, one change with its curve, and the settings.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getRouteApi, Link, useNavigate } from "@tanstack/react-router";
import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, CheckCircle2, Settings2, Trash2 } from "lucide-react";
import { useId, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
  anomaliesQuery,
  ANOMALY_AREAS,
  ANOMALY_PAGE,
  anomalyQuery,
  anomalySettingsQuery,
  markAnomalyExpected,
  updateAnomalySettings,
  type Anomaly,
  type AnomalyArea,
  type AnomalyCoverage,
  type AnomalyDetail,
  type AnomalyExpectedScope,
  type AnomalyFilter,
  type AnomalySettings,
} from "@/api/anomalies";
import { AnomalyChart } from "@/components/alerts/AnomalyChart";
import { SeverityBadge } from "@/components/alerts/badges";
import { Section } from "@/components/alerts/fields";
import { DateTimeText, FormError } from "@/components/settings/common";
import { parseApiTime } from "@/components/settings/time";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatDurationShort } from "@/lib/alerts";
import { anomalyNormal, anomalySignal, anomalyTitle, anomalyValue } from "@/lib/anomalies";
import { formatDateTime, formatNumber, formatPercent } from "@/lib/format";
import { useNow } from "@/lib/hooks";
import { usePermissions } from "@/lib/org-writable";

const listRoute = getRouteApi("/app/anomalies/");
const detailRoute = getRouteApi("/app/anomalies/$anomalyId");
const STATES = ["active", "ended", "all"] as const;

function Direction({ a }: { a: Pick<Anomaly, "direction" | "severity"> }) {
  const Icon = a.direction === "down" ? ArrowDown : ArrowUp;
  return <Icon className={`size-4 shrink-0 ${a.severity === "critical" ? "text-destructive-text" : "text-warning-text"}`} aria-hidden="true" />;
}

function lasted(a: Anomaly, now: number): string {
  return formatDurationShort(Math.max(0, ((a.ended_at ? parseApiTime(a.ended_at) : now) - parseApiTime(a.started_at)) / 1000));
}

/** What is watched, and why something may be missing. */
function Coverage({ coverage: c }: { coverage: AnomalyCoverage }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  if (c.state === "off" || c.state === "starting") return <p role="status" className="text-sm text-muted-foreground">{t(`anomalies.coverage.${c.state}`)}</p>;
  return (
    <div className="flex flex-col gap-1 text-sm text-muted-foreground" data-testid="anomaly-coverage">
      <p>
        {t("anomalies.coverage.watched", { count: c.watched })}
        {c.learning > 0 && c.learning_until && ` ${t("anomalies.coverage.learning", { count: c.learning, until: formatDateTime(parseApiTime(c.learning_until), locale) })}`}
        {c.skipped > 0 && ` ${t("anomalies.coverage.skipped", { count: c.skipped })}`}
      </p>
      {c.state === "behind" && (
        <p role="alert" className="text-warning-text">
          {t("anomalies.coverage.behind")}
        </p>
      )}
    </div>
  );
}

function AnomalyRows({ anomalies, groups = false }: { anomalies: Anomaly[]; groups?: boolean }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const now = useNow(60_000);
  return (
    <div className="rounded-xl border bg-card">
      <Table mobile="stack">
        <TableHeader>
          <TableRow>
            <TableHead>{t("anomalies.columns.change")}</TableHead>
            <TableHead>{t("anomalies.columns.value")}</TableHead>
            <TableHead>{t("anomalies.columns.began")}</TableHead>
            <TableHead>{t("anomalies.columns.lasted")}</TableHead>
            <TableHead>{t("anomalies.columns.state")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {anomalies.map((a) => (
            <TableRow key={a.id} data-testid="anomaly-row">
              <TableCell className="max-w-xl">
                <div className="flex items-start gap-2">
                  <Direction a={a} />
                  <div className="min-w-0">
                    <Link to="/anomalies/$anomalyId" params={{ anomalyId: a.id }} className="font-medium break-words hover:underline">
                      {anomalyTitle(a, t)}
                    </Link>
                    <p className="text-xs text-muted-foreground">
                      {t(`anomalies.subjectTypes.${a.subject.type}`)}
                      {a.subject.environment && ` · ${a.subject.environment}`}
                      {groups && a.related.length > 0 && ` · ${t("anomalies.others", { count: a.related.length })}`}
                    </p>
                  </div>
                </div>
              </TableCell>
              <TableCell label={t("anomalies.columns.value")}>
                <span className="font-mono">{anomalyValue(a.value, a.unit, t, locale)}</span> <span className="text-xs text-muted-foreground">{anomalyNormal(a, t, locale)}</span>
              </TableCell>
              <TableCell label={t("anomalies.columns.began")} className="whitespace-nowrap">
                <DateTimeText value={a.started_at} relative />
              </TableCell>
              <TableCell label={t("anomalies.columns.lasted")} className="font-mono text-xs whitespace-nowrap">
                {lasted(a, now)}
              </TableCell>
              <TableCell label={t("anomalies.columns.state")}>
                <StateBadges a={a} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}

function StateBadges({ a }: { a: Anomaly }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-wrap gap-1">
      {a.state === "active" ? <SeverityBadge severity={a.severity} /> : <Badge variant="muted">{a.end_reason ? t(`anomalies.endReason.${a.end_reason}`) : t("anomalies.state.ended")}</Badge>}
      {a.expected && a.end_reason !== "expected" && <Badge variant="outline">{t("anomalies.endReason.expected")}</Badge>}
    </div>
  );
}

export function AnomaliesPage() {
  const { t } = useTranslation();
  const uid = useId();
  const search = listRoute.useSearch();
  const navigate = useNavigate({ from: "/anomalies" });
  const state = (STATES as readonly string[]).includes(search.state ?? "") ? (search.state as AnomalyFilter["state"]) : "active";
  const area = (ANOMALY_AREAS as readonly string[]).includes(search.area ?? "") ? (search.area as AnomalyArea) : undefined;
  const page = search.page ?? 1;
  const q = useQuery(anomaliesQuery({ state, area, offset: (page - 1) * ANOMALY_PAGE }));
  const go = (next: { state?: string; area?: string; page?: number }) => void navigate({ search: (prev) => ({ ...prev, page: undefined, ...next }), replace: true });
  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">{t("anomalies.subtitle")}</p>
      <div className="flex flex-wrap items-center gap-2">
        <div role="group" aria-label={t("anomalies.filter")} className="inline-flex flex-wrap gap-1 rounded-lg bg-muted p-1">
          {STATES.map((s) => (
            <button
              key={s}
              type="button"
              aria-pressed={state === s}
              onClick={() => go({ state: s === "active" ? undefined : s })}
              className="rounded-md px-3 py-1 text-sm text-muted-foreground aria-pressed:bg-background aria-pressed:font-medium aria-pressed:text-foreground aria-pressed:shadow-xs"
            >
              {t(`anomalies.states.${s}`)}
            </button>
          ))}
        </div>
        <label htmlFor={`${uid}-area`} className="sr-only">
          {t("anomalies.area")}
        </label>
        <NativeSelect id={`${uid}-area`} value={area ?? ""} onChange={(e) => go({ area: e.target.value || undefined })}>
          <option value="">{t("anomalies.allAreas")}</option>
          {ANOMALY_AREAS.map((a) => (
            <option key={a} value={a}>
              {t(`anomalies.areas.${a}`)}
            </option>
          ))}
        </NativeSelect>
        <Button asChild variant="outline" size="sm" className="ml-auto">
          <Link to="/anomalies/settings">
            <Settings2 aria-hidden="true" />
            {t("anomalies.settings.open")}
          </Link>
        </Button>
      </div>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <>
          <Coverage coverage={q.data.coverage} />
          {q.data.anomalies.length === 0 ? (
            <EmptyState icon={<CheckCircle2 className="size-5 text-success-text" aria-hidden="true" />}>{t(state === "active" ? "anomalies.empty" : "anomalies.emptyAll")}</EmptyState>
          ) : (
            <AnomalyRows anomalies={q.data.anomalies} groups />
          )}
          {(page > 1 || q.data.has_more) && (
            <div className="flex justify-end gap-2">
              <Button type="button" variant="outline" size="sm" disabled={page <= 1} onClick={() => go({ page: page > 2 ? page - 1 : undefined })}>
                {t("common.previousPage")}
              </Button>
              <Button type="button" variant="outline" size="sm" disabled={!q.data.has_more} onClick={() => go({ page: page + 1 })}>
                {t("common.nextPage")}
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

function Back() {
  const { t } = useTranslation();
  return (
    <Link to="/anomalies" className="inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeft className="size-4" aria-hidden="true" />
      {t("anomalies.back")}
    </Link>
  );
}

const HOUR = 3_600_000;
/** What can name a program: each is a group of its own, and the groups are OR-ed. */
const PROGRAM_KEYS = ["service.name", "attributes.openlog.syslog.identifier", "attributes.process.command", "attributes.log.file.name"];

/** Where the subject has its own page, at the time of the change. */
function SubjectLink({ a }: { a: Anomaly }) {
  const { t } = useTranslation();
  const now = useNow(60_000);
  const at = parseApiTime(a.started_at);
  const range = { range: undefined, from: String(at - HOUR), to: String(Math.min(now, (a.ended_at ? parseApiTime(a.ended_at) : now) + HOUR / 4)) };
  const s = a.subject;
  const text = (
    <>
      {t(`anomalies.detail.openSubject.${s.type}`)}
      <ArrowRight className="size-3.5" aria-hidden="true" />
    </>
  );
  const env = s.environment || undefined;
  return (
    <Button asChild variant="outline" size="sm">
      {s.type === "host" ? (
        <Link to="/hosts/$hostId" params={{ hostId: s.id }} search={range as never}>
          {text}
        </Link>
      ) : s.type === "service" ? (
        <Link to="/apm/services/$service" params={{ service: s.namespace ? s.id.slice(s.namespace.length + 1) : s.id }} search={{ ...range, ns: s.namespace || undefined, env } as never}>
          {text}
        </Link>
      ) : s.type === "site" ? (
        <Link to="/rum/$app" params={{ app: s.id }} search={{ ...range, env } as never}>
          {text}
        </Link>
      ) : (
        // A program is named by its service, its journal identifier, its command or its log file.
        <Link
          to="/logs"
          search={{ ...range, f: { g: PROGRAM_KEYS.map((k) => [[k, "=", s.id]]) } } as never}
        >
          {text}
        </Link>
      )}
    </Button>
  );
}

function Expected({ a }: { a: AnomalyDetail }) {
  const { t } = useTranslation();
  const canWrite = usePermissions().can("alerts.write");
  const client = useQueryClient();
  const mark = useMutation({
    mutationFn: (scope: AnomalyExpectedScope) => markAnomalyExpected(a.id, scope),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: ["anomalies"] });
      void client.invalidateQueries({ queryKey: ["alerts"] });
    },
  });
  if (!canWrite) return <p className="text-sm text-muted-foreground">{t("anomalies.expected.readOnly")}</p>;
  const signal = anomalySignal(a.signal, t);
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-2">
        {!a.expected && (
          <Button type="button" disabled={mark.isPending} onClick={() => mark.mutate("once")}>
            <CheckCircle2 aria-hidden="true" />
            {t("anomalies.expected.once")}
          </Button>
        )}
        <Button type="button" variant="outline" className="h-auto min-h-9 whitespace-normal" disabled={mark.isPending} onClick={() => mark.mutate("signal")}>
          {t("anomalies.expected.signal", { signal, subject: a.subject.name })}
        </Button>
        <Button type="button" variant="outline" className="h-auto min-h-9 whitespace-normal" disabled={mark.isPending} onClick={() => mark.mutate("subject")}>
          {t("anomalies.expected.subject", { subject: a.subject.name })}
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">{t("anomalies.expected.onceHint")}</p>
      {(mark.isSuccess || a.expected) && (
        <p role="status" className="text-sm text-success-text">
          {t("anomalies.expected.done")}
        </p>
      )}
      <FormError error={mark.error} />
    </div>
  );
}

const WHY = ["season_weekly", "season_daily", "season_recent", "sudden", "stopped", "began_first", "after_deployment", "busy"] as const;

export function AnomalyPage() {
  const { anomalyId } = detailRoute.useParams();
  const q = useQuery(anomalyQuery(anomalyId));
  return (
    <div className="flex flex-col gap-3">
      <Back />
      {q.isPending ? <LoadingState /> : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} /> : <AnomalyView anomaly={q.data} />}
    </div>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt className="text-muted-foreground">{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}

export function AnomalyView({ anomaly: a }: { anomaly: AnomalyDetail }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const now = useNow(60_000);
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 rounded-xl border bg-card p-4">
        <div className="flex flex-wrap items-center gap-2">
          <StateBadges a={a} />
          <Badge variant="outline">{t(`anomalies.subjectTypes.${a.subject.type}`)}</Badge>
          {a.subject.environment && <Badge variant="outline">{a.subject.environment}</Badge>}
        </div>
        <h2 className="flex items-start gap-2 text-lg font-semibold break-words" data-testid="anomaly-title">
          {anomalyTitle(a, t)}
        </h2>
        <p>
          <span className="font-mono text-2xl">{anomalyValue(a.value, a.unit, t, locale)}</span>{" "}
          <span className="text-sm text-muted-foreground">
            {anomalyNormal(a, t, locale)}
            {a.ratio >= 1.5 && ` · ${t("anomalies.detail.timesMore", { ratio: formatNumber(a.ratio, locale) })}`}
            {a.direction === "down" && a.ratio > 0 && ` · ${t("anomalies.detail.share", { percent: formatPercent(a.ratio, locale) })}`}
          </span>
        </p>
        <AnomalyChart anomaly={a} />
        {a.deployment && (
          <p className="text-sm">
            {t("anomalies.detail.deployment", { service: a.deployment.service, version: a.deployment.version, previous: a.deployment.previous_version })} (<DateTimeText value={a.deployment.at} />)
          </p>
        )}
        <div className="flex flex-wrap gap-2">
          {a.incident_id && (
            <Button asChild variant="outline" size="sm">
              <Link to="/alerts/incidents/$incidentId" params={{ incidentId: a.incident_id }}>
                {t("anomalies.detail.openIncident")}
                <ArrowRight className="size-3.5" aria-hidden="true" />
              </Link>
            </Button>
          )}
          <SubjectLink a={a} />
        </div>
        <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2 xl:grid-cols-4">
          <Fact label={t("anomalies.detail.began_at")}>
            <DateTimeText value={a.started_at} />
          </Fact>
          <Fact label={t("anomalies.columns.lasted")}>{lasted(a, now)}</Fact>
          {a.ended_at ? (
            <Fact label={t("anomalies.detail.ended_at")}>
              <DateTimeText value={a.ended_at} />
            </Fact>
          ) : (
            <Fact label={t("anomalies.detail.lastSeen")}>
              <DateTimeText value={a.last_seen_at} relative />
            </Fact>
          )}
        </dl>
      </div>

      <Section title={t("anomalies.expected.title")}>
        <Expected a={a} />
      </Section>

      {a.related_anomalies.length > 0 && (
        <Section title={t("anomalies.detail.together")} description={t("anomalies.detail.togetherHint")}>
          <AnomalyRows anomalies={a.related_anomalies} />
        </Section>
      )}

      <Section title={t("anomalies.detail.why")}>
        <ul className="list-disc pl-5 text-sm" data-testid="anomaly-why">
          {WHY.filter((w) => a.why.includes(w)).map((w) => (
            <li key={w}>{t(`anomalies.why.${w}`)}</li>
          ))}
        </ul>
      </Section>
    </div>
  );
}

export function AnomalySettingsPage() {
  const q = useQuery(anomalySettingsQuery());
  return (
    <div className="flex flex-col gap-3">
      <Back />
      {q.isPending ? <LoadingState /> : q.isError ? <ErrorState error={q.error} onRetry={() => void q.refetch()} /> : <SettingsForm key={q.dataUpdatedAt} settings={q.data} />}
    </div>
  );
}

function SettingsForm({ settings }: { settings: AnomalySettings }) {
  const { t } = useTranslation();
  const uid = useId();
  const client = useQueryClient();
  const canManage = usePermissions().can("alerts.manage");
  const [draft, setDraft] = useState(settings);
  const set = (change: Partial<AnomalySettings>) => setDraft((d) => ({ ...d, ...change }));
  const save = useMutation({
    mutationFn: () =>
      updateAnomalySettings({
        enabled: draft.enabled,
        areas: draft.areas,
        sensitivity: draft.sensitivity,
        notify: draft.notify,
        muted: draft.muted.map((m) => ({ subject: m.subject, signal: m.signal })),
      }),
    onSuccess: (saved) => {
      client.setQueryData(anomalySettingsQuery().queryKey, saved);
      void client.invalidateQueries({ queryKey: ["anomalies", "list"] });
    },
  });
  const radios = <T extends string>(name: string, legend: string, values: readonly T[], value: T, label: (v: T) => string, onChange: (v: T) => void) => (
    <fieldset className="flex flex-col gap-1.5">
      <legend className="mb-1.5 text-sm font-medium">{legend}</legend>
      {values.map((v) => (
        <label key={v} className="flex min-h-9 items-center gap-2 text-sm pointer-coarse:min-h-11">
          <input type="radio" name={`${uid}-${name}`} checked={value === v} onChange={() => onChange(v)} className="accent-primary" />
          {label(v)}
        </label>
      ))}
    </fieldset>
  );
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Section title={t("anomalies.tab")} description={t("anomalies.subtitle")}>
        {!canManage && <p className="text-sm text-muted-foreground">{t("anomalies.settings.readOnly")}</p>}
        <fieldset disabled={!canManage || save.isPending} className="flex flex-col gap-5">
          <label className="flex min-h-9 items-center gap-2 text-sm font-medium">
            <input type="checkbox" checked={draft.enabled} onChange={(e) => set({ enabled: e.target.checked })} className="accent-primary" />
            {t("anomalies.settings.enabled")}
          </label>
          {draft.enabled && (
            <>
              <fieldset className="flex flex-col gap-1.5">
                <legend className="mb-1.5 text-sm font-medium">{t("anomalies.settings.areas")}</legend>
                <div className="flex flex-wrap gap-2">
                  {ANOMALY_AREAS.map((a) => (
                    <label key={a} className="flex min-h-10 items-center gap-2 rounded-md border px-3 py-1 text-sm has-checked:border-primary">
                      <input
                        type="checkbox"
                        checked={draft.areas.includes(a)}
                        onChange={(e) => set({ areas: e.target.checked ? [...draft.areas, a] : draft.areas.filter((x) => x !== a) })}
                        className="accent-primary"
                      />
                      {t(`anomalies.areas.${a}`)}
                    </label>
                  ))}
                </div>
              </fieldset>
              {radios("notify", t("anomalies.settings.notify"), ["all", "big", "none"] as const, draft.notify, (v) => t(`anomalies.settings.notifies.${v}`), (notify) => set({ notify }))}
              <p className="-mt-3 text-xs text-muted-foreground">{t("anomalies.settings.notifyHint")}</p>
              {radios("sensitivity", t("anomalies.settings.sensitivity"), ["low", "normal", "high"] as const, draft.sensitivity, (v) => t(`anomalies.settings.sensitivities.${v}`), (sensitivity) => set({ sensitivity }))}
            </>
          )}
          <div className="flex flex-col gap-1.5">
            <Label>{t("anomalies.settings.muted")}</Label>
            {draft.muted.length === 0 ? (
              <p className="text-sm text-muted-foreground">{t("anomalies.settings.mutedEmpty")}</p>
            ) : (
              <ul className="divide-y rounded-lg border">
                {draft.muted.map((m) => (
                  <li key={JSON.stringify([m.subject, m.signal])} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-sm" data-testid="anomaly-muted">
                    <span className="min-w-0 break-words">
                      <span className="font-medium">{m.subject.name}</span>
                      <span className="text-muted-foreground">
                        {m.subject.environment && ` (${m.subject.environment})`} · {t(`anomalies.subjectTypes.${m.subject.type}`)}: {m.signal ? anomalySignal(m.signal, t) : t("anomalies.settings.mutedAll")}
                      </span>
                    </span>
                    {canManage && (
                      <Button type="button" variant="outline" size="sm" onClick={() => set({ muted: draft.muted.filter((x) => x !== m) })}>
                        <Trash2 aria-hidden="true" />
                        {t("anomalies.settings.unmute")}
                      </Button>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </div>
          {canManage && (
            <div className="flex flex-wrap items-center gap-3">
              <Button type="submit">{t("anomalies.settings.save")}</Button>
              {save.isSuccess && (
                <span role="status" className="text-sm text-success-text">
                  {t("anomalies.settings.saved")}
                </span>
              )}
              <FormError error={save.error} />
            </div>
          )}
        </fieldset>
      </Section>
    </form>
  );
}
