// Where addresses can be blocked, and which never are (docs/contracts/blocking.md §2 and §4, D-178). Nothing is set up at first. An API key goes in and
// never comes out again; the address of a list is shown once.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  BLOCKING_KEY,
  checkSecurityFirewall,
  createSecurityFirewall,
  createSecurityFirewallToken,
  deleteSecurityFirewall,
  revokeSecurityFirewallToken,
  securityFirewallsQuery,
  setSecurityProtected,
  updateSecurityFirewall,
  type SecurityFirewall,
  type SecurityFirewallInput,
  type SecurityFirewallKind,
  type SecurityFirewallList,
} from "@/api/blocking";
import { ApiError } from "@/api/client";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState, LoadingState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

const KINDS = ["feed", "pfsense", "cloudflare"] as const satisfies readonly SecurityFirewallKind[];
const TEXTAREA = "rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs";

export function FirewallSettings() {
  const { t } = useTranslation();
  const q = useQuery(securityFirewallsQuery());
  const [adding, setAdding] = useState<SecurityFirewallKind | null>(null);
  const [feed, setFeed] = useState<SecurityFirewall | null>(null);
  if (q.isPending) return <LoadingState />;
  // A server from before this feature.
  if (q.isError && q.error instanceof ApiError && q.error.status === 404) return null;
  if (q.isError) return <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return (
    <div className="flex flex-col gap-4" data-testid="firewall-settings">
      <Section title={t("security.firewalls.title")} description={t("security.firewalls.description")}>
        {q.data.firewalls.length === 0 && !adding && <p className="text-sm text-muted-foreground">{t("security.firewalls.none")}</p>}
        {feed?.feed_url && <FeedAddress url={feed.feed_url} onClose={() => setFeed(null)} />}
        <ul className="flex flex-col gap-3">
          {q.data.firewalls.map((f) => (
            <FirewallCard key={f.id} firewall={f} options={q.data} onToken={setFeed} />
          ))}
        </ul>
        {adding ? (
          <FirewallForm
            kind={adding}
            options={q.data}
            onCancel={() => setAdding(null)}
            onSaved={(f) => {
              setAdding(null);
              if (f.feed_url) setFeed(f);
            }}
          />
        ) : (
          q.data.firewalls.length < q.data.max_firewalls && (
            <WriteGuard>
              <div role="group" aria-label={t("security.firewalls.add")} className="flex flex-wrap gap-2">
                {KINDS.map((k) => (
                  <Button key={k} type="button" size="sm" variant="outline" onClick={() => setAdding(k)}>
                    {t(`security.firewalls.addKind.${k}`)}
                  </Button>
                ))}
              </div>
            </WriteGuard>
          )
        )}
      </Section>
      <ProtectedForm key={q.data.protected.join()} list={q.data.protected} />
    </div>
  );
}

function FeedAddress({ url, onClose }: { url: string; onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <div role="status" className="flex flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm" data-testid="feed-address">
      <p>{t("security.firewalls.feedOnce")}</p>
      <code className="rounded bg-muted p-2 text-xs [overflow-wrap:anywhere]">{url}</code>
      <p className="text-xs text-muted-foreground">{t("security.firewalls.feedOptions")}</p>
      <div>
        <Button type="button" size="sm" variant="outline" onClick={onClose}>
          {t("common.close")}
        </Button>
      </div>
    </div>
  );
}

