// What was known about a finding when it opened, and what is known about the addresses in it (docs/contracts/security.md §12 and §13, D-174). Names of
// networks and hosts come from whoever owns the address: plain text, like everything else here.
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { SecurityAddress, SecurityFindingDetail } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { parseApiTime } from "@/components/settings/time";
import { Badge } from "@/components/ui/badge";
import { translateOptional } from "@/i18n/dynamic";
import { formatDateTime, formatNumber } from "@/lib/format";
import { addressOwner, CONTEXT_KEYS } from "@/lib/security";

const MONO = new Set(["process", "command_line", "parent", "process_chain", "directory", "file", "sha256", "remote_address", "login_address", "login_other_addresses"]);

export function FindingContext({ context }: { context: SecurityFindingDetail["context"] }) {
  const { t, i18n } = useTranslation();
  const known = context ?? {};
  // Keys of a newer server are shown by their own name, after those this one has words for.
  const keys = [...CONTEXT_KEYS.filter((k) => known[k]), ...Object.keys(known).filter((k) => !(CONTEXT_KEYS as readonly string[]).includes(k)).sort()];
  if (keys.length === 0) return null;
  const text = (key: string): ReactNode => {
    const v = known[key]!;
    if (key === "login_at" && !Number.isNaN(parseApiTime(v))) return formatDateTime(parseApiTime(v), i18n.resolvedLanguage ?? "en");
    if (key === "container" && v === "yes") return t("security.context.someContainer");
    return v;
  };
  return (
    <Section title={t("security.context.title")} description={t("security.context.hint")}>
      <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4" data-testid="finding-context">
        {keys.map((k) => (
          <div key={k} className={k === "command_line" ? "min-w-0 sm:col-span-2 lg:col-span-4" : "min-w-0"}>
            <dt className="text-xs text-muted-foreground">{translateOptional(`security.context.keys.${k}`, k)}</dt>
            <dd className={`text-sm [overflow-wrap:anywhere] ${MONO.has(k) ? "font-mono text-xs leading-5" : ""}`}>{text(k)}</dd>
          </div>
        ))}
      </dl>
    </Section>
  );
}

export function FindingAddresses({ addresses, onOpenHost }: { addresses: SecurityAddress[] | undefined; onOpenHost: (hostId: string) => void }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  if (!addresses?.length) return null;
  return (
    <Section title={t("security.addresses.title")} description={t("security.addresses.hint")}>
      <ul className="flex flex-col gap-3" data-testid="finding-addresses">
        {addresses.map((a) => (
          <li key={a.address} className="flex min-w-0 flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-mono text-sm [overflow-wrap:anywhere]">{a.address}</span>
              {a.lists.map((l) => (
                <Badge key={l.list} variant={l.kind === "tor" ? "warning" : "destructive"}>
                  {translateOptional(`security.addresses.kinds.${l.kind}`, l.kind)}: {translateOptional(`security.addresses.lists.${l.list}`, l.list)}
                </Badge>
              ))}
              {a.scanner && <Badge variant="secondary">{t("security.addresses.scanner")}</Badge>}
              {!a.public && <Badge variant="muted">{t("security.addresses.notPublic")}</Badge>}
            </div>
            {a.host && (
              <p className="text-sm">
                {t("security.addresses.ownHost")}{" "}
                <button type="button" className="text-left text-primary underline underline-offset-2 [overflow-wrap:anywhere]" onClick={() => onOpenHost(a.host!.id)}>
                  {a.host.name || a.host.id}
                </button>
              </p>
            )}
            {addressOwner(a) && <p className="text-sm [overflow-wrap:anywhere]">{addressOwner(a)}</p>}
            {a.report && (
              <p className="text-sm">
                {t("security.addresses.report", { score: a.report.score, reports: formatNumber(a.report.reports, locale) })}
                {a.report.last_reported_at && (
                  <>
                    {" · "}
                    {t("security.addresses.lastReported")} <DateTimeText value={a.report.last_reported_at} />
                  </>
                )}
                {a.report.usage_type && ` · ${a.report.usage_type}`}
              </p>
            )}
            {a.public && !addressOwner(a) && !a.report && a.lists.length === 0 && !a.host && <p className="text-sm text-muted-foreground">{t("security.addresses.nothing")}</p>}
          </li>
        ))}
      </ul>
    </Section>
  );
}
