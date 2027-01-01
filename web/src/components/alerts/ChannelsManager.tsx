import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  alertChannelsQuery,
  deleteAlertChannel,
  testAlertChannel,
  type AlertChannel,
  type AlertChannelTestResult,
} from "@/api/alerts";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { DateTimeText } from "@/components/settings/common";
import { SecretReveal } from "@/components/settings/SecretReveal";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { timeOf, useLocalList } from "@/lib/list";
import { usePermissions } from "@/lib/org-writable";
import { ChannelTypeLabel } from "./badges";
import { ChannelForm, TestResult } from "./ChannelForm";

function ChannelRow({ channel, canManage, onEdit }: { channel: AlertChannel; canManage: boolean; onEdit: () => void }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [result, setResult] = useState<AlertChannelTestResult | Error | null>(null);
  const test = useMutation({
    mutationFn: () => testAlertChannel(channel.id),
    onSuccess: (r) => {
      setResult(r);
      void queryClient.invalidateQueries({ queryKey: ["alerts", "channels"] });
    },
    onError: (e) => setResult(e),
  });
  const remove = useMutation({ mutationFn: () => deleteAlertChannel(channel.id), onSuccess: () => void queryClient.invalidateQueries({ queryKey: ["alerts"] }) });
  const region = (channel.config.pagerduty?.region ?? channel.config.opsgenie?.region ?? "us").toUpperCase();
  const destination =
    channel.type === "email"
      ? (channel.config.to ?? []).join(", ")
      : channel.type === "pagerduty"
        ? t("alerts.channels.onCallDestination", { region, detail: t(`alerts.channels.types.${channel.type}`) })
        : channel.type === "opsgenie"
          ? t("alerts.channels.onCallDestination", { region, detail: channel.config.opsgenie?.priority || t("alerts.channels.priorityAuto") })
          : channel.type === "telegram"
            ? channel.config.telegram?.message_thread_id
              ? t("alerts.channels.telegramTopic", { chat: channel.config.telegram.chat_id, topic: channel.config.telegram.message_thread_id })
              : (channel.config.telegram?.chat_id ?? "")
            : (channel.secret_hints.url ?? "");
  return (
    <TableRow data-testid="channel-row">
      <TableCell>
        <span className="font-medium">{channel.name}</span>
        {!channel.enabled && (
          <Badge variant="muted" className="ml-2">
            {t("alerts.channels.disabled")}
          </Badge>
        )}
      </TableCell>
      <TableCell className="whitespace-nowrap">
        <ChannelTypeLabel type={channel.type} />
      </TableCell>
      <TableCell label={t("alerts.channels.columns.destination")} className="max-w-xs truncate font-mono text-xs max-md:break-all" title={destination}>
        {destination}
      </TableCell>
      <TableCell label={t("alerts.channels.columns.last")} className="whitespace-nowrap text-sm">
        {channel.last_delivery ? (
          <span className="inline-flex items-center gap-2">
            <Badge variant={channel.last_delivery.status === "delivered" ? "success" : "destructive"}>{t(`alerts.deliveries.statuses.${channel.last_delivery.status}`)}</Badge>
            <DateTimeText value={channel.last_delivery.at} relative />
          </span>
        ) : (
          <span className="text-muted-foreground">{t("alerts.channels.never")}</span>
        )}
      </TableCell>
      <TableCell>
        {canManage && (
          <div className="flex flex-col items-end gap-1 max-md:items-start">
            <div className="flex flex-wrap justify-end gap-2 max-md:justify-start">
              <Button type="button" variant="outline" size="sm" disabled={test.isPending} onClick={() => test.mutate()}>
                {t("alerts.channels.test")}
              </Button>
              <Button type="button" variant="outline" size="sm" onClick={onEdit}>
                {t("alerts.channels.edit")}
              </Button>
              <ConfirmAction label={t("alerts.channels.delete")} confirmLabel={t("alerts.channels.confirmDelete")} destructive pending={remove.isPending} onConfirm={() => remove.mutate()} />
            </div>
            {result && <TestResult result={result} />}
          </div>
        )}
      </TableCell>
    </TableRow>
  );
}

export function ChannelsManager() {
  const { t } = useTranslation();
  const canManage = usePermissions().can("alerts.manage");
  const q = useQuery(alertChannelsQuery());
  const columns = useMemo(
    () => ({
      name: (c: AlertChannel) => c.name,
      type: (c: AlertChannel) => t(`alerts.channels.types.${c.type}`),
      last: (c: AlertChannel) => timeOf(c.last_delivery?.at),
    }),
    [t],
  );
  const list = useLocalList(q.data?.channels, columns, "name", "asc", 50, "ChannelsManager");
  const [editing, setEditing] = useState<AlertChannel | "new" | null>(null);
  const [generated, setGenerated] = useState<string | null>(null);
  return (
    <div className="flex flex-col gap-3">
      {q.data && !q.data.secrets_configured && (
        <p role="alert" className="rounded-lg border border-warning/60 bg-warning/10 px-3 py-2 text-sm">
          {t("alerts.channels.secretsMissing")}
        </p>
      )}
      {!canManage && (
        <p role="note" className="text-sm text-muted-foreground">
          {t("alerts.channels.readOnly")}
        </p>
      )}
      {generated && <SecretReveal label={t("alerts.channels.generatedSecret")} secret={generated} onDone={() => setGenerated(null)} />}
      {canManage && editing === null && (
        <div>
          <Button type="button" onClick={() => setEditing("new")}>
            <Plus aria-hidden="true" />
            {t("alerts.channels.new")}
          </Button>
        </div>
      )}
      {editing !== null && (
        <div className="rounded-xl border bg-card p-4">
          <ChannelForm key={editing === "new" ? "new" : editing.id} channel={editing === "new" ? null : editing} onDone={() => setEditing(null)} onGenerated={setGenerated} />
        </div>
      )}
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.channels.length === 0 ? (
        <EmptyState>{t("alerts.channels.empty")}</EmptyState>
      ) : (
        <div className="rounded-xl border bg-card">
          <Table mobile="stack">
            <TableHeader>
              <TableRow>
                <SortableHead column="name" defaultDir="asc" {...list.head}>{t("alerts.channels.columns.name")}</SortableHead>
                <SortableHead column="type" defaultDir="asc" {...list.head}>{t("alerts.channels.columns.type")}</SortableHead>
                <TableHead>{t("alerts.channels.columns.destination")}</TableHead>
                <SortableHead column="last" {...list.head}>{t("alerts.channels.columns.last")}</SortableHead>
                <TableHead>
                  <span className="sr-only">{t("alerts.channels.test")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {list.visible.map((c) => (
                <ChannelRow key={c.id} channel={c} canManage={canManage} onEdit={() => setEditing(c)} />
              ))}
            </TableBody>
          </Table>
          <ListPager list={list} count={list.visible.length} hasMore={list.hasMore} />
        </div>
      )}
    </div>
  );
}
