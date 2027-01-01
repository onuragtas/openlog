// Accepting the risk of a finding: why, who answers for it and until when. There is no permanent exception (security.md §3).
import { useMutation } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import type { Member } from "@/api/account";
import { createSecurityException } from "@/api/security";
import { Field } from "@/components/alerts/fields";
import { describedBy } from "@/components/alerts/field-utils";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { dateInDays, exceptionExpiry, EXCEPTION_PRESETS, MAX_EXCEPTION_DAYS } from "@/lib/security";

const TEXTAREA = "rounded-md border border-input bg-background px-3 py-2 text-sm shadow-xs aria-invalid:border-destructive";

export function AcceptRiskForm({
  findingId,
  members,
  maxDays = MAX_EXCEPTION_DAYS,
  onDone,
  onCancel,
}: {
  findingId: string;
  members: Member[];
  /** Less than usual for a finding that says openlog does not see something. */
  maxDays?: number;
  onDone: () => void;
  onCancel: () => void;
}) {
  const { t } = useTranslation();
  const id = useId();
  const [reason, setReason] = useState("");
  const [owner, setOwner] = useState("");
  const [date, setDate] = useState("");
  const [submitted, setSubmitted] = useState(false);
  // The limits of the date field; the submit takes the time again, because the form may have been open for a while.
  const [opened] = useState(() => Date.now());
  const save = useMutation({
    mutationFn: (expiresAt: string) => createSecurityException(findingId, { reason: reason.trim(), owner_user_id: owner, expires_at: expiresAt }),
    onSuccess: onDone,
  });

  const expiry = exceptionExpiry(date, opened, maxDays);
  const problem = "problem" in expiry ? expiry.problem : null;
  const required = t("security.accept.required");
  const errors = {
    reason: submitted && !reason.trim() ? required : undefined,
    owner: submitted && !owner ? required : undefined,
    // A date that was chosen is judged at once, an empty one only when the form is sent.
    date: problem === "required" ? (submitted ? required : undefined) : problem ? t(`security.accept.${problem}`, { count: maxDays }) : undefined,
  };

  return (
    <form
      noValidate
      aria-label={t("security.actions.accept")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="accept-risk-form"
      onSubmit={(e) => {
        e.preventDefault();
        setSubmitted(true);
        const at = exceptionExpiry(date, Date.now(), maxDays);
        if (reason.trim() && owner && "at" in at) return save.mutate(at.at);
        // To the first field that is wrong: a keyboard would stay on the button, and a screen reader would say nothing.
        const wrong = !reason.trim() ? "reason" : !owner ? "owner" : "date";
        document.getElementById(`${id}-${wrong}`)?.focus();
      }}
    >
      <p className="text-sm text-muted-foreground">{t("security.accept.intro", { count: maxDays })}</p>
      <Field id={`${id}-reason`} label={t("security.accept.reason")} error={errors.reason}>
        <textarea id={`${id}-reason`} rows={3} maxLength={2000} className={TEXTAREA} value={reason} onChange={(e) => setReason(e.target.value)} {...describedBy(`${id}-reason`, errors.reason)} />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-owner`} label={t("security.accept.owner")} hint={t("security.accept.ownerHint")} error={errors.owner}>
          <NativeSelect id={`${id}-owner`} className="w-full" value={owner} onChange={(e) => setOwner(e.target.value)} {...describedBy(`${id}-owner`, errors.owner, t("security.accept.ownerHint"))}>
            <option value="">{t("security.accept.chooseOwner")}</option>
            {members.map((m) => (
              <option key={m.user_id} value={m.user_id}>
                {m.name ? `${m.name} (${m.email})` : m.email}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-date`} label={t("security.accept.expires")} error={errors.date}>
          <Input id={`${id}-date`} type="date" min={dateInDays(0, opened)} max={dateInDays(maxDays, opened)} value={date} onChange={(e) => setDate(e.target.value)} {...describedBy(`${id}-date`, errors.date)} />
          <div className="flex flex-wrap gap-2">
            {EXCEPTION_PRESETS.filter((days) => days <= maxDays).map((days) => (
              <Button key={days} type="button" size="sm" variant={date === dateInDays(days, opened) ? "secondary" : "outline"} aria-pressed={date === dateInDays(days, opened)} onClick={() => setDate(dateInDays(days, opened))}>
                {t("security.accept.days", { count: days })}
              </Button>
            ))}
          </div>
        </Field>
      </div>
      <FormError error={save.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.actions.accept")}
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
