// The links between the pages of one area. Where they do not fit, the strip moves sideways and only sideways.
import { useLocation } from "@tanstack/react-router";
import { useEffect, useRef, type ReactNode } from "react";
import { cn } from "@/lib/utils";

/** For the links inside; the router marks the active one. */
export const TAB_LINK =
  "inline-flex shrink-0 items-center border-b-2 border-transparent px-3 py-2 text-sm whitespace-nowrap text-muted-foreground pointer-coarse:py-2.5 hover:text-foreground data-[status=active]:border-primary data-[status=active]:font-medium data-[status=active]:text-foreground";

export function TabStrip({ label, className, children }: { label: string; className?: string; children: ReactNode }) {
  const nav = useRef<HTMLElement>(null);
  const path = useLocation({ select: (l) => l.pathname });
  // The page somebody is on is in view, also after a reload. Not scrollIntoView, which would move the page as well.
  useEffect(() => {
    const el = nav.current;
    const tab = el?.querySelector<HTMLElement>("[aria-current=page], [data-status=active]");
    if (!el || !tab) return;
    const a = el.getBoundingClientRect();
    const b = tab.getBoundingClientRect();
    if (b.left < a.left || b.right > a.right) el.scrollLeft += b.left - a.left - (a.width - b.width) / 2;
  }, [path]);
  return (
    // overflow-x alone makes the browser scroll vertically too, and lets a column squeeze the strip. The line is a shadow, so that the mark of the active tab
    // lies on it without sticking out.
    <nav ref={nav} aria-label={label} className={cn("flex shrink-0 gap-1 overflow-x-auto overflow-y-hidden overscroll-x-contain shadow-[inset_0_-1px_0_var(--color-border)] [scrollbar-width:none]", className)}>
      {children}
    </nav>
  );
}
