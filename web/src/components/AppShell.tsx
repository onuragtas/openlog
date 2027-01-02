import { useQueryClient } from "@tanstack/react-query";
import { Outlet, useNavigate, useRouterState, useSearch } from "@tanstack/react-router";
import { LogOut, Menu, MoreVertical, X } from "lucide-react";
import { AddDataButton } from "@/components/onboarding/AddDataButton";
import { Popover } from "radix-ui";
import { useTranslation } from "react-i18next";
import { logout, useMe } from "@/api/account";
import { EmailVerificationBanner } from "@/components/EmailVerificationBanner";
import { MainNav, navItemClass } from "@/components/MainNav";
import { needsTwoFactorSetup, TwoFactorBanner, TwoFactorGate } from "@/components/TwoFactorNotice";
import { AccountLanguageSwitch } from "@/components/LanguageSwitch";
import { UserLanguageSync } from "@/components/UserLanguageSync";
import { OrgSwitcher } from "@/components/settings/OrgSwitcher";
import { StorageBanner } from "@/components/settings/StorageBanner";
import { UsageBanner } from "@/components/settings/UsageBanner";
import { SaaSBanner } from "@/components/operator/SaaSBanner";
import { SsoSignOutButton } from "@/components/SsoSignOutButton";
import { ThemeToggle } from "@/components/ThemeToggle";
import { TimeRangePicker } from "@/components/TimeRangePicker";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent } from "@/components/ui/sheet";
import { UpdateBanner } from "@/components/UpdateBanner";
import { AutoRefreshControl } from "@/components/AutoRefreshControl";
import { useAutoRefresh } from "@/lib/use-auto-refresh";
import { autoRefreshMs, effectiveRefresh, parseRefreshInterval, readStoredRefresh, storeRefresh } from "@/lib/auto-refresh";
import { useNavDrawer } from "@/lib/nav-drawer";
import { usesTimeRange } from "@/lib/page-range";
import { isCustomRange, type RangeSpec } from "@/lib/time";
import { useState } from "react";

/** Range picker bound to the URL (`range` / `from` / `to` on every route). */
export function UrlTimeRangePicker() {
  const search = useSearch({ strict: false }) as RangeSpec;
  const navigate = useNavigate();
  return (
    <TimeRangePicker
      value={{ range: search.range, from: search.from, to: search.to }}
      onChange={(spec) =>
        void navigate({
          to: ".",
          search: (prev: Record<string, unknown>) => ({ ...prev, range: spec.range, from: spec.from, to: spec.to }),
          replace: false,
        } as never)
      }
    />
  );
}

/**
 * Refresh now + auto-refresh interval bound to the URL (`refresh`, retained across navigations by the root route) with
 * the browser's remembered choice as the default. Ticks only for relative ranges.
 */
export function UrlAutoRefreshControl() {
  const search = useSearch({ strict: false }) as RangeSpec & { refresh?: string };
  const navigate = useNavigate();
  const [stored, setStored] = useState(readStoredRefresh);
  const range = { range: search.range, from: search.from, to: search.to };
  const value = effectiveRefresh(parseRefreshInterval(search.refresh), stored);
  useAutoRefresh(autoRefreshMs(range, value));
  return (
    <AutoRefreshControl
      value={value}
      disabled={isCustomRange(range)}
      onChange={(v) => {
        storeRefresh(v);
        setStored(v);
        void navigate({ to: ".", search: (prev: Record<string, unknown>) => ({ ...prev, refresh: v }), replace: true } as never);
      }}
    />
  );
}

/** Logo, navigation and sign-out; rendered in the desktop sidebar and in the mobile drawer. */
function SidebarContent({ onNavigate, closeButton }: { onNavigate?: () => void; closeButton?: React.ReactNode }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  return (
    <>
      <div className="flex h-14 shrink-0 items-center gap-2 border-b px-3">
        <img src="/favicon.svg" alt="" className="size-7" />
        <span className="mr-auto text-base font-semibold tracking-tight">{t("app.name")}</span>
        {closeButton}
      </div>
      <MainNav onNavigate={onNavigate} />
      <div className="border-t p-2">
        <button
          type="button"
          onClick={() => {
            onNavigate?.();
            void logout()
              .catch(() => undefined)
              .finally(() => {
                queryClient.clear();
                void navigate({ to: "/login" });
              });
          }}
          className={`${navItemClass} w-full`}
        >
          <LogOut className="size-4 shrink-0" aria-hidden="true" />
          <span>{t("nav.signOut")}</span>
        </button>
        <SsoSignOutButton className={`${navItemClass} w-full`} onBeforeSignOut={onNavigate} goToLogin={() => void navigate({ to: "/login" })} />
      </div>
    </>
  );
}

