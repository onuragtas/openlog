// Where the hosts' programs may connect to: what was seen while the hosts were learning, for a person to decide, and what was decided
// (docs/contracts/security-sensor.md §6, D-163). Programs and addresses come from the hosts and are only ever rendered as text.
import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import {
  decideSecurityOutbound,
  deleteSecurityOutboundRule,
  SECURITY_LISTS_KEY,
  securityOutboundQuery,
  securitySensorsQuery,
  setSecurityOutboundAlerts,
  type SecurityOutbound,
  type SecurityOutboundProposal,
  type SecurityOutboundRule,
  type SecurityOutboundRuleInput,
} from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { ListPager } from "@/components/ListPager";
import { DateTimeText, FormError } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { useListState } from "@/lib/list";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { decisionOn, hostByText, proposalKey, splitProposals, withProtocol } from "@/lib/security-sensor";
import { OutsideText, SecurityLoadError, SecurityWrite } from "./parts";

type Decision = SecurityOutboundRuleInput["decision"];

/** The allowlist comes whole, so its pages are cut here, in the server's order. */
function usePages<T>(rows: readonly T[], urlKey: string) {
  const saved = useListState<"server">("server", "asc", 50, urlKey);
  const limit = Math.min(saved.state.limit, SECURITY_PAGE_SIZES.at(-1)!);
  // Deciding about the last rows of the last page must not leave an empty one.
  const offset = Math.min(saved.state.offset, Math.max(0, Math.floor((rows.length - 1) / limit) * limit));
  return { ...saved, state: { ...saved.state, limit, offset }, visible: rows.slice(offset, offset + limit), hasMore: offset + limit < rows.length };
}

/** Names of the hosts, as far as the first page of sensors has them: proposals and rules only carry the host.id. */
function useHostNames(): ReadonlyMap<string, string> {
  const q = useQuery(securitySensorsQuery("", { limit: 200, offset: 0 }));
  return new Map((q.data?.sensors ?? []).map((s) => [s.host_id, s.host_name]));
}

function useDecide(onDone?: () => void) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (rules: SecurityOutboundRuleInput[]) => decideSecurityOutbound(rules),
    onSuccess: (latest) => {
      if (latest) queryClient.setQueryData(securityOutboundQuery().queryKey, latest);
      onDone?.();
    },
    // A long selection goes in parts, and the parts before the one that failed are stored.
    onError: () => refresh(queryClient),
  });
}

const refresh = (queryClient: QueryClient) => void queryClient.invalidateQueries({ queryKey: securityOutboundQuery().queryKey });

