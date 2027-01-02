// The conditions of a rule as rows of field, comparison and value, in groups: all of these, at least one of these, except when.
import { Check, Plus, Trash2, X } from "lucide-react";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import type { SecurityRuleForm, SecurityRuleGroup, SecurityRulePreviewLine, SecurityRuleProblem, SecurityRuleRow } from "@/api/security";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { addGroup, addRow, FIELD_VALUES, newRow, replaceRow, withField, type Place, type RuleComparison } from "@/lib/security-rule";
import { cn } from "@/lib/utils";
import { fieldLabel, problemText, valueLabel } from "./labels";

const COMPARISONS: readonly RuleComparison[] = ["contains", "equals", "starts_with", "ends_with", "regex", "regex_ignore_case"];

function Values({ row, onChange, invalid, describedBy }: { row: SecurityRuleRow; onChange: (values: string[]) => void; invalid: boolean; describedBy?: string }) {
  const { t } = useTranslation();
  const choices = FIELD_VALUES[row.field];
  const set = (i: number, v: string | null) => onChange(row.values.flatMap((x, j) => (i !== j ? [x] : v === null ? [] : [v])));
  return (
    <div className="flex min-w-0 flex-1 basis-48 flex-wrap items-center gap-1.5">
      {row.values.map((v, i) => (
        <span key={i} className="flex min-w-0 flex-1 basis-40 items-center gap-1">
          {i > 0 && <span className="text-xs text-muted-foreground">{t("security.ruleForm.or")}</span>}
          {choices ? (
            <NativeSelect aria-label={t("security.ruleForm.value")} className="min-w-0 flex-1" value={v} onChange={(e) => set(i, e.target.value)}>
              {(choices.includes(v) ? choices : [v, ...choices]).map((c) => (
                <option key={c} value={c}>
                  {valueLabel(c)}
                </option>
              ))}
            </NativeSelect>
          ) : (
            <Input aria-label={t("security.ruleForm.value")} aria-invalid={(invalid && !v) || undefined} aria-describedby={describedBy} className="min-w-0 flex-1 font-mono text-xs" spellCheck={false} autoCapitalize="off" value={v} maxLength={1024} onChange={(e) => set(i, e.target.value)} />
          )}
          {row.values.length > 1 && (
            <Button type="button" variant="ghost" size="icon" className="size-7" aria-label={`${t("security.ruleForm.remove")}: ${v}`} onClick={() => set(i, null)}>
              <X aria-hidden="true" />
            </Button>
          )}
        </span>
      ))}
      <Button type="button" variant="ghost" size="sm" className="h-8 px-2 font-normal text-muted-foreground" onClick={() => onChange([...row.values, choices?.find((c) => !row.values.includes(c)) ?? ""])}>
        <Plus aria-hidden="true" />
        {t("security.ruleForm.add.value")}
      </Button>
    </div>
  );
}

function Row({ row, fields, onChange, problem, holds }: { row: SecurityRuleRow; fields: readonly string[]; onChange: (row: SecurityRuleRow | null) => void; problem?: SecurityRuleProblem; holds?: boolean }) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <div data-testid="condition-row">
      <div className="flex flex-wrap items-start gap-1.5">
        {holds !== undefined &&
          (holds ? <Check className="my-2.5 size-4 text-success-text" role="img" aria-label={t("security.ruleForm.is")} /> : <X className="my-2.5 size-4 text-destructive-text" role="img" aria-label={t("security.ruleForm.isNot")} />)}
        {row.not && <span className="my-2.5 text-xs font-medium">{t("security.ruleForm.not")}</span>}
        <NativeSelect aria-label={t("security.ruleForm.field")} className="max-w-44 min-w-0" value={row.field} onChange={(e) => onChange(withField(row, e.target.value))}>
          {(fields.includes(row.field) ? fields : [row.field, ...fields]).map((f) => (
            <option key={f} value={f}>
              {fieldLabel(f)}
            </option>
          ))}
        </NativeSelect>
        {FIELD_VALUES[row.field] && row.comparison === "equals" ? null : (
          <NativeSelect aria-label={t("security.ruleForm.comparison")} className="max-w-44 min-w-0" value={row.comparison} onChange={(e) => onChange({ ...row, comparison: e.target.value as RuleComparison })}>
            {/* A pattern is for the few who know how; it is not offered to everybody else. */}
            {COMPARISONS.filter((c) => !c.startsWith("regex") || c === row.comparison).map((c) => (
              <option key={c} value={c}>
                {t(`security.ruleForm.comparisons.${c}`)}
              </option>
            ))}
          </NativeSelect>
        )}
        <Values row={row} invalid={problem?.code === "value"} describedBy={problem ? `${id}-problem` : undefined} onChange={(values) => onChange(values.length === 0 ? null : { ...row, values })} />
        <Button type="button" variant="ghost" size="icon" className="ml-auto" aria-label={`${t("security.ruleForm.remove")}: ${fieldLabel(row.field)} ${row.values.join(", ")}`} onClick={() => onChange(null)}>
          <Trash2 aria-hidden="true" />
        </Button>
      </div>
      {problem && problem.code !== "value" && (
        <p id={`${id}-problem`} className="mt-1 text-xs text-destructive-text">
          {problemText(problem)}
        </p>
      )}
    </div>
  );
}

