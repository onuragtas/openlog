// The findings of the organization, one page at a time: filters, counts and changing several at once (docs/contracts/security.md §3,
// D-161). Router-free: the page passes the filters of the address and the callbacks.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Search, Undo2 } from "lucide-react";
import { useEffect, useId, useMemo, useRef, useState, type FormEvent, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { SECURITY_LISTS_KEY, securityFindingsQuery, setSecurityFindingStatus, type SecurityFindingSort } from "@/api/security";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { SortableHead, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatNumber } from "@/lib/format";
import { openInApp } from "@/lib/links";
import { useListState } from "@/lib/list";
import { findingTitle } from "@/lib/rule-text";
import { FINDING_KINDS, findingsFilter, SECURITY_PAGE_SIZES, SECURITY_SEVERITIES, STATUS_FILTERS, subjectText, type FindingKind, type FindingsSearch, type StatusFilter } from "@/lib/security";
import { DeploymentLabel, DueText, FindingStatusBadge, SecuritySeverityBadge, SourceNotice, useRuleName } from "./parts";

export interface FindingsListProps {
  search: FindingsSearch;
  onSearch: (patch: Partial<FindingsSearch>) => void;
  onOpen: (id: string) => void;
  /** What a person has to know before they take the list, or its emptiness, for an answer. */
  notice?: (nothingFound: boolean) => ReactNode;
}

export function FindingsList({ search, onSearch, onOpen, notice }: FindingsListProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const queryClient = useQueryClient();
  const ruleName = useRuleName();
  const saved = useListState<SecurityFindingSort>("severity", "desc", 50, "SecurityFindings");
  // An address may ask for a longer page than the server sends; the next page would then skip what is between the two.
  const limit = Math.min(saved.state.limit, SECURITY_PAGE_SIZES.at(-1)!);
  const list = { ...saved, state: { ...saved.state, limit } };
  const { toFirstPage } = saved;
  const filter = findingsFilter(search);
  const q = useQuery(securityFindingsQuery(filter, list.state));

  // Other filters are another list, so page three of the old one means nothing. Not on the first render: the page may be a link's.
  const filterKey = JSON.stringify(filter);
  const lastFilter = useRef(filterKey);
  useEffect(() => {
    if (lastFilter.current === filterKey) return;
    lastFilter.current = filterKey;
    toFirstPage();
  }, [filterKey, toFirstPage]);

  const findings = useMemo(() => q.data?.findings ?? [], [q.data]);
  // Resolving everything on the last page must not leave an empty one.
  const emptyPage = q.isSuccess && !q.isPlaceholderData && findings.length === 0 && saved.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);

  const [draft, setDraft] = useState(search.q ?? "");
  const [shown, setShown] = useState(search.q);
  // The address changed elsewhere (navigation): show it in the search box.
  if (shown !== search.q) {
    setShown(search.q);
    setDraft(search.q ?? "");
  }
  const submitSearch = (e?: FormEvent) => {
    e?.preventDefault();
    const next = draft.trim() || undefined;
    if (next !== search.q) onSearch({ q: next });
  };

  const [picked, setPicked] = useState<ReadonlySet<string>>(() => new Set());
  // Only what is on the screen can be changed: a finding somebody scrolled or filtered away is not acted on unseen.
  const selected = findings.filter((f) => picked.has(f.id)).map((f) => f.id);
  const allPicked = findings.length > 0 && selected.length === findings.length;
  const change = useMutation({
    mutationFn: ({ ids, status }: { ids: string[]; status: "acknowledged" | "resolved"; acknowledged: string[] }) => setSecurityFindingStatus({ ids, status }),
    onSuccess: () => {
      setPicked(new Set());
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
  });
  const changed = change.data?.length ?? 0;
  const skipped = change.isSuccess ? change.variables.ids.length - changed : 0;
  const undo = useMutation({
    mutationFn: async (v: { ids: string[]; acknowledged: string[] }) => {
      await setSecurityFindingStatus({ ids: v.ids, status: "open" });
      // What somebody had taken is theirs again.
      if (v.acknowledged.length > 0) await setSecurityFindingStatus({ ids: v.acknowledged, status: "acknowledged" });
    },
    onSuccess: () => change.reset(),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }),
  });
  // Resolving takes findings off the list, so it asks first, as the phone does. Another selection is another question.
  const [asking, setAsking] = useState("");
  const selectedKey = selected.join();
  const confirming = asking !== "" && asking === selectedKey;
  const apply = (status: "acknowledged" | "resolved") => {
    undo.reset();
    change.mutate({ ids: selected, status, acknowledged: findings.filter((f) => selected.includes(f.id) && f.status === "acknowledged").map((f) => f.id) });
    setAsking("");
  };

  const summary = q.data?.summary;
  const active = summary ? SECURITY_SEVERITIES.reduce((n, s) => n + (summary.by_severity[s] ?? 0), 0) : 0;
  const filtered = !!(search.status || search.severity || search.source || search.kind || search.overdue || search.q || search.subject_id || search.rule_id);
  // The address holds the id; the findings know the name.
  const shownSubject = subjectText(findings.find((f) => f.subject.id === search.subject_id)?.subject ?? { type: search.subject_type ?? "host", id: search.subject_id ?? "", name: "" });
  // A source in the address that no finding has any more must still be shown as the filter that empties the list.
  const sources = [...new Set([...(summary?.sources ?? []), ...(search.source ? [search.source] : [])])].sort();

  return (
    <div className="flex flex-col gap-3">
      {q.isSuccess && notice?.(!filtered && q.data.total === 0)}
      {/* The counters double as filters: the number a person looks at is the thing they click. */}
      <div role="group" aria-label={t("security.findings.summary")} className="flex flex-wrap items-center gap-2" data-testid="security-summary">
        <Button type="button" size="sm" variant={search.severity ? "outline" : "default"} aria-pressed={!search.severity} onClick={() => onSearch({ severity: undefined })}>
          {t("security.findings.allSeverities")}
          <span className="font-mono tabular-nums">{summary ? formatNumber(active, locale) : "–"}</span>
        </Button>
        {SECURITY_SEVERITIES.map((s) => (
          <Button key={s} type="button" size="sm" variant={search.severity === s ? "default" : "outline"} aria-pressed={search.severity === s} onClick={() => onSearch({ severity: search.severity === s ? undefined : s })}>
            {t(`security.severity.${s}`)}
            <span className="font-mono tabular-nums">{summary ? formatNumber(summary.by_severity[s] ?? 0, locale) : "–"}</span>
          </Button>
        ))}
        <Button type="button" size="sm" variant={search.overdue ? "default" : "outline"} aria-pressed={!!search.overdue} onClick={() => onSearch({ overdue: search.overdue ? undefined : true })}>
          {t("security.overdue")}
          <span className="font-mono tabular-nums">{summary ? formatNumber(summary.overdue, locale) : "–"}</span>
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">{t("security.findings.summaryHint")}</p>

      <div className="flex flex-wrap items-end gap-3">
        <form role="search" onSubmit={submitSearch} className="relative w-full sm:w-72">
          <label htmlFor={`${id}-q`} className="sr-only">
            {t("security.findings.search")}
          </label>
          <Search className="pointer-events-none absolute top-2.5 left-2.5 size-4 text-muted-foreground" aria-hidden="true" />
          <Input id={`${id}-q`} type="search" className="pl-8" maxLength={200} placeholder={t("security.findings.searchPlaceholder")} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => submitSearch()} />
        </form>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-status`}>{t("security.columns.status")}</Label>
          <NativeSelect id={`${id}-status`} value={search.status ?? "active"} onChange={(e) => onSearch({ status: e.target.value === "active" ? undefined : (e.target.value as Exclude<StatusFilter, "active">) })}>
            {STATUS_FILTERS.map((s) => (
              <option key={s} value={s}>
                {t(`security.statusFilter.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-kind`}>{t("security.findings.kind")}</Label>
          <NativeSelect id={`${id}-kind`} value={search.kind ?? ""} onChange={(e) => onSearch({ kind: (e.target.value || undefined) as FindingKind | undefined })}>
            <option value="">{t("common.all")}</option>
            {FINDING_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`security.kind.${k}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <div className="flex min-w-0 flex-col gap-1.5">
          <Label htmlFor={`${id}-source`}>{t("security.findings.source")}</Label>
          <NativeSelect id={`${id}-source`} className="max-w-56" value={search.source ?? ""} onChange={(e) => onSearch({ source: e.target.value || undefined })}>
            <option value="">{t("common.all")}</option>
            {sources.map((s) => (
              <option key={s} value={s}>
                {s === "rules" ? t("security.findings.sourceRules") : s === "openlog-checks" ? t("security.tabs.checks") : s}
              </option>
            ))}
          </NativeSelect>
        </div>
      </div>

      {search.subject_id && (
        <p className="flex flex-wrap items-center gap-2 text-sm" data-testid="subject-filter">
          <span className="[overflow-wrap:anywhere]">{t("security.findings.onlySubject", { subject: shownSubject })}</span>
          <Button type="button" size="sm" variant="outline" onClick={() => onSearch({ subject_type: undefined, subject_id: undefined })}>
            {t("security.findings.allSubjects")}
          </Button>
        </p>
      )}

      {search.rule_id && (
        <p className="flex flex-wrap items-center gap-2 text-sm" data-testid="rule-filter">
          <span className="[overflow-wrap:anywhere]">{t("security.findings.onlyRule", { rule: ruleName(search.rule_id) })}</span>
          <Button type="button" size="sm" variant="outline" onClick={() => onSearch({ rule_id: undefined })}>
            {t("security.findings.allRules")}
          </Button>
        </p>
      )}

      {selected.length > 0 && (
        <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/50 px-3 py-2" data-testid="bulk-actions">
          {confirming ? (
            <div role="group" aria-label={t("security.bulk.confirmTitle", { count: selected.length })} className="flex flex-wrap items-center gap-2" data-testid="bulk-confirm">
              <p className="text-sm">
                <strong>{t("security.bulk.confirmTitle", { count: selected.length })}</strong> {t("security.bulk.confirmBody")}
              </p>
              <Button type="button" size="sm" variant="destructive" autoFocus disabled={change.isPending} onClick={() => apply("resolved")}>
                {t("security.bulk.confirm")}
              </Button>
              <Button type="button" size="sm" variant="ghost" onClick={() => setAsking("")}>
                {t("security.bulk.cancel")}
              </Button>
            </div>
          ) : (
            <>
              <span className="text-sm">{t("security.bulk.selected", { count: selected.length })}</span>
              <WriteGuard>
                <Button type="button" size="sm" disabled={change.isPending} onClick={() => apply("acknowledged")}>
                  {t("security.actions.acknowledge")}
                </Button>
              </WriteGuard>
              <WriteGuard>
                <Button type="button" size="sm" variant="outline" disabled={change.isPending} onClick={() => setAsking(selectedKey)}>
                  {t("security.actions.resolve")}
                </Button>
              </WriteGuard>
              <Button type="button" size="sm" variant="ghost" onClick={() => setPicked(new Set())}>
                {t("security.bulk.clear")}
              </Button>
            </>
          )}
        </div>
      )}
      <FormError error={change.error ?? undo.error} />
      {change.isSuccess && (
        <div className="flex flex-wrap items-center gap-2">
          <p role="status" className="text-sm" data-testid="bulk-result">
            {t(change.variables.status === "acknowledged" ? "security.bulk.acknowledged" : "security.bulk.resolved", { count: changed })}
            {skipped > 0 && ` ${t("security.bulk.skipped", { count: skipped })}`}
          </p>
          {changed > 0 && (
            <Button type="button" size="sm" variant="outline" disabled={undo.isPending} onClick={() => undo.mutate({ ids: change.data, acknowledged: change.variables.acknowledged.filter((x) => change.data.includes(x)) })}>
              <Undo2 aria-hidden="true" />
              {t("security.bulk.undo")}
            </Button>
          )}
        </div>
      )}
      {undo.isSuccess && (
        <p role="status" className="text-sm" data-testid="bulk-undone">
          {t("security.bulk.undone", { count: undo.variables.ids.length })}
        </p>
      )}

      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {findings.length === 0 ? (
            <EmptyState>
              <p>{filtered ? t("security.findings.emptyFiltered") : t("security.findings.empty")}</p>
              {!filtered && <p className="mt-1 text-xs">{t("security.findings.emptyHint")}</p>}
            </EmptyState>
          ) : (
            <>
              <p className="border-b px-3 py-2 text-xs text-muted-foreground">{t("security.findings.total", { count: q.data.total })}</p>
              <Table mobile="stack" data-testid="security-findings">
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-8">
                      <input type="checkbox" aria-label={t("security.bulk.selectAll")} checked={allPicked} onChange={(e) => setPicked(new Set(e.target.checked ? findings.map((f) => f.id) : []))} />
                    </TableHead>
                    <SortableHead column="title" defaultDir="asc" {...list.head}>{t("security.columns.finding")}</SortableHead>
                    <SortableHead column="severity" {...list.head}>{t("security.columns.severity")}</SortableHead>
                    <TableHead>{t("security.columns.status")}</TableHead>
                    <SortableHead column="subject" defaultDir="asc" {...list.head}>{t("security.columns.subject")}</SortableHead>
                    <SortableHead column="due" defaultDir="asc" {...list.head}>{t("security.columns.due")}</SortableHead>
                    <TableHead>{t("security.columns.assignee")}</TableHead>
                    <SortableHead column="first_seen" {...list.head}>{t("security.columns.firstSeen")}</SortableHead>
                    <SortableHead column="last_seen" {...list.head}>{t("security.columns.lastSeen")}</SortableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {findings.map((f) => (
                    <TableRow key={f.id} className="cursor-pointer" onClick={(e) => openInApp(e, () => onOpen(f.id))} data-testid="finding-row" data-state={picked.has(f.id) ? "selected" : undefined}>
                      {/* Picking a row is not opening it. */}
                      <TableCell className="max-md:w-auto" onClick={(e) => e.stopPropagation()}>
                        <input
                          type="checkbox"
                          aria-label={t("security.bulk.select", { title: findingTitle(f, locale) })}
                          checked={picked.has(f.id)}
                          onChange={(e) => {
                            const next = new Set(picked);
                            if (e.target.checked) next.add(f.id);
                            else next.delete(f.id);
                            setPicked(next);
                          }}
                        />
                      </TableCell>
                      <TableCell className="max-w-96 min-w-48 max-md:min-w-0 max-md:flex-1">
                        {/* A real address, so it opens in a new tab and can be copied. */}
                        <a href={`/security/findings/${encodeURIComponent(f.id)}`} className="line-clamp-2 font-medium [overflow-wrap:anywhere] hover:underline" onClick={(e) => openInApp(e, () => onOpen(f.id))}>
                          {findingTitle(f, locale)}
                        </a>
                        {f.item && <p className="truncate text-xs text-muted-foreground">{f.item}</p>}
                      </TableCell>
                      <TableCell className="max-md:w-auto">
                        <div className="flex flex-wrap gap-1">
                          <SecuritySeverityBadge severity={f.severity} />
                          <DeploymentLabel deployments={f.deployments} />
                          {f.attack_id && <Badge variant="outline">{t("security.attacks.badge")}</Badge>}
                        </div>
                      </TableCell>
                      <TableCell className="max-md:w-auto">
                        <FindingStatusBadge status={f.status} />
                      </TableCell>
                      <TableCell label={t("security.columns.subject")} className="max-w-56 truncate">
                        {subjectText(f.subject)}
                      </TableCell>
                      <TableCell label={t("security.columns.due")}>
                        <DueText dueAt={f.due_at} overdue={f.overdue} />
                      </TableCell>
                      <TableCell label={t("security.columns.assignee")} className="max-w-48 truncate">
                        {f.assignee_email || "–"}
                      </TableCell>
                      <TableCell label={t("security.columns.firstSeen")} className="whitespace-nowrap">
                        <DateTimeText value={f.first_seen_at} relative />
                      </TableCell>
                      <TableCell label={t("security.columns.lastSeen")} className="whitespace-nowrap">
                        <DateTimeText value={f.last_seen_at} relative />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
              <div className="px-3 py-2 empty:hidden">
                <SourceNotice notice={findings.find((f) => f.notice)?.notice} />
              </div>
              <ListPager list={list} count={findings.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
            </>
          )}
        </div>
      )}
    </div>
  );
}
