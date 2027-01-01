// Small pieces the Security screens share. Text of a finding comes from attackers and scanners: every piece renders it as a text node,
// and nothing but ReferenceList makes a link.
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useMe } from "@/api/account";
import { ApiError } from "@/api/client";
import { can } from "@/api/roles";
import type { SecurityFindingStatus } from "@/api/security";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { translateOptional } from "@/i18n/dynamic";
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
