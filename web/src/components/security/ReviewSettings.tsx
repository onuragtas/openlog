// Reviews with AI: whether, with which key and how often (docs/contracts/security-review.md §2, D-173). Nothing is sent before a person has
// agreed to the text about what is sent; a newer text asks again. The key goes in and never comes out. Who makes the reviews is a choice: openlog
// with the organization's API key, or the installation's reviewer with a tool of its operator (§11, D-184). Each has a text of its own.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { securityReviewSettingsQuery, testSecurityReviewSettings, updateSecurityReviewSettings, type SecurityReviewSettings, type SecurityReviewSettingsInput } from "@/api/security-review";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { translateOptional } from "@/i18n/dynamic";
import { OwnReviewer } from "./OwnReviewer";
import { SecurityLoadError, SecurityWrite } from "./parts";

const CONSENT_POINTS = ["what", "questions", "masking", "where", "cost", "opinion"] as const;
const OWN_CONSENT_POINTS = ["what", "questions", "masking", "where", "use", "opinion"] as const;
/** Anthropic's page about sign-ins and terms of Claude Code. */
const CLAUDE_TERMS = "https://code.claude.com/docs/en/legal-and-compliance";
const LANGUAGES = { en: "English", tr: "Türkçe" } as const;

export function ReviewSettings() {
  const q = useQuery(securityReviewSettingsQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  return <SettingsForm key={`${q.data.api_key_set}-${q.data.consent_version}-${q.data.own?.consent_version}-${q.data.provider}`} settings={q.data} />;
}

function SettingsForm({ settings }: { settings: SecurityReviewSettings }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const saved = settings.provider ?? "api"; // an older server has only this one
  const [provider, setProvider] = useState(saved);
  const own = provider === "own" ? settings.own : undefined;
  const consent = own ?? settings;
  const agreedBefore = consent.consent_version >= consent.required_consent_version;
  const savedConsent = saved === "own" && settings.own ? settings.own : settings;
  const [enabled, setEnabled] = useState(settings.enabled && savedConsent.consent_version >= savedConsent.required_consent_version);
  const [automatic, setAutomatic] = useState(settings.automatic);
  const [questions, setQuestions] = useState(settings.questions ?? false);
  const [agree, setAgree] = useState(false);
  const [model, setModel] = useState(settings.model);
  const [language, setLanguage] = useState(settings.language);
  const [limit, setLimit] = useState(String(settings.daily_limit));
  const [key, setKey] = useState("");
  const [remove, setRemove] = useState(false);
  const save = useMutation({
    mutationFn: (input: SecurityReviewSettingsInput) => updateSecurityReviewSettings(input),
    onSuccess: (next) => {
      setKey("");
      setRemove(false);
      queryClient.setQueryData(securityReviewSettingsQuery().queryKey, next);
      void queryClient.invalidateQueries({ queryKey: ["security-reviews"] });
    },
    gcTime: 0, // the variables hold the key
  });
  const test = useMutation({ mutationFn: testSecurityReviewSettings });
  const needsConsent = enabled && !agreedBefore;
  const canRun = own ? own.set_up && own.available : (settings.api_key_set && !remove) || key.trim() !== "";
  // Why it cannot be saved as it stands. A button that is only grey says nothing.
  const blocked = enabled && !canRun ? (own ? (own.set_up ? "notAllowed" : "notSetUp") : "noKey") : needsConsent && !agree ? "consent" : undefined;
  const points = own ? OWN_CONSENT_POINTS : CONSENT_POINTS;
  const consentText = own ? "ownConsent" : "consent";

  return (
    <form
      className="flex flex-col gap-4"
      data-testid="review-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({
          enabled,
          automatic,
          questions,
          model,
          language,
          daily_limit: Number(limit),
          ...(settings.provider !== undefined ? { provider } : {}),
          ...(remove ? { api_key: "" } : key.trim() ? { api_key: key.trim() } : {}),
          ...(needsConsent && agree ? { consent_version: consent.required_consent_version } : {}),
        });
      }}
    >
      <Section title={t("security.review.settings.title")} description={t("security.review.settings.description")}>
        {settings.own && (
          <fieldset className="flex flex-col gap-2 text-sm" data-testid="review-provider">
            <legend className="mb-1 font-medium">{t("security.review.settings.provider")}</legend>
            {(["api", "own"] as const).map((p) => (
              <label key={p} className="flex items-start gap-2">
                <input
                  type="radio"
                  name={`${id}-provider`}
                  className="mt-1"
                  checked={provider === p}
                  onChange={() => {
                    setProvider(p);
                    setAgree(false); // it was about the other text
                  }}
                />
                <span>
                  {t(`security.review.settings.providers.${p}`)} <span className="text-muted-foreground">{t(`security.review.settings.providers.${p}Hint`)}</span>
                </span>
              </label>
            ))}
          </fieldset>
        )}
        {own && <OwnReviewer own={own} saved={saved === "own" && settings.active} />}
        <label className="flex w-fit items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={enabled}
            onChange={(e) => {
              setEnabled(e.target.checked);
              if (e.target.checked) setRemove(false);
            }}
          />
          {t("security.review.settings.enabled")}
        </label>
        {needsConsent && (
          <div role="note" data-testid="review-consent" className="flex flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm">
            <p className="font-medium">{t(`security.review.${consentText}.title`)}</p>
            <ul className="list-disc space-y-1 pl-5">
              {points.map((p) => (
                <li key={p}>{translateOptional(`security.review.${consentText}.${p}`, p)}</li>
              ))}
              {own && (
                <li>
                  <a href={CLAUDE_TERMS} target="_blank" rel="noreferrer" className="font-medium text-primary underline">
                    {t("security.review.ownConsent.terms")}
                  </a>
                </li>
              )}
              {!own && settings.gateway && <li>{t("security.review.consent.gateway")}</li>}
            </ul>
            <label className="flex items-start gap-2 font-medium">
              <input type="checkbox" className="mt-1" checked={agree} onChange={(e) => setAgree(e.target.checked)} />
              {t(`security.review.${consentText}.agree`)}
            </label>
          </div>
        )}
        {agreedBefore && consent.consent_at && (
          <p className="text-xs text-muted-foreground">
            {t("security.review.consent.given", { email: consent.consent_email })} <DateTimeText value={consent.consent_at} />
          </p>
        )}
        <div className="flex flex-col gap-1">
          <label className="flex w-fit items-center gap-2 text-sm">
            <input type="checkbox" checked={automatic} onChange={(e) => setAutomatic(e.target.checked)} />
            {t("security.review.settings.automatic")}
          </label>
          <p className="text-xs text-muted-foreground">{t("security.review.settings.automaticHint")}</p>
        </div>
        {settings.questions !== undefined && (
          <div className="flex flex-col gap-1">
            <label className="flex w-fit items-center gap-2 text-sm">
              <input type="checkbox" checked={questions} onChange={(e) => setQuestions(e.target.checked)} />
              {t("security.review.settings.questions")}
            </label>
            <p className="text-xs text-muted-foreground">{t("security.review.settings.questionsHint")}</p>
          </div>
        )}
        <div className="grid gap-4 sm:grid-cols-2">
          {!own && (
            <div className="flex min-w-0 flex-col gap-1">
              <Field id={`${id}-key`} label={t("security.review.settings.key")} hint={t("security.review.settings.keyHint")}>
                <Input
                  id={`${id}-key`}
                  type="password"
                  autoComplete="new-password"
                  value={key}
                  disabled={remove || !settings.secrets_configured}
                  placeholder={settings.api_key_set ? t("security.review.settings.keyStored") : "sk-ant-…"}
                  onChange={(e) => setKey(e.target.value)}
                />
              </Field>
              {!settings.secrets_configured && <p className="text-xs text-warning-text">{t("security.review.settings.noSecretsKey")}</p>}
              {settings.api_key_unreadable && (
                <p role="alert" className="text-xs text-destructive-text">
                  {t("security.review.settings.keyUnreadable")}
                </p>
              )}
              {settings.api_key_set && (
                <>
                  <p className="text-xs text-muted-foreground" data-testid="review-key-stored">
                    {t("security.review.settings.keySetBy", { email: settings.api_key_set_by_email })} {settings.api_key_set_at && <DateTimeText value={settings.api_key_set_at} />}
                  </p>
                  <label className="flex items-center gap-2 text-sm">
                    <input
                      type="checkbox"
                      checked={remove}
                      onChange={(e) => {
                        setRemove(e.target.checked);
                        if (e.target.checked) setEnabled(false);
                      }}
                    />
                    {t("security.review.settings.keyRemove")}
                  </label>
                </>
              )}
            </div>
          )}
          {!own && (
            <Field id={`${id}-model`} label={t("security.review.settings.model")} hint={t("security.review.settings.modelHint")}>
              <NativeSelect id={`${id}-model`} value={model} onChange={(e) => setModel(e.target.value)}>
                {!settings.models.some((m) => m.id === model) && <option value={model}>{model}</option>}
                {settings.models.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </NativeSelect>
            </Field>
          )}
          <Field id={`${id}-limit`} label={t("security.review.settings.limit")} hint={t("security.review.settings.limitHint", { count: settings.used_today })}>
            <Input id={`${id}-limit`} type="number" required min={1} max={500} value={limit} onChange={(e) => setLimit(e.target.value)} />
          </Field>
          <Field id={`${id}-language`} label={t("security.review.settings.language")}>
            <NativeSelect id={`${id}-language`} value={language} onChange={(e) => setLanguage(e.target.value)}>
              {Object.entries(LANGUAGES).map(([code, name]) => (
                <option key={code} value={code}>
                  {name}
                </option>
              ))}
            </NativeSelect>
          </Field>
        </div>
      </Section>
      <div className="flex flex-wrap items-center gap-3">
        <WriteGuard>
          <Button type="submit" disabled={save.isPending || !!blocked} aria-describedby={blocked ? `${id}-blocked` : undefined}>
            {t("security.review.settings.save")}
          </Button>
        </WriteGuard>
        {!own && (
          <SecurityWrite>
            <Button type="button" variant="outline" disabled={test.isPending || !settings.api_key_set || remove || key !== ""} onClick={() => test.mutate()}>
              {t("security.review.settings.test")}
            </Button>
          </SecurityWrite>
        )}
        {blocked && (
          <p id={`${id}-blocked`} role="status" data-testid="review-blocked" className="text-sm text-warning-text">
            {t(`security.review.settings.blocked.${blocked}`)}
          </p>
        )}
        <FormError error={save.error ?? test.error} />
        {save.isSuccess && (
          <p role="status" className="text-sm text-success-text">
            {t("security.review.settings.saved")}
          </p>
        )}
      </div>
      {!own && <p className="text-xs text-muted-foreground">{t("security.review.settings.testHint")}</p>}
      {!own && test.data && (
        <p role="status" data-testid="review-test" className={test.data.ok ? "text-sm text-success-text" : "text-sm text-destructive-text [overflow-wrap:anywhere]"}>
          {test.data.ok
            ? t("security.review.settings.testOk", { model: test.data.model, seconds: (test.data.milliseconds / 1000).toFixed(1) })
            : [translateOptional(`security.review.errors.${test.data.error_code}`, test.data.error_code), test.data.error].filter(Boolean).join(" ")}
        </p>
      )}
    </form>
  );
}
