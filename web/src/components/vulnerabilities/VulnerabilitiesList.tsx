// The fleet's open vulnerability findings, grouped by advisory (docs/contracts/api.md "Vulnerabilities",
// D-142). Router-free: the page passes the callbacks.
import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import type { VulnGroup, VulnSeverity } from "@/api/vulnerabilities";
import { vulnerabilitiesQuery, vulnerabilityCatalogQuery, type VulnSort } from "@/api/vulnerabilities";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { openInApp } from "@/lib/links";
import { useListState } from "@/lib/list";
import { advisoryLabel, formatEpss, formatScore, packagesText, SEVERITIES, severityBadgeVariant, totalCount } from "@/lib/vulnerabilities";
import { CoverageSummary } from "./Coverage";
import { FeedStatus, PriorityBadges, PriorityHint } from "./Priority";

export interface VulnerabilitiesListProps {
  severity?: VulnSeverity;
  onSeverity?: (severity: VulnSeverity | undefined) => void;
  /** part of the package, the advisory or the CVE */
  q?: string;
  onQ?: (q: string | undefined) => void;
  onOpen: (group: VulnGroup) => void;
}

export function VulnerabilitiesList({ severity, onSeverity, q: text, onQ, onOpen }: VulnerabilitiesListProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const list = useListState<VulnSort>("priority", "asc", 50, "VulnerabilitiesList");
  const q = useQuery(vulnerabilitiesQuery(severity, list.state, text));
  const { toFirstPage } = list;
  // Another filter is another list, so page three of this one means nothing there.
  useEffect(toFirstPage, [severity, text, toFirstPage]);
  // The catalog status is what tells "nothing is vulnerable" apart from "the feed never synced"; a server
  // that does not offer it (static auth mode) simply shows neither.
  const catalog = useQuery({ ...vulnerabilityCatalogQuery(), throwOnError: false });

  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const groups = q.data.vulnerabilities;
  const counts = q.data.severity_counts as Record<string, number>;
  const synced = catalog.data?.last_synced_at ?? null;

  return (
    <div className="flex flex-col gap-3">
      {/* The severity counters double as the filter: the number a person looks at is the thing they click. */}
      <div className="flex flex-wrap items-center gap-2">
        <Button type="button" variant={severity ? "outline" : "default"} size="sm" onClick={() => onSeverity?.(undefined)}>
          {t("vulnerabilities.filters.all", { count: totalCount(counts) })}
        </Button>
        {SEVERITIES.map((s) => (
          <Button key={s} type="button" variant={severity === s ? "default" : "outline"} size="sm" onClick={() => onSeverity?.(s)}>
            {t(`vulnerabilities.severity.${s}`)}
            <span className="ml-1 font-mono tabular-nums">{counts[s] ?? 0}</span>
          </Button>
        ))}
        <span className="ml-auto text-xs text-muted-foreground">
          {synced ? t("vulnerabilities.synced", { at: new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(Date.parse(synced)) }) : t("vulnerabilities.neverSynced")}
        </span>
      </div>

      {onQ && (
        <form
          role="search"
          className="flex max-w-md gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            onQ(String(new FormData(e.currentTarget).get("q") ?? "").trim() || undefined);
          }}
        >
          <Input key={text} name="q" type="search" defaultValue={text} aria-label={t("vulnerabilities.filters.search")} placeholder={t("vulnerabilities.filters.search")} />
          <Button type="submit" variant="outline">{t("vulnerabilities.filters.searchButton")}</Button>
        </form>
      )}
      <CoverageSummary coverage={q.data.coverage} />
      <PriorityHint />
      <FeedStatus feeds={catalog.data?.feeds} />

      <div className="rounded-xl border bg-card">
        {groups.length === 0 && list.state.offset === 0 && (text || severity) ? (
          <EmptyState>{t("vulnerabilities.emptyFiltered")}</EmptyState>
        ) : groups.length === 0 && list.state.offset === 0 ? (
          <EmptyState>
            <p>{synced ? t("vulnerabilities.empty") : t("vulnerabilities.emptyNoFeed")}</p>
            <p className="mt-1 text-xs">{synced ? (q.data.coverage && q.data.coverage.partial + q.data.coverage.not_covered > 0 ? t("vulnerabilities.coverage.emptyHint") : t("vulnerabilities.emptyHint")) : t("vulnerabilities.emptyNoFeedHint")}</p>
          </EmptyState>
        ) : (
          <>
            <Table mobile="stack" data-testid="vulnerabilities-list">
              <TableHeader>
                <TableRow>
                  <SortableHead column="advisory" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.advisory")}</SortableHead>
                  <SortableHead column="priority" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.priority")}</SortableHead>
                  <SortableHead column="severity" defaultDir="asc" {...list.head}>{t("vulnerabilities.columns.severity")}</SortableHead>
                  <SortableHead column="score" className="text-right" {...list.head}>{t("vulnerabilities.columns.score")}</SortableHead>
                  <SortableHead column="epss" className="text-right" {...list.head}>{t("vulnerabilities.columns.epss")}</SortableHead>
                  <SortableHead column="hosts" className="text-right" {...list.head}>{t("vulnerabilities.columns.hosts")}</SortableHead>
                  <TableHead>{t("vulnerabilities.columns.packages")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {groups.map((g) => (
                  <TableRow key={g.vuln_id} className="cursor-pointer" data-testid="vulnerability-row" onClick={(e) => openInApp(e, () => onOpen(g))}>
                    <TableCell className="max-w-96">
                      {/* A real address, so it opens in a new tab and can be copied. */}
                      <a href={`/vulnerabilities/${encodeURIComponent(g.vuln_id)}`} className="block truncate font-medium hover:underline" onClick={(e) => openInApp(e, () => onOpen(g))}>
                        {advisoryLabel(g)}
                      </a>
                      {g.summary && <p className="truncate text-xs text-muted-foreground">{g.summary}</p>}
                    </TableCell>
                    <TableCell className="whitespace-normal">
                      <PriorityBadges facts={g} />
                    </TableCell>
                    <TableCell className="max-md:w-auto">
                      <Badge variant={severityBadgeVariant(g.severity)}>{t(`vulnerabilities.severity.${g.severity}`)}</Badge>
                    </TableCell>
                    <TableCell label={t("vulnerabilities.columns.score")} className="text-right font-mono tabular-nums">
                      {formatScore(g.score)}
                    </TableCell>
                    <TableCell label={t("vulnerabilities.columns.epss")} className="text-right font-mono tabular-nums">
                      {formatEpss(g.epss)}
                    </TableCell>
                    <TableCell label={t("vulnerabilities.columns.hosts")} className="text-right font-mono tabular-nums">
                      {g.hosts}
                      {(g.running_hosts ?? 0) > 0 && <p className="font-sans text-xs text-muted-foreground">{t("vulnerabilities.priority.hosts", { running: g.running_hosts ?? 0, exposed: g.exposed_hosts ?? 0 })}</p>}
                    </TableCell>
                    <TableCell label={t("vulnerabilities.columns.packages")} className="max-w-72 truncate font-mono text-xs">
                      {packagesText(g.packages)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <ListPager list={list} count={groups.length} hasMore={q.data.has_more ?? false} />
          </>
        )}
      </div>
    </div>
  );
}
