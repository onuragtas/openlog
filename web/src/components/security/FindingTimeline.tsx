// What openlog knows around a finding, ordered by time (docs/contracts/security.md §9, D-164). It is asked for with a button and read once,
// because the server audits every read and it is a dozen queries. Titles and details are text from the monitored systems.
import { useQuery } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { securityTimelineQuery, type SecurityTimelineEvent, type SecurityTimelineSource } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { parseApiTime } from "@/components/settings/time";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { translateOptional } from "@/i18n/dynamic";
import { formatDateTime, formatNumber } from "@/lib/format";
import { TIMELINE_WINDOWS, timelineDetails, type TimelineWindow } from "@/lib/security";
import { SecuritySeverityBadge } from "./parts";

export interface FindingTimelineProps {
  id: string;
  onOpenTrace: (traceId: string) => void;
  onOpenFinding: (id: string) => void;
}

export function FindingTimeline({ id, onOpenTrace, onOpenFinding }: FindingTimelineProps) {
  const { t } = useTranslation();
  const uid = useId();
  const [window, setWindow] = useState<TimelineWindow | null>(null);
  return (
    <Section title={t("security.timeline.title")} description={t("security.timeline.hint")}>
      <div className="flex flex-wrap items-center gap-2">
        {window === null ? (
          <Button type="button" size="sm" variant="outline" onClick={() => setWindow("1h")}>
            {t("security.timeline.show")}
          </Button>
        ) : (
          <>
            <Label htmlFor={`${uid}-window`} className="text-xs text-muted-foreground">
              {t("security.timeline.window")}
            </Label>
            <NativeSelect id={`${uid}-window`} className="h-8" value={window} onChange={(e) => setWindow(e.target.value as TimelineWindow)}>
              {TIMELINE_WINDOWS.map((w) => (
                <option key={w} value={w}>
                  {t(`security.timeline.windows.${w}`)}
                </option>
              ))}
            </NativeSelect>
          </>
        )}
      </div>
      {window !== null && <TimelineList id={id} window={window} onOpenTrace={onOpenTrace} onOpenFinding={onOpenFinding} />}
    </Section>
  );
}

/** Why the list may be missing something: sources that failed, were cut or do not exist here. */
function SourceNotes({ sources }: { sources: SecurityTimelineSource[] }) {
  const { t } = useTranslation();
  const name = (s: SecurityTimelineSource) => translateOptional(`security.timeline.sources.${s.source}`, s.source);
  const failed = sources.filter((s) => s.status === "failed");
  const cut = sources.filter((s) => s.truncated);
  const missing = sources.filter((s) => s.status === "unavailable");
  return (
    <div className="flex flex-col gap-1 text-xs text-muted-foreground" data-testid="timeline-notes">
      {failed.map((s) => (
        <p key={s.source} role="alert" className="text-destructive">
          {t("security.timeline.failed", { source: name(s), message: s.message })}
        </p>
      ))}
      {cut.length > 0 && <p>{t("security.timeline.cut", { sources: cut.map(name).join(", ") })}</p>}
      {missing.length > 0 && <p>{t("security.timeline.missing", { sources: missing.map(name).join(", ") })}</p>}
    </div>
  );
}

function TimelineList({ id, window, onOpenTrace, onOpenFinding }: FindingTimelineProps & { window: TimelineWindow }) {
  const { t } = useTranslation();
  const q = useQuery(securityTimelineQuery(id, window));
  const [hidden, setHidden] = useState<readonly string[]>([]);
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const present = q.data.sources.filter((s) => s.count > 0);
  const events = q.data.events.filter((e) => !hidden.includes(e.source));
  return (
    <div className="flex flex-col gap-3" data-testid="finding-timeline">
      <p className="rounded-md border border-warning/40 bg-warning/10 p-2 text-sm">{t("security.timeline.correlation")}</p>
      {q.data.scope.addresses.length > 0 && <p className="text-xs text-muted-foreground">{t("security.timeline.addresses", { addresses: q.data.scope.addresses.join(", ") })}</p>}
      <div role="group" aria-label={t("security.timeline.filter")} className="flex flex-wrap gap-2">
        {present.map((s) => {
          const on = !hidden.includes(s.source);
          return (
            <Button key={s.source} type="button" size="sm" variant={on ? "secondary" : "outline"} aria-pressed={on} onClick={() => setHidden((h) => (on ? [...h, s.source] : h.filter((x) => x !== s.source)))}>
              {translateOptional(`security.timeline.sources.${s.source}`, s.source)} ({s.count})
            </Button>
          );
        })}
      </div>
      <SourceNotes sources={q.data.sources} />
      {q.data.truncated && <p className="text-xs text-muted-foreground">{t("security.timeline.truncated")}</p>}
      {events.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.timeline.empty")}</p>
      ) : (
        <ol className="flex flex-col gap-3">
          {events.map((e, i) => (
            <TimelineEvent key={`${e.time}-${e.type}-${i}`} event={e} onOpenTrace={onOpenTrace} onOpenFinding={onOpenFinding} />
          ))}
        </ol>
      )}
    </div>
  );
}

function TimelineEvent({ event: e, onOpenTrace, onOpenFinding }: { event: SecurityTimelineEvent } & Omit<FindingTimelineProps, "id">) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const at = (v: string) => formatDateTime(parseApiTime(v), locale);
  const own = e.relation === "this";
  const facts = [e.service && t("security.timeline.service", { name: e.service }), e.address && t("security.timeline.address", { address: e.address }), ...timelineDetails(e).map((d) => `${translateOptional(`security.timeline.details.${d.key}`, d.key)}: ${d.value}`)].filter(Boolean);
  return (
    <li className={`flex min-w-0 flex-col gap-1 border-l-2 pl-3 ${own ? "border-primary" : ""}`} data-testid="timeline-event">
      <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
        <time dateTime={e.time}>{e.not_before ? t("security.timeline.between", { from: at(e.not_before), to: at(e.time) }) : e.until ? `${at(e.time)} – ${at(e.until)}` : at(e.time)}</time>
        <span className="text-sm font-medium text-foreground">{translateOptional(`security.timeline.types.${e.type}`, e.type)}</span>
        {e.count > 1 && <span>{t("security.timeline.times", { count: e.count, n: formatNumber(e.count, locale) })}</span>}
        {e.severity && <SecuritySeverityBadge severity={e.severity} />}
        <Badge variant={own ? "default" : "outline"}>{translateOptional(`security.timeline.relations.${e.relation}`, e.relation)}</Badge>
        {e.details.during_deployment === "true" && <Badge variant="secondary">{t("changes.duringDeployment")}</Badge>}
        {e.details.new === "true" && <Badge variant="warning">{t("security.timeline.newError")}</Badge>}
      </p>
      {e.title && <p className="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{e.title}</p>}
      {facts.length > 0 && <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{facts.join(" · ")}</p>}
      <div className="flex flex-wrap gap-3 text-xs">
        {e.trace_id && (
          <button type="button" className="text-primary underline underline-offset-2" onClick={() => onOpenTrace(e.trace_id)}>
            {t("security.timeline.openTrace")}
          </button>
        )}
        {e.finding_id && !own && (
          <button type="button" className="text-primary underline underline-offset-2" onClick={() => onOpenFinding(e.finding_id)}>
            {t("security.timeline.openFinding")}
          </button>
        )}
      </div>
    </li>
  );
}
