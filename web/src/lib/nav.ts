// The main menu (D-167, D-205): nine entries in the order of the questions. The overview and what is wrong come first, what it runs on and in next, and what
// is set up once last. The mobile drawer has the same groups (mobile/lib/src/ui/nav_drawer.dart).
import { Activity, Bell, BellRing, Boxes, CalendarClock, Container, Database, Flame, Gauge, LayoutDashboard, LineChart, type LucideIcon, MonitorSmartphone, Plug, Radar, Rocket, ScrollText, SearchCode, Server, Settings, ShieldAlert, ShieldHalf, Ship, Target, Waypoints, Wallet } from "lucide-react";

export interface NavItem {
  to: string;
  icon: LucideIcon;
  label: string;
  /** Only roles that have it see the entry; without one everybody does. */
  permission?: string;
  /** What else the entry stands for, or what under `to` belongs to another entry. */
  matches?: (path: string) => boolean;
}

export type NavGroupId = "infrastructure" | "applications" | "explore" | "checks" | "security" | "manage";

/** An entry of its own, or a group of them. */
export type NavNode = NavItem | { group: NavGroupId; items: NavItem[] };

const under = (path: string, to: string) => path === to || path.startsWith(`${to}/`);

export const NAV: readonly NavNode[] = [
  { to: "/overview", icon: Gauge, label: "nav.overview" },
  // The other tabs of the alerts section are set up once, and are in the last group.
  { to: "/alerts/incidents", icon: Bell, label: "nav.incidents" },
  {
    group: "infrastructure",
    items: [
      { to: "/hosts", icon: Server, label: "nav.hosts" },
      { to: "/containers", icon: Container, label: "nav.containers" },
      { to: "/kubernetes", icon: Ship, label: "nav.kubernetes" },
      { to: "/databases", icon: Database, label: "nav.databases" },
      { to: "/integrations", icon: Plug, label: "nav.integrations" },
    ],
  },
  {
    group: "applications",
    items: [
      { to: "/apm", icon: Activity, label: "nav.apm" },
      { to: "/rum", icon: MonitorSmartphone, label: "nav.rum" },
      { to: "/profiles", icon: Flame, label: "nav.profiles" },
    ],
  },
  {
    group: "explore",
    items: [
      { to: "/logs", icon: ScrollText, label: "nav.logs" },
      { to: "/traces", icon: Waypoints, label: "nav.traces" },
      { to: "/metrics", icon: LineChart, label: "nav.metrics" },
      { to: "/query", icon: SearchCode, label: "nav.query" },
      { to: "/inventory", icon: Boxes, label: "nav.inventorySearch" },
    ],
  },
  {
    group: "checks",
    items: [
      { to: "/slos", icon: Target, label: "nav.slos" },
      { to: "/synthetics", icon: Radar, label: "nav.synthetics" },
      { to: "/jobs", icon: CalendarClock, label: "nav.jobs" },
    ],
  },
  {
    group: "security",
    items: [
      { to: "/vulnerabilities", icon: ShieldAlert, label: "nav.vulnerabilities" },
      { to: "/security", icon: ShieldHalf, label: "nav.security", permission: "security.read" },
    ],
  },
  { to: "/dashboards", icon: LayoutDashboard, label: "nav.dashboards" },
  {
    group: "manage",
    items: [
      { to: "/alerts/rules", icon: BellRing, label: "nav.alertRules", matches: (p) => (under(p, "/alerts") && !under(p, "/alerts/incidents")) || under(p, "/anomalies") },
      { to: "/fleet", icon: Rocket, label: "nav.fleet" },
      { to: "/costs", icon: Wallet, label: "nav.costs" },
      { to: "/settings", icon: Settings, label: "nav.settings" },
    ],
  },
];

export const isActive = (item: NavItem, path: string): boolean => (item.matches ? item.matches(path) : under(path, item.to));

/** The group the page is in, which is open whatever the reader closed. */
export function activeGroup(path: string): NavGroupId | undefined {
  for (const n of NAV) if ("group" in n && n.items.some((i) => isActive(i, path))) return n.group;
  // The operator console is listed under the last group and hidden from everybody else.
  return under(path, "/operator") ? "manage" : undefined;
}

const KEY = "openlog.nav.open";

export function readOpenGroups(): NavGroupId[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(KEY) ?? "[]");
    return Array.isArray(v) ? (v as NavGroupId[]) : [];
  } catch {
    return [];
  }
}

export function storeOpenGroups(groups: readonly NavGroupId[]): void {
  try {
    localStorage.setItem(KEY, JSON.stringify(groups));
  } catch {
    // Without storage the menu starts closed next time.
  }
}
