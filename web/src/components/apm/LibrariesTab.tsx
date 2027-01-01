// The Libraries tab of a service (docs/contracts/apm.md §14, D-164): what is known to be wrong with its libraries, and the libraries.
import { useQuery } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { servicePackagesQuery, type ServicePackageReport, type ServicePackageSort } from "@/api/vulnerabilities";
import type { ServiceScope } from "@/lib/apm";
import { ListPager } from "@/components/ListPager";
import { parseApiTime } from "@/components/settings/time";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { AppVulnerabilities } from "@/components/vulnerabilities/AppVulnerabilities";
import { formatDateTime, formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { severityBadgeVariant } from "@/lib/vulnerabilities";

/** Where the list comes from, and what it does not have. */
function Reports({ reports }: { reports: ServicePackageReport[] }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const unmatched = [...new Set(reports.filter((r) => !r.matched).map((r) => r.ecosystem))];
  return (
    <div className="flex flex-col gap-1 text-xs text-muted-foreground">
      <details>
        <summary className="cursor-pointer">{t("apm.libraries.reports", { count: reports.length })}</summary>
        <ul className="mt-1 flex flex-col gap-1 border-l pl-3">
          {reports.map((r) => (
            <li key={`${r.host_id}/${r.environment}/${r.ecosystem}`} className="[overflow-wrap:anywhere]">
              {formatDateTime(parseApiTime(r.reported_at), locale)} · {r.host_id || t("apm.libraries.unknownHost")} · {r.runtime || r.ecosystem}
              {r.service_version && ` · ${r.service_version}`} · {t("apm.libraries.count", { count: r.packages, n: formatNumber(r.packages, locale) })}
            </li>
          ))}
        </ul>
      </details>
      {reports.some((r) => r.truncated) && <p className="text-warning-text">{t("apm.libraries.truncated")}</p>}
      {unmatched.length > 0 && <p className="text-warning-text">{t("apm.libraries.unmatched", { ecosystems: unmatched.join(", ") })}</p>}
    </div>
  );
}

export function LibrariesTab({ scope }: { scope: ServiceScope }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const [text, setText] = useState("");
  const list = useListState<ServicePackageSort>("name", "asc", 50, "ServicePackages");
  const { toFirstPage } = list;
  useEffect(toFirstPage, [text, toFirstPage]);
  const q = useQuery(servicePackagesQuery(scope, text.trim(), list.state));
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const { packages, reports, has_more } = q.data;
  if (reports.length === 0) {
    return (
      <EmptyState>
        <p>{t("apm.libraries.none")}</p>
        <p className="mt-1 text-xs">{t("apm.libraries.noneHint")}</p>
      </EmptyState>
    );
  }
  return (
    <div className="flex flex-col gap-6">
      <section className="flex flex-col gap-2" aria-labelledby={`${id}-vulns`}>
        <h2 id={`${id}-vulns`} className="text-sm font-semibold">{t("vulnerabilities.title")}</h2>
        <AppVulnerabilities scope={scope} />
      </section>
      <section className="flex flex-col gap-2" aria-labelledby={`${id}-libs`}>
        <h2 id={`${id}-libs`} className="text-sm font-semibold">{t("apm.service.tabs.libraries")}</h2>
        <Reports reports={reports} />
        <div className="flex w-full flex-col gap-1 sm:w-64">
          <Label htmlFor={`${id}-q`} className="text-xs">{t("apm.libraries.search")}</Label>
          <Input id={`${id}-q`} type="search" value={text} onChange={(e) => setText(e.target.value)} />
        </div>
        <div className="rounded-xl border bg-card">
          <Table mobile="stack" data-testid="service-packages">
            <TableHeader>
              <TableRow>
                <SortableHead column="name" defaultDir="asc" {...list.head}>{t("vulnerabilities.apps.library")}</SortableHead>
                <TableHead>{t("apm.libraries.versions")}</TableHead>
                <SortableHead column="ecosystem" defaultDir="asc" {...list.head}>{t("apm.libraries.ecosystem")}</SortableHead>
                <SortableHead column="hosts" className="text-right" {...list.head}>{t("vulnerabilities.columns.hosts")}</SortableHead>
                <TableHead>{t("vulnerabilities.title")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {packages.map((p) => (
                <TableRow key={`${p.ecosystem}/${p.name}`} data-testid="service-package-row">
                  <TableCell className="max-w-96 font-mono text-xs break-all whitespace-normal">{p.name}</TableCell>
                  <TableCell label={t("apm.libraries.versions")} className="font-mono text-xs whitespace-normal">{p.versions.join(", ")}</TableCell>
                  <TableCell label={t("apm.libraries.ecosystem")} className="text-xs">{p.ecosystem}</TableCell>
                  <TableCell label={t("vulnerabilities.columns.hosts")} className="text-right font-mono tabular-nums">{formatNumber(p.hosts, locale)}</TableCell>
                  <TableCell label={t("vulnerabilities.title")}>
                    {p.vulnerabilities > 0 ? <Badge variant={severityBadgeVariant(p.severity)}>{formatNumber(p.vulnerabilities, locale)}</Badge> : <span className="text-muted-foreground">–</span>}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          {packages.length === 0 && <p className="p-4 text-sm text-muted-foreground">{t("apm.libraries.noMatch")}</p>}
          <ListPager list={list} count={packages.length} hasMore={has_more} />
        </div>
      </section>
    </div>
  );
}
