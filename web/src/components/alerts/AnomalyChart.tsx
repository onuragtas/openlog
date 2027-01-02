// The curve of a sudden change with its normal range shaded: what it did, what was expected, and when a deployment was.
import { useTranslation } from "react-i18next";
import type { AnomalyDetail } from "@/api/anomalies";
import { TimeSeriesChart, type ChartMarker } from "@/components/TimeSeriesChart";
import { ANOMALY_UNITS, anomalySignal } from "@/lib/anomalies";
import { parseApiTime } from "@/components/settings/time";
import { paletteColor } from "@/lib/utils";

export function AnomalyChart({ anomaly: a, height = 280 }: { anomaly: AnomalyDetail; height?: number }) {
  const { t } = useTranslation();
  const names = { value: t("anomalies.detail.value"), high: t("anomalies.detail.high"), low: t("anomalies.detail.low") };
  const { kind, factor } = ANOMALY_UNITS[a.unit];
  const line = (label: string, pick: (p: AnomalyDetail["series"][number]) => number | null) => ({
    label,
    points: a.series.map((p): [number, number] => {
      const v = pick(p);
      return [parseApiTime(p.t), v === null ? NaN : v * factor];
    }),
  });
  if (a.series.length === 0) return <p className="text-sm text-muted-foreground">{t("anomalies.detail.noCurve")}</p>;
  const markers: ChartMarker[] = [];
  // Two labels a few minutes apart would lie on each other, and the curve shows by itself where it began.
  if (a.deployment) markers.push({ t: parseApiTime(a.deployment.at), label: t("anomalies.detail.deployed", { version: a.deployment.version }) });
  else markers.push({ t: parseApiTime(a.started_at), label: t("anomalies.detail.began") });
  if (a.ended_at) markers.push({ t: parseApiTime(a.ended_at), label: t("anomalies.detail.ended") });
  return (
    <TimeSeriesChart
      title={t("anomalies.detail.curve", { signal: anomalySignal(a.signal, t) })}
      unit={kind}
      height={height}
      series={[line(names.value, (p) => p.value), line(names.high, (p) => p.normal_high), line(names.low, (p) => p.normal_low)]}
      order={[names.value, names.high, names.low]}
      band={{ high: names.high, low: names.low }}
      colorFor={(label, theme) => (label === names.value ? paletteColor(0, theme) : theme === "dark" ? "#6b7280" : "#9ca3af")}
      markers={markers}
    />
  );
}
