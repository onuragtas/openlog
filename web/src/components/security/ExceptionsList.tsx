// Accepted risks: the running ones, soonest expiry first, and the ended ones, newest first; the server orders both
// (docs/contracts/security.md §3, D-161). Router-free.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { revokeSecurityException, SECURITY_LISTS_KEY, securityExceptionsQuery } from "@/api/security";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { useListState } from "@/lib/list";
import { SECURITY_PAGE_SIZES, subjectText } from "@/lib/security";
import { openInApp } from "@/lib/links";
import { findingTitle } from "@/lib/rule-text";
import { OutsideText, SecuritySeverityBadge } from "./parts";

export type ExceptionState = "active" | "ended";

export function ExceptionsList({ state, onState, onOpen }: { state: ExceptionState; onState: (s: ExceptionState) => void; onOpen: (findingId: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  // One list each: the page of the running exceptions says nothing about the ended ones.
  const active = useListState<"expires">("expires", "asc", 50, "SecurityExceptions");
  const ended = useListState<"expires">("expires", "asc", 50, "SecurityExceptionsEnded");
  const saved = state === "ended" ? ended : active;
  const list = { ...saved, state: { ...saved.state, limit: Math.min(saved.state.limit, SECURITY_PAGE_SIZES.at(-1)!) } };
  const q = useQuery(securityExceptionsQuery(state, { limit: list.state.limit, offset: list.state.offset }));
  const revoke = useMutation({
    mutationFn: (id: string) => revokeSecurityException(id),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }),
  });
  const { toFirstPage } = saved;
  // Revoking the last exception of the last page must not leave an empty one.
  const emptyPage = q.isSuccess && !q.isPlaceholderData && q.data.exceptions.length === 0 && saved.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">{t("security.exceptions.intro")}</p>
      <div role="group" aria-label={t("security.exceptions.stateFilter")} className="flex flex-wrap gap-2">
        {(["active", "ended"] as const).map((s) => (
          <Button key={s} type="button" size="sm" variant={state === s ? "default" : "outline"} aria-pressed={state === s} onClick={() => onState(s)}>
            {t(`security.exceptions.${s}`)}
          </Button>
        ))}
      </div>
      <FormError error={revoke.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {q.data.exceptions.length === 0 ? (
            <EmptyState>{state === "active" ? t("security.exceptions.empty") : t("security.exceptions.emptyEnded")}</EmptyState>
          ) : (
            <>
              <Table mobile="stack" data-testid="security-exceptions">
                <TableHeader>
                  <TableRow>
                    <TableHead>{t("security.columns.finding")}</TableHead>
                    <TableHead>{t("security.columns.severity")}</TableHead>
                    <TableHead>{t("security.accept.reason")}</TableHead>
                    <TableHead>{t("security.accept.owner")}</TableHead>
                    <TableHead>{state === "active" ? t("security.accept.expires") : t("security.exceptions.endedAt")}</TableHead>
                    <TableHead>
                      <span className="sr-only">{t("security.actions.label")}</span>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {q.data.exceptions.map((x) => (
                    <TableRow key={x.id} data-testid="exception-row">
                      <TableCell className="max-w-80 min-w-48">
                        <a href={`/security/findings/${encodeURIComponent(x.finding_id)}`} className="line-clamp-2 font-medium [overflow-wrap:anywhere] hover:underline" onClick={(e) => openInApp(e, () => onOpen(x.finding_id))}>
                          {x.finding_title ? findingTitle({ title: x.finding_title }, locale) : x.finding_id}
                        </a>
                        {x.subject && <p className="truncate text-xs text-muted-foreground">{subjectText(x.subject)}</p>}
                      </TableCell>
                      <TableCell className="max-md:w-auto">{x.finding_severity && <SecuritySeverityBadge severity={x.finding_severity} />}</TableCell>
                      <TableCell label={t("security.accept.reason")} className="max-w-96">
                        <OutsideText className="max-md:inline">{x.reason}</OutsideText>
                      </TableCell>
                      <TableCell label={t("security.accept.owner")} className="[overflow-wrap:anywhere]">
                        {x.owner_email || t("security.exceptions.deletedOwner")}
                      </TableCell>
                      <TableCell label={state === "active" ? t("security.accept.expires") : t("security.exceptions.endedAt")}>
                        <DateTimeText value={state === "active" ? x.expires_at : (x.ended_at ?? x.expires_at)} relative />
                        {state === "ended" && x.end_reason && <span className="text-muted-foreground"> · {translateOptional(`security.exceptions.endReasons.${x.end_reason}`, x.end_reason)}</span>}
                      </TableCell>
                      <TableCell className="text-right max-md:text-left">
                        {state === "active" && (
                          <WriteGuard>
                            <ConfirmAction label={t("security.exceptions.revoke")} confirmLabel={t("security.exceptions.confirmRevoke")} destructive pending={revoke.isPending && revoke.variables === x.id} onConfirm={() => revoke.mutate(x.id)} />
                          </WriteGuard>
                        )}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
              <ListPager list={list} count={q.data.exceptions.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
            </>
          )}
        </div>
      )}
    </div>
  );
}
