// Approving a block at the firewall: which address, why, for how long and where (docs/contracts/blocking.md §3, D-178). The server checks all of it
// again and says why it refuses an address; here the refusal is shown before somebody types a password.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { useMe } from "@/api/account";
import { BLOCKING_KEY, checkSecurityBlock, createSecurityBlock, securityFirewallsQuery, type SecurityBlockInput, type SecurityFirewallList } from "@/api/blocking";
import { SECURITY_LISTS_KEY, securityFindingKey } from "@/api/security";
import { describedBy } from "@/components/alerts/field-utils";
import { Field } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { translateOptional } from "@/i18n/dynamic";

const HOURS = [1, 24, 72, 168] as const;

export interface BlockFormProps {
  /** Addresses to choose from; with none the address is typed. */
  addresses?: readonly string[];
  address?: string;
  findingId?: string;
  reason?: string;
  /** Another approval for an address that is blocked already. */
  renew?: boolean;
  firewallIds?: readonly string[];
  onDone: () => void;
  onCancel: () => void;
}

export function BlockForm(props: BlockFormProps) {
  const q = useQuery(securityFirewallsQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <Form {...props} options={q.data} />;
}

function Form({ addresses = [], address: first, findingId, reason: why = "", renew = false, firewallIds, onDone, onCancel, options }: BlockFormProps & { options: SecurityFirewallList }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const twoFactor = useMe().data?.two_factor?.enabled === true;
  const walls = options.firewalls.filter((f) => f.enabled);
  // What a link asks for is offered only when the finding names it: a link must not choose whom somebody blocks.
  const [address, setAddress] = useState(addresses.length > 0 ? (first && addresses.includes(first) ? first : addresses[0]!) : (first ?? ""));
  const [reason, setReason] = useState(why);
  const [hours, setHours] = useState<number>(options.default_duration_hours);
  const [chosen, setChosen] = useState<readonly string[]>(() => {
    const before = walls.filter((f) => firewallIds?.includes(f.id));
    return (before.length > 0 ? before : walls).map((f) => f.id);
  });
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [submitted, setSubmitted] = useState(false);
  const typed = address.trim();
  const fixed = addresses.length > 0 || renew;
  // A typed address is checked when the field is left, a chosen one at once.
  const [checked, setChecked] = useState(fixed ? typed : "");
  const check = useQuery({ queryKey: [...BLOCKING_KEY, "check", checked], queryFn: () => checkSecurityBlock(checked), enabled: checked !== "", staleTime: 30_000, retry: false });
  const save = useMutation({
    mutationFn: (input: SecurityBlockInput) => createSecurityBlock(input),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: BLOCKING_KEY });
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      if (findingId) void queryClient.invalidateQueries({ queryKey: securityFindingKey(findingId) });
      onDone();
    },
    onSettled: () => {
      setPassword("");
      setCode("");
    },
    gcTime: 0, // the variables hold the password
  });
  if (walls.length === 0) {
    return (
      <p role="note" className="rounded-xl border bg-card p-4 text-sm" data-testid="no-firewall">
        {t("security.blocking.noFirewall")}{" "}
        <a href="/security/settings" className="text-primary underline underline-offset-2">
          {t("security.blocking.setUp")}
        </a>
      </p>
    );
  }
  const refusal = check.data && checked === typed && !check.data.allowed ? check.data : undefined;
  const refusalText = refusal && [translateOptional(`security.blocking.refused.${refusal.code}`, refusal.message), refusal.detail && `(${refusal.detail})`].filter(Boolean).join(" ");
  const required = t("security.accept.required");
  const errors = {
    address: submitted && !typed ? required : refusalText,
    reason: submitted && !reason.trim() ? required : undefined,
    firewalls: submitted && chosen.length === 0 ? required : undefined,
    password: submitted && options.has_password && !password ? required : undefined,
    code: submitted && options.has_password && twoFactor && !code.trim() ? required : undefined,
  };
  const waits = walls.some((f) => f.kind === "feed" && chosen.includes(f.id));

  return (
    <form
      noValidate
      aria-label={t("security.blocking.title")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="block-form"
      onSubmit={(e) => {
        e.preventDefault();
        setSubmitted(true);
        const wrong = !typed || refusal ? "address" : !reason.trim() ? "reason" : options.has_password && !password ? "password" : options.has_password && twoFactor && !code.trim() ? "code" : null;
        if (wrong) return document.getElementById(`${id}-${wrong}`)?.focus();
        if (chosen.length === 0) return;
        save.mutate({
          address: typed,
          reason: reason.trim(),
          duration_hours: hours,
          firewall_ids: [...chosen],
          ...(findingId ? { finding_id: findingId } : {}),
          ...(renew ? { renew } : {}),
          ...(options.has_password ? { password, ...(twoFactor ? { code: code.trim() } : {}) } : {}),
        });
      }}
    >
      <p className="text-sm text-muted-foreground">{t("security.blocking.intro")}</p>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-address`} label={t("security.blocking.address")} error={errors.address}>
          {addresses.length > 1 && !renew ? (
            <NativeSelect
              id={`${id}-address`}
              className="w-full font-mono"
              value={address}
              onChange={(e) => {
                setAddress(e.target.value);
                setChecked(e.target.value);
              }}
              {...describedBy(`${id}-address`, errors.address)}
            >
              {addresses.map((a) => (
                <option key={a}>{a}</option>
              ))}
            </NativeSelect>
          ) : (
            <Input id={`${id}-address`} className="font-mono" autoComplete="off" spellCheck={false} readOnly={fixed} value={address} onChange={(e) => setAddress(e.target.value)} onBlur={() => setChecked(typed)} {...describedBy(`${id}-address`, errors.address)} />
          )}
        </Field>
        <Field id={`${id}-hours`} label={t("security.blocking.duration")}>
          <NativeSelect id={`${id}-hours`} className="w-full" value={String(hours)} onChange={(e) => setHours(Number(e.target.value))}>
            {HOURS.filter((h) => h <= options.max_duration_hours).map((h) => (
              <option key={h} value={h}>
                {h % 24 === 0 && h > 24 ? t("security.blocking.days", { count: h / 24 }) : t("security.blocking.hours", { count: h })}
              </option>
            ))}
          </NativeSelect>
        </Field>
      </div>
      <Field id={`${id}-reason`} label={t("security.accept.reason")} error={errors.reason}>
        <Input id={`${id}-reason`} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} {...describedBy(`${id}-reason`, errors.reason)} />
      </Field>
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-1 text-sm font-medium">{t("security.blocking.where")}</legend>
        <div className="flex flex-wrap gap-2">
          {walls.map((f) => (
            <label key={f.id} className="flex min-h-10 min-w-0 items-center gap-2 rounded-md border px-2 py-1 text-sm has-checked:border-primary">
              <input type="checkbox" checked={chosen.includes(f.id)} onChange={(e) => setChosen(e.target.checked ? [...chosen, f.id] : chosen.filter((x) => x !== f.id))} />
              <span className="[overflow-wrap:anywhere]">{f.name}</span>
              <span className="text-xs text-muted-foreground">{t(`security.blocking.kinds.${f.kind}`)}</span>
            </label>
          ))}
        </div>
        {errors.firewalls && <p className="text-xs text-destructive-text">{errors.firewalls}</p>}
        {waits && <p className="text-xs text-muted-foreground">{t("security.blocking.feedWaits")}</p>}
      </fieldset>
      {options.has_password ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <Field id={`${id}-password`} label={t("settings.security.currentPassword")} hint={t("security.blocking.passwordHint")} error={errors.password}>
            <Input id={`${id}-password`} type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} {...describedBy(`${id}-password`, errors.password, t("security.blocking.passwordHint"))} />
          </Field>
          {twoFactor && (
            <Field id={`${id}-code`} label={t("security.blocking.code")} error={errors.code}>
              <Input id={`${id}-code`} inputMode="numeric" autoComplete="one-time-code" value={code} onChange={(e) => setCode(e.target.value)} {...describedBy(`${id}-code`, errors.code)} />
            </Field>
          )}
        </div>
      ) : (
        <p role="note" className="text-sm text-muted-foreground">
          {t("security.blocking.sso")}
        </p>
      )}
      <FormError error={save.error ?? (checked === typed ? check.error : null)} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" variant="destructive" disabled={save.isPending || refusal !== undefined}>
          {renew ? t("security.blocking.renew") : t("security.blocking.block")}
        </Button>
        <Button type="button" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
