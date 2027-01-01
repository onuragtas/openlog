// Changes that made the protection weaker: what, who, from where, and one click to take it back (docs/contracts/security-operations.md §5,
// D-185). Messages link here with ?change=<id>.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { SECURITY_LISTS_KEY, securityProtectionQuery, undoSecurityProtection, type SecurityProtectionChange } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { DateTimeText, FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { translateOptional } from "@/i18n/dynamic";
import { useListState } from "@/lib/list";
import { ruleText } from "@/lib/rule-text";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { cn } from "@/lib/utils";
import { SecurityLoadError, SecurityWrite } from "./parts";

const RULE_KINDS = ["rule_off", "rule_deleted", "rule_lowered", "strict_off", "learning_ended", "exception_wide"];

/** What the change was about, in words where openlog knows some. */
function changeName(c: SecurityProtectionChange, locale: string): string {
  const name = c.name || c.target;
  if (c.kind === "learning_ended" && name === "*") return translateOptional("security.protection.everyRule", name);
  if (c.kind === "threshold_raised") return translateOptional(`security.severity.${name}`, name);
  if (c.kind === "identity_mode") return translateOptional(`security.protection.identityModes.${name}`, name);
  return (RULE_KINDS.includes(c.kind) && ruleText(name, locale)?.title) || name;
}

export function ProtectionChanges({ highlight }: { highlight?: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const list = useListState<"at">("at", "desc", 20, "SecurityProtection");
  const q = useQuery({ ...securityProtectionQuery({ limit: Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!), offset: list.state.offset }), retry: false });
  const undo = useMutation({ mutationFn: undoSecurityProtection, onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  return (
    <Section title={t("security.protection.title")} description={t("security.protection.hint")}>
      <FormError error={undo.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.changes.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.protection.empty")}</p>
      ) : (
        <>
          <ul className="divide-y" data-testid="protection-changes">
            {q.data.changes.map((c) => {
              const name = changeName(c, locale);
              return (
                <li
                  key={c.id}
                  aria-current={c.id === highlight || undefined}
                  className={cn("flex flex-wrap items-start justify-between gap-x-4 gap-y-2 py-3", c.id === highlight && "-mx-2 rounded-md bg-warning/10 px-2")}
                  data-testid="protection-change"
                >
                  <div className="min-w-0 flex-1 basis-64 text-sm">
                    <p className="font-medium [overflow-wrap:anywhere]">
                      {translateOptional(`security.protection.kinds.${c.kind}`, c.kind)}
                      {name && <span className="font-normal">: {name}</span>}
                    </p>
                    <p className="text-muted-foreground [overflow-wrap:anywhere]">
                      <DateTimeText value={c.at} /> · {c.actor_email || (c.actor_api_key_name ? t("security.history.apiKey", { name: c.actor_api_key_name }) : t("security.history.system"))}
                      {c.actor_ip && ` · ${c.actor_ip}`}
                    </p>
                    <p className={c.told_channels === 0 ? "text-warning-text" : "text-muted-foreground"}>{c.told_channels === 0 ? t("security.protection.toldNobody") : t("security.protection.told", { count: c.told_channels })}</p>
                  </div>
                  {c.undone_at ? (
                    <p className="text-sm">
                      <Badge variant="success">{t("security.protection.undone")}</Badge> <span className="text-muted-foreground">{c.undone_by_email}</span>
                    </p>
                  ) : c.can_undo ? (
                    <SecurityWrite>
                      <ConfirmAction label={t("security.protection.undo")} confirmLabel={t("security.protection.confirmUndo")} pending={undo.isPending && undo.variables === c.id} onConfirm={() => undo.mutate(c.id)} />
                    </SecurityWrite>
                  ) : (
                    <p className="text-xs text-muted-foreground">{t("security.protection.byHand")}</p>
                  )}
                </li>
              );
            })}
          </ul>
          <ListPager list={list} count={q.data.changes.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </>
      )}
    </Section>
  );
}
