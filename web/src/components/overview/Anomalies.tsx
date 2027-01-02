import { useTranslation } from "react-i18next";
import type { Overview, OverviewAnomalyChart, OverviewRange } from "@/api/overview";
import { LineChart, Swatch } from "@/components/overview/LineChart";
import { More, NotRead, Section, To } from "@/components/overview/parts";
import { Badge } from "@/components/ui/badge";
import { anomalyBadge, clock, parseTs, signalName, signalValue } from "@/lib/overview";

function AnomalyCard({ item, range }: { item: OverviewAnomalyChart; range: OverviewRange }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const a = item.anomaly;
  const over = a.state === "ended";
  const fmt = (v: number | null) => signalValue(v, a.unit, t, locale);
  const title = `${a.subject.name} · ${signalName(a.signal, t)}`;
  const text = t(over ? "overview.anomalies.ended" : "overview.anomalies.now", { value: fmt(a.value), low: fmt(a.normal_low), high: fmt(a.normal_high) });
  const series = item.series ?? [];
  return (
    <div className="flex min-w-0 flex-col gap-2 rounded-lg border p-3">
      <div className="flex items-start justify-between gap-2">
        <h3 className="min-w-0 text-sm font-medium break-words">
          <To target={{ to: "/anomalies/$id", params: { id: a.id } }} range={range} className="hover:underline">
            {title}
          </To>
        </h3>
        <Badge variant={over ? "success" : a.severity === "critical" ? "destructive" : "warning"} className="shrink-0">
          {anomalyBadge(a, t, locale)}
        </Badge>
      </div>
      <LineChart
        times={series.map((p) => p.t)}
        lines={[{ key: "value", name: t("overview.anomalies.value"), color: over ? "var(--primary)" : "var(--series-2)", values: series.map((p) => p.value) }]}
        band={{ name: t("overview.anomalies.normal"), low: series.map((p) => p.normal_low ?? null), high: series.map((p) => p.normal_high ?? null) }}
        format={fmt}
        zero={false}
        height={84}
        label={`${title}. ${text}`}
      />
      <p className="text-sm text-muted-foreground">{text}</p>
    </div>
  );
}

export function SuddenChanges({ data, range, now, className }: { data: Overview; range: OverviewRange; now: number; className?: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const s = data.anomalies;
  if (!s) return null;
  const c = s.coverage;
  const until = c?.learning_until ? clock(parseTs(c.learning_until), now, locale) : "";
  const learning = !!c && c.learning > 0 && until !== "";
  return (
    <Section id="anomalies" title={t("overview.anomalies.title")} className={className} aside={<More target={{ to: "/anomalies" }} range={range}>{t("overview.anomalies.all")}</More>}>
      {s.state === "failed" ? (
        <NotRead />
      ) : (
        <>
          {s.items.length > 0 && (
            <>
              <div className="grid grid-cols-1 gap-3 md:grid-cols-[repeat(auto-fit,minmax(16rem,1fr))]">
                {s.items.map((x) => (
                  <AnomalyCard key={x.anomaly.id} item={x} range={range} />
                ))}
              </div>
              <p className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                <span className="inline-flex items-center gap-1.5">
                  <Swatch band />
                  {t("overview.anomalies.normal")}, {t("overview.anomalies.hint")}
                </span>
                {learning && <span>{t("overview.anomalies.learningSome", { count: c.learning, time: until })}</span>}
              </p>
            </>
          )}
          {s.items.length === 0 && (
            <p className="text-sm text-muted-foreground">
              {c?.state === "off" || c?.state === "starting" ? t(`anomalies.coverage.${c.state}`) : !learning && !c?.watched ? t("anomalies.coverage.starting") : ""}
              {c && c.watched > 0 ? t("overview.anomalies.none", { count: c.watched }) : ""} {learning && (c.watched > 0 ? t("overview.anomalies.learningSome", { count: c.learning, time: until }) : t("overview.anomalies.learning", { time: until }))}
            </p>
          )}
        </>
      )}
    </Section>
  );
}
