// An exception by pattern: one decision for the same expected thing on many hosts (docs/contracts/security-operations.md §6, D-185). What it would
// accept now is shown before it is saved.
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { membersQuery, useMe } from "@/api/account";
import { createSecurityPattern, previewSecurityPattern, SECURITY_LISTS_KEY, securityRulesQuery } from "@/api/security";
import { describedBy } from "@/components/alerts/field-utils";
import { Field } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { findingTitle, ruleText } from "@/lib/rule-text";
import { dateInDays, exceptionExpiry, EXCEPTION_PRESETS, MAX_EXCEPTION_DAYS } from "@/lib/security";
import { ruleNamed, wideScope, type PatternScope } from "@/lib/security-operations";
import { useLearningHosts } from "./ExpectedForm";
import { useRuleName } from "./parts";

const TYPING_MS = 400;

export function PatternForm({ start, onDone, onCancel }: { start?: PatternScope; onDone: (accepted: number) => void; onCancel: () => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const ruleName = useRuleName();
  const queryClient = useQueryClient();
  const me = useMe();
  const members = useQuery({ ...membersQuery(), retry: false });
  const rules = useQuery(securityRulesQuery());
  const hosts = useLearningHosts(start?.host_id ? start : undefined);
  const [form, setForm] = useState({ rule_id: start?.rule_id ?? "", host_id: start?.host_id ?? "", item: start?.item ?? "", reason: "", owner: null as string | null, date: "" });
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));
  const [submitted, setSubmitted] = useState(false);
  const [opened] = useState(() => Date.now());
  const owner = form.owner ?? me.data?.user?.id ?? "";
  const scope = { rule_id: form.rule_id.trim(), host_id: form.host_id, item: form.item.trim() };
  const key = JSON.stringify(scope);
  const [asked, setAsked] = useState(key);
  useEffect(() => {
    const timer = setTimeout(() => setAsked(key), TYPING_MS);
    return () => clearTimeout(timer);
  }, [key]);
  const named = ruleNamed(scope.rule_id);
  const preview = useQuery({
    queryKey: ["security", "pattern-preview", asked],
    queryFn: () => previewSecurityPattern(JSON.parse(asked) as PatternScope),
    enabled: ruleNamed((JSON.parse(asked) as PatternScope).rule_id),
    placeholderData: keepPreviousData,
    retry: false,
  });
  const save = useMutation({
    mutationFn: (expires: string) => createSecurityPattern({ ...scope, reason: form.reason.trim(), owner_user_id: owner, expires_at: expires }),
    onSuccess: (r) => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone(r.accepted);
    },
  });
  const expiry = exceptionExpiry(form.date, opened);
  const problem = "problem" in expiry ? expiry.problem : null;
  const required = t("security.accept.required");
  const errors = {
    rule: submitted && !named ? t("security.patterns.ruleShort") : undefined,
    reason: submitted && !form.reason.trim() ? required : undefined,
    owner: submitted && !owner ? required : undefined,
    date: problem === "required" ? (submitted ? required : undefined) : problem ? t(`security.accept.${problem}`, { count: MAX_EXCEPTION_DAYS }) : undefined,
  };
  return (
    <form
      noValidate
      aria-label={t("security.patterns.add")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="pattern-form"
      onSubmit={(e) => {
        e.preventDefault();
        setSubmitted(true);
        const at = exceptionExpiry(form.date, Date.now());
        if (named && form.reason.trim() && owner && "at" in at) return save.mutate(at.at);
        document.getElementById(`${id}-${!named ? "rule" : !form.reason.trim() ? "reason" : !owner ? "owner" : "date"}`)?.focus();
      }}
    >
      <p className="text-sm text-muted-foreground">{t("security.patterns.formIntro", { count: MAX_EXCEPTION_DAYS })}</p>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-rule`} label={t("security.detail.rule")} hint={ruleName(scope.rule_id) === scope.rule_id ? t("security.patterns.ruleHint") : ruleName(scope.rule_id)} error={errors.rule}>
          <Input id={`${id}-rule`} list={`${id}-rules`} maxLength={200} className="font-mono" autoCapitalize="off" spellCheck={false} value={form.rule_id} onChange={(e) => set({ rule_id: e.target.value })} {...describedBy(`${id}-rule`, errors.rule, t("security.patterns.ruleHint"))} />
          <datalist id={`${id}-rules`}>
            {(rules.data?.rules ?? []).map((r) => (
              <option key={r.id} value={r.id}>
                {ruleText(r.id, locale)?.title ?? r.title}
              </option>
            ))}
          </datalist>
        </Field>
        <Field id={`${id}-host`} label={t("security.learning.columns.host")}>
          <NativeSelect id={`${id}-host`} className="w-full" value={form.host_id} onChange={(e) => set({ host_id: e.target.value })}>
            <option value="">{t("security.learning.allHosts")}</option>
            {hosts.map((h) => (
              <option key={h.id} value={h.id}>
                {h.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
      </div>
      <Field id={`${id}-item`} label={t("security.patterns.item")} hint={t("security.patterns.itemHint")}>
        <Input id={`${id}-item`} maxLength={1000} className="font-mono" autoCapitalize="off" spellCheck={false} placeholder="*" value={form.item} onChange={(e) => set({ item: e.target.value })} aria-describedby={`${id}-item-hint`} />
      </Field>
      {named && preview.data && (
        <div role="status" className="rounded-lg border bg-muted/40 p-3 text-sm" data-testid="pattern-preview">
          <p className="font-medium">{t("security.patterns.preview", { count: preview.data.findings })}</p>
          {preview.data.examples.length > 0 && (
            <ul className="mt-1 list-disc pl-4 text-muted-foreground">
              {preview.data.examples.map((x, i) => (
                <li key={i} className="[overflow-wrap:anywhere]">
                  {findingTitle({ title: x }, locale)}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      <FormError error={named ? preview.error : null} />
      {named && wideScope(scope) && (
        <p role="note" className="rounded-lg border border-warning/60 bg-warning/10 px-3 py-2 text-sm" data-testid="pattern-wide">
          {t("security.patterns.wide")}
        </p>
      )}
      <Field id={`${id}-reason`} label={t("security.accept.reason")} error={errors.reason}>
        <Input id={`${id}-reason`} maxLength={2000} value={form.reason} onChange={(e) => set({ reason: e.target.value })} {...describedBy(`${id}-reason`, errors.reason)} />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-owner`} label={t("security.accept.owner")} hint={t("security.accept.ownerHint")} error={errors.owner}>
          <NativeSelect id={`${id}-owner`} className="w-full" value={owner} onChange={(e) => set({ owner: e.target.value })} {...describedBy(`${id}-owner`, errors.owner, t("security.accept.ownerHint"))}>
            <option value="">{t("security.accept.chooseOwner")}</option>
            {(members.data ?? []).map((m) => (
              <option key={m.user_id} value={m.user_id}>
                {m.name ? `${m.name} (${m.email})` : m.email}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-date`} label={t("security.accept.expires")} error={errors.date}>
          <Input id={`${id}-date`} type="date" min={dateInDays(0, opened)} max={dateInDays(MAX_EXCEPTION_DAYS, opened)} value={form.date} onChange={(e) => set({ date: e.target.value })} {...describedBy(`${id}-date`, errors.date)} />
          <div className="flex flex-wrap gap-2">
            {EXCEPTION_PRESETS.map((days) => (
              <Button key={days} type="button" size="sm" variant={form.date === dateInDays(days, opened) ? "secondary" : "outline"} aria-pressed={form.date === dateInDays(days, opened)} onClick={() => set({ date: dateInDays(days, opened) })}>
                {t("security.accept.days", { count: days })}
              </Button>
            ))}
          </div>
        </Field>
      </div>
      <FormError error={save.error ?? members.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.patterns.save")}
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
