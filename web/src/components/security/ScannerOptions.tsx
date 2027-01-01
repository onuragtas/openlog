// What scanners take from the console instead of from their environment (docs/contracts/scanner.md §2, D-170). The environment wins, and the page
// says where it does. The GitHub token goes in and never comes out again.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { SECURITY_LISTS_KEY, updateSecurityScannerOptions, type SecurityScanner, type SecurityScannerOptions, type SecurityScannerOptionsInput } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

const SCANS = ["openvas", "nuclei", "trivy", "domain", "github", "discovery"] as const;

type Scanners = NonNullable<SecurityScanner["scanners"]>;

/** Says which scanners have a setting from their environment, because changing it here does nothing for them. */
function FromEnvironment({ scanners, name }: { scanners: Scanners; name: string }) {
  const { t } = useTranslation();
  const list = scanners.filter((s) => s.environment && name in s.environment);
  if (list.length === 0) return null;
  return (
    <ul className="text-xs text-warning-text" data-testid={`from-environment-${name}`}>
      {list.map((s) => (
        <li key={s.instance} className="[overflow-wrap:anywhere]">
          {s.environment![name] ? t("security.scanner.options.environmentValue", { name: s.instance, value: s.environment![name] }) : t("security.scanner.options.environment", { name: s.instance })}
        </li>
      ))}
    </ul>
  );
}

export function ScannerOptions({ options, scanners }: { options: SecurityScannerOptions; scanners: Scanners }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [off, setOff] = useState<readonly string[]>(options.disabled_scans);
  const [rate, setRate] = useState(String(options.nuclei_rate));
  const [updates, setUpdates] = useState(options.nuclei_updates ?? true);
  const [certificates, setCertificates] = useState(options.ct_url !== "off");
  const [ctUrl, setCtUrl] = useState(options.ct_url === "off" ? "" : options.ct_url);
  const [githubUrl, setGithubUrl] = useState(options.github.api_url);
  const [token, setToken] = useState("");
  const [remove, setRemove] = useState(false);
  const save = useMutation({
    mutationFn: (input: SecurityScannerOptionsInput) => updateSecurityScannerOptions(input),
    onSuccess: () => {
      setToken("");
      setRemove(false);
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
    gcTime: 0, // the variables hold the token
  });
  const engine = (scan: string) => scanners.some((s) => s.engines.some((e) => e.scan === scan));
  const moved = options.github.token_set && githubUrl.trim().replace(/\/+$/, "") !== options.github.api_url && !token && !remove;

  return (
    <form
      className="flex flex-col gap-4"
      data-testid="scanner-options"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({
          disabled_scans: SCANS.filter((s) => off.includes(s)),
          nuclei_rate: Number(rate),
          nuclei_updates: updates,
          ct_url: certificates ? ctUrl.trim() : "off",
          github_api_url: githubUrl.trim(),
          ...(remove ? { github_token: "" } : token.trim() ? { github_token: token.trim() } : {}),
        });
      }}
    >
      <Section title={t("security.scanner.options.title")} description={t("security.scanner.options.description")}>
        <div role="group" aria-label={t("security.scanner.options.scans")} className="flex flex-col gap-2">
          {SCANS.map((s) => (
            <label key={s} className="flex items-start gap-2 text-sm">
              <input type="checkbox" className="mt-1" checked={!off.includes(s)} onChange={(e) => setOff(e.target.checked ? off.filter((x) => x !== s) : [...off, s])} />
              <span>
                {t(`security.scanner.scans.${s}`)}{" "}
                {s === "openvas" && scanners.length > 0 && !engine(s) && <span className="text-muted-foreground">{t("security.scanner.options.noEngine")}</span>}
              </span>
            </label>
          ))}
          <FromEnvironment scanners={scanners} name="scans" />
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="flex flex-col gap-1">
            <Field id={`${id}-rate`} label={t("security.scanner.options.rate")} hint={t("security.scanner.options.rateHint")}>
              <Input id={`${id}-rate`} type="number" required min={1} max={500} value={rate} onChange={(e) => setRate(e.target.value)} />
            </Field>
            <FromEnvironment scanners={scanners} name="nuclei_rate" />
            {options.nuclei_updates !== undefined && (
              <label className="flex items-start gap-2 text-sm">
                <input type="checkbox" className="mt-1" checked={updates} onChange={(e) => setUpdates(e.target.checked)} />
                <span>{t("security.scanner.options.templateUpdates")}</span>
              </label>
            )}
            <FromEnvironment scanners={scanners} name="nuclei_templates_url" />
          </div>
          <div className="flex flex-col gap-1">
            <Field id={`${id}-ct`} label={t("security.scanner.options.ct")} hint={t("security.scanner.options.ctHint")}>
              <Input id={`${id}-ct`} type="url" value={ctUrl} disabled={!certificates} placeholder="https://crt.sh" onChange={(e) => setCtUrl(e.target.value)} />
            </Field>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={certificates} onChange={(e) => setCertificates(e.target.checked)} />
              {t("security.scanner.options.certificates")}
            </label>
            <FromEnvironment scanners={scanners} name="ct_url" />
          </div>
          <div className="flex flex-col gap-1">
            <Field id={`${id}-token`} label={t("security.scanner.options.token")} hint={t("security.scanner.options.tokenHint")}>
              <Input
                id={`${id}-token`}
                type="password"
                autoComplete="new-password"
                value={token}
                disabled={remove || !options.secrets_configured}
                placeholder={options.github.token_set ? t("security.scanner.options.tokenStored") : "github_pat_…"}
                onChange={(e) => setToken(e.target.value)}
              />
            </Field>
            {!options.secrets_configured && <p className="text-xs text-warning-text">{t("security.scanner.options.noSecretsKey")}</p>}
            {options.github.token_unreadable && (
              <p role="alert" className="text-xs text-destructive-text">
                {t("security.scanner.options.tokenUnreadable")}
              </p>
            )}
            {options.github.token_set && (
              <>
                <p className="text-xs text-muted-foreground" data-testid="token-stored">
                  {t("security.scanner.options.tokenSetBy", { email: options.github.token_set_by_email })} {options.github.token_set_at && <DateTimeText value={options.github.token_set_at} />}
                </p>
                <label className="flex items-center gap-2 text-sm">
                  <input type="checkbox" checked={remove} onChange={(e) => setRemove(e.target.checked)} />
                  {t("security.scanner.options.tokenRemove")}
                </label>
              </>
            )}
            <FromEnvironment scanners={scanners} name="github_token" />
          </div>
          <div className="flex flex-col gap-1">
            <Field
              id={`${id}-github`}
              label={t("security.scanner.options.githubUrl")}
              hint={t("security.scanner.options.githubUrlHint")}
              error={moved ? t("security.scanner.options.tokenMoved", { url: options.github.api_url }) : undefined}
            >
              <Input id={`${id}-github`} type="url" value={githubUrl} placeholder="https://api.github.com" onChange={(e) => setGithubUrl(e.target.value)} />
            </Field>
            <FromEnvironment scanners={scanners} name="github_api_url" />
          </div>
        </div>
      </Section>
      <div className="flex flex-wrap items-center gap-3">
        <WriteGuard>
          <Button type="submit" disabled={save.isPending || moved}>
            {t("security.scanner.options.save")}
          </Button>
        </WriteGuard>
        <FormError error={save.error} />
        {save.isSuccess && (
          <p role="status" className="text-sm text-success-text">
            {t("security.scanner.options.saved")}
          </p>
        )}
      </div>
    </form>
  );
}
