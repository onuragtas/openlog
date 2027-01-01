// What changed on a host between its inventory snapshots, shown as a tab of the host screen (D-159). Everything in a row was
// written on the monitored host, so it is only ever rendered as text.
import { useQuery } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { hostChangesQuery, type ChangeFilters, type ChangeSort, type InventoryChange } from "@/api/changes";
import { ListPager } from "@/components/ListPager";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { CHANGE_CATEGORIES, CHANGE_DAYS, CHANGE_KINDS, fieldChanges, packageName, type FieldChange } from "@/lib/changes";
import { formatDateTime } from "@/lib/format";
import { timeOf, useListState } from "@/lib/list";

const KIND_VARIANT = { added: "warning", removed: "muted", changed: "outline" } as const;

const categoryLabel = (c: string) => translateOptional(`inventory.categories.${c}`, c);

function Fields({ fields }: { fields: FieldChange[] }) {
  return (
    <ul className="flex flex-col gap-0.5 font-mono text-xs break-all">
      {fields.map((f) => (
        <li key={f.field}>
          <span className="text-muted-foreground">{f.field}: </span>
          {f.from !== undefined && f.to !== undefined ? `${f.from} → ${f.to}` : (f.to ?? f.from)}
        </li>
      ))}
    </ul>
  );
}

function Details({ change }: { change: InventoryChange }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <div className="flex flex-col gap-1.5">
      <Fields fields={fieldChanges(change.old, change.new)} />
      {change.explained_by && change.category !== "package" && (
        <p className="text-xs text-muted-foreground">{t("changes.byPackage", { name: packageName(change.explained_by) })}</p>
      )}
      {change.related.length > 0 && (
        <details className="text-xs">
          <summary className="cursor-pointer text-muted-foreground">{t("changes.related", { count: change.related.length })}</summary>
          <ul className="mt-1 flex flex-col gap-1 border-l pl-3">
            {change.related.map((r) => (
              <li key={`${r.category}/${r.key}`}>
                {categoryLabel(r.category)} · <span className="font-mono break-all">{r.key}</span> · {t(`changes.kinds.${r.kind}`)}
                <Fields fields={fieldChanges(r.old, r.new)} />
              </li>
            ))}
          </ul>
        </details>
      )}
      {change.during_deployment && (
        <p className="text-xs">
          <Badge variant="outline" title={t("changes.duringDeploymentHint")}>{t("changes.duringDeployment")}</Badge>
        </p>
      )}
      {change.deployments.map((d) => (
        <p key={`${d.service}/${d.service_namespace}/${d.environment}/${d.t}`} className="text-xs" data-testid="change-deployment">
          <Badge variant="secondary">{t("changes.deployment")}</Badge>{" "}
          <span className="font-mono">
            {d.service} {d.previous_version ? `${d.previous_version} → ${d.version}` : d.version}
          </span>{" "}
          <time dateTime={d.timestamp} className="text-muted-foreground">{formatDateTime(d.t, locale)}</time>
        </p>
      ))}
    </div>
  );
}

export interface HostChangesProps {
  hostId: string;
  /** A range from the address, such as an incident's link, instead of the last days. Unix ms. */
  window?: { from: number; to: number };
  onClearWindow?: () => void;
}

