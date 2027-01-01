// A note for reviews with AI: one fact, and what it is about (docs/contracts/security-review.md §6, D-173).
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { saveSecurityReviewNote, type SecurityReviewNoteInput, type SecurityReviewNoteScope } from "@/api/security-review";
import { Field } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";

const SCOPES: readonly SecurityReviewNoteScope[] = ["organization", "host", "rule", "address"];
const PLACEHOLDER = { organization: "", host: "host.id", rule: "openlog.ssh-login-new-source", address: "192.0.2.0/28" } as const;

export interface ReviewNoteFormProps {
  /** An id changes that note, without one a note is added. */
  id?: string;
  initial: SecurityReviewNoteInput;
  /** Values of the finding, so that nobody has to type them. */
  values?: Partial<Record<SecurityReviewNoteScope, string>>;
  /** The form closes, saved or not. */
  onDone: () => void;
  onSaved?: () => void;
}

export function ReviewNoteForm({ id, initial, values, onDone, onSaved }: ReviewNoteFormProps) {
  const { t } = useTranslation();
  const uid = useId();
  const queryClient = useQueryClient();
  const [scope, setScope] = useState(initial.scope);
  const [value, setValue] = useState(initial.scope_value);
  const [text, setText] = useState(initial.text);
  const save = useMutation({
    mutationFn: (input: SecurityReviewNoteInput) => saveSecurityReviewNote(input, id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["security", "review-notes"] });
      void queryClient.invalidateQueries({ queryKey: ["security-reviews"] });
      onSaved?.();
      onDone();
    },
  });
  return (
    <form
      className="flex flex-col gap-3 rounded-lg border p-3"
      data-testid="review-note-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ scope, scope_value: scope === "organization" ? "" : value.trim(), text: text.trim(), suggested: initial.suggested ?? false });
      }}
    >
      <Field id={`${uid}-text`} label={t("security.review.notes.text")} hint={t("security.review.notes.textHint")}>
        <textarea id={`${uid}-text`} rows={2} required maxLength={1000} className="rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs" value={text} onChange={(e) => setText(e.target.value)} />
      </Field>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field id={`${uid}-scope`} label={t("security.review.notes.scope")}>
          <NativeSelect
            id={`${uid}-scope`}
            value={scope}
            onChange={(e) => {
              const next = e.target.value as SecurityReviewNoteScope;
              setScope(next);
              setValue(next === initial.scope ? initial.scope_value : (values?.[next] ?? ""));
            }}
          >
            {SCOPES.map((s) => (
              <option key={s} value={s}>
                {t(`security.review.notes.scopes.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        {scope !== "organization" && (
          <Field id={`${uid}-value`} label={t(`security.review.notes.values.${scope}`)}>
            <Input id={`${uid}-value`} required maxLength={512} value={value} placeholder={PLACEHOLDER[scope]} onChange={(e) => setValue(e.target.value)} />
          </Field>
        )}
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" size="sm" disabled={save.isPending || !text.trim()}>
          {t("security.review.notes.save")}
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={onDone}>
          {t("security.review.notes.cancel")}
        </Button>
        <FormError error={save.error} />
      </div>
    </form>
  );
}
