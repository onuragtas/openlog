import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import type { Overview, OverviewCompared, OverviewRange } from "@/api/overview";
import { LineChart, Swatch } from "@/components/overview/LineChart";
import { More, NotRead, Section, Start, To } from "@/components/overview/parts";
import { Button } from "@/components/ui/button";
import { formatNumber, formatPercent, formatValue } from "@/lib/format";
import { serviceTarget, type Target } from "@/lib/overview";
import { cn } from "@/lib/utils";

/** More than this much worse than before is said in a color too. */
const WORSE = 0.2;

function ComparedChart({ title, data, times, format, range, target, upIsBad, cap }: {
  title: string;
  data: OverviewCompared | null | undefined;
  times: readonly number[];
  format: (v: number) => string;
  range: OverviewRange;
  target: Target;
  upIsBad?: boolean;
  cap?: number;
}) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const before = t(`overview.applications.before.${range}`);
  const beforeTo = t(`overview.applications.beforeTo.${range}`);
  let delta = "";
  let worse = false;
  if (data && data.value !== null && data.previous !== null && data.previous > 0) {
    const rate = data.value / data.previous - 1;
    worse = !!upIsBad && rate > WORSE;
    delta =
      Math.abs(rate) < 0.01
        ? t("overview.applications.same", { before })
        : t(rate > 0 ? "overview.applications.more" : "overview.applications.less", { share: formatPercent(Math.abs(rate), locale), beforeTo });
  }
  const value = data && data.value !== null ? format(data.value) : "–";
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <h3 className="text-sm font-medium">
        <To target={target} range={range} className="hover:underline">
          {title}
        </To>
      </h3>
      <div className="flex min-h-10 flex-col">
        <span className="text-2xl leading-tight font-semibold">{value}</span>
        <span className={cn("text-xs text-muted-foreground", worse && "font-medium text-destructive-text")}>{delta || "\u00a0"}</span>
      </div>
      {data ? (
        <LineChart
          times={times}
          lines={[
            ...(data.previous_values.length > 0 ? [{ key: "before", name: before, color: "var(--chart-axis)", values: data.previous_values, dashed: true }] : []),
            { key: "now", name: t("overview.applications.current"), color: "var(--primary)", values: data.values },
          ]}
          format={format}
          cap={cap}
          label={`${title}: ${value}${delta ? `, ${delta}` : ""}`}
        />
      ) : (
        <NotRead chart />
      )}
    </div>
  );
}

export function Applications({ data, range, className }: { data: Overview; range: OverviewRange; className?: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const a = data.applications;
  const title = t("overview.applications.title");
  if (a.state !== "ok")
    return (
      <Section id="applications" title={title} className={className}>
        {a.state === "failed" ? (
          <NotRead />
        ) : (
          <Start
            text={t("overview.applications.empty")}
            action={
              <Button asChild size="sm" variant="outline">
                <Link to="/add-data">{t("overview.applications.start")}</Link>
              </Button>
            }
          />
        )}
      </Section>
    );
  const number = (v: number) => formatNumber(v, locale);
  const rate = (v: number) => formatPercent(v, locale, v < 0.1 ? 1 : 0);
  const ms = (v: number) => formatValue(v >= 10 ? Math.round(v) : v, "ms", locale);
  const shared = { times: data.times, range };
  const lists = [
    { key: "slowest", title: t("overview.applications.slowest"), rows: a.slowest, value: (s: (typeof a.slowest)[number]) => ms(s.p95_ms ?? 0), sort: "apm~p95~desc~50~0", none: "" },
    { key: "failing", title: t("overview.applications.failing"), rows: a.failing, value: (s: (typeof a.slowest)[number]) => rate(s.error_rate), sort: "apm~error_rate~desc~50~0", none: t("overview.applications.noFailing") },
  ];
  return (
    <Section id="applications" title={title} className={className} aside={a.services > 0 ? <More target={{ to: "/apm" }} range={range}>{t("overview.applications.link", { count: a.services })}</More> : undefined}>
      <div className="grid grid-cols-1 gap-x-6 gap-y-5 @sm:grid-cols-2 @5xl:grid-cols-4">
        {a.services > 0 && (
          <>
            <ComparedChart {...shared} title={t("overview.applications.requests")} data={a.requests} format={number} target={{ to: "/apm" }} />
            <ComparedChart {...shared} title={t("overview.applications.errorRate")} data={a.error_rate} format={rate} cap={1} upIsBad target={{ to: "/apm/errors" }} />
            <ComparedChart {...shared} title={t("overview.applications.p95")} data={a.p95_ms} format={ms} upIsBad target={{ to: "/apm", search: { list: "apm~p95~desc~50~0" } }} />
          </>
        )}
        {(a.visits || data.unread.includes("visits")) && <ComparedChart {...shared} title={t("overview.applications.visits")} data={a.visits} format={number} target={{ to: "/rum" }} />}
      </div>
      <p className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground" aria-hidden="true">
        <span className="inline-flex items-center gap-1.5">
          <Swatch color="var(--primary)" />
          {t("overview.applications.current")}
        </span>
        <span className="inline-flex items-center gap-1.5">
          <Swatch color="var(--chart-axis)" dashed />
          {t(`overview.applications.before.${range}`)}
        </span>
      </p>
      {a.services > 0 && (
        <div className="grid grid-cols-1 gap-x-6 gap-y-4 @sm:grid-cols-2">
          {lists.map((l) => (
            <div key={l.key} className="flex min-w-0 flex-col gap-1">
              <h3 className="text-sm font-medium">
                <To target={{ to: "/apm", search: { list: l.sort } }} range={range} className="hover:underline">
                  {l.title}
                </To>
              </h3>
              {l.rows.length === 0 && <p className="text-sm text-muted-foreground">{l.none || "–"}</p>}
              <ul>
                {l.rows.map((s) => (
                  <li key={`${s.service_name}/${s.service_namespace}/${s.environment}`}>
                    <To target={serviceTarget(s)} range={range} className="-mx-2 flex items-baseline justify-between gap-3 rounded-md px-2 py-1 text-sm hover:bg-accent/60">
                      <span className="min-w-0 truncate">
                        {s.service_name} {s.environment && <span className="text-muted-foreground">{s.environment}</span>}
                      </span>
                      <span className="tabular-nums">{l.value(s)}</span>
                    </To>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      )}
      {a.services > 0 && !data.unread.includes("errors") && (
        <div className="flex flex-col gap-1">
          <h3 className="text-sm font-medium">
            <To target={{ to: "/apm/errors", search: { esort: "first_seen" } }} range={range} className="hover:underline">
              {a.new_errors > 0 ? t("overview.applications.newErrors", { count: a.new_errors }) : t("overview.applications.noNewErrors")}
            </To>
          </h3>
          <ul>
            {a.new_error_groups.map((e) => (
              <li key={`${e.service_name}-${e.group_id}`}>
                <To target={{ ...serviceTarget(e, e.service_name, "errors"), search: { ns: e.service_namespace || undefined, env: e.environment || undefined, tab: "errors", group: e.group_id } }} range={range} className="-mx-2 flex items-baseline justify-between gap-3 rounded-md px-2 py-1 text-sm hover:bg-accent/60">
                  <span className="min-w-0 truncate">
                    {e.service_name}: {e.error_type} <span className="text-muted-foreground">{e.message}</span>
                  </span>
                  <span className="shrink-0 tabular-nums">{formatNumber(e.count, locale)}×</span>
                </To>
              </li>
            ))}
          </ul>
        </div>
      )}
    </Section>
  );
}
