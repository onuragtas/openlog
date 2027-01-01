// Pure helpers for the Vulnerabilities screens (docs/contracts/api.md "Vulnerabilities", D-142).
import type { VulnFinding, VulnGroup, VulnSeverity } from "@/api/vulnerabilities";
import { formatPercent } from "@/lib/format";

/** Severities in the order the screens show them: most serious first. */
export const SEVERITIES: VulnSeverity[] = ["critical", "high", "medium", "low", "none"];

export function severityBadgeVariant(severity: string): "destructive" | "warning" | "muted" | "outline" {
  switch (severity) {
    case "critical":
    case "high":
      return "destructive";
    case "medium":
      return "warning";
    case "low":
      return "muted";
    default:
      return "outline";
  }
}

export function severityRank(severity: string): number {
  const i = SEVERITIES.indexOf(severity as VulnSeverity);
  return i < 0 ? SEVERITIES.length : i;
}

/** The CVSS score as it is usually written ("9.8"); "–" when the feed carries none. */
export function formatScore(score: number | null | undefined): string {
  if (score === null || score === undefined || !Number.isFinite(score) || score <= 0) return "–";
  return score.toFixed(1);
}

/** An EPSS score as the probability it is ("97.1%"); "–" without one, which is not 0%. */
export function formatEpss(epss: number | null | undefined): string {
  if (epss === null || epss === undefined || !Number.isFinite(epss)) return "–";
  if (epss > 0 && epss < 0.001) return `<${formatPercent(0.001, undefined, 1)}`;
  return formatPercent(epss, undefined, { min: 1, max: 1 });
}

/** The advisory's own id and the CVE it is known by, without repeating one that is both. */
export function advisoryLabel(v: Pick<VulnGroup, "vuln_id" | "cve">): string {
  return !v.cve || v.cve === v.vuln_id ? v.vuln_id : `${v.vuln_id} · ${v.cve}`;
}

/** The page of an advisory at osv.dev, where the catalog comes from. */
export function osvLink(id: string): string {
  return `https://osv.dev/vulnerability/${encodeURIComponent(id)}`;
}

/** "1.2.3-4 → 1.2.3-5", or the installed version alone when there is nothing this host could install. */
export function upgradeText(f: Pick<VulnFinding, "version" | "fixed_in">): string {
  return f.fixed_in ? `${f.version} → ${f.fixed_in}` : f.version;
}

/** The installed packages of a finding, when they say more than the source package they were built from. */
export function builtPackages(f: Pick<VulnFinding, "package" | "packages">): string {
  const list = f.packages ?? [];
  return list.length === 0 || (list.length === 1 && list[0] === f.package) ? "" : packagesText(list, 4);
}

/** The packages of a group, joined for the list cell; long lists are cut with a count. */
export function packagesText(packages: readonly string[], max = 3): string {
  if (packages.length <= max) return packages.join(", ");
  return `${packages.slice(0, max).join(", ")} +${packages.length - max}`;
}

/** Why an update leaves a host as it is, for the label of a finding or a host; undefined when nothing is known to be in the way. */
export function blockedOf(x: Pick<VulnFinding, "blocked">): "held" | "not_offered" | "others_fixed" | "dropped" | undefined {
  const b = x.blocked;
  return b === "held" || b === "not_offered" || b === "others_fixed" || b === "dropped" ? b : undefined;
}

/** Whether a finding still has no fixed version, which is the one a person cannot act on by upgrading. */
export function withoutFix(findings: readonly VulnFinding[]): VulnFinding[] {
  return findings.filter((f) => !f.fixed_in);
}

/** The total of the severity counters, for the "N findings" line. */
export function totalCount(counts: Record<string, number> | undefined): number {
  return Object.values(counts ?? {}).reduce((sum, n) => sum + n, 0);
}
