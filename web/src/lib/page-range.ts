/** Sections whose screens show the present state, or bring a time filter of their own. */
const SECTIONS = ["/traces", "/settings", "/inventory", "/fleet", "/alerts", "/security", "/add-data", "/vulnerabilities", "/slos", "/jobs", "/synthetics", "/operator", "/integrations/cloud", "/overview"];
/** Lists of the present state whose detail screens do have charts. */
const LISTS = ["/hosts", "/dashboards"];
/** Tabs of a host that are about its latest inventory, or have their own time filter. */
const HOST_TABS = ["services", "inventory", "changes", "vulnerabilities"];

/** Whether the time range of the top bar changes anything on a page. A control that does nothing is not shown. */
export function usesTimeRange(pathname: string, tab?: unknown): boolean {
  const path = pathname.replace(/\/+$/, "");
  if (path === "/traces") return true; // the list; one trace is a moment of its own
  if (LISTS.includes(path) || SECTIONS.some((s) => path === s || path.startsWith(`${s}/`))) return false;
  return !(path.startsWith("/hosts/") && !path.includes("/integrations/") && HOST_TABS.includes(String(tab)));
}
