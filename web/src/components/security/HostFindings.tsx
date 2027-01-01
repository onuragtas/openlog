// The open findings on one host, most severe first. They come from the system log and from scans as well, so a host without a sensor has
// them too, and its page must not look clean.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { securityFindingsQuery } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { buttonVariants } from "@/components/ui/button";
import { findingTitle } from "@/lib/rule-text";
import { FindingStatusBadge, SecurityLoadError, SecuritySeverityBadge } from "./parts";

const SHOWN = 10;

export function HostFindings({ hostId }: { hostId: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const q = useQuery(securityFindingsQuery({ status: "open,acknowledged", subject_type: "host", subject_id: hostId }, { sort: "severity", dir: "desc", limit: SHOWN, offset: 0 }));
  return (
    <Section title={t("security.host.findings")}>
      {q.isPending ? (
        <LoadingState className="py-4" />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.findings.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.host.noFindings")}</p>
      ) : (
        <>
          <ul className="divide-y" data-testid="host-findings">
            {q.data.findings.map((f) => (
              <li key={f.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2 text-sm">
                <SecuritySeverityBadge severity={f.severity} />
                <Link to="/security/findings/$id" params={{ id: f.id }} className="min-w-0 font-medium [overflow-wrap:anywhere] hover:underline">
                  {findingTitle(f, locale)}
                </Link>
                {f.status !== "open" && <FindingStatusBadge status={f.status} />}
                <span className="ml-auto text-xs text-muted-foreground">
                  <DateTimeText value={f.last_seen_at} relative />
                </span>
              </li>
            ))}
          </ul>
          {q.data.total > SHOWN && (
            <Link to="/security/findings" search={{ subject_type: "host", subject_id: hostId }} className={buttonVariants({ size: "sm", variant: "outline", className: "w-fit" })}>
              {t("security.host.openFindings", { count: q.data.total })}
            </Link>
          )}
        </>
      )}
    </Section>
  );
}
