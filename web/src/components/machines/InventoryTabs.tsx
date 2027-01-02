// The two pages of the inventory: what is on the hosts, and which machines are no hosts yet.
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { TAB_LINK, TabStrip } from "@/components/TabStrip";

export function InventoryTabs() {
  const { t } = useTranslation();
  return (
    <TabStrip label={t("machines.tabs.label")}>
      <Link to="/inventory" className={TAB_LINK} activeOptions={{ exact: true, includeSearch: false }}>
        {t("machines.tabs.search")}
      </Link>
      <Link to="/inventory/machines" className={TAB_LINK} activeOptions={{ includeSearch: false }}>
        {t("machines.tabs.machines")}
      </Link>
    </TabStrip>
  );
}
