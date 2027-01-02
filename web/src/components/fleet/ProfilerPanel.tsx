// The whole-host profiler of a host (ebpf-profiler.md §8, D-191): its version, and why it is older than the infra agent that keeps it current.
import { useTranslation } from "react-i18next";
import type { FleetHostProfiler } from "@/api/fleet";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

export function ProfilerPanel({ profiler: p, agentVersion }: { profiler: FleetHostProfiler; agentVersion: string }) {
  const { t } = useTranslation();
  const failed = p.update?.state === "failed" || p.update?.state === "rolled_back" ? p.update : null;
  return (
    <Card data-testid="profiler-panel">
      <CardHeader>
        <CardTitle className="text-base">{t("fleet.profiler.title")}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-2 text-sm">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-mono text-xs">{p.version ?? t("fleet.profiler.versionUnknown")}</span>
          <Badge variant={p.active ? "default" : "warning"}>{t(p.active ? "fleet.profiler.running" : "fleet.profiler.notRunning")}</Badge>
          {p.behind && <Badge variant="warning">{t("fleet.profiler.behind", { version: agentVersion })}</Badge>}
        </div>
        {p.detail && <p className="text-xs [overflow-wrap:anywhere] text-muted-foreground">{p.detail}</p>}
        {failed && (
          <p className="text-xs [overflow-wrap:anywhere] text-destructive-text">
            {t(failed.state === "failed" ? "fleet.profiler.failed" : "fleet.profiler.rolledBack", { version: failed.version })} {failed.error !== p.detail && failed.error}
          </p>
        )}
        {p.behind && !p.detail && !failed && <p className="text-xs text-muted-foreground">{t("fleet.profiler.soon")}</p>}
      </CardContent>
    </Card>
  );
}
