// One host's key, the other keys that signed for it and the requests that failed a check, with the decisions an admin can
// take (host-identity.md §4). Host names, ids and addresses come from the machines: they are rendered as text only.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { decideHostKey, forgetHostIdentity, type HostIdentityDecision, type HostIdentityHost } from "@/api/host-identity";
import { ConfirmButton } from "@/components/settings/ConfirmButton";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { translateOptional } from "@/i18n/dynamic";
import { groupFingerprint, type HostIdentityVerdict } from "@/lib/host-identity";

const TONE: Record<HostIdentityVerdict, "default" | "secondary" | "outline" | "destructive" | "warning"> = {
  verified: "default",
  waiting: "secondary",
  pending: "warning",
  failing: "warning",
  revoked: "destructive",
  none: "outline",
  off: "outline",
};

export function HostIdentityBadge({ verdict }: { verdict: HostIdentityVerdict }) {
  const { t } = useTranslation();
  return <Badge variant={TONE[verdict]}>{t(`fleet.identity.verdict.${verdict}`)}</Badge>;
}

export function Fingerprint({ value }: { value: string }) {
  return (
    <code className="font-mono text-[11px] break-words" data-testid="fingerprint">
      {groupFingerprint(value)}
    </code>
  );
}

export function HostIdentityDetails({ host, canManage }: { host: HostIdentityHost; canManage: boolean }) {
  const { t } = useTranslation();
  const qc = useQueryClient();
  const onSettled = () => void qc.invalidateQueries({ queryKey: ["host-identity"] });
  const decide = useMutation({
    mutationFn: (v: { decision: HostIdentityDecision; fingerprint: string }) => decideHostKey(host.host_id, v.decision, v.fingerprint),
    onSettled,
  });
  const forget = useMutation({ mutationFn: () => forgetHostIdentity(host.host_id), onSettled });
  const busy = decide.isPending || forget.isPending;

  return (
    <div className="flex min-w-0 flex-col gap-3 text-sm">
      <dl className="grid grid-cols-1 gap-x-6 gap-y-2 text-xs sm:grid-cols-[auto_1fr]">
        <dt className="text-muted-foreground">{t("fleet.identity.key")}</dt>
        <dd className="min-w-0">
          <Fingerprint value={host.fingerprint} />
        </dd>
        <dt className="text-muted-foreground">{t("fleet.identity.bound")}</dt>
        <dd>
          <DateTimeText value={host.enrolled_at} />
          {" · "}
          {host.approved_at ? t("fleet.identity.approvedBy", { email: host.approved_by_email ?? "–" }) : t("fleet.identity.firstUse")}
          {host.enrolled_from && ` · ${host.enrolled_from}`}
        </dd>
        <dt className="text-muted-foreground">{t("fleet.identity.lastVerified")}</dt>
        <dd>
          <DateTimeText value={host.last_verified_at} relative />
        </dd>
        {host.status === "active" && host.passwords_allowed !== undefined && (
          <>
            <dt className="text-muted-foreground">{t("fleet.identity.passwords")}</dt>
            <dd data-testid="host-identity-passwords">{t(host.passwords_allowed ? "fleet.identity.passwordsSent" : "fleet.identity.passwordsWithheld")}</dd>
          </>
        )}
        {host.revoked_at && (
          <>
            <dt className="text-muted-foreground">{t("fleet.identity.revokedAt")}</dt>
            <dd>
              <DateTimeText value={host.revoked_at} />
            </dd>
          </>
        )}
      </dl>

      {host.other_keys.length > 0 && (
        <section className="flex flex-col gap-2">
          <h4 className="text-xs font-semibold">{t("fleet.identity.otherKeys")}</h4>
          {host.other_keys.some((k) => k.status === "pending") && <p className="text-xs text-muted-foreground">{t("fleet.identity.otherKeysHint")}</p>}
          <ul className="flex flex-col gap-2">
            {host.other_keys.map((k) => (
              <li key={k.fingerprint} className="flex flex-col gap-1.5 rounded-md border p-2 text-xs" data-testid="host-identity-other-key">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant={k.status === "pending" ? "warning" : "outline"}>{translateOptional(`fleet.identity.keyStatus.${k.status}`, k.status)}</Badge>
                  <Fingerprint value={k.fingerprint} />
                </div>
                <p className="text-muted-foreground">
                  {t("fleet.identity.requests", { count: k.requests })}
                  {" · "}
                  <DateTimeText value={k.last_seen_at} relative />
                  {k.last_address && ` · ${k.last_address}`}
                </p>
                {canManage && (
                  <div className="flex flex-wrap gap-2">
                    <ConfirmButton
                      label={t("fleet.identity.approve")}
                      confirmLabel={t("fleet.identity.approveConfirm")}
                      pending={busy}
                      onConfirm={() => decide.mutate({ decision: "approve", fingerprint: k.fingerprint })}
                    />
                    {k.status === "pending" && (
                      <ConfirmButton
                        label={t("fleet.identity.reject")}
                        confirmLabel={t("fleet.identity.rejectConfirm")}
                        pending={busy}
                        onConfirm={() => decide.mutate({ decision: "reject", fingerprint: k.fingerprint })}
                      />
                    )}
                  </div>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}

      {host.failures.length > 0 && (
        <section className="flex flex-col gap-1">
          <h4 className="text-xs font-semibold">{t("fleet.identity.failures")}</h4>
          <ul className="flex flex-col gap-1 text-xs">
            {host.failures.map((f) => (
              <li key={f.reason} data-testid="host-identity-failure">
                {translateOptional(`fleet.identity.reason.${f.reason}`, f.reason)}
                <span className="text-muted-foreground">
                  {" · "}
                  {t("fleet.identity.requests", { count: f.requests })}
                  {" · "}
                  <DateTimeText value={f.last_at} relative />
                  {f.last_address && ` · ${f.last_address}`}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}

      <FormError error={decide.error ?? forget.error} />
      {canManage && (
        <div className="flex flex-wrap gap-2">
          {host.status === "active" && host.passwords_allowed === false && (
            <ConfirmButton
              label={t("fleet.identity.approveHost")}
              confirmLabel={t("fleet.identity.approveConfirm")}
              pending={busy}
              onConfirm={() => decide.mutate({ decision: "approve", fingerprint: host.fingerprint })}
            />
          )}
          {host.status === "active" && (
            <ConfirmButton
              label={t("fleet.identity.revoke")}
              confirmLabel={t("fleet.identity.revokeConfirm")}
              pending={busy}
              onConfirm={() => decide.mutate({ decision: "revoke", fingerprint: host.fingerprint })}
            />
          )}
          <ConfirmButton label={t("fleet.identity.forget")} confirmLabel={t("fleet.identity.forgetConfirm")} pending={busy} onConfirm={() => forget.mutate()} />
        </div>
      )}
    </div>
  );
}
