// Host page: is this machine's data proven to come from it (host-identity.md §4).
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { hostIdentityHostQuery } from "@/api/host-identity";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { hostIdentityVerdict } from "@/lib/host-identity";
import { useNow } from "@/lib/hooks";
import { HostIdentityBadge, HostIdentityDetails } from "./HostIdentityDetails";

export function HostIdentityPanel({ hostId, canManage }: { hostId: string; canManage: boolean }) {
  const { t } = useTranslation();
  const now = useNow();
  const data = useQuery(hostIdentityHostQuery(hostId)).data;
  if (!data) return null; // an older server, or static authentication
  const verdict = hostIdentityVerdict(data.mode, data.host, now);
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
          <details open={verdict !== "verified"}>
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
