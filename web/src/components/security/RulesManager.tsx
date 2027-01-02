// The log rules, built in and own: on and off, and writing the organization's own with a form (rule-form/, docs/contracts/security.md §4, D-161, D-197).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useId, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import {
  createSecurityRule,
  deleteSecurityRule,
  enableSecurityRule,
  SECURITY_LISTS_KEY,
  securityLearningQuery,
  securityRulesQuery,
  updateSecurityRule,
  type SecurityRule,
  type SecurityRuleList,
} from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { RULE_STARTER } from "@/lib/security";
import { attackTechniques } from "@/lib/security-sensor";
import { translatedRule } from "@/lib/rule-text";
import { RuleLearningText } from "./LearningStatus";
import { RuleForm } from "./rule-form/RuleForm";
import { OutsideText, ReferenceList, SecuritySeverityBadge } from "./parts";

const MAX_RULE_LENGTH = 65_536;

/** The plain editor, for a server that cannot try a rule before it is stored. */
function RuleEditor({ rule, onDone }: { rule: SecurityRule | null; onDone: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [source, setSource] = useState(rule?.source ?? RULE_STARTER);
  const save = useMutation({
    mutationFn: () => (rule ? updateSecurityRule(rule.id, source) : createSecurityRule(source)),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone();
    },
  });
  return (
    <form
      className="flex flex-col gap-3 rounded-xl border bg-card p-4"
      data-testid="security-rule-yaml-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <Label htmlFor={`${id}-source`}>{rule ? t("security.rules.editTitle", { id: rule.id }) : t("security.rules.newTitle")}</Label>
      <p id={`${id}-hint`} className="text-xs text-muted-foreground">
        {t("security.rules.editorHint")}
      </p>
      <textarea
        id={`${id}-source`}
        rows={24}
        required
        maxLength={MAX_RULE_LENGTH}
        spellCheck={false}
        autoCapitalize="off"
        autoCorrect="off"
        wrap="off"
        className="w-full overflow-auto rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs aria-invalid:border-destructive"
        value={source}
        aria-invalid={save.isError || undefined}
        aria-describedby={save.isError ? `${id}-error` : `${id}-hint`}
        onChange={(e) => setSource(e.target.value)}
      />
      {save.isError && (
        // The reason of the server, word for word; it may quote the rule.
        <pre id={`${id}-error`} role="alert" className="rounded-md border border-destructive/50 bg-destructive/10 p-2 font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">
          {save.error instanceof ApiError || save.error instanceof Error ? save.error.message : String(save.error)}
        </pre>
      )}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending || !source.trim()}>
          {rule ? t("security.rules.save") : t("security.rules.create")}
        </Button>
        <Button type="button" variant="ghost" onClick={onDone}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}

function Evaluation({ evaluation }: { evaluation: SecurityRuleList["evaluation"] }) {
  const { t } = useTranslation();
  return (
    <Section title={t("security.rules.evaluation")} description={t("security.rules.evaluationHint")}>
      {evaluation.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.rules.neverEvaluated")}</p>
      ) : (
        <dl className="grid gap-3 sm:grid-cols-2">
          {evaluation.map((s) => (
            <div key={s.stream} className="min-w-0" data-testid="rule-stream">
              <dt className="text-sm font-medium">{t(`security.rules.streams.${s.stream}`)}</dt>
              <dd className="text-sm text-muted-foreground">
                {s.evaluated_to ? (
                  <>
                    {t("security.rules.evaluatedTo")} <DateTimeText value={s.evaluated_to} />
                  </>
                ) : (
                  t("security.rules.neverEvaluated")
                )}
                {s.last_run_at && (
                  <>
                    {" · "}
                    {t("security.rules.lastRun")} <DateTimeText value={s.last_run_at} relative />
                  </>
                )}
              </dd>
              {s.last_error && <OutsideText className="text-destructive-text">{s.last_error}</OutsideText>}
            </div>
          ))}
        </dl>
      )}
    </Section>
  );
}

