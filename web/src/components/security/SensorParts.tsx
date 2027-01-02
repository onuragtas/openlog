// What the list of sensors and the host page both show of a security sensor (docs/contracts/security-sensor.md, D-163). Reasons and
// versions come from the host, so they are only ever rendered as text.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ExternalLink } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { forgetSecuritySensor, resetSecuritySensorBaseline, SECURITY_LISTS_KEY, type SecuritySensor } from "@/api/security";
import { FormError } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { formatDateTime } from "@/lib/format";
import { useNow } from "@/lib/hooks";
import { timeOf } from "@/lib/list";
import { learningUntil, sensorDocsUrl, sensorProblem, udpLearningUntil } from "@/lib/security-sensor";
import { OutsideText, SecurityWrite } from "./parts";

export function SensorDocsLink() {
  const { t, i18n } = useTranslation();
  return (
    <a href={sensorDocsUrl(i18n.resolvedLanguage ?? "en")} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 font-medium text-primary hover:underline">
      {t("security.sensors.docs")}
      <ExternalLink className="size-3.5" aria-hidden="true" />
    </a>
  );
}

/** The state, and for a degraded sensor what it does not do. */
export function SensorState({ sensor }: { sensor: SecuritySensor }) {
  const { t } = useTranslation();
  const problem = sensorProblem(sensor);
  const variant = sensor.state === "ok" ? "success" : sensor.state === "silent" ? "destructive" : sensor.state === "degraded" ? "warning" : "muted";
  return (
    <>
      <Badge variant={variant} title={sensor.state === "silent" ? t("security.sensors.silentHint") : undefined}>
        {translateOptional(`security.sensors.states.${sensor.state}`, sensor.state)}
      </Badge>
      {problem && <OutsideText className="text-xs text-muted-foreground">{problem}</OutsideText>}
    </>
  );
}

/** What is worth knowing now: still learning, events that were lost, events that wait on the host. */
export function SensorNotes({ sensor }: { sensor: SecuritySensor }) {
  const { t, i18n } = useTranslation();
  const now = useNow();
  const learning = learningUntil(sensor, now);
  const udp = udpLearningUntil(sensor, now);
  const udpGap = sensor.connections ? sensor.udp_reason : undefined;
  if (!learning && !udp && !udpGap && sensor.lost <= 0 && sensor.queue_events <= 0) return null;
  return (
    <ul className="flex flex-col gap-0.5 text-xs">
      {learning && <li>{t("security.sensors.learning", { when: formatDateTime(timeOf(learning) ?? 0, i18n.resolvedLanguage ?? "en") })}</li>}
      {udp && <li>{t("security.sensors.learningUDP", { when: formatDateTime(timeOf(udp) ?? 0, i18n.resolvedLanguage ?? "en") })}</li>}
      {udpGap && <li className="[overflow-wrap:anywhere]">{t("security.sensors.udpGap", { reason: udpGap })}</li>}
      {sensor.lost > 0 && <li className="text-destructive-text">{t("security.sensors.lost", { count: sensor.lost })}</li>}
      {sensor.queue_events > 0 && <li>{t("security.sensors.queue", { count: sensor.queue_events })}</li>}
    </ul>
  );
}

/** Both changes are about the whole host, so each one says what it does before it is confirmed. */
export function SensorActions({ hostId }: { hostId: string }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [asked, setAsked] = useState<"baseline" | "remove" | null>(null);
  const act = useMutation({
    mutationFn: (what: "baseline" | "remove") => (what === "remove" ? forgetSecuritySensor(hostId) : resetSecuritySensorBaseline(hostId)),
    onSettled: () => {
      setAsked(null);
      void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
  });
  return (
    <SecurityWrite>
      <div className="flex max-w-96 flex-col items-start gap-2 whitespace-normal">
        {asked === null ? (
          <div className="flex flex-wrap gap-2">
            <Button type="button" size="sm" variant="outline" disabled={act.isPending} onClick={() => setAsked("baseline")}>
              {t("security.sensors.baseline")}
            </Button>
            <Button type="button" size="sm" variant="outline" disabled={act.isPending} onClick={() => setAsked("remove")}>
              {t("security.sensors.remove")}
            </Button>
          </div>
        ) : (
          <div role="group" aria-label={t(`security.sensors.${asked}`)} className="flex flex-col items-start gap-2 rounded-lg border bg-muted/50 p-3">
            <p className="text-sm">{t(`security.sensors.${asked}Hint`)}</p>
            <div className="flex flex-wrap gap-2">
              <Button type="button" size="sm" variant={asked === "remove" ? "destructive" : "default"} autoFocus disabled={act.isPending} onClick={() => act.mutate(asked)}>
                {t(`security.sensors.${asked}Confirm`)}
              </Button>
              <Button type="button" size="sm" variant="ghost" onClick={() => setAsked(null)}>
                {t("common.cancel")}
              </Button>
            </div>
          </div>
        )}
        {act.isSuccess && act.variables === "baseline" && asked === null && (
          <p role="status" className="text-xs">
            {t("security.sensors.baselineDone")}
          </p>
        )}
        <FormError error={act.error} />
      </div>
    </SecurityWrite>
  );
}