/** Phone top-bar overflow menu: account, language and theme. */
function MoreMenu() {
  const { t } = useTranslation();
  const me = useMe().data;
  return (
    <Popover.Root>
      <Popover.Trigger asChild>
        <Button variant="ghost" size="icon" aria-label={t("app.moreOptions")} className="md:hidden">
          <MoreVertical aria-hidden="true" />
        </Button>
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          align="end"
          sideOffset={6}
          collisionPadding={8}
          className="z-50 flex w-64 max-w-[calc(100vw-1rem)] flex-col gap-3 rounded-lg border bg-card p-3 text-sm text-card-foreground shadow-lg"
        >
          {me?.user && (
            <div className="flex min-w-0 flex-col gap-1">
              <span className="truncate text-muted-foreground">{me.user.email}</span>
              {me.role && (
                <Badge variant="muted" className="w-fit">
                  {t(`settings.roles.${me.role}`)}
                </Badge>
              )}
            </div>
          )}
          <div className="flex items-center justify-between gap-2">
            <span className="text-muted-foreground">{t("language.label")}</span>
            <AccountLanguageSwitch />
          </div>
          <div className="flex items-center justify-between gap-2">
            <span className="text-muted-foreground">{t("theme.label")}</span>
            <ThemeToggle />
          </div>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}

export function AppShell() {
  const { t } = useTranslation();
  const me = useMe().data;
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const [drawerOpen, setDrawerOpen] = useNavDrawer(pathname);
  const tab = useSearch({ strict: false, select: (x: { tab?: string }) => x.tab }) as string | undefined;
  const showRange = usesTimeRange(pathname, tab);

  return (
    <div className="flex h-full min-h-0 print:block print:h-auto">
      <a href="#main" className="print:hidden sr-only z-50 rounded bg-primary px-3 py-2 text-primary-foreground focus:not-sr-only focus:absolute focus:top-2 focus:left-2">
        {t("app.skipToContent")}
      </a>
      <aside className="hidden w-56 shrink-0 flex-col border-r bg-sidebar lg:flex print:hidden">
        <SidebarContent />
      </aside>
      <Sheet open={drawerOpen} onOpenChange={setDrawerOpen}>
        <SheetContent side="left" title={t("nav.main")} showHeader={false} className="bg-sidebar lg:hidden" overlayClassName="lg:hidden" id="nav-drawer">
          <SidebarContent
            onNavigate={() => setDrawerOpen(false)}
            closeButton={
              <Button variant="ghost" size="icon" aria-label={t("nav.closeMenu")} onClick={() => setDrawerOpen(false)}>
                <X aria-hidden="true" />
              </Button>
            }
          />
        </SheetContent>
      </Sheet>
      <div className="flex min-w-0 flex-1 flex-col print:block">
        <header className="flex print:hidden h-14 shrink-0 items-center gap-1.5 border-b px-2 sm:gap-2 sm:px-4">
          <Button
            variant="ghost"
            size="icon"
            className="shrink-0 lg:hidden"
            aria-label={t("nav.openMenu")}
            aria-expanded={drawerOpen}
            aria-controls="nav-drawer"
            onClick={() => setDrawerOpen(true)}
          >
            <Menu aria-hidden="true" />
          </Button>
          <OrgSwitcher className="mr-auto" />
          <AddDataButton />
          {showRange && <UrlTimeRangePicker />}
          {(showRange || pathname === "/overview") && <UrlAutoRefreshControl />}
          <div className="hidden items-center gap-2 md:flex">
            <AccountLanguageSwitch />
            <ThemeToggle />
          </div>
          <MoreMenu />
        </header>
        <UserLanguageSync />
        <div className="contents print:hidden">
          <UpdateBanner />
          <EmailVerificationBanner />
          <TwoFactorBanner />
          <UsageBanner />
          <StorageBanner />
          <SaaSBanner />
        </div>
        <main id="main" tabIndex={-1} className="min-h-0 flex-1 overflow-auto p-4 md:p-6 print:overflow-visible print:p-0">
          {needsTwoFactorSetup(me) ? <TwoFactorGate /> : <Outlet />}
        </main>
      </div>
    </div>
  );
}

export function PageHeader({ title, subtitle, actions }: { title: React.ReactNode; subtitle?: string; actions?: React.ReactNode }) {
  return (
    <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
      <div className="min-w-0">
        <h1 className="text-xl font-semibold tracking-tight break-words">{title}</h1>
        {subtitle && <p className="text-sm text-muted-foreground">{subtitle}</p>}
      </div>
      {actions && <div className="flex w-full min-w-0 flex-wrap items-center gap-2 sm:w-auto">{actions}</div>}
    </div>
  );
}

export { Button };