function HostCell({ hostId, hosts, names }: { hostId: string; hosts?: number; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  if (hostId === "") {
    return (
      <>
        {t("security.outbound.allHosts")}
        {hosts !== undefined && <span className="text-muted-foreground"> · {t("security.outbound.seenOn", { count: hosts })}</span>}
      </>
    );
  }
  return (
    <Link to="/hosts/$hostId" params={{ hostId }} className="hover:underline">
      {names.get(hostId) || hostId}
    </Link>
  );
}

function usePortLabel() {
  const { t } = useTranslation();
  return (r: { port: number; protocol?: string }) => withProtocol(r.port === 0 ? t("security.outbound.anyPort") : r.port, r.protocol);
}
const destinationLabel = (d: string) => translateOptional(`security.outbound.destinations.${d}`, d);

function ProposalCells({ p, names }: { p: SecurityOutboundProposal; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  const port = usePortLabel();
  return (
    <>
      <TableCell label={t("security.outbound.columns.destination")} className="[overflow-wrap:anywhere]">
        {destinationLabel(p.destination)}
      </TableCell>
      <TableCell label={t("security.outbound.columns.port")}>{port(p)}</TableCell>
      <TableCell label={t("security.outbound.columns.host")} className="max-w-72 [overflow-wrap:anywhere] whitespace-normal">
        <HostCell hostId={p.host_id} hosts={p.hosts} names={names} />
      </TableCell>
      <TableCell label={t("security.columns.lastSeen")} className="whitespace-nowrap">
        <DateTimeText value={p.last_seen_at} relative />
      </TableCell>
    </>
  );
}

function ProposalHeads() {
  const { t } = useTranslation();
  return (
    <>
      <TableHead>{t("security.outbound.columns.program")}</TableHead>
      <TableHead>{t("security.outbound.columns.destination")}</TableHead>
      <TableHead>{t("security.outbound.columns.port")}</TableHead>
      <TableHead>{t("security.outbound.columns.host")}</TableHead>
      <TableHead>{t("security.columns.lastSeen")}</TableHead>
    </>
  );
}

function Proposed({ proposals, names }: { proposals: SecurityOutboundProposal[]; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  const pages = usePages(proposals, "SecurityOutboundProposed");
  const [picked, setPicked] = useState<ReadonlySet<string>>(() => new Set());
  // A refresh may have taken a picked one away.
  const selected = proposals.filter((p) => picked.has(proposalKey(p)));
  const decide = useDecide(() => setPicked(new Set()));
  const send = (decision: Decision) => decide.mutate(selected.map((p) => decisionOn(p, decision)));

  return (
    <Section title={t("security.outbound.proposed")} description={t("security.outbound.proposedHint")}>
      {proposals.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.outbound.noProposals")}</p>
      ) : (
        <>
          <SecurityWrite>
            <div className="flex flex-wrap items-center gap-2" data-testid="outbound-bulk">
              <label className="mr-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={selected.length === proposals.length} onChange={(e) => setPicked(new Set(e.target.checked ? proposals.map(proposalKey) : []))} />
                {t("security.outbound.selectAll", { count: proposals.length })}
              </label>
              <Button type="button" size="sm" disabled={selected.length === 0 || decide.isPending} onClick={() => send("allow")}>
                {t("security.outbound.allowSelected")}
              </Button>
              <Button type="button" size="sm" variant="outline" disabled={selected.length === 0 || decide.isPending} onClick={() => send("reject")}>
                {t("security.outbound.rejectSelected")}
              </Button>
              <span className="text-sm text-muted-foreground">{t("security.bulk.selected", { count: selected.length })}</span>
            </div>
          </SecurityWrite>
          <FormError error={decide.error} />
          <div>
            <Table mobile="stack" data-testid="outbound-proposed">
              <TableHeader>
                <TableRow>
                  <TableHead className="w-8">
                    <span className="sr-only">{t("security.outbound.selectColumn")}</span>
                  </TableHead>
                  <ProposalHeads />
                </TableRow>
              </TableHeader>
              <TableBody>
                {pages.visible.map((p) => {
                  const key = proposalKey(p);
                  return (
                    <TableRow key={key} data-testid="proposal-row" data-state={picked.has(key) ? "selected" : undefined}>
                      <TableCell className="max-md:w-auto">
                        <input
                          type="checkbox"
                          aria-label={t("security.bulk.select", { title: p.program })}
                          checked={picked.has(key)}
                          onChange={(e) => {
                            const next = new Set(picked);
                            if (e.target.checked) next.add(key);
                            else next.delete(key);
                            setPicked(next);
                          }}
                        />
                      </TableCell>
                      <TableCell className="max-w-96 font-mono text-xs [overflow-wrap:anywhere] whitespace-normal max-md:flex-1">{p.program}</TableCell>
                      <ProposalCells p={p} names={names} />
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
            <ListPager list={pages} count={pages.visible.length} hasMore={pages.hasMore} sizes={SECURITY_PAGE_SIZES} />
          </div>
        </>
      )}
    </Section>
  );
}

function OneByOne({ proposals, names }: { proposals: SecurityOutboundProposal[]; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  const pages = usePages(proposals, "SecurityOutboundSingle");
  const decide = useDecide();
  return (
    <Section title={t("security.outbound.single")} description={t("security.outbound.singleHint")}>
      <FormError error={decide.error} />
      <div>
        <Table mobile="stack" data-testid="outbound-single">
          <TableHeader>
            <TableRow>
              <ProposalHeads />
              <TableHead>
                <span className="sr-only">{t("security.actions.label")}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {pages.visible.map((p) => (
              <TableRow key={proposalKey(p)} data-testid="single-row" className="align-top">
                <TableCell className="max-w-96 whitespace-normal">
                  <p className="font-mono text-xs [overflow-wrap:anywhere]">{p.program}</p>
                  <p className="text-xs text-muted-foreground">
                    {translateOptional(`security.outbound.tools.${p.tool}`, p.tool)}: {t("security.outbound.toolReason")}
                  </p>
                </TableCell>
                <ProposalCells p={p} names={names} />
                <TableCell>
                  <SecurityWrite>
                    <span className="flex gap-2">
                      <Button type="button" size="sm" variant="outline" disabled={decide.isPending} onClick={() => decide.mutate([decisionOn(p, "allow")])}>
                        {t("security.outbound.allow")}
                      </Button>
                      <Button type="button" size="sm" variant="outline" disabled={decide.isPending} onClick={() => decide.mutate([decisionOn(p, "reject")])}>
                        {t("security.outbound.reject")}
                      </Button>
                    </span>
                  </SecurityWrite>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <ListPager list={pages} count={pages.visible.length} hasMore={pages.hasMore} sizes={SECURITY_PAGE_SIZES} />
      </div>
    </Section>
  );
}

function Rules({ rules, names }: { rules: SecurityOutboundRule[]; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  const port = usePortLabel();
  const queryClient = useQueryClient();
  const pages = usePages(rules, "SecurityOutboundRules");
  const remove = useMutation({ mutationFn: (id: string) => deleteSecurityOutboundRule(id), onSettled: () => refresh(queryClient) });
  return (
    <Section title={t("security.outbound.rules")} description={t("security.outbound.rulesHint")}>
      <FormError error={remove.error} />
      {rules.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.outbound.noRules")}</p>
      ) : (
        <div>
          <Table mobile="stack" data-testid="outbound-rules">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.outbound.columns.decision")}</TableHead>
                <TableHead>{t("security.outbound.columns.program")}</TableHead>
                <TableHead>{t("security.outbound.columns.destination")}</TableHead>
                <TableHead>{t("security.outbound.columns.port")}</TableHead>
                <TableHead>{t("security.outbound.columns.host")}</TableHead>
                <TableHead>{t("security.outbound.columns.note")}</TableHead>
                <TableHead>{t("security.outbound.columns.decidedBy")}</TableHead>
                <TableHead>
                  <span className="sr-only">{t("security.actions.label")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {pages.visible.map((r) => (
                <TableRow key={r.id} data-testid="outbound-rule-row">
                  <TableCell className="max-md:w-auto">
                    <Badge variant={r.decision === "allow" ? "success" : "destructive"}>{t(`security.outbound.decisions.${r.decision}`)}</Badge>
                  </TableCell>
                  <TableCell className="max-w-96 font-mono text-xs [overflow-wrap:anywhere] whitespace-normal max-md:flex-1">{r.program}</TableCell>
                  <TableCell label={t("security.outbound.columns.destination")} className="[overflow-wrap:anywhere]">
                    {destinationLabel(r.destination)}
                  </TableCell>
                  <TableCell label={t("security.outbound.columns.port")}>{port(r)}</TableCell>
                  <TableCell label={t("security.outbound.columns.host")} className="max-w-72 [overflow-wrap:anywhere] whitespace-normal">
                    <HostCell hostId={r.host_id} names={names} />
                  </TableCell>
                  <TableCell label={r.note ? t("security.outbound.columns.note") : undefined} className="max-w-72 whitespace-normal">
                    {r.note && <OutsideText className="max-md:inline">{r.note}</OutsideText>}
                  </TableCell>
                  <TableCell label={t("security.outbound.columns.decidedBy")} className="[overflow-wrap:anywhere]">
                    {r.created_by_email || t("security.exceptions.deletedOwner")} · <DateTimeText value={r.created_at} relative />
                  </TableCell>
                  <TableCell>
                    <SecurityWrite>
                      <ConfirmAction label={t("security.outbound.delete")} confirmLabel={t("security.outbound.confirmDelete")} destructive pending={remove.isPending && remove.variables === r.id} onConfirm={() => remove.mutate(r.id)} />
                    </SecurityWrite>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPager list={pages} count={pages.visible.length} hasMore={pages.hasMore} sizes={SECURITY_PAGE_SIZES} />
        </div>
      )}
    </Section>
  );
}

const EMPTY_RULE = { host: "", program: "", destination: "", port: "", protocol: "", decision: "allow" as Decision, note: "" };

function AddRule() {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [form, setForm] = useState(EMPTY_RULE);
  const set = (patch: Partial<typeof EMPTY_RULE>) => setForm((f) => ({ ...f, ...patch }));
  const save = useMutation({
    mutationFn: async (f: typeof EMPTY_RULE) => {
      let hostId = "";
      if (f.host.trim()) {
        const found = await queryClient.fetchQuery(securitySensorsQuery(f.host.trim(), { limit: 200, offset: 0 }));
        const match = hostByText(f.host, found.sensors);
        if (match === null) throw new Error(t("security.outbound.form.unknownHost"));
        hostId = match;
      }
      return decideSecurityOutbound([{ host_id: hostId, program: f.program.trim(), destination: f.destination.trim(), port: Number(f.port), ...(f.protocol ? { protocol: f.protocol } : {}), decision: f.decision, note: f.note.trim() }]);
    },
    onSuccess: (latest: SecurityOutbound | undefined) => {
      if (latest) queryClient.setQueryData(securityOutboundQuery().queryKey, latest);
      setForm(EMPTY_RULE);
    },
  });
  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate(form);
  };
  return (
    <SecurityWrite block>
      <Section title={t("security.outbound.form.title")}>
        <form className="flex flex-col gap-4" data-testid="outbound-form" onSubmit={submit}>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Field id={`${id}-program`} label={t("security.outbound.columns.program")} hint={t("security.outbound.form.programHint")}>
              <Input id={`${id}-program`} required maxLength={512} className="font-mono" autoCapitalize="off" spellCheck={false} placeholder="/usr/bin/example" value={form.program} onChange={(e) => set({ program: e.target.value })} />
            </Field>
            <Field id={`${id}-destination`} label={t("security.outbound.columns.destination")} hint={t("security.outbound.form.destinationHint")}>
              <Input id={`${id}-destination`} required className="font-mono" autoCapitalize="off" spellCheck={false} placeholder="203.0.113.0/24" value={form.destination} onChange={(e) => set({ destination: e.target.value })} />
            </Field>
            <Field id={`${id}-port`} label={t("security.outbound.columns.port")} hint={t("security.outbound.form.portHint")}>
              <Input id={`${id}-port`} type="number" inputMode="numeric" required min={0} max={65535} step={1} placeholder="443" value={form.port} onChange={(e) => set({ port: e.target.value })} />
            </Field>
            <Field id={`${id}-protocol`} label={t("security.outbound.columns.protocol")}>
              <NativeSelect id={`${id}-protocol`} value={form.protocol} onChange={(e) => set({ protocol: e.target.value })}>
                <option value="">{t("security.outbound.form.bothProtocols")}</option>
                <option value="udp">{t("security.outbound.form.onlyUDP")}</option>
              </NativeSelect>
            </Field>
            <Field id={`${id}-host`} label={t("security.outbound.columns.host")} hint={t("security.outbound.form.hostHint")}>
              <Input id={`${id}-host`} autoCapitalize="off" spellCheck={false} value={form.host} onChange={(e) => set({ host: e.target.value })} />
            </Field>
            <Field id={`${id}-decision`} label={t("security.outbound.columns.decision")}>
              <NativeSelect id={`${id}-decision`} value={form.decision} onChange={(e) => set({ decision: e.target.value as Decision })}>
                <option value="allow">{t("security.outbound.allow")}</option>
                <option value="reject">{t("security.outbound.reject")}</option>
              </NativeSelect>
            </Field>
            <Field id={`${id}-note`} label={t("security.outbound.columns.note")}>
              <Input id={`${id}-note`} maxLength={1000} value={form.note} onChange={(e) => set({ note: e.target.value })} />
            </Field>
          </div>
          <FormError error={save.error} />
          <Button type="submit" className="w-fit" disabled={save.isPending}>
            {t("security.outbound.form.add")}
          </Button>
        </form>
      </Section>
    </SecurityWrite>
  );
}

function Alerts({ outbound }: { outbound: SecurityOutbound }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const save = useMutation({
    mutationFn: setSecurityOutboundAlerts,
    onSuccess: (_, set) => queryClient.setQueryData(securityOutboundQuery().queryKey, (o) => o && { ...o, alerts_enabled: set.enabled, ...(o.learned_counts === undefined ? {} : { learned_counts: set.learned_counts }) }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }),
  });
  const counts = outbound.learned_counts; // missing from older servers, where nothing that was learned counts
  const toggle = (
    <label className="flex w-fit items-center gap-2 text-sm font-medium">
      <input type="checkbox" role="switch" checked={outbound.alerts_enabled} disabled={save.isPending} onChange={(e) => save.mutate({ enabled: e.target.checked, ...(counts === undefined ? {} : { learned_counts: counts }) })} />
      {t("security.outbound.alerts")}
    </label>
  );
  return (
    <div className="flex flex-col gap-2 rounded-xl border bg-card p-4">
      <SecurityWrite>{toggle}</SecurityWrite>
      <p className="text-sm text-muted-foreground">{t("security.outbound.alertsHint")}</p>
      {counts !== undefined && (
        <SecurityWrite>
          <div className="flex flex-col gap-1">
            <label className="flex w-fit items-center gap-2 text-sm font-medium">
              <input type="checkbox" role="switch" checked={counts} disabled={save.isPending || !outbound.alerts_enabled} onChange={(e) => save.mutate({ enabled: outbound.alerts_enabled, learned_counts: e.target.checked })} />
              {t("security.outbound.learnedCounts")}
            </label>
            <p className="text-sm text-muted-foreground">{t("security.outbound.learnedCountsHint")}</p>
          </div>
        </SecurityWrite>
      )}
      <FormError error={save.error} />
      <dl className="flex flex-wrap gap-x-6 gap-y-1 text-sm" data-testid="outbound-hosts">
        {(["learning", "learned"] as const).map((k) => (
          <div key={k} className="flex gap-1.5">
            <dt className="text-muted-foreground">{t(`security.outbound.${k}`)}</dt>
            <dd className="font-mono tabular-nums">{formatNumber(k === "learning" ? outbound.hosts_learning : outbound.hosts_learned, locale)}</dd>
          </div>
        ))}
        {(outbound.hosts_learning_udp ?? 0) > 0 && (
          <div className="flex gap-1.5">
            <dt className="text-muted-foreground">{t("security.outbound.learningUDP")}</dt>
            <dd className="font-mono tabular-nums">{formatNumber(outbound.hosts_learning_udp ?? 0, locale)}</dd>
          </div>
        )}
      </dl>
    </div>
  );
}

export function OutboundAllowlist() {
  const { t } = useTranslation();
  const q = useQuery(securityOutboundQuery());
  const names = useHostNames();
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  const { proposed, single } = splitProposals(q.data.proposals);
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.outbound.intro")}</p>
      <Alerts outbound={q.data} />
      <Proposed proposals={proposed} names={names} />
      {single.length > 0 && <OneByOne proposals={single} names={names} />}
      <Rules rules={q.data.rules} names={names} />
      <AddRule />
    </div>
  );
}
