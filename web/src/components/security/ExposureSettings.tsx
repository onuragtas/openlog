// Which ports of the own public addresses the internet reaches, by a public index, and what of it is meant to be so (docs/contracts/security.md §16, D-187).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { securityExposureQuery, updateSecurityExposure, type SecurityExposedAddress, type SecurityExposure, type SecurityExposureInput } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { ListPager } from "@/components/ListPager";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SortableHead, Table, TableBody, TableCell, TableHeader, TableRow } from "@/components/ui/table";
import { timeOf, useLocalList } from "@/lib/list";
import { exposedPorts, parsePorts, splitList } from "@/lib/security";

export function ExposureSettings() {
  const q = useQuery(securityExposureQuery());
  if (q.isPending) return null;
  if (q.isError) return q.error instanceof ApiError && q.error.status === 404 ? null : <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <ExposureForm exposure={q.data} />;
}

const COLUMNS = {
  address: (a: SecurityExposedAddress) => a.address,
  host: (a: SecurityExposedAddress) => a.name,
  ports: (a: SecurityExposedAddress) => a.ports.length,
  answered: (a: SecurityExposedAddress) => (a.answered_at ? timeOf(a.answered_at) : 0),
};

function ExposureForm({ exposure: x }: { exposure: SecurityExposure }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [enabled, setEnabled] = useState(x.enabled);
  const [addresses, setAddresses] = useState(x.addresses.join(", "));
  const [ports, setPorts] = useState(x.allowed_ports.join(", "));
  const list = useLocalList(x.results, COLUMNS, "ports", "desc", 20, "ExposureSettings");
  const save = useMutation({
    mutationFn: (input: SecurityExposureInput) => updateSecurityExposure(input),
    onSuccess: (next) => queryClient.setQueryData(securityExposureQuery().queryKey, next),
  });
  const parsed = parsePorts(ports);
  return (
    <form
      data-testid="exposure-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        if (parsed) save.mutate({ enabled, addresses: splitList(addresses), allowed_ports: parsed });
      }}
    >
      <Section title={t("security.exposure.title")} description={t("security.exposure.hint", { url: x.index_url || "https://internetdb.shodan.io" })}>
        <label className="flex w-fit items-start gap-2 text-sm">
          <input type="checkbox" className="mt-1" checked={enabled && x.allowed} disabled={!x.allowed} onChange={(e) => setEnabled(e.target.checked)} />
          <span>{t("security.exposure.enabled")}</span>
        </label>
        {!x.allowed && <p className="text-xs text-warning-text">{t("security.exposure.notAllowed")}</p>}
        <div className="grid max-w-3xl gap-4 sm:grid-cols-2">
          <Field id={`${id}-ports`} label={t("security.exposure.allowedPorts")} hint={t("security.exposure.allowedPortsHint")} error={parsed ? undefined : t("security.exposure.badPorts")}>
            <Input id={`${id}-ports`} value={ports} disabled={!x.allowed} onChange={(e) => setPorts(e.target.value)} />
          </Field>
          <Field id={`${id}-addresses`} label={t("security.exposure.addresses")} hint={t("security.exposure.addressesHint")}>
            <Input id={`${id}-addresses`} value={addresses} disabled={!x.allowed} onChange={(e) => setAddresses(e.target.value)} />
          </Field>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <WriteGuard>
            <Button type="submit" disabled={save.isPending || !parsed || !x.allowed}>
              {t("security.exposure.save")}
            </Button>
          </WriteGuard>
          <FormError error={save.error} />
          {save.isSuccess && (
            <p role="status" className="text-sm text-success-text">
              {t("security.settings.saved")}
            </p>
          )}
        </div>
        {x.results.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("security.exposure.none")}</p>
        ) : (
          <>
            <Table mobile="stack" data-testid="exposed-addresses">
              <TableHeader>
                <TableRow>
                  <SortableHead column="address" defaultDir="asc" {...list.head}>{t("security.exposure.columns.address")}</SortableHead>
                  <SortableHead column="host" defaultDir="asc" {...list.head}>{t("security.exposure.columns.host")}</SortableHead>
                  <SortableHead column="ports" {...list.head}>{t("security.exposure.columns.ports")}</SortableHead>
                  <SortableHead column="answered" {...list.head}>{t("security.exposure.columns.answered")}</SortableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.visible.map((a) => (
                  <TableRow key={a.address}>
                    <TableCell className="font-mono text-xs [overflow-wrap:anywhere]">{a.address}</TableCell>
                    <TableCell label={t("security.exposure.columns.host")} className="[overflow-wrap:anywhere]">{a.name || t("security.exposure.entered")}</TableCell>
                    <TableCell label={t("security.exposure.columns.ports")}>
                      <ExposedPorts address={a} allowed={x.allowed_ports} />
                    </TableCell>
                    <TableCell label={t("security.exposure.columns.answered")}>
                      {a.answered_at ? <DateTimeText value={a.answered_at} relative /> : t("security.exposure.notYet")}
                      {a.error && <p className="text-xs text-warning-text [overflow-wrap:anywhere]">{a.error}</p>}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <ListPager list={list} count={list.visible.length} hasMore={list.hasMore} />
          </>
        )}
      </Section>
    </form>
  );
}

function ExposedPorts({ address: a, allowed }: { address: SecurityExposedAddress; allowed: readonly number[] }) {
  const { t } = useTranslation();
  if (!a.answered_at) return <>–</>;
  if (a.tags.includes("cdn")) return <span className="text-sm text-muted-foreground">{t("security.exposure.cdn")}</span>;
  if (a.ports.length === 0) return <span className="text-sm text-muted-foreground">{t("security.exposure.closed")}</span>;
  return (
    <span className="flex flex-wrap gap-1">
      {exposedPorts(a, allowed).map((p) => (
        <Badge key={p.port} variant={p.allowed ? "muted" : "warning"}>
          {p.port}
        </Badge>
      ))}
    </span>
  );
}
