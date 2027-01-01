// What openlog-scanner may look at (docs/contracts/scanner.md §3, D-162): hosts on an address they report themselves, proven domains, container
// images and GitHub accounts. The server checks every target, when it is added and again before each scan.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  createSecurityScanTarget,
  deleteSecurityScanTarget,
  runSecurityScanTarget,
  SECURITY_LISTS_KEY,
  securityScanCandidatesQuery,
  securityScanTargetsQuery,
  updateSecurityScanTarget,
  verifySecurityScanTarget,
  type SecurityScanKind,
  type SecurityScanner,
  type SecurityScanTarget,
} from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { SCAN_KINDS, scanHasNoEngine, scanVariant, splitList } from "@/lib/security";

type Scanners = NonNullable<SecurityScanner["scanners"]>;

export function ScanTargets({ maxTargets, scanners }: { maxTargets: number; scanners: Scanners }) {
  const { t } = useTranslation();
  const q = useQuery(securityScanTargetsQuery());
  const [adding, setAdding] = useState(false);
  return (
    <Section title={t("security.scanner.targets.title")} description={t("security.scanner.targets.description", { max: maxTargets })}>
      {adding ? (
        <AddTarget onDone={() => setAdding(false)} />
      ) : (
        <WriteGuard>
          <Button type="button" size="sm" className="w-fit" onClick={() => setAdding(true)}>
            {t("security.scanner.targets.add")}
          </Button>
        </WriteGuard>
      )}
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <ErrorState error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.length === 0 ? (
        <EmptyState>{t("security.scanner.targets.empty")}</EmptyState>
      ) : (
        <Table mobile="stack" data-testid="scan-targets">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.scanner.targets.target")}</TableHead>
              <TableHead>{t("security.scanner.targets.kind")}</TableHead>
              <TableHead>{t("security.scanner.targets.scans")}</TableHead>
              <TableHead>{t("security.scanner.targets.every")}</TableHead>
              <TableHead>
                <span className="sr-only">{t("security.actions.label")}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {q.data.map((target) => (
              <TargetRow key={target.id} target={target} scanners={scanners} />
            ))}
          </TableBody>
        </Table>
      )}
    </Section>
  );
}

function TargetRow({ target, scanners }: { target: SecurityScanTarget; scanners: Scanners }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const refresh = () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  const run = useMutation({ mutationFn: () => runSecurityScanTarget(target.id), onSettled: refresh });
  const verify = useMutation({ mutationFn: () => verifySecurityScanTarget(target.id), onSettled: refresh });
  const remove = useMutation({ mutationFn: () => deleteSecurityScanTarget(target.id), onSettled: refresh });
  const toggle = useMutation({
    mutationFn: () => updateSecurityScanTarget(target.id, { enabled: !target.enabled, interval_days: target.interval_days, options: target.options }),
    onSettled: refresh,
  });
  const unproven = target.kind === "domain" && !target.verified_at;
  return (
    <TableRow data-testid="scan-target-row">
      <TableCell className="max-w-96 min-w-48">
        <p className="font-medium [overflow-wrap:anywhere]">{target.name || target.ref}</p>
        {(target.address || target.name !== target.ref) && <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{target.address || target.ref}</p>}
        {!target.enabled && <Badge variant="muted">{t("security.scanner.targets.off")}</Badge>}
        {unproven && target.proof && (
          <div role="note" className="mt-2 flex flex-col gap-1 rounded-md border border-warning/60 bg-warning/10 p-2 text-xs" data-testid="scan-proof">
            <p>{t("security.scanner.proof.intro")}</p>
            <p>
              {t("security.scanner.proof.dns")} <code className="[overflow-wrap:anywhere]">{target.proof.record_name}</code>
            </p>
            <p>
              {t("security.scanner.proof.web")} <code className="[overflow-wrap:anywhere]">{target.proof.url}</code>
            </p>
            <p>
              {t("security.scanner.proof.value")} <code className="select-all [overflow-wrap:anywhere]">{target.proof.value}</code>
            </p>
            {target.verify_error && <p className="text-destructive-text [overflow-wrap:anywhere]">{target.verify_error}</p>}
          </div>
        )}
        <FormError error={run.error ?? verify.error ?? remove.error ?? toggle.error} />
      </TableCell>
      <TableCell className="max-md:w-auto">{t(`security.scanner.kinds.${target.kind}`)}</TableCell>
      <TableCell label={t("security.scanner.targets.scans")}>
        <ul className="flex flex-col gap-1 text-sm">
          {target.scans.map((s) => (
            <li key={s.scan} className="flex flex-wrap items-center gap-1.5">
              <span>{t(`security.scanner.scans.${s.scan}`)}</span>
              {s.last_status && <Badge variant={scanVariant(s.last_status)}>{t(`security.scans.statuses.${s.last_status}`)}</Badge>}
              <span className="text-xs text-muted-foreground">
                {unproven || !target.enabled ? null : scanHasNoEngine(s.scan, scanners) ? (
                  <span className="text-warning-text">{t("security.scanner.targets.noEngine")}</span>
                ) : s.requested ? (
                  t("security.scanner.targets.requested")
                ) : (
                  <>
                    {t("security.scanner.targets.next")} <DateTimeText value={s.next_run_at} />
                  </>
                )}
              </span>
            </li>
          ))}
        </ul>
      </TableCell>
      <TableCell label={t("security.scanner.targets.every")}>
        {target.kind === "github" ? t("security.scanner.targets.sixHours") : t("security.scanner.targets.days", { count: target.interval_days })}
        {target.kind === "domain" && <p className="text-xs text-muted-foreground">{t("security.scanner.targets.sixHoursDomain")}</p>}
      </TableCell>
      <TableCell className="text-right max-md:text-left">
        <WriteGuard>
          <div className="flex flex-wrap justify-end gap-2 max-md:justify-start">
            {target.kind === "domain" && !target.verified_at ? (
              <Button type="button" size="sm" disabled={verify.isPending} onClick={() => verify.mutate()}>
                {t("security.scanner.proof.check")}
              </Button>
            ) : (
              <Button type="button" size="sm" variant="outline" disabled={run.isPending || !target.enabled} onClick={() => run.mutate()}>
                {t("security.scanner.targets.run")}
              </Button>
            )}
            <Button type="button" size="sm" variant="outline" disabled={toggle.isPending} onClick={() => toggle.mutate()}>
              {target.enabled ? t("security.scanner.targets.disable") : t("security.scanner.targets.enable")}
            </Button>
            <ConfirmAction label={t("security.scanner.targets.remove")} confirmLabel={t("security.scanner.targets.confirmRemove")} destructive pending={remove.isPending} onConfirm={() => remove.mutate()} />
          </div>
        </WriteGuard>
      </TableCell>
    </TableRow>
  );
}

