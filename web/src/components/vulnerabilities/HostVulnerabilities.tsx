// The open findings of one host, shown as a tab of the host screen (D-142).
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { hostVulnerabilitiesQuery, type VulnFindingSort } from "@/api/vulnerabilities";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { SortableHead, Table, TableBody, TableCell, TableHeader, TableRow } from "@/components/ui/table";
import { openInApp } from "@/lib/links";
import { useListState } from "@/lib/list";
import { advisoryLabel, formatEpss, formatScore, severityBadgeVariant } from "@/lib/vulnerabilities";
import { FixCell, HostCoverage, PackageCell } from "./Coverage";
import { PriorityBadges, PriorityHint } from "./Priority";

export function HostVulnerabilities({ hostId, onOpen }: { hostId: string; onOpen?: (vulnId: string) => void }) {
  const { t } = useTranslation();
  const list = useListState<VulnFindingSort>("priority", "asc", 50, "HostVulnerabilities");
  const q = useQuery(hostVulnerabilitiesQuery(hostId, list.state));

  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const findings = q.data.findings;
  if (findings.length === 0 && list.state.offset === 0) {
    const coverage = q.data.coverage;
    // Nothing found and nobody looked are different answers. A server older than the coverage cannot tell them apart.
    if (coverage?.status === "not_covered") return <HostCoverage coverage={coverage} />;
    return (
      <div className="flex flex-col gap-3">
        <HostCoverage coverage={coverage} />
        <EmptyState>
          <p>{t("vulnerabilities.host.empty")}</p>
          {coverage?.status !== "partial" && <p className="mt-1 text-xs">{t("vulnerabilities.host.emptyHint")}</p>}
        </EmptyState>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      <HostCoverage coverage={q.data.coverage} />
      <PriorityHint />
      <div className="rounded-xl border bg-card">
        <Table mobile="stack" data-testid="host-vulnerabilities">
          <TableHeader>
            <TableRow>
              <SortableHead column="advisory" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.advisory")}</SortableHead>
              <SortableHead column="priority" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.priority")}</SortableHead>
              <SortableHead column="severity" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.severity")}</SortableHead>
              <SortableHead column="score" className="text-right" {...list.head}>{t("vulnerabilities.columns.score")}</SortableHead>
              <SortableHead column="epss" className="text-right" {...list.head}>{t("vulnerabilities.columns.epss")}</SortableHead>
              <SortableHead column="package" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.package")}</SortableHead>
              <SortableHead column="version" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.upgrade")}</SortableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {findings.map((f) => (
              <TableRow key={`${f.vuln_id}/${f.package}`}>
                <TableCell className="max-w-80">
                  <a href={`/vulnerabilities/${encodeURIComponent(f.vuln_id)}`} className="block truncate font-medium hover:underline" onClick={(e) => openInApp(e, () => onOpen?.(f.vuln_id))}>
                    {advisoryLabel(f)}
                  </a>
                  {f.summary && <p className="truncate text-xs text-muted-foreground">{f.summary}</p>}
                </TableCell>
                <TableCell className="whitespace-normal">
                  <PriorityBadges facts={f} />
                  {f.evidence && <p className="mt-1 font-mono text-xs break-all text-muted-foreground">{f.evidence}</p>}
                </TableCell>
                <TableCell className="max-md:w-auto">
                  <Badge variant={severityBadgeVariant(f.severity)}>{t(`vulnerabilities.severity.${f.severity}`)}</Badge>
                </TableCell>
                <TableCell label={t("vulnerabilities.columns.score")} className="text-right font-mono tabular-nums">
                  {formatScore(f.score)}
                </TableCell>
                <TableCell label={t("vulnerabilities.columns.epss")} className="text-right font-mono tabular-nums">
                  {formatEpss(f.epss)}
                </TableCell>
                <TableCell label={t("vulnerabilities.columns.package")} className="font-mono text-xs">
                  <PackageCell finding={f} />
                </TableCell>
                <TableCell label={t("vulnerabilities.columns.upgrade")} className="font-mono text-xs">
                  <FixCell finding={f} />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <ListPager list={list} count={findings.length} hasMore={q.data.has_more ?? false} />
      </div>
    </div>
  );
}
