// What people asked Claude in Telegram chats, and what was answered (docs/contracts/security-review.md §10, D-177). Read-only: questions are asked
// in the chat. An answer may repeat an attacker's words, so all of it is text.
import { useQuery } from "@tanstack/react-query";
import { TriangleAlert } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { reviewIsRunning, securityQuestionQuery, securityQuestionsQuery, securityReviewSettingsQuery, type SecurityQuestion } from "@/api/security-review";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { ListPager } from "@/components/ListPager";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { OutsideText } from "./parts";
import { SentSteps } from "./ReviewSection";

export function Questions() {
  const { t } = useTranslation();
  const list = useListState<"asked">("asked", "desc", SECURITY_PAGE_SIZES[0]!, "SecurityQuestions");
  const page = { limit: Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!), offset: list.state.offset };
  const q = useQuery(securityQuestionsQuery(page));
  const on = useQuery(securityReviewSettingsQuery()).data?.questions ?? false;
  if (q.isPending || (q.error instanceof ApiError && q.error.status === 404)) return null;
  if (q.data && q.data.total === 0 && !on) return null;
  return (
    <Section title={t("security.review.questions.title")} description={t("security.review.questions.description")}>
      {q.isError && <ErrorState error={q.error} onRetry={() => void q.refetch()} />}
      {q.data?.total === 0 && <p className="text-sm text-muted-foreground">{t("security.review.questions.empty")}</p>}
      <ul className="flex flex-col gap-4" data-testid="questions">
        {q.data?.questions.map((x) => (
          <Question key={x.id} question={x} />
        ))}
      </ul>
      {q.data && <ListPager list={{ ...list, state: { ...list.state, ...page } }} count={q.data.questions.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />}
    </Section>
  );
}

function Question({ question: x }: { question: SecurityQuestion }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const [open, setOpen] = useState(false);
  return (
    <li className="flex min-w-0 flex-col gap-1 border-l-2 pl-3" data-testid="question">
      <OutsideText className="font-medium">{x.question}</OutsideText>
      {reviewIsRunning(x) && <p className="text-sm">{t("security.review.running", { count: x.checks })}</p>}
      {x.status === "failed" && (
        <p className="text-sm text-destructive-text [overflow-wrap:anywhere]">
          {t("security.review.questions.failed")} {translateOptional(`security.review.errors.${x.error_code}`, x.error_code)}
        </p>
      )}
      {x.answer && <OutsideText>{x.answer}</OutsideText>}
      {x.warnings.map((w) => (
        <p key={w} className="flex items-start gap-2 text-sm text-warning-text">
          <TriangleAlert className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
          {translateOptional(`security.review.questions.warnings.${w}`, translateOptional(`security.review.warnings.${w}`, w))}
        </p>
      ))}
      <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
        {x.asked_by_email || t("security.exceptions.deletedOwner")} · <DateTimeText value={x.asked_at} />
        {x.channel && ` · ${x.channel}`} {x.model && `· ${x.model}`}
        {x.requests > 0 && ` · ${t("security.review.tokens", { input: formatNumber(x.input_tokens, locale), cached: formatNumber(x.cached_tokens, locale), output: formatNumber(x.output_tokens, locale) })}`}
      </p>
      {!reviewIsRunning(x) && (
        <div>
          <Button type="button" size="sm" variant="ghost" aria-expanded={open} onClick={() => setOpen((v) => !v)}>
            {open ? t("security.review.questions.hide") : t("security.review.questions.show")}
          </Button>
        </div>
      )}
      {open && <Details question={x} />}
    </li>
  );
}

/** The facts behind the answer and what was sent for it. Reading it is an audit event. */
function Details({ question: x }: { question: SecurityQuestion }) {
  const { t } = useTranslation();
  const q = useQuery(securityQuestionQuery(x.id));
  return (
    <div className="flex min-w-0 flex-col gap-3">
      {x.facts.length > 0 && (
        <ul className="flex list-disc flex-col gap-1 pl-5 text-sm">
          {x.facts.map((f, i) => (
            <li key={i} className="[overflow-wrap:anywhere]">
              {f.text} <span className="text-xs text-muted-foreground">{f.supported ? t("security.review.fromChecks", { list: f.checks.join(", ") }) : t("security.review.unsupported")}</span>
            </li>
          ))}
        </ul>
      )}
      {q.isPending && <LoadingState />}
      {q.isError && <ErrorState error={q.error} onRetry={() => void q.refetch()} />}
      {q.data && <SentSteps steps={q.data.steps ?? []} first="question" />}
    </div>
  );
}
