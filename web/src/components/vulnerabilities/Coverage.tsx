// How much of the hosts could be checked (api.md "Vulnerabilities", D-165). An empty list of findings is good news only for a
// host that is covered, so whatever shows such a list shows this next to it.
import { useTranslation } from "react-i18next";
import type { VulnCoverage, VulnCoverageSummary, VulnFinding } from "@/api/vulnerabilities";
import { blockedOf, builtPackages, upgradeText } from "@/lib/vulnerabilities";

const BOX = "rounded-lg border border-warning-border bg-warning-bg px-3 py-2 text-xs text-warning-text";

/** One host's: nothing when it is covered, or when the server is older than the question. */
export function HostCoverage({ coverage }: { coverage: VulnCoverage | undefined }) {
  const { t } = useTranslation();
  if (!coverage) return null;
  if (coverage.status === "covered") {
    return coverage.fixed_only ? <p className="text-xs text-muted-foreground">{t("vulnerabilities.coverage.fixedOnly", { release: coverage.release })}</p> : null;
  }
  return (
    <p className={BOX} data-testid="vuln-coverage">
      <strong>{t(`vulnerabilities.coverage.${coverage.status}`)}</strong>{" "}
      {coverage.reason && t(`vulnerabilities.coverage.reasons.${coverage.reason}`, { os: coverage.os_name || "–", release: coverage.release || "–" })}
    </p>
  );
}

/** The organization's: how many hosts the list below says nothing, or not everything, about. */
export function CoverageSummary({ coverage }: { coverage: VulnCoverageSummary | undefined }) {
  const { t } = useTranslation();
  if (!coverage || coverage.partial + coverage.not_covered === 0) return null;
  return (
    <details className={BOX} data-testid="vuln-coverage-summary">
      <summary className="cursor-pointer font-medium">
        {t("vulnerabilities.coverage.summary", { not: coverage.not_covered, partial: coverage.partial, all: coverage.covered + coverage.partial + coverage.not_covered })}
      </summary>
      <ul className="mt-2 flex list-disc flex-col gap-1 pl-4">
        {coverage.gaps.map((g) => (
          <li key={`${g.status}/${g.reason}/${g.release}/${g.os_name}`}>
            {t("vulnerabilities.coverage.hosts", { count: g.hosts })} · {g.os_name || t("vulnerabilities.coverage.unnamed")} · {t(`vulnerabilities.coverage.${g.status}`)}{" "}
            {g.reason && t(`vulnerabilities.coverage.reasons.${g.reason}`, { os: g.os_name || "–", release: g.release || "–" })}
          </li>
        ))}
      </ul>
    </details>
  );
}

/** The installed version and the way out of it. Never an arrow to a version this host's repositories do not have. */
export function FixCell({ finding: f }: { finding: VulnFinding }) {
  const { t } = useTranslation();
  const state = f.fix_state;
  const blocked = blockedOf(f);
  return (
    <>
      {blocked === "dropped" ? f.version : upgradeText(f)}
      {blocked && (
        <p className="font-sans text-warning-text">{blocked === "not_offered" && f.offered ? t("vulnerabilities.blocked.not_offered_version", { version: f.offered }) : t(`vulnerabilities.blocked.${blocked}`)}</p>
      )}
      {state === "subscription" && <p className="font-sans text-warning-text">{t("vulnerabilities.fix.subscription", { name: f.subscription ?? "", version: f.subscription_fix ?? "" })}</p>}
      {(state === "wont_fix" || state === "none") && <p className="font-sans text-muted-foreground">{t(`vulnerabilities.fix.${state}`)}</p>}
    </>
  );
}

/** The source package, and below it what of it is installed. */
export function PackageCell({ finding: f }: { finding: VulnFinding }) {
  const built = builtPackages(f);
  return (
    <>
      {f.package}
      {built && <p className="break-all text-muted-foreground">{built}</p>}
    </>
  );
}