function RuleDetails({ rule }: { rule: SecurityRule }) {
  const { t } = useTranslation();
  return (
    <div className="flex min-w-0 flex-col gap-3">
      {rule.description && <OutsideText>{rule.description}</OutsideText>}
      {rule.false_positives.length > 0 && (
        <div>
          <h4 className="text-xs font-medium text-muted-foreground">{t("security.rules.falsePositives")}</h4>
          <ul className="list-disc pl-4 text-sm">
            {rule.false_positives.map((x, i) => (
              <li key={i} className="[overflow-wrap:anywhere]">
                {x}
              </li>
            ))}
          </ul>
        </div>
      )}
      {rule.references.length > 0 && (
        <div>
          <h4 className="text-xs font-medium text-muted-foreground">{t("security.detail.references")}</h4>
          <ReferenceList references={rule.references} />
        </div>
      )}
      <pre className="max-h-96 overflow-auto rounded-md bg-muted p-3 font-mono text-xs" data-testid="rule-source">
        {rule.source}
      </pre>
    </div>
  );
}

/** What a rule reads when it is not the log, and the ATT&CK techniques it is about. Older servers send neither. */
function RuleFacts({ rule }: { rule: SecurityRule }) {
  const { t } = useTranslation();
  const techniques = attackTechniques(rule.tags);
  if (!rule.category && techniques.length === 0) return null;
  return (
    <p className="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground" data-testid="rule-facts">
      {rule.category && <span>{t("security.rules.reads", { what: translateOptional(`security.rules.categories.${rule.category}`, rule.category) })}</span>}
      {techniques.map((id) => (
        <Badge key={id} variant="outline" className="font-mono" title={t("security.rules.technique")}>
          {id}
        </Badge>
      ))}
    </p>
  );
}

/** What a rule of one's own can read, so that a built-in one over it can be copied. */
const COPYABLE = ["", "process_creation", "network_connection", "file_event", "database_activity"];

