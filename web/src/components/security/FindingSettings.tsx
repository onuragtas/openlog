// Settings of the Security area: fix targets, where findings are sent and the daily digest (docs/contracts/security.md §6, D-161).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { alertChannelsQuery, type AlertChannel } from "@/api/alerts";
import { SECURITY_LISTS_KEY, securitySettingsQuery, updateSecuritySettings, type SecuritySettings } from "@/api/security";
import { ChannelTypeLabel } from "@/components/alerts/badges";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { FormError } from "@/components/settings/common";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { FIX_SEVERITIES } from "@/lib/security";
import { decoyNames } from "@/lib/security-operations";
import { cn } from "@/lib/utils";

const MAX_CHANNELS = 20;

export function FindingSettings() {
  const settings = useQuery(securitySettingsQuery());
  const channels = useQuery(alertChannelsQuery());
  if (settings.isPending || channels.isPending) return <LoadingState />;
  if (settings.isError) return <ErrorState error={settings.error} onRetry={() => void settings.refetch()} />;
  // Without the channels a save could drop the chosen ones unseen.
  if (channels.isError) return <ErrorState error={channels.error} onRetry={() => void channels.refetch()} />;
  return <SettingsForm settings={settings.data} channels={channels.data.channels} />;
}

function SettingsForm({ settings, channels }: { settings: SecuritySettings; channels: AlertChannel[] }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [days, setDays] = useState(() => Object.fromEntries(FIX_SEVERITIES.map((s) => [s, String(settings.fix_days[s])])) as Record<(typeof FIX_SEVERITIES)[number], string>);
  // A channel that was deleted would make the server refuse the whole form.
  const [chosen, setChosen] = useState(() => settings.channel_ids.filter((x) => channels.some((c) => c.id === x)));
  // Missing from older servers, which send critical and high ones.
  const [from, setFrom] = useState(settings.notify_severity);
  const [digest, setDigest] = useState(settings.digest_enabled);
  const [hour, setHour] = useState(settings.digest_hour);
  const [timezone, setTimezone] = useState(settings.digest_timezone);
  // The rest is missing from older servers, and then neither shown nor sent.
  const [daily, setDaily] = useState(settings.digest_daily);
  const [language, setLanguage] = useState(settings.language);
  const [decoys, setDecoys] = useState(() => settings.decoy_users?.join("\n"));
  const [keepDays, setKeepDays] = useState(() => settings.log_keep_days?.toString());
  const save = useMutation({
    mutationFn: (input: SecuritySettings) => updateSecuritySettings(input),
    onSuccess: (next) => {
      queryClient.setQueryData(securitySettingsQuery().queryKey, next);
      // Fix targets move every due date.
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
  });

  const input: SecuritySettings = {
    fix_days: { critical: Number(days.critical), high: Number(days.high), medium: Number(days.medium), low: Number(days.low) },
    // The order in which channels were ticked is no change.
    channel_ids: channels.map((c) => c.id).filter((x) => chosen.includes(x)),
    digest_enabled: digest,
    digest_hour: hour,
    digest_timezone: timezone.trim(),
    ...(from ? { notify_severity: from } : {}),
    ...(daily !== undefined ? { digest_daily: daily } : {}),
    ...(language !== undefined ? { language } : {}),
    ...(decoys !== undefined ? { decoy_users: decoyNames(decoys) } : {}),
    ...(keepDays !== undefined ? { log_keep_days: Number(keepDays) } : {}),
  };
  // What the server has. The form is long, and its button far from most of what it saves.
  const [stored, setStored] = useState(() => JSON.stringify(input));
  const changed = JSON.stringify(input) !== stored;

  return (
    <form
      className="flex flex-col gap-4"
      data-testid="security-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate(input, { onSuccess: () => setStored(JSON.stringify(input)) });
      }}
    >
      <Section title={t("security.settings.fixTargets")} description={t("security.settings.fixTargetsHint")}>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
          {FIX_SEVERITIES.map((s) => (
            <Field key={s} id={`${id}-${s}`} label={t("security.settings.daysFor", { severity: t(`security.severity.${s}`) })}>
              <Input id={`${id}-${s}`} type="number" inputMode="numeric" required min={1} max={365} step={1} value={days[s]} onChange={(e) => setDays({ ...days, [s]: e.target.value })} />
            </Field>
          ))}
        </div>
      </Section>

      <Section title={t("security.settings.channels")} description={t("security.settings.channelsHint")}>
        {channels.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("security.settings.noChannels")}</p>
        ) : (
          <div role="group" aria-label={t("security.settings.channels")} className="flex flex-wrap gap-2">
            {channels.map((c) => (
              <label key={c.id} className="flex min-h-10 min-w-0 items-center gap-2 rounded-md border px-2 py-1 text-sm has-checked:border-primary">
                <input
                  type="checkbox"
                  checked={chosen.includes(c.id)}
                  disabled={!chosen.includes(c.id) && chosen.length >= MAX_CHANNELS}
                  onChange={(e) => setChosen(e.target.checked ? [...chosen, c.id] : chosen.filter((x) => x !== c.id))}
                />
                <ChannelTypeLabel type={c.type} />
                <span className="[overflow-wrap:anywhere]">{c.name}</span>
                {!c.enabled && <Badge variant="muted">{t("security.settings.channelOff")}</Badge>}
              </label>
            ))}
          </div>
        )}
        {chosen.length === 0 && (
          <p role="note" className="rounded-lg border border-warning/60 bg-warning/10 px-3 py-2 text-sm">
            {t("security.settings.noneChosen")}
          </p>
        )}
      </Section>

      {from && (
        <Section title={t("security.settings.atOnce")} description={t("security.settings.atOnceHint")}>
          <Field id={`${id}-from`} label={t("security.settings.atOnceFrom")} className="sm:w-80">
            <NativeSelect id={`${id}-from`} value={from} onChange={(e) => setFrom(e.target.value as typeof from)}>
              {FIX_SEVERITIES.map((s) => (
                <option key={s} value={s}>
                  {t(`security.settings.atOnceOptions.${s}`)}
                </option>
              ))}
            </NativeSelect>
          </Field>
        </Section>
      )}

      <Section title={t("security.settings.digest")} description={t("security.settings.digestHint")}>
        <label className="flex w-fit items-center gap-2 text-sm">
          <input type="checkbox" checked={digest} onChange={(e) => setDigest(e.target.checked)} />
          {t("security.settings.digestEnabled")}
        </label>
        {daily !== undefined && (
          <div className="flex flex-col gap-1">
            <label className="flex w-fit items-center gap-2 text-sm">
              <input type="checkbox" checked={daily} disabled={!digest} onChange={(e) => setDaily(e.target.checked)} aria-describedby={`${id}-daily-hint`} />
              {t("security.settings.digestDaily")}
            </label>
            <p id={`${id}-daily-hint`} className="max-w-prose text-xs text-muted-foreground">
              {t("security.settings.digestDailyHint")}
            </p>
          </div>
        )}
        <div className="grid gap-4 sm:grid-cols-2">
          <Field id={`${id}-hour`} label={t("security.settings.digestHour")}>
            <NativeSelect id={`${id}-hour`} disabled={!digest} value={String(hour)} onChange={(e) => setHour(Number(e.target.value))}>
              {Array.from({ length: 24 }, (_, h) => (
                <option key={h} value={h}>
                  {`${String(h).padStart(2, "0")}:00`}
                </option>
              ))}
            </NativeSelect>
          </Field>
          <Field id={`${id}-tz`} label={t("security.settings.timezone")} hint={t("security.settings.timezoneHint")}>
            <Input id={`${id}-tz`} value={timezone} placeholder="Europe/Istanbul" onChange={(e) => setTimezone(e.target.value)} />
          </Field>
        </div>
      </Section>

      {language !== undefined && (
        <Section title={t("security.settings.language")} description={t("security.settings.languageHint")}>
          <Field id={`${id}-language`} label={t("security.settings.languageLabel")} className="sm:w-80">
            <NativeSelect id={`${id}-language`} value={language} onChange={(e) => setLanguage(e.target.value as typeof language)}>
              <option value="">{t("security.settings.languageOrg")}</option>
              <option value="en">English</option>
              <option value="tr">Türkçe</option>
            </NativeSelect>
          </Field>
        </Section>
      )}

      {decoys !== undefined && (
        <Section title={t("security.settings.decoys")} description={t("security.settings.decoysHint")}>
          <Field id={`${id}-decoys`} label={t("security.settings.decoyNames")} hint={t("security.settings.decoyNamesHint")} className="sm:w-96">
            <textarea
              id={`${id}-decoys`}
              rows={3}
              autoCapitalize="off"
              spellCheck={false}
              placeholder="svc-archive-old"
              className="rounded-md border border-input bg-background px-3 py-2 font-mono text-sm shadow-xs"
              value={decoys}
              onChange={(e) => setDecoys(e.target.value)}
              aria-describedby={`${id}-decoys-hint`}
            />
          </Field>
        </Section>
      )}

      {keepDays !== undefined && (
        <Section title={t("security.settings.logKeep")} description={t("security.settings.logKeepHint")}>
          <Field id={`${id}-keep`} label={t("security.settings.logKeepDays")} hint={t("security.settings.logKeepDaysHint")} className="sm:w-80">
            <Input id={`${id}-keep`} type="number" inputMode="numeric" required min={14} max={365} step={1} value={keepDays} onChange={(e) => setKeepDays(e.target.value)} aria-describedby={`${id}-keep-hint`} />
          </Field>
        </Section>
      )}

      <div className={cn("flex flex-wrap items-center gap-3", changed && "sticky bottom-3 z-10 rounded-lg border border-warning/60 bg-background p-3 shadow-lg")}>
        <WriteGuard>
          <Button type="submit" disabled={save.isPending}>
            {t("security.settings.save")}
          </Button>
        </WriteGuard>
        {changed && (
          <p role="status" className="text-sm">
            {t("security.settings.unsaved")}
          </p>
        )}
        <FormError error={save.error} />
        {save.isSuccess && (
          <p role="status" className="text-sm text-success-text">
            {t("security.settings.saved")}
          </p>
        )}
      </div>
    </form>
  );
}
