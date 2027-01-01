// Which rules still learn and until when, in the places where a person would otherwise take their silence for an answer: above the findings,
// on a rule and on a host (docs/contracts/security.md §4.1, D-183). An older server does not know the question; then nothing is shown.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { GraduationCap } from "lucide-react";
import { useTranslation } from "react-i18next";
import { endSecurityLearning, SECURITY_LISTS_KEY, securityLearningQuery, type SecurityLearningRule } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { ruleText } from "@/lib/rule-text";
import { learningState, learningUntil, stillLearning } from "@/lib/security-learning";
import { SecurityWrite } from "./parts";
import { SystemLogHint } from "./SystemLogHint";

export function useRuleTitle() {
  const { i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (r: { rule_id: string; title: string }) => ruleText(r.rule_id, locale)?.title ?? r.title;
}

export function useEndLearning() {
  const queryClient = useQueryClient();
  return useMutation({ mutationFn: endSecurityLearning, onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
}

const VARIANTS = { strict: "default", silent: "outline", learning: "warning", learned: "success", waiting: "muted" } as const;

/** One line about a rule: what it does now, and until when. */
export function RuleLearningText({ rule: r }: { rule: SecurityLearningRule }) {
  const { t } = useTranslation();
  const state = learningState(r);
  return (
    <span className="inline-flex flex-wrap items-center gap-1.5 text-sm" data-testid="rule-learning" data-state={state}>
      <Badge variant={VARIANTS[state]}>{t(`security.learning.states.${state}`)}</Badge>
      {state === "learning" && r.last_until ? (
        <span>
          {t("security.learning.onHosts", { count: r.hosts_learning })} · {t("security.learning.until")} <DateTimeText value={r.last_until} />
        </span>
      ) : (
        <span className="text-muted-foreground">{t(`security.learning.stateHints.${state}`)}</span>
      )}
    </span>
  );
}

/** Above the findings: an empty list in the first week is not a quiet week. */
export function LearningNotice({ nothingFound }: { nothingFound: boolean }) {
  const { t } = useTranslation();
  const title = useRuleTitle();
  const q = useQuery({ ...securityLearningQuery(), retry: false });
  if (!q.data) return null;
  const rules = stillLearning(q.data);
  const until = learningUntil(rules);
  const silent = q.data.hosts_without_log.length;
  // Many hosts send no log on purpose. That matters while there is nothing else to see, and not on every day after.
  if (rules.length === 0 && (silent === 0 || !nothingFound)) return null;
  return (
    <div role="note" className="flex gap-3 rounded-xl border border-warning/60 bg-warning/10 p-3 text-sm" data-testid="learning-notice">
      <GraduationCap className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <div className="flex min-w-0 flex-col gap-1">
        {until && (
          <p>
            <span className="font-medium">{t("security.learning.notice", { count: rules.length })}</span> {t("security.learning.until")} <DateTimeText value={until} />: {rules.map(title).join(", ")}.{" "}
            {t("security.learning.noticeHint", { count: q.data.immediate.length })}
          </p>
        )}
        {silent > 0 && <p>{t("security.learning.withoutLog", { count: silent })}</p>}
        <p>
          <Link to="/security/learning" className="text-primary underline underline-offset-2">
            {t("security.learning.open")}
          </Link>
        </p>
      </div>
    </div>
  );
}

/** On the page of a host. */
export function HostLearning({ hostId }: { hostId: string }) {
  const { t } = useTranslation();
  const title = useRuleTitle();
  const q = useQuery({ ...securityLearningQuery(hostId), retry: false });
  const end = useEndLearning();
  if (!q.data) return null;
  const host = q.data.hosts.find((h) => h.host_id === hostId);
  const noLog = q.data.hosts_without_log.some((h) => h.host_id === hostId);
  if (!host && !noLog) return null;
  const rules = (host?.rules ?? []).map((r) => ({ ...r, rule: q.data.rules.find((x) => x.rule_id === r.rule_id)! })).filter((r) => r.rule);
  const learning = rules.some((r) => r.learning && !r.rule.strict);
  return (
    <Section title={t("security.learning.hostTitle")} description={t("security.learning.hostHint", { count: q.data.immediate.length })}>
      {noLog && (
        <>
          <p className="text-sm">{t("security.learning.hostWithoutLog")}</p>
          <SystemLogHint />
        </>
      )}
      <ul className="divide-y" data-testid="host-learning">
        {rules.map((r) => (
          <li key={r.rule_id} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2 text-sm">
            <span className="font-medium">{title(r.rule)}</span>
            {r.rule.strict || !r.rule.reports ? (
              <RuleLearningText rule={r.rule} />
            ) : (
              <>
                <Badge variant={r.learning ? "warning" : "success"}>{t(`security.learning.states.${r.learning ? "learning" : "learned"}`)}</Badge>
                <span className="text-muted-foreground">
                  {r.learning ? t("security.learning.until") : r.ended_early ? t("security.learning.endedAt") : t("security.learning.since")} <DateTimeText value={r.until} />
                </span>
              </>
            )}
          </li>
        ))}
      </ul>
      <FormError error={end.error} />
      <div className="flex flex-wrap items-center gap-3">
        {learning && (
          <SecurityWrite>
            <ConfirmAction label={t("security.learning.endHost")} confirmLabel={t("security.learning.confirmEnd")} pending={end.isPending} onConfirm={() => end.mutate({ host_id: hostId })} />
          </SecurityWrite>
        )}
        <Link to="/security/learning" search={{ host: hostId }} className="text-sm text-primary underline underline-offset-2">
          {t("security.learning.openHost")}
        </Link>
      </div>
    </Section>
  );
}
