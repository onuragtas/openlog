import { getRouteApi, useNavigate } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/AppShell";
import { HostsWithoutSensor } from "@/components/machines/DiscoveryPanel";
import { InventoryTabs } from "@/components/machines/InventoryTabs";
import { MachinesList } from "@/components/machines/MachinesList";
import { usePermissions } from "@/lib/org-writable";

const route = getRouteApi("/app/inventory/machines");

/** /inventory/machines: machines on the organization's networks that have no agent (D-179). */
export function MachinesPage() {
  const { t } = useTranslation();
  const search = route.useSearch();
  const navigate = useNavigate({ from: "/inventory/machines" });
  const { can } = usePermissions();
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title={t("machines.pageTitle")} subtitle={t("machines.subtitle")} />
      <InventoryTabs />
      <MachinesList search={search} onSearch={(patch) => void navigate({ search: (prev) => ({ ...prev, ...patch }) })} />
      {can("security.read") && <HostsWithoutSensor />}
    </div>
  );
}
