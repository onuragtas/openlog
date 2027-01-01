// Machines without an agent: who saw them, what they probably are, and what somebody decided (docs/contracts/discovery.md §4, D-179).
// Names, banners and titles were written by the machines themselves, so they are text and never markup.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { decideMachines, MACHINES_KEY, machinesQuery, type Machine, type MachineDecision, type MachineSort, type MachineState } from "@/api/machines";
import { Field } from "@/components/alerts/fields";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { ignoreUntil, installName, installTarget, MACHINE_DECISIONS, MACHINE_FILTERS, MACHINE_PAGE_SIZES, type MachineFilter } from "@/lib/machines";
import { usePermissions } from "@/lib/org-writable";
import { DiscoveryPanel } from "./DiscoveryPanel";

export interface MachinesSearch {
  state?: string;
  q?: string;
}

export function MachinesList({ search, onSearch }: { search: MachinesSearch; onSearch: (patch: MachinesSearch) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const canDecide = usePermissions().can("security.write");
  const filter: MachineFilter = MACHINE_FILTERS.find((f) => f === search.state) ?? "";
  const saved = useListState<MachineSort>("last_seen", "desc", 50, "Machines");
  const list = { ...saved, state: { ...saved.state, limit: Math.min(saved.state.limit, 200) } };
  const { toFirstPage } = saved;
  const q = useQuery(machinesQuery({ ...(filter ? { state: filter } : {}), ...(search.q ? { q: search.q } : {}) }, list.state));

  const key = `${filter}\n${search.q ?? ""}`;
  const last = useRef(key);
  useEffect(() => {
    if (last.current === key) return;
    last.current = key;
    toFirstPage();
  }, [key, toFirstPage]);
  // Deciding about everything on the last page must not leave an empty one.
  const machines = q.data?.machines ?? [];
  const emptyPage = q.isSuccess && !q.isPlaceholderData && machines.length === 0 && saved.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);

  const [draft, setDraft] = useState(search.q ?? "");
  const [shown, setShown] = useState(search.q);
  if (shown !== search.q) {
    setShown(search.q);
    setDraft(search.q ?? "");
  }
  const submit = (e?: FormEvent) => {
    e?.preventDefault();
    const next = draft.trim() || undefined;
    if (next !== search.q) onSearch({ q: next });
  };

  const [picked, setPicked] = useState<ReadonlySet<string>>(() => new Set());
  // Only what is on the screen is decided about.
  const selected = machines.filter((m) => picked.has(m.id)).map((m) => m.id);
  const pick = (ids: string[], on: boolean) =>
    setPicked((old) => {
      const next = new Set(old);
      for (const x of ids) if (on) next.add(x); else next.delete(x);
      return next;
    });
  const choosing = canDecide && filter !== "closed";

  const count = (f: MachineFilter): number | undefined => {
    if (!q.data) return undefined;
    if (f === "closed") return q.data.closed;
    return f ? (q.data.by_state[f] ?? 0) : Object.values(q.data.by_state).reduce((a, b) => a + b, 0);
  };

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-muted-foreground">{t("machines.intro")}</p>
      {q.data && <DiscoveryPanel status={q.data.discovery} />}
      <div role="group" aria-label={t("machines.filter")} className="flex flex-wrap gap-2">
        {MACHINE_FILTERS.map((f) => (
          <Button key={f} type="button" size="sm" variant={filter === f ? "default" : "outline"} aria-pressed={filter === f} onClick={() => onSearch({ state: f || undefined })}>
            {t(`machines.states.${f || "all"}`)}
            <span className="font-mono tabular-nums">{count(f) === undefined ? "–" : formatNumber(count(f)!, locale)}</span>
          </Button>
        ))}
      </div>
      <form role="search" onSubmit={submit} className="relative w-full sm:w-80">
        <label htmlFor={`${id}-q`} className="sr-only">
          {t("machines.search")}
        </label>
        <Search className="pointer-events-none absolute top-2.5 left-2.5 size-4 text-muted-foreground" aria-hidden="true" />
        <Input id={`${id}-q`} type="search" className="pl-8" maxLength={200} placeholder={t("machines.search")} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => submit()} />
      </form>
      {selected.length > 0 && <DecisionForm key={selected.join()} ids={selected} onDone={() => setPicked(new Set())} />}
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {machines.length === 0 ? (
            <EmptyState>{search.q || filter ? t("machines.emptyFiltered") : q.data.discovery.reporting_hosts === 0 ? t("machines.emptyNobodyLooks") : t("machines.empty")}</EmptyState>
          ) : (
            <>
              <Table mobile="stack" data-testid="machines">
                <TableHeader>
                  <TableRow>
                    {choosing && (
                      <TableHead className="w-8">
                        <input type="checkbox" aria-label={t("machines.selectAll")} checked={selected.length === machines.length} onChange={(e) => pick(machines.map((m) => m.id), e.target.checked)} />
                      </TableHead>
                    )}
                    <SortableHead column="address" defaultDir="asc" {...list.head}>{t("machines.columns.address")}</SortableHead>
                    <TableHead>{t("machines.columns.guess")}</TableHead>
                    <TableHead>{t("machines.columns.ports")}</TableHead>
                    <TableHead>{t("machines.columns.seenBy")}</TableHead>
                    <SortableHead column="first_seen" {...list.head}>{t("machines.columns.firstSeen")}</SortableHead>
                    <SortableHead column="last_seen" {...list.head}>{t("machines.columns.lastSeen")}</SortableHead>
                    <TableHead>{t("machines.columns.state")}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {machines.map((m) => (
                    <MachineRow key={m.id} machine={m} choosing={choosing} picked={picked.has(m.id)} onPick={(on) => pick([m.id], on)} />
                  ))}
                </TableBody>
              </Table>
              <ListPager list={list} count={machines.length} hasMore={q.data.has_more} sizes={MACHINE_PAGE_SIZES} />
            </>
          )}
        </div>
      )}
    </div>
  );
}