export function Conditions({
  form,
  groups,
  fields,
  onChange,
  problems = [],
  line,
  simple = false,
}: {
  form: Pick<SecurityRuleForm, "source">;
  groups: SecurityRuleGroup[];
  fields: readonly string[];
  onChange: (groups: SecurityRuleGroup[]) => void;
  problems?: readonly SecurityRuleProblem[];
  /** A line that was tried: every row then says whether it holds for it. */
  line?: SecurityRulePreviewLine;
  /** One list of alternatives, without groups: the events that are counted before. */
  simple?: boolean;
}) {
  const { t } = useTranslation();
  const has = (kind: SecurityRuleGroup["kind"]) => groups.some((g) => g.kind === kind);
  const update = (at: Place, row: SecurityRuleRow | null) => onChange(replaceRow(groups, at, row));
  return (
    <div className="flex flex-col gap-3">
      {groups.map((g, gi) => (
        <fieldset key={gi} className="min-w-0 rounded-lg border p-3" data-testid={`conditions-${g.kind}`}>
          <legend className="px-1 text-sm font-medium">{t(`security.ruleForm.groups.${g.kind}`)}</legend>
          <div className="flex flex-col gap-2">
            {g.sets.map((s, si) => (
              <div key={si} className={cn("flex flex-col gap-2", s.rows.length > 1 && g.kind !== "all" && "rounded-md bg-muted/50 p-2")}>
                {si > 0 && <span className="text-xs text-muted-foreground">{t("security.ruleForm.or")}</span>}
                {s.rows.map((row, ri) => {
                  const at = { group: gi, set: si, row: ri };
                  const here = (p: { group: number; set: number; row: number } | null) => p?.group === gi && p.set === si && p.row === ri;
                  return <Row key={ri} row={row} fields={fields} onChange={(next) => update(at, next)} problem={problems.find((p) => here(p.place))} holds={line?.rows.find((r) => here(r))?.holds} />;
                })}
                {g.kind !== "all" && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 self-start px-2 font-normal text-muted-foreground"
                    onClick={() => onChange(groups.map((x, i) => (i !== gi ? x : { ...x, sets: x.sets.map((y, j) => (j !== si ? y : { rows: [...y.rows, newRow(form.source)] })) })))}
                  >
                    <Plus aria-hidden="true" />
                    {t("security.ruleForm.add.and")}
                  </Button>
                )}
              </div>
            ))}
            <Button type="button" variant="outline" size="sm" className="self-start" onClick={() => onChange(addRow(groups, gi, newRow(form.source)))}>
              <Plus aria-hidden="true" />
              {t(`security.ruleForm.add.${g.kind}`)}
            </Button>
          </div>
        </fieldset>
      ))}
      {!simple && (
        <div className="flex flex-wrap gap-2">
          {!has("all") && !has("any") && (
            <Button type="button" variant="outline" size="sm" onClick={() => onChange(addGroup(groups, "all", newRow(form.source)))}>
              <Plus aria-hidden="true" />
              {t("security.ruleForm.add.all")}
            </Button>
          )}
          <Button type="button" variant="ghost" size="sm" onClick={() => onChange(addGroup(groups, "any", newRow(form.source)))}>
            <Plus aria-hidden="true" />
            {t("security.ruleForm.add.groupAny")}
          </Button>
          {!has("except") && (
            <Button type="button" variant="ghost" size="sm" onClick={() => onChange(addGroup(groups, "except", newRow(form.source)))}>
              <Plus aria-hidden="true" />
              {t("security.ruleForm.add.groupExcept")}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
