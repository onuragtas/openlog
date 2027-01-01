// Do the programs that run come from the organization's CI? (docs/contracts/program-origin.md, D-176). Paths, services and images are chosen on the hosts,
// where an attacker may be: they are only ever rendered as text.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { acceptOrigin, buildsQuery, originProgramsQuery, originQuery, updateOrigin, type Origin, type OriginInput, type OriginProgram, type OriginState } from "@/api/security-origin";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { CopyCommand } from "@/components/onboarding/CopyCommand";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { BUILD_KINDS, buildLabel, buildStep, CI_SYSTEMS, lines, verdictVariant, VERDICTS, wrongCount, type BuildKind, type CiSystem } from "@/lib/program-origin";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { SecurityLoadError, SecurityWrite } from "./parts";

const KEY = ["security", "origin"] as const;

export function VerdictBadge({ verdict }: { verdict: string }) {
  const { t } = useTranslation();
  return <Badge variant={verdictVariant(verdict)}>{verdict ? translateOptional(`security.origin.verdicts.${verdict}`, verdict) : t("security.origin.notCompared")}</Badge>;
}

/** Where it is from, or why that is not known. */
function Origin_({ program: p }: { program: OriginProgram }) {
  const { t } = useTranslation();
  if (p.build?.accepted) return <span className="[overflow-wrap:anywhere]">{t("security.origin.acceptedBy", { who: p.build.sent_by, reason: p.build.note })}</span>;
  if (p.build) return <span className="[overflow-wrap:anywhere]">{buildLabel(p.build)}</span>;
  if (p.skipped) return <span className="text-muted-foreground">{translateOptional(`security.origin.skipped.${p.skipped}`, p.skipped)}</span>;
  if (p.verdict === "changed" && p.previous_build) return <span className="[overflow-wrap:anywhere]">{t("security.origin.before", { build: buildLabel(p.previous_build) })}</span>;
  return <span className="text-muted-foreground">–</span>;
}

