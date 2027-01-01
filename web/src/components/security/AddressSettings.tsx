// What openlog looks up about addresses in findings, and the public lists it compares them with (docs/contracts/security.md §13, D-174). The AbuseIPDB key
// goes in and never comes out again.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { securityAddressSettingsQuery, updateSecurityAddressSettings, type SecurityAddressSettings, type SecurityAddressSettingsInput } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { safeReference } from "@/lib/security";

export function AddressSettings() {
  const q = useQuery(securityAddressSettingsQuery());
  if (q.isPending) return null;
  // An older server does not look anything up, so there is nothing to choose.
  if (q.isError) return q.error instanceof ApiError && q.error.status === 404 ? null : <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <AddressForm settings={q.data} />;
}

function AddressForm({ settings: s }: { settings: SecurityAddressSettings }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const queryClient = useQueryClient();
  const [lookups, setLookups] = useState(s.lookups);
  const [key, setKey] = useState("");
  const [remove, setRemove] = useState(false);
  const save = useMutation({
    mutationFn: (input: SecurityAddressSettingsInput) => updateSecurityAddressSettings(input),
    onSuccess: (next) => {
      setKey("");
      setRemove(false);
      queryClient.setQueryData(securityAddressSettingsQuery().queryKey, next);
    },
    gcTime: 0, // the variables hold the key
  });
  return (
    <form
      data-testid="address-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ lookups, ...(remove ? { abuseipdb_key: "" } : key.trim() ? { abuseipdb_key: key.trim() } : {}) });
      }}
    >
      <Section title={t("security.addressSettings.title")} description={t("security.addressSettings.hint")}>
        <label className="flex w-fit items-start gap-2 text-sm">
          <input type="checkbox" className="mt-1" checked={lookups && s.lookups_allowed} disabled={!s.lookups_allowed} onChange={(e) => setLookups(e.target.checked)} />
          <span>{t("security.addressSettings.lookups")}</span>
        </label>
        {!s.lookups_allowed && <p className="text-xs text-warning-text">{t("security.addressSettings.notAllowed")}</p>}
        <div className="flex max-w-xl flex-col gap-1">
          <Field id={`${id}-key`} label={t("security.addressSettings.key")} hint={t("security.addressSettings.keyHint")}>
            <Input
              id={`${id}-key`}
              type="password"
              autoComplete="new-password"
              value={key}
              disabled={remove || !s.secrets_configured || !lookups || !s.lookups_allowed}
              placeholder={s.abuseipdb.key_set ? t("security.addressSettings.keyStored") : ""}
              onChange={(e) => setKey(e.target.value)}
            />
          </Field>
          {!s.secrets_configured && <p className="text-xs text-warning-text">{t("security.addressSettings.noSecretsKey")}</p>}
          {s.abuseipdb.key_unreadable && (
            <p role="alert" className="text-xs text-destructive-text">
              {t("security.addressSettings.keyUnreadable")}
            </p>
          )}
          {s.abuseipdb.error && (
            <p role="alert" className="text-xs text-destructive-text [overflow-wrap:anywhere]">
              {s.abuseipdb.error}
            </p>
          )}
          {s.abuseipdb.key_set && (
            <>
              <p className="text-xs text-muted-foreground">
                {t("security.addressSettings.keySetBy", { email: s.abuseipdb.key_set_by_email })} {s.abuseipdb.key_set_at && <DateTimeText value={s.abuseipdb.key_set_at} />} ·{" "}
                {t("security.addressSettings.usedToday", { count: s.abuseipdb.used_today })}
              </p>
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={remove} onChange={(e) => setRemove(e.target.checked)} />
                {t("security.addressSettings.keyRemove")}
              </label>
            </>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <WriteGuard>
            <Button type="submit" disabled={save.isPending}>
              {t("security.addressSettings.save")}
            </Button>
          </WriteGuard>
          <FormError error={save.error} />
          {save.isSuccess && (
            <p role="status" className="text-sm text-success-text">
              {t("security.settings.saved")}
            </p>
          )}
        </div>

        <div className="flex flex-col gap-2">
          <h4 className="text-sm font-medium">{t("security.addressSettings.lists")}</h4>
          <p className="text-xs text-muted-foreground">{t("security.addressSettings.listsHint")}</p>
          <ul className="flex flex-col gap-2 text-sm" data-testid="address-lists">
            {s.lists.map((l) => (
              <li key={l.list} className="flex flex-col">
                <span className="flex flex-wrap items-center gap-2">
                  <a href={safeReference(l.home) ?? undefined} target="_blank" rel="noopener noreferrer" className="text-primary underline underline-offset-2">
                    {l.name}
                  </a>
                  <Badge variant="outline">{translateOptional(`security.addresses.kinds.${l.kind}`, l.kind)}</Badge>
                  {!l.enabled && <Badge variant="muted">{t("security.addressSettings.listOff")}</Badge>}
                </span>
                <span className="text-xs text-muted-foreground">
                  {l.licence}
                  {l.enabled && (
                    <>
                      {" · "}
                      {l.synced_at ? (
                        <>
                          {t("security.addressSettings.entries", { count: l.entries, n: formatNumber(l.entries, locale) })}, <DateTimeText value={l.synced_at} relative />
                        </>
                      ) : (
                        t("security.addressSettings.notSynced")
                      )}
                    </>
                  )}
                </span>
                {l.error && <span className="text-xs text-warning-text [overflow-wrap:anywhere]">{t("security.addressSettings.listError", { error: l.error })}</span>}
              </li>
            ))}
          </ul>
        </div>
      </Section>
    </form>
  );
}
