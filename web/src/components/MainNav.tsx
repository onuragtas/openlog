import { useQuery } from "@tanstack/react-query";
import { Link, useRouterState } from "@tanstack/react-router";
import { Activity, ChevronRight, Compass, Server, Settings2, ShieldHalf, Target, type LucideIcon } from "lucide-react";
import { useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useMe } from "@/api/account";
import { openIncidentsQuery } from "@/api/alerts";
import { can, type Permission } from "@/api/roles";
import { OperatorNavLink } from "@/components/operator/OperatorNavLink";
import { Badge } from "@/components/ui/badge";
import { activeGroup, isActive, NAV, readOpenGroups, storeOpenGroups, type NavGroupId, type NavItem } from "@/lib/nav";
import { cn } from "@/lib/utils";

export const navItemClass =
  "flex min-h-9 items-center gap-3 rounded-md px-2.5 py-1.5 text-sm text-muted-foreground hover:bg-accent hover:text-accent-foreground pointer-coarse:min-h-10 data-[active=true]:bg-accent data-[active=true]:font-medium data-[active=true]:text-accent-foreground";
const statusActive = "data-[status=active]:bg-accent data-[status=active]:font-medium data-[status=active]:text-accent-foreground";

const GROUP_ICONS: Record<NavGroupId, LucideIcon> = { infrastructure: Server, applications: Activity, explore: Compass, checks: Target, security: ShieldHalf, manage: Settings2 };

/** How many incidents nobody has taken yet. */
function OpenIncidents() {
  const { t } = useTranslation();
  const q = useQuery({ ...openIncidentsQuery(), throwOnError: false });
  if (!q.data) return null;
  return (
    <Badge variant="destructive" className="ml-auto tabular-nums" data-testid="open-incidents">
      {q.data > 99 ? "99+" : q.data}
      <span className="sr-only"> {t("nav.openIncidents")}</span>
    </Badge>
  );
}

export function MainNav({ onNavigate }: { onNavigate?: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const path = useRouterState({ select: (s) => s.location.pathname });
  const role = useMe().data?.role;
  const [open, setOpen] = useState(readOpenGroups);
  const current = activeGroup(path);
  // The group of the page opens when it is entered, and can be closed like any other.
  const [closed, setClosed] = useState<NavGroupId>();
  const [entered, setEntered] = useState(current);
  if (entered !== current) {
    setEntered(current);
    setClosed(undefined);
  }
  const isOpen = (g: NavGroupId) => (g === current ? closed !== g : open.includes(g));
  const toggle = (g: NavGroupId) => {
    if (g === current) return setClosed(closed === g ? undefined : g);
    const next = open.includes(g) ? open.filter((x) => x !== g) : [...open, g];
    setOpen(next);
    storeOpenGroups(next);
  };

  // On a short window the entry of the page can be below the fold, where nobody sees that it is selected.
  const nav = useRef<HTMLElement>(null);
  useEffect(() => {
    nav.current?.querySelector("[aria-current=page]")?.scrollIntoView?.({ block: "nearest" });
  }, [path]);

  const entry = (item: NavItem, nested = false) => {
    const { to, icon: Icon, label } = item;
    const active = isActive(item, path);
    return (
      <Link
        key={to}
        to={to}
        search={(prev: Record<string, unknown>) => ({ range: prev.range, from: prev.from, to: prev.to }) as never}
        onClick={onNavigate}
        // Two entries share the address of the alerts section, so what is selected is decided here.
        activeProps={{}}
        data-active={active}
        aria-current={active ? "page" : undefined}
        className={cn(navItemClass, nested && "pl-9")}
      >
        {!nested && <Icon className="size-4 shrink-0" aria-hidden="true" />}
        <span>{t(label as "nav.hosts")}</span>
        {to === "/alerts/incidents" && <OpenIncidents />}
      </Link>
    );
  };

  return (
    <nav ref={nav} aria-label={t("nav.main")} className="flex flex-1 flex-col gap-0.5 overflow-y-auto p-2">
      {NAV.map((node) => {
        if (!("group" in node)) return entry(node);
        const items = node.items.filter((i) => !i.permission || can(role, i.permission as Permission));
        const Icon = GROUP_ICONS[node.group];
        const expanded = isOpen(node.group);
        return (
          <div key={node.group}>
            <button
              type="button"
              aria-expanded={expanded}
              aria-controls={`${id}-${node.group}`}
              onClick={() => toggle(node.group)}
              className={cn("flex min-h-9 w-full items-center gap-3 rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-accent hover:text-accent-foreground pointer-coarse:min-h-10", node.group === current ? "font-medium text-foreground" : "text-muted-foreground")}
            >
              <Icon className="size-4 shrink-0" aria-hidden="true" />
              <span>{t(`nav.groups.${node.group}`)}</span>
              <ChevronRight className={cn("ml-auto size-4 transition-transform", expanded && "rotate-90")} aria-hidden="true" />
            </button>
            <div id={`${id}-${node.group}`} hidden={!expanded} className="flex flex-col gap-0.5 py-0.5 [&[hidden]]:hidden">
              {items.map((i) => entry(i, true))}
              {node.group === "manage" && <OperatorNavLink className={cn(navItemClass, statusActive)} onNavigate={onNavigate} />}
            </div>
          </div>
        );
      })}
    </nav>
  );
}
