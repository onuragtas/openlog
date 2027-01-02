import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { Overview, OverviewRange } from "@/api/overview";
import { Mark, NotRead, Section, Start, To, type Tone } from "@/components/overview/parts";
import { Button } from "@/components/ui/button";
import { formatPercent } from "@/lib/format";
import { parseTs, shortTime, type Target } from "@/lib/overview";
import { cn } from "@/lib/utils";

/** The runs of a check in equal parts of the range. A part with a failure is higher, so that it is seen without the color. */
export function HistoryBar({ bars, label }: { bars: readonly (number | null)[]; label: string }) {
  return (
    <span role="img" aria-label={label} className="flex h-5 min-w-0 flex-1 items-end gap-px @lg:gap-[2px]">
      {bars.map((v, i) => (
        <span key={i} className={cn("min-w-0 flex-1 rounded-[1px]", v === null ? "h-0.5 bg-muted-foreground/30" : v < 1 ? "h-5 bg-destructive" : "h-3 bg-success/80")} />
      ))}
    </span>
  );
}

function Group({ title, summary, target, range, children }: { title: string; summary?: string; target: Target; range: OverviewRange; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <h3 className="flex items-baseline justify-between gap-3 text-sm font-medium">
        <To target={target} range={range} className="hover:underline">
          {title}
        </To>
        {summary && <span className="text-xs font-normal text-muted-foreground">{summary}</span>}
      </h3>
      <ul className="flex flex-col">{children}</ul>
    </div>
  );
}

function Row({ target, range, tone, name, children }: { target: Target; range: OverviewRange; tone: Tone; name: string; children: ReactNode }) {
  return (
    <li>
      <To target={target} range={range} className="-mx-2 flex items-center gap-2.5 rounded-md px-2 py-1 text-sm hover:bg-accent/60">
        <Mark tone={tone} />
        <span className="w-32 shrink-0 truncate @lg:w-44" title={name}>
          {name}
        </span>
        {children}
      </To>
    </li>
  );
}

export function Checks({ data, range, now, className }: { data: Overview; range: OverviewRange; now: number; className?: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const c = data.checks;
  const title = t("overview.checks.title");
  const ago = (s: string) => shortTime(now - parseTs(s), t);
  if (c.state !== "ok")
    return (
      <Section id="checks" title={title} className={className}>
        {c.state === "failed" ? (
          <NotRead />
        ) : (
          <Start
            text={t("overview.checks.empty")}
            action={
              <Button asChild size="sm" variant="outline">
                <To target={{ to: "/synthetics" }} range={range}>
                  {t("overview.checks.start")}
                </To>
              </Button>
            }
          />
        )}
      </Section>
    );
  const summary = (count: number, failing: number) => (failing > 0 ? t("overview.checks.failing", { failing, count }) : t("overview.checks.allGood", { count }));
  const uptime = (v: number | null) => formatPercent(v, locale, { max: 2 });
  return (
    <Section id="checks" title={title} className={className}>
      <div className="grid grid-cols-1 gap-x-10 gap-y-4 @5xl:grid-cols-2">
      {c.synthetics_total > 0 && (
        <Group title={t("overview.checks.synthetics")} summary={summary(c.synthetics_total, c.synthetics_failing)} target={{ to: "/synthetics" }} range={range}>
          {c.synthetics.map((x) => (
            <Row key={x.id} target={{ to: "/synthetics/$checkId", params: { checkId: x.id } }} range={range} tone={x.passing === null ? "quiet" : x.passing ? "ok" : "critical"} name={x.name}>
              <HistoryBar bars={x.bars} label={t("overview.checks.history", { name: x.name, uptime: uptime(x.uptime), failed: x.bars.filter((b) => b !== null && b < 1).length, count: x.bars.length })} />
              <span className="w-14 shrink-0 text-right text-muted-foreground tabular-nums">{uptime(x.uptime)}</span>
            </Row>
          ))}
        </Group>
      )}
      {c.jobs_total > 0 && (
        <Group title={t("overview.checks.jobs")} summary={summary(c.jobs_total, c.jobs_failing)} target={{ to: "/jobs" }} range={range}>
          {c.jobs.map((x) => (
            <Row key={x.id} target={{ to: "/jobs/$monitorId", params: { monitorId: x.id } }} range={range} tone={x.status === "ok" ? "ok" : x.status === "waiting" ? "quiet" : "warning"} name={x.name}>
              <span className="min-w-0 flex-1 truncate">{t(`overview.checks.status.${x.status}`)}</span>
              {x.last_at && <span className="text-xs text-muted-foreground">{ago(x.last_at)}</span>}
            </Row>
          ))}
        </Group>
      )}
      {c.slos_total > 0 && (
        <Group title={t("overview.checks.slos")} summary={t("overview.checks.budget")} target={{ to: "/slos" }} range={range}>
          {c.slos.map((x) => {
            const used = x.used ?? 0;
            const tone: Tone = x.used === null ? "quiet" : used >= 1 ? "critical" : used >= 0.75 ? "warning" : "ok";
            return (
              <Row key={x.id} target={{ to: "/slos/$sloId", params: { sloId: x.id } }} range={range} tone={tone} name={x.name}>
                <span aria-hidden="true" className="h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-muted">
                  <span className={cn("block h-full rounded-full", tone === "critical" ? "bg-destructive" : tone === "warning" ? "bg-warning" : "bg-primary")} style={{ width: `${Math.min(100, used * 100)}%` }} />
                </span>
                <span className="shrink-0 text-right text-xs text-muted-foreground @lg:text-sm">{x.used === null ? (
                    t("overview.checks.noRequests")
                  ) : (
                    <>
                      <span aria-hidden="true" className="@2xl:hidden">{formatPercent(used, locale)}</span>
                      <span className="sr-only @2xl:not-sr-only">{t("overview.checks.used", { used: formatPercent(used, locale) })}</span>
                    </>
                  )}
                </span>
              </Row>
            );
          })}
        </Group>
      )}
      {c.backup && (
        <Group title={t("overview.checks.backup")} target={{ to: "/settings/server" }} range={range}>
          <li>
            <To target={{ to: "/settings/server" }} range={range} className="-mx-2 flex items-center gap-2.5 rounded-md px-2 py-1 text-sm hover:bg-accent/60">
              <Mark tone={c.backup.problem ? "warning" : "ok"} />
              <span>
                {[
                  c.backup.problem && t(`overview.checks.problem.${c.backup.problem === "restore_test" ? "restore_test" : "late"}`),
                  c.backup.last_success_at ? t("overview.checks.backupAt", { time: ago(c.backup.last_success_at) }) : t("overview.checks.backupNever"),
                  c.backup.tested_at ? t("overview.checks.tested", { time: ago(c.backup.tested_at) }) : t("overview.checks.untested"),
                ]
                  .filter(Boolean)
                  .join(" · ")}
              </span>
            </To>
          </li>
        </Group>
      )}
      </div>
    </Section>
  );
}
