// Small pieces the Security screens share. Text of a finding comes from attackers and scanners: every piece renders it as a text node,
// and nothing but ReferenceList makes a link.
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useMe } from "@/api/account";
import { ApiError } from "@/api/client";
import { can } from "@/api/roles";
import { securityRulesQuery, type SecurityDeployment, type SecurityFindingStatus } from "@/api/security";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { translateOptional } from "@/i18n/dynamic";
import { ruleText } from "@/lib/rule-text";
import { safeReference, securitySeverityVariant } from "@/lib/security";
import { cn } from "@/lib/utils";

export function SecuritySeverityBadge({ severity }: { severity: string }) {
  return <Badge variant={securitySeverityVariant(severity)}>{translateOptional(`security.severity.${severity}`, severity)}</Badge>;
}

export function FindingStatusBadge({ status }: { status: SecurityFindingStatus }) {
  const { t } = useTranslation();
  const variant = status === "open" ? "warning" : status === "resolved" ? "success" : status === "accepted" ? "outline" : "muted";
  return <Badge variant={variant}>{t(`security.status.${status}`)}</Badge>;
}

/** Every change of the finding happened next to a deployment. A hint and not an explanation, so it never replaces anything. */
export function DeploymentLabel({ deployments }: { deployments: SecurityDeployment[] | undefined }) {
  const { t } = useTranslation();
  if (!deployments?.length) return null;
  return <Badge variant="secondary">{t("changes.duringDeployment")}</Badge>;
}

/** The fix target, marked when it has passed. */
export function DueText({ dueAt, overdue }: { dueAt: string | null; overdue: boolean }) {
  const { t } = useTranslation();
  if (!dueAt) return <span className="text-muted-foreground">{t("security.noTarget")}</span>;
  return (
    <span className="inline-flex flex-wrap items-center gap-1.5">
      <DateTimeText value={dueAt} relative />
      {overdue && <Badge variant="destructive">{t("security.overdue")}</Badge>}
    </span>
  );
}

/** Text from outside, as it is: line breaks stay, markup is shown and long words break instead of widening the page. */
export function OutsideText({ children, className }: { children: string; className?: string }) {
  return <p className={cn("text-sm break-words whitespace-pre-wrap [overflow-wrap:anywhere]", className)}>{children}</p>;
}

/** References as links when they are http(s) addresses, and as plain text when they are anything else. */
export function ReferenceList({ references }: { references: readonly string[] }) {
  return (
    <ul className="flex flex-col gap-1 text-sm">
      {references.map((ref, i) => {
        const href = safeReference(ref);
        return (
          <li key={i} className="[overflow-wrap:anywhere]">
            {href ? (
              <a href={href} target="_blank" rel="noopener noreferrer" className="text-primary underline underline-offset-2">
                {ref}
              </a>
            ) : (
              ref
            )}
          </li>
        );
      })}
    </ul>
  );
}

/** The notice that the licence of a scanner's data asks for. It comes from the server and ends with the address of the licence. */
export function SourceNotice({ notice }: { notice: string | undefined }) {
  if (!notice) return null;
  const at = notice.lastIndexOf("https://");
  const href = at < 0 ? null : safeReference(notice.slice(at));
  return (
    <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]" data-testid="source-notice">
      {href ? notice.slice(0, at) : notice}
      {href && (
        <a href={href} target="_blank" rel="noopener noreferrer" className="underline underline-offset-2">
          {notice.slice(at)}
        </a>
      )}
    </p>
  );
}

/** A change in this area: hidden from a role that may not make it, disabled with the reason in a read-only organization. */
export function SecurityWrite({ children, block }: { children: ReactNode; block?: boolean }) {
  const me = useMe();
  return can(me.data?.role, "security.write") ? <WriteGuard block={block}>{children}</WriteGuard> : null;
}

/** Why a list is not there. A server that is older than the list answers 404, and trying again will not change that. */
export function SecurityLoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const { t } = useTranslation();
  if (error instanceof ApiError && error.status === 404) return <EmptyState>{t("security.notOffered")}</EmptyState>;
  return <ErrorState error={error} onRetry={onRetry} />;
}

/** The title of a rule by its id, and the id itself for one that is gone or stands for several. */
export function useRuleName() {
  const { i18n } = useTranslation();
  const rules = useQuery(securityRulesQuery());
  return (id: string) => ruleText(id, i18n.resolvedLanguage ?? "en")?.title ?? (rules.data?.rules.find((r) => r.id === id)?.title || id);
}