function MachineRow({ machine: m, choosing, picked, onPick }: { machine: Machine; choosing: boolean; picked: boolean; onPick: (on: boolean) => void }) {
  const { t } = useTranslation();
  const target = installTarget(m);
  const facts = [
    m.addresses.length > 1 ? t("machines.alsoAt", { addresses: m.addresses.filter((a) => a !== m.address).join(", ") }) : "",
    m.mac,
    m.vendor === "random" ? t("machines.randomMac") : m.vendor,
  ].filter(Boolean);
  return (
    <TableRow data-testid="machine-row" className="align-top">
      {choosing && (
        <TableCell className="max-md:w-auto">
          <input type="checkbox" aria-label={t("machines.select", { address: m.address })} checked={picked} onChange={(e) => onPick(e.target.checked)} />
        </TableCell>
      )}
      <TableCell className="max-w-80 min-w-44 [overflow-wrap:anywhere] whitespace-normal">
        <p className="font-mono font-medium">{m.address}</p>
        {m.name && <p>{m.name}</p>}
        {facts.map((f) => (
          <p key={f} className="text-xs text-muted-foreground">{f}</p>
        ))}
      </TableCell>
      <TableCell label={t("machines.columns.guess")} className="max-w-72 [overflow-wrap:anywhere] whitespace-normal">
        {m.guess ? (
          <>
            <p>{t(`machines.guess.${m.guess.certainty}`, { system: t(`machines.systems.${m.guess.system}`) })}</p>
            <p className="text-xs text-muted-foreground">{t(`machines.reasons.${m.guess.reason}`, { detail: m.guess.detail })}</p>
          </>
        ) : (
          <span className="text-muted-foreground">{t("machines.guess.unknown")}</span>
        )}
        {m.evidence.http_title && m.guess?.reason !== "http_title" && <p className="text-xs text-muted-foreground">{t("machines.title", { title: m.evidence.http_title })}</p>}
        {(m.evidence.tls_names?.length ?? 0) > 0 && <p className="text-xs text-muted-foreground">{t("machines.certificate", { names: m.evidence.tls_names!.join(", ") })}</p>}
      </TableCell>
      <TableCell label={t("machines.columns.ports")} className="font-mono text-xs whitespace-normal">{m.ports.length > 0 ? m.ports.map((p) => p.port).join(", ") : "–"}</TableCell>
      <TableCell label={t("machines.columns.seenBy")} className="max-w-64 [overflow-wrap:anywhere] whitespace-normal">
        <ul className="flex flex-col gap-0.5 text-sm">
          {m.seen_by.slice(0, 3).map((o) => (
            <li key={o.host_id || o.network}>
              {o.host_id ? (
                <Link to="/hosts/$hostId" params={{ hostId: o.host_id }} search={{ tab: "overview" }} className="text-primary hover:underline">
                  {o.host_name || o.host_id}
                </Link>
              ) : (
                t("machines.scannerIn", { network: o.network })
              )}{" "}
              <span className="text-xs text-muted-foreground">{t(`machines.via.${o.via}`)}</span>
            </li>
          ))}
          {m.seen_by.length > 3 && <li className="text-xs text-muted-foreground">{t("machines.more", { count: m.seen_by.length - 3 })}</li>}
        </ul>
      </TableCell>
      <TableCell label={t("machines.columns.firstSeen")} className="whitespace-nowrap">
        <DateTimeText value={m.first_seen_at} relative />
      </TableCell>
      <TableCell label={t("machines.columns.lastSeen")} className="whitespace-nowrap">
        <DateTimeText value={m.last_seen_at} relative />
      </TableCell>
      <TableCell label={t("machines.columns.state")} className="max-w-72 min-w-40 [overflow-wrap:anywhere] whitespace-normal">
        {m.host_id ? (
          <Link to="/hosts/$hostId" params={{ hostId: m.host_id }} search={{ tab: "overview" }} className="text-primary hover:underline">
            {t("machines.hasAgent")}
          </Link>
        ) : (
          <>
            <Badge variant={m.state === "new" ? "warning" : "muted"}>{t(`machines.states.${m.state}`)}</Badge>
            {m.until && (
              <p className="text-xs text-muted-foreground">
                {t("machines.until")} <DateTimeText value={m.until} />
              </p>
            )}
            {m.reason && <p className="text-xs">{m.reason}</p>}
            {m.decided_by_email && <p className="text-xs text-muted-foreground">{m.decided_by_email}</p>}
            {(m.state === "new" || m.state === "install") &&
              (target ? (
                <Link to="/add-data/$" params={{ _splat: target }} search={installName(m) ? { hostName: installName(m) } : {}} className="mt-1 block text-sm text-primary hover:underline">
                  {t("machines.installCommand")}
                </Link>
              ) : (
                <p className="mt-1 text-xs text-muted-foreground">{t("machines.noAgentFor")}</p>
              ))}
          </>
        )}
      </TableCell>
    </TableRow>
  );
}