/** What runs, with the build it is from. Without hostId the host is a column. */
export function ProgramTable({ programs, host }: { programs: readonly OriginProgram[]; host?: boolean }) {
  const { t } = useTranslation();
  return (
    <Table mobile="stack" data-testid="origin-programs">
      <TableHeader>
        <TableRow>
          <TableHead>{t("security.origin.program")}</TableHead>
          <TableHead>{t("security.origin.verdict")}</TableHead>
          {host && <TableHead>{t("security.outbound.columns.host")}</TableHead>}
          <TableHead>{t("security.origin.usedBy")}</TableHead>
          <TableHead>{t("security.origin.from")}</TableHead>
          <TableHead>{t("security.origin.since")}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {programs.map((p) => (
          <TableRow key={`${p.host_id}\n${p.kind}\n${p.name}\n${p.hash}`} data-testid="origin-row" className="align-top">
            <TableCell className="max-w-120 whitespace-normal">
              <span className="font-mono text-xs break-all">{p.reference || p.name}</span>
              {p.hash && (
                <span className="block font-mono text-xs text-muted-foreground" title={p.hash}>
                  {p.hash.slice(0, 12)}
                </span>
              )}
            </TableCell>
            <TableCell className="max-md:w-auto">
              <VerdictBadge verdict={p.verdict} />
            </TableCell>
            {host && (
              <TableCell label={t("security.outbound.columns.host")} className="max-w-60 [overflow-wrap:anywhere] whitespace-normal">
                <Link to="/hosts/$hostId" params={{ hostId: p.host_id }} className="text-primary hover:underline">
                  {p.host_name || p.host_id}
                </Link>
              </TableCell>
            )}
            <TableCell label={t("security.origin.usedBy")} className="max-w-60 [overflow-wrap:anywhere] whitespace-normal">
              {p.used_by.join(", ") || "–"}
            </TableCell>
            <TableCell label={t("security.origin.from")} className="max-w-80 whitespace-normal">
              <Origin_ program={p} />
            </TableCell>
            <TableCell label={t("security.origin.since")}>
              <DateTimeText value={p.since} relative />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

function Overview({ origin: o }: { origin: Origin }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const notes = [
    o.builds_silent && t("security.origin.buildsSilent"),
    o.silent_hosts > 0 && t("security.origin.silentHosts", { count: o.silent_hosts }),
    o.state !== "off" && o.builds === 0 && t("security.origin.noBuilds"),
  ].filter(Boolean);
  return (
    <div className="flex flex-col gap-2 rounded-xl border bg-card p-4 text-sm" data-testid="origin-overview">
      <p className="flex flex-wrap items-center gap-2">
        <Badge variant={o.state === "on" ? "success" : o.state === "preview" ? "warning" : "muted"}>{t(`security.origin.states.${o.state}`)}</Badge>
        {o.state === "preview" && wrongCount(o) > 0 && <span data-testid="origin-would">{t("security.origin.wouldReport", { count: wrongCount(o) })}</span>}
      </p>
      <dl className="flex flex-wrap gap-x-6 gap-y-1">
        {(
          [
            [t("security.origin.hosts"), formatNumber(o.hosts, locale)],
            [t("security.origin.buildCount"), formatNumber(o.builds, locale)],
            [t("security.origin.lastBuild"), o.last_build_at ? <DateTimeText key="at" value={o.last_build_at} relative /> : "–"],
          ] as const
        ).map(([label, value]) => (
          <div key={label} className="flex gap-1.5">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
      {notes.map((n) => (
        <p key={String(n)} role="note" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2">
          {n}
        </p>
      ))}
    </div>
  );
}

function Accept({ count }: { count: number }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [reason, setReason] = useState("");
  const accept = useMutation({
    mutationFn: () => acceptOrigin(reason.trim()),
    onSuccess: () => setReason(""),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: KEY }),
  });
  return (
    <SecurityWrite block>
      <div className="flex flex-col gap-2 rounded-lg border p-3" data-testid="origin-accept">
        <Field id={`${id}-reason`} label={t("security.origin.accept.reason")} hint={t("security.origin.accept.hint")}>
          <Input id={`${id}-reason`} maxLength={500} placeholder={t("security.origin.accept.placeholder")} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
        <div>
          <ConfirmAction label={t("security.origin.accept.action", { count })} confirmLabel={t("security.origin.accept.confirm")} disabled={!reason.trim()} pending={accept.isPending} onConfirm={() => accept.mutate()} />
        </div>
        {accept.data && (
          <p role="status" className="text-sm text-muted-foreground">
            {t("security.origin.accept.done", { count: accept.data.accepted })}
          </p>
        )}
        <FormError error={accept.error} />
      </div>
    </SecurityWrite>
  );
}

function Programs({ origin }: { origin: Origin }) {
  const { t } = useTranslation();
  const id = useId();
  const list = useListState<"verdict">("verdict", "asc", 50, "SecurityOrigin");
  const [verdict, setVerdict] = useState("");
  const [draft, setDraft] = useState("");
  const [text, setText] = useState("");
  const q = useQuery(originProgramsQuery({ verdict: verdict || undefined, q: text || undefined, limit: list.state.limit, offset: list.state.offset }));
  const search = (e?: FormEvent) => {
    e?.preventDefault();
    if (draft.trim() === text) return;
    setText(draft.trim());
    list.toFirstPage();
  };
  const waiting = origin.verdicts.waiting ?? 0;
  return (
    <Section title={t("security.origin.programs")} description={t("security.origin.programsHint")}>
      {origin.state === "preview" && wrongCount(origin) + waiting > 0 && <Accept count={wrongCount(origin) + waiting} />}
      <div className="flex flex-wrap items-end gap-3">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-verdict`}>{t("security.origin.verdict")}</Label>
          <NativeSelect
            id={`${id}-verdict`}
            value={verdict}
            onChange={(e) => {
              setVerdict(e.target.value);
              list.toFirstPage();
            }}
          >
            <option value="">{t("common.all")}</option>
            {VERDICTS.map((v) => (
              <option key={v} value={v}>
                {t(`security.origin.verdicts.${v}`)} ({origin.verdicts[v] ?? 0})
              </option>
            ))}
          </NativeSelect>
        </div>
        <form role="search" onSubmit={search} className="flex w-full flex-col gap-1.5 sm:w-80">
          <Label htmlFor={`${id}-q`}>{t("security.host.search")}</Label>
          <Input id={`${id}-q`} type="search" maxLength={200} placeholder={t("security.origin.searchPlaceholder")} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => search()} />
        </form>
      </div>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.programs.length === 0 ? (
        <EmptyState>{t(origin.hosts === 0 ? "security.origin.noHosts" : "security.origin.noPrograms")}</EmptyState>
      ) : (
        <div>
          <ProgramTable programs={q.data.programs} host />
          <ListPager list={list} count={q.data.programs.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </div>
      )}
      <p className="text-xs text-muted-foreground">{t("security.origin.scope")}</p>
    </Section>
  );
}

function SettingsForm({ origin }: { origin: Origin }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [form, setForm] = useState({ state: origin.state, paths: origin.paths.join("\n"), images: origin.image_prefixes.join("\n") });
  const [confirming, setConfirming] = useState(false);
  const save = useMutation({
    mutationFn: (input: OriginInput) => updateOrigin(input),
    onSuccess: (next) => {
      queryClient.setQueryData(originQuery().queryKey, next);
      void queryClient.invalidateQueries({ queryKey: [...KEY, "programs"] });
    },
  });
  const set = (patch: Partial<typeof form>) => {
    setForm((f) => ({ ...f, ...patch }));
    setConfirming(false);
    save.reset();
  };
  // Switching findings on opens all of these at once, so their number is said first.
  const opens = form.state === "on" && origin.state !== "on" ? wrongCount(origin) : 0;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (opens > 0 && !confirming) return setConfirming(true);
    setConfirming(false);
    save.mutate({ state: form.state, paths: lines(form.paths), image_prefixes: lines(form.images) });
  };
  const area = "min-h-20 w-full rounded-md border bg-transparent px-3 py-2 font-mono text-sm";
  return (
    <form className="flex flex-col gap-4" data-testid="origin-settings" onSubmit={submit}>
      <div className="grid gap-4 lg:grid-cols-2">
        <Field id={`${id}-paths`} label={t("security.origin.form.paths")} hint={t("security.origin.form.pathsHint")}>
          <textarea id={`${id}-paths`} rows={3} spellCheck={false} className={area} placeholder="/opt/*/*" value={form.paths} onChange={(e) => set({ paths: e.target.value })} />
        </Field>
        <Field id={`${id}-images`} label={t("security.origin.form.images")} hint={t("security.origin.form.imagesHint")}>
          <textarea id={`${id}-images`} rows={3} spellCheck={false} className={area} placeholder="registry.example.com/shop/" value={form.images} onChange={(e) => set({ images: e.target.value })} />
        </Field>
      </div>
      <fieldset className="flex flex-col gap-2 text-sm">
        <legend className="mb-1 font-medium">{t("security.origin.form.state")}</legend>
        {(["off", "preview", "on"] as const satisfies readonly OriginState[]).map((s) => (
          <label key={s} className="flex items-start gap-2">
            <input type="radio" name={`${id}-state`} className="mt-1" checked={form.state === s} onChange={() => set({ state: s })} />
            <span>
              {t(`security.origin.states.${s}`)} <span className="text-muted-foreground">{t(`security.origin.stateHints.${s}`)}</span>
            </span>
          </label>
        ))}
      </fieldset>
      {confirming && (
        <p role="alert" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2 text-sm">
          {t("security.origin.form.opens", { count: opens })}
        </p>
      )}
      <FormError error={save.error} />
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t(confirming ? "security.origin.form.confirm" : "security.settings.save")}
        </Button>
        {save.isSuccess && (
          <span role="status" className="text-sm text-muted-foreground">
            {t("security.origin.form.saved")}
          </span>
        )}
      </div>
    </form>
  );
}

function BuildStep() {
  const { t } = useTranslation();
  const id = useId();
  const [ci, setCi] = useState<CiSystem>("github");
  const [kind, setKind] = useState<BuildKind>("files");
  return (
    <Section title={t("security.origin.step.title")} description={t("security.origin.step.hint")}>
      <p className="text-sm">
        {t("security.origin.step.key")}{" "}
        <Link to="/settings/api-keys" className="text-primary hover:underline">
          {t("security.origin.step.createKey")}
        </Link>
      </p>
      <div className="flex flex-wrap gap-3">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-ci`}>{t("security.origin.step.ci")}</Label>
          <NativeSelect id={`${id}-ci`} value={ci} onChange={(e) => setCi(e.target.value as CiSystem)}>
            {CI_SYSTEMS.map((c) => (
              <option key={c} value={c}>
                {t(`security.origin.step.systems.${c}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-kind`}>{t("security.origin.step.what")}</Label>
          <NativeSelect id={`${id}-kind`} value={kind} onChange={(e) => setKind(e.target.value as BuildKind)}>
            {BUILD_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`security.origin.step.kinds.${k}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
      </div>
      <CopyCommand code={buildStep(ci, kind, window.location.origin)} label={t("security.origin.step.title")} lang={ci === "jenkins" ? "groovy" : "yaml"} testId="build-step" />
      <p className="text-sm text-muted-foreground">{t(kind === "files" ? "security.origin.step.filesNote" : "security.origin.step.imageNote")}</p>
    </Section>
  );
}

function Builds() {
  const { t } = useTranslation();
  const q = useQuery(buildsQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <Section title={t("security.origin.builds")} description={t("security.origin.buildsHint")}>
      {q.data.builds.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.origin.noBuilds")}</p>
      ) : (
        <ul className="flex flex-col gap-2 text-sm" data-testid="origin-builds">
          {q.data.builds.map((b) => (
            <li key={b.id} className="flex flex-wrap gap-x-3 gap-y-0.5">
              <span className="font-medium [overflow-wrap:anywhere]">{b.accepted ? t("security.origin.acceptedBy", { who: b.sent_by, reason: b.note }) : buildLabel(b)}</span>
              <span className="text-muted-foreground">
                {t("security.origin.artifacts", { count: b.artifacts ?? 0 })} · <DateTimeText value={b.received_at} relative />
              </span>
            </li>
          ))}
        </ul>
      )}
    </Section>
  );
}

export function OriginPage() {
  const { t } = useTranslation();
  const q = useQuery(originQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.origin.intro")}</p>
      <Overview origin={q.data} />
      <Programs origin={q.data} />
      <SecurityWrite block>
        <Section title={t("security.origin.form.title")}>
          <SettingsForm origin={q.data} />
        </Section>
      </SecurityWrite>
      <BuildStep />
      <Builds />
    </div>
  );
}
