// What is watched, what waits for a setting and what is off (docs/contracts/security-operations.md §13, D-185). Silence looks the same whether
// nothing happens or nobody looks; this page tells the two apart. Router-free.
import { useQuery } from "@tanstack/react-query";
import { BellOff, Check, CircleDashed, CircleOff, Minus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { securityCoverageQuery, type SecurityCoverage, type SecurityCoverageArea } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { ruleText } from "@/lib/rule-text";
import { AREA_LINKS, areaGroups, nobodyIsTold } from "@/lib/security-operations";
import { SecurityLoadError, SecuritySeverityBadge } from "./parts";
import { ProtectionChanges } from "./ProtectionChanges";
import { SystemLogHint } from "./SystemLogHint";

const HOSTS_SHOWN = 20;
const STATE_VARIANTS = { on: "success", waiting: "warning", off: "muted" } as const;
const STATE_ICONS = { on: Check, waiting: CircleDashed, off: CircleOff } as const;

function StateBadge({ state }: { state: SecurityCoverageArea["state"] }) {
  return <Badge variant={STATE_VARIANTS[state]}>{translateOptional(`security.coverage.states.${state}`, state)}</Badge>;
}

export function CoveragePage({ change, onOpen }: { change?: string; onOpen: (path: string) => void }) {
  const q = useQuery({ ...securityCoverageQuery(), retry: false });
  const coverage = q.isPending ? <LoadingState /> : q.isError ? <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} /> : <Coverage coverage={q.data} onOpen={onOpen} />;
  return (
    <div className="flex flex-col gap-6" data-testid="security-coverage">
      {/* Who follows the link of a message wants to see that change first. */}
      {change && <ProtectionChanges highlight={change} />}
      {coverage}
      {!change && <ProtectionChanges />}
    </div>
  );
}

function Coverage({ coverage: c, onOpen }: { coverage: SecurityCoverage; onOpen: (path: string) => void }) {
  const { t } = useTranslation();
  return (
    <>
      {nobodyIsTold(c) && (
        <div role="alert" className="flex gap-3 rounded-xl border border-destructive bg-destructive/10 p-4 text-sm" data-testid="no-channel">
          <BellOff className="mt-0.5 size-5 shrink-0" aria-hidden="true" />
          <div className="flex min-w-0 flex-col items-start gap-2">
            <p className="font-semibold">{t("security.coverage.noChannel")}</p>
            <p>{t("security.coverage.noChannelHint")}</p>
            <div className="flex flex-wrap gap-2">
              <Button type="button" size="sm" onClick={() => onOpen("/alerts/channels")}>
                {t("security.coverage.addChannel")}
              </Button>
              <Button type="button" size="sm" variant="outline" onClick={() => onOpen("/security/settings")}>
                {t("security.coverage.chooseChannel")}
              </Button>
            </div>
          </div>
        </div>
      )}
      <Section title={t("security.coverage.title")} description={t("security.coverage.hint")}>
        {areaGroups(c.areas).map((g) => (
          <div key={g.group} className="flex flex-col gap-1" data-testid={`areas-${g.group}`}>
            <h3 className="text-sm font-medium">{t(`security.coverage.groups.${g.group}`, { count: g.areas.length })}</h3>
            <ul className="divide-y">
              {g.areas.map((a) => (
                <Area key={a.id} area={a} onOpen={onOpen} />
              ))}
            </ul>
          </div>
        ))}
        <p className="text-xs text-muted-foreground">
          {t("security.coverage.evaluatedAt")} <DateTimeText value={c.evaluated_at} />
        </p>
      </Section>
      <Hosts hosts={c.hosts} />
      <Techniques coverage={c} />
    </>
  );
}

function Area({ area: a, onOpen }: { area: SecurityCoverageArea; onOpen: (path: string) => void }) {
  const { t } = useTranslation();
  const Icon = STATE_ICONS[a.state] ?? CircleDashed;
  const link = AREA_LINKS[a.id];
  const name = translateOptional(`security.coverage.areas.${a.id}.name`, a.id);
  return (
    <li className="flex items-start gap-3 py-2 text-sm" data-testid="coverage-area" data-area={a.id} data-state={a.state}>
      <Icon className={a.state === "on" ? "mt-0.5 size-4 shrink-0 text-success-text" : "mt-0.5 size-4 shrink-0 text-warning-text"} aria-hidden="true" />
      <div className="min-w-0 flex-1">
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="font-medium">{name}</span>
          <StateBadge state={a.state} />
          {a.total > 0 && <span className="text-muted-foreground">{t("security.coverage.ofHosts", { on: a.on, total: a.total })}</span>}
        </p>
        <p className="text-muted-foreground">{translateOptional(`security.coverage.areas.${a.id}.about`, "")}</p>
        {a.reason && <p>{translateOptional(`security.coverage.reasons.${a.reason}`, a.reason)}</p>}
      </div>
      {link && (a.state !== "on" || a.reason) && (
        <Button type="button" size="sm" variant="outline" onClick={() => onOpen(link)} aria-label={`${t("security.coverage.setUp")}: ${name}`}>
          {t("security.coverage.setUp")}
        </Button>
      )}
    </li>
  );
}

