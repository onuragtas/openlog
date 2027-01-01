// The review of a finding with AI (docs/contracts/security-review.md, D-173): ask for it, watch it, read the verdict and what was sent. What a
// model wrote may repeat an attacker's words, so all of it is text. Nothing here changes the finding.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Sparkles, TriangleAlert } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import type { SecurityFindingDetail } from "@/api/security";
import { requestSecurityReview, reviewIsRunning, securityReviewQuery, securityReviewsKey, securityReviewsQuery, type SecurityReview, type SecurityReviewStep } from "@/api/security-review";
import { Section } from "@/components/alerts/fields";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { verdictVariant } from "@/lib/security-review";
import { OutsideText, SecurityWrite } from "./parts";
import { NoteScope } from "./ReviewNotes";
import { ReviewNoteForm } from "./ReviewNoteForm";

export function ReviewSection({ finding }: { finding: SecurityFindingDetail }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const q = useQuery(securityReviewsQuery(finding.id));
  const ask = useMutation({ mutationFn: () => requestSecurityReview(finding.id), onSuccess: (next) => queryClient.setQueryData(securityReviewsKey(finding.id), next) });
  // An older server does not have it, and then there is nothing to say about it.
  if (q.isPending || (q.error instanceof ApiError && q.error.status === 404)) return null;
  const [newest, ...older] = q.data?.reviews ?? [];
  const limited = !!q.data && q.data.used_today >= q.data.daily_limit;
  return (
    <Section title={t("security.review.title")} description={t("security.review.description")}>
      {q.isError && <ErrorState error={q.error} onRetry={() => void q.refetch()} />}
      {q.data && !q.data.active && <p className="text-sm text-muted-foreground">{t("security.review.off")}</p>}
      {q.data?.active && q.data.problem && (
        <p role="status" className="text-sm text-warning-text" data-testid="review-problem">
          {t("security.review.noReviewer")} {translateOptional(`security.review.errors.${q.data.problem}`, translateOptional(`security.review.own.states.${q.data.problem}`, q.data.problem))}
        </p>
      )}
      {newest && <Review key={newest.id} review={newest} finding={finding} />}
      {q.data?.active && (
        <div className="flex flex-wrap items-center gap-3">
          <SecurityWrite>
            <Button type="button" size="sm" variant={newest ? "outline" : "default"} disabled={ask.isPending || reviewIsRunning(newest) || limited || !!q.data.problem} onClick={() => ask.mutate()}>
              <Sparkles className="size-4" aria-hidden="true" />
              {newest ? t("security.review.again") : t("security.review.ask")}
            </Button>
          </SecurityWrite>
          <span className="text-xs text-muted-foreground">{limited ? t("security.review.limited", { count: q.data.daily_limit }) : t("security.review.used", { used: q.data.used_today, count: q.data.daily_limit })}</span>
        </div>
      )}
      <FormError error={ask.error} />
      {!!q.data?.notes.length && (
        <div className="flex flex-col gap-2" data-testid="review-known">
          <h4 className="text-sm font-medium">{t("security.review.known")}</h4>
          <ul className="flex flex-col gap-2">
            {q.data.notes.map((n) => (
              <li key={n.id} className="flex min-w-0 flex-wrap items-center gap-2">
                <OutsideText>{n.text}</OutsideText>
                <NoteScope note={n} />
              </li>
            ))}
          </ul>
        </div>
      )}
      {older.length > 0 && (
        <details>
          <summary className="cursor-pointer text-sm text-muted-foreground">{t("security.review.older", { count: older.length })}</summary>
          <div className="mt-3 flex flex-col gap-4">
            {older.map((r) => (
              <Review key={r.id} review={r} finding={finding} />
            ))}
          </div>
        </details>
      )}
    </Section>
  );
}

