import type { MouseEvent } from "react";

/**
 * The click on a link inside a clickable row, for a component that does not know the router: a plain click runs `open`, and one
 * that asks for a new tab or window is left to the browser. It stops there, so the row does not open a second time.
 */
export function openInApp(e: MouseEvent, open: () => void): void {
  e.stopPropagation();
  if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  e.preventDefault();
  open();
}
