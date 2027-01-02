// A log line with what the rule found in it, and the same line to take values from: a part that is selected, by mouse, touch or keyboard, gets a name.
import { Plus, X } from "lucide-react";
import { useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import type { SecurityRuleMark, SecurityRulePreviewLine } from "@/api/security";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { linePieces, markName } from "@/lib/security-rule";
import { cn } from "@/lib/utils";
import { fieldLabel } from "./labels";

/** The pieces of a line. A value is underlined as well as coloured, so that colour is not the only difference. */
export function LineText({ line, className }: { line: Pick<SecurityRulePreviewLine, "text" | "parts">; className?: string }) {
  return (
    <span className={cn("font-mono text-xs leading-5 break-words whitespace-pre-wrap [overflow-wrap:anywhere]", className)} data-testid="line-text">
      {linePieces(line.text, line.parts).map((p, i) =>
        p.kind === "" ? (
          <span key={i}>{p.text}</span>
        ) : (
          <mark key={i} title={p.kind === "field" ? fieldLabel(p.name) : undefined} className={cn("rounded-sm text-foreground", p.kind === "field" ? "bg-primary/25 underline decoration-primary decoration-2 underline-offset-2" : "bg-warning/25")}>
            {p.text}
          </mark>
        ),
      )}
    </span>
  );
}

/**
 * The line as text that can be selected with the keyboard too. A read-only text area lies over the coloured line: it brings the selection of every
 * device and its offsets, which are UTF-16 units as the server takes them.
 */
export function LineMarker({ line, names, onAdd, onRemove, label }: { line: SecurityRulePreviewLine; names: readonly string[]; onAdd: (m: SecurityRuleMark) => void; onRemove: (name: string) => void; label: string }) {
  const { t } = useTranslation();
  const id = useId();
  const area = useRef<HTMLTextAreaElement>(null);
  const [range, setRange] = useState<{ start: number; end: number } | null>(null);
  const [name, setName] = useState("");
  const selected = range ? line.text.slice(range.start, range.end) : "";
  const select = () => {
    const el = area.current;
    if (!el) return;
    let [start, end] = [el.selectionStart, el.selectionEnd];
    // A double click takes the space after a word along.
    while (start < end && line.text[start] === " ") start++;
    while (end > start && line.text[end - 1] === " ") end--;
    if (start === end) return;
    setRange({ start, end });
    const known = line.recognised.find((m) => m.start === start && m.end === end);
    setName(known?.name ?? "");
  };
  const add = () => {
    const n = markName(name);
    if (!range || !n) return;
    onAdd({ name: n, ...range });
    setRange(null);
    setName("");
  };
  const offers = line.recognised.filter((m) => !names.includes(m.name));
  return (
    <div className="flex flex-col gap-2">
      <div className="relative rounded-md border bg-muted/40 px-3 py-2">
        <LineText line={line} className="block" />
        <textarea
          ref={area}
          readOnly
          aria-label={label}
          value={line.text}
          spellCheck={false}
          data-testid="line-marker"
          className="absolute inset-0 size-full resize-none overflow-hidden rounded-md bg-transparent px-3 py-2 font-mono text-xs leading-5 break-words whitespace-pre-wrap text-transparent [overflow-wrap:anywhere] selection:bg-primary/40"
          onMouseUp={select}
          onTouchEnd={() => setTimeout(select, 0)}
          onSelect={select}
        />
      </div>
      {range && selected && (
        <form
          className="flex flex-wrap items-end gap-2 rounded-md border border-primary/50 bg-accent/40 p-2"
          data-testid="mark-form"
          onSubmit={(e) => {
            e.preventDefault();
            e.stopPropagation();
            add();
          }}
        >
          <div className="flex min-w-40 flex-1 flex-col gap-1">
            <label htmlFor={`${id}-name`} className="text-xs font-medium [overflow-wrap:anywhere]">
              {t("security.ruleForm.extract.nameLabel", { text: selected.length > 60 ? `${selected.slice(0, 60)}...` : selected })}
            </label>
            <Input id={`${id}-name`} value={name} maxLength={40} placeholder={t("security.ruleForm.extract.namePlaceholder")} onChange={(e) => setName(e.target.value)} />
          </div>
          <Button type="submit" size="sm" className="h-9" disabled={!markName(name)}>
            {t("security.ruleForm.extract.add")}
          </Button>
          <Button type="button" variant="ghost" size="sm" className="h-9" onClick={() => setRange(null)}>
            {t("common.cancel")}
          </Button>
        </form>
      )}
      {offers.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5">
          <span className="text-xs text-muted-foreground">{t("security.ruleForm.extract.found")}</span>
          {offers.map((m) => {
            const value = line.text.slice(m.start, m.end);
            return (
              <Button key={`${m.start}-${m.name}`} type="button" variant="outline" size="sm" className="h-7 max-w-full px-2 font-normal" aria-label={t("security.ruleForm.extract.take", { value, name: fieldLabel(m.name) })} onClick={() => onAdd(m)}>
                <Plus aria-hidden="true" />
                <span className="truncate">
                  {fieldLabel(m.name)} <span className="font-mono text-muted-foreground">{value}</span>
                </span>
              </Button>
            );
          })}
        </div>
      )}
      {names.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5" data-testid="taken-values">
          <span className="text-xs text-muted-foreground">{t("security.ruleForm.extract.taken")}</span>
          {names.map((n) => (
            <span key={n} className="inline-flex items-center gap-1 rounded-md bg-primary/15 py-0.5 pr-0.5 pl-2 text-xs">
              {fieldLabel(n)}
              {line.fields[n] !== undefined && <span className="max-w-48 truncate font-mono">{line.fields[n]}</span>}
              <button type="button" className="rounded p-1 hover:bg-accent pointer-coarse:p-2" aria-label={t("security.ruleForm.extract.drop", { name: fieldLabel(n) })} onClick={() => onRemove(n)}>
                <X className="size-3" aria-hidden="true" />
              </button>
            </span>
          ))}
        </div>
      )}
    </div>
  );
}
