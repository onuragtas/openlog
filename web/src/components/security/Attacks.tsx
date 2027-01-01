// Findings that belong to one attack (docs/contracts/security.md §14, D-174): the list, and one of them with its findings on one timeline.
// Router-free: the page passes the callbacks.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useRef } from "react";
import { useTranslation } from "react-i18next";
import { SECURITY_LISTS_KEY, securityAttackKey, securityAttackQuery, securityAttacksQuery, setSecurityAttackStatus, type SecurityAttack, type SecurityAttackDetail } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { openInApp } from "@/lib/links";
import { useListState } from "@/lib/list";
import { findingTitle } from "@/lib/rule-text";
import { ATTACK_STATUS_FILTERS, attackStatuses, SECURITY_PAGE_SIZES, subjectText, type AttackStatusFilter } from "@/lib/security";
import { FindingStatusBadge, OutsideText, SecurityLoadError, SecuritySeverityBadge } from "./parts";

function Phases({ phases }: { phases: readonly string[] }) {
  return <>{phases.map((p) => translateOptional(`security.attacks.phases.${p}`, p)).join(" · ") || "–"}</>;
}

export function AttacksList({ status, onStatus, onOpen }: { status: AttackStatusFilter; onStatus: (s: AttackStatusFilter) => void; onOpen: (id: string) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const list = useListState<"last_seen">("last_seen", "desc", 50, "SecurityAttacks");
  const limit = Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!);
  const q = useQuery(securityAttacksQuery(attackStatuses(status), { limit, offset: list.state.offset }));
  return (
    <div className="flex flex-col gap-3">
      <p className="max-w-prose text-sm text-muted-foreground">{t("security.attacks.intro")}</p>
      <div className="flex w-fit flex-col gap-1.5">
        <Label htmlFor={`${id}-status`}>{t("security.columns.status")}</Label>
        <NativeSelect
          id={`${id}-status`}
          value={status}
          onChange={(e) => {
            list.toFirstPage();
            onStatus(e.target.value as AttackStatusFilter);
          }}
        >
          {ATTACK_STATUS_FILTERS.map((s) => (
            <option key={s} value={s}>
              {t(`security.statusFilter.${s}`)}
            </option>
          ))}
        </NativeSelect>
      </div>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {q.data.attacks.length === 0 ? (
            <EmptyState>{t("security.attacks.empty")}</EmptyState>
          ) : (
            <Table mobile="stack" data-testid="security-attacks">
              <TableHeader>
                <TableRow>
                  <TableHead>{t("security.attacks.attack")}</TableHead>
                  <TableHead>{t("security.columns.severity")}</TableHead>
                  <TableHead>{t("security.columns.status")}</TableHead>
                  <TableHead>{t("security.attacks.findings")}</TableHead>
                  <TableHead>{t("security.attacks.hosts")}</TableHead>
                  <TableHead>{t("security.attacks.steps")}</TableHead>
                  <TableHead>{t("security.columns.firstSeen")}</TableHead>
                  <TableHead>{t("security.columns.lastSeen")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {q.data.attacks.map((a) => (
                  <AttackRow key={a.id} attack={a} onOpen={onOpen} />
                ))}
              </TableBody>
            </Table>
          )}
          <ListPager list={{ ...list, state: { ...list.state, limit } }} count={q.data.attacks.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </div>
      )}
    </div>
  );
}

function AttackRow({ attack: a, onOpen }: { attack: SecurityAttack; onOpen: (id: string) => void }) {
  const { t } = useTranslation();
  return (
    <TableRow className="cursor-pointer" onClick={(e) => openInApp(e, () => onOpen(a.id))} data-testid="attack-row">
      <TableCell className="max-w-96 min-w-48 max-md:min-w-0 max-md:flex-1">
        <a href={`/security/attacks/${encodeURIComponent(a.id)}`} className="line-clamp-2 font-medium [overflow-wrap:anywhere] hover:underline" onClick={(e) => openInApp(e, () => onOpen(a.id))}>
          {a.title}
        </a>
      </TableCell>
      <TableCell className="max-md:w-auto">
        <SecuritySeverityBadge severity={a.severity} />
      </TableCell>
      <TableCell className="max-md:w-auto">
        <FindingStatusBadge status={a.status} />
      </TableCell>
      <TableCell label={t("security.attacks.findings")}>{t("security.attacks.openOf", { open: a.open_finding_count, total: a.finding_count })}</TableCell>
      <TableCell label={t("security.attacks.hosts")} className="max-w-56 truncate">
        {a.hosts.join(", ")}
      </TableCell>
      <TableCell label={t("security.attacks.steps")}>
        <Phases phases={a.phases} />
      </TableCell>
      <TableCell label={t("security.columns.firstSeen")} className="whitespace-nowrap">
        <DateTimeText value={a.first_seen_at} relative />
      </TableCell>
      <TableCell label={t("security.columns.lastSeen")} className="whitespace-nowrap">
        <DateTimeText value={a.last_seen_at} relative />
      </TableCell>
    </TableRow>
  );
}

