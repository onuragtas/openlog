import { useState } from "react";
import { useTranslation } from "react-i18next";
import { niceMax } from "@/lib/mini-chart";
import { useElementWidth } from "@/lib/media";

const AXIS = 16;

/** Findings by day: opened ones upwards, fixed ones downwards, so that the direction says the same as the color. */
export function DayBars({ days, opened, fixed, label, height = 104 }: { days: readonly string[]; opened: readonly number[]; fixed: readonly number[]; label: string; height?: number }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const [ref, width] = useElementWidth<HTMLDivElement>();
  const [at, setAt] = useState<number>();
  const max = Math.max(1, niceMax(Math.max(0, ...opened, ...fixed)));
  const n = days.length;
  const slot = width / Math.max(1, n);
  const bar = Math.min(12, Math.max(2, slot - 2));
  const mid = Math.round((height - AXIS) / 2);
  const h = (v: number) => (v > 0 ? Math.max(2, (v / max) * (mid - 2)) : 0);
  const date = new Intl.DateTimeFormat(locale, { day: "numeric", month: "short", timeZone: "UTC" });
  return (
    <div
      ref={ref}
      role="img"
      aria-label={label}
      className="relative w-full touch-pan-y select-none"
      style={{ height }}
      onPointerMove={(e) => {
        const i = Math.floor((e.clientX - e.currentTarget.getBoundingClientRect().left) / slot);
        setAt(i >= 0 && i < n ? i : undefined);
      }}
      onPointerLeave={() => setAt(undefined)}
    >
      {width > 0 && (
        <svg width={width} height={height} aria-hidden="true" className="block">
          {at !== undefined && <rect x={at * slot} y={0} width={slot} height={height - AXIS} fill="var(--chart-grid)" />}
          {days.map((d, i) => (
            <g key={d}>
              <rect x={i * slot + (slot - bar) / 2} y={mid - h(opened[i] ?? 0)} width={bar} height={h(opened[i] ?? 0)} rx={1} fill="var(--series-2)" />
              <rect x={i * slot + (slot - bar) / 2} y={mid + 1} width={bar} height={h(fixed[i] ?? 0)} rx={1} fill="var(--primary)" />
            </g>
          ))}
          <line x1={0} x2={width} y1={mid + 0.5} y2={mid + 0.5} stroke="var(--chart-axis)" strokeOpacity={0.5} />
          {[0, n - 1].map((i) => (
            <text key={i} x={i === 0 ? 0 : width} y={height - 3} textAnchor={i === 0 ? "start" : "end"} fontSize={10} fill="var(--chart-axis)">
              {days[i] && date.format(Date.parse(days[i]))}
            </text>
          ))}
        </svg>
      )}
      {at !== undefined && (
        <div className="pointer-events-none absolute -top-2 z-20 w-max rounded-md border bg-card px-2.5 py-1.5 text-xs shadow-md" style={at > n / 2 ? { right: width - at * slot + 8 } : { left: (at + 1) * slot + 8 }}>
          {t("overview.security.day", { day: date.format(Date.parse(days[at]!)), opened: opened[at] ?? 0, fixed: fixed[at] ?? 0 })}
        </div>
      )}
    </div>
  );
}
