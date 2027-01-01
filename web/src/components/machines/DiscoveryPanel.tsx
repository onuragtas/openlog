// Who looks, whether new machines are reported, and the hosts that have no security sensor (docs/contracts/discovery.md §4-5).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { hostsWithoutSensorQuery, MACHINES_KEY, updateDiscoverySettings, type DiscoveryStatus } from "@/api/machines";
import { Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { usePermissions } from "@/lib/org-writable";

export function DiscoveryPanel({ status }: { status: DiscoveryStatus }) {
  const { t } = useTranslation();
  const { can } = usePermissions();
  const queryClient = useQueryClient();
  const save = useMutation({ mutationFn: updateDiscoverySettings, onSettled: () => void queryClient.invalidateQueries({ queryKey: MACHINES_KEY }) });
  return (
    <div className="flex flex-col gap-2 rounded-lg border p-3 text-sm" data-testid="discovery-status">
      <p>
        {t("machines.discovery.hosts", { count: status.reporting_hosts })}
        {status.last_run_at && (
          <>
            {" "}
            {t("machines.discovery.lastRun")} <DateTimeText value={status.last_run_at} relative />
          </>
        )}
      </p>
      {status.last_error && <p className="text-destructive-text [overflow-wrap:anywhere]">{status.last_error}</p>}
      {can("security.read") && (
        <>
          <p className="text-muted-foreground">
            {t("machines.discovery.scannerHint")}{" "}
            <Link to="/security/scanner" className="text-primary hover:underline">
              {t("machines.discovery.scannerLink")}
            </Link>
          </p>
          <WriteGuard>
            <label className="flex w-fit items-start gap-2">
              <input type="checkbox" className="mt-1" checked={save.isPending ? save.variables.alert_new : status.alert_new} disabled={!can("security.write") || save.isPending} onChange={(e) => save.mutate({ alert_new: e.target.checked })} />
              <span>
                {t("machines.discovery.alertNew")} <span className="text-muted-foreground">{t("machines.discovery.alertNewHint")}</span>
              </span>
            </label>
          </WriteGuard>
          {status.alert_new && status.learning_until && (
            <p className="text-muted-foreground">
              {t("machines.discovery.learning")} <DateTimeText value={status.learning_until} />
            </p>
          )}
          <FormError error={save.error} />
        </>
      )}
    </div>
  );
}

/** Hosts that have the infra agent and no security sensor: the same question as a machine without an agent. */
export function HostsWithoutSensor() {
  const { t } = useTranslation();
  const q = useQuery(hostsWithoutSensorQuery());
  return (
    <Section title={t("machines.sensor.title")} description={t("machines.sensor.description")}>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.linux_hosts === 0 ? (
        <EmptyState>{t("machines.sensor.noHosts")}</EmptyState>
      ) : q.data.hosts.length === 0 ? (
        <EmptyState>{t("machines.sensor.none")}</EmptyState>
      ) : (
        <div className="flex flex-col gap-2" data-testid="hosts-without-sensor">
          <p className="text-sm">{t("machines.sensor.count", { count: q.data.hosts.length, total: q.data.linux_hosts })}</p>
          <ul className="flex max-h-64 flex-wrap gap-x-4 gap-y-1 overflow-y-auto text-sm">
            {q.data.hosts.map((h) => (
              <li key={h.host_id} className="[overflow-wrap:anywhere]">
                <Link to="/hosts/$hostId" params={{ hostId: h.host_id }} search={{ tab: "security" }} className="text-primary hover:underline">
                  {h.host_name || h.host_id}
                </Link>
              </li>
            ))}
          </ul>
          <Link to="/add-data/$" params={{ _splat: "security/sensor" }} className="w-fit text-sm text-primary hover:underline">
            {t("machines.sensor.command")}
          </Link>
        </div>
      )}
    </Section>
  );
}
