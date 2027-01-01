// Custom checks (docs/contracts/custom-checks.md, D-175): what the organization defined about its own data and databases, with the last
// result, and for each its history and versions.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { Fragment, useState } from "react";
import { useTranslation } from "react-i18next";
import { deleteSecurityCheck, enableSecurityCheck, restoreSecurityCheck, SECURITY_LISTS_KEY, securityCheckQuery, securityChecksQuery, type SecurityCheck, type SecurityCheckDefinition } from "@/api/security";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatNumber } from "@/lib/format";
import { checksDocsUrl, databaseOf, decoyTablesText } from "@/lib/security-checks";
import { CheckError, CheckResult, CheckStatusBadge } from "./CheckResult";
import { QueryCheckForm, WatchForm } from "./CustomCheckForm";
import { OutsideText, SecurityLoadError, SecuritySeverityBadge, SecurityWrite } from "./parts";

/** The text of a definition, to read one version next to another. */
function DefinitionText({ d }: { d: SecurityCheckDefinition }) {
  const { t } = useTranslation();
  const w = d.watch;
  const facts: [string, string][] = w
    ? [
        [t("security.checks.watch.tables"), (w.tables ?? []).join("\n")],
        [t("security.checks.watch.writers"), (w.writers ?? []).join("\n")],
        [t("security.checks.watch.clients"), (w.clients ?? []).join("\n")],
        [t("security.checks.watch.decoyRoles"), (w.decoy_roles ?? []).join("\n")],
        [t("security.checks.watch.decoyTables"), decoyTablesText(w.decoy_tables)],
      ]
    : [
        [t("security.checks.form.sql"), d.query?.sql || t("security.checks.sqlOnHost")],
        [t("security.checks.form.columns"), (d.query?.columns ?? []).map((c) => (c.mask ? `${c.name} (${c.mask})` : c.name)).join(", ")],
      ];
  return (
    <dl className="grid gap-2 sm:grid-cols-2">
      {facts
        .filter(([, v]) => v)
        .map(([label, v]) => (
          <div key={label} className="min-w-0">
            <dt className="text-xs font-medium text-muted-foreground">{label}</dt>
            <dd className="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{v}</dd>
          </div>
        ))}
    </dl>
  );
}

function CheckDetail({ id, canManage }: { id: string; canManage: boolean }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const q = useQuery(securityCheckQuery(id));
  const [version, setVersion] = useState<number | null>(null);
  const restore = useMutation({ mutationFn: (v: number) => restoreSecurityCheck(id, v), onSuccess: () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY }) });
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  const c = q.data;
  return (
    <div className="flex min-w-0 flex-col gap-4 py-1" data-testid="check-detail">
      {c.definition.description && <OutsideText>{c.definition.description}</OutsideText>}
      <CheckResult state={c.state} columns={c.definition.query?.columns ?? []} />
      {c.state.last_line_at && (
        <p className="text-sm text-muted-foreground">
          {t("security.checks.lastLine")} <DateTimeText value={c.state.last_line_at} relative />
        </p>
      )}
      <DefinitionText d={c.definition} />
      {c.definition.remediation && (
        <div>
          <h4 className="mb-1 text-xs font-medium text-muted-foreground">{t("security.detail.remediation")}</h4>
          <OutsideText>{c.definition.remediation}</OutsideText>
        </div>
      )}
      <div>
        <h4 className="mb-1 text-xs font-medium text-muted-foreground">{t("security.checks.history")}</h4>
        {c.runs.length === 0 && <p className="text-sm text-muted-foreground">{t("security.checks.noHistory")}</p>}
        <ul className="flex max-h-64 flex-col gap-1 overflow-y-auto text-sm">
          {c.runs.map((r, i) => (
            <li key={i} className="flex flex-wrap items-center gap-2" data-testid="check-run">
              <CheckStatusBadge status={r.status} />
              <span className="tabular-nums">{r.error || (r.value !== null ? formatNumber(r.value, locale) : t("security.checks.rows", { count: r.row_count }))}</span>
              <span className="text-muted-foreground">
                <DateTimeText value={r.first_at} /> – <DateTimeText value={r.last_at} /> · {t("security.checks.runs", { count: r.runs })}
              </span>
            </li>
          ))}
        </ul>
      </div>
      <div>
        <h4 className="mb-1 text-xs font-medium text-muted-foreground">{t("security.checks.versions")}</h4>
        <ul className="flex flex-col gap-2 text-sm">
          {c.versions.map((v) => (
            <li key={v.version} data-testid="check-version">
              <span className="flex flex-wrap items-center gap-2">
                <button type="button" className="font-medium hover:underline" aria-expanded={version === v.version} onClick={() => setVersion(version === v.version ? null : v.version)}>
                  {t("security.checks.version", { n: v.version })}
                </button>
                <span className="text-muted-foreground [overflow-wrap:anywhere]">
                  <DateTimeText value={v.created_at} /> {v.created_by_email}
                  {v.restored_from != null && ` · ${t("security.checks.restoredFrom", { n: v.restored_from })}`}
                </span>
                {canManage && c.origin === "console" && v.version !== c.version && (
                  <WriteGuard>
                    <ConfirmAction label={t("security.checks.restore")} confirmLabel={t("security.checks.confirmRestore")} pending={restore.isPending} onConfirm={() => restore.mutate(v.version)} />
                  </WriteGuard>
                )}
              </span>
              {version === v.version && (
                <div className="mt-2 rounded-md bg-muted p-3">
                  <DefinitionText d={v.definition} />
                </div>
              )}
            </li>
          ))}
        </ul>
        <FormError error={restore.error} />
      </div>
    </div>
  );
}

type Editing = { type: "query" | "database_watch"; check: SecurityCheck | null };

