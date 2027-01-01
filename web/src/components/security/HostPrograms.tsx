// What the services and containers of one host run, and which build each is from (docs/contracts/program-origin.md, D-176). Part of the host's Security tab.
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { originProgramsQuery } from "@/api/security-origin";
import { Section } from "@/components/alerts/fields";
import { LoadingState } from "@/components/StateViews";
import { SecurityLoadError } from "./parts";
import { ProgramTable } from "./OriginPage";

export function HostPrograms({ hostId }: { hostId: string }) {
  const { t } = useTranslation();
  const q = useQuery(originProgramsQuery({ host_id: hostId, limit: 200 }));
  // An older server does not have this, which is nothing to tell on every host.
  if (q.error instanceof ApiError && q.error.status === 404) return null;
  return (
    <Section title={t("security.origin.hostTitle")} description={t("security.origin.scope")}>
      {q.isPending ? (
        <LoadingState />
      ) : q.isError ? (
        <SecurityLoadError error={q.error} onRetry={() => void q.refetch()} />
      ) : q.data.programs.length === 0 ? (
        <p className="text-sm text-muted-foreground" data-testid="host-no-programs">
          {t("security.origin.hostNone")}
        </p>
      ) : (
        <ProgramTable programs={q.data.programs} />
      )}
      <Link to="/security/origin" className="w-fit text-sm text-primary hover:underline">
        {t("security.origin.openPage")}
      </Link>
    </Section>
  );
}
