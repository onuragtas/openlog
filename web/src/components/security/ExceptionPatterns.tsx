// Exceptions by pattern below the accepted risks: where each one applies, what it covers now and until when (docs/contracts/security-operations.md §6).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { endSecurityPattern, SECURITY_LISTS_KEY, securityPatternsQuery } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { DateTimeText, FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { useListState } from "@/lib/list";
import { ruleText } from "@/lib/rule-text";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import type { ExceptionState } from "./ExceptionsList";
import { OutsideText, SecurityLoadError, SecurityWrite } from "./parts";
import { PatternForm } from "./PatternForm";

export function ExceptionPatterns({ state }: { state: ExceptionState }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const active = useListState<"expires">("expires", "asc", 50, "SecurityPatterns");
  const ended = useListState<"expires">("expires", "asc", 50, "SecurityPatternsEnded");
  const list = state === "ended" ? ended : active;
  const [adding, setAdding] = useState(false);
  const [accepted, setAccepted] = useState<number | null>(null);
  const q = useQuery({ ...securityPatternsQuery(state, { limit: Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!), offset: list.state.offset }), retry: false });
  const end = useMutation({ mutationFn: endSecurityPattern, onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  return (
    <Section title={t("security.patterns.title")} description={t("security.patterns.hint")}>
      {state === "active" && !q.isError && (
        <SecurityWrite block>
          {adding ? (
            <PatternForm
              onCancel={() => setAdding(false)}
              onDone={(n) => {
                setAdding(false);
                setAccepted(n);
              }}
            />
          ) : (
            <Button type="button" size="sm" className="w-fit" onClick={() => setAdding(true)}>
              {t("security.patterns.add")}
            </Button>
          )}
        </SecurityWrite>
      )}
      {accepted !== null && (
        <p role="status" className="text-sm">
          {t("security.patterns.accepted", { count: accepted })}
        </p>
      )}
      <FormError error={end.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.patterns.length === 0 ? (
        <p className="text-sm text-muted-foreground">{state === "active" ? t("security.patterns.empty") : t("security.patterns.emptyEnded")}</p>
      ) : (
        <>
          <ul className="divide-y" data-testid="exception-patterns">
            {q.data.patterns.map((p) => (
              <li key={p.id} className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2 py-3 text-sm" data-testid="exception-pattern">
                <div className="flex min-w-0 flex-1 basis-64 flex-col gap-0.5">
                  <p className="font-medium [overflow-wrap:anywhere]">{ruleText(p.rule_id, locale)?.title ?? p.rule_id}</p>
                  <p className="[overflow-wrap:anywhere]">
                    {p.host_id ? p.host_name || p.host_id : t("security.learning.allHosts")} · {p.item === "*" ? t("security.patterns.anything") : <span className="font-mono">{p.item}</span>}
                  </p>
                  <OutsideText>{p.reason}</OutsideText>
                  <p className="text-muted-foreground [overflow-wrap:anywhere]">
                    {t("security.accept.owner")}: {p.owner_email || t("security.exceptions.deletedOwner")} · {state === "active" ? t("security.accept.expires") : t("security.exceptions.endedAt")}:{" "}
                    <DateTimeText value={p.ended_at ?? p.expires_at} />
                    {state === "ended" && p.end_reason && ` (${translateOptional(`security.exceptions.endReasons.${p.end_reason}`, p.end_reason)})`}
                  </p>
                  <p className="text-muted-foreground">
                    {state === "active" && `${t("security.patterns.covers", { count: p.findings })} · `}
                    {t("security.patterns.lastUsed")}: <DateTimeText value={p.last_used_at} relative />
                  </p>
                </div>
                {state === "active" && (
                  <SecurityWrite>
                    <ConfirmAction label={t("security.patterns.end")} confirmLabel={t("security.patterns.confirmEnd")} destructive pending={end.isPending && end.variables === p.id} onConfirm={() => end.mutate(p.id)} />
                  </SecurityWrite>
                )}
              </li>
            ))}
          </ul>
          <ListPager list={list} count={q.data.patterns.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </>
      )}
    </Section>
  );
}
