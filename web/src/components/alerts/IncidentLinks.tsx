// Where an incident leads: what it happened on, and what else was going on there at that moment.
import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { AlertIncident } from "@/api/alerts";
import { Button } from "@/components/ui/button";
import { incidentRanges } from "@/lib/incidents";

export function IncidentLinks({ incident: inc }: { incident: AlertIncident }) {
  const { t } = useTranslation();
  const [now] = useState(() => Date.now());
  const host = inc.labels["host.id"];
  const service = inc.labels["service.name"];
  if (!host && !service && !inc.change) return null;
  const { around, before } = incidentRanges(inc, now);
  const arrow = <ArrowRight className="size-3.5" aria-hidden="true" />;
  return (
    <div className="flex flex-wrap gap-2" data-testid="incident-links">
      {inc.change && (
        <Button asChild size="sm">
          <Link to="/anomalies/$anomalyId" params={{ anomalyId: inc.change.anomaly_id }}>
            {t("alerts.incident.whatChanged")}
            {arrow}
          </Link>
        </Button>
      )}
      {host && (
        <Button asChild variant="outline" size="sm">
          <Link to="/hosts/$hostId" params={{ hostId: host }} search={around}>
            {t("alerts.incident.openHost")}
            {arrow}
          </Link>
        </Button>
      )}
      {service && (
        <Button asChild variant="outline" size="sm">
          <Link to="/apm/services/$service" params={{ service }} search={{ ...around, ns: inc.labels["service.namespace"] || undefined, env: inc.labels["environment"] || undefined } as never}>
            {t("alerts.incident.openService")}
            {arrow}
          </Link>
        </Button>
      )}
      <Button asChild variant="outline" size="sm">
        <Link to="/logs" search={{ ...around, ...(host ? { host } : service ? { service } : {}) } as never}>
          {t("alerts.incident.logsThen")}
          {arrow}
        </Link>
      </Button>
      {host && (
        <Button asChild variant="outline" size="sm">
          <Link to="/hosts/$hostId" params={{ hostId: host }} search={{ ...before, tab: "changes" as const }}>
            {t("alerts.incident.changesThen")}
            {arrow}
          </Link>
        </Button>
      )}
    </div>
  );
}