function FirewallCard({ firewall: f, options, onToken }: { firewall: SecurityFirewall; options: SecurityFirewallList; onToken: (f: SecurityFirewall) => void }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [left, setLeft] = useState<string[] | null>(null);
  const refresh = () => void queryClient.invalidateQueries({ queryKey: BLOCKING_KEY });
  const check = useMutation({ mutationFn: () => checkSecurityFirewall(f.id) });
  const token = useMutation({ mutationFn: () => createSecurityFirewallToken(f.id), onSuccess: onToken, onSettled: refresh, gcTime: 0 });
  const revoke = useMutation({ mutationFn: () => revokeSecurityFirewallToken(f.id), onSettled: refresh });
  const inUse = f.active + f.removing > 0;
  const remove = useMutation({
    mutationFn: () => deleteSecurityFirewall(f.id, inUse),
    onSuccess: (addresses) => (addresses.length > 0 ? setLeft(addresses) : refresh()),
  });
  if (left) {
    return (
      <li role="alert" className="flex flex-col gap-2 rounded-lg border border-warning/60 bg-warning/10 p-3 text-sm" data-testid="left-behind">
        <p>{t("security.firewalls.leftBehind", { name: f.name })}</p>
        <code className="text-xs [overflow-wrap:anywhere]">{left.join(", ")}</code>
        <div>
          <Button type="button" size="sm" variant="outline" onClick={refresh}>
            {t("common.close")}
          </Button>
        </div>
      </li>
    );
  }
  return (
    <li className="flex flex-col gap-2 rounded-lg border p-3" data-testid="firewall">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium [overflow-wrap:anywhere]">{f.name}</span>
        <Badge variant="muted">{t(`security.blocking.kinds.${f.kind}`)}</Badge>
        {!f.enabled && <Badge variant="muted">{t("security.firewalls.off")}</Badge>}
        {f.failing_since && <Badge variant="warning">{t("security.firewalls.failing")}</Badge>}
      </div>
      <div className="flex flex-col gap-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
        {f.kind === "pfsense" && <p>{`${f.url} · ${f.alias}`}</p>}
        {f.kind === "cloudflare" && <p>{`$${f.list} · ${f.account_id}`}</p>}
        {f.kind === "feed" && (
          <p data-testid="last-fetch">
            {f.last_fetch_at ? (
              <>
                {t("security.firewalls.lastFetch", { address: f.last_fetch_address })} <DateTimeText value={f.last_fetch_at} relative />
              </>
            ) : (
              t("security.firewalls.neverFetched")
            )}
            <span className="block">{t("security.firewalls.nextFetch")}</span>
          </p>
        )}
        {f.kind === "feed" && !f.token_set && <p className="text-warning-text">{t("security.firewalls.noAddress")}</p>}
        {f.kind !== "feed" && f.last_ok_at && (
          <p>
            {t("security.firewalls.lastOk")} <DateTimeText value={f.last_ok_at} relative />
          </p>
        )}
        <p>{t("security.firewalls.counts", { active: f.active, removing: f.removing })}</p>
      </div>
      {f.last_error && (
        <p role="alert" className="text-sm text-warning-text [overflow-wrap:anywhere]">
          {f.last_error}
        </p>
      )}
      {f.key_unreadable && (
        <p role="alert" className="text-sm text-destructive-text">
          {t("security.firewalls.keyUnreadable")}
        </p>
      )}
      <WriteGuard block>
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" size="sm" variant="outline" aria-expanded={editing} onClick={() => setEditing(!editing)}>
            {t("security.firewalls.edit")}
          </Button>
          {f.kind === "feed" ? (
            <>
              <ConfirmAction label={t("security.firewalls.newAddress")} confirmLabel={t("security.firewalls.confirmNewAddress")} pending={token.isPending} onConfirm={() => token.mutate()} />
              {f.token_set && <ConfirmAction label={t("security.firewalls.revoke")} confirmLabel={t("security.firewalls.confirmRevoke")} destructive pending={revoke.isPending} onConfirm={() => revoke.mutate()} />}
            </>
          ) : (
            <Button type="button" size="sm" variant="outline" disabled={check.isPending} onClick={() => check.mutate()}>
              {t("security.firewalls.check")}
            </Button>
          )}
          <ConfirmAction label={t("security.firewalls.remove")} confirmLabel={inUse ? t("security.firewalls.confirmRemoveInUse") : t("security.firewalls.confirmRemove")} destructive pending={remove.isPending} onConfirm={() => remove.mutate()} />
        </div>
      </WriteGuard>
      {check.data && (
        <p role="status" className={check.data.ok ? "text-sm text-success-text" : "text-sm text-warning-text [overflow-wrap:anywhere]"}>
          {check.data.ok ? t("security.firewalls.checkOk") : check.data.error}
        </p>
      )}
      <FormError error={check.error ?? token.error ?? revoke.error ?? remove.error} />
      {editing && <FirewallForm kind={f.kind} firewall={f} options={options} onCancel={() => setEditing(false)} onSaved={() => setEditing(false)} />}
    </li>
  );
}

