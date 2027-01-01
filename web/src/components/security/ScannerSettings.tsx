// Whether, when and under which conditions openlog-scanner runs (docs/contracts/scanner.md §2, D-162). Nothing is scanned before a person
// has agreed to the text about what a scan does; a newer text asks again.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { SECURITY_LISTS_KEY, updateSecurityScanner, type SecurityScanSettings, type SecurityScanSettingsInput } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { splitList } from "@/lib/security";

const DAYS = [1, 2, 3, 4, 5, 6, 0] as const;
const CONSENT_POINTS = ["commands", "traffic", "load", "logs"] as const;

export function ScannerSettings({ settings, consentVersion }: { settings: SecurityScanSettings; consentVersion: number }) {
  const { t, i18n } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const agreedBefore = settings.consent_version >= consentVersion;
  const [enabled, setEnabled] = useState(settings.enabled && agreedBefore);
  const [agree, setAgree] = useState(false);
  const [window, setWindow] = useState(settings.window);
  const [minutes, setMinutes] = useState(String(settings.max_minutes));
  const [qod, setQod] = useState(String(settings.min_qod));
  const [sources, setSources] = useState(settings.source_addresses.join(", "));
  const save = useMutation({
    mutationFn: (input: SecurityScanSettingsInput) => updateSecurityScanner(input),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }),
  });
  const dayName = (day: number) => new Intl.DateTimeFormat(i18n.language, { weekday: "short", timeZone: "UTC" }).format(new Date(Date.UTC(2027, 0, 3 + day))); // a Sunday
  const needsConsent = enabled && !agreedBefore;

  return (
    <form
      className="flex flex-col gap-4"
      data-testid="scanner-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({
          enabled,
          window: { ...window, timezone: window.timezone.trim() },
          max_minutes: Number(minutes),
          min_qod: Number(qod),
          source_addresses: splitList(sources),
          ...(needsConsent && agree ? { consent_version: consentVersion } : {}),
        });
      }}
    >
      <Section title={t("security.scanner.settings.title")} description={t("security.scanner.settings.description")}>
        <label className="flex w-fit items-center gap-2 text-sm">
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
          {t("security.scanner.settings.enabled")}
        </label>
        {needsConsent && (
          <div role="note" data-testid="scanner-consent" className="flex flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm">
            <p className="font-medium">{t("security.scanner.consent.title")}</p>
            <ul className="list-disc space-y-1 pl-5">
              {CONSENT_POINTS.map((p) => (
                <li key={p}>{t(`security.scanner.consent.${p}`)}</li>
              ))}
            </ul>
            <label className="flex items-start gap-2 font-medium">
              <input type="checkbox" className="mt-1" checked={agree} onChange={(e) => setAgree(e.target.checked)} />
              {t("security.scanner.consent.agree")}
            </label>
          </div>
        )}
        {agreedBefore && settings.consent_at && (
          <p className="text-xs text-muted-foreground">
            {t("security.scanner.consent.given", { email: settings.consent_email })} <DateTimeText value={settings.consent_at} />
          </p>
        )}
        <div className="grid gap-4 sm:grid-cols-3">
          <Field id={`${id}-start`} label={t("security.scanner.settings.start")}>
            <Input id={`${id}-start`} type="time" required value={window.start} onChange={(e) => setWindow({ ...window, start: e.target.value })} />
          </Field>
          <Field id={`${id}-end`} label={t("security.scanner.settings.end")} hint={window.end <= window.start ? t("security.scanner.settings.nextDay") : undefined}>
            <Input id={`${id}-end`} type="time" required value={window.end} onChange={(e) => setWindow({ ...window, end: e.target.value })} />
          </Field>
          <Field id={`${id}-tz`} label={t("security.settings.timezone")}>
            <Input id={`${id}-tz`} value={window.timezone} placeholder="Europe/Istanbul" onChange={(e) => setWindow({ ...window, timezone: e.target.value })} />
          </Field>
        </div>
        <div role="group" aria-label={t("security.scanner.settings.days")} className="flex flex-wrap gap-2">
          {DAYS.map((d) => (
            <label key={d} className="flex min-h-9 items-center gap-2 rounded-md border px-2 py-1 text-sm has-checked:border-primary">
              <input type="checkbox" checked={window.days.includes(d)} onChange={(e) => setWindow({ ...window, days: e.target.checked ? [...window.days, d].sort() : window.days.filter((x) => x !== d) })} />
              {dayName(d)}
            </label>
          ))}
        </div>
        <div className="grid gap-4 sm:grid-cols-3">
          <Field id={`${id}-max`} label={t("security.scanner.settings.maxMinutes")}>
            <Input id={`${id}-max`} type="number" required min={5} max={720} value={minutes} onChange={(e) => setMinutes(e.target.value)} />
          </Field>
          <Field id={`${id}-qod`} label={t("security.scanner.settings.minQod")} hint={t("security.scanner.settings.minQodHint")}>
            <Input id={`${id}-qod`} type="number" required min={0} max={100} value={qod} onChange={(e) => setQod(e.target.value)} />
          </Field>
          <Field id={`${id}-src`} label={t("security.scanner.settings.sources")} hint={t("security.scanner.settings.sourcesHint")}>
            <Input id={`${id}-src`} value={sources} placeholder="10.0.0.5" onChange={(e) => setSources(e.target.value)} />
          </Field>
        </div>
      </Section>
      <div className="flex flex-wrap items-center gap-3">
        <WriteGuard>
          <Button type="submit" disabled={save.isPending || window.days.length === 0 || (needsConsent && !agree)}>
            {t("security.settings.save")}
          </Button>
        </WriteGuard>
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
