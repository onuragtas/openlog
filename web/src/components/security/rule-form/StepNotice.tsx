// Step 1: what should be noticed. Where to look, the conditions, and whether it has to happen several times or be new.
import { useQuery } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { securityRulePreviewQuery, type SecurityRuleForm, type SecurityRulePreviewLine, type SecurityRuleProblem } from "@/api/security";
import { Field } from "@/components/alerts/fields";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { addMark, conditionFields, extractedNames, newRow, removeName, SOURCE_CHOICES, sourceChoice, timesOf, withSource, type SourceChoice } from "@/lib/security-rule";
import { Conditions } from "./Conditions";
import { fieldLabel } from "./labels";
import { LineMarker } from "./Line";
import { TemplateField } from "./TemplateField";

interface Props {
  form: SecurityRuleForm;
  onChange: (form: SecurityRuleForm) => void;
  problems: readonly SecurityRuleProblem[];
  line?: SecurityRulePreviewLine;
  /** Takes values out of a line; step 2 has the same, and here it is needed to say what repeated events have in common. */
  marker: React.ReactNode;
}

/** The value that earlier, different lines have in common with the reported one. Those lines are not in the preview, so one is pasted. */
function EarlierValues({ form, onChange }: Pick<Props, "form" | "onChange">) {
  const { t } = useTranslation();
  const id = useId();
  const [text, setText] = useState(form.tests.flatMap((x) => x.before ?? [])[0]?.message ?? "");
  const repeat = form.repeat!;
  // The same endpoint that reads a line for the rule reads it here, with the patterns of the earlier events.
  const asRule: SecurityRuleForm = { ...form, id: "custom.draft", title: "x", finding_title: "", item: "", learn: null, repeat: null, tests: [], extract: repeat.extract, conditions: [{ kind: "any", sets: repeat.sets }] };
  const q = useQuery({ ...securityRulePreviewQuery(text.trim() ? { form: asRule, hours: 0, lines: [{ program: form.service, message: text.trim() }] } : null) });
  const line = q.data?.lines[0];
  const names = extractedNames({ ...form, extract: repeat.extract });
  return (
    <div className="flex flex-col gap-2">
      <Field id={`${id}-line`} label={t("security.ruleForm.repeat.otherValue")} hint={t("security.ruleForm.repeat.otherLine")}>
        <Input id={`${id}-line`} className="font-mono text-xs" value={text} maxLength={8192} onChange={(e) => setText(e.target.value)} />
      </Field>
      {line && text.trim() && (
        <LineMarker
          key={line.text}
          label={t("security.ruleForm.repeat.otherValue")}
          line={line}
          names={names}
          onAdd={(m) => onChange({ ...form, repeat: { ...repeat, extract: addMark(repeat.extract, line, m) } })}
          onRemove={(n) => onChange({ ...form, repeat: { ...repeat, extract: removeName(repeat.extract, n) } })}
        />
      )}
    </div>
  );
}

