// Host page: is this machine's data proven to come from it (host-identity.md §4).
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { hostIdentityHostQuery } from "@/api/host-identity";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { hostIdentityVerdict, type HostIdentityVerdict } from "@/lib/host-identity";
import { useNow } from "@/lib/hooks";
import { HostIdentityBadge, HostIdentityDetails } from "./HostIdentityDetails";

/** Somebody has to look: another key wants to be this host, its own was taken away, or its data fails the check. */
const NEEDS_ATTENTION: readonly HostIdentityVerdict[] = ["pending", "revoked", "failing"];

/** In the heading of the host, while all is well. The details and the keys are on the fleet page. */
export function HostIdentityMark({ hostId }: { hostId: string }) {
  const { t } = useTranslation();
  const now = useNow();
  const data = useQuery({ ...hostIdentityHostQuery(hostId), throwOnError: false }).data;
  if (!data) return null;
  const verdict = hostIdentityVerdict(data.mode, data.host, now);
  // Where nothing is checked there is nothing to say.
  if (verdict === "off" || NEEDS_ATTENTION.includes(verdict)) return null;
  return (
    <Link to="/fleet" title={t(`fleet.identity.explain.${verdict}`)} data-testid="host-identity-mark">
      <Badge variant={verdict === "verified" ? "success" : "outline"}>
        {t("fleet.identity.title")}: {t(`fleet.identity.verdict.${verdict}`)}
      </Badge>
    </Link>
  );
}

/** The card, only when something about it needs attention: in the best place of the page it would otherwise say that all is well. */
export function HostIdentityPanel({ hostId, canManage }: { hostId: string; canManage: boolean }) {
  const { t } = useTranslation();
  const now = useNow();
  const data = useQuery(hostIdentityHostQuery(hostId)).data;
  if (!data) return null; // an older server, or static authentication
  const verdict = hostIdentityVerdict(data.mode, data.host, now);
  // Passwords that wait for somebody to approve the host are a decision too.
  const withheld = data.mode !== "off" && data.host?.passwords_allowed === false;
  if (!NEEDS_ATTENTION.includes(verdict) && !withheld) return null;
  return (
    <Card data-testid="host-identity-panel">
      <CardHeader>
        <CardTitle className="flex flex-wrap items-center gap-2 text-base">
          <h2>{t("fleet.identity.title")}</h2>
          <HostIdentityBadge verdict={verdict} />
        </CardTitle>
        <p className="text-xs text-muted-foreground">{t(`fleet.identity.explain.${verdict}`)}</p>
      </CardHeader>
      {data.host && verdict !== "off" && (
        <CardContent>
          <details open>
            <summary className="cursor-pointer text-xs text-muted-foreground">{t("fleet.identity.details")}</summary>
            <div className="mt-3">
              <HostIdentityDetails host={data.host} canManage={canManage} />
            </div>
          </details>
        </CardContent>
      )}
    </Card>
  );
}
