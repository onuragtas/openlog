// Hosts that run the security sensor, by name (docs/contracts/security-sensor.md, D-163). Router-free but for its links.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { securitySensorsQuery } from "@/api/security";
import { ListPager } from "@/components/ListPager";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, LoadingState } from "@/components/StateViews";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { SecurityLoadError } from "./parts";
import { SensorActions, SensorDocsLink, SensorNotes, SensorState } from "./SensorParts";

export function SensorsList({ search, onSearch }: { search: string; onSearch: (q: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  // The server has one order, by name.
  const saved = useListState<"name">("name", "asc", 50, "SecuritySensors");
  const list = { ...saved, state: { ...saved.state, limit: Math.min(saved.state.limit, SECURITY_PAGE_SIZES.at(-1)!) } };
  const { toFirstPage } = saved;
  const q = useQuery(securitySensorsQuery(search, { limit: list.state.limit, offset: list.state.offset }));

  const lastSearch = useRef(search);
  useEffect(() => {
    if (lastSearch.current === search) return;
    lastSearch.current = search;
    toFirstPage();
  }, [search, toFirstPage]);
  // Removing the last sensor of the last page must not leave an empty one.
  const emptyPage = q.isSuccess && !q.isPlaceholderData && q.data.sensors.length === 0 && saved.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);

  const [draft, setDraft] = useState(search);
  const [shown, setShown] = useState(search);
  if (shown !== search) {
    setShown(search);
    setDraft(search);
  }
  const submit = (e?: FormEvent) => {
    e?.preventDefault();
    if (draft.trim() !== search) onSearch(draft.trim());
  };

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">{t("security.sensors.intro")}</p>
      <form role="search" onSubmit={submit} className="relative w-full sm:w-72">
        <label htmlFor={`${id}-q`} className="sr-only">
          {t("security.sensors.search")}
        </label>
        <Search className="pointer-events-none absolute top-2.5 left-2.5 size-4 text-muted-foreground" aria-hidden="true" />
        <Input id={`${id}-q`} type="search" className="pl-8" maxLength={200} placeholder={t("security.sensors.searchPlaceholder")} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => submit()} />
      </form>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {q.data.sensors.length === 0 ? (
            <EmptyState>
              {search ? (
                <p>{t("security.sensors.emptyFiltered")}</p>
              ) : (
                <>
                  <p className="font-medium text-foreground">{t("security.sensors.empty")}</p>
                  <p className="mt-1 mb-2">{t("security.sensors.emptyHint")}</p>
                  <SensorDocsLink />
                </>
              )}
            </EmptyState>
          ) : (
            <>
              <p className="border-b px-3 py-2 text-xs text-muted-foreground">{t("security.sensors.total", { count: q.data.total })}</p>
              <Table mobile="stack" data-testid="security-sensors">
                <TableHeader>
                  <TableRow>
                    <TableHead>{t("security.sensors.columns.host")}</TableHead>
                    <TableHead>{t("security.sensors.columns.state")}</TableHead>
                    <TableHead>{t("security.sensors.columns.lastContact")}</TableHead>
                    <TableHead>{t("security.sensors.columns.version")}</TableHead>
                    <TableHead className="text-right">{t("security.sensors.columns.openFindings")}</TableHead>
                    <TableHead>{t("security.sensors.columns.notes")}</TableHead>
                    <TableHead>
                      <span className="sr-only">{t("security.actions.label")}</span>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {q.data.sensors.map((s) => (
                    <TableRow key={s.host_id} data-testid="sensor-row" className="align-top">
                      <TableCell className="max-w-72 min-w-44 font-medium [overflow-wrap:anywhere] whitespace-normal">
                        <Link to="/hosts/$hostId" params={{ hostId: s.host_id }} search={{ tab: "security" }} className="hover:underline">
                          {s.host_name || s.host_id}
                        </Link>
                      </TableCell>
                      <TableCell className="max-w-72 whitespace-normal max-md:w-auto">
                        <SensorState sensor={s} />
                      </TableCell>
                      <TableCell label={t("security.sensors.columns.lastContact")} className="whitespace-nowrap">
                        <DateTimeText value={s.last_contact_at} relative />
                      </TableCell>
                      <TableCell label={t("security.sensors.columns.version")} className="font-mono text-xs [overflow-wrap:anywhere]">
                        {s.version || "–"}
                      </TableCell>
                      <TableCell label={t("security.sensors.columns.openFindings")} className="text-right tabular-nums max-md:text-left">
                        {s.open_findings > 0 ? (
                          <Link to="/security/findings" search={{ subject_type: "host", subject_id: s.host_id }} className="text-primary hover:underline">
                            {formatNumber(s.open_findings, locale)}
                          </Link>
                        ) : (
                          formatNumber(0, locale)
                        )}
                      </TableCell>
                      <TableCell className="whitespace-normal">
                        <SensorNotes sensor={s} />
                      </TableCell>
                      <TableCell>
                        <SensorActions hostId={s.host_id} />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
              <ListPager list={list} count={q.data.sensors.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
            </>
          )}
        </div>
      )}
    </div>
  );
}