function Review({ review: r, finding }: { review: SecurityReview; finding: SecurityFindingDetail }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const [sent, setSent] = useState(false);
  const [adding, setAdding] = useState(false);
  const [added, setAdded] = useState(false);
  const changed = r.status === "done" && r.stated_verdict !== r.verdict;
  return (
    <div className="flex min-w-0 flex-col gap-3 rounded-lg border p-3" data-testid="review">
      {reviewIsRunning(r) && (
        <p role="status" className="text-sm">
          {r.status === "queued" ? t("security.review.queued") : t("security.review.running", { count: r.checks })}
        </p>
      )}
      {r.status === "failed" && (
        <p role="status" className="text-sm text-destructive-text [overflow-wrap:anywhere]">
          {t("security.review.failed")} {translateOptional(`security.review.errors.${r.error_code}`, r.error_code)} {r.error}
        </p>
      )}
      {r.status === "done" && (
        <>
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={verdictVariant(r.verdict)}>{translateOptional(`security.review.verdicts.${r.verdict}`, r.verdict)}</Badge>
            <span className="text-sm text-muted-foreground">
              {t("security.review.confidence", { percent: r.confidence })} · {t("security.review.checks", { count: r.checks })}
            </span>
          </div>
          <OutsideText>{r.summary}</OutsideText>
          {r.warnings.length > 0 && (
            <ul className="flex flex-col gap-1 rounded-lg border border-warning/60 bg-warning/10 p-2 text-sm" data-testid="review-warnings">
              {r.warnings.map((w) => (
                <li key={w} className="flex items-start gap-2">
                  <TriangleAlert className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
                  {translateOptional(`security.review.warnings.${w}`, w)}
                </li>
              ))}
              {changed && <li className="pl-6">{t("security.review.stated", { verdict: translateOptional(`security.review.verdicts.${r.stated_verdict}`, r.stated_verdict), percent: r.stated_confidence })}</li>}
            </ul>
          )}
          {r.reasons.length > 0 && (
            <div className="flex flex-col gap-1">
              <h4 className="text-sm font-medium">{t("security.review.reasons")}</h4>
              <ul className="flex list-disc flex-col gap-1 pl-5 text-sm">
                {r.reasons.map((x, i) => (
                  <li key={i} className="[overflow-wrap:anywhere]">
                    {x.text}{" "}
                    {x.supported ? (
                      <span className="text-xs text-muted-foreground">{t("security.review.fromChecks", { list: x.checks.join(", ") })}</span>
                    ) : (
                      <Badge variant="warning">{t("security.review.unsupported")}</Badge>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {r.todo.length > 0 && (
            <div className="flex flex-col gap-1">
              <h4 className="text-sm font-medium">{t("security.review.todo")}</h4>
              <ol className="flex list-decimal flex-col gap-1 pl-5 text-sm">
                {r.todo.map((x, i) => (
                  <li key={i} className="[overflow-wrap:anywhere]">
                    {x}
                  </li>
                ))}
              </ol>
            </div>
          )}
          {r.suggested_note && !added && (
            <SecurityWrite block>
              <div className="flex flex-col gap-2" data-testid="review-suggested">
                <h4 className="text-sm font-medium">{t("security.review.suggested")}</h4>
                {adding ? (
                  <ReviewNoteForm initial={{ ...r.suggested_note, suggested: true }} values={{ host: finding.subject.type === "host" ? finding.subject.id : "", rule: finding.rule_id }} onDone={() => setAdding(false)} onSaved={() => setAdded(true)} />
                ) : (
                  <div className="flex flex-wrap items-center gap-2">
                    <OutsideText>{r.suggested_note.text}</OutsideText>
                    <Button type="button" size="sm" variant="outline" onClick={() => setAdding(true)}>
                      {t("security.review.addNote")}
                    </Button>
                  </div>
                )}
              </div>
            </SecurityWrite>
          )}
        </>
      )}
      <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
        {r.automatic ? t("security.review.byItself") : t("security.review.askedBy", { email: r.requested_by_email || t("security.review.somebody") })} · <DateTimeText value={r.requested_at} /> {r.model && `· ${r.model}`}
        {r.requests > 0 && ` · ${t("security.review.tokens", { input: formatNumber(r.input_tokens, locale), cached: formatNumber(r.cached_tokens, locale), output: formatNumber(r.output_tokens, locale) })}`}
      </p>
      {!reviewIsRunning(r) && (
        <div>
          <Button type="button" size="sm" variant="ghost" aria-expanded={sent} onClick={() => setSent((v) => !v)}>
            {sent ? t("security.review.hideSent") : t("security.review.showSent")}
          </Button>
        </div>
      )}
      {sent && <Sent findingId={r.finding_id} id={r.id} />}
    </div>
  );
}

/** Exactly what was sent, in order. Reading it is an audit event, so it is only loaded when somebody opens it. */
function Sent({ findingId, id }: { findingId: string; id: string }) {
  const q = useQuery(securityReviewQuery(findingId, id));
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <SentSteps steps={q.data.steps ?? []} />;
}

export function SentSteps({ steps, first = "finding" }: { steps: SecurityReviewStep[]; first?: "finding" | "question" }) {
  const { t } = useTranslation();
  if (steps.length === 0) return <p className="text-sm text-muted-foreground">{t("security.review.sentGone")}</p>;
  return (
    <ol className="flex flex-col gap-3" data-testid="review-sent">
      {steps.map((s) => (
        <li key={s.n} className="flex min-w-0 flex-col gap-1">
          <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
            {s.n}. {s.tool ? translateOptional(`security.review.tools.${s.tool}`, s.tool) : t(`security.review.tools.${first}`)} {Object.keys(s.input).length > 0 && <span className="font-mono">{JSON.stringify(s.input)}</span>}
          </p>
          <pre className="max-h-64 overflow-auto rounded-md bg-muted p-2 font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{s.output}</pre>
        </li>
      ))}
    </ol>
  );
}
