// What the rules have learned, until when they learn, and what an administrator expects (docs/contracts/security.md §4.1, D-183). Users,
// addresses, commands and programs come from the hosts and are only ever rendered as text.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useId, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import {
  endSecurityExpected,
  importSecurityExpected,
  removeSecurityLearned,
  SECURITY_LISTS_KEY,
  securityExpectedQuery,
  securityLearnedQuery,
  securityLearningQuery,
  setSecurityRuleMode,
  type SecurityExpectable,
  type SecurityLearnedEntry,
  type SecurityLearning,
  type SecurityLearningRule,
} from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { DateTimeText, FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { dateInDays, SECURITY_PAGE_SIZES, SECURITY_SEVERITIES } from "@/lib/security";
import { expectedText, expectedUntil, learningState, OUTBOUND_RULE, PORT_RULE, SSH_RULE, stillLearning } from "@/lib/security-learning";
import { withProtocol } from "@/lib/security-sensor";
import { ExpectedForm } from "./ExpectedForm";
import { RuleLearningText, useEndLearning, useRuleTitle } from "./LearningStatus";
import { KnownPorts } from "./KnownPorts";
import { OutsideText, SecurityLoadError, SecuritySeverityBadge, SecurityWrite } from "./parts";
import { SystemLogHint } from "./SystemLogHint";

/** More hosts than this are a wall; the rest is counted. */
const HOSTS_SHOWN = 50;

function StrictControl({ rule: r }: { rule: SecurityLearningRule }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const title = useRuleTitle()(r);
  const save = useMutation({
    mutationFn: (v: { strict: boolean; severity: string }) => setSecurityRuleMode(r.rule_id, v.strict, v.severity),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }),
  });
  return (
    <div className="flex flex-col gap-1.5">
      <label className="flex w-fit items-center gap-2 text-sm">
        <input type="checkbox" role="switch" aria-label={t("security.learning.strictFor", { title })} checked={r.strict} disabled={save.isPending} onChange={(e) => save.mutate({ strict: e.target.checked, severity: e.target.checked ? r.severity : "" })} />
        {t("security.learning.strict")}
      </label>
      {r.strict && (
        <label htmlFor={`${id}-severity`} className="flex w-fit items-center gap-2 text-sm">
          {t("security.learning.strictSeverity")}
          <NativeSelect id={`${id}-severity`} className="h-8" value={r.severity} disabled={save.isPending} onChange={(e) => save.mutate({ strict: true, severity: e.target.value })}>
            {SECURITY_SEVERITIES.map((s) => (
              <option key={s} value={s}>
                {t(`security.severity.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </label>
      )}
      <FormError error={save.error} />
    </div>
  );
}

function Status({ learning: l }: { learning: SecurityLearning }) {
  const { t } = useTranslation();
  const title = useRuleTitle();
  const end = useEndLearning();
  const learning = stillLearning(l);
  const hosts = l.hosts.filter((h) => h.rules.some((r) => r.learning && learning.some((x) => x.rule_id === r.rule_id)));
  return (
    <Section title={t("security.learning.status")} description={t("security.learning.statusHint")}>
      <ul className="divide-y" data-testid="learning-rules">
        {l.rules.map((r) => (
          <li key={r.rule_id} className="flex flex-wrap items-start justify-between gap-3 py-3" data-testid="learning-rule">
            <div className="flex min-w-0 flex-col gap-1">
              <span className="flex flex-wrap items-center gap-2 font-medium">
                {title(r)} <SecuritySeverityBadge severity={r.severity} />
              </span>
              <RuleLearningText rule={r} />
              {r.rule_id === OUTBOUND_RULE && (
                <Link to="/security/outbound" className="w-fit text-sm text-primary underline underline-offset-2">
                  {t("security.learning.openOutbound")}
                </Link>
              )}
            </div>
            <SecurityWrite>
              <div className="flex flex-col items-start gap-2">
                {r.expected_kind !== "" && <StrictControl rule={r} />}
                {learningState(r) === "learning" && (
                  <ConfirmAction label={t("security.learning.endRule")} confirmLabel={t("security.learning.confirmEnd")} pending={end.isPending} onConfirm={() => end.mutate({ rule_id: r.rule_id })} />
                )}
              </div>
            </SecurityWrite>
          </li>
        ))}
      </ul>
      <FormError error={end.error} />
      {learning.length > 1 && (
        <div>
          <SecurityWrite>
            <ConfirmAction label={t("security.learning.endAll")} confirmLabel={t("security.learning.confirmEnd")} pending={end.isPending} onConfirm={() => end.mutate({})} />
          </SecurityWrite>
        </div>
      )}
      {hosts.length > 0 && (
        <details>
          <summary className="cursor-pointer text-sm font-medium">{t("security.learning.hosts", { count: hosts.length })}</summary>
          <ul className="mt-2 divide-y" data-testid="learning-hosts">
            {hosts.slice(0, HOSTS_SHOWN).map((h) => (
              <li key={h.host_id} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2 text-sm">
                <Link to="/hosts/$hostId" params={{ hostId: h.host_id }} className="font-medium [overflow-wrap:anywhere] hover:underline">
                  {h.host_name || h.host_id}
                </Link>
                <span className="text-muted-foreground">
                  {t("security.learning.until")} <DateTimeText value={h.rules.filter((r) => r.learning).reduce((a, r) => (Date.parse(r.until) > Date.parse(a) ? r.until : a), h.rules.find((r) => r.learning)!.until)} />
                </span>
                <span className="ml-auto">
                  <SecurityWrite>
                    <ConfirmAction label={t("security.learning.endHost")} confirmLabel={t("security.learning.confirmEnd")} pending={end.isPending} onConfirm={() => end.mutate({ host_id: h.host_id })} />
                  </SecurityWrite>
                </span>
              </li>
            ))}
          </ul>
          {hosts.length > HOSTS_SHOWN && <p className="text-xs text-muted-foreground">{t("security.learning.moreHosts", { count: hosts.length - HOSTS_SHOWN })}</p>}
        </details>
      )}
      {l.hosts_without_log.length > 0 && (
        <div className="text-sm" data-testid="without-log">
          <p>{t("security.learning.withoutLog", { count: l.hosts_without_log.length })}</p>
          <p className="text-muted-foreground [overflow-wrap:anywhere]">
            {l.hosts_without_log.slice(0, HOSTS_SHOWN).map((h) => h.host_name || h.host_id).join(", ")}
            {l.hosts_without_log.length > HOSTS_SHOWN && ` … (${l.hosts_without_log.length})`}
          </p>
          <details className="mt-1">
            <summary className="cursor-pointer text-primary">{t("security.systemLog.title")}</summary>
            <SystemLogHint />
          </details>
        </div>
      )}
      <details>
        <summary className="cursor-pointer text-sm font-medium">{t("security.learning.immediate", { count: l.immediate.length })}</summary>
        <ul className="mt-2 flex flex-col gap-1 text-sm" data-testid="immediate-rules">
          {l.immediate.map((r) => (
            <li key={r.rule_id} className="flex flex-wrap items-center gap-2">
              <SecuritySeverityBadge severity={r.severity} /> {title(r)}
            </li>
          ))}
        </ul>
      </details>
    </Section>
  );
}

function usePage(urlKey: string) {
  const saved = useListState<"server">("server", "desc", 50, urlKey);
  return { ...saved, state: { ...saved.state, limit: Math.min(saved.state.limit, SECURITY_PAGE_SIZES.at(-1)!) } };
}

/** What a learned entry would be as an expected one. */
const expectable = (e: SecurityLearnedEntry, kind: string): SecurityExpectable =>
  kind === "sudo" ? { kind: "sudo", host_id: e.host_id, host_name: e.host_name, user: e.user, target_user: e.target_user } : { kind: "ssh_login", host_id: e.host_id, host_name: e.host_name, user: e.user, network: e.source || e.value };

function LearnedText({ entry: e }: { entry: SecurityLearnedEntry }) {
  const { t } = useTranslation();
  if (e.rule_id === OUTBOUND_RULE) return <>{`${e.program} → ${e.destination}:${withProtocol(e.port, e.protocol)}`}</>;
  if (e.user && e.source) return <>{`${e.user} @ ${e.source}`}</>;
  if (e.source) {
    return (
      <>
        {e.source} <span className="font-sans text-muted-foreground">({t("security.learning.unknownUser")})</span>
      </>
    );
  }
  return <>{e.target_user ? `${e.user} → ${e.target_user}` : e.value}</>;
}

function LearnedList({ learning, hostId, onHost }: { learning: SecurityLearning; hostId: string; onHost: (id: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const title = useRuleTitle();
  const queryClient = useQueryClient();
  const rules = learning.rules.filter((r) => r.rule_id !== PORT_RULE); // they have a list of their own (KnownPorts)
  const [ruleId, setRuleId] = useState(rules.some((r) => r.rule_id === SSH_RULE) ? SSH_RULE : (rules[0]?.rule_id ?? ""));
  const [draft, setDraft] = useState("");
  const [text, setText] = useState("");
  const [marking, setMarking] = useState<string | null>(null);
  const pages = usePage("SecurityLearned");
  const { toFirstPage } = pages;
  const q = useQuery({ ...securityLearnedQuery(ruleId, { host_id: hostId || undefined, q: text || undefined }, { limit: pages.state.limit, offset: pages.state.offset }), enabled: ruleId !== "" });
  const remove = useMutation({ mutationFn: (x: string) => removeSecurityLearned([x]), onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  const kind = learning.rules.find((r) => r.rule_id === ruleId)?.expected_kind ?? "";
  const emptyPage = q.isSuccess && !q.isPlaceholderData && q.data.entries.length === 0 && pages.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);
  const search = (e?: FormEvent) => {
    e?.preventDefault();
    if (draft.trim() === text) return;
    setText(draft.trim());
    toFirstPage();
  };
  return (
    <Section title={t("security.learning.learned")} description={t("security.learning.learnedHint")}>
      <div className="flex flex-wrap items-end gap-3">
        <Field id={`${id}-rule`} label={t("security.detail.rule")}>
          <NativeSelect
            id={`${id}-rule`}
            value={ruleId}
            onChange={(e) => {
              setRuleId(e.target.value);
              setMarking(null);
              toFirstPage();
            }}
          >
            {rules.map((r) => (
              <option key={r.rule_id} value={r.rule_id}>
                {title(r)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-host`} label={t("security.learning.columns.host")}>
          <NativeSelect
            id={`${id}-host`}
            value={hostId}
            onChange={(e) => {
              onHost(e.target.value);
              toFirstPage();
            }}
          >
            <option value="">{t("security.learning.allHosts")}</option>
            {hostId && !learning.hosts.some((h) => h.host_id === hostId) && <option value={hostId}>{hostId}</option>}
            {learning.hosts.map((h) => (
              <option key={h.host_id} value={h.host_id}>
                {h.host_name || h.host_id}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <form role="search" onSubmit={search} className="w-full sm:w-64">
          <Field id={`${id}-q`} label={t("security.learning.search")}>
            <Input id={`${id}-q`} type="search" maxLength={200} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => search()} />
          </Field>
        </form>
      </div>
      <FormError error={remove.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.entries.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.learning.noLearned")}</p>
      ) : (
        <div>
          <Table mobile="stack" data-testid="learned">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.learning.columns.what")}</TableHead>
                <TableHead>{t("security.learning.columns.host")}</TableHead>
                <TableHead>{t("security.columns.firstSeen")}</TableHead>
                <TableHead>{t("security.columns.lastSeen")}</TableHead>
                <TableHead className="text-right">{t("security.detail.occurrences")}</TableHead>
                <TableHead>
                  <span className="sr-only">{t("security.actions.label")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {q.data.entries.map((e) => (
                <TableRow key={e.id} data-testid="learned-row" className="align-top">
                  <TableCell className="max-w-120 whitespace-normal">
                    <p className="font-mono text-xs [overflow-wrap:anywhere]">
                      <LearnedText entry={e} />
                    </p>
                    <span className="flex flex-wrap gap-1.5">
                      {e.reported && <Badge variant="outline">{t("security.learning.wasReported")}</Badge>}
                      {e.expected && <Badge variant="success">{t("security.learning.isExpected")}</Badge>}
                    </span>
                    {marking === e.id && (
                      <div className="mt-2">
                        <ExpectedForm start={expectable(e, kind)} onDone={() => setMarking(null)} onCancel={() => setMarking(null)} />
                      </div>
                    )}
                  </TableCell>
                  <TableCell label={t("security.learning.columns.host")} className="[overflow-wrap:anywhere]">
                    {e.host_name || e.host_id}
                  </TableCell>
                  <TableCell label={t("security.columns.firstSeen")} className="whitespace-nowrap">
                    <DateTimeText value={e.first_seen_at} relative />
                  </TableCell>
                  <TableCell label={t("security.columns.lastSeen")} className="whitespace-nowrap">
                    <DateTimeText value={e.last_seen_at} relative />
                  </TableCell>
                  <TableCell label={t("security.detail.occurrences")} className="text-right tabular-nums max-md:text-left">
                    {e.occurrences > 0 ? formatNumber(e.occurrences, locale) : "–"}
                  </TableCell>
                  <TableCell>
                    <SecurityWrite>
                      <span className="flex flex-wrap justify-end gap-2 max-md:justify-start">
                        {kind !== "" && !e.expected && marking !== e.id && (
                          <Button type="button" size="sm" variant="outline" onClick={() => setMarking(e.id)}>
                            {t("security.learning.markExpected")}
                          </Button>
                        )}
                        <ConfirmAction label={t("security.learning.remove")} confirmLabel={t("security.learning.confirmRemove")} destructive pending={remove.isPending && remove.variables === e.id} onConfirm={() => remove.mutate(e.id)} />
                      </span>
                    </SecurityWrite>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPager list={pages} count={q.data.entries.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </div>
      )}
    </Section>
  );
}

const TEXTAREA = "rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs";

/** Lines of user, network and host. They are read by the server, which says what it understood before anything is stored. */
function ImportForm({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [text, setText] = useState("");
  const [reason, setReason] = useState("");
  const [date, setDate] = useState("");
  const [now] = useState(() => Date.now());
  const run = useMutation({
    mutationFn: (dry: boolean) => importSecurityExpected({ text, reason: reason.trim(), dry_run: dry, ...(expectedUntil(date, now) ? { expires_at: expectedUntil(date, now)! } : {}) }),
    onSuccess: (r) => {
      if (!r.saved) return;
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone();
    },
  });
  const change = (fn: () => void) => {
    run.reset();
    fn();
  };
  const understood = run.data && !run.data.saved && run.data.errors.length === 0 && run.data.entries.length > 0;
  return (
    <form
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="expected-import"
      onSubmit={(e) => {
        e.preventDefault();
        run.mutate(!understood);
      }}
    >
      <Field id={`${id}-text`} label={t("security.learning.import.lines")} hint={t("security.learning.import.linesHint")}>
        <textarea id={`${id}-text`} rows={8} spellCheck={false} autoCapitalize="off" className={TEXTAREA} placeholder={"ada, 192.0.2.0/24, web-1\ndeploy, 198.51.100.7, *"} value={text} onChange={(e) => change(() => setText(e.target.value))} />
      </Field>
      <Field id={`${id}-file`} label={t("security.learning.import.file")}>
        <input
          id={`${id}-file`}
          type="file"
          accept=".csv,.txt,text/plain,text/csv"
          className="text-sm"
          onChange={(e) => {
            const file = e.target.files?.[0];
            if (file) void file.text().then((v) => change(() => setText(v)));
          }}
        />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-reason`} label={t("security.accept.reason")}>
          <Input id={`${id}-reason`} required maxLength={1000} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
        <Field id={`${id}-date`} label={t("security.learning.form.until")} hint={t("security.learning.form.untilHint")}>
          <Input id={`${id}-date`} type="date" min={dateInDays(0, now)} value={date} onChange={(e) => setDate(e.target.value)} />
        </Field>
      </div>
      <FormError error={run.error} />
      {run.data && run.data.errors.length > 0 && (
        <div role="alert" className="text-sm" data-testid="import-errors">
          <p>{t("security.learning.import.errors", { count: run.data.errors.length })}</p>
          <ul className="list-disc pl-4">
            {run.data.errors.map((x) => (
              <li key={x.line} className="[overflow-wrap:anywhere]">
                {t("security.learning.import.line", { line: x.line })}: {x.message}
              </li>
            ))}
          </ul>
        </div>
      )}
      {run.data && run.data.errors.length === 0 && run.data.entries.length === 0 && <p role="status" className="text-sm">{t("security.learning.import.empty")}</p>}
      {understood && (
        <div role="status" className="text-sm" data-testid="import-preview">
          <p>{t("security.learning.import.preview", { count: run.data.entries.length })}</p>
          <ul className="max-h-48 overflow-auto font-mono text-xs">
            {run.data.entries.map((x, i) => (
              <li key={i}>
                {expectedText(x)} · {x.host_id || "*"}
              </li>
            ))}
          </ul>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={run.isPending || !text.trim() || !reason.trim()}>
          {understood ? t("security.learning.import.save") : t("security.learning.import.check")}
        </Button>
        <Button type="button" variant="ghost" onClick={onDone}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}

function ExpectedList() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [state, setState] = useState<"active" | "ended">("active");
  const [form, setForm] = useState<"ssh_login" | "sudo" | "import" | null>(null);
  const [closed, setClosed] = useState(0);
  const pages = usePage("SecurityExpected");
  const { toFirstPage } = pages;
  const q = useQuery(securityExpectedQuery(state, { limit: pages.state.limit, offset: pages.state.offset }));
  const end = useMutation({ mutationFn: (id: string) => endSecurityExpected(id), onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  const emptyPage = q.isSuccess && !q.isPlaceholderData && q.data.entries.length === 0 && pages.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);
  return (
    <Section title={t("security.learning.expected")} description={t("security.learning.expectedHint")}>
      <SecurityWrite block>
        {form === null ? (
          <div className="flex flex-wrap gap-2">
            {(["ssh_login", "sudo", "import"] as const).map((k) => (
              <Button key={k} type="button" size="sm" variant={k === "import" ? "outline" : "default"} onClick={() => setForm(k)}>
                {t(`security.learning.add.${k}`)}
              </Button>
            ))}
          </div>
        ) : form === "import" ? (
          <ImportForm onDone={() => setForm(null)} />
        ) : (
          <ExpectedForm
            key={form}
            start={{ kind: form }}
            onDone={(n) => {
              setClosed(n);
              setForm(null);
            }}
            onCancel={() => setForm(null)}
          />
        )}
      </SecurityWrite>
      {closed > 0 && (
        <p role="status" className="text-sm">
          {t("security.learning.closed", { count: closed })}
        </p>
      )}
      <div role="group" aria-label={t("security.exceptions.stateFilter")} className="flex flex-wrap gap-2">
        {(["active", "ended"] as const).map((s) => (
          <Button
            key={s}
            type="button"
            size="sm"
            variant={state === s ? "secondary" : "ghost"}
            aria-pressed={state === s}
            onClick={() => {
              setState(s);
              toFirstPage();
            }}
          >
            {t(`security.learning.list.${s}`)}
          </Button>
        ))}
      </div>
      <FormError error={end.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.entries.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.learning.noExpected")}</p>
      ) : (
        <div>
          <Table mobile="stack" data-testid="expected">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.learning.columns.what")}</TableHead>
                <TableHead>{t("security.learning.columns.host")}</TableHead>
                <TableHead>{t("security.accept.reason")}</TableHead>
                <TableHead>{t("security.learning.columns.until")}</TableHead>
                <TableHead>{t("security.learning.columns.lastUsed")}</TableHead>
                <TableHead>
                  <span className="sr-only">{t("security.actions.label")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {q.data.entries.map((x) => (
                <TableRow key={x.id} data-testid="expected-row" className="align-top">
                  <TableCell className="max-w-96 whitespace-normal">
                    <p className="text-xs text-muted-foreground">{t(`security.learning.kinds.${x.kind}`)}</p>
                    <p className="font-mono text-xs [overflow-wrap:anywhere]">{expectedText(x)}</p>
                  </TableCell>
                  <TableCell label={t("security.learning.columns.host")} className="[overflow-wrap:anywhere]">
                    {x.host_id ? x.host_name || x.host_id : t("security.learning.allHosts")}
                  </TableCell>
                  <TableCell label={t("security.accept.reason")} className="max-w-80 whitespace-normal">
                    <OutsideText className="max-md:inline">{x.reason}</OutsideText>
                    <p className="text-xs text-muted-foreground">
                      {x.created_by_email || t("security.exceptions.deletedOwner")} · <DateTimeText value={x.created_at} relative />
                    </p>
                  </TableCell>
                  <TableCell label={t("security.learning.columns.until")}>
                    {x.ended_at ? <DateTimeText value={x.ended_at} relative /> : x.expires_at ? <DateTimeText value={x.expires_at} relative /> : t("security.learning.noEnd")}
                  </TableCell>
                  <TableCell label={t("security.learning.columns.lastUsed")}>{x.last_used_at ? <DateTimeText value={x.last_used_at} relative /> : t("security.learning.neverUsed")}</TableCell>
                  <TableCell>
                    {state === "active" && (
                      <SecurityWrite>
                        <ConfirmAction label={t("security.learning.remove")} confirmLabel={t("security.learning.confirmRemove")} destructive pending={end.isPending && end.variables === x.id} onConfirm={() => end.mutate(x.id)} />
                      </SecurityWrite>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPager list={pages} count={q.data.entries.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </div>
      )}
    </Section>
  );
}

export function LearningPage({ hostId, onHost }: { hostId: string; onHost: (id: string) => void }) {
  const { t } = useTranslation();
  const q = useQuery(securityLearningQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.learning.intro")}</p>
      <Status learning={q.data} />
      <LearnedList learning={q.data} hostId={hostId} onHost={onHost} />
      <ExpectedList />
      <KnownPorts hostId={hostId} />
    </div>
  );
}
