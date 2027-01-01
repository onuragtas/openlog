// How the host is set up, check by check (docs/contracts/security-sensor.md §10, D-172). What is wrong is among the findings above; this says which checks ran, because a
// check that did not run finds nothing either. Notes and reasons come from the host and are only ever rendered as text.
import { useTranslation } from "react-i18next";
import type { SecuritySensorDetail } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { OutsideText } from "./parts";

type Check = NonNullable<SecuritySensorDetail["checks"]>[number];

function Result({ check }: { check: Check }) {
  const { t } = useTranslation();
  return (
    <span className="flex flex-wrap gap-1.5">
      {check.open_findings > 0 && <Badge variant="destructive">{t("security.host.openFindings", { count: check.open_findings })}</Badge>}
      {check.error ? <Badge variant="warning">{t("security.host.checks.notRun")}</Badge> : check.open_findings === 0 && <Badge variant="success">{t("security.host.checks.fine")}</Badge>}
    </span>
  );
}

export function HostChecks({ checks }: { checks: SecuritySensorDetail["checks"] }) {
  const { t } = useTranslation();
  if (!checks) return null; // an older server does not know them
  return (
    <Section title={t("security.host.checks.title")} description={t("security.host.checks.hint")}>
      {checks.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.host.checks.none")}</p>
      ) : (
        <Table mobile="stack" data-testid="host-checks">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.host.checks.check")}</TableHead>
              <TableHead>{t("security.host.checks.result")}</TableHead>
              <TableHead>{t("security.host.checks.checkedAt")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {checks.map((c) => (
              <TableRow key={c.check} className="align-top">
                <TableCell className="max-w-160 whitespace-normal">
                  <p className="font-medium">{translateOptional(`security.host.checks.names.${c.check}`, c.check)}</p>
                  {c.error && <OutsideText className="text-xs text-warning">{c.error}</OutsideText>}
                  {c.notes.map((n) => (
                    <OutsideText key={n} className="text-xs text-muted-foreground">
                      {n}
                    </OutsideText>
                  ))}
                </TableCell>
                <TableCell>
                  <Result check={c} />
                </TableCell>
                <TableCell label={t("security.host.checks.checkedAt")} className="whitespace-nowrap">
                  <DateTimeText value={c.completed_at} relative />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Section>
  );
}