export function StepNotice({ form, onChange, problems, line, marker }: Props) {
  const { t } = useTranslation();
  const id = useId();
  const choice = sourceChoice(form);
  const log = form.source === "log";
  const names = extractedNames(form);
  const repeat = form.repeat;
  const same = repeat ? [...new Set([...names, ...repeat.same])] : [];
  return (
    <div className="flex flex-col gap-4">
      <div className="grid gap-3 sm:grid-cols-2">
        <Field id={`${id}-source`} label={t("security.ruleForm.source")}>
          <NativeSelect id={`${id}-source`} className="w-full" value={choice} onChange={(e) => onChange(withSource(form, e.target.value as SourceChoice))}>
            {SOURCE_CHOICES.map((s) => (
              <option key={s} value={s}>
                {t(`security.ruleForm.sources.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        {choice === "program" && (
          <Field id={`${id}-program`} label={t("security.ruleForm.programName")} hint={t("security.ruleForm.programHint")}>
            <Input id={`${id}-program`} className="font-mono" value={form.service} maxLength={100} spellCheck={false} autoCapitalize="off" onChange={(e) => onChange({ ...form, service: e.target.value.trim() || "app" })} />
          </Field>
        )}
      </div>

      <Conditions form={form} groups={form.conditions} fields={conditionFields(form)} problems={problems} line={line} onChange={(conditions) => onChange({ ...form, conditions })} />

      {log && (
        <div className="flex flex-col gap-3 border-t pt-3">
          <label className="inline-flex min-h-8 items-center gap-2 text-sm">
            <input type="checkbox" checked={repeat !== null} onChange={(e) => onChange({ ...form, repeat: e.target.checked ? { count: 4, within_seconds: 600, same: names.slice(0, 1), same_events: true, sets: [], extract: [] } : null })} />
            {t("security.ruleForm.repeat.on")}
          </label>
          {repeat && (
            <div className="flex flex-col gap-3 rounded-lg border p-3" data-testid="repeat">
              <div className="flex flex-wrap items-center gap-2 text-sm">
                <label htmlFor={`${id}-times`}>{t("security.ruleForm.repeat.atLeast")}</label>
                <Input
                  id={`${id}-times`}
                  type="number"
                  min={repeat.same_events ? 2 : 1}
                  max={100}
                  className="w-20"
                  value={timesOf(repeat)}
                  onChange={(e) => onChange({ ...form, repeat: { ...repeat, count: Math.max(1, Math.min(100, (Number(e.target.value) || 0) - (repeat.same_events ? 1 : 0))) } })}
                />
                <label htmlFor={`${id}-within`}>{t("security.ruleForm.repeat.times")}</label>
                <Input id={`${id}-within`} type="number" min={1} max={60} className="w-20" value={Math.round(repeat.within_seconds / 60)} onChange={(e) => onChange({ ...form, repeat: { ...repeat, within_seconds: Math.max(1, Math.min(60, Number(e.target.value) || 0)) * 60 } })} />
                <span>{t("security.ruleForm.repeat.minutes")}</span>
                {same.map((n) => (
                  <label key={n} className="inline-flex min-h-8 items-center gap-1.5 rounded-md border px-2">
                    <input type="checkbox" checked={repeat.same.includes(n)} onChange={(e) => onChange({ ...form, repeat: { ...repeat, same: e.target.checked ? [...repeat.same, n] : repeat.same.filter((x) => x !== n) } })} />
                    {fieldLabel(n)}
                  </label>
                ))}
              </div>
              {same.length === 0 && (
                <div className="flex flex-col gap-2">
                  <p className="text-sm text-warning-text">{t("security.ruleForm.repeat.needValue")}</p>
                  {marker}
                </div>
              )}
              <div role="radiogroup" className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
                {([true, false] as const).map((v) => (
                  <label key={String(v)} className="inline-flex min-h-8 items-center gap-2">
                    <input
                      type="radio"
                      name={`${id}-events`}
                      checked={repeat.same_events === v}
                      onChange={() => onChange({ ...form, repeat: { ...repeat, same_events: v, sets: v ? [] : [{ rows: [newRow("log")] }], extract: v ? [] : form.extract } })}
                    />
                    {t(v ? "security.ruleForm.repeat.sameEvents" : "security.ruleForm.repeat.otherEvents")}
                  </label>
                ))}
              </div>
              {!repeat.same_events && (
                <div className="flex flex-col gap-3">
                  <p className="text-sm">{t("security.ruleForm.repeat.otherHint")}</p>
                  <Conditions
                    simple
                    form={form}
                    groups={[{ kind: "any", sets: repeat.sets }]}
                    fields={["message", ...extractedNames({ ...form, extract: repeat.extract })]}
                    onChange={(groups) => onChange({ ...form, repeat: { ...repeat, sets: groups[0]?.sets ?? [{ rows: [newRow("log")] }] } })}
                  />
                  <EarlierValues form={form} onChange={onChange} />
                </div>
              )}
            </div>
          )}

          <label className="inline-flex min-h-8 items-center gap-2 text-sm">
            <input type="checkbox" checked={form.learn !== null} onChange={(e) => onChange({ ...form, learn: e.target.checked ? { value: form.item || names.slice(0, 2).map((n) => `{${n}}`).join(" "), days: 7 } : null })} />
            {t("security.ruleForm.learn.on")}
          </label>
          {form.learn && (
            <div className="flex flex-col gap-3 rounded-lg border p-3" data-testid="learn">
              <p className="text-xs text-muted-foreground">{t("security.ruleForm.learn.hint")}</p>
              <TemplateField id={`${id}-learn`} label={t("security.ruleForm.learn.value")} value={form.learn.value} fields={[...names, "program"]} onChange={(value) => onChange({ ...form, learn: { ...form.learn!, value } })} />
              {names.length === 0 && marker}
              <Field id={`${id}-days`} label={t("security.ruleForm.learn.days")}>
                <Input id={`${id}-days`} type="number" min={1} max={30} className="w-20" value={form.learn.days} onChange={(e) => onChange({ ...form, learn: { ...form.learn!, days: Math.max(1, Math.min(30, Number(e.target.value) || 1)) } })} />
              </Field>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