export function AttackDetail({ id, onOpenFinding }: { id: string; onOpenFinding: (id: string) => void }) {
  const q = useQuery(securityAttackQuery(id));
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <AttackView attack={q.data} onOpenFinding={onOpenFinding} />;
}

function AttackView({ attack: a, onOpenFinding }: { attack: SecurityAttackDetail; onOpenFinding: (id: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const actions = useRef<HTMLDivElement>(null);
  const change = useMutation({
    mutationFn: (status: "open" | "acknowledged" | "resolved") => setSecurityAttackStatus(a.id, { status }),
    onSuccess: (next) => {
      actions.current?.focus();
      queryClient.setQueryData(securityAttackKey(a.id), next);
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
  });
  const link = (id: string, text: string) => (
    <a href={`/security/findings/${encodeURIComponent(id)}`} className="font-medium [overflow-wrap:anywhere] hover:underline" onClick={(e) => openInApp(e, () => onOpenFinding(id))}>
      {text}
    </a>
  );
  const titles = new Map(a.findings.map((f) => [f.id, findingTitle(f, locale)]));
  return (
    <div className="flex flex-col gap-4" data-testid="security-attack">
      <div className="flex flex-col gap-2">
        <h2 className="text-lg font-semibold [overflow-wrap:anywhere]">{t("security.attacks.heading", { hosts: a.hosts.join(", ") })}</h2>
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <SecuritySeverityBadge severity={a.severity} />
          <FindingStatusBadge status={a.status} />
          <span>{t("security.attacks.openOf", { open: a.open_finding_count, total: a.finding_count })}</span>
          <span className="text-muted-foreground">
            <Phases phases={a.phases} />
          </span>
          <span className="text-muted-foreground">
            <DateTimeText value={a.first_seen_at} /> – <DateTimeText value={a.last_seen_at} />
          </span>
        </div>
        {a.severity !== a.base_severity && (
          <p className="text-sm text-muted-foreground" data-testid="attack-raised">
            {t("security.attacks.raised", { reasons: a.raised_by.map((r) => translateOptional(`security.attacks.raisedBy.${r}`, r)).join(", ") })}
          </p>
        )}
      </div>
      <WriteGuard block>
        <div ref={actions} tabIndex={-1} role="group" aria-label={t("security.actions.label")} className="flex flex-wrap items-center gap-2 outline-none">
          {a.status === "open" && (
            <Button type="button" size="sm" disabled={change.isPending} onClick={() => change.mutate("acknowledged")}>
              {t("security.attacks.acknowledge")}
            </Button>
          )}
          {a.status !== "resolved" && (
            <ConfirmAction label={t("security.attacks.resolve")} confirmLabel={t("security.attacks.confirmResolve")} pending={change.isPending} onConfirm={() => change.mutate("resolved")} />
          )}
          {a.status === "resolved" && (
            <Button type="button" size="sm" variant="outline" disabled={change.isPending} onClick={() => change.mutate("open")}>
              {t("security.attacks.reopen")}
            </Button>
          )}
        </div>
      </WriteGuard>
      <FormError error={change.error} />

      <Section title={t("security.attacks.timeline")} description={t("security.attacks.timelineHint")}>
        <ol className="flex flex-col gap-3" data-testid="attack-timeline">
          {a.timeline.map((e, i) => (
            <li key={i} className="flex min-w-0 flex-col gap-1 border-l-2 pl-3">
              <span className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
                <DateTimeText value={e.at} /> {subjectText(e.subject)} {e.phase && <Phases phases={[e.phase]} />}
              </span>
              <span className="flex flex-wrap items-center gap-2 text-sm">
                <SecuritySeverityBadge severity={e.severity} />
                {link(e.finding_id, titles.get(e.finding_id) ?? e.title)}
              </span>
              {e.text && <OutsideText className="font-mono text-xs">{e.text}</OutsideText>}
            </li>
          ))}
        </ol>
      </Section>

      <Section title={t("security.attacks.findings")}>
        <ul className="flex flex-col gap-2" data-testid="attack-findings">
          {a.findings.map((f) => (
            <li key={f.id} className="flex flex-wrap items-center gap-2 text-sm">
              <SecuritySeverityBadge severity={f.severity} />
              <FindingStatusBadge status={f.status} />
              {link(f.id, titles.get(f.id)!)}
              <span className="text-muted-foreground">{subjectText(f.subject)}</span>
            </li>
          ))}
        </ul>
      </Section>
    </div>
  );
}
