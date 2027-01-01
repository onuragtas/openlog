// Marking a login or a use of sudo as expected: who, from where or what, on which host, why and until when (docs/contracts/security.md §4.1,
// D-183). Used on a finding, on a learned entry and by hand.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { addSecurityExpected, SECURITY_LISTS_KEY, securityLearningQuery, type SecurityExpectable, type SecurityExpectedInput } from "@/api/security";
import { describedBy } from "@/components/alerts/field-utils";
import { Field } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { dateInDays } from "@/lib/security";
import { expectedUntil, widerNetwork } from "@/lib/security-learning";

/** Every host that learns, sends a log or should; the entry's own one even when it is none of them. */
export function useLearningHosts(own?: { host_id?: string; host_name?: string }) {
  const q = useQuery(securityLearningQuery());
  const hosts = [...(q.data?.hosts ?? []), ...(q.data?.hosts_without_log ?? [])].map((h) => ({ id: h.host_id, name: h.host_name || h.host_id }));
  if (own?.host_id && !hosts.some((h) => h.id === own.host_id)) hosts.unshift({ id: own.host_id, name: own.host_name || own.host_id });
  return hosts;
}

export function ExpectedForm({ start, findingId, onDone, onCancel }: { start: SecurityExpectable; findingId?: string; onDone: (closed: number) => void; onCancel?: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const hosts = useLearningHosts(start);
  const [form, setForm] = useState({ user: start.user ?? "", network: start.network ?? "", target: start.target_user ?? "", command: start.command ?? "", host: start.host_id ?? "", reason: "", date: "" });
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));
  const [submitted, setSubmitted] = useState(false);
  const [opened] = useState(() => Date.now());
  const sudo = start.kind === "sudo";
  const save = useMutation({
    mutationFn: (input: SecurityExpectedInput) => addSecurityExpected(input),
    onSuccess: (r) => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone(r.closed_findings);
    },
  });
  const wider = widerNetwork(form.network.trim());
  const until = expectedUntil(form.date, opened);
  const required = t("security.accept.required");
  const errors = {
    user: submitted && !form.user.trim() && (sudo || !form.network.trim()) ? required : undefined,
    reason: submitted && !form.reason.trim() ? required : undefined,
    date: until === null ? t("security.accept.past") : undefined,
  };
  const text = (name: "user" | "network" | "target" | "command", label: string, hint: string, max = 256) => (
    <Field id={`${id}-${name}`} label={label} hint={hint} error={name === "user" ? errors.user : undefined}>
      <Input id={`${id}-${name}`} maxLength={max} className="font-mono" autoCapitalize="off" spellCheck={false} placeholder="*" value={form[name]} onChange={(e) => set({ [name]: e.target.value })} {...describedBy(`${id}-${name}`, name === "user" ? errors.user : undefined, hint)} />
      {name === "network" && wider && (
        <Button type="button" size="sm" variant="outline" className="w-fit" onClick={() => set({ network: wider })}>
          {t("security.learning.form.wider", { network: wider })}
        </Button>
      )}
      {name === "command" && form.command && (
        <Button type="button" size="sm" variant="outline" className="w-fit" onClick={() => set({ command: "" })}>
          {t("security.learning.form.everyCommand")}
        </Button>
      )}
    </Field>
  );
  return (
    <form
      noValidate
      aria-label={t("security.learning.form.title")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="expected-form"
      onSubmit={(e) => {
        e.preventDefault();
        setSubmitted(true);
        const at = expectedUntil(form.date, Date.now());
        if ((form.user.trim() || (!sudo && form.network.trim())) && form.reason.trim() && at !== null) {
          const what = sudo ? { target_user: form.target.trim(), command: form.command.trim() } : { network: form.network.trim() };
          return save.mutate({ kind: start.kind, user: form.user.trim(), host_id: form.host, reason: form.reason.trim(), ...what, ...(at ? { expires_at: at } : {}), ...(findingId ? { finding_id: findingId } : {}) });
        }
        document.getElementById(`${id}-${!form.reason.trim() ? "reason" : at === null ? "date" : "user"}`)?.focus();
      }}
    >
      <p className="text-sm text-muted-foreground">{t("security.learning.form.intro")}</p>
      <div className="grid gap-4 sm:grid-cols-2">
        {text("user", t("security.learning.columns.user"), sudo ? t("security.learning.form.sudoUserHint") : t("security.learning.form.anyHint"))}
        {!sudo && text("network", t("security.learning.columns.network"), t("security.learning.form.networkHint"), 64)}
        {sudo && text("target", t("security.learning.columns.target"), t("security.learning.form.anyHint"))}
        {sudo && text("command", t("security.learning.columns.command"), t("security.learning.form.commandHint"), 1024)}
        <Field id={`${id}-host`} label={t("security.learning.columns.host")}>
          <NativeSelect id={`${id}-host`} className="w-full" value={form.host} onChange={(e) => set({ host: e.target.value })}>
            <option value="">{t("security.learning.allHosts")}</option>
            {hosts.map((h) => (
              <option key={h.id} value={h.id}>
                {h.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-date`} label={t("security.learning.form.until")} hint={t("security.learning.form.untilHint")} error={errors.date}>
          <Input id={`${id}-date`} type="date" min={dateInDays(0, opened)} value={form.date} onChange={(e) => set({ date: e.target.value })} {...describedBy(`${id}-date`, errors.date, t("security.learning.form.untilHint"))} />
        </Field>
      </div>
      <Field id={`${id}-reason`} label={t("security.accept.reason")} error={errors.reason}>
        <Input id={`${id}-reason`} maxLength={1000} value={form.reason} onChange={(e) => set({ reason: e.target.value })} {...describedBy(`${id}-reason`, errors.reason)} />
      </Field>
      <FormError error={save.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.learning.form.save")}
        </Button>
        {onCancel && (
          <Button type="button" variant="ghost" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
        )}
      </div>
    </form>
  );
}
