// The reviewer of the installation (docs/contracts/security-review.md §11, D-184): whether it is there, what is missing, and the command for what only a
// person at the server can do. Of the tool's sign-in openlog knows no more than yes or no.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { securityReviewSettingsQuery, testSecurityReviewSettings, type SecurityOwnReviewer, type SecurityReviewer } from "@/api/security-review";
import { CopyCommand } from "@/components/onboarding/CopyCommand";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { noticeCommand } from "@/lib/update-commands";
import { reviewerCommand } from "@/lib/reviewer-setup";
import { SecurityWrite } from "./parts";

/** saved: this is what the server uses, and not only a choice in the form. */
export function OwnReviewer({ own, saved }: { own: SecurityOwnReviewer; saved: boolean }) {
  const { t } = useTranslation();
  const connected = own.reviewers.filter((r) => r.connected);
  if (own.set_up && !own.available)
    return (
      <p role="note" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2 text-sm" data-testid="own-reviewer">
        {t("security.review.own.notAllowed")}
      </p>
    );
  if (!own.set_up || connected.length === 0)
    return (
      <div className="flex min-w-0 flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm" data-testid="own-reviewer">
        <p>{t(own.set_up ? "security.review.own.notConnected" : "security.review.own.notSetUp")}</p>
        <CopyCommand code={noticeCommand("compose_changes_pending")!.command} label={t("security.review.own.command")} />
        <p className="text-muted-foreground">{t("security.review.own.installerHint")}</p>
      </div>
    );
  return (
    <div className="flex min-w-0 flex-col gap-3" data-testid="own-reviewer">
      {connected.map((r) => (
        <ReviewerCard key={r.instance} reviewer={r} saved={saved} />
      ))}
    </div>
  );
}

function ReviewerCard({ reviewer: r, saved }: { reviewer: SecurityReviewer; saved: boolean }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const test = useMutation({
    mutationFn: testSecurityReviewSettings,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: securityReviewSettingsQuery().queryKey }),
  });
  const claude = r.tool === "claude-code";
  const working = r.state === "ready" || r.state === "busy_machine";
  const signIn = reviewerCommand(r.instance, "sign-in");
  const status = reviewerCommand(r.instance, "status");
  const testing = !!r.test && !r.test.finished_at;
  return (
    <div className="flex min-w-0 flex-col gap-3 rounded-lg border p-3 text-sm">
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant={working ? "success" : "warning"}>{translateOptional(`security.review.own.states.${r.state}`, r.state)}</Badge>
        <span className="[overflow-wrap:anywhere]">{r.instance}</span>
      </div>
      <dl className="grid gap-x-4 gap-y-1 sm:grid-cols-[max-content_1fr]">
        {claude && (
          <>
            <dt className="text-muted-foreground">Claude Code</dt>
            <dd>{r.tool_version || t("security.review.own.notInstalled")}</dd>
            {(working || r.state === "signed_out") && r.tool_version && (
              <>
                <dt className="text-muted-foreground">{t("security.review.own.signedIn")}</dt>
                <dd>{t(working ? "security.review.own.yes" : "security.review.own.no")}</dd>
              </>
            )}
          </>
        )}
        <dt className="text-muted-foreground">{t("security.review.own.lastJob")}</dt>
        <dd>{r.last_job_at ? <DateTimeText value={r.last_job_at} /> : t("security.review.own.never")}</dd>
      </dl>
      {r.state === "idle" && <p className="text-muted-foreground">{t("security.review.own.idle")}</p>}
      {claude && (r.state === "signed_out" || r.state === "idle" || r.state === "not_installed" || r.state === "installing") && (
        <div className="flex min-w-0 flex-col gap-2">
          <p>{t("security.review.own.signIn")}</p>
          {signIn ? <CopyCommand code={signIn} label={t("security.review.own.command")} testId="reviewer-sign-in" /> : <p>{t("security.review.own.noCommand")}</p>}
          <p className="text-muted-foreground">{t("security.review.own.signInHint")}</p>
        </div>
      )}
      {(r.state === "tool_failed" || r.state === "install_failed") && status && <CopyCommand code={status} label={t("security.review.own.command")} />}
      {saved && (
        <div className="flex flex-wrap items-center gap-3">
          <SecurityWrite>
            <Button type="button" size="sm" variant="outline" disabled={test.isPending || testing} onClick={() => test.mutate()}>
              {t("security.review.own.test")}
            </Button>
          </SecurityWrite>
          <FormError error={test.error} />
          {r.test && (testing || !r.test.ok || working) && (
            <p role="status" data-testid="reviewer-test" className={testing ? "text-muted-foreground" : r.test.ok ? "text-success-text" : "text-destructive-text"}>
              {testing
                ? t("security.review.own.testing")
                : r.test.ok
                  ? t("security.review.settings.testOk", { model: r.test.model || r.tool, seconds: (r.test.milliseconds / 1000).toFixed(1) })
                  : translateOptional(`security.review.own.states.${r.test.error_code}`, "") || translateOptional(`security.review.errors.${r.test.error_code}`, r.test.error_code)}
            </p>
          )}
        </div>
      )}
      <p className="text-xs text-muted-foreground">{t("security.review.own.testHint")}</p>
    </div>
  );
}
