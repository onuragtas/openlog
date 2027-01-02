// Writing a rule in three steps on one page: what should be noticed, what the finding says, and trying it with what is stored (docs/contracts/security.md
// §4.2 and §4.3, D-197). The YAML is what is saved; it can be opened, and is made by the server from the form.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, RefreshCw } from "lucide-react";
import { useEffect, useId, useMemo, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import {
  convertSecurityRule,
  createSecurityRule,
  SECURITY_LISTS_KEY,
  securityRulePreviewQuery,
  updateSecurityRule,
  type SecurityRule,
  type SecurityRuleConversion,
  type SecurityRuleForm,
  type SecurityRulePreviewInput,
  type SecurityRulePreviewLine,
} from "@/api/security";
import { FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { NativeSelect } from "@/components/ui/native-select";
import { addMark, completeSamples, extractedNames, pastedLines, removeName, ruleId } from "@/lib/security-rule";
import { translateOptional } from "@/i18n/dynamic";
import { LineMarker } from "./Line";
import { problemText } from "./labels";
import { StartFrom } from "./StartFrom";
import { StepFinding } from "./StepFinding";
import { StepNotice } from "./StepNotice";
import { TryIt, useVerdict, type PreviewHours } from "./TryIt";

const MAX_RULE_LENGTH = 65_536;
/** Stands in for an id that is not there yet, so that the rest can be tried before the rule has a name. */
const DRAFT_ID = "custom.draft";

function Step({ n, title, children, className }: { n: number; title: string; children: ReactNode; className?: string }) {
  const id = useId();
  return (
    <section aria-labelledby={id} className={`min-w-0 rounded-xl border bg-card p-4 ${className ?? ""}`} data-testid={`rule-step-${n}`}>
      <h3 id={id} className="mb-3 flex items-center gap-2 font-medium">
        <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-xs text-primary-foreground" aria-hidden="true">
          {n}
        </span>
        {title}
      </h3>
      {children}
    </section>
  );
}

/** The line that values are taken from: what was pasted, what matched, or the samples; one after the other. */
function ValueMarker({ form, lines, onChange }: { form: SecurityRuleForm; lines: SecurityRulePreviewLine[]; onChange: (form: SecurityRuleForm) => void }) {
  const { t } = useTranslation();
  const [at, setAt] = useState(0);
  const names = extractedNames(form);
  const line = lines[at % Math.max(1, lines.length)];
  if (!line) return <p className="rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground">{t("security.ruleForm.extract.noLine")}</p>;
  return (
    <div className="flex flex-col gap-2">
      <LineMarker
        key={line.text}
        label={t("security.ruleForm.extract.line")}
        line={line}
        names={names}
        onAdd={(m) => onChange({ ...form, extract: addMark(form.extract, line, m) })}
        onRemove={(n) => onChange({ ...form, extract: removeName(form.extract, n) })}
      />
      {lines.length > 1 && (
        <Button type="button" variant="link" size="sm" className="h-7 self-start px-0" onClick={() => setAt(at + 1)}>
          {t("security.ruleForm.extract.other")}
        </Button>
      )}
    </div>
  );
}

function Editor({ rule, initial, taken, onDone, onRestart }: { rule: SecurityRule | null; initial: SecurityRuleConversion; taken: readonly string[]; onDone: () => void; onRestart?: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [form, setFormState] = useState<SecurityRuleForm | null>(initial.form);
  const [source, setSource] = useState(initial.source);
  const [yaml, setYaml] = useState(initial.form === null);
  const [reason, setReason] = useState(initial.form_reason);
  /** The YAML is what counts until the form is changed: it may have comments, which a form does not know. */
  const [formCounts, setFormCounts] = useState(rule === null);
  const [changed, setChanged] = useState(rule === null);
  const [ownId, setOwnId] = useState(rule !== null);
  const [hours, setHours] = useState<PreviewHours>(24);
  const [pasted, setPasted] = useState("");
  const [sure, setSure] = useState(false);

  const setForm = (next: SecurityRuleForm) => {
    setFormState(ownId || next.title === form?.title ? next : { ...next, id: ruleId(next.title, taken) });
    setFormCounts(true);
    setChanged(true);
  };

  const lines = pastedLines(pasted);
  const withForm = !yaml && formCounts && form !== null;
  const body: SecurityRulePreviewInput = {
    ...(withForm ? { form: { ...form, id: form.id || DRAFT_ID, title: form.title.trim() || t("security.ruleForm.newTitle") } } : { source }),
    lines,
    hours,
  };
  const key = JSON.stringify(body);
  const [lateKey, setLateKey] = useState(key);
  useEffect(() => {
    const timer = setTimeout(() => setLateKey(key), 600);
    return () => clearTimeout(timer);
  }, [key]);
  const input = useMemo(() => JSON.parse(lateKey) as SecurityRulePreviewInput, [lateKey]);
  const q = useQuery(securityRulePreviewQuery(input.source === "" ? null : input));
  const preview = q.data;
  const current = key === lateKey && q.isSuccess && !q.isPlaceholderData;

  // What is missing, once each. A name is asked for here, because the preview works without one.
  const missing = [...new Set([...(withForm && form.title.trim() === "" ? [t("security.ruleForm.problems.title")] : []), ...(preview?.problems ?? []).map(problemText)])];
  const ready = current && preview!.valid && missing.length === 0;
  const quiet = ready && preview!.run !== null && preview!.run.reported === 0;
  const log = form ? form.source === "log" : !/category:/.test(source);

  const toYaml = useMutation({ mutationFn: () => convertSecurityRule({ form: form! }), onSuccess: (r) => (setSource(r.source), setYaml(true)) });
  const toForm = useMutation({
    mutationFn: () => convertSecurityRule({ source }),
    onSuccess: (r) => {
      setReason(r.form_reason);
      if (!r.form) return;
      setFormState(r.form);
      setOwnId(true);
      setFormCounts(false);
      setYaml(false);
    },
  });
  const save = useMutation({
    mutationFn: async () => {
      let text = preview!.source;
      if (withForm) text = (await convertSecurityRule({ form: completeSamples(form, preview!) })).source;
      return rule ? updateSecurityRule(rule.id, text) : createSecurityRule(text);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone();
    },
  });

  const run = preview?.run;
  const verdict = useVerdict(run, (input.hours || 24) as PreviewHours, log);
  const markable = [...(pasted.trim() ? (preview?.lines ?? []) : []), ...(run?.examples ?? []).slice(0, 5), ...(preview?.tests ?? []).filter((x) => x.expect === "match")]
    .filter((l, i, all) => l.text && all.findIndex((x) => x.text === l.text) === i)
    .sort((a, b) => Number(b.match) - Number(a.match));
  const marker = form && <ValueMarker form={form} lines={markable} onChange={setForm} />;
  const saveLabel = t(rule ? "security.ruleForm.save.update" : "security.ruleForm.save.create");
  const state = !changed ? "unchanged" : ready ? "ready" : !current && !q.isError ? "wait" : "notReady";

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        {onRestart && !yaml && (
          <Button type="button" variant="ghost" size="sm" onClick={onRestart}>
            {t("security.ruleForm.start.again")}
          </Button>
        )}
        <Button type="button" variant="outline" size="sm" className="ml-auto" disabled={toYaml.isPending || toForm.isPending} aria-pressed={yaml} onClick={() => (yaml ? toForm.mutate() : formCounts ? toYaml.mutate() : setYaml(true))}>
          {t(yaml ? "security.ruleForm.yaml.hide" : "security.ruleForm.yaml.show")}
        </Button>
      </div>
      <FormError error={toYaml.error ?? toForm.error} />
      <div className="grid items-start gap-4 xl:grid-cols-2">
        <div className="flex min-w-0 flex-col gap-4">
          {yaml ? (
            <section className="flex flex-col gap-2 rounded-xl border bg-card p-4" data-testid="rule-yaml">
              {reason !== "" && (
                <p role="status" className="rounded-md border border-warning/60 bg-warning/15 px-3 py-2 text-sm">
                  {translateOptional(`security.ruleForm.yaml.reasons.${reason}`, reason)}
                </p>
              )}
              <label htmlFor={`${id}-source`} className="text-sm font-medium">
                {t("security.ruleForm.yaml.label")}
              </label>
              <p id={`${id}-hint`} className="text-xs text-muted-foreground">
                {t("security.ruleForm.yaml.hint")} {t("security.ruleForm.yaml.comments")}
              </p>
              <textarea
                id={`${id}-source`}
                rows={26}
                maxLength={MAX_RULE_LENGTH}
                spellCheck={false}
                autoCapitalize="off"
                autoCorrect="off"
                wrap="off"
                className="w-full overflow-auto rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs"
                aria-describedby={`${id}-hint`}
                value={source}
                onChange={(e) => {
                  setSource(e.target.value);
                  setChanged(true);
                  setReason("");
                }}
              />
            </section>
          ) : (
            form && (
              <>
                <Step n={1} title={t("security.ruleForm.step1")}>
                  <StepNotice form={form} onChange={setForm} problems={current ? (preview?.problems ?? []) : []} line={lines.length === 1 && current ? preview?.lines[0] : undefined} marker={marker} />
                </Step>
                <Step n={2} title={t("security.ruleForm.step2")}>
                  <StepFinding
                    form={form}
                    onChange={setForm}
                    fixedId={rule !== null}
                    onId={(next) => {
                      setOwnId(next !== "");
                      setFormState({ ...form, id: next || ruleId(form.title, taken) });
                      setFormCounts(true);
                      setChanged(true);
                    }}
                    marker={marker}
                  />
                </Step>
              </>
            )
          )}
        </div>
        <Step n={yaml ? 2 : 3} title={t("security.ruleForm.step3")}>
          <TryIt
            preview={preview}
            hours={(input.hours || 24) as PreviewHours}
            log={log}
            missing={missing}
            pasted={pasted}
            onPasted={setPasted}
            tests={form?.tests ?? []}
            onTests={withForm || (form && !yaml) ? (tests) => setForm({ ...form, tests }) : null}
            status={
              q.isError &&
              (q.error instanceof ApiError && q.error.status === 429 ? (
                <p role="alert" className="text-sm">
                  {t("security.ruleForm.try.busy")}
                </p>
              ) : (
                <FormError error={q.error} />
              ))
            }
            controls={
              <div className="flex flex-wrap items-center gap-2">
                <label htmlFor={`${id}-hours`} className="text-sm">
                  {t("security.ruleForm.try.period")}
                </label>
                <NativeSelect id={`${id}-hours`} value={hours} onChange={(e) => setHours(Number(e.target.value) as PreviewHours)}>
                  {([1, 24, 168] as const).map((h) => (
                    <option key={h} value={h}>
                      {t(`security.ruleForm.hours.h${h}`)}
                    </option>
                  ))}
                </NativeSelect>
                <Button type="button" variant="outline" size="sm" className="h-9" disabled={q.isFetching} onClick={() => void q.refetch()}>
                  <RefreshCw className={q.isFetching ? "animate-spin motion-reduce:animate-none" : undefined} aria-hidden="true" />
                  {t(q.isFetching ? "security.ruleForm.try.running" : "security.ruleForm.try.again")}
                </Button>
              </div>
            }
          />
        </Step>
      </div>
      <FormError error={save.error} />
      {/* Stays on the screen: on a phone the result is far below what is being changed. */}
      <div className="sticky bottom-0 z-10 -mx-1 flex flex-wrap items-center gap-2 rounded-t-lg border bg-background/95 px-3 py-2 backdrop-blur" data-testid="rule-save-bar">
        {quiet && sure ? (
          <Button type="button" disabled={save.isPending} onClick={() => save.mutate()}>
            {t("security.ruleForm.save.anyway")}
          </Button>
        ) : (
          <Button type="button" disabled={!ready || !changed || save.isPending} onClick={() => (quiet ? setSure(true) : save.mutate())}>
            {saveLabel}
          </Button>
        )}
        <Button type="button" variant="ghost" onClick={onDone}>
          {t(changed && rule ? "security.ruleForm.leave" : "common.cancel")}
        </Button>
        <p role="status" className="min-w-0 flex-1 text-xs text-muted-foreground">
          {state === "ready" && verdict ? verdict.text : state === "notReady" && missing[0] ? `${t("security.ruleForm.try.broken")} ${missing[0]}` : t(`security.ruleForm.save.${state}`)}
        </p>
      </div>
    </div>
  );
}

/** Opens a rule, a copy of a built-in one, or a new one. older is shown when the server cannot try rules yet. */
export function RuleForm({ rule, copy, taken, onDone, older }: { rule: SecurityRule | null; copy: boolean; taken: readonly string[]; onDone: () => void; older: ReactNode }) {
  const { t } = useTranslation();
  const [started, setStarted] = useState<SecurityRuleForm | null>(null);
  const [round, setRound] = useState(0);
  // Asked for a new rule too: the answer says whether this server knows the form.
  const opened = useQuery({
    queryKey: ["security-rule-open", rule?.id ?? "", rule?.source ?? "", copy],
    queryFn: () => convertSecurityRule(rule ? { source: rule.source, copy } : { line: { program: "app", message: "message" } }),
    staleTime: Infinity,
    gcTime: 0,
    retry: false,
  });
  const unknown = opened.error instanceof ApiError && (opened.error.status === 404 || opened.error.status === 405);
  if (unknown) return older;
  const title = t(copy ? "security.ruleForm.copyTitle" : rule ? "security.ruleForm.editTitle" : "security.ruleForm.newTitle");
  const fresh: SecurityRuleConversion | null = started && { source: "", form: started, form_reason: "", problems: [] };
  const initial = rule && opened.data ? (copy && opened.data.form ? { ...opened.data, form: { ...opened.data.form, id: ruleId(opened.data.form.title, taken) } } : opened.data) : fresh;
  return (
    <div className="flex flex-col gap-4" data-testid="security-rule-form">
      <div className="flex flex-wrap items-center gap-3">
        <Button type="button" variant="ghost" size="sm" onClick={onDone}>
          <ArrowLeft aria-hidden="true" />
          {t("security.ruleForm.back")}
        </Button>
        <h2 className="text-lg font-semibold [overflow-wrap:anywhere]">
          {title}
          {rule && !copy && <span className="font-normal text-muted-foreground">: {rule.title}</span>}
        </h2>
      </div>
      <FormError error={opened.error} />
      {opened.isPending ? (
        <LoadingState />
      ) : copy && opened.data && !opened.data.form ? (
        <p className="text-sm">{t("security.ruleForm.notCopied")}</p>
      ) : initial ? (
        <Editor
          key={round}
          rule={copy ? null : rule}
          initial={initial}
          taken={taken}
          onDone={onDone}
          onRestart={
            rule
              ? undefined
              : () => {
                  setStarted(null);
                  setRound(round + 1);
                }
          }
        />
      ) : (
        opened.isSuccess && (
          <StartFrom
            onStart={(f) => {
              setStarted({ ...f, id: ruleId(f.title, taken) });
              setRound(round + 1);
            }}
          />
        )
      )}
    </div>
  );
}
