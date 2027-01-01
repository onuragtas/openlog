// Fleet page: the organization's host identity mode, how many hosts are in which state and the hosts that need a decision.
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { hostIdentitiesQuery, hostIdentityOverviewQuery, setHostIdentityMode, type HostIdentityMode, type HostIdentityState } from "@/api/host-identity";
import { ConfirmButton } from "@/components/settings/ConfirmButton";
import { FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { hostIdentityVerdict } from "@/lib/host-identity";
import { useNow } from "@/lib/hooks";
import { HostIdentityBadge, HostIdentityDetails } from "./HostIdentityDetails";

const MODES: HostIdentityMode[] = ["off", "observe", "enforce"];
const STATES: (HostIdentityState | "")[] = ["pending", "unapproved", "failing", "revoked", ""];

export function HostIdentitySection({ canManage }: { canManage: boolean }) {
  const { t } = useTranslation();
  const id = useId();
  const now = useNow();
  const qc = useQueryClient();
  const [draft, setDraft] = useState<HostIdentityMode | null>(null);
  const [state, setState] = useState<HostIdentityState | "">("pending");
  const [q, setQ] = useState("");
  const overview = useQuery(hostIdentityOverviewQuery());
  const hosts = useInfiniteQuery({ ...hostIdentitiesQuery(state, q.trim()), enabled: !!overview.data });
  const save = useMutation({
    mutationFn: setHostIdentityMode,
    onSuccess: (o) => {
      qc.setQueryData(hostIdentityOverviewQuery().queryKey, o);
      setDraft(null);
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: ["host-identity"] }),
  });
  if (!overview.data) return null; // an older server, or static authentication
  const { mode, counts } = overview.data;
  const next = draft ?? mode;
  // What enforce would refuse today, before it does.
  const risky = next === "enforce" && mode !== "enforce" && counts.failing + counts.pending > 0;
  const rows = hosts.data?.pages.flatMap((p) => p.hosts) ?? [];

  return (
    <Card data-testid="host-identity-section">
      <CardHeader>
        <CardTitle className="text-base">
          <h2>{t("fleet.identity.title")}</h2>
        </CardTitle>
        <p className="text-xs text-muted-foreground">{t("fleet.identity.description")}</p>
      </CardHeader>
      <CardContent className="flex flex-col gap-4 text-sm">
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-end gap-2">
            <div className="flex min-w-0 flex-col gap-1">
              <Label htmlFor={`${id}-mode`} className="text-xs">
                {t("fleet.identity.mode")}
              </Label>
              <NativeSelect id={`${id}-mode`} value={next} disabled={!canManage || save.isPending} onChange={(e) => setDraft(e.target.value as HostIdentityMode)}>
                {MODES.map((m) => (
                  <option key={m} value={m}>
                    {t(`fleet.identity.modes.${m}`)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            {canManage && next !== mode && (
              <ConfirmButton key={next} label={t("fleet.identity.saveMode")} confirmLabel={t(`fleet.identity.saveModeConfirm.${next}`)} pending={save.isPending} onConfirm={() => save.mutate(next)} />
            )}
          </div>
          <p className="text-xs text-muted-foreground">{t(`fleet.identity.modeHelp.${next}`)}</p>
          {risky && (
            <p role="status" className="rounded-md border border-warning/40 bg-warning/10 p-2 text-xs">
              {t("fleet.identity.enforceWarning", { failing: counts.failing, pending: counts.pending })}
            </p>
          )}
          <FormError error={save.error} />
        </div>

        <dl className="flex flex-wrap gap-x-6 gap-y-2 text-xs">
          {(["active", "pending", "unapproved", "failing", "revoked", "unenrolled"] as const)
            // An older server does not count the hosts that get no passwords.
            .filter((k) => counts[k] !== undefined)
            .map((k) => (
            <div key={k} title={t(`fleet.identity.countHelp.${k}`)}>
              <dt className="text-muted-foreground">{t(`fleet.identity.counts.${k}`)}</dt>
              <dd className="text-base font-semibold tabular-nums" data-testid={`host-identity-count-${k}`}>
                {counts[k]}
              </dd>
            </div>
          ))}
        </dl>

        <div className="flex flex-wrap items-end gap-2">
          <div className="flex min-w-0 flex-col gap-1">
            <Label htmlFor={`${id}-state`} className="text-xs">
              {t("fleet.identity.show")}
            </Label>
            <NativeSelect id={`${id}-state`} value={state} onChange={(e) => setState(e.target.value as HostIdentityState | "")}>
              {STATES.map((s) => (
                <option key={s} value={s}>
                  {t(`fleet.identity.states.${s || "all"}`)}
                </option>
              ))}
            </NativeSelect>
          </div>
          <Input type="search" className="max-w-xs" value={q} aria-label={t("fleet.identity.search")} placeholder={t("fleet.identity.search")} onChange={(e) => setQ(e.target.value)} />
        </div>

        {hosts.isPending ? (
          <LoadingState />
        ) : hosts.isError ? (
          <ErrorState error={hosts.error} onRetry={() => void hosts.refetch()} />
        ) : rows.length === 0 ? (
          <EmptyState>{t(state === "pending" ? "fleet.identity.emptyPending" : "fleet.identity.empty")}</EmptyState>
        ) : (
          <ul className="flex flex-col gap-2">
            {rows.map((h) => (
              <li key={h.host_id} className="rounded-md border p-3" data-testid="host-identity-row">
                <details open={state === "pending"}>
                  <summary className="cursor-pointer">
                    <span className="inline-flex max-w-[95%] flex-wrap items-center gap-2 align-top">
                      <span className="font-medium break-all">{h.host_name || h.host_id}</span>
                      <HostIdentityBadge verdict={hostIdentityVerdict(mode, h, now)} />
                      {h.host_name && <span className="font-mono text-[11px] break-all text-muted-foreground">{h.host_id}</span>}
                    </span>
                  </summary>
                  <div className="mt-3 flex flex-col gap-2">
                    {/* Not in the summary: a link inside a control is one a keyboard cannot tell apart from it. */}
                    <Link to="/hosts/$hostId" params={{ hostId: h.host_id }} className="w-fit text-xs text-primary hover:underline">
                      {t("hosts.open", { name: h.host_name || h.host_id })}
                    </Link>
                    <HostIdentityDetails host={h} canManage={canManage} />
                  </div>
                </details>
              </li>
            ))}
          </ul>
        )}
        {hosts.hasNextPage && (
          <Button type="button" variant="outline" size="sm" className="self-start" disabled={hosts.isFetchingNextPage} onClick={() => void hosts.fetchNextPage()}>
            {t("fleet.identity.more")}
          </Button>
        )}
      </CardContent>
    </Card>
  );
}
