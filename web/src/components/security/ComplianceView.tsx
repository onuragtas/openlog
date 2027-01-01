// What openlog watches of the controls of CIS Controls v8 and ISO/IEC 27001 Annex A (docs/contracts/security.md §11, D-164). It never says
// "compliant": a control also asks for things no telemetry shows, and one that nothing watches says so.
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { securityComplianceQuery } from "@/api/security";
import type { components } from "@/api/schema.gen";
import { Section } from "@/components/alerts/fields";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";

type Control = components["schemas"]["ComplianceControl"];
type Localized = components["schemas"]["LocalizedText"];

function ControlStatus({ c }: { c: Control }) {
  const { t } = useTranslation();
  return (
    <span className="inline-flex flex-wrap gap-1">
      {c.status === "open_findings" ? (
        <Badge variant="warning">{t("security.compliance.open", { count: c.open })}</Badge>
      ) : c.status === "no_open_findings" ? (
        <Badge variant="success">{t("security.compliance.covered")}</Badge>
      ) : (
        <Badge variant="outline">{t("security.compliance.notMonitored")}</Badge>
      )}
      {c.accepted > 0 && <Badge variant="muted">{t("security.compliance.accepted", { count: c.accepted })}</Badge>}
    </span>
  );
}

export function ComplianceView() {
  const { t, i18n } = useTranslation();
  const q = useQuery(securityComplianceQuery());
  const text = (x: Localized) => (i18n.resolvedLanguage === "tr" ? x.tr : x.en);
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.compliance.hint")}</p>
      {q.data.unmapped_open > 0 && <p className="text-sm text-muted-foreground">{t("security.compliance.unmapped", { count: q.data.unmapped_open })}</p>}
      {q.data.frameworks.map((f) => (
        <Section key={f.id} title={f.name} description={t("security.compliance.listed", { listed: f.controls.length, total: f.total })}>
          <Table mobile="stack" data-testid={`compliance-${f.id}`}>
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.compliance.control")}</TableHead>
                <TableHead>{t("security.compliance.status")}</TableHead>
                <TableHead>{t("security.compliance.checks")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {f.controls.map((c) => (
                <TableRow key={c.id} data-testid={`control-${c.id}`}>
                  <TableCell className="align-top">
                    <span className="mr-2 font-mono text-xs">{c.id}</span>
                    {text(c.title)}
                  </TableCell>
                  <TableCell label={t("security.compliance.status")} className="align-top">
                    <ControlStatus c={c} />
                  </TableCell>
                  <TableCell label={t("security.compliance.checks")}>
                    <ul className="flex flex-col gap-1 text-sm">
                      {c.checks.map((x) => (
                        <li key={x.id} className={x.active ? undefined : "text-muted-foreground"}>
                          {text(x.title)}
                          {!x.active && <> · {translateOptional(`security.compliance.reasons.${x.reason}`, x.reason)}</>}
                          {x.open > 0 && <> · {t("security.compliance.open", { count: x.open })}</>}
                        </li>
                      ))}
                    </ul>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Section>
      ))}
    </div>
  );
}
