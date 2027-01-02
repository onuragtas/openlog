// The start page (/overview): a sentence, what needs somebody, what changed and how everything is (api.md "Overview", D-205).
import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate, useSearch } from "@tanstack/react-router";
import { CircleAlert, CircleCheck, CircleHelp, Plus, SlidersHorizontal } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { overviewLayoutQuery, overviewQuery, type Overview } from "@/api/overview";
import { PageHeader } from "@/components/AppShell";
import { Applications } from "@/components/overview/Applications";
import { SuddenChanges } from "@/components/overview/Anomalies";
import { Arrange } from "@/components/overview/Arrange";
import { Checks } from "@/components/overview/Checks";
import { Changes, FirstThese } from "@/components/overview/Lists";
import { Machines } from "@/components/overview/Machines";
import { Guard, OverviewSkeleton } from "@/components/overview/parts";
import { SecuritySection } from "@/components/overview/Security";
import { ErrorState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { NativeSelect } from "@/components/ui/native-select";
import { Skeleton } from "@/components/ui/skeleton";
import { clock, OVERVIEW_RANGES, overviewRange, parseTs, shownSections, statusText, wideSections, type OverviewSection } from "@/lib/overview";
import { cn } from "@/lib/utils";

const LOOK = {
  attention: { icon: CircleAlert, edge: "border-l-(--series-2)", color: "text-(--series-2)" },
  partial: { icon: CircleHelp, edge: "border-l-warning", color: "text-warning-text" },
  new: { icon: CircleHelp, edge: "border-l-muted-foreground", color: "text-muted-foreground" },
  ok: { icon: CircleCheck, edge: "border-l-success", color: "text-success-text" },
} as const;

function Status({ data, now }: { data: Overview; now: number }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const { headline, detail } = statusText(data, now, t, locale);
  const { icon: Icon, edge, color } = LOOK[data.status.state] ?? LOOK.partial;
  return (
    <section aria-labelledby="overview-status" data-testid="overview-status" className={cn("flex min-h-21 items-start gap-3 rounded-xl border border-l-4 bg-card p-4 shadow-xs sm:px-5", edge)}>
      <Icon className={cn("mt-0.5 size-6 shrink-0", color)} aria-hidden="true" />
      <div className="min-w-0">
        <h2 id="overview-status" className="text-lg leading-snug font-semibold">
          {headline}
        </h2>
        <p className="text-sm text-muted-foreground">{detail}</p>
      </div>
    </section>
  );
}

/** Nothing has ever reported: the way to begin instead of empty boxes. */
function FirstHost() {
  const { t } = useTranslation();
  return (
    <section className="flex flex-col items-start gap-3 rounded-xl border bg-card p-6 shadow-xs">
      <h2 className="text-lg font-semibold">{t("overview.new.title")}</h2>
      <p className="max-w-prose text-sm text-muted-foreground">{t("overview.new.text")}</p>
      <div className="flex flex-wrap items-center gap-4">
        <Button asChild>
          <Link to="/add-data/$" params={{ _splat: "linux" }}>
            <Plus aria-hidden="true" />
            {t("overview.new.button")}
          </Link>
        </Button>
        <Link to="/add-data" className="text-sm text-primary hover:underline">
          {t("overview.new.other")}
        </Link>
      </div>
    </section>
  );
}

export function OverviewPage() {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const navigate = useNavigate();
  const range = overviewRange((useSearch({ strict: false }) as { range?: string }).range);
  const q = useQuery({ ...overviewQuery(range), throwOnError: false });
  // Without the endpoint for it (static sign-in) everybody has the usual order, and the page does not wait for it.
  const layout = useQuery({ ...overviewLayoutQuery(), throwOnError: false, retry: (n, e) => !(e instanceof ApiError && e.status < 500) && n < 2 });
  const [editing, setEditing] = useState(false);
  const data = q.data;
  const ready = data && (layout.data || layout.isError);
  const now = data ? parseTs(data.generated_at) : 0;
  const sections = data ? shownSections(layout.data, data) : [];
  const wide = wideSections(sections, (s) => data?.[s]?.state !== "ok");
  // The charts belong to the range that was read, which is the one before while the next is loading.
  const shownRange = overviewRange(data?.range ?? range);

  const section = (s: OverviewSection) => {
    if (!data) return null;
    const props = { data, range: shownRange, now, className: wide.has(s) ? "lg:col-span-2" : undefined };
    switch (s) {
      case "first":
        return <FirstThese key={s} {...props} />;
      case "changes":
        return <Changes key={s} {...props} />;
      case "anomalies":
        return <SuddenChanges key={s} {...props} />;
      case "machines":
        return <Machines key={s} {...props} />;
      case "applications":
        return <Applications key={s} {...props} />;
      case "security":
        return <SecuritySection key={s} {...props} />;
      case "checks":
        return <Checks key={s} {...props} />;
    }
  };

  return (
    <div className="mx-auto flex w-full max-w-[100rem] flex-col gap-4">
      <div className="-mb-4">
        <PageHeader
          title={t("overview.title")}
          subtitle={data ? t("overview.updated", { time: clock(now, now, locale) }) : "\u00a0"}
          actions={
            <>
              <NativeSelect aria-label={t("overview.range.label")} value={range} className="w-40" onChange={(e) => void navigate({ to: "/overview", search: { range: e.target.value } as never })}>
                {OVERVIEW_RANGES.map((r) => (
                  <option key={r} value={r}>
                    {t(`overview.range.${r}`)}
                  </option>
                ))}
              </NativeSelect>
              {layout.data && data && !data.new && (
                <Button type="button" variant="outline" aria-pressed={editing} onClick={() => setEditing(!editing)}>
                  <SlidersHorizontal aria-hidden="true" />
                  {t("overview.edit.button")}
                </Button>
              )}
            </>
          }
        />
      </div>
      {q.isError && !data ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : !ready ? (
        <>
          <Skeleton className="h-21 rounded-xl" />
          <OverviewSkeleton />
        </>
      ) : (
        <>
          <Status data={data} now={now} />
          {data.new ? (
            <FirstHost />
          ) : (
            <>
              {editing && layout.data && <Arrange layout={layout.data} onDone={() => setEditing(false)} />}
              <div className={cn("grid grid-cols-1 items-stretch gap-4 transition-opacity lg:grid-cols-2", q.isPlaceholderData && "opacity-60")} aria-busy={q.isPlaceholderData}>
                {sections.map((s) => (
                  <Guard key={s} data={data} className={wide.has(s) ? "lg:col-span-2" : undefined}>
                    {section(s)}
                  </Guard>
                ))}
              </div>
            </>
          )}
        </>
      )}
    </div>
  );
}
