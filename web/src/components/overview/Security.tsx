import { useTranslation } from "react-i18next";
import type { Overview, OverviewRange } from "@/api/overview";
import { DayBars } from "@/components/overview/DayBars";
import { Mark, More, NotRead, Section, Start, Stat, To } from "@/components/overview/parts";
import { Button } from "@/components/ui/button";

const bySeverity = (severity: string) => ({ to: "/security/findings", search: { severity } });

export function SecuritySection({ data, range, className }: { data: Overview; range: OverviewRange; className?: string }) {
  const { t } = useTranslation();
  const s = data.security;
  if (!s) return null;
  const title = t("overview.security.title");
  if (s.state !== "ok")
    return (
      <Section id="security" title={title} className={className}>
        {s.state === "failed" ? (
          <NotRead />
        ) : (
          <Start
            text={t("overview.security.empty")}
            action={
              <Button asChild size="sm" variant="outline">
                <To target={{ to: "/security/sensors" }} range={range}>
                  {t("overview.security.start")}
                </To>
              </Button>
            }
          />
        )}
      </Section>
    );
  const sum = (v: readonly number[]) => v.reduce((a, b) => a + b, 0);
  const trend = `${t("overview.security.trend")}: ${sum(s.opened)} ${t("overview.security.opened")}, ${sum(s.fixed)} ${t("overview.security.fixed")}`;
  const watched = s.hosts - s.without_sensor;
  return (
    <Section id="security" title={title} className={className} aside={<More target={{ to: "/security/findings" }} range={range}>{t("overview.security.link")}</More>}>
      <div className="flex flex-wrap gap-x-7 gap-y-3">
        <Stat value={s.critical} label={t("overview.security.critical")} target={bySeverity("critical")} range={range} tone={s.critical > 0 ? "critical" : undefined} />
        <Stat value={s.high} label={t("overview.security.high")} target={bySeverity("high")} range={range} />
        <Stat value={s.attacks} label={t("overview.security.attacks", { count: s.attacks })} target={{ to: "/security/attacks" }} range={range} tone={s.attacks > 0 ? "critical" : undefined} />
        <Stat value={s.overdue} label={t("overview.security.overdue")} target={{ to: "/security/findings", search: { overdue: true } }} range={range} tone={s.overdue > 0 ? "warning" : undefined} />
        <Stat value={s.due_soon} label={t("overview.security.dueSoon")} target={{ to: "/security/findings" }} range={range} />
      </div>
      <div className="flex flex-col gap-1.5">
        <h3 className="text-sm font-medium">
          <To target={{ to: "/security/report", search: { days: 30 } }} range={range} className="hover:underline">
            {t("overview.security.trend")}
          </To>
        </h3>
        <DayBars days={s.days} opened={s.opened} fixed={s.fixed} label={trend} />
        <p className="flex flex-wrap gap-x-4 text-xs text-muted-foreground">
          <span className="inline-flex items-center gap-1.5">
            <span aria-hidden="true" className="size-2.5 rounded-[2px] bg-(--series-2)" />↑ {sum(s.opened)} {t("overview.security.opened")}
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span aria-hidden="true" className="size-2.5 rounded-[2px] bg-primary" />↓ {sum(s.fixed)} {t("overview.security.fixed")}
          </span>
        </p>
      </div>
      <ul className="flex flex-col text-sm">
        {s.hosts > 0 && (
          <Coverage tone={s.without_sensor > 0 ? "warning" : "ok"} range={range}>
            {t("overview.security.covered", { watched, count: s.hosts })}
          </Coverage>
        )}
        {s.silent_sensors > 0 && (
          <Coverage tone="warning" range={range}>
            {t("overview.security.silent", { count: s.silent_sensors, names: s.silent_names.join(", ") })}
          </Coverage>
        )}
      </ul>
    </Section>
  );
}

function Coverage({ tone, range, children }: { tone: "ok" | "warning"; range: OverviewRange; children: string }) {
  return (
    <li>
      <To target={{ to: "/security/sensors" }} range={range} className="-mx-2 flex items-center gap-2.5 rounded-md px-2 py-1 hover:bg-accent/60">
        <Mark tone={tone} />
        {children}
      </To>
    </li>
  );
}
