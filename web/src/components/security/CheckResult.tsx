// What a run of a custom check said: how many rows, which of them, or why it did not run. The values come from somebody's database and
// are shown as text.
import { useTranslation } from "react-i18next";
import type { SecurityCheckQuery, SecurityCheckState } from "@/api/security";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { checkStatusVariant, localText, resultRows } from "@/lib/security-checks";

export function CheckStatusBadge({ status }: { status: string }) {
  return <Badge variant={checkStatusVariant(status)}>{translateOptional(`security.checks.status.${status}`, status)}</Badge>;
}

/** Why a run failed, in words when openlog knows the code, and always with the code. */
export function CheckError({ state }: { state: SecurityCheckState }) {
  const { i18n } = useTranslation();
  if (!state.error) return null;
  return (
    <p className="text-sm text-destructive-text [overflow-wrap:anywhere]">
      {localText(state.error_text, i18n.resolvedLanguage ?? "en")} <code className="font-mono text-xs">{state.error}</code>
    </p>
  );
}

export function CheckResult({ state, columns }: { state: SecurityCheckState; columns: SecurityCheckQuery["columns"] }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.resolvedLanguage ?? "en";
  const rows = resultRows(state);
  return (
    <div className="flex min-w-0 flex-col gap-2" data-testid="check-result">
      <p className="flex flex-wrap items-center gap-2 text-sm">
        <CheckStatusBadge status={state.status} />
        {state.status !== "error" && state.status !== "waiting" && (
          <span className="tabular-nums">
            {state.value !== null ? formatNumber(state.value, lang) : t(state.truncated ? "security.checks.moreRows" : "security.checks.rows", { count: state.row_count })}
          </span>
        )}
        {state.last_run_at && <span className="text-muted-foreground tabular-nums">{t("security.checks.took", { ms: formatNumber(state.duration_ms, lang) })}</span>}
      </p>
      <CheckError state={state} />
      {state.problems.length > 0 && (
        <ul className="list-disc pl-5 text-sm">
          {state.problems.map((p, i) => (
            <li key={i} className="[overflow-wrap:anywhere]">
              {p.subject && <code className="font-mono text-xs">{p.subject}: </code>}
              {localText(p.text, lang) ?? p.code}
            </li>
          ))}
        </ul>
      )}
      {rows.length > 0 && (
        <div className="overflow-x-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                {columns.map((c) => (
                  <TableHead key={c.name} className="font-mono">
                    {c.name}
                  </TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((r, i) => (
                <TableRow key={i}>
                  {r.map((v, j) => (
                    <TableCell key={j} className="font-mono text-xs [overflow-wrap:anywhere]">
                      {v}
                    </TableCell>
                  ))}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  );
}
