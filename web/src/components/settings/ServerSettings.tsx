import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
  backupRunning,
  installationQuery,
  patchInstallation,
  runBackup,
  testBackup,
  testHeartbeat,
  type InstallationPatch,
  type InstallationSettings,
  type InstallationSource,
} from "@/api/installation";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { formatBytes } from "@/lib/format";
import { BackupEncryption } from "./BackupEncryption";
import { DateTimeText, FormError, SettingsSection } from "./common";

/** Settings → Server: what belongs to the installation and not to an organization. */
export function ServerSettings() {
  const q = useQuery(installationQuery());
  if (q.isPending) return <LoadingState />;
  if (!q.data) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-6">
      <HeartbeatSection data={q.data} />
      <SignupSection data={q.data} />
      <NoticesSection data={q.data} />
      <BackupSection data={q.data} />
      <UpdaterSection data={q.data} />
    </div>
  );
}

/** Each section saves only its own settings, so one that is refused does not hold back the others. */
function useSave(onSaved?: () => void) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: InstallationPatch) => patchInstallation(body),
    onSuccess: (next) => {
      qc.setQueryData(installationQuery().queryKey, next);
      onSaved?.();
    },
  });
}

/** Says that a value is set on the server, where it wins over the console. */
function FixedNote({ source, name }: { source: InstallationSource; name: string }) {
  const { t } = useTranslation();
  if (source !== "environment") return null;
  return <p className="text-xs text-muted-foreground">{t("server.fixed", { name })}</p>;
}

function Field({ label, help, children }: { label: string; help?: ReactNode; children: (id: string) => ReactNode }) {
  const id = useId();
  return (
    <div className="flex max-w-xl flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      {children(id)}
      {help && <div className="text-xs text-muted-foreground">{help}</div>}
    </div>
  );
}

function Saved({ show }: { show: boolean }) {
  const { t } = useTranslation();
  return show ? (
    <span role="status" className="text-sm text-success-text">
      {t("server.saved")}
    </span>
  ) : null;
}

function HeartbeatSection({ data }: { data: InstallationSettings }) {
  const { t } = useTranslation();
  const h = data.heartbeat;
  const [url, setUrl] = useState("");
  const save = useSave(() => setUrl(""));
  const test = useMutation({ mutationFn: testHeartbeat });
  const fixed = h.source === "environment";
  return (
    <SettingsSection title={t("server.heartbeat.title")} description={t("server.heartbeat.description")}>
      <div className="flex flex-wrap items-center gap-2 text-sm" data-testid="heartbeat-status">
        {h.set ? (
          <>
            <Badge variant={h.error || h.problem ? "destructive" : "success"}>{t(h.error || h.problem ? "server.heartbeat.failing" : "server.heartbeat.on")}</Badge>
            <span className="font-mono">{h.host}</span>
            <span className="text-muted-foreground">
              {t("server.heartbeat.last")} <DateTimeText value={h.last_success_at} relative />
            </span>
          </>
        ) : (
          <Badge variant="muted">{t("server.heartbeat.off")}</Badge>
        )}
      </div>
      {h.problem && <p className="text-sm text-destructive-text">{t("server.heartbeat.problem", { reason: h.problem })}</p>}
      {h.set && h.error && <p className="text-sm text-destructive-text">{h.error}</p>}
      {fixed ? (
        <FixedNote source={h.source} name="OPENLOG_HEARTBEAT_URL" />
      ) : (
        <form
          className="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate({ heartbeat_url: url.trim() });
          }}
        >
          <Field label={t("server.heartbeat.url")} help={t(h.set ? "server.heartbeat.urlReplace" : "server.heartbeat.urlHelp")}>
            {(id) => (
              <Input
                id={id}
                type="password"
                autoComplete="off"
                placeholder="https://hc-ping.com/…"
                value={url}
                disabled={!data.secrets_available}
                onChange={(e) => setUrl(e.target.value)}
              />
            )}
          </Field>
          {!data.secrets_available && <p className="text-sm text-warning-text">{t("server.noSecretsKey")}</p>}
          <div className="flex flex-wrap items-center gap-2">
            <Button type="submit" size="sm" disabled={save.isPending || url.trim() === ""}>
              {t("server.save")}
            </Button>
            {h.set && (
              <Button type="button" size="sm" variant="ghost" disabled={save.isPending} onClick={() => save.mutate({ heartbeat_url: "" })}>
                {t("server.remove")}
              </Button>
            )}
            <Saved show={save.isSuccess && url === ""} />
          </div>
          <FormError error={save.error} />
        </form>
      )}
      {h.set && (
        <div className="flex flex-wrap items-center gap-2 border-t pt-3">
          <Button type="button" size="sm" variant="outline" disabled={test.isPending} onClick={() => test.mutate()}>
            {t("server.heartbeat.test")}
          </Button>
          {test.data && (
            <span role="status" className={test.data.ok ? "text-sm text-success-text" : "text-sm text-destructive-text"}>
              {test.data.ok ? t("server.heartbeat.testOk") : test.data.error}
              {test.data.ok && test.data.problem && ` ${t("server.heartbeat.testHeldBack")}`}
            </span>
          )}
          <FormError error={test.error} />
        </div>
      )}
    </SettingsSection>
  );
}

