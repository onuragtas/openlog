// Listening ports that raise nothing: learned in the first days, or expected by a person, on one host or all (docs/contracts/security-operations.md §7,
// D-185). Programs come from the hosts and are only ever rendered as text.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { expectSecurityPort, removeSecurityPort, SECURITY_LISTS_KEY, securityPortsQuery, type SecurityPort, type SecurityPortInput } from "@/api/security";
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
import { useListState } from "@/lib/list";
import { SECURITY_PAGE_SIZES } from "@/lib/security";
import { portProgram, portText } from "@/lib/security-operations";
import { useLearningHosts } from "./ExpectedForm";
import { SecurityLoadError, SecurityWrite } from "./parts";

const STATES = ["expected", "learned", "reported"] as const;
const VARIANTS = { expected: "success", learned: "outline", reported: "warning" } as const;

export function KnownPorts({ hostId }: { hostId: string }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const list = useListState<"server">("server", "desc", 50, "SecurityPorts");
  const [state, setState] = useState<SecurityPort["state"] | "">("");
  const [draft, setDraft] = useState("");
  const [text, setText] = useState("");
  const [adding, setAdding] = useState<Partial<SecurityPortInput> | null>(null);
  const { toFirstPage } = list;
  const q = useQuery({
    ...securityPortsQuery({ state: state || undefined, host_id: hostId || undefined, q: text || undefined }, { limit: Math.min(list.state.limit, SECURITY_PAGE_SIZES.at(-1)!), offset: list.state.offset }),
    retry: false,
  });
  const refresh = () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  const remove = useMutation({ mutationFn: removeSecurityPort, onSettled: refresh });
  const emptyPage = q.isSuccess && !q.isPlaceholderData && q.data.ports.length === 0 && list.state.offset > 0;
  useEffect(() => {
    if (emptyPage) toFirstPage();
  }, [emptyPage, toFirstPage]);
  const search = () => {
    if (draft.trim() === text) return;
    setText(draft.trim());
    toFirstPage();
  };
  return (
    <Section title={t("security.ports.title")} description={t("security.ports.hint")}>
      <div className="flex flex-wrap items-end gap-3">
        <Field id={`${id}-state`} label={t("security.ports.state")}>
          <NativeSelect
            id={`${id}-state`}
            value={state}
            onChange={(e) => {
              setState(e.target.value as typeof state);
              toFirstPage();
            }}
          >
            <option value="">{t("security.ports.all")}</option>
            {STATES.map((s) => (
              <option key={s} value={s}>
                {t(`security.ports.states.${s}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <form
          role="search"
          className="w-full sm:w-64"
          onSubmit={(e) => {
            e.preventDefault();
            search();
          }}
        >
          <Field id={`${id}-q`} label={t("security.ports.search")}>
            <Input id={`${id}-q`} type="search" maxLength={200} placeholder="5432, nginx" value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={search} />
          </Field>
        </form>
        {!adding && !q.isError && (
          <SecurityWrite>
            <Button type="button" size="sm" onClick={() => setAdding({ host_id: hostId })}>
              {t("security.ports.add")}
            </Button>
          </SecurityWrite>
        )}
      </div>
      {adding && (
        <SecurityWrite block>
          <PortForm
            key={`${adding.port}/${adding.program}`}
            start={adding}
            onClose={(saved) => {
              setAdding(null);
              if (saved) refresh();
            }}
          />
        </SecurityWrite>
      )}
      <FormError error={remove.error} />
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.ports.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.ports.empty")}</p>
      ) : (
        <>
          <Table mobile="stack" data-testid="known-ports">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.ports.port")}</TableHead>
                <TableHead>{t("security.ports.program")}</TableHead>
                <TableHead>{t("security.learning.columns.host")}</TableHead>
                <TableHead>{t("security.ports.state")}</TableHead>
                <TableHead>{t("security.learning.columns.lastUsed")}</TableHead>
                <TableHead>
                  <span className="sr-only">{t("security.actions.label")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {q.data.ports.map((p) => (
                <TableRow key={p.id} data-testid="known-port">
                  <TableCell className="font-mono whitespace-nowrap">{portText(p)}</TableCell>
                  <TableCell label={t("security.ports.program")} className="max-w-96 [overflow-wrap:anywhere]">
                    <span className="font-mono">{portProgram(p.program) || t("security.ports.unknownProgram")}</span>
                    {p.note && <span className="block text-xs text-muted-foreground">{p.note}</span>}
                  </TableCell>
                  <TableCell label={t("security.learning.columns.host")} className="[overflow-wrap:anywhere]">
                    {p.host_id ? p.host_name || p.host_id : t("security.learning.allHosts")}
                  </TableCell>
                  <TableCell label={t("security.ports.state")}>
                    <Badge variant={VARIANTS[p.state]}>{t(`security.ports.states.${p.state}`)}</Badge>
                    {p.decided_by_email && <span className="ml-1.5 text-xs text-muted-foreground">{p.decided_by_email}</span>}
                  </TableCell>
                  <TableCell label={t("security.learning.columns.lastUsed")}>
                    <DateTimeText value={p.last_seen_at} relative />
                  </TableCell>
                  <TableCell>
                    <SecurityWrite>
                      <div className="flex justify-end gap-2 max-md:flex-wrap max-md:justify-start">
                        {p.state !== "expected" && p.program && (
                          <Button type="button" size="sm" variant="outline" onClick={() => setAdding({ host_id: p.host_id, protocol: p.protocol, port: p.port, program: p.program })}>
                            {t("security.learning.markExpected")}
                          </Button>
                        )}
                        <ConfirmAction
                          label={t("security.ports.remove")}
                          confirmLabel={p.host_id ? t("security.ports.confirmRemove") : t("security.ports.confirmRemoveAll")}
                          destructive
                          pending={remove.isPending && remove.variables === p.id}
                          onConfirm={() => remove.mutate(p.id)}
                        />
                      </div>
                    </SecurityWrite>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPager list={list} count={q.data.ports.length} hasMore={q.data.has_more} sizes={SECURITY_PAGE_SIZES} />
        </>
      )}
    </Section>
  );
}

function PortForm({ start, onClose }: { start: Partial<SecurityPortInput>; onClose: (saved: boolean) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const hosts = useLearningHosts(start.host_id ? { host_id: start.host_id } : undefined);
  const [form, setForm] = useState({ host: start.host_id ?? "", protocol: start.protocol ?? "tcp", port: start.port === undefined ? "" : String(start.port), program: start.program ?? "", note: "" });
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));
  const save = useMutation({
    mutationFn: () => expectSecurityPort({ host_id: form.host, protocol: form.protocol, port: Number(form.port), program: form.program.trim(), note: form.note.trim() }),
    onSuccess: () => onClose(true),
  });
  return (
    <form
      aria-label={t("security.ports.add")}
      className="flex flex-col gap-4 rounded-xl border bg-card p-4"
      data-testid="port-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate();
      }}
    >
      <p className="text-sm text-muted-foreground">{t("security.allow.port")}</p>
      <div className="grid gap-4 sm:grid-cols-3">
        <Field id={`${id}-port`} label={t("security.ports.port")} hint={t("security.ports.portHint")}>
          <Input id={`${id}-port`} type="number" inputMode="numeric" required min={0} max={65535} value={form.port} onChange={(e) => set({ port: e.target.value })} aria-describedby={`${id}-port-hint`} />
        </Field>
        <Field id={`${id}-protocol`} label={t("security.ports.protocol")}>
          <NativeSelect id={`${id}-protocol`} className="w-full" value={form.protocol} onChange={(e) => set({ protocol: e.target.value as "tcp" | "udp" })}>
            <option value="tcp">TCP</option>
            <option value="udp">UDP</option>
          </NativeSelect>
        </Field>
        <Field id={`${id}-host`} label={t("security.learning.columns.host")}>
          <NativeSelect id={`${id}-host`} className="w-full" value={form.host} onChange={(e) => set({ host: e.target.value })}>
            <option value="">{t("security.learning.allHosts")}</option>
            {hosts.map((h) => (
              <option key={h.id} value={h.id}>
                {h.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
      </div>
      <Field id={`${id}-program`} label={t("security.ports.program")} hint={t("security.ports.programHint")}>
        <Input id={`${id}-program`} required maxLength={600} className="font-mono" autoCapitalize="off" spellCheck={false} placeholder="/usr/sbin/nginx" value={form.program} onChange={(e) => set({ program: e.target.value })} aria-describedby={`${id}-program-hint`} />
      </Field>
      <Field id={`${id}-note`} label={t("security.allow.note")}>
        <Input id={`${id}-note`} maxLength={1000} value={form.note} onChange={(e) => set({ note: e.target.value })} />
      </Field>
      <FormError error={save.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.learning.form.save")}
        </Button>
        <Button type="button" variant="ghost" onClick={() => onClose(false)}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
