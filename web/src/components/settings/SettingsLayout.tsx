import { useQuery } from "@tanstack/react-query";
import { Link, Outlet } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { TAB_LINK, TabStrip } from "@/components/TabStrip";
import { useMe } from "@/api/account";
import { operatorMeQuery } from "@/api/operator";
import { can, type Permission } from "@/api/roles";
import { versionQuery } from "@/api/version";
import { PageHeader } from "@/components/AppShell";
import { ReadOnlyNotice } from "@/components/ReadOnly";

const TABS = [
  { to: "/settings/profile", label: "settings.tabs.profile", permission: null },
  { to: "/settings/organization", label: "settings.tabs.organization", permission: null },
  { to: "/settings/members", label: "settings.tabs.members", permission: null },
  { to: "/settings/license-keys", label: "settings.tabs.licenseKeys", permission: "license_keys.list" },
  { to: "/settings/api-keys", label: "settings.tabs.apiKeys", permission: "api_keys.list" },
  { to: "/settings/browser-keys", label: "settings.tabs.browserKeys", permission: "browser_keys.list" },
  { to: "/settings/source-maps", label: "settings.tabs.sourceMaps", permission: "source_maps.list" },
  { to: "/settings/security", label: "settings.tabs.security", permission: null },
  { to: "/settings/sso", label: "sso.tab", permission: "org.update" },
  { to: "/settings/audit-log", label: "settings.tabs.auditLog", permission: "audit.read" },
  { to: "/settings/apm-sampling", label: "settings.tabs.tailSampling", permission: null },
  { to: "/settings/usage", label: "settings.tabs.usage", permission: null },
  { to: "/settings/storage", label: "settings.tabs.storage", permission: "disk_space.read" },
] as const satisfies readonly { to: string; label: string; permission: Permission | null }[];

export function SettingsLayout() {
  const { t } = useTranslation();
  const me = useMe().data;
  const role = me?.role ?? null;
  // Status page incidents: openlog operators only (D-108).
  const op = useQuery({ ...operatorMeQuery(), enabled: !!me?.user }).data;
  // The server itself belongs to whoever may update it: admins of a single installation, superadmins where anybody can sign up (D-168).
  const version = useQuery({ ...versionQuery(), enabled: !!me?.user }).data;
  return (
    <div className="mx-auto w-full max-w-6xl">
      <PageHeader
        title={t("settings.title")}
        subtitle={me?.organization && role ? t("settings.subtitle", { org: me.organization.name, role: t(`settings.roles.${role}`) }) : undefined}
      />
      <TabStrip label={t("settings.tabs.label")} className="mb-4">
        {TABS.filter((tab) => tab.permission === null || can(role, tab.permission)).map((tab) => (
          <Link
            key={tab.to}
            to={tab.to}
            className={TAB_LINK}
          >
            {t(tab.label)}
          </Link>
        ))}
        {version?.update_requests?.can_request && (
          <Link to="/settings/server" className={TAB_LINK}>
            {t("settings.tabs.server")}
          </Link>
        )}
        {op?.operator && (
          <Link to="/settings/status-page" className={TAB_LINK}>
            {t("statusPage.tab")}
          </Link>
        )}
      </TabStrip>
      <ReadOnlyNotice className="mb-4" />
      <Outlet />
    </div>
  );
}
