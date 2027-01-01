// openlog-scanner on one page: whether it is there, its settings, its targets and its last runs (docs/contracts/scanner.md, D-162).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { cancelSecurityScanJob, removeSecurityScanner, SECURITY_LISTS_KEY, securityScanJobsQuery, securityScannerQuery, securityScanSuppressedQuery, type SecurityScanJob, type SecurityScanner } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useListState } from "@/lib/list";
import { scannerIsAway, scanVariant, SCAN_JOB_PAGE_SIZES } from "@/lib/security";
import { OutsideText } from "./parts";
import { ScannerInstall } from "./ScannerInstall";
import { ScannerOptions } from "./ScannerOptions";
import { ScannerSettings } from "./ScannerSettings";
import { ScanTargets } from "./ScanTargets";

export function ScannerPanel() {
  const { t } = useTranslation();
  const q = useQuery(securityScannerQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  if (!q.data.available || !q.data.settings) return <EmptyState>{t("security.scanner.unavailable")}</EmptyState>;
  return (
    <div className="flex flex-col gap-6" data-testid="scanner-panel">
      <Scanners scanners={q.data.scanners ?? []} pending={q.data.pending_code} />
      <ScannerSettings key={`${q.data.settings.enabled}-${q.data.settings.consent_version}`} settings={q.data.settings} consentVersion={q.data.consent_version} />
      {q.data.options && <ScannerOptions options={q.data.options} scanners={q.data.scanners ?? []} />}
      <ScanTargets maxTargets={q.data.max_targets} scanners={q.data.scanners ?? []} />
      <ScanJobs />
    </div>
  );
}

type Scanner = NonNullable<SecurityScanner["scanners"]>[number];

function Scanners({ scanners, pending }: { scanners: Scanner[]; pending: SecurityScanner["pending_code"] }) {
  const { t } = useTranslation();
  return (
    <Section title={t("security.scanner.status.title")} description={t("security.scanner.status.description")}>
      {scanners.length === 0 ? (
        <EmptyState>{t("security.scanner.status.none")}</EmptyState>
      ) : (
        <ul className="flex flex-col gap-3">
          {scanners.map((s) => (
            <ScannerItem key={s.instance} scanner={s} />
          ))}
        </ul>
      )}
      <ScannerInstall scanners={scanners} pending={pending} />
    </Section>
  );
}

function ScannerItem({ scanner: s }: { scanner: Scanner }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const remove = useMutation({ mutationFn: removeSecurityScanner, onSuccess: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  const away = scannerIsAway(s.last_seen_at);
  // Set up, but its container has not asked for work yet.
  const starting = !away && s.enrolled && s.engines.length === 0;
  const [variant, label] = s.key_revoked
    ? (["destructive", "revoked"] as const)
    : away
      ? (["destructive", "away"] as const)
      : starting
        ? (["muted", "starting"] as const)
        : s.state
          ? (["warning", "paused"] as const)
          : (["success", "working"] as const);
  return (
    <li className="flex flex-col gap-2 rounded-lg border p-3 text-sm" data-testid="scanner">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium [overflow-wrap:anywhere]">{s.instance}</span>
        <span className="text-muted-foreground">{s.version}</span>
        <Badge variant={variant}>{t(`security.scanner.status.${label}`)}</Badge>
        <span className="text-xs text-muted-foreground">
          <DateTimeText value={s.last_seen_at} relative />
        </span>
        {s.id && (
          <span className="ml-auto">
            <WriteGuard>
              <ConfirmAction
                label={t("security.scanner.status.remove")}
                confirmLabel={t("security.scanner.status.confirmRemove")}
                destructive
                pending={remove.isPending}
                onConfirm={() => remove.mutate(s.id!)}
              />
            </WriteGuard>
          </span>
        )}
      </div>
      <FormError error={remove.error} />
      {s.state && <p className="text-muted-foreground [overflow-wrap:anywhere]">{s.state}</p>}
      {s.key_revoked && <p className="text-muted-foreground">{t("security.scanner.status.revokedHint")}</p>}
      {s.enrolled === false && <p className="text-xs text-muted-foreground">{t("security.scanner.status.ownKey")}</p>}
      <ul className="flex flex-wrap gap-2">
        {s.engines.map((e) => (
          <li key={e.scan} className="rounded-md border px-2 py-1 text-xs" title={e.error || undefined}>
            {[e.name, e.version, e.feed].filter(Boolean).join(" · ")} {!e.ready && <Badge variant="destructive">{t("security.scanner.status.notReady")}</Badge>}
            {e.error && <p className="max-w-96 text-destructive-text [overflow-wrap:anywhere]">{e.error}</p>}
          </li>
        ))}
      </ul>
    </li>
  );
}

function ScanJobs() {
  const { t } = useTranslation();
  const list = useListState<"started">("started", "desc", 20, "SecurityScanJobs");
  const limit = Math.min(list.state.limit, SCAN_JOB_PAGE_SIZES.at(-1)!);
  const q = useQuery(securityScanJobsQuery({ limit, offset: list.state.offset }));
  return (
    <Section title={t("security.scanner.jobs.title")} description={t("security.scanner.jobs.description")}>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.jobs.length === 0 ? (
        <EmptyState>{t("security.scanner.jobs.empty")}</EmptyState>
      ) : (
        <>
          <Table mobile="stack" data-testid="scan-jobs">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.scanner.targets.target")}</TableHead>
                <TableHead>{t("security.scanner.jobs.scan")}</TableHead>
                <TableHead>{t("security.columns.status")}</TableHead>
                <TableHead>{t("security.scans.lastStarted")}</TableHead>
                <TableHead>{t("security.scanner.jobs.findings")}</TableHead>
                <TableHead>{t("security.scanner.jobs.suppressed")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {q.data.jobs.map((j) => (
                <JobRow key={j.id} job={j} />
              ))}
            </TableBody>
          </Table>
          <ListPager list={{ ...list, state: { ...list.state, limit } }} count={q.data.jobs.length} hasMore={q.data.has_more} sizes={SCAN_JOB_PAGE_SIZES} />
        </>
      )}
    </Section>
  );
}

function JobRow({ job }: { job: SecurityScanJob }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const cancel = useMutation({ mutationFn: () => cancelSecurityScanJob(job.id), onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  const suppressed = useQuery({ ...securityScanSuppressedQuery(job.id), enabled: open });
  return (
    <>
      <TableRow data-testid="scan-job-row">
        <TableCell className="max-w-80 min-w-40 font-medium [overflow-wrap:anywhere]">{job.name || job.ref}</TableCell>
        <TableCell label={t("security.scanner.jobs.scan")}>{t(`security.scanner.scans.${job.scan}`)}</TableCell>
        <TableCell label={t("security.columns.status")} className="max-w-96">
          <span className="inline-flex flex-wrap items-center gap-2">
            <Badge variant={scanVariant(job.status)}>{job.status === "running" ? t("security.scanner.jobs.running", { percent: job.progress }) : t(`security.scans.statuses.${job.status}`)}</Badge>
            {job.status === "running" && (
              <WriteGuard>
                <ConfirmAction label={t("security.scanner.jobs.stop")} confirmLabel={t("security.scanner.jobs.confirmStop")} pending={cancel.isPending || job.cancel_reason !== ""} onConfirm={() => cancel.mutate()} />
              </WriteGuard>
            )}
          </span>
          {(job.error || job.phase) && <OutsideText className="mt-1 block text-xs text-muted-foreground">{job.error || job.phase}</OutsideText>}
          <FormError error={cancel.error} />
        </TableCell>
        <TableCell label={t("security.scans.lastStarted")}>
          <DateTimeText value={job.started_at} relative />
        </TableCell>
        <TableCell label={t("security.scanner.jobs.findings")} className="tabular-nums">
          {job.findings}
        </TableCell>
        <TableCell label={t("security.scanner.jobs.suppressed")} className="tabular-nums">
          {job.suppressed === 0 ? (
            0
          ) : (
            <Button type="button" size="sm" variant="outline" aria-expanded={open} onClick={() => setOpen(!open)}>
              {t("security.scanner.jobs.showSuppressed", { count: job.suppressed })}
            </Button>
          )}
        </TableCell>
      </TableRow>
      {open && (
        <TableRow data-testid="scan-suppressed">
          <TableCell colSpan={6}>
            <p className="mb-2 text-sm text-muted-foreground">{t("security.scanner.jobs.suppressedHint")}</p>
            {suppressed.isPending ? (
              <LoadingState />
            ) : suppressed.isError ? (
              <ErrorState error={suppressed.error} onRetry={() => void suppressed.refetch()} />
            ) : (
              <ul className="flex flex-col gap-1 text-xs">
                {suppressed.data.map((e, i) => (
                  <li key={i} className="[overflow-wrap:anywhere]">
                    <DateTimeText value={e.at} /> · {e.source_address} · <OutsideText className="inline font-mono">{e.text}</OutsideText>
                  </li>
                ))}
              </ul>
            )}
          </TableCell>
        </TableRow>
      )}
    </>
  );
}
