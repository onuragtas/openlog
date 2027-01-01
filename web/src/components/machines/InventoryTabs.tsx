// The two pages of the inventory: what is on the hosts, and which machines are no hosts yet.
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

const link = "inline-flex min-h-10 items-center border-b-2 border-transparent px-3 text-sm text-muted-foreground hover:text-foreground";
const active = { className: "border-primary! text-foreground! font-medium" };

export function InventoryTabs() {
  const { t } = useTranslation();
  return (
    <nav aria-label={t("machines.tabs.label")} className="flex gap-1 overflow-x-auto border-b">
      <Link to="/inventory" className={link} activeProps={active} activeOptions={{ exact: true, includeSearch: false }}>
        {t("machines.tabs.search")}
      </Link>
      <Link to="/inventory/machines" className={link} activeProps={active} activeOptions={{ includeSearch: false }}>
        {t("machines.tabs.machines")}
      </Link>
    </nav>
  );
}
