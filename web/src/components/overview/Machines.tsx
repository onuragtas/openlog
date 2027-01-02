import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import type { Overview, OverviewFleetChart, OverviewRange } from "@/api/overview";
import { usageLevel } from "@/components/hosts/UsageBar";
import { LineChart, Swatch } from "@/components/overview/LineChart";
import { More, NotRead, Section, Start, Stat, To } from "@/components/overview/parts";
import { Button } from "@/components/ui/button";
import { formatPercent, formatValue } from "@/lib/format";
import { lastValue } from "@/lib/mini-chart";
import { assignColors, hostsBy, hostTarget, parseTs, shortTime, type Target } from "@/lib/overview";
import { cn } from "@/lib/utils";

const BAR = { ok: "bg-primary", warning: "bg-warning", critical: "bg-destructive", none: "bg-muted-foreground/30" };

function FleetChart({ title, chart, times, colors, format, target, range, cap, bytes }: {
  title: string;
  chart: OverviewFleetChart | null | undefined;
  times: readonly number[];
  colors: Map<string, number>;
  format: (v: number) => string;
  target: Target;
  range: OverviewRange;
  cap?: number;
  bytes?: boolean;
}) {
  const { t } = useTranslation();
  const lines = (chart?.hosts ?? []).map((h) => ({ key: h.host_id, name: h.host_name, color: `var(--series-${colors.get(h.host_id) ?? 1})`, values: h.values }));
  const now = lines.flatMap((l) => {
    const v = lastValue(l.values);
    return v === null ? [] : [t("overview.machines.busiest", { name: l.name, value: format(v) })];
  });
  const rest = chart && chart.rest_count > 0 ? t("overview.machines.rest", { count: chart.rest_count }) : undefined;
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <h3 className="text-sm font-medium">
        <To target={target} range={range} className="hover:underline">
          {title}
        </To>
      </h3>
      {chart ? (
        <LineChart
          times={times}
          lines={lines}
          band={rest ? { name: rest, low: chart.rest_low, high: chart.rest_high } : undefined}
          format={format}
          cap={cap}
          bytes={bytes}
          label={`${title}: ${now.join(", ")}`}
        />
      ) : (
        <NotRead chart />
      )}
      <ul className="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
        {lines.map((l) => (
          <li key={l.key} className="min-w-0">
            <To target={hostTarget(l.key)} range={range} className="inline-flex max-w-full items-center gap-1.5 hover:text-foreground hover:underline">
              <Swatch color={l.color} />
              <span className="truncate">{l.name}</span>
            </To>
          </li>
        ))}
        {rest && (
          <li className="inline-flex items-center gap-1.5">
            <Swatch band />
            {rest}
          </li>
        )}
      </ul>
    </div>
  );
}

export function Machines({ data, range, now, className }: { data: Overview; range: OverviewRange; now: number; className?: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const m = data.machines;
  const title = t("overview.machines.title");
  if (m.state !== "ok")
    return (
      <Section id="machines" title={title} className={className}>
        {m.state === "failed" ? (
          <NotRead />
        ) : (
          <Start
            text={t("overview.machines.empty")}
            action={
              <Button asChild size="sm" variant="outline">
                <Link to="/add-data">{t("overview.machines.start")}</Link>
              </Button>
            }
          />
        )}
      </Section>
    );
  const charts = [m.cpu, m.memory, m.disk, m.network];
  const colors = assignColors(charts.map((c) => c?.hosts.map((h) => h.host_id) ?? []));
  const share = (v: number) => formatPercent(v, locale);
  const shared = { times: data.times, colors, range };
  return (
    <Section id="machines" title={title} className={className} aside={<More target={{ to: "/hosts" }} range={range}>{t("overview.machines.link", { count: m.running + m.silent })}</More>}>
      <div className="flex flex-wrap gap-x-8 gap-y-3">
        <Stat value={m.running} label={t("overview.machines.running")} target={{ to: "/hosts" }} range={range} />
        <Stat value={m.silent} label={t("overview.machines.silent")} target={hostsBy("last_seen", "asc")} range={range} tone={m.silent > 0 ? "critical" : undefined} />
        {m.containers !== null && <Stat value={m.containers} label={t("overview.machines.containers", { count: m.containers })} target={{ to: "/containers" }} range={range} />}
      </div>
      <div className="grid grid-cols-1 gap-x-6 gap-y-5 @sm:grid-cols-2 @5xl:grid-cols-4">
        <FleetChart {...shared} title={t("overview.machines.cpu")} chart={m.cpu} format={share} cap={1} target={hostsBy("cpu")} />
        <FleetChart {...shared} title={t("overview.machines.memory")} chart={m.memory} format={share} cap={1} target={hostsBy("memory")} />
        <FleetChart {...shared} title={t("overview.machines.disk")} chart={m.disk} format={share} cap={1} target={hostsBy("disk")} />
        <FleetChart {...shared} title={t("overview.machines.network")} chart={m.network} format={(v) => formatValue(v, "bytesPerSec", locale)} bytes target={{ to: "/hosts" }} />
      </div>
      {(m.disks.length > 0 || data.unread.includes("disks")) && (
          <div className="flex flex-col gap-2">
            <h3 className="text-sm font-medium">{t("overview.machines.disks")}</h3>
            {data.unread.includes("disks") && <p className="text-sm text-muted-foreground">{t("overview.chartFailed")}</p>}
            <ul className="flex flex-col gap-1">
              {m.disks.map((d) => (
                <li key={`${d.host_id}-${d.mountpoint}`}>
                  <To target={hostTarget(d.host_id)} range={range} className="-mx-2 grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 rounded-md px-2 py-1 text-sm hover:bg-accent/60 @md:grid-cols-[minmax(0,11rem)_1fr_10.5rem]">
                    <span className="truncate">
                      {d.host_name} <span className="text-muted-foreground">{d.mountpoint}</span>
                    </span>
                    <span className="order-last col-span-2 h-2 overflow-hidden rounded-full bg-muted @md:order-none @md:col-span-1" aria-hidden="true">
                      <span className={cn("block h-full rounded-full", BAR[usageLevel(d.used)])} style={{ width: `${Math.round(d.used * 100)}%` }} />
                    </span>
                    <span className="text-right whitespace-nowrap tabular-nums">
                      {share(d.used)}
                      {d.full_at && <span className="text-muted-foreground"> · {t("overview.machines.fullIn", { time: shortTime(parseTs(d.full_at) - now, t) })}</span>}
                    </span>
                  </To>
                </li>
              ))}
            </ul>
          </div>
      )}
    </Section>
  );
}