export function HostChanges({ hostId, window, onClearWindow }: HostChangesProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const [filters, setFilters] = useState<ChangeFilters>({ days: 7, category: "", kind: "", unexplained: false, q: "" });
  const list = useListState<ChangeSort>("time", "desc", 50, "HostChanges");
  const { toFirstPage } = list;
  // Other filters make another list.
  useEffect(toFirstPage, [filters, window?.from, window?.to, toFirstPage]);
  const q = useQuery(hostChangesQuery(hostId, { ...filters, window }, list.state));
  const set = (patch: Partial<ChangeFilters>) => setFilters((f) => ({ ...f, ...patch }));
  const changes = q.data?.changes ?? [];

  return (
    <section className="flex flex-col gap-3" aria-label={t("host.tabs.changes")}>
      <p className="text-xs text-muted-foreground">{t("changes.hint")}</p>
      <div className="flex flex-wrap items-end gap-3">
        <div className="flex flex-col gap-1">
          <Label htmlFor={`${id}-days`} className="text-xs">{t("changes.filters.range")}</Label>
          <NativeSelect id={`${id}-days`} value={window ? "" : String(filters.days)}
            onChange={(e) => {
              if (!e.target.value) return;
              set({ days: Number(e.target.value) });
              onClearWindow?.();
            }}
          >
            {window && <option value="">{t("changes.filters.window", { from: formatDateTime(window.from, locale), to: formatDateTime(window.to, locale) })}</option>}
            {CHANGE_DAYS.map((d) => (
              <option key={d} value={d}>
                {t("changes.filters.days", { count: d })}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-1">
          <Label htmlFor={`${id}-category`} className="text-xs">{t("changes.columns.category")}</Label>
          <NativeSelect id={`${id}-category`} value={filters.category} onChange={(e) => set({ category: e.target.value as ChangeFilters["category"] })}>
            <option value="">{t("changes.filters.any")}</option>
            {CHANGE_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {categoryLabel(c)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-1">
          <Label htmlFor={`${id}-kind`} className="text-xs">{t("changes.columns.kind")}</Label>
          <NativeSelect id={`${id}-kind`} value={filters.kind} onChange={(e) => set({ kind: e.target.value as ChangeFilters["kind"] })}>
            <option value="">{t("changes.filters.any")}</option>
            {CHANGE_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`changes.kinds.${k}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex w-full flex-col gap-1 sm:w-64">
          <Label htmlFor={`${id}-q`} className="text-xs">{t("changes.filters.search")}</Label>
          <Input id={`${id}-q`} type="search" value={filters.q} placeholder="nginx" onChange={(e) => set({ q: e.target.value })} />
        </div>
        <label className="flex h-9 items-center gap-2 text-sm">
          <input type="checkbox" checked={filters.unexplained} onChange={(e) => set({ unexplained: e.target.checked })} />
          {t("changes.filters.unexplained")}
        </label>
        <label className="flex h-9 items-center gap-2 text-sm">
          <input type="checkbox" checked={list.state.sort === "relevance"} onChange={(e) => (e.target.checked ? list.head.onSort("relevance", "asc") : list.head.onSort("time", "desc"))} />
          {t("changes.filters.unusualFirst")}
        </label>
      </div>

      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : changes.length === 0 && list.state.offset === 0 ? (
        <EmptyState>
          <p>{t("changes.empty")}</p>
          <p className="mt-1 text-xs">{t("changes.emptyHint")}</p>
        </EmptyState>
      ) : (
        <div className="rounded-xl border bg-card">
          <Table mobile="stack" data-testid="host-changes">
            <TableHeader>
              <TableRow>
                <SortableHead column="time" {...list.head}>{t("changes.columns.time")}</SortableHead>
                <SortableHead column="kind" defaultDir="asc" {...list.head}>{t("changes.columns.kind")}</SortableHead>
                <SortableHead column="category" defaultDir="asc" {...list.head}>{t("changes.columns.category")}</SortableHead>
                <SortableHead column="key" defaultDir="asc" {...list.head}>{t("changes.columns.item")}</SortableHead>
                <TableHead>{t("changes.columns.details")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {changes.map((c) => (
                <TableRow key={`${c.time}/${c.category}/${c.key}/${c.kind}`} data-testid="change-row">
                  <TableCell className="text-xs whitespace-nowrap">
                    <time dateTime={c.time} title={t("changes.between", { from: formatDateTime(timeOf(c.previous_time) ?? 0, locale), to: formatDateTime(timeOf(c.time) ?? 0, locale) })}>
                      {formatDateTime(timeOf(c.time) ?? 0, locale)}
                    </time>
                  </TableCell>
                  <TableCell className="max-md:w-auto">
                    <Badge variant={KIND_VARIANT[c.kind]}>{t(`changes.kinds.${c.kind}`)}</Badge>
                  </TableCell>
                  <TableCell label={t("changes.columns.category")} className="text-xs">{categoryLabel(c.category)}</TableCell>
                  <TableCell label={t("changes.columns.item")} className="max-w-72 font-mono text-xs break-all whitespace-normal">{c.key}</TableCell>
                  <TableCell label={t("changes.columns.details")} className="max-w-120 whitespace-normal">
                    <Details change={c} />
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPager list={list} count={changes.length} hasMore={q.data.has_more} />
        </div>
      )}
    </section>
  );
}