function SignupSection({ data }: { data: InstallationSettings }) {
  const { t } = useTranslation();
  const { open, allowed } = data.signup;
  const [confirming, setConfirming] = useState(false);
  const save = useSave(() => setConfirming(false));
  return (
    <SettingsSection title={t("server.signup.title")} description={t("server.signup.description")}>
      <div data-testid="signup-status">
        <Badge variant={open ? "warning" : "muted"}>{t(open ? "server.signup.open" : "server.signup.closed")}</Badge>
      </div>
      {!allowed ? (
        <p className="text-sm text-muted-foreground">{t("server.signup.notAllowed")}</p>
      ) : open ? (
        <div>
          <Button type="button" size="sm" disabled={save.isPending} onClick={() => save.mutate({ signup_open: false })}>
            {t("server.signup.close")}
          </Button>
        </div>
      ) : confirming ? (
        <div role="group" aria-label={t("server.signup.confirmTitle")} className="flex flex-col gap-3 rounded-lg border p-3">
          <p className="text-sm font-medium">{t("server.signup.confirmTitle")}</p>
          <p className="text-sm text-muted-foreground">{t("server.signup.confirmBody")}</p>
          <span className="flex flex-wrap gap-2">
            <Button type="button" size="sm" disabled={save.isPending} onClick={() => save.mutate({ signup_open: true })}>
              {t("server.signup.confirm")}
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={() => setConfirming(false)}>
              {t("common.cancel")}
            </Button>
          </span>
        </div>
      ) : (
        <div>
          <Button type="button" size="sm" variant="outline" onClick={() => setConfirming(true)}>
            {t("server.signup.reopen")}
          </Button>
        </div>
      )}
      <p className="text-xs text-muted-foreground">{t("server.signup.note")}</p>
      <FormError error={save.error} />
    </SettingsSection>
  );
}

function NoticesSection({ data }: { data: InstallationSettings }) {
  const { t } = useTranslation();
  const n = data.notices;
  const [ids, setIds] = useState<string[]>(n.channel_ids);
  const save = useSave();
  const toggle = (id: string, on: boolean) => setIds((cur) => (on ? [...cur, id] : cur.filter((c) => c !== id)));
  return (
    <SettingsSection title={t("server.notices.title")} description={t("server.notices.description")}>
      <p className="text-sm" data-testid="notices-target">
        {n.organization_name === "" ? t("server.notices.nobody") : n.here ? t("server.notices.here") : t("server.notices.elsewhere", { name: n.organization_name })}
      </p>
      {n.channels.length === 0 ? (
        <p className="text-sm text-warning-text">
          {t("server.notices.noChannels")}{" "}
          <Link to="/alerts/channels" className="underline underline-offset-2">
            {t("server.notices.openChannels")}
          </Link>
        </p>
      ) : (
        <form
          className="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate({ notices: { channel_ids: ids } });
          }}
        >
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-1 text-sm font-medium">{t("server.notices.channels")}</legend>
            {n.channels.map((c) => (
              <label key={c.id} className="flex items-center gap-2 text-sm">
                <input type="checkbox" className="size-4 accent-primary" checked={ids.includes(c.id)} onChange={(e) => toggle(c.id, e.target.checked)} />
                {c.name} <span className="text-xs text-muted-foreground">{c.type}</span>
                {!c.enabled && <Badge variant="muted">{t("server.notices.disabled")}</Badge>}
              </label>
            ))}
          </fieldset>
          <p className="text-xs text-muted-foreground">{t("server.notices.none")}</p>
          <div className="flex items-center gap-2">
            <Button type="submit" size="sm" disabled={save.isPending}>
              {t(n.here ? "server.save" : "server.notices.takeOver")}
            </Button>
            <Saved show={save.isSuccess} />
          </div>
          <FormError error={save.error} />
        </form>
      )}
      <p className="text-sm">
        <Link to="/settings/storage" className="underline underline-offset-2">
          {t("server.notices.levels")}
        </Link>
      </p>
    </SettingsSection>
  );
}

