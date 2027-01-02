// A text with values of the event in it, which are put in by clicking their names.
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { fieldLabel } from "./labels";

export function TemplateField({ id, label, hint, value, onChange, fields, placeholder }: { id: string; label: string; hint?: string; value: string; onChange: (v: string) => void; fields: readonly string[]; placeholder?: string }) {
  const { t } = useTranslation();
  const input = useRef<HTMLInputElement>(null);
  const insert = (field: string) => {
    const el = input.current;
    const at = el && document.activeElement !== el && el.selectionEnd === 0 ? value.length : (el?.selectionEnd ?? value.length);
    const before = value.slice(0, el ? Math.min(el.selectionStart ?? at, at) : at);
    const gap = before && !/[\s({"':]$/.test(before) ? " " : "";
    const next = `${before}${gap}{${field}}${value.slice(at)}`;
    onChange(next);
    requestAnimationFrame(() => {
      el?.focus();
      const end = before.length + gap.length + field.length + 2;
      el?.setSelectionRange(end, end);
    });
  };
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Input ref={input} id={id} value={value} maxLength={500} placeholder={placeholder} aria-describedby={hint ? `${id}-hint` : undefined} onChange={(e) => onChange(e.target.value)} />
      <div className="flex flex-wrap items-center gap-1">
        <span className="text-xs text-muted-foreground">{t("security.ruleForm.insert")}</span>
        {fields.map((f) => (
          <Button key={f} type="button" variant="outline" size="sm" className="h-6 px-2 font-normal" aria-label={t("security.ruleForm.insertField", { field: fieldLabel(f) })} onClick={() => insert(f)}>
            {fieldLabel(f)}
          </Button>
        ))}
      </div>
      {hint && (
        <p id={`${id}-hint`} className="text-xs text-muted-foreground">
          {hint}
        </p>
      )}
    </div>
  );
}
