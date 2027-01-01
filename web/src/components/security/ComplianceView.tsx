// What openlog watches of the controls of CIS Controls v8 and ISO/IEC 27001 Annex A (docs/contracts/security.md §11, D-164). It never says
// "compliant": a control also asks for things no telemetry shows, and one that nothing watches says so.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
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

type Check = Control["checks"][number];

/** "3 open", leading to the three. */
function OpenLink({ check, children }: { check: Check; children: ReactNode }) {
  const className = "underline underline-offset-2 hover:text-foreground";
  if (check.id === "host_vulnerabilities") return <Link to="/vulnerabilities" className={className}>{children}</Link>;
  if (check.id === "app_libraries") return <Link to="/vulnerabilities" search={{ of: "apps" }} className={className}>{children}</Link>;
  // A rule by its id; a scan by its scanner, when it is only one.
  const search = check.id.startsWith("rule:") ? { source: "rules", q: check.id.slice("rule:".length) } : check.sources?.length === 1 ? { source: check.sources[0] } : {};
  return <Link to="/security/findings" search={search} className={className}>{children}</Link>;
}

function ControlStatus({ c }: { c: Control }) {
  const { t } = useTranslation();
  // With several, each of them links to its own in the list of checks.
  const open = c.checks.filter((x) => x.open > 0);
  const only = open.length === 1 ? open[0] : undefined;
  return (
    <span className="inline-flex flex-wrap gap-1">
      {c.status === "open_findings" ? (
        <Badge variant="warning">{only ? <OpenLink check={only}>{t("security.compliance.open", { count: c.open })}</OpenLink> : t("security.compliance.open", { count: c.open })}</Badge>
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
                          {x.open > 0 && <> · <OpenLink check={x}>{t("security.compliance.open", { count: x.open })}</OpenLink></>}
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
