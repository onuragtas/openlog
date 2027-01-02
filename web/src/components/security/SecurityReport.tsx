// The security report (docs/contracts/security.md §17, D-195): one page that the browser prints or saves as a PDF. Every list says how many there are
// beyond what it shows, and the page ends with what it does not cover.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Printer } from "lucide-react";
import { useId, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { securityReportQuery, type SecurityFinding, type SecurityFixTimes, type SecurityReport } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatPercent } from "@/lib/format";
import { findingTitle, ruleText } from "@/lib/rule-text";
import { formatFixTime, onTimeShare, REPORT_DAYS, SECURITY_SEVERITIES, subjectText, type ReportDays } from "@/lib/security";
import { areaGroups } from "@/lib/security-operations";
import { SecurityLoadError, SecuritySeverityBadge, SourceNotice } from "./parts";

/** Opens the print window. The browser takes the title of the page as the name of the PDF. */
function printReport(title: string) {
  const before = document.title;
  window.addEventListener("afterprint", () => (document.title = before), { once: true });
  document.title = title;
  window.print();
}

export function SecurityReportPage({ days, onDays }: { days: ReportDays; onDays: (d: ReportDays) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const q = useQuery({ ...securityReportQuery(days), retry: false });
  return (
    <div className="flex flex-col gap-4 print:block" data-testid="security-report">
      <div className="flex flex-wrap items-end gap-3 print:hidden">
        <div className="flex w-fit flex-col gap-1.5">
          <Label htmlFor={`${id}-days`}>{t("security.report.period")}</Label>
          <NativeSelect id={`${id}-days`} value={String(days)} onChange={(e) => onDays(Number(e.target.value) as ReportDays)}>
            {REPORT_DAYS.map((d) => (
              <option key={d} value={d}>
                {t(`security.report.periods.d${d}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <Button type="button" disabled={!q.data} onClick={() => q.data && printReport(`${t("security.report.title")} ${q.data.organization} ${q.data.to.slice(0, 10)}`)}>
          <Printer aria-hidden="true" />
          {t("security.report.print")}
        </Button>
        <p className="w-full max-w-prose text-sm text-muted-foreground">{t("security.report.intro")}</p>
      </div>
      {q.isPending ? <LoadingState /> : q.isError ? <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} /> : <Report r={q.data} />}
    </div>
  );
}

/** A section on paper: no frame, and its title stays with what follows. */
function Part({ title, description, children }: { title: string; description?: string; children: ReactNode }) {
  return (
    <div className="print:mt-6 print:[&>section>div:first-child]:break-inside-avoid print:[&>section>div:first-child]:break-after-avoid print:[&_[data-slot=table-container]]:break-inside-avoid print:[&>section]:block print:[&>section]:border-0 print:[&>section]:p-0 print:[&>section>*+*]:mt-2">
      <Section title={title} description={description}>
        {children}
      </Section>
    </div>
  );
}

function Report({ r }: { r: SecurityReport }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const total = r.fix_times.total;
  const accepted = r.exceptions.total + r.exception_patterns.total;
  return (
    <article className="flex flex-col gap-4 [print-color-adjust:exact] print:block">
      <Part title={t("security.report.heading", { organization: r.organization })}>
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm" data-testid="report-head">
          <Fact label={t("security.report.period")}>
            <DateTimeText value={r.from} /> – <DateTimeText value={r.to} /> ({t(`security.report.periods.d${r.days as ReportDays}`)})
          </Fact>
          <Fact label={t("security.report.createdAt")}>
            <DateTimeText value={r.generated_at} /> ({Intl.DateTimeFormat().resolvedOptions().timeZone})
          </Fact>
          <Fact label={t("security.report.createdBy")}>{r.generated_by.email || t("security.report.byKey", { name: r.generated_by.api_key_name })}</Fact>
        </dl>
        <p className="text-sm">{t("security.report.limits")}</p>
        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 print:grid-cols-3" data-testid="report-tiles">
          <Tile label={t("security.report.tiles.open")} value={total.open} />
          <Tile label={t("security.report.tiles.overdue")} value={total.overdue} bad={total.overdue > 0} />
          <Tile label={t("security.report.tiles.attacks")} value={r.attacks.total} />
          <Tile label={t("security.report.tiles.median")} value={formatFixTime(total.fixed_median_seconds, locale)} />
          <Tile label={t("security.report.tiles.onTime")} value={formatPercent(onTimeShare(total), locale)} />
          <Tile label={t("security.report.tiles.accepted")} value={accepted} />
        </dl>
      </Part>

      <Part title={t("security.report.open")} description={t("security.report.openHint")}>
        <Counts counts={r.findings.by_severity} />
        <FindingList list={r.findings.worst} total={total.open} empty={t("security.report.noneOpen")} testid="report-worst" />
      </Part>

      <Part title={t("security.report.overdue")} description={t("security.report.overdueHint")}>
        <FindingList list={r.findings.overdue} total={r.findings.overdue_total} empty={t("security.report.noneOverdue")} testid="report-overdue" />
      </Part>

      <Part title={t("security.report.fix")} description={t("security.report.fixHint")}>
        <FixTable r={r} />
        <ul className="list-disc pl-5 text-sm text-muted-foreground">
          <li>{t("security.report.fixNotes.fixed")}</li>
          <li>{t("security.report.fixNotes.handled")}</li>
          <li>{t("security.report.fixNotes.accepted")}</li>
          <li>{t("security.report.fixNotes.reopened")}</li>
        </ul>
      </Part>

      <Part title={t("security.report.attacks")} description={t("security.report.attacksHint")}>
        {r.attacks.total === 0 ? (
          <None>{t("security.report.noAttacks")}</None>
        ) : (
          <>
            <Counts counts={r.attacks.by_severity} />
            <List testid="report-attacks" total={r.attacks.total} shown={r.attacks.items.length}>
              {r.attacks.items.map((a) => (
                <Row key={a.id} severity={a.severity} title={<Link to="/security/attacks/$id" params={{ id: a.id }} className="hover:underline">{findingTitle(a, locale)}</Link>}>
                  {a.hosts.join(", ")} · {t(`security.status.${a.status}`)} · {t("security.attacks.openOf", { open: a.open_finding_count, total: a.finding_count })} · <DateTimeText value={a.first_seen_at} /> – <DateTimeText value={a.last_seen_at} />
                </Row>
              ))}
            </List>
          </>
        )}
      </Part>

      <Part title={t("security.report.accepted")} description={t("security.report.acceptedHint")}>
        {accepted === 0 ? <None>{t("security.report.noneAccepted")}</None> : <Accepted r={r} />}
      </Part>

      <Part title={t("security.report.blocks")} description={t("security.report.blocksHint")}>
        {r.blocks.total === 0 ? (
          <None>{t("security.report.noBlocks")}</None>
        ) : (
          <List testid="report-blocks" total={r.blocks.total} shown={r.blocks.items.length}>
            {r.blocks.items.map((b) => (
              <Row key={b.id} title={<span className="font-mono">{b.address}</span>}>
                {b.reason} · {b.created_by_email} · {t("security.report.until")} <DateTimeText value={b.expires_at} />
              </Row>
            ))}
          </List>
        )}
      </Part>

      <Coverage c={r.coverage} />

      <Part title={t("security.report.compliance")} description={t("security.report.complianceHint")}>
        <Table data-testid="report-compliance" className="print:break-inside-avoid">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.report.framework")}</TableHead>
              <TableHead className="text-right">{t("security.report.controls")}</TableHead>
              <TableHead className="text-right">{t("security.report.withOpen")}</TableHead>
              <TableHead className="text-right">{t("security.report.withoutOpen")}</TableHead>
              <TableHead className="text-right">{t("security.report.notMonitored")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {r.compliance.frameworks.map((f) => (
              <TableRow key={f.id}>
                <TableCell>{f.name}</TableCell>
                {[f.total, f.open_findings, f.no_open_findings, f.not_monitored].map((n, i) => (
                  <TableCell key={i} className="text-right">
                    {n}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {r.compliance.unmapped_open > 0 && <p className="text-sm text-muted-foreground">{t("security.compliance.unmapped", { count: r.compliance.unmapped_open })}</p>}
      </Part>

      <Part title={t("security.report.backup")}>
        {r.backup ? (
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm" data-testid="report-backup">
            <Fact label={t("security.report.lastBackup")}>
              <DateTimeText value={r.backup.last_success_at} />
            </Fact>
            <Fact label={t("security.report.lastTest")}>
              <DateTimeText value={r.backup.tested_at} />
            </Fact>
            {r.backup.problem && <Fact label={t("security.report.backupProblem")}>{r.backup.problem}</Fact>}
          </dl>
        ) : (
          <None>{t("security.report.noBackup")}</None>
        )}
      </Part>

      <Part title={t("security.report.notCovered")}>
        <ul className="list-disc pl-5 text-sm" data-testid="report-not-covered">
          {(["watched", "assessment", "now", "delay", "gone", "backups"] as const).map((k) => (
            <li key={k}>{t(`security.report.notCoveredItems.${k}`)}</li>
          ))}
        </ul>
      </Part>
    </article>
  );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <>
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0 [overflow-wrap:anywhere]">{children}</dd>
    </>
  );
}

function Tile({ label, value, bad }: { label: string; value: ReactNode; bad?: boolean }) {
  return (
    <div className="flex break-inside-avoid flex-col-reverse justify-end rounded-lg border p-3">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className={bad ? "text-xl font-semibold text-destructive-text" : "text-xl font-semibold"}>{value}</dd>
    </div>
  );
}

const None = ({ children }: { children: ReactNode }) => <p className="text-sm text-muted-foreground">{children}</p>;

function Counts({ counts }: { counts: Record<string, number> }) {
  return (
    <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
      {SECURITY_SEVERITIES.map((s) => (
        <li key={s} className="inline-flex items-center gap-1.5">
          <SecuritySeverityBadge severity={s} />
          <span className="font-medium">{counts[s] ?? 0}</span>
        </li>
      ))}
    </ul>
  );
}

function List({ total, shown, testid, children }: { total: number; shown: number; testid: string; children: ReactNode }) {
  const { t } = useTranslation();
  return (
    <div>
      <ul className="divide-y" data-testid={testid}>
        {children}
      </ul>
      {total > shown && <p className="mt-2 text-sm text-muted-foreground">{t("security.report.more", { count: total - shown })}</p>}
    </div>
  );
}

function Row({ severity, title, children }: { severity?: string; title: ReactNode; children: ReactNode }) {
  return (
    <li className="flex break-inside-avoid flex-col gap-0.5 py-2 text-sm">
      <p className="flex items-start gap-2">
        {severity && <SecuritySeverityBadge severity={severity} />}
        <span className="min-w-0 font-medium [overflow-wrap:anywhere]">{title}</span>
      </p>
      <p className="text-muted-foreground [overflow-wrap:anywhere]">{children}</p>
    </li>
  );
}

function FindingList({ list, total, empty, testid }: { list: SecurityFinding[]; total: number; empty: string; testid: string }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  if (list.length === 0) return <None>{empty}</None>;
  return (
    <>
      <List testid={testid} total={total} shown={list.length}>
        {list.map((f) => (
          <Row key={f.id} severity={f.severity} title={<Link to="/security/findings/$id" params={{ id: f.id }} className="hover:underline">{findingTitle(f, locale)}</Link>}>
            {subjectText(f.subject)} · {t("security.report.openSince")} <DateTimeText value={f.opened_at} />
            {f.due_at && (
              <>
                {" · "}
                {t("security.columns.due")}: <DateTimeText value={f.due_at} />
              </>
            )}
            {f.assignee_email && ` · ${f.assignee_email}`}
            {f.overdue && (
              <Badge variant="destructive" className="ml-2">
                {t("security.overdue")}
              </Badge>
            )}
          </Row>
        ))}
      </List>
      {[...new Set(list.map((f) => f.notice).filter(Boolean))].map((n) => (
        <SourceNotice key={n} notice={n} />
      ))}
    </>
  );
}

function FixTable({ r }: { r: SecurityReport }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const row = (x: SecurityFixTimes, name: ReactNode, key: string) => (
    <TableRow key={key} className={x.severity ? undefined : "font-medium"} data-testid={`fix-${key}`}>
      <TableCell>{name}</TableCell>
      <TableCell className="text-right">{x.fix_days === null ? "–" : formatFixTime(x.fix_days * 86_400, locale)}</TableCell>
      <TableCell className="text-right">{x.opened}</TableCell>
      <TableCell className="text-right">{x.closed}</TableCell>
      <TableCell className="text-right">{x.fixed}</TableCell>
      <TableCell className="text-right">{formatFixTime(x.fixed_median_seconds, locale)}</TableCell>
      <TableCell className="text-right">{x.fixed_with_target === 0 ? "–" : `${formatPercent(onTimeShare(x), locale)} (${x.fixed_in_time}/${x.fixed_with_target})`}</TableCell>
      <TableCell className="text-right">{x.handled === 0 ? "0" : `${x.handled} (${formatFixTime(x.handled_median_seconds, locale)})`}</TableCell>
      <TableCell className="text-right">{x.overdue}</TableCell>
    </TableRow>
  );
  return (
    <Table data-testid="report-fix-times" className="print:break-inside-avoid print:text-xs print:[&_td]:whitespace-nowrap print:[&_td]:px-1.5 print:[&_th]:px-1.5 print:[&_th]:whitespace-normal">
      <TableHeader>
        <TableRow>
          <TableHead>{t("security.columns.severity")}</TableHead>
          {(["target", "opened", "closed", "fixed", "median", "onTime", "handled", "overdue"] as const).map((k) => (
            <TableHead key={k} className="text-right">
              {t(`security.report.fixColumns.${k}`)}
            </TableHead>
          ))}
        </TableRow>
      </TableHeader>
      <TableBody>
        {r.fix_times.by_severity.map((x) => row(x, <SecuritySeverityBadge severity={x.severity ?? ""} />, x.severity ?? ""))}
        {row(r.fix_times.total, t("security.report.all"), "all")}
      </TableBody>
    </Table>
  );
}

function Accepted({ r }: { r: SecurityReport }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const meta = (reason: string, owner: string, until: string) => (
    <>
      {t("security.accept.reason")}: {reason} · {t("security.accept.owner")}: {owner || t("security.exceptions.deletedOwner")} · {t("security.report.until")} <DateTimeText value={until} />
    </>
  );
  return (
    <>
      {r.exceptions.total > 0 && (
        <List testid="report-exceptions" total={r.exceptions.total} shown={r.exceptions.items.length}>
          {r.exceptions.items.map((x) => (
            <Row key={x.id} severity={x.finding_severity} title={`${x.finding_title ? findingTitle({ title: x.finding_title }, locale) : x.finding_id}${x.subject ? ` (${subjectText(x.subject)})` : ""}`}>
              {meta(x.reason, x.owner_email, x.expires_at)}
            </Row>
          ))}
        </List>
      )}
      {r.exception_patterns.total > 0 && (
        <>
          <h3 className="text-sm font-medium">{t("security.report.patterns")}</h3>
          <List testid="report-patterns" total={r.exception_patterns.total} shown={r.exception_patterns.items.length}>
            {r.exception_patterns.items.map((x) => (
              <Row key={x.id} title={`${ruleText(x.rule_id, locale)?.title ?? x.rule_id} · ${x.host_name || x.host_id || t("security.report.everyHost")}${x.item && x.item !== "*" ? ` · ${x.item}` : ""}`}>
                {meta(x.reason, x.owner_email, x.expires_at)} · {t("security.report.covers", { count: x.findings })}
              </Row>
            ))}
          </List>
        </>
      )}
    </>
  );
}

function Coverage({ c }: { c: SecurityReport["coverage"] }) {
  const { t } = useTranslation();
  const name = (id: string) => translateOptional(`security.coverage.areas.${id}.name`, id);
  return (
    <Part title={t("security.report.coverage")} description={t("security.report.coverageHint")}>
      <p className="text-sm">
        {t("security.report.hostsSeen", { seen: c.hosts_fully_seen, total: c.hosts })} {t("security.report.rulesOn", { on: c.rules_on, total: c.rules })}
      </p>
      {areaGroups(c.areas).map((g) => (
        <div key={g.group} className="text-sm" data-testid={`report-areas-${g.group}`}>
          <h3 className="font-medium">{t(`security.report.areas.${g.group}`)}</h3>
          {g.group === "on" ? (
            <p>{g.areas.map((a) => name(a.id)).join(", ")}</p>
          ) : (
            <ul className="list-disc pl-5">
              {g.areas.map((a) => (
                <li key={a.id}>
                  {name(a.id)}: {/* "See the list below" is about the coverage page. */}
                  {a.reason === "some_hosts" ? t("security.coverage.ofHosts", { on: a.on, total: a.total }) : translateOptional(`security.coverage.reasons.${a.reason}`, a.reason)}
                </li>
              ))}
            </ul>
          )}
        </div>
      ))}
    </Part>
  );
}