export function CustomChecks() {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const queryClient = useQueryClient();
  const q = useQuery(securityChecksQuery());
  const [editing, setEditing] = useState<Editing | null>(null);
  const [open, setOpen] = useState<string | null>(null);
  const invalidate = () => void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  const enable = useMutation({ mutationFn: (v: { id: string; enabled: boolean }) => enableSecurityCheck(v.id, v.enabled), onSettled: invalidate });
  const remove = useMutation({ mutationFn: (id: string) => deleteSecurityCheck(id), onSettled: invalidate });
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  const { checks, can_manage: canManage } = q.data;
  const Form = editing?.type === "database_watch" ? WatchForm : QueryCheckForm;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        {t("security.checks.intro")}{" "}
        <a href={checksDocsUrl(locale)} target="_blank" rel="noreferrer" className="text-primary underline underline-offset-2">
          {t("security.checks.guide")}
        </a>
      </p>
      {editing ? (
        <Form key={editing.check?.id ?? "new"} check={editing.check} onDone={() => setEditing(null)} />
      ) : (
        canManage && (
          <div className="flex flex-wrap gap-2">
            <WriteGuard>
              <Button type="button" onClick={() => setEditing({ type: "query", check: null })}>
                <Plus aria-hidden="true" />
                {t("security.checks.newQuery")}
              </Button>
            </WriteGuard>
            <WriteGuard>
              <Button type="button" variant="outline" onClick={() => setEditing({ type: "database_watch", check: null })}>
                <Plus aria-hidden="true" />
                {t("security.checks.newWatch")}
              </Button>
            </WriteGuard>
          </div>
        )
      )}
      <FormError error={enable.error ?? remove.error} />
      {checks.length === 0 ? (
        <EmptyState>
          <p className="font-medium text-foreground">{t("security.checks.empty")}</p>
          <p className="mt-1">{t("security.checks.emptyHint")}</p>
        </EmptyState>
      ) : (
        <div className="rounded-xl border bg-card">
          <Table mobile="stack" data-testid="security-checks">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.checks.columns.check")}</TableHead>
                <TableHead>{t("security.checks.columns.where")}</TableHead>
                <TableHead>{t("security.checks.columns.result")}</TableHead>
                <TableHead className="text-right">{t("security.rules.columns.openFindings")}</TableHead>
                <TableHead>{t("security.rules.columns.enabled")}</TableHead>
                <TableHead>
                  <span className="sr-only">{t("security.actions.label")}</span>
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {checks.map((c) => (
                <Fragment key={c.id}>
                  <TableRow data-testid="security-check-row" className="align-top">
                    <TableCell className="max-w-xl">
                      <button type="button" className="text-left font-medium [overflow-wrap:anywhere] hover:underline" aria-expanded={open === c.id} onClick={() => setOpen(open === c.id ? null : c.id)}>
                        {c.definition.name}
                      </button>
                      <p className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                        {c.definition.severity && <SecuritySeverityBadge severity={c.definition.severity} />}
                        <Badge variant="muted">{c.type === "query" ? t("security.checks.types.query") : t("security.checks.types.watch")}</Badge>
                        {c.origin === "host" && <Badge variant="outline">{t("security.checks.onHost")}</Badge>}
                      </p>
                    </TableCell>
                    <TableCell label={t("security.checks.columns.where")} className="[overflow-wrap:anywhere]">
                      {c.host_name || c.definition.host_id}
                      <span className="block text-xs text-muted-foreground">{databaseOf(c.definition)}</span>
                    </TableCell>
                    <TableCell>
                      {c.enabled ? <CheckStatusBadge status={c.state.status} /> : <Badge variant="muted">{t("security.rules.off")}</Badge>}
                      {c.state.last_run_at && (
                        <span className="mt-1 block text-xs text-muted-foreground">
                          <DateTimeText value={c.state.last_run_at} relative />
                        </span>
                      )}
                      {c.enabled && <CheckError state={c.state} />}
                    </TableCell>
                    <TableCell label={t("security.rules.columns.openFindings")} className="text-right tabular-nums">
                      {formatNumber(c.open_findings, locale)}
                    </TableCell>
                    <TableCell>
                      <SecurityWrite>
                        <label className="inline-flex min-h-8 items-center gap-2 text-sm">
                          <input
                            type="checkbox"
                            role="switch"
                            aria-label={t("security.rules.toggle", { title: c.definition.name })}
                            checked={c.enabled}
                            disabled={enable.isPending || (!c.enabled && !canManage)}
                            onChange={(e) => enable.mutate({ id: c.id, enabled: e.target.checked })}
                          />
                          {c.enabled ? t("security.rules.on") : t("security.rules.off")}
                        </label>
                      </SecurityWrite>
                    </TableCell>
                    <TableCell>
                      {canManage && (
                        <WriteGuard>
                          <span className="flex flex-wrap justify-end gap-2 max-md:justify-start">
                            {c.origin === "console" && (
                              <Button type="button" variant="outline" size="sm" onClick={() => setEditing({ type: c.type as Editing["type"], check: c })}>
                                {t("security.rules.edit")}
                              </Button>
                            )}
                            <ConfirmAction label={t("security.rules.delete")} confirmLabel={t("security.rules.confirmDelete")} destructive pending={remove.isPending && remove.variables === c.id} onConfirm={() => remove.mutate(c.id)} />
                          </span>
                        </WriteGuard>
                      )}
                    </TableCell>
                  </TableRow>
                  {open === c.id && (
                    <TableRow>
                      <TableCell colSpan={6}>
                        <CheckDetail id={c.id} canManage={canManage} />
                      </TableCell>
                    </TableRow>
                  )}
                </Fragment>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  );
}
