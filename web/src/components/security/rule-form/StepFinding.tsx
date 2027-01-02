// Step 2: what the finding says. Values are taken out of a real line and put into the title by clicking.
import { useId, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { SecurityRuleForm } from "@/api/security";
import { Field } from "@/components/alerts/fields";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { SECURITY_SEVERITIES } from "@/lib/security";
import { templateFields } from "@/lib/security-rule";
import { TemplateField } from "./TemplateField";

const area = "w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs pointer-coarse:text-base";

function Lines({ id, label, value, onChange }: { id: string; label: string; value: string[]; onChange: (v: string[]) => void }) {
  return (
    <Field id={id} label={label}>
      <textarea id={id} rows={2} className={area} value={value.join("\n")} onChange={(e) => onChange(e.target.value === "" ? [] : e.target.value.split("\n"))} />
    </Field>
  );
}

export function StepFinding({ form, onChange, fixedId, onId, marker }: { form: SecurityRuleForm; onChange: (form: SecurityRuleForm) => void; fixedId: boolean; onId: (id: string) => void; marker: ReactNode }) {
  const { t } = useTranslation();
  const id = useId();
  const fields = templateFields(form);
  return (
    <div className="flex flex-col gap-4">
      <div className="grid gap-3 sm:grid-cols-[1fr_auto]">
        <Field id={`${id}-title`} label={t("security.ruleForm.name")}>
          <Input id={`${id}-title`} value={form.title} maxLength={200} placeholder={t("security.ruleForm.namePlaceholder")} onChange={(e) => onChange({ ...form, title: e.target.value })} />
        </Field>
        <Field id={`${id}-severity`} label={t("security.ruleForm.severity")}>
          <NativeSelect id={`${id}-severity`} value={form.severity} onChange={(e) => onChange({ ...form, severity: e.target.value as SecurityRuleForm["severity"] })}>
            {SECURITY_SEVERITIES.map((s) => (
              <option key={s} value={s}>
                {t(`security.severity.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
      </div>
      {form.source === "log" && (
        <div className="flex flex-col gap-2 rounded-lg border p-3">
          <h4 className="text-sm font-medium">{t("security.ruleForm.extract.title")}</h4>
          <p className="text-xs text-muted-foreground">{t("security.ruleForm.extract.hint")}</p>
          {marker}
          {form.extract.length > 0 && (
            <details className="text-xs text-muted-foreground">
              <summary className="cursor-pointer">{t("security.ruleForm.extract.patterns")}</summary>
              <ul className="mt-1 flex flex-col gap-1 font-mono">
                {form.extract.map((x, i) => (
                  <li key={i} className="[overflow-wrap:anywhere]">
                    {x.pattern || x.line}
                  </li>
                ))}
              </ul>
            </details>
          )}
        </div>
      )}
      <TemplateField id={`${id}-finding`} label={t("security.ruleForm.findingTitle")} hint={t("security.ruleForm.findingTitleHint")} value={form.finding_title} placeholder={form.title} fields={fields} onChange={(finding_title) => onChange({ ...form, finding_title })} />
      <TemplateField id={`${id}-item`} label={t("security.ruleForm.item")} hint={t("security.ruleForm.itemHint")} value={form.item} fields={fields.filter((f) => f !== "host.name")} onChange={(item) => onChange({ ...form, item })} />
      <Field id={`${id}-remediation`} label={t("security.ruleForm.remediation")}>
        <textarea id={`${id}-remediation`} rows={2} className={area} maxLength={4000} placeholder={t("security.ruleForm.remediationPlaceholder")} value={form.remediation} onChange={(e) => onChange({ ...form, remediation: e.target.value })} />
      </Field>
      <details>
        <summary className="cursor-pointer text-sm">{t("security.ruleForm.more")}</summary>
        <div className="mt-3 flex flex-col gap-3">
          <Field id={`${id}-id`} label={t("security.ruleForm.id")} hint={t("security.ruleForm.idHint")}>
            <Input id={`${id}-id`} className="font-mono text-xs" value={form.id} disabled={fixedId} maxLength={100} spellCheck={false} onChange={(e) => onId(e.target.value)} />
          </Field>
          <Field id={`${id}-description`} label={t("security.ruleForm.description")}>
            <textarea id={`${id}-description`} rows={2} className={area} maxLength={4000} value={form.description} onChange={(e) => onChange({ ...form, description: e.target.value })} />
          </Field>
          <Lines id={`${id}-false`} label={t("security.ruleForm.falsePositives")} value={form.false_positives} onChange={(false_positives) => onChange({ ...form, false_positives })} />
          <Lines id={`${id}-refs`} label={t("security.ruleForm.references")} value={form.references} onChange={(references) => onChange({ ...form, references })} />
          <Lines id={`${id}-tags`} label={t("security.ruleForm.tags")} value={form.tags} onChange={(tags) => onChange({ ...form, tags })} />
        </div>
      </details>
    </div>
  );
}
