// Addresses blocked at the firewalls: what is blocked now, and what was (docs/contracts/blocking.md §5, D-178). Router-free.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { BLOCKING_KEY, endSecurityBlock, securityBlocksQuery, type SecurityBlock, type SecurityBlockTarget } from "@/api/blocking";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { openInApp } from "@/lib/links";
import { useListState } from "@/lib/list";
import { findingTitle } from "@/lib/rule-text";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { BlockForm } from "./BlockForm";
import { OutsideText } from "./parts";

export type BlockState = "active" | "ended";

/** A list that a firewall fetches is blocked there when it was fetched, and the words say so. */
function TargetState({ target: x }: { target: SecurityBlockTarget }) {
  const { t } = useTranslation();
  const text = x.kind === "feed" ? translateOptional(`security.blocking.feedStates.${x.state}`, "") : "";
  const bad = x.error !== "" || x.state === "gone" || x.state === "abandoned";
  return (
    <li className="flex flex-col gap-0.5" data-testid="block-target">
      <span className="inline-flex flex-wrap items-center gap-1.5">
        <span className="[overflow-wrap:anywhere]">{x.name}</span>
        <Badge variant={bad ? "warning" : x.state === "applied" || x.state === "foreign" ? "success" : "muted"}>{text || t(`security.blocking.states.${x.state}`)}</Badge>
      </span>
      {x.error && <span className="text-xs text-warning-text [overflow-wrap:anywhere]">{x.error}</span>}
    </li>
  );
}

export function BlocksList({ state, onState, onOpen }: { state: BlockState; onState: (s: BlockState) => void; onOpen: (findingId: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const active = useListState<"expires">("expires", "asc", 50, "SecurityBlocks");
  const ended = useListState<"expires">("expires", "asc", 50, "SecurityBlocksEnded");
  const list = state === "ended" ? ended : active;
  const q = useQuery(securityBlocksQuery(state, { limit: Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!), offset: list.state.offset }));
  const [form, setForm] = useState<"new" | SecurityBlock | null>(null);
  const unblock = useMutation({
    mutationFn: (id: string) => endSecurityBlock(id),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: BLOCKING_KEY }),
  });
  const close = () => setForm(null);

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">{t("security.blocking.listIntro")}</p>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div role="group" aria-label={t("security.blocking.stateFilter")} className="flex flex-wrap gap-2">
          {(["active", "ended"] as const).map((s) => (
            <Button key={s} type="button" size="sm" variant={state === s ? "default" : "outline"} aria-pressed={state === s} onClick={() => onState(s)}>
              {t(`security.blocking.${s}`)}
            </Button>
          ))}
        </div>
        <WriteGuard>
          <Button type="button" size="sm" variant="outline" aria-expanded={form === "new"} onClick={() => setForm(form === "new" ? null : "new")}>
            {t("security.blocking.blockAddress")}
          </Button>
        </WriteGuard>
      </div>
      {form === "new" && <BlockForm onDone={close} onCancel={close} />}
      {form && form !== "new" && <BlockForm key={form.id} renew address={form.address} reason={form.reason} findingId={form.finding_id || undefined} firewallIds={form.firewalls.map((x) => x.firewall_id)} onDone={close} onCancel={close} />}
      <FormError error={unblock.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {q.data.blocks.length === 0 ? (
            <EmptyState>{state === "active" ? t("security.blocking.empty") : t("security.blocking.emptyEnded")}</EmptyState>
          ) : (
            <Table mobile="stack" data-testid="security-blocks">
              <TableHeader>
                <TableRow>
                  <TableHead>{t("security.blocking.address")}</TableHead>
                  <TableHead>{t("security.accept.reason")}</TableHead>
                  <TableHead>{t("security.blocking.by")}</TableHead>
                  <TableHead>{state === "active" ? t("security.blocking.until") : t("security.exceptions.endedAt")}</TableHead>
                  <TableHead>{t("security.blocking.where")}</TableHead>
                  <TableHead>
                    <span className="sr-only">{t("security.actions.label")}</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {q.data.blocks.map((b) => (
                  <TableRow key={b.id} data-testid="block-row">
                    <TableCell className="font-mono [overflow-wrap:anywhere]">{b.address}</TableCell>
                    <TableCell label={t("security.accept.reason")} className="max-w-96">
                      <OutsideText className="max-md:inline">{b.reason}</OutsideText>
                      {b.finding_id && (
                        <a href={`/security/findings/${encodeURIComponent(b.finding_id)}`} className="line-clamp-2 text-xs text-muted-foreground [overflow-wrap:anywhere] hover:underline" onClick={(e) => openInApp(e, () => onOpen(b.finding_id))}>
                          {findingTitle({ title: b.finding_title }, locale)}
                        </a>
                      )}
                    </TableCell>
                    <TableCell label={t("security.blocking.by")} className="[overflow-wrap:anywhere]">
                      {b.created_by_email || t("security.exceptions.deletedOwner")}
                    </TableCell>
                    <TableCell label={b.ended_at ? t("security.exceptions.endedAt") : t("security.blocking.until")}>
                      <DateTimeText value={b.ended_at ?? b.expires_at} relative />
                      {b.end_reason && <span className="text-muted-foreground"> · {translateOptional(`security.blocking.endReasons.${b.end_reason}`, b.end_reason)}</span>}
                      {b.end_reason === "unblocked" && b.ended_by_email && <span className="text-muted-foreground"> · {b.ended_by_email}</span>}
                    </TableCell>
                    <TableCell label={t("security.blocking.where")}>
                      <ul className="flex flex-col gap-1">
                        {b.firewalls.map((x) => (
                          <TargetState key={x.firewall_id} target={x} />
                        ))}
                      </ul>
                    </TableCell>
                    <TableCell className="text-right max-md:text-left">
                      {!b.ended_at && (
                        <WriteGuard>
                          <span className="inline-flex flex-wrap justify-end gap-1">
                            <Button type="button" size="sm" variant="outline" onClick={() => setForm(b)}>
                              {t("security.blocking.renew")}
                            </Button>
                            <ConfirmAction label={t("security.blocking.unblock")} confirmLabel={t("security.blocking.confirmUnblock")} pending={unblock.isPending && unblock.variables === b.id} onConfirm={() => unblock.mutate(b.id)} />
                          </span>
                        </WriteGuard>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
          {/* Also under an empty page: the last block of it may have ended. */}
          {(q.data.blocks.length > 0 || list.state.offset > 0) && <ListPager list={list} count={q.data.blocks.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />}
        </div>
      )}
    </div>
  );
}
