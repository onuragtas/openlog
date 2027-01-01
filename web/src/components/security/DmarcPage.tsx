// Who sends e-mail in the name of the organization's domains, from the DMARC reports of the receivers (docs/contracts/dmarc.md, D-176). Names and
// addresses come from reports that strangers write: they are only ever rendered as text.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import {
  allowDmarcSource,
  deleteDmarcSource,
  dmarcDomainQuery,
  dmarcQuery,
  readDmarcMailbox,
  updateDmarc,
  uploadDmarcReport,
  type Dmarc,
  type DmarcDomain,
  type DmarcDomainDetail,
  type DmarcInput,
  type DmarcMailbox,
  type DmarcResult,
  type DmarcSource,
} from "@/api/security-origin";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { passShare } from "@/lib/dmarc";
import { formatNumber, formatPercent } from "@/lib/format";
import { OutsideText, SecurityLoadError, SecurityWrite } from "./parts";

const KEY = ["security", "dmarc"] as const;

function useRefresh() {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: KEY });
}

/** What reading a mailbox or a file found, without the parts that are zero. */
function Result({ result }: { result: DmarcResult }) {
  const { t } = useTranslation();
  const parts = (["added", "duplicate", "old", "no_report", "full", "unproven"] as const).filter((k) => k === "added" || result[k] > 0);
  return (
    <div className="flex flex-col gap-1 text-sm" data-testid="dmarc-result">
      <p>{parts.map((k) => t(`security.dmarc.result.${k}`, { count: result[k] })).join(" · ")}</p>
      {result.unproven_domains.length > 0 && (
        <p className="[overflow-wrap:anywhere]">
          {t("security.dmarc.unproven", { domains: result.unproven_domains.join(", ") })}{" "}
          <Link to="/security/scanner" className="text-primary hover:underline">
            {t("security.dmarc.prove")}
          </Link>
        </p>
      )}
    </div>
  );
}

function PolicyBadge({ domain: d }: { domain: DmarcDomain }) {
  const { t } = useTranslation();
  if (!d.policy) return <span className="text-muted-foreground">–</span>;
  return (
    <span className="inline-flex flex-wrap items-center gap-1.5">
      <Badge variant={d.policy === "reject" ? "success" : d.policy === "quarantine" ? "warning" : "muted"}>p={d.policy}</Badge>
      {d.percent < 100 && <span className="text-xs text-muted-foreground">{t("security.dmarc.percent", { percent: formatPercent(d.percent / 100) })}</span>}
    </span>
  );
}

