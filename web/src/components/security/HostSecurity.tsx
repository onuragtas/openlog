// The security of one host: its open findings, and its sensor or how to get one. Shown as a tab of the host screen (docs/contracts/security-sensor.md, D-163): its state, the files it
// watches and what the host started and connected to. Paths, command lines, users and programs are chosen on the host, where an
// attacker may be, so they are only ever rendered as text.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { securityEventsQuery, securitySensorQuery, type SecurityEvent, type SecuritySensorDetail } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { translateOptional } from "@/i18n/dynamic";
import { formatNumber } from "@/lib/format";
import { EVENT_KINDS, EVENT_LIMITS, remoteAddress, SENSOR_WATCHES } from "@/lib/security-sensor";
import type { RangeSpec } from "@/lib/time";
import { HostChecks } from "./HostChecks";
import { HostHardening } from "./HostHardening";
import { HostFindings } from "./HostFindings";
import { HostPrograms } from "./HostPrograms";
import { HostLearning } from "./LearningStatus";
import { SecurityLoadError } from "./parts";
import { SensorActions, SensorDocsLink, SensorNotes, SensorState } from "./SensorParts";

const categoryLabel = (c: string) => translateOptional(`security.host.categories.${c}`, c);

function Summary({ sensor }: { sensor: SecuritySensorDetail }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const off = SENSOR_WATCHES.filter((w) => !sensor[w]);
  return (
    <Section title={t("security.host.sensor")}>
      <dl className="grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4" data-testid="host-sensor">
        <div className="min-w-0">
          <dt className="text-xs text-muted-foreground">{t("security.sensors.columns.state")}</dt>
          <dd>
            <SensorState sensor={sensor} />
          </dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{t("security.sensors.columns.lastContact")}</dt>
          <dd>
            <DateTimeText value={sensor.last_contact_at} relative />
          </dd>
        </div>
        <div className="min-w-0">
          <dt className="text-xs text-muted-foreground">{t("security.sensors.columns.version")}</dt>
          <dd className="font-mono text-xs [overflow-wrap:anywhere]">{sensor.version || "–"}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{t("security.sensors.columns.openFindings")}</dt>
          <dd>
            <Link to="/security/findings" search={{ subject_type: "host", subject_id: sensor.host_id }} className="text-primary hover:underline">
              {t("security.host.openFindings", { count: sensor.open_findings })}
            </Link>
          </dd>
        </div>
      </dl>
      {off.length > 0 && <p className="text-sm">{t("security.host.notWatched", { what: off.map((w) => t(`security.host.watches.${w}`)).join(", ") })}</p>}
      <SensorNotes sensor={sensor} />
      <div>
        <h3 className="text-sm font-medium">{t("security.host.files")}</h3>
        {sensor.categories.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("security.host.noFiles")}</p>
        ) : (
          <Table mobile="stack" data-testid="sensor-categories">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.host.category")}</TableHead>
                <TableHead className="text-right">{t("security.host.fileCount")}</TableHead>
                <TableHead>{t("security.host.baselineAt")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {sensor.categories.map((c) => (
                <TableRow key={c.category}>
                  <TableCell className="font-medium">{categoryLabel(c.category)}</TableCell>
                  <TableCell label={t("security.host.fileCount")} className="text-right tabular-nums max-md:text-left">
                    {formatNumber(c.files, locale)}
                  </TableCell>
                  <TableCell label={t("security.host.baselineAt")}>
                    <DateTimeText value={c.baseline_at} />
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </div>
      <SensorActions hostId={sensor.host_id} />
    </Section>
  );
}

function ChangedFiles({ files }: { files: SecuritySensorDetail["changed_files"] }) {
  const { t } = useTranslation();
  return (
    <Section title={t("security.host.changed")} description={t("security.host.changedHint")}>
      {files.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("security.host.noChanged")}</p>
      ) : (
        <Table mobile="stack" data-testid="sensor-changed">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.host.changedAt")}</TableHead>
              <TableHead>{t("security.host.path")}</TableHead>
              <TableHead>{t("security.host.category")}</TableHead>
              <TableHead>{t("security.host.owner")}</TableHead>
              <TableHead>{t("security.host.package")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {files.map((f) => (
              <TableRow key={`${f.category}\n${f.path}`}>
                <TableCell className="whitespace-nowrap">
                  <DateTimeText value={f.changed_at} relative />
                </TableCell>
                <TableCell className="max-w-120 font-mono text-xs break-all whitespace-normal">{f.path}</TableCell>
                <TableCell label={t("security.host.category")}>{categoryLabel(f.category)}</TableCell>
                <TableCell label={t("security.host.owner")} className="font-mono text-xs [overflow-wrap:anywhere]">
                  {[f.owner, f.mode].filter(Boolean).join(" ") || "–"}
                </TableCell>
                <TableCell label={t("security.host.package")} className="[overflow-wrap:anywhere]">
                  {f.package ? `${f.package} · ${f.pristine ? t("security.host.pristine") : t("security.host.notPristine")}` : t("security.host.noPackage")}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Section>
  );
}

function EventRow({ event: e }: { event: SecurityEvent }) {
  const { t } = useTranslation();
  const remote = e.remote_ip ? remoteAddress(e.remote_ip, e.remote_port, e.protocol) : "";
  const main = e.kind === "connection" ? [e.program, remote].filter(Boolean).join(" → ") : e.command_line || e.program;
  return (
    <TableRow data-testid="event-row" className="align-top">
      <TableCell className="whitespace-nowrap">
        <DateTimeText value={e.at} />
      </TableCell>
      <TableCell className="max-md:w-auto">
        <Badge variant={e.kind === "connection" ? "outline" : "muted"}>{translateOptional(`security.host.kinds.${e.kind}`, e.kind)}</Badge>
      </TableCell>
      <TableCell className="max-w-160 whitespace-normal">
        <p className="font-mono text-xs break-all">{main}</p>
        {e.kind !== "connection" && e.command_line && e.program && <p className="font-mono text-xs break-all text-muted-foreground">{e.program}</p>}
        <p className="flex flex-wrap gap-x-3 text-xs text-muted-foreground">
          {e.parent && <span className="break-all">{t("security.host.startedBy", { parent: e.parent })}</span>}
          {e.container && <span>{t("security.host.inContainer")}</span>}
          {e.count > 1 && <span>{t("security.host.times", { count: e.count })}</span>}
        </p>
      </TableCell>
      <TableCell label={t("security.host.user")} className="[overflow-wrap:anywhere]">
        {e.user || "–"}
        {e.login_user && e.login_user !== e.user && <span className="text-muted-foreground"> · {t("security.host.loginUser", { user: e.login_user })}</span>}
      </TableCell>
    </TableRow>
  );
}

function Events({ hostId, range }: { hostId: string; range: RangeSpec }) {
  const { t } = useTranslation();
  const id = useId();
  const [kind, setKind] = useState("");
  const [draft, setDraft] = useState("");
  const [text, setText] = useState("");
  const [limit, setLimit] = useState<number>(EVENT_LIMITS[0]);
  const q = useQuery(securityEventsQuery(hostId, { kind, q: text, limit }, range));
  const submit = (e?: FormEvent) => {
    e?.preventDefault();
    setText(draft.trim());
  };
  return (
    <Section title={t("security.host.events")} description={t("security.host.eventsHint")}>
      <div className="flex flex-wrap items-end gap-3">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-kind`}>{t("security.findings.kind")}</Label>
          <NativeSelect id={`${id}-kind`} value={kind} onChange={(e) => setKind(e.target.value)}>
            <option value="">{t("common.all")}</option>
            {EVENT_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`security.host.kinds.${k}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
        <form role="search" onSubmit={submit} className="flex w-full flex-col gap-1.5 sm:w-80">
          <Label htmlFor={`${id}-q`}>{t("security.host.search")}</Label>
          <Input id={`${id}-q`} type="search" maxLength={200} placeholder={t("security.host.searchPlaceholder")} value={draft} onChange={(e) => setDraft(e.target.value)} onBlur={() => submit()} />
        </form>
      </div>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.events.length === 0 ? (
        <EmptyState>{t("security.host.noEvents")}</EmptyState>
      ) : (
        <>
          <Table mobile="stack" data-testid="sensor-events">
            <TableHeader>
              <TableRow>
                <TableHead>{t("security.host.time")}</TableHead>
                <TableHead>{t("security.findings.kind")}</TableHead>
                <TableHead>{t("security.host.what")}</TableHead>
                <TableHead>{t("security.host.user")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {q.data.events.map((e) => (
                <EventRow key={e.id} event={e} />
              ))}
            </TableBody>
          </Table>
          {q.data.has_more &&
            (limit < EVENT_LIMITS[1] ? (
              <Button type="button" variant="outline" size="sm" className="w-fit" disabled={q.isFetching} onClick={() => setLimit(EVENT_LIMITS[1])}>
                {t("security.host.showMore", { count: EVENT_LIMITS[1] })}
              </Button>
            ) : (
              <p className="text-xs text-muted-foreground">{t("security.host.moreExist", { count: EVENT_LIMITS[1] })}</p>
            ))}
        </>
      )}
    </Section>
  );
}

/** A host without the sensor: what it would add, and how to get it there. */
function NoSensor({ linux, hostName }: { linux: boolean; hostName?: string }) {
  const { t } = useTranslation();
  return (
    <Section title={t("security.host.sensor")}>
      <div className="flex flex-col items-start gap-2 text-sm" data-testid="host-no-sensor">
        <p>{t("security.host.noSensor")}</p>
        <p className="text-muted-foreground">{linux ? t("security.host.noSensorHint") : t("security.host.noSensorLinux")}</p>
        {linux && (
          <div className="flex flex-wrap items-center gap-3">
            <Link to="/add-data/$" params={{ _splat: "security/sensor" }} search={{ hostName }} className={buttonVariants({ size: "sm" })}>
              {t("security.host.installSensor")}
            </Link>
            <SensorDocsLink />
          </div>
        )}
      </div>
    </Section>
  );
}

export function HostSecurity({ hostId, hostName, linux = true, range }: { hostId: string; hostName?: string; linux?: boolean; range: RangeSpec }) {
  const q = useQuery(securitySensorQuery(hostId));
  // An older server has no sensors at all, which is not a host without one.
  const missing = q.error instanceof ApiError && q.error.status === 404 && q.error.message !== "no such endpoint";
  return (
    <div className="flex flex-col gap-4" data-testid="host-security">
      <HostFindings hostId={hostId} />
      <HostLearning hostId={hostId} />
      {q.isPending ? (
        <LoadingState />
      ) : missing ? (
        <NoSensor linux={linux} hostName={hostName} />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <>
          <Summary sensor={q.data} />
          <HostChecks checks={q.data.checks} />
          <HostHardening checks={q.data.checks} />
          <ChangedFiles files={q.data.changed_files} />
          <HostPrograms hostId={hostId} />
          <Events hostId={hostId} range={range} />
        </>
      )}
      {missing && <HostPrograms hostId={hostId} />}
    </div>
  );
}