function BackupSection({ data }: { data: InstallationSettings }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const b = data.backup;
  const src = b.sources;
  const [enabled, setEnabled] = useState(b.enabled);
  const [at, setAt] = useState(b.at);
  const [keep, setKeep] = useState(String(b.keep_days));
  const [copy, setCopy] = useState(b.s3 !== null);
  const [s3, setS3] = useState({ url: b.s3?.url ?? "", region: b.s3?.region ?? "", key: b.s3?.access_key_id ?? "", secret: "" });
  const save = useSave(() => setS3((cur) => ({ ...cur, secret: "" })));
  const [testing, setTesting] = useState(b.restore_test?.enabled ?? true);
  const [logs, setLogs] = useState(b.security_logs?.enabled ?? false);
  const refresh = () => qc.invalidateQueries({ queryKey: installationQuery().queryKey });
  const run = useMutation({ mutationFn: runBackup, onSuccess: refresh });
  const test = useMutation({ mutationFn: testBackup, onSuccess: refresh });
  const fixed = (s: InstallationSource) => s === "environment";
  // The server asks for the secret again when the address or the access key changes; saying it here saves a round trip.
  const secretNeeded = s3.key !== "" && !(b.s3?.secret_set && b.s3.url === s3.url.trim() && b.s3.access_key_id === s3.key.trim());
  const running = backupRunning(b.last_request);

  function submit() {
    const body: NonNullable<InstallationPatch["backup"]> = {};
    if (!fixed(src.enabled)) body.enabled = enabled;
    if (!fixed(src.at)) body.at = at;
    if (!fixed(src.keep_days)) body.keep_days = Number(keep);
    if (!fixed(src.s3)) {
      const target = { url: s3.url.trim(), region: s3.region.trim(), access_key_id: s3.key.trim() };
      if (!copy) body.s3 = null;
      else body.s3 = s3.secret ? { ...target, secret_access_key: s3.secret } : target;
    }
    if (b.restore_test && !fixed(src.restore_test ?? "default")) body.restore_test = testing;
    if (b.security_logs && !fixed(src.security_logs ?? "default")) body.security_logs = copy && logs;
    save.mutate({ backup: body });
  }

  return (
    <SettingsSection title={t("server.backup.title")} description={t("server.backup.description")}>
      <dl className="grid grid-cols-1 gap-x-6 gap-y-2 text-sm sm:grid-cols-[12rem_1fr]" data-testid="backup-status">
        <dt className="text-muted-foreground">{t("server.backup.last")}</dt>
        <dd>
          <DateTimeText value={b.last_success_at} relative />
          {b.last_file && (
            <span className="ml-2 font-mono text-xs break-all text-muted-foreground">
              {b.last_file} · {formatBytes(b.size_bytes)}
            </span>
          )}
        </dd>
        {b.s3 && (
          <>
            <dt className="text-muted-foreground">{t("server.backup.lastCopy")}</dt>
            <dd>
              <DateTimeText value={b.copy_last_success_at} relative />
            </dd>
          </>
        )}
        {b.restore_test?.enabled && (
          <>
            <dt className="text-muted-foreground">{t("server.backup.lastTest")}</dt>
            <dd>
              <DateTimeText value={b.restore_test.last_success_at} relative />
              {b.restore_test.last_success_at && (
                <span className="ml-2 text-xs text-muted-foreground">{t("server.backup.testResult", { tables: b.restore_test.tables, rows: b.restore_test.rows, seconds: b.restore_test.seconds })}</span>
              )}
            </dd>
          </>
        )}
        {b.security_logs?.enabled && (
          <>
            <dt className="text-muted-foreground">{t("server.backup.lastLogs")}</dt>
            <dd>
              <DateTimeText value={b.security_logs.last_success_at} relative />
            </dd>
          </>
        )}
      </dl>
      {b.restore_test?.warning ? (
        <p role="alert" className="text-sm text-destructive-text">
          {b.restore_test.warning}
        </p>
      ) : (
        b.restore_test?.error && <p className="text-sm text-warning-text">{b.restore_test.error}</p>
      )}
      {b.security_logs?.error && <p className="text-sm text-destructive-text">{b.security_logs.error}</p>}
      {b.warning && (
        <p role="alert" className="text-sm text-destructive-text">
          {t("server.backup.old")} {b.warning}
        </p>
      )}
      {!b.warning && (b.error || b.copy_error) && <p className="text-sm text-destructive-text">{b.error || b.copy_error}</p>}
      {!b.available && <p className="text-sm text-warning-text">{t("server.backup.unavailable")}</p>}
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" className="size-4 accent-primary" checked={enabled} disabled={fixed(src.enabled)} onChange={(e) => setEnabled(e.target.checked)} />
            {t("server.backup.enabled")}
          </label>
          <FixedNote source={src.enabled} name="OPENLOG_BACKUP_ENABLED" />
        </div>
        <Field label={t("server.backup.at")} help={<FixedNote source={src.at} name="OPENLOG_BACKUP_AT" />}>
          {(id) => <Input id={id} type="time" className="w-32" required value={at} disabled={fixed(src.at)} onChange={(e) => setAt(e.target.value)} />}
        </Field>
        <Field label={t("server.backup.keep")} help={<FixedNote source={src.keep_days} name="OPENLOG_BACKUP_KEEP_DAYS" />}>
          {(id) => (
            <Input id={id} type="number" min={1} max={365} className="w-32" required value={keep} disabled={fixed(src.keep_days)} onChange={(e) => setKeep(e.target.value)} />
          )}
        </Field>
        {b.restore_test && (
          <div>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" className="size-4 accent-primary" checked={testing} disabled={fixed(src.restore_test ?? "default")} onChange={(e) => setTesting(e.target.checked)} />
              {t("server.backup.test")}
            </label>
            <p className="text-xs text-muted-foreground">{t("server.backup.testHelp")}</p>
            <FixedNote source={src.restore_test ?? "default"} name="OPENLOG_BACKUP_RESTORE_TEST" />
          </div>
        )}
        {fixed(src.s3) ? (
          <p className="text-sm">
            {t("server.backup.copyTo", { url: b.s3?.url ?? "" })} <FixedNote source={src.s3} name="OPENLOG_BACKUP_S3_URL" />
          </p>
        ) : (
          <>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" className="size-4 accent-primary" checked={copy} onChange={(e) => setCopy(e.target.checked)} />
              {t("server.backup.copy")}
            </label>
            {copy && (
              <div className="flex flex-col gap-3 border-l pl-4">
                <Field label={t("server.backup.s3Url")} help={t("server.backup.s3UrlHelp")}>
                  {(id) => (
                    <Input id={id} required placeholder="https://s3.eu-central-1.amazonaws.com/my-bucket/openlog/" value={s3.url} onChange={(e) => setS3({ ...s3, url: e.target.value })} />
                  )}
                </Field>
                <Field label={t("server.backup.s3Region")}>{(id) => <Input id={id} value={s3.region} onChange={(e) => setS3({ ...s3, region: e.target.value })} />}</Field>
                <Field label={t("server.backup.s3Key")} help={t("server.backup.s3KeyHelp")}>
                  {(id) => <Input id={id} autoComplete="off" value={s3.key} onChange={(e) => setS3({ ...s3, key: e.target.value })} />}
                </Field>
                {s3.key !== "" && (
                  <Field label={t("server.backup.s3Secret")} help={t(secretNeeded ? "server.backup.s3SecretNeeded" : "server.backup.s3SecretKept")}>
                    {(id) => (
                      <Input
                        id={id}
                        type="password"
                        autoComplete="new-password"
                        required={secretNeeded}
                        disabled={!data.secrets_available}
                        value={s3.secret}
                        onChange={(e) => setS3({ ...s3, secret: e.target.value })}
                      />
                    )}
                  </Field>
                )}
                {!data.secrets_available && <p className="text-sm text-warning-text">{t("server.noSecretsKey")}</p>}
              </div>
            )}
          </>
        )}
        {b.security_logs && copy && (
          <div>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" className="size-4 accent-primary" checked={logs} disabled={fixed(src.security_logs ?? "default")} onChange={(e) => setLogs(e.target.checked)} />
              {t("server.backup.logs")}
            </label>
            <p className="text-xs text-muted-foreground">{t("server.backup.logsHelp")}</p>
            <FixedNote source={src.security_logs ?? "default"} name="OPENLOG_BACKUP_SECURITY_LOGS" />
          </div>
        )}
        <div className="flex flex-wrap items-center gap-2">
          <Button type="submit" size="sm" disabled={save.isPending}>
            {t("server.save")}
          </Button>
          <Saved show={save.isSuccess} />
        </div>
        <FormError error={save.error} />
      </form>
      {b.recipients && <BackupEncryption backup={b} />}
      <div className="border-t pt-3 text-sm">
        <p className="font-medium">{t("server.backup.notIn")}</p>
        <ul className="list-disc pl-5 text-muted-foreground">
          <li>{t("server.backup.notInTelemetry")}</li>
          {(b.recipients ?? []).length === 0 && <li>{t("server.backup.envNotIn")}</li>}
          <li>{t("server.backup.notInFiles")}</li>
        </ul>
      </div>
      <div className="flex flex-col gap-2 border-t pt-3">
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" size="sm" variant="outline" disabled={!b.available || running || run.isPending} onClick={() => run.mutate()}>
            {t(running ? "server.backup.running" : "server.backup.run")}
          </Button>
          {b.can_encrypt && (
            <Button type="button" size="sm" variant="outline" disabled={!b.available || running || test.isPending} onClick={() => test.mutate()}>
              {t("server.backup.testNow")}
            </Button>
          )}
          {b.last_request && !running && (
            <span role="status" className={b.last_request.state === "done" ? "text-sm break-all" : "text-sm break-all text-destructive-text"}>
              {t(b.last_request.state === "done" ? "server.backup.requestDone" : "server.backup.requestFailed")} {b.last_request.message}{" "}
              <DateTimeText value={b.last_request.finished_at ?? b.last_request.requested_at} relative />
            </span>
          )}
        </div>
        <FormError error={run.error ?? test.error} />
      </div>
    </SettingsSection>
  );
}