export function RulesManager({ children }: { /** What stands below the list, and not below a rule that is being written. */ children?: ReactNode }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const q = useQuery(securityRulesQuery());
  // Missing from older servers; the rules are complete without it.
  const learning = useQuery({ ...securityLearningQuery(), retry: false }).data;
  const [editing, setEditing] = useState<{ rule: SecurityRule | null; copy: boolean } | null>(null);
  const [open, setOpen] = useState<string | null>(null);
  const invalidate = () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  const enable = useMutation({ mutationFn: (v: { id: string; enabled: boolean }) => enableSecurityRule(v.id, v.enabled), onSettled: invalidate });
  const remove = useMutation({ mutationFn: (id: string) => deleteSecurityRule(id), onSettled: invalidate });

  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  // Own rules first: they are the ones a person comes here to change.
  const rules = q.data.rules.map((r) => translatedRule(r, locale)).sort((a, b) => Number(a.builtin) - Number(b.builtin) || a.title.localeCompare(b.title, locale));

  if (editing) {
    const done = () => setEditing(null);
    return <RuleForm key={editing.rule?.id ?? "new"} rule={editing.rule} copy={editing.copy} taken={q.data.rules.map((r) => r.id)} onDone={done} older={<RuleEditor rule={editing.copy ? null : editing.rule} onDone={done} />} />;
  }

  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.rules.intro")}</p>
      <div>
        <WriteGuard>
          <Button type="button" onClick={() => setEditing({ rule: null, copy: false })}>
            <Plus aria-hidden="true" />
            {t("security.rules.new")}
          </Button>
        </WriteGuard>
      </div>
      <FormError error={enable.error ?? remove.error} />
      <div className="rounded-xl border bg-card">
        <Table mobile="stack" data-testid="security-rules">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.rules.columns.rule")}</TableHead>
              <TableHead>{t("security.columns.severity")}</TableHead>
              <TableHead>{t("security.rules.columns.origin")}</TableHead>
              <TableHead className="text-right">{t("security.rules.columns.openFindings")}</TableHead>
              <TableHead>{t("security.rules.columns.enabled")}</TableHead>
              <TableHead>
                <span className="sr-only">{t("security.actions.label")}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rules.map((r) => (
              <TableRow key={r.id} data-testid="security-rule-row" className="align-top">
                <TableCell className="max-w-xl">
                  <button type="button" className="text-left font-medium [overflow-wrap:anywhere] hover:underline" aria-expanded={open === r.id} onClick={() => setOpen(open === r.id ? null : r.id)}>
                    {r.title}
                  </button>
                  <p className="font-mono text-xs text-muted-foreground [overflow-wrap:anywhere]">{r.id}</p>
                  {r.learn_days > 0 && <p className="text-xs text-muted-foreground">{t("security.rules.learns", { count: r.learn_days })}</p>}
                  {(learning?.rules ?? [])
                    .filter((x) => x.rule_id === r.id)
                    .map((x) => (
                      <p key={x.rule_id} className="mt-1 flex flex-wrap items-center gap-2">
                        <RuleLearningText rule={x} />
                        <Link to="/security/learning" className="text-sm text-primary underline underline-offset-2">
                          {t("security.learning.open")}
                        </Link>
                      </p>
                    ))}
                  <RuleFacts rule={r} />
                  {r.error && <OutsideText className="text-destructive-text">{r.error}</OutsideText>}
                  {open === r.id && (
                    <div className="mt-3">
                      <RuleDetails rule={r} />
                    </div>
                  )}
                </TableCell>
                <TableCell className="max-md:w-auto">
                  {/* A stored rule that no longer compiles has no severity. */}
                  {r.severity && <SecuritySeverityBadge severity={r.severity} />}
                </TableCell>
                <TableCell className="max-md:w-auto">
                  <Badge variant={r.builtin ? "muted" : "secondary"}>{r.builtin ? t("security.rules.builtin") : t("security.rules.own")}</Badge>
                </TableCell>
                <TableCell label={t("security.rules.columns.openFindings")} className="text-right tabular-nums">
                  {r.open_findings > 0 ? (
                    <Link to="/security/findings" search={{ rule_id: r.id }} className="inline-flex min-h-8 min-w-8 items-center justify-end text-primary underline underline-offset-2" aria-label={t("security.ruleForm.openFindings", { rule: r.title, count: r.open_findings })}>
                      {formatNumber(r.open_findings, locale)}
                    </Link>
                  ) : (
                    formatNumber(0, locale)
                  )}
                </TableCell>
                <TableCell>
                  <WriteGuard>
                    <label className="inline-flex min-h-8 items-center gap-2 text-sm">
                      <input type="checkbox" role="switch" aria-label={t("security.rules.toggle", { title: r.title })} checked={r.enabled} disabled={enable.isPending} onChange={(e) => enable.mutate({ id: r.id, enabled: e.target.checked })} />
                      {r.enabled ? t("security.rules.on") : t("security.rules.off")}
                    </label>
                  </WriteGuard>
                </TableCell>
                <TableCell>
                  {r.builtin && COPYABLE.includes(r.category ?? "") && (
                    <WriteGuard>
                      <span className="flex justify-end max-md:justify-start">
                        <Button type="button" variant="ghost" size="sm" className="whitespace-normal" onClick={() => setEditing({ rule: r, copy: true })}>
                          {t("security.ruleForm.copy")}
                        </Button>
                      </span>
                    </WriteGuard>
                  )}
                  {!r.builtin && (
                    <WriteGuard>
                      <span className="flex flex-wrap justify-end gap-2 max-md:justify-start">
                        <Button type="button" variant="outline" size="sm" onClick={() => setEditing({ rule: q.data.rules.find((x) => x.id === r.id) ?? r, copy: false })}>
                          {t("security.rules.edit")}
                        </Button>
                        <ConfirmAction label={t("security.rules.delete")} confirmLabel={t("security.rules.confirmDelete")} destructive pending={remove.isPending && remove.variables === r.id} onConfirm={() => remove.mutate(r.id)} />
                      </span>
                    </WriteGuard>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
      <Evaluation evaluation={q.data.evaluation} />
      {children}
    </div>
  );
}
