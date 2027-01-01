// "This is expected" for a new listening port or a new connection: on this host or on every host (docs/contracts/security-operations.md §7 and §8).
import { useMutation } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { allowSecurityFinding, type SecurityFindingDetail } from "@/api/security";
import { Field } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function AllowForm({ finding: f, onDone, onCancel }: { finding: SecurityFindingDetail; onDone: (closed: number) => void; onCancel: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const [every, setEvery] = useState(false);
  const [note, setNote] = useState("");
  const save = useMutation({ mutationFn: () => allowSecurityFinding(f.id, { every_host: every, note: note.trim() }), onSuccess: onDone });
  return (
    <form
      aria-label={t("security.learning.thisIsExpected")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="allow-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <p className="text-sm text-muted-foreground">{t(f.allow_kind === "port" ? "security.allow.port" : "security.allow.outbound")}</p>
      <p className="font-mono text-sm [overflow-wrap:anywhere]">{f.item}</p>
      <fieldset className="flex flex-col gap-2 text-sm">
        <legend className="mb-1 font-medium">{t("security.allow.where")}</legend>
        {[false, true].map((v) => (
          <label key={String(v)} className="flex w-fit items-center gap-2">
            <input type="radio" name={`${id}-where`} checked={every === v} onChange={() => setEvery(v)} />
            <span className="[overflow-wrap:anywhere]">{v ? t("security.allow.everyHost") : t("security.allow.thisHost", { host: f.subject.name || f.subject.id })}</span>
          </label>
        ))}
      </fieldset>
      <Field id={`${id}-note`} label={t("security.allow.note")}>
        <Input id={`${id}-note`} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
      </Field>
      <FormError error={save.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.learning.form.save")}
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
