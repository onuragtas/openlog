// The latest run of every external scanner and scope (docs/contracts/security.md, D-161). A scanner that stopped looks exactly like one
// that finds nothing, so a late run is marked.
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { securityScansQuery } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { useNow } from "@/lib/hooks";
import { scanOverdue } from "@/lib/security";

function scanVariant(status: string): "success" | "warning" | "destructive" | "muted" {
  return status === "complete" ? "success" : status === "partial" ? "warning" : status === "failed" ? "destructive" : "muted";
}

export function ScansTable() {
  const { t } = useTranslation();
  const now = useNow();
  const q = useQuery(securityScansQuery());
  return (
    <Section title={t("security.scans.title")} description={t("security.scans.description")}>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.length === 0 ? (
        <EmptyState>{t("security.scans.empty")}</EmptyState>
      ) : (
        <Table mobile="stack" data-testid="security-scans">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.scans.scanner")}</TableHead>
              <TableHead>{t("security.scans.scope")}</TableHead>
              <TableHead>{t("security.scans.lastStatus")}</TableHead>
              <TableHead>{t("security.scans.lastStarted")}</TableHead>
              <TableHead>{t("security.scans.lastComplete")}</TableHead>
              <TableHead>{t("security.scans.nextDue")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {q.data.map((s) => (
              <TableRow key={`${s.scanner}\n${s.scope}`} data-testid="scan-row">
                <TableCell className="font-medium [overflow-wrap:anywhere]">{s.scanner}</TableCell>
                <TableCell label={t("security.scans.scope")} className="[overflow-wrap:anywhere]">
                  {s.scope}
                </TableCell>
                <TableCell className="max-md:w-auto">
                  <Badge variant={scanVariant(s.last_status)}>{s.last_status ? translateOptional(`security.scans.statuses.${s.last_status}`, s.last_status) : t("security.scans.receiving")}</Badge>
                </TableCell>
                <TableCell label={t("security.scans.lastStarted")}>
                  <DateTimeText value={s.last_started_at} relative />
                </TableCell>
                <TableCell label={t("security.scans.lastComplete")}>
                  <DateTimeText value={s.last_complete_at} relative />
                </TableCell>
                <TableCell label={t("security.scans.nextDue")}>
                  {s.next_due_at ? (
                    <span className="inline-flex flex-wrap items-center gap-1.5">
                      <DateTimeText value={s.next_due_at} relative />
                      {scanOverdue(s, now) && <Badge variant="destructive">{t("security.scans.late")}</Badge>}
                    </span>
                  ) : (
                    "–"
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Section>
  );
}
