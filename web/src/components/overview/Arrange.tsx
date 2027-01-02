// The order of the sections and which are shown: by dragging, and the same with buttons.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, Eye, EyeOff, GripVertical } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { overviewLayoutQuery, putOverviewLayout, setOverviewLayout, type OverviewLayout } from "@/api/overview";
import { Button } from "@/components/ui/button";
import { isOverviewSection, moveSection, OVERVIEW_SECTIONS, toggleSection } from "@/lib/overview";
import { cn } from "@/lib/utils";

export function Arrange({ layout, onDone }: { layout: OverviewLayout; onDone: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [dragged, setDragged] = useState<string>();
  const [said, setSaid] = useState("");
  const list = useRef<HTMLUListElement>(null);
  const focus = useRef<string>(undefined);
  const save = useMutation({
    mutationFn: putOverviewLayout,
    scope: { id: "overview-layout" }, // one after the other, so that the last change is the one that stays
    onMutate: () => client.cancelQueries({ queryKey: overviewLayoutQuery().queryKey }),
    onError: () => void client.invalidateQueries({ queryKey: overviewLayoutQuery().queryKey }),
  });
  const apply = (next: OverviewLayout) => {
    setOverviewLayout(client, next);
    save.mutate(next);
  };
  const name = (s: string) => (isOverviewSection(s) ? t(`overview.edit.sections.${s}`) : s);
  const shown = layout.order.filter(isOverviewSection);
  /** Moves s to the place of another section. */
  const moveTo = (s: string, target: string) => {
    if (s === target) return;
    const next = moveSection(layout, layout.order.indexOf(s), layout.order.indexOf(target));
    apply(next);
    setSaid(t("overview.edit.moved", { name: name(s), n: next.order.filter(isOverviewSection).indexOf(s as never) + 1, count: shown.length }));
  };

  // The button that moved a section goes with it; at the end it is the other one.
  useEffect(() => {
    if (!focus.current) return;
    const [s, dir] = focus.current.split(" ");
    focus.current = undefined;
    const row = list.current?.querySelector(`[data-section="${s}"]`);
    (row?.querySelector<HTMLButtonElement>(`[data-move="${dir}"]:not(:disabled)`) ?? row?.querySelector<HTMLButtonElement>("[data-move]:not(:disabled)"))?.focus();
  }, [layout]);

  return (
    <section aria-labelledby="overview-edit" className="flex flex-col gap-3 rounded-xl border border-primary/40 bg-card p-4 shadow-xs sm:p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="overview-edit" className="text-base font-semibold">
            {t("overview.edit.title")}
          </h2>
          <p className="text-sm text-muted-foreground">{t("overview.edit.hint")}</p>
        </div>
        <div className="flex gap-2">
          <Button type="button" variant="ghost" size="sm" onClick={() => apply({ order: [...OVERVIEW_SECTIONS], hidden: [] })}>
            {t("overview.edit.reset")}
          </Button>
          <Button type="button" size="sm" onClick={onDone}>
            {t("overview.edit.done")}
          </Button>
        </div>
      </div>
      {save.isError && (
        <p role="alert" className="text-sm text-destructive-text">
          {t("overview.edit.saveFailed")}
        </p>
      )}
      <ul ref={list} className="grid grid-cols-1 gap-1.5">
        {shown.map((s, i) => {
          const hidden = layout.hidden.includes(s);
          const move = (dir: "up" | "down") => {
            focus.current = `${s} ${dir}`;
            moveTo(s, shown[dir === "up" ? i - 1 : i + 1]!);
          };
          return (
            <li
              key={s}
              data-section={s}
              draggable
              onDragStart={(e) => {
                e.dataTransfer.effectAllowed = "move";
                e.dataTransfer.setData("text/plain", s);
                setDragged(s);
              }}
              onDragEnd={() => setDragged(undefined)}
              onDragOver={(e) => {
                if (dragged) e.preventDefault();
              }}
              onDragEnter={(e) => {
                e.preventDefault();
                e.currentTarget.dataset.over = "true";
              }}
              onDragLeave={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget as Node)) delete e.currentTarget.dataset.over;
              }}
              onDrop={(e) => {
                e.preventDefault();
                delete e.currentTarget.dataset.over;
                if (dragged) moveTo(dragged, s);
              }}
              className={cn("flex cursor-grab items-center gap-2 rounded-md border bg-background px-2 py-1 text-sm active:cursor-grabbing data-over:border-primary data-over:bg-accent", dragged === s && "opacity-50")}
            >
              <GripVertical className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
              <span className={cn("min-w-0 flex-1 truncate", hidden && "text-muted-foreground line-through")}>{name(s)}</span>
              <Button type="button" variant="ghost" size="icon" data-move="up" disabled={i === 0} aria-label={t("overview.edit.up", { name: name(s) })} onClick={() => move("up")}>
                <ArrowUp aria-hidden="true" />
              </Button>
              <Button type="button" variant="ghost" size="icon" data-move="down" disabled={i === shown.length - 1} aria-label={t("overview.edit.down", { name: name(s) })} onClick={() => move("down")}>
                <ArrowDown aria-hidden="true" />
              </Button>
              <Button type="button" variant="ghost" size="sm" className="sm:w-28 sm:justify-start" aria-pressed={!hidden} aria-label={t("overview.edit.show", { name: name(s) })} onClick={() => apply(toggleSection(layout, s))}>
                {hidden ? <EyeOff aria-hidden="true" /> : <Eye aria-hidden="true" />}
                <span className="max-sm:hidden">{t(hidden ? "overview.edit.hidden" : "overview.edit.visible")}</span>
              </Button>
            </li>
          );
        })}
      </ul>
      <p role="status" className="sr-only">
        {said}
      </p>
    </section>
  );
}
