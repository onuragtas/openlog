// The value an incident is about, with its limit: is it rising, did it pass, is it over. It is the rule's own evaluation history
// (alerting.md §3.6), so the line is exactly what was compared, for every type of rule that has a value.
import { useQuery } from "@tanstack/react-query";
import { lazy, Suspense, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { incidentEvaluationsQuery, type AlertIncident } from "@/api/alerts";
import { Skeleton } from "@/components/ui/skeleton";
import { historyChartData } from "@/lib/alert-history";
import { chartWindow, incidentMetric } from "@/lib/incidents";
import { Section } from "./fields";

const PreviewChart = lazy(() => import("./PreviewChart").then((m) => ({ default: m.PreviewChart })));

const parse = (s: string) => Date.parse(s.replace(/(\.\d{3})\d+/, "$1"));

export function IncidentChart({ incident: inc }: { incident: AlertIncident }) {
  const { t } = useTranslation();
  const { from, to } = chartWindow(inc);
  const q = useQuery({ ...incidentEvaluationsQuery(inc.rule_id ?? "", from, to), throwOnError: false });
  const data = useMemo(() => {
    if (!q.data) return null;
    const mine = q.data.series.filter((s) => s.series_key === inc.series_key);
    return historyChartData({ ...q.data, evaluations: [], series: mine }, inc.subject || inc.rule_name);
  }, [q.data, inc.series_key, inc.subject, inc.rule_name]);
  // The chart supports the page: a server without the history has the rest of it.
  if (q.isError) return null;
  const points = data?.series[0]?.points ?? [];
  const title = t("alerts.incident.chart", { metric: incidentMetric(inc, t) ?? inc.rule_name });
  return (
    <Section title={title}>
      {q.isPending ? (
        <Skeleton className="h-56" />
      ) : points.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("alerts.incident.chartNone")}</p>
      ) : (
        <div data-testid="incident-chart">
          <Suspense fallback={<Skeleton className="h-56" />}>
            <PreviewChart
              series={data!.series}
              unit={inc.measure?.unit === "percent" ? "percent" : inc.measure?.unit === "ms" ? "ms" : "number"}
              threshold={inc.threshold}
              recoveryThreshold={null}
              bands={[{ from: parse(inc.opened_at), to: inc.resolved_at ? parse(inc.resolved_at) : parse(q.data.to) }]}
              fires={[parse(inc.opened_at)]}
              from={parse(q.data.from)}
              to={parse(q.data.to)}
              title={title}
              height={220}
              bandLabel={t("alerts.incident.chartBand")}
            />
          </Suspense>
        </div>
      )}
    </Section>
  );
}
