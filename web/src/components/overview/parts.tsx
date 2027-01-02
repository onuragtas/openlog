import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { Component, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Skeleton } from "@/components/ui/skeleton";
import type { Line, Target } from "@/lib/overview";
import type { OverviewRange } from "@/api/overview";
import { cn } from "@/lib/utils";

/** A link to the page behind something, with the same range. */
export function To({ target, range, children, ...rest }: { target: Target; range: OverviewRange; children: ReactNode; className?: string; "aria-label"?: string; title?: string }) {
  return (
    <Link {...({ to: target.to, params: target.params, search: { range, ...target.search } } as { to: string })} {...rest}>
      {children}
    </Link>
  );
}

export function Section({ id, title, aside, children, className }: { id: string; title: string; aside?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <section aria-labelledby={`overview-${id}`} data-testid={`overview-${id}`} className={cn("@container flex min-w-0 flex-col gap-4 rounded-xl border bg-card p-4 text-card-foreground shadow-xs sm:p-5", className)}>
      <div className="flex min-h-6 items-baseline justify-between gap-3">
        <h2 id={`overview-${id}`} className="text-base font-semibold">
          {title}
        </h2>
        {aside && <div className="shrink-0 text-sm">{aside}</div>}
      </div>
      {children}
    </section>
  );
}

export function More({ target, range, children }: { target: Target; range: OverviewRange; children: ReactNode }) {
  return (
    <To target={target} range={range} className="inline-flex items-center gap-1 text-primary hover:underline">
      {children}
      <ArrowRight className="size-3.5" aria-hidden="true" />
    </To>
  );
}

export type Tone = "critical" | "warning" | "ok" | "quiet";

const MARK: Record<Tone, string> = { critical: "bg-destructive", warning: "bg-warning", ok: "bg-success", quiet: "bg-muted-foreground/50" };

/** The mark of a line. The shape says the same as the color: a square is critical, a diamond a warning, a circle neither. */
export function Mark({ tone }: { tone: Tone }) {
  const { t } = useTranslation();
  const name = tone === "critical" || tone === "warning" ? t(`overview.first.severity.${tone}`) : "";
  return (
    <span className="flex h-5 w-3 shrink-0 items-center justify-center">
      <span aria-hidden="true" className={cn("size-2.5", MARK[tone], tone === "critical" ? "rounded-[2px]" : tone === "warning" ? "size-2 rotate-45 rounded-[1px]" : "size-2 rounded-full")} />
      {name && <span className="sr-only">{name}: </span>}
    </span>
  );
}

/** One line of a list, all of it a link. */
export function LineItem({ line, range, tone, time }: { line: Line; range: OverviewRange; tone: Tone; time?: string }) {
  return (
    <li className="border-t first:border-t-0 @5xl:nth-2:border-t-0">
      <To target={line.target} range={range} className="-mx-2 flex items-start gap-2.5 rounded-md px-2 py-2.5 hover:bg-accent/60">
        <Mark tone={tone} />
        <span className="min-w-0 flex-1">
          <span className="block text-sm font-medium break-words">{line.title}</span>
          {line.detail && <span className="block text-sm break-words text-muted-foreground">{line.detail}</span>}
        </span>
        {time && <span className="shrink-0 pt-px text-xs text-muted-foreground tabular-nums">{time}</span>}
      </To>
    </li>
  );
}

/** A number with what it counts, a link to the list of it. */
export function Stat({ value, label, target, range, tone }: { value: ReactNode; label: string; target: Target; range: OverviewRange; tone?: "critical" | "warning" }) {
  return (
    <To target={target} range={range} className="group flex min-w-0 flex-col">
      <span className={cn("text-2xl leading-tight font-semibold tabular-nums", tone === "critical" && "text-destructive-text", tone === "warning" && "text-warning-text")}>{value}</span>
      <span className="text-xs text-muted-foreground group-hover:underline">{label}</span>
    </To>
  );
}

/** Instead of a section that has nothing to show: what it is for, and how to start. */
export function Start({ text, action }: { text: string; action?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
      <p className="text-muted-foreground">{text}</p>
      {action}
    </div>
  );
}

export function NotRead({ chart }: { chart?: boolean }) {
  const { t } = useTranslation();
  return (
    <p role="status" className={cn("text-sm text-muted-foreground", chart && "flex h-26 items-center justify-center text-xs")}>
      {t(chart ? "overview.chartFailed" : "overview.failed")}
    </p>
  );
}

/** The page while it loads, as tall as it will be. */
export function OverviewSkeleton() {
  const { t } = useTranslation();
  return (
    <div role="status" aria-label={t("common.loading")} className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      {[23, 23].map((h, i) => (
        <Skeleton key={`a${i}`} className="rounded-xl" style={{ height: `${h}rem` }} />
      ))}
      <Skeleton className="h-64 rounded-xl lg:col-span-2" />
      {[44, 44, 24, 24].map((h, i) => (
        <Skeleton key={`b${i}`} className="rounded-xl" style={{ height: `${h}rem` }} />
      ))}
    </div>
  );
}

/** Keeps a section that cannot be drawn from taking the page with it. New data is a new try. */
export class Guard extends Component<{ data: unknown; className?: string; children: ReactNode }, { failed: unknown }> {
  state = { failed: undefined as unknown };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  componentDidUpdate(before: { data: unknown }) {
    if (this.state.failed && before.data !== this.props.data) this.setState({ failed: undefined });
  }
  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <section data-testid="overview-broken" className={cn("rounded-xl border bg-card p-4 shadow-xs sm:p-5", this.props.className)}>
        <NotRead />
      </section>
    );
  }
}