function Domains({ dmarc }: { dmarc: Dmarc }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <Section title={t("security.dmarc.domains")} description={t("security.dmarc.domainsHint")}>
      {dmarc.domains.length === 0 ? (
        <EmptyState>
          <p>{t("security.dmarc.noDomains")}</p>
          <p className="mt-1">
            <Link to="/security/scanner" className="text-primary hover:underline">
              {t("security.dmarc.prove")}
            </Link>
          </p>
        </EmptyState>
      ) : (
        <Table mobile="stack" data-testid="dmarc-domains">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.dmarc.domain")}</TableHead>
              <TableHead>{t("security.dmarc.policy")}</TableHead>
              <TableHead className="text-right">{t("security.dmarc.messages")}</TableHead>
              <TableHead className="text-right">{t("security.dmarc.passed")}</TableHead>
              <TableHead className="text-right">{t("security.dmarc.sources")}</TableHead>
              <TableHead>{t("security.dmarc.lastReport")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {dmarc.domains.map((d) => (
              <TableRow key={d.domain} data-testid="dmarc-domain-row">
                <TableCell className="max-w-96 whitespace-normal">
                  <Link to="/security/dmarc/$domain" params={{ domain: d.domain }} className="font-medium text-primary [overflow-wrap:anywhere] hover:underline">
                    {d.domain}
                  </Link>
                  <span className="ml-2 inline-flex flex-wrap gap-1.5">
                    {d.unauthorized > 0 && <Badge variant="destructive">{t("security.dmarc.unauthorizedCount", { count: d.unauthorized })}</Badge>}
                    {d.ready_for_reject && <Badge variant="success">{t("security.dmarc.ready")}</Badge>}
                  </span>
                </TableCell>
                <TableCell label={t("security.dmarc.policy")}>
                  <PolicyBadge domain={d} />
                </TableCell>
                <TableCell label={t("security.dmarc.messages")} className="text-right tabular-nums max-md:text-left">
                  {formatNumber(d.messages, locale)}
                </TableCell>
                <TableCell label={t("security.dmarc.passed")} className="text-right tabular-nums max-md:text-left">
                  {passShare(d.passed, d.messages)}
                </TableCell>
                <TableCell label={t("security.dmarc.sources")} className="text-right tabular-nums max-md:text-left">
                  {formatNumber(d.sources, locale)}
                </TableCell>
                <TableCell label={t("security.dmarc.lastReport")}>
                  {d.to ? <DateTimeText value={d.to} relative /> : t("security.dmarc.noReports")}
                  {d.to && !d.current && <span className="text-muted-foreground"> · {t("security.dmarc.notCurrent")}</span>}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Section>
  );
}

function MailboxStatus({ mailbox: m }: { mailbox: DmarcMailbox }) {
  const { t } = useTranslation();
  const refresh = useRefresh();
  const read = useMutation({ mutationFn: readDmarcMailbox, onSettled: refresh });
  return (
    <div className="flex flex-col gap-2 rounded-lg border p-3 text-sm" data-testid="dmarc-mailbox">
      <p className="flex flex-wrap items-center gap-2">
        <Badge variant={m.last_error ? "destructive" : m.last_ok_at ? "success" : "muted"}>{t(m.last_error ? "security.dmarc.state.failed" : m.last_ok_at ? "security.dmarc.state.ok" : "security.dmarc.state.waiting")}</Badge>
        <span className="font-mono text-xs [overflow-wrap:anywhere]">
          {m.username} @ {m.host} / {m.folder}
        </span>
        {m.last_read_at && (
          <span className="text-muted-foreground">
            {t("security.dmarc.lastRead")} <DateTimeText value={m.last_read_at} relative />
          </span>
        )}
      </p>
      {m.last_error && <OutsideText className="text-destructive-text">{m.last_error}</OutsideText>}
      {m.last_result.mails > 0 && <Result result={m.last_result} />}
      <SecurityWrite>
        <span className="flex flex-wrap gap-2">
          <Button type="button" size="sm" variant="outline" disabled={read.isPending} onClick={() => read.mutate(false)}>
            {t("security.dmarc.readNow")}
          </Button>
          <ConfirmAction label={t("security.dmarc.readAgain")} confirmLabel={t("security.dmarc.readAgainConfirm")} pending={read.isPending} onConfirm={() => read.mutate(true)} />
        </span>
      </SecurityWrite>
      {read.isSuccess && (
        <p role="status" className="text-muted-foreground">
          {t("security.dmarc.readRequested")}
        </p>
      )}
      <FormError error={read.error} />
    </div>
  );
}

function SettingsForm({ dmarc }: { dmarc: Dmarc }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const box = dmarc.mailbox;
  const [form, setForm] = useState({ host: box?.host ?? "", username: box?.username ?? "", folder: box?.folder ?? "INBOX", password: "", min: String(dmarc.min_messages) });
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));
  const save = useMutation({
    mutationFn: (input: DmarcInput) => updateDmarc(input),
    onSuccess: (next) => {
      queryClient.setQueryData(dmarcQuery().queryKey, next);
      setForm({ host: next.mailbox?.host ?? "", username: next.mailbox?.username ?? "", folder: next.mailbox?.folder ?? "INBOX", password: "", min: String(next.min_messages) });
    },
  });
  const host = form.host.trim();
  const sameAccount = !!box?.password_set && !box.password_unreadable && box.host === host.toLowerCase() && box.username === form.username.trim();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate({
      min_messages: Number(form.min),
      mailbox: host ? { host, username: form.username.trim(), folder: form.folder.trim() || "INBOX", ...(form.password ? { password: form.password } : {}) } : null,
    });
  };
  return (
    <form className="flex flex-col gap-4" data-testid="dmarc-settings" onSubmit={submit} onChange={() => save.isSuccess && save.reset()}>
      {!dmarc.secrets_configured && (
        <p role="note" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2 text-sm">
          {t("security.dmarc.noSecretsKey")}
        </p>
      )}
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-host`} label={t("security.dmarc.form.host")} hint={t("security.dmarc.form.hostHint")}>
          <Input id={`${id}-host`} maxLength={253} autoCapitalize="off" spellCheck={false} placeholder="imap.example.com" value={form.host} onChange={(e) => set({ host: e.target.value })} />
        </Field>
        <Field id={`${id}-user`} label={t("security.dmarc.form.username")}>
          <Input id={`${id}-user`} required={!!host} maxLength={320} autoCapitalize="off" autoComplete="off" spellCheck={false} placeholder="dmarc@example.com" value={form.username} onChange={(e) => set({ username: e.target.value })} />
        </Field>
        <Field id={`${id}-password`} label={t("security.dmarc.form.password")} hint={t(sameAccount ? "security.dmarc.form.passwordKept" : "security.dmarc.form.passwordHint")}>
          <Input id={`${id}-password`} type="password" required={!!host && !sameAccount} maxLength={500} autoComplete="new-password" value={form.password} onChange={(e) => set({ password: e.target.value })} />
        </Field>
        <Field id={`${id}-folder`} label={t("security.dmarc.form.folder")}>
          <Input id={`${id}-folder`} maxLength={200} spellCheck={false} value={form.folder} onChange={(e) => set({ folder: e.target.value })} />
        </Field>
        <Field id={`${id}-min`} label={t("security.dmarc.form.min")} hint={t("security.dmarc.form.minHint")}>
          <Input id={`${id}-min`} type="number" inputMode="numeric" required min={1} max={1_000_000} step={1} value={form.min} onChange={(e) => set({ min: e.target.value })} />
        </Field>
      </div>
      <FormError error={save.error} />
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" disabled={save.isPending}>
          {t("security.settings.save")}
        </Button>
        {box && <ConfirmAction label={t("security.dmarc.form.remove")} confirmLabel={t("security.dmarc.form.removeConfirm")} destructive pending={save.isPending} onConfirm={() => save.mutate({ min_messages: dmarc.min_messages, mailbox: null })} />}
        {save.isSuccess && (
          <span role="status" className="text-sm text-muted-foreground">
            {t("security.dmarc.form.saved")}
          </span>
        )}
      </div>
    </form>
  );
}

function Upload() {
  const { t } = useTranslation();
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const refresh = useRefresh();
  const upload = useMutation({
    mutationFn: uploadDmarcReport,
    onSettled: () => {
      if (input.current) input.current.value = "";
      refresh();
    },
  });
  return (
    <div className="flex flex-col gap-2">
      <Field id={`${id}-file`} label={t("security.dmarc.upload")} hint={t("security.dmarc.uploadHint")}>
        <Input
          ref={input}
          id={`${id}-file`}
          type="file"
          accept=".xml,.gz,.zip,.eml"
          disabled={upload.isPending}
          onChange={(e) => {
            const file = e.target.files?.[0];
            if (file) upload.mutate(file);
          }}
        />
      </Field>
      <FormError error={upload.error} />
      {upload.data && <Result result={upload.data} />}
    </div>
  );
}

export function DmarcPage() {
  const { t } = useTranslation();
  const q = useQuery(dmarcQuery());
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{t("security.dmarc.intro")}</p>
      <Domains dmarc={q.data} />
      <Section title={t("security.dmarc.mailbox")} description={t("security.dmarc.mailboxHint")}>
        {q.data.mailbox && <MailboxStatus mailbox={q.data.mailbox} />}
        <SecurityWrite block>
          <SettingsForm dmarc={q.data} />
        </SecurityWrite>
      </Section>
      <SecurityWrite block>
        <Section title={t("security.dmarc.byHand")}>
          <Upload />
        </Section>
      </SecurityWrite>
    </div>
  );
}

function SourceState({ source: s }: { source: DmarcSource }) {
  const { t } = useTranslation();
  if (s.unauthorized) return <Badge variant="destructive">{t("security.dmarc.sourceState.unauthorized")}</Badge>;
  if (s.allowed) return <Badge variant="outline">{t("security.dmarc.sourceState.allowed")}</Badge>;
  if (s.passed === s.messages) return <Badge variant="success">{t("security.dmarc.sourceState.passes")}</Badge>;
  return <Badge variant={s.passed > 0 ? "warning" : "muted"}>{t(s.passed > 0 ? "security.dmarc.sourceState.partly" : "security.dmarc.sourceState.fails")}</Badge>;
}

function Sources({ detail, onAllow }: { detail: DmarcDomainDetail; onAllow: (address: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  return (
    <Section title={t("security.dmarc.sources")} description={t("security.dmarc.sourcesHint")}>
      {detail.sources.length === 0 ? (
        <EmptyState>{t("security.dmarc.noReports")}</EmptyState>
      ) : (
        <Table mobile="stack" data-testid="dmarc-sources">
          <TableHeader>
            <TableRow>
              <TableHead>{t("security.dmarc.address")}</TableHead>
              <TableHead>{t("security.dmarc.stateColumn")}</TableHead>
              <TableHead className="text-right">{t("security.dmarc.messages")}</TableHead>
              <TableHead className="text-right">SPF</TableHead>
              <TableHead className="text-right">DKIM</TableHead>
              <TableHead className="text-right">{t("security.dmarc.passed")}</TableHead>
              <TableHead>{t("security.dmarc.lastSeen")}</TableHead>
              <TableHead>
                <span className="sr-only">{t("security.actions.label")}</span>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {detail.sources.map((s) => (
              <TableRow key={s.address} data-testid="dmarc-source-row">
                <TableCell className="max-w-96 whitespace-normal">
                  <span className="font-mono text-xs [overflow-wrap:anywhere]">{s.address}</span>
                  {(s.name || s.owner) && <span className="block text-xs text-muted-foreground [overflow-wrap:anywhere]">{[s.name, s.owner].filter(Boolean).join(" · ")}</span>}
                </TableCell>
                <TableCell className="max-md:w-auto">
                  <SourceState source={s} />
                </TableCell>
                <TableCell label={t("security.dmarc.messages")} className="text-right tabular-nums max-md:text-left">
                  {formatNumber(s.messages, locale)}
                </TableCell>
                <TableCell label="SPF" className="text-right tabular-nums max-md:text-left">
                  {passShare(s.spf_passed, s.messages)}
                </TableCell>
                <TableCell label="DKIM" className="text-right tabular-nums max-md:text-left">
                  {passShare(s.dkim_passed, s.messages)}
                </TableCell>
                <TableCell label={t("security.dmarc.passed")} className="text-right tabular-nums max-md:text-left">
                  {passShare(s.passed, s.messages)}
                </TableCell>
                <TableCell label={t("security.dmarc.lastSeen")}>
                  <DateTimeText value={s.last_seen_at} relative />
                </TableCell>
                <TableCell>
                  {!s.allowed && s.passed < s.messages && (
                    <SecurityWrite>
                      <Button type="button" variant="outline" size="sm" onClick={() => onAllow(s.address)}>
                        {t("security.dmarc.allow")}
                      </Button>
                    </SecurityWrite>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      {detail.domain.sources > detail.sources.length && <p className="text-xs text-muted-foreground">{t("security.dmarc.moreSources", { shown: detail.sources.length, count: detail.domain.sources })}</p>}
    </Section>
  );
}

export function DmarcDomainPage({ domain }: { domain: string }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const q = useQuery(dmarcDomainQuery(domain));
  const [form, setForm] = useState({ network: "", note: "" });
  const field = useRef<HTMLInputElement>(null);
  const refresh = useRefresh();
  const allow = useMutation({
    mutationFn: (f: typeof form) => allowDmarcSource(domain, f.network.trim(), f.note.trim()),
    onSuccess: (next) => {
      queryClient.setQueryData(dmarcDomainQuery(domain).queryKey, next);
      setForm({ network: "", note: "" });
      refresh();
    },
  });
  const remove = useMutation({ mutationFn: deleteDmarcSource, onSettled: refresh });
  if (q.isPending) return <LoadingState />;
  if (q.isError) return <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />;
  const d = q.data.domain;
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="text-lg font-semibold [overflow-wrap:anywhere]">{d.domain}</h2>
        <PolicyBadge domain={d} />
        {d.ready_for_reject && <Badge variant="success">{t("security.dmarc.ready")}</Badge>}
      </div>
      {d.reports > 0 && (
        <p className="text-sm text-muted-foreground">
          {t("security.dmarc.summary", { count: d.reports, reporters: d.reporters })} <DateTimeText value={d.from!} /> – <DateTimeText value={d.to!} />
          {!d.current && <> · {t("security.dmarc.notCurrent")}</>}
        </p>
      )}
      <Sources
        detail={q.data}
        onAllow={(address) => {
          setForm((f) => ({ ...f, network: address }));
          field.current?.focus();
        }}
      />
      <Section title={t("security.dmarc.allowed")} description={t("security.dmarc.allowedHint")}>
        {q.data.allowed.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("security.dmarc.noAllowed")}</p>
        ) : (
          <ul className="flex flex-col gap-2 text-sm" data-testid="dmarc-allowed">
            {q.data.allowed.map((a) => (
              <li key={a.id} className="flex flex-wrap items-center gap-2">
                <span className="font-mono text-xs">{a.network}</span>
                {a.note && <OutsideText>{a.note}</OutsideText>}
                <span className="text-muted-foreground [overflow-wrap:anywhere]">
                  {a.created_by_email || t("security.exceptions.deletedOwner")} · <DateTimeText value={a.created_at} relative />
                </span>
                <SecurityWrite>
                  <ConfirmAction label={t("security.outbound.delete")} confirmLabel={t("security.dmarc.confirmDelete")} destructive pending={remove.isPending} onConfirm={() => remove.mutate(a.id)} />
                </SecurityWrite>
              </li>
            ))}
          </ul>
        )}
        <FormError error={remove.error} />
        <SecurityWrite block>
          <form
            className="grid items-start gap-3 sm:grid-cols-[1fr_1fr_auto]"
            data-testid="dmarc-allow"
            onSubmit={(e) => {
              e.preventDefault();
              allow.mutate(form);
            }}
          >
            <Field id={`${id}-network`} label={t("security.dmarc.network")} hint={t("security.dmarc.networkHint")}>
              <Input ref={field} id={`${id}-network`} required spellCheck={false} autoCapitalize="off" className="font-mono" placeholder="192.0.2.0/24" value={form.network} onChange={(e) => setForm((f) => ({ ...f, network: e.target.value }))} />
            </Field>
            <Field id={`${id}-note`} label={t("security.outbound.columns.note")}>
              <Input id={`${id}-note`} maxLength={500} value={form.note} onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))} />
            </Field>
            <Button type="submit" className="w-fit sm:mt-[1.375rem]" disabled={allow.isPending}>
              {t("security.dmarc.allow")}
            </Button>
          </form>
          <FormError error={allow.error} />
        </SecurityWrite>
      </Section>
    </div>
  );
}
