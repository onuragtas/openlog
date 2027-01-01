// Log lines about logins, sudo and accounts, which are kept longer than other logs (docs/contracts/security-operations.md §12, D-185).
// The lines come from the hosts and are only ever rendered as text.
import { useQuery } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { SECURITY_LOG_PAGE, securityLogQuery } from "@/api/security";
import { Field } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { EmptyState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { useLearningHosts } from "./ExpectedForm";
import { SecurityLoadError } from "./parts";

const DAYS = [1, 7, 30, 90, 365] as const;

export function SecurityLogPage() {
  const { t } = useTranslation();
  const id = useId();
  const hosts = useLearningHosts();
  const [form, setForm] = useState({ q: "", host: "", days: 7 });
  const [opened, setOpened] = useState(() => Date.now());
  const [asked, setAsked] = useState({ q: "", host: "", days: 7 });
  const [page, setPage] = useState<{ offset: number; to?: string }>({ offset: 0 });
  const q = useQuery({
    ...securityLogQuery({ host_id: asked.host || undefined, q: asked.q || undefined, from: new Date(opened - asked.days * 86_400_000).toISOString(), ...page }),
    retry: false,
  });
  const search = (next: typeof form) => {
    setForm(next);
    setAsked({ ...next, q: next.q.trim() });
    setOpened(Date.now());
    setPage({ offset: 0 });
  };
  return (
    <div className="flex flex-col gap-3">
      <p className="max-w-prose text-sm text-muted-foreground">
        {t("security.log.intro")} {q.data && t("security.log.keep", { count: q.data.keep_days })}
      </p>
      <form
        className="grid gap-3 sm:grid-cols-[2fr_1fr_1fr_auto] sm:items-end"
        onSubmit={(e) => {
          e.preventDefault();
          search(form);
        }}
      >
        <Field id={`${id}-q`} label={t("security.log.search")}>
          <Input id={`${id}-q`} type="search" maxLength={200} placeholder={t("security.log.searchPlaceholder")} value={form.q} onChange={(e) => setForm({ ...form, q: e.target.value })} />
        </Field>
        <Field id={`${id}-host`} label={t("security.learning.columns.host")}>
          <NativeSelect id={`${id}-host`} className="w-full" value={form.host} onChange={(e) => search({ ...form, host: e.target.value })}>
            <option value="">{t("security.learning.allHosts")}</option>
            {hosts.map((h) => (
              <option key={h.id} value={h.id}>
                {h.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field id={`${id}-days`} label={t("security.log.range")}>
          <NativeSelect id={`${id}-days`} className="w-full" value={String(form.days)} onChange={(e) => search({ ...form, days: Number(e.target.value) })}>
            {DAYS.map((d) => (
              <option key={d} value={d}>
                {t("security.log.lastDays", { count: d })}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Button type="submit">{t("security.log.submit")}</Button>
      </form>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : (
        <div className="rounded-xl border bg-card">
          {q.data.lines.length === 0 ? (
            <EmptyState>{t("security.log.empty")}</EmptyState>
          ) : (
            <ul className="divide-y" data-testid="security-log">
              {q.data.lines.map((l, i) => (
                <li key={i} className="flex flex-col gap-0.5 px-4 py-2 text-sm">
                  <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                    <DateTimeText value={l.at} /> · {l.host_name || l.host_id}
                    {l.program && ` · ${l.program}`}
                  </p>
                  <p className="font-mono text-xs whitespace-pre-wrap [overflow-wrap:anywhere]">{l.text}</p>
                </li>
              ))}
            </ul>
          )}
          {(page.offset > 0 || q.data.has_more) && (
            <div className="flex gap-2 border-t p-3">
              <Button type="button" size="sm" variant="outline" disabled={page.offset === 0} onClick={() => setPage(page.offset > SECURITY_LOG_PAGE ? { ...page, offset: page.offset - SECURITY_LOG_PAGE } : { offset: 0 })}>
                {t("security.log.newer")}
              </Button>
              <Button type="button" size="sm" variant="outline" disabled={!q.data.has_more || q.isPlaceholderData} onClick={() => setPage({ offset: page.offset + q.data.lines.length, to: page.to ?? q.data.to })}>
                {t("security.log.older")}
              </Button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
