// A small chart of the start page: a few lines over a band, with a crosshair. It is drawn at a fixed height, so nothing moves when the
// data comes, and it is an image with a description for a screen reader.
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { bandPath, extent, linePath, niceMax, type Values } from "@/lib/mini-chart";
import { useElementWidth } from "@/lib/media";
import { cn } from "@/lib/utils";

export interface ChartLine {
  key: string;
  name: string;
  /** A CSS color. */
  color: string;
  values: Values;
  dashed?: boolean;
}

export interface LineChartProps {
  /** Unix ms of each value. */
  times: readonly number[];
  lines: readonly ChartLine[];
  band?: { name: string; low: Values; high: Values };
  format: (v: number) => string;
  /** The most the axis can show, such as 1 for a share. */
  cap?: number;
  bytes?: boolean;
  /** Start the axis at zero (default). Without it the chart shows the shape of a small change. */
  zero?: boolean;
  height?: number;
  label: string;
  className?: string;
}

const AXIS = 16;
const TOP = 6;

export function LineChart({ times, lines, band, format, cap, bytes, zero = true, height = 104, label, className }: LineChartProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const [ref, width] = useElementWidth<HTMLDivElement>();
  const [at, setAt] = useState<number>();
  const range = extent([...lines.map((l) => l.values), ...(band ? [band.low, band.high] : [])]);
  const n = times.length;

  let lo = 0;
  let hi = 1;
  if (range) {
    if (zero) hi = Math.min(cap ?? Infinity, niceMax(range[1], bytes));
    else {
      const pad = (range[1] - range[0]) * 0.12 || Math.abs(range[1]) * 0.1 || 1;
      [lo, hi] = [Math.max(0, range[0] - pad), range[1] + pad];
    }
  }
  const ticks = zero ? [0, hi / 2, hi] : [];
  const left = zero ? Math.max(...ticks.map((v) => format(v).length)) * 6.2 + 8 : 0;
  const plotW = Math.max(1, width - left - 2);
  const plotH = height - AXIS - TOP;
  const x = (i: number) => left + (n > 1 ? (i / (n - 1)) * plotW : plotW / 2);
  const y = (v: number) => TOP + plotH * (1 - (Math.min(Math.max(v, lo), hi) - lo) / (hi - lo || 1));

  const span = n > 1 ? times[n - 1]! - times[0]! : 0;
  const long = span > 2 * 86_400_000;
  const tickTime = new Intl.DateTimeFormat(locale, long ? { weekday: "short", day: "numeric" } : { hour: "2-digit", minute: "2-digit", hour12: false });
  const fullTime = new Intl.DateTimeFormat(locale, { ...(span > 82_800_000 ? { weekday: "short", day: "numeric", month: "short" } : {}), hour: "2-digit", minute: "2-digit", hour12: false });
  const marks = n > 1 ? [0, Math.round((n - 1) / 2), n - 1] : [];

  const move = (clientX: number, box: DOMRect) => {
    const i = Math.round(((clientX - box.left - left) / plotW) * (n - 1));
    setAt(i >= 0 && i < n ? i : undefined);
  };
  const shown = at === undefined ? [] : lines.flatMap((l) => (l.values[at] == null ? [] : [{ ...l, v: l.values[at] }]));
  const bandAt = at !== undefined && band && band.low[at] != null && band.high[at] != null ? ([band.low[at], band.high[at]] as const) : undefined;

  return (
    <div
      ref={ref}
      role="img"
      aria-label={label}
      className={cn("relative w-full touch-pan-y select-none", className)}
      style={{ height }}
      onPointerMove={(e) => range && move(e.clientX, e.currentTarget.getBoundingClientRect())}
      onPointerLeave={() => setAt(undefined)}
      data-testid="overview-chart"
    >
      {width > 0 && range && (
        <svg width={width} height={height} aria-hidden="true" className="block overflow-visible">
          {ticks.map((v) => (
            <g key={v}>
              <line x1={left} x2={width} y1={y(v)} y2={y(v)} stroke="var(--chart-grid)" />
              <text x={left - 6} y={y(v) + 3.5} textAnchor="end" fontSize={10} fill="var(--chart-axis)">
                {format(v)}
              </text>
            </g>
          ))}
          {marks.map((i, k) => (
            <text key={i} x={k === 0 ? left : k === 2 ? width : x(i)} y={height - 3} textAnchor={k === 0 ? "start" : k === 2 ? "end" : "middle"} fontSize={10} fill="var(--chart-axis)">
              {tickTime.format(times[i])}
            </text>
          ))}
          {band && <path d={bandPath(band.low, band.high, x, y)} fill="var(--chart-axis)" fillOpacity={0.18} />}
          {lines.map((l) => (
            <path key={l.key} d={linePath(l.values, x, y)} fill="none" stroke={l.color} strokeWidth={l.dashed ? 1.5 : 2} strokeDasharray={l.dashed ? "4 3" : undefined} strokeLinejoin="round" strokeLinecap="round" />
          ))}
          {at !== undefined && <line x1={x(at)} x2={x(at)} y1={TOP} y2={TOP + plotH} stroke="var(--chart-axis)" strokeOpacity={0.6} />}
          {shown.map((l) => (
            <circle key={l.key} cx={x(at!)} cy={y(l.v)} r={4} fill={l.color} stroke="var(--card)" strokeWidth={2} />
          ))}
        </svg>
      )}
      {width > 0 && !range && <p className="flex h-full items-center justify-center text-xs text-muted-foreground">{t("overview.chartEmpty")}</p>}
      {at !== undefined && (shown.length > 0 || bandAt) && (
        <div
          className="pointer-events-none absolute top-0 z-20 w-max max-w-56 rounded-md border bg-card px-2.5 py-1.5 text-xs text-card-foreground shadow-md"
          style={x(at) > width / 2 ? { right: width - x(at) + 10 } : { left: x(at) + 10 }}
        >
          <div className="mb-1 text-muted-foreground">{fullTime.format(times[at])}</div>
          {shown.map((l) => (
            <div key={l.key} className="flex items-center gap-2">
              <Swatch color={l.color} dashed={l.dashed} />
              <span className="min-w-0 flex-1 truncate">{l.name}</span>
              <span className="font-medium tabular-nums">{format(l.v)}</span>
            </div>
          ))}
          {band && bandAt && (
            <div className="flex items-center gap-2">
              <Swatch band />
              <span className="min-w-0 flex-1 truncate">{band.name}</span>
              <span className="tabular-nums">
                {format(bandAt[0])} – {format(bandAt[1])}
              </span>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

/** The mark of a line or the band, for a legend. */
export function Swatch({ color, dashed, band }: { color?: string; dashed?: boolean; band?: boolean }) {
  if (band) return <span aria-hidden="true" className="h-2.5 w-3 shrink-0 rounded-[2px] bg-(--chart-axis) opacity-25" />;
  return <span aria-hidden="true" className="w-3 shrink-0 border-t-2" style={{ borderColor: color, borderTopStyle: dashed ? "dashed" : "solid" }} />;
}