function UpdaterSection({ data }: { data: InstallationSettings }) {
  const { t } = useTranslation();
  const u = data.updater;
  const [interval, setInterval] = useState(u?.interval_source === "console" ? u.interval : "");
  const [windowSpec, setWindowSpec] = useState(u?.maintenance_window ?? "");
  const save = useSave();
  if (!u) {
    return (
      <SettingsSection title={t("server.updater.title")}>
        <p className="text-sm text-muted-foreground">{t("server.updater.none")}</p>
      </SettingsSection>
    );
  }
  const intervalFixed = u.interval_source === "environment";
  const windowFixed = u.maintenance_window_source === "environment";
  return (
    <SettingsSection title={t("server.updater.title")} description={t("server.updater.description")}>
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          const body: NonNullable<InstallationPatch["updater"]> = {};
          if (!intervalFixed) body.interval = interval.trim();
          if (!windowFixed) body.maintenance_window = windowSpec.trim();
          save.mutate({ updater: body });
        }}
      >
        <Field
          label={t("server.updater.interval")}
          help={intervalFixed ? <FixedNote source={u.interval_source} name="OPENLOG_UPDATER_INTERVAL" /> : t("server.updater.intervalHelp")}
        >
          {(id) => (
            <Input id={id} className="w-32" placeholder="1h" value={intervalFixed ? u.interval : interval} disabled={intervalFixed} onChange={(e) => setInterval(e.target.value)} />
          )}
        </Field>
        <Field
          label={t("server.updater.window")}
          help={windowFixed ? <FixedNote source={u.maintenance_window_source} name="OPENLOG_UPDATER_MAINTENANCE_WINDOW" /> : t("server.updater.windowHelp")}
        >
          {(id) => <Input id={id} placeholder="sat,sun 02:00-05:00" value={windowSpec} disabled={windowFixed} onChange={(e) => setWindowSpec(e.target.value)} />}
        </Field>
        {!(intervalFixed && windowFixed) && (
          <div className="flex items-center gap-2">
            <Button type="submit" size="sm" disabled={save.isPending}>
              {t("server.save")}
            </Button>
            <Saved show={save.isSuccess} />
          </div>
        )}
        <FormError error={save.error} />
      </form>
    </SettingsSection>
  );
}
