// How a sudden change is said (docs/contracts/alerting.md §8): the same words as in the messages and on the phone.
import type { TFunction } from "i18next";
import type { Anomaly, AnomalySignal, AnomalyUnit } from "@/api/anomalies";
import { formatValue, type UnitKind } from "@/lib/format";

/** The chart's unit, and what a value is multiplied with for it. */
export const ANOMALY_UNITS: Record<AnomalyUnit, { kind: UnitKind; factor: number }> = {
  ms: { kind: "ms", factor: 1 },
  percent: { kind: "percent", factor: 0.01 },
  bytes_per_second: { kind: "bytesPerSec", factor: 1 },
  per_minute: { kind: "number", factor: 1 },
  count: { kind: "number", factor: 1 },
};

export function anomalyValue(v: number, unit: AnomalyUnit, t: TFunction, locale: string): string {
  const u = ANOMALY_UNITS[unit];
  const text = formatValue(v * u.factor, u.kind, locale);
  return unit === "per_minute" ? t("anomalies.perMinute", { value: text }) : text;
}

export const anomalySignal = (s: AnomalySignal, t: TFunction): string => t(`anomalies.signals.${s}`);

/** "checkout: response time went up". */
export function anomalyTitle(a: Pick<Anomaly, "subject" | "signal" | "direction">, t: TFunction): string {
  return t(a.direction === "down" ? "anomalies.titleDown" : "anomalies.titleUp", { subject: a.subject.name, signal: anomalySignal(a.signal, t) });
}

/** "normally at most 320 ms": the edge that was crossed. */
export function anomalyNormal(a: Pick<Anomaly, "direction" | "normal_low" | "normal_high" | "unit">, t: TFunction, locale: string): string {
  return a.direction === "down"
    ? t("anomalies.normalLow", { value: anomalyValue(a.normal_low, a.unit, t, locale) })
    : t("anomalies.normalHigh", { value: anomalyValue(a.normal_high, a.unit, t, locale) });
}
