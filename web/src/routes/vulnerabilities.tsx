// Vulnerability screens (/vulnerabilities, /vulnerabilities/$vulnId): the fleet's open findings as work to do, by
// advisory, and one advisory's hosts (docs/contracts/api.md "Vulnerabilities", D-142, D-167).
import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { useTranslation } from "react-i18next";
import { vulnerabilityWorkQuery, type VulnSeverity } from "@/api/vulnerabilities";
import { PageHeader } from "@/components/AppShell";
import { AppVulnerabilities } from "@/components/vulnerabilities/AppVulnerabilities";
import { VulnerabilitiesList } from "@/components/vulnerabilities/VulnerabilitiesList";
import { VulnerabilityDetail } from "@/components/vulnerabilities/VulnerabilityDetail";
import { isWorkMissing, VulnerabilityWork } from "@/components/vulnerabilities/VulnerabilityWork";
import { Button } from "@/components/ui/button";

const listRoute = getRouteApi("/app/vulnerabilities");
const detailRoute = getRouteApi("/app/vulnerabilities/$vulnId");

export function VulnerabilitiesPage() {
  const { t } = useTranslation();
  const search = listRoute.useSearch();
  const navigate = useNavigate({ from: "/vulnerabilities" });

  const onOpen = (vulnId: string) => void navigate({ to: "/vulnerabilities/$vulnId", params: { vulnId } });
  // The same query as the list's: a server older than the work list has only the CVEs to show.
  const work = useQuery({ ...vulnerabilityWorkQuery(undefined, { limit: 50, offset: 0 }), enabled: search.of === undefined });
  const of = search.of ?? (isWorkMissing(work.error) ? "cves" : undefined);

  return (
    <div className="flex flex-col gap-4">
      <PageHeader title={t("vulnerabilities.title")} subtitle={t("vulnerabilities.subtitle")} />
      <div role="group" aria-label={t("vulnerabilities.of.label")} className="flex flex-wrap gap-2">
        {([undefined, "cves", "apps"] as const).map((v) => (
          <Button key={v ?? "work"} type="button" size="sm" variant={of === v ? "secondary" : "outline"} aria-pressed={of === v} onClick={() => void navigate({ search: (prev) => ({ ...prev, of: v, severity: undefined, q: undefined, work: undefined }), replace: true })}>
            {t(`vulnerabilities.of.${v ?? "work"}`)}
          </Button>
        ))}
      </div>
      {of === "apps" ? (
        <AppVulnerabilities onOpenService={(v) => void navigate({ to: "/apm/services/$service", params: { service: v.service }, search: { ns: v.namespace || undefined, env: v.environment || undefined, tab: "libraries" } as never })} />
      ) : of === "cves" ? (
        <VulnerabilitiesList
          severity={search.severity}
          onSeverity={(severity) => void navigate({ search: (prev) => ({ ...prev, of: "cves", severity }), replace: true })}
          q={search.q}
          onQ={(q) => void navigate({ search: (prev) => ({ ...prev, of: "cves", q }), replace: true })}
          onOpen={(group) => onOpen(group.vuln_id)}
        />
      ) : (
        <VulnerabilityWork
          open={search.work}
          onToggle={(id) => void navigate({ search: (prev) => ({ ...prev, work: id }), replace: true })}
          onOpenHost={(hostId) => void navigate({ to: "/hosts/$hostId", params: { hostId } })}
          onOpenVuln={onOpen}
          onAllVulns={(q) => void navigate({ search: (prev) => ({ ...prev, of: "cves", q, work: undefined }) })}
        />
      )}
    </div>
  );
}

export function VulnerabilityDetailPage() {
  const { t } = useTranslation();
  const { vulnId } = detailRoute.useParams();
  const navigate = useNavigate();

  return (
    <div className="flex flex-col gap-3">
      <Button asChild variant="ghost" size="sm" className="w-fit px-0 text-muted-foreground hover:text-foreground">
        <Link to="/vulnerabilities" search={(prev) => ({ range: prev.range, from: prev.from, to: prev.to })}>
          <ArrowLeft className="size-4" aria-hidden="true" />
          {t("vulnerabilities.detail.back")}
        </Link>
      </Button>
      <VulnerabilityDetail id={vulnId} onOpenHost={(hostId) => void navigate({ to: "/hosts/$hostId", params: { hostId } })} />
    </div>
  );
}

/** The severity filter of the list route. */
export function parseSeverity(v: unknown): VulnSeverity | undefined {
  const value = String(v ?? "");
  return (["critical", "high", "medium", "low", "none"] as const).includes(value as VulnSeverity) ? (value as VulnSeverity) : undefined;
}