const HOST_PARTS = ["system_log", "files", "processes", "connections", "decoy_files"] as const;

function Hosts({ hosts }: { hosts: SecurityCoverage["hosts"] }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  const silent = hosts.filter((h) => !h.system_log);
  if (hosts.length === 0) return null;
  return (
    <Section title={t("security.coverage.hosts")} description={t("security.coverage.hostsHint")}>
      <Table mobile="stack" data-testid="coverage-hosts">
        <TableHeader>
          <TableRow>
            <TableHead>{t("security.learning.columns.host")}</TableHead>
            <TableHead>{t("security.coverage.parts.sensor")}</TableHead>
            {HOST_PARTS.map((p) => (
              <TableHead key={p}>{t(`security.coverage.parts.${p}`)}</TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {(all ? hosts : hosts.slice(0, HOSTS_SHOWN)).map((h) => (
            <TableRow key={h.host_id} data-testid="coverage-host">
              <TableCell className="font-medium [overflow-wrap:anywhere]">
                {h.host_name || h.host_id}
                {h.learning && (
                  <Badge variant="warning" className="ml-2">
                    {t("security.learning.states.learning")}
                  </Badge>
                )}
              </TableCell>
              <TableCell label={t("security.coverage.parts.sensor")}>{translateOptional(`security.coverage.sensorStates.${h.sensor}`, h.sensor)}</TableCell>
              {HOST_PARTS.map((p) => (
                <TableCell key={p} label={t(`security.coverage.parts.${p}`)}>
                  <YesNo yes={h[p]} optional={p === "decoy_files"} />
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {!all && hosts.length > HOSTS_SHOWN && (
        <Button type="button" size="sm" variant="outline" className="w-fit" onClick={() => setAll(true)}>
          {t("security.coverage.allHosts", { count: hosts.length })}
        </Button>
      )}
      {silent.length > 0 && (
        <div className="flex flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm" data-testid="silent-hosts">
          <p className="font-medium">{t("security.systemLog.missing", { count: silent.length })}</p>
          <SystemLogHint />
        </div>
      )}
    </Section>
  );
}

function YesNo({ yes, optional }: { yes: boolean; optional: boolean }) {
  const { t } = useTranslation();
  const Icon = yes ? Check : Minus;
  return (
    <span className={yes ? "inline-flex items-center gap-1 text-success-text" : optional ? "inline-flex items-center gap-1 text-muted-foreground" : "inline-flex items-center gap-1 text-warning-text"}>
      <Icon className="size-4" aria-hidden="true" />
      {yes ? t("security.coverage.yes") : t("security.coverage.no")}
    </span>
  );
}

/** ATT&CK names what attackers do. Most people need only the count, so the list is closed. */
function Techniques({ coverage: c }: { coverage: SecurityCoverage }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const rules = new Map(c.rules.map((r) => [r.id, r]));
  const title = (id: string) => ruleText(id, locale)?.title ?? rules.get(id)?.title ?? id;
  const on = c.techniques.filter((x) => x.state === "on").length;
  const quiet = c.rules.filter((r) => r.state !== "on");
  return (
    <Section title={t("security.coverage.attack")} description={t("security.coverage.attackHint")}>
      <p className="text-sm">{t("security.coverage.attackCount", { on, total: c.techniques.length })}</p>
      <details>
        <summary className="cursor-pointer text-sm font-medium">{t("security.coverage.techniques", { count: c.techniques.length })}</summary>
        <ul className="mt-2 divide-y" data-testid="techniques">
          {c.techniques.map((x) => (
            <li key={x.id} className="flex flex-col gap-0.5 py-2 text-sm">
              <p className="flex flex-wrap items-center gap-2">
                <a href={`https://attack.mitre.org/techniques/${x.id.replace(".", "/")}/`} target="_blank" rel="noopener noreferrer" className="font-mono text-primary underline underline-offset-2">
                  {x.id}
                </a>
                <span className="font-medium">{x.name}</span>
                <StateBadge state={x.state} />
              </p>
              <p className="text-muted-foreground">{x.rules.map(title).join(", ")}</p>
            </li>
          ))}
        </ul>
      </details>
      {quiet.length > 0 && (
        <details>
          <summary className="cursor-pointer text-sm font-medium">{t("security.coverage.quietRules", { count: quiet.length })}</summary>
          <ul className="mt-2 divide-y" data-testid="quiet-rules">
            {quiet.map((r) => (
              <li key={r.id} className="flex flex-wrap items-center gap-2 py-2 text-sm">
                {r.severity && <SecuritySeverityBadge severity={r.severity} />}
                <span className="font-medium">{title(r.id)}</span>
                <span className="text-muted-foreground">{translateOptional(`security.coverage.ruleReasons.${r.reason}`, r.reason)}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </Section>
  );
}
