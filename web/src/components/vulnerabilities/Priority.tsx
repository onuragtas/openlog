// What decides how soon a finding should be fixed (api.md "Vulnerabilities", D-159). The order itself is the server's.
import { useTranslation } from "react-i18next";
import type { VulnAnswer, VulnCatalogStatus } from "@/api/vulnerabilities";
import { Badge } from "@/components/ui/badge";
import { formatDateTime } from "@/lib/format";
import { timeOf } from "@/lib/list";

export interface PriorityFacts {
  exploited?: VulnAnswer;
  exploited_since?: string | null;
  ransomware?: boolean;
  running?: VulnAnswer;
  exposed?: VulnAnswer;
  evidence?: string;
}

/** The three answers, each said in words: "unknown" looks different from "no", and a server older than them shows nothing. */
export function PriorityBadges({ facts }: { facts: PriorityFacts }) {
  const { t } = useTranslation();
  if (!facts.exploited || !facts.running || !facts.exposed) return <span className="text-muted-foreground">–</span>;
  const since = facts.exploited_since ? t("vulnerabilities.priority.since", { date: facts.exploited_since }) : undefined;
  const variant = (a: VulnAnswer, yes: "destructive" | "warning") => (a === "yes" ? yes : a === "no" ? "muted" : "outline");
  return (
    <div className="flex flex-wrap gap-1" data-testid="vuln-priority">
      <Badge variant={variant(facts.exploited, "destructive")} title={since}>{t(`vulnerabilities.priority.exploited.${facts.exploited}`)}</Badge>
      {facts.ransomware && <Badge variant="destructive">{t("vulnerabilities.priority.ransomware")}</Badge>}
      <Badge variant={variant(facts.running, "warning")} title={facts.evidence || undefined}>{t(`vulnerabilities.priority.running.${facts.running}`)}</Badge>
      <Badge variant={variant(facts.exposed, "warning")} title={facts.evidence || undefined}>{t(`vulnerabilities.priority.exposed.${facts.exposed}`)}</Badge>
    </div>
  );
}

export function PriorityHint() {
  const { t } = useTranslation();
  return <p className="text-xs text-muted-foreground">{t("vulnerabilities.priority.hint")}</p>;
}

/** How fresh each priority feed is. "Not known to be exploited" means little when nobody has asked. */
export function FeedStatus({ feeds }: { feeds: VulnCatalogStatus["feeds"] }) {
  const { t, i18n } = useTranslation();
  if (!feeds) return null; // a server older than the feeds
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <ul className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground" data-testid="vuln-feeds">
      {(["kev", "epss"] as const).map((source) => {
        const feed = feeds.find((f) => f.source === source);
        const at = timeOf(feed?.succeeded_at);
        return (
          <li key={source}>
            {t(`vulnerabilities.feeds.${source}`)}: {at === null ? t("vulnerabilities.feeds.never") : t("vulnerabilities.feeds.synced", { at: formatDateTime(at, locale), entries: feed!.count.toLocaleString(locale) })}
            {feed?.error && <span className="text-warning-text"> · {t("vulnerabilities.feeds.failed", { error: feed.error })}</span>}
          </li>
        );
      })}
    </ul>
  );
}
