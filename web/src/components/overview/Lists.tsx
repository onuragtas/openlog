// The two lists at the top: what needs somebody, and what changed.
import { useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { Overview, OverviewRange } from "@/api/overview";
import { LineItem, NotRead, Section } from "@/components/overview/parts";
import { Button } from "@/components/ui/button";
import { changeLine, clock, itemLine, parseTs, shortTime } from "@/lib/overview";

const SHOWN = 6;

function Foldable({ count, children }: { count: number; children: (shown: number) => ReactNode }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  return (
    <div className="flex flex-col gap-2">
      <ul className="grid grid-cols-1 gap-x-8 @5xl:grid-cols-2">{children(all ? count : SHOWN)}</ul>
      {count > SHOWN && (
        <Button type="button" variant="ghost" size="sm" className="-ml-2 w-fit text-primary" aria-expanded={all} onClick={() => setAll(!all)}>
          {all ? t("overview.fewer") : t("overview.all", { count })}
        </Button>
      )}
    </div>
  );
}

interface Props {
  data: Overview;
  range: OverviewRange;
  now: number;
  className?: string;
}

export function FirstThese({ data, range, now, className }: Props) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <Section id="first" title={t("overview.first.title")} className={className}>
      <Foldable count={data.first.items.length}>
        {(n) =>
          data.first.items.slice(0, n).map((x, i) => (
            <LineItem key={`${x.kind}-${x.id || i}`} line={itemLine(x, now, t, locale)} range={range} tone={x.taken ? "quiet" : x.severity} time={x.since ? shortTime(now - parseTs(x.since), t) : undefined} />
          ))
        }
      </Foldable>
    </Section>
  );
}

export function Changes({ data, range, now, className }: Props) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <Section id="changes" title={t(`overview.changes.title.${range}`)} className={className}>
      {data.changes.state === "failed" ? (
        <NotRead />
      ) : (
        <Foldable count={data.changes.items.length}>
          {(n) =>
            data.changes.items.slice(0, n).map((c, i) => (
              <LineItem key={`${c.kind}-${c.at}-${i}`} line={changeLine(c, t, locale)} range={range} tone={c.kind === "host_gone" ? "warning" : c.kind === "incident_ended" ? "ok" : "quiet"} time={clock(parseTs(c.at), now, locale)} />
            ))
          }
        </Foldable>
      )}
    </Section>
  );
}