/** One decision for everything that is selected. */
function DecisionForm({ ids, onDone }: { ids: string[]; onDone: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [state, setState] = useState<MachineState>("install");
  const [reason, setReason] = useState("");
  const [date, setDate] = useState("");
  const until = ignoreUntil(date);
  const save = useMutation({
    mutationFn: (body: MachineDecision) => decideMachines(body),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: MACHINES_KEY });
      onDone();
    },
  });
  return (
    <form
      className="flex flex-wrap items-end gap-3 rounded-lg border p-3"
      data-testid="machine-decision"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ ids, state, ...(state === "new" ? {} : { reason: reason.trim() }), ...(state === "ignored" && until ? { until } : {}) });
      }}
    >
      <Field id={`${id}-state`} label={t("machines.decide", { count: ids.length })}>
        <NativeSelect id={`${id}-state`} value={state} onChange={(e) => setState(e.target.value as MachineState)}>
          {MACHINE_DECISIONS.map((s) => (
            <option key={s} value={s}>
              {t(`machines.decisions.${s}`)}
            </option>
          ))}
        </NativeSelect>
      </Field>
      {state === "ignored" && (
        <Field id={`${id}-until`} label={t("machines.ignoreUntil")}>
          <Input id={`${id}-until`} type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
        </Field>
      )}
      {state !== "new" && (
        <Field id={`${id}-reason`} label={state === "cannot_install" ? t("machines.reasonRequired") : t("machines.reason")}>
          <Input id={`${id}-reason`} required={state === "cannot_install"} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
      )}
      <WriteGuard>
        <Button type="submit" disabled={save.isPending || (state === "ignored" && !until) || (state === "cannot_install" && !reason.trim())}>
          {t("machines.apply")}
        </Button>
      </WriteGuard>
      <FormError error={save.error} />
    </form>
  );
}
