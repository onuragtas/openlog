// Known vulnerabilities in the libraries of applications (docs/contracts/apm.md §14, D-164): over all services, or of one. Names and
// versions are what an agent sent, so they are text. Router-free: the page passes the callback.
import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { serviceVulnerabilitiesQuery, type ServiceVuln, type ServiceVulnSort, type VulnSeverity } from "@/api/vulnerabilities";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SortableHead, Table, TableBody, TableCell, TableHeader, TableRow } from "@/components/ui/table";
import { useListState } from "@/lib/list";
import { advisoryLabel, formatEpss, formatScore, osvLink, SEVERITIES, severityBadgeVariant, totalCount, upgradeText } from "@/lib/vulnerabilities";

export interface AppVulnerabilitiesProps {
  /** One service; every service without it. */
  scope?: { service: string; namespace?: string; environment?: string };
  onOpenService?: (v: ServiceVuln) => void;
}

function AppPriority({ v }: { v: ServiceVuln }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-wrap gap-1">
      <Badge variant={v.exploited === "yes" ? "destructive" : v.exploited === "no" ? "muted" : "outline"} title={v.exploited_since ? t("vulnerabilities.priority.since", { date: v.exploited_since }) : undefined}>
        {t(`vulnerabilities.priority.exploited.${v.exploited}`)}
      </Badge>
      {v.ransomware && <Badge variant="destructive">{t("vulnerabilities.priority.ransomware")}</Badge>}
      <Badge variant={v.loaded === "yes" ? "warning" : "outline"}>{t(v.loaded === "yes" ? "vulnerabilities.apps.loaded" : "vulnerabilities.apps.installed")}</Badge>
    </div>
  );
}

export function AppVulnerabilities({ scope, onOpenService }: AppVulnerabilitiesProps) {
  const { t } = useTranslation();
  const [severity, setSeverity] = useState<VulnSeverity | undefined>();
  const list = useListState<ServiceVulnSort>("priority", "asc", 50, "AppVulnerabilities");
  const { toFirstPage } = list;
  useEffect(toFirstPage, [severity, toFirstPage]);
  const q = useQuery(serviceVulnerabilitiesQuery({ ...scope, severity }, list.state));
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const findings = q.data.findings;
  const counts = q.data.severity_counts as Record<string, number>;
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <Button type="button" variant={severity ? "outline" : "default"} size="sm" onClick={() => setSeverity(undefined)}>
          {t("vulnerabilities.filters.all", { count: totalCount(counts) })}
        </Button>
        {SEVERITIES.map((s) => (
          <Button key={s} type="button" variant={severity === s ? "default" : "outline"} size="sm" onClick={() => setSeverity(s)}>
            {t(`vulnerabilities.severity.${s}`)}
            <span className="ml-1 font-mono tabular-nums">{counts[s] ?? 0}</span>
          </Button>
        ))}
      </div>
      <p className="text-xs text-muted-foreground">{t("vulnerabilities.apps.hint")}</p>
      <div className="rounded-xl border bg-card">
        {findings.length === 0 && list.state.offset === 0 ? (
          <EmptyState>
            <p>{t("vulnerabilities.apps.empty")}</p>
            <p className="mt-1 text-xs">{t("vulnerabilities.apps.emptyHint")}</p>
          </EmptyState>
        ) : (
          <>
            <Table mobile="stack" data-testid="app-vulnerabilities">
              <TableHeader>
                <TableRow>
                  <SortableHead column="package" defaultDir="asc" {...list.head}>{t("vulnerabilities.apps.library")}</SortableHead>
                  <SortableHead column="priority" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.priority")}</SortableHead>
                  <SortableHead column="severity" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.severity")}</SortableHead>
                  <SortableHead column="score" className="text-right" {...list.head}>{t("vulnerabilities.columns.score")}</SortableHead>
                  <SortableHead column="epss" className="text-right" {...list.head}>{t("vulnerabilities.columns.epss")}</SortableHead>
                  {!scope && <SortableHead column="service" defaultDir="asc" {...list.head}>{t("vulnerabilities.apps.service")}</SortableHead>}
                </TableRow>
              </TableHeader>
              <TableBody>
                {findings.map((v) => (
                  <TableRow key={`${v.service}/${v.namespace}/${v.environment}/${v.ecosystem}/${v.package}/${v.vuln_id}`} data-testid="app-vulnerability-row">
                    <TableCell className="max-w-96 whitespace-normal">
                      <p className="font-mono text-xs [overflow-wrap:anywhere]">
                        <span className="font-medium">{v.package}</span> {upgradeText({ version: v.versions.join(", "), fixed_in: v.fixed_in })}
                      </p>
                      <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                        <a href={osvLink(v.vuln_id)} target="_blank" rel="noopener noreferrer" className="underline underline-offset-2">
                          {advisoryLabel(v)}
                        </a>{" "}
                        {v.summary}
                      </p>
                      {!v.fixed_in && <p className="text-xs text-warning-text">{t("vulnerabilities.apps.noFix")}</p>}
                    </TableCell>
                    <TableCell className="whitespace-normal">
                      <AppPriority v={v} />
                    </TableCell>
                    <TableCell className="max-md:w-auto">
                      <Badge variant={severityBadgeVariant(v.severity)}>{t(`vulnerabilities.severity.${v.severity}`)}</Badge>
                    </TableCell>
                    <TableCell label={t("vulnerabilities.columns.score")} className="text-right font-mono tabular-nums">{formatScore(v.score)}</TableCell>
                    <TableCell label={t("vulnerabilities.columns.epss")} className="text-right font-mono tabular-nums">{formatEpss(v.epss)}</TableCell>
                    {!scope && (
                      <TableCell label={t("vulnerabilities.apps.service")}>
                        <button type="button" className="text-left text-sm hover:underline" onClick={() => onOpenService?.(v)}>
                          {v.service}
                        </button>
                        <p className="text-xs text-muted-foreground">{[v.namespace, v.environment].filter(Boolean).join(" · ")}</p>
                      </TableCell>
                    )}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <ListPager list={list} count={findings.length} hasMore={q.data.has_more} />
          </>
        )}
      </div>
    </div>
  );
}