function FirewallForm({ kind, firewall: f, options, onSaved, onCancel }: { kind: SecurityFirewallKind; firewall?: SecurityFirewall; options: SecurityFirewallList; onSaved: (f: SecurityFirewall) => void; onCancel: () => void }) {
  const { t, i18n } = useTranslation();
  const guide = `https://github.com/onuragtas/openlog/blob/master/docs/${i18n.resolvedLanguage === "tr" ? "tr/" : ""}operations/blocking.md`;
  const id = useId();
  const queryClient = useQueryClient();
  const [v, setV] = useState({
    name: f?.name ?? "",
    enabled: f?.enabled ?? true,
    url: f?.url ?? "",
    alias: f?.alias ?? "openlog_block",
    ca_certificate: f?.ca_certificate ?? "",
    account_id: f?.account_id ?? "",
    list: f?.list ?? "openlog_block",
    fetch_minutes: String(f?.fetch_minutes || 60),
    api_key: "",
  });
  const set = (patch: Partial<typeof v>) => setV({ ...v, ...patch });
  const save = useMutation({
    mutationFn: (input: SecurityFirewallInput) => (f ? updateSecurityFirewall(f.id, input) : createSecurityFirewall(input)),
    onSuccess: (next) => {
      void queryClient.invalidateQueries({ queryKey: BLOCKING_KEY });
      onSaved(next);
    },
    gcTime: 0, // the variables hold the key
  });
  const keyField = (
    <Field id={`${id}-key`} label={kind === "cloudflare" ? t("security.firewalls.token") : t("security.firewalls.key")} hint={t(`security.firewalls.keyHint.${kind === "cloudflare" ? "cloudflare" : "pfsense"}`)}>
      <Input id={`${id}-key`} type="password" autoComplete="new-password" required={!f} disabled={!options.secrets_configured} value={v.api_key} placeholder={f ? t("security.firewalls.keyStored") : ""} onChange={(e) => set({ api_key: e.target.value })} />
      {!options.secrets_configured && <p className="text-xs text-warning-text">{t("security.scanner.options.noSecretsKey")}</p>}
    </Field>
  );
  return (
    <form
      className="flex flex-col gap-4 rounded-lg border bg-muted/30 p-3"
      aria-label={t(`security.firewalls.addKind.${kind}`)}
      data-testid="firewall-form"
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({
          kind,
          name: v.name.trim(),
          enabled: v.enabled,
          fetch_minutes: Number(v.fetch_minutes),
          ...(kind === "feed" ? {} : { api_key: v.api_key.trim() }),
          ...(kind === "pfsense" ? { url: v.url.trim(), alias: v.alias.trim(), ca_certificate: v.ca_certificate.trim() } : {}),
          ...(kind === "cloudflare" ? { account_id: v.account_id.trim(), list: v.list.trim() } : {}),
        });
      }}
    >
      <p className="text-sm text-muted-foreground">
        {t(`security.firewalls.about.${kind}`)}{" "}
        <a href={guide} target="_blank" rel="noreferrer" className="text-primary underline underline-offset-2">
          {t("security.firewalls.guide")}
        </a>
      </p>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field id={`${id}-name`} label={t("security.firewalls.name")}>
          <Input id={`${id}-name`} required maxLength={100} value={v.name} onChange={(e) => set({ name: e.target.value })} />
        </Field>
        {kind === "feed" && (
          <Field id={`${id}-fetch`} label={t("security.firewalls.fetchMinutes")} hint={t("security.firewalls.fetchMinutesHint")}>
            <Input id={`${id}-fetch`} type="number" required min={1} max={1440} value={v.fetch_minutes} onChange={(e) => set({ fetch_minutes: e.target.value })} />
          </Field>
        )}
        {kind === "pfsense" && (
          <>
            <Field id={`${id}-url`} label={t("security.firewalls.url")}>
              <Input id={`${id}-url`} type="url" required placeholder="https://fw.example.com" value={v.url} onChange={(e) => set({ url: e.target.value })} />
            </Field>
            <Field id={`${id}-alias`} label={t("security.firewalls.alias")} hint={t("security.firewalls.aliasHint")}>
              <Input id={`${id}-alias`} required maxLength={31} className="font-mono" value={v.alias} onChange={(e) => set({ alias: e.target.value })} />
            </Field>
            {keyField}
            <Field id={`${id}-ca`} label={t("security.firewalls.ca")} hint={t("security.firewalls.caHint")} className="sm:col-span-2">
              <textarea id={`${id}-ca`} rows={4} className={TEXTAREA} spellCheck={false} placeholder="-----BEGIN CERTIFICATE-----" value={v.ca_certificate} onChange={(e) => set({ ca_certificate: e.target.value })} />
            </Field>
          </>
        )}
        {kind === "cloudflare" && (
          <>
            <Field id={`${id}-account`} label={t("security.firewalls.account")}>
              <Input id={`${id}-account`} required className="font-mono" value={v.account_id} onChange={(e) => set({ account_id: e.target.value })} />
            </Field>
            <Field id={`${id}-list`} label={t("security.firewalls.list")} hint={t("security.firewalls.listHint")}>
              <Input id={`${id}-list`} required className="font-mono" value={v.list} onChange={(e) => set({ list: e.target.value })} />
            </Field>
            {keyField}
          </>
        )}
      </div>
      {f && (
        <label className="flex items-start gap-2 text-sm">
          <input type="checkbox" className="mt-1" checked={v.enabled} onChange={(e) => set({ enabled: e.target.checked })} />
          <span>
            {t("security.firewalls.enabled")}
            <span className="block text-xs text-muted-foreground">{t("security.firewalls.enabledHint")}</span>
          </span>
        </label>
      )}
      <FormError error={save.error} />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" size="sm" disabled={save.isPending || (kind !== "feed" && !f && !options.secrets_configured)}>
          {t("security.firewalls.save")}
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={onCancel}>
          {t("common.cancel")}
        </Button>
      </div>
    </form>
  );
}

function ProtectedForm({ list }: { list: string[] }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [text, setText] = useState(list.join("\n"));
  const save = useMutation({
    mutationFn: () => setSecurityProtected(text.split(/[\s,]+/).filter(Boolean)),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: BLOCKING_KEY }),
  });
  return (
    <Section title={t("security.firewalls.protected")} description={t("security.firewalls.protectedHint")}>
      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate();
        }}
      >
        <Field id={`${id}-list`} label={t("security.firewalls.protectedLabel")}>
          <textarea id={`${id}-list`} rows={4} className={TEXTAREA} spellCheck={false} value={text} onChange={(e) => setText(e.target.value)} />
        </Field>
        <div className="flex flex-wrap items-center gap-3">
          <WriteGuard>
            <Button type="submit" size="sm" disabled={save.isPending}>
              {t("security.firewalls.save")}
            </Button>
          </WriteGuard>
          <FormError error={save.error} />
          {save.isSuccess && (
            <p role="status" className="text-sm text-success-text">
              {t("security.settings.saved")}
            </p>
          )}
        </div>
      </form>
    </Section>
  );
}