function AddTarget({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const candidates = useQuery(securityScanCandidatesQuery());
  const [kind, setKind] = useState<SecurityScanKind>("host");
  const [ref, setRef] = useState("");
  const [host, setHost] = useState(""); // host id and address
  const [days, setDays] = useState("7");
  const [issuers, setIssuers] = useState("");
  const [selectors, setSelectors] = useState("");
  const add = useMutation({
    mutationFn: createSecurityScanTarget,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
      onDone();
    },
  });
  const hosts = candidates.data?.hosts ?? [];
  return (
    <form
      className="flex flex-col gap-3 rounded-lg border p-3"
      data-testid="scan-target-form"
      onSubmit={(e) => {
        e.preventDefault();
        const [hostId = "", address = ""] = host.split("\n");
        add.mutate({
          kind,
          ref: kind === "host" ? hostId : ref.trim(),
          interval_days: Number(days),
          ...(kind === "host" ? { address } : {}),
          ...(kind === "domain" ? { options: { expected_issuers: splitList(issuers), dkim_selectors: splitList(selectors) } } : {}),
        });
      }}
    >
      <div className="grid gap-4 sm:grid-cols-3">
        <Field id={`${id}-kind`} label={t("security.scanner.targets.kind")}>
          <NativeSelect id={`${id}-kind`} value={kind} onChange={(e) => setKind(e.target.value as SecurityScanKind)}>
            {SCAN_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`security.scanner.kinds.${k}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        {kind === "host" ? (
          <Field id={`${id}-host`} label={t("security.scanner.add.host")} hint={candidates.isSuccess && hosts.length === 0 ? t("security.scanner.add.noHosts") : t("security.scanner.add.hostHint")}>
            <NativeSelect id={`${id}-host`} required value={host} onChange={(e) => setHost(e.target.value)}>
              <option value="">{t("security.scanner.add.choose")}</option>
              {hosts.flatMap((h) =>
                h.addresses.map((a) => (
                  <option key={`${h.host_id}\n${a}`} value={`${h.host_id}\n${a}`}>
                    {`${h.host_name} · ${a}`}
                  </option>
                )),
              )}
            </NativeSelect>
          </Field>
        ) : (
          <Field id={`${id}-ref`} label={t(`security.scanner.add.${kind}`)} hint={t(`security.scanner.add.${kind}Hint`)}>
            <Input id={`${id}-ref`} required value={ref} list={kind === "image" ? `${id}-images` : kind === "network" ? `${id}-networks` : undefined} placeholder={t(`security.scanner.add.${kind}Example`)} onChange={(e) => setRef(e.target.value)} />
            {kind === "image" && (
              <datalist id={`${id}-images`}>
                {(candidates.data?.images ?? []).map((i) => (
                  <option key={i} value={i} />
                ))}
              </datalist>
            )}
            {kind === "network" && (
              <datalist id={`${id}-networks`}>
                {(candidates.data?.networks ?? []).map((n) => (
                  <option key={n.network} value={n.network}>
                    {t("security.scanner.add.networkHosts", { count: n.hosts })}
                  </option>
                ))}
              </datalist>
            )}
          </Field>
        )}
        <Field id={`${id}-days`} label={t("security.scanner.add.days")}>
          <Input id={`${id}-days`} type="number" required min={1} max={90} value={days} onChange={(e) => setDays(e.target.value)} />
        </Field>
      </div>
      {kind === "domain" && (
        <div className="grid gap-4 sm:grid-cols-2">
          <Field id={`${id}-issuers`} label={t("security.scanner.add.issuers")} hint={t("security.scanner.add.issuersHint")}>
            <Input id={`${id}-issuers`} value={issuers} placeholder="Let's Encrypt" onChange={(e) => setIssuers(e.target.value)} />
          </Field>
          <Field id={`${id}-dkim`} label={t("security.scanner.add.dkim")} hint={t("security.scanner.add.dkimHint")}>
            <Input id={`${id}-dkim`} value={selectors} onChange={(e) => setSelectors(e.target.value)} />
          </Field>
        </div>
      )}
      <FormError error={add.error ?? (kind === "host" ? candidates.error : null)} />
      <div className="flex gap-2">
        <Button type="submit" size="sm" disabled={add.isPending}>
          {t("security.scanner.targets.add")}
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={onDone}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}
