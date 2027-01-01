// What the host looked like when its sensor saw something critical (docs/contracts/security-sensor.md §11, D-186). Written by a machine that may be in somebody else's hands:
// plain text, like everything a host sends. Most findings have none, and then there is nothing here.
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { securityEvidenceQuery } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { DateTimeText } from "@/components/settings/common";
import { translateOptional } from "@/i18n/dynamic";

export function HostEvidence({ findingId }: { findingId: string }) {
  const { t } = useTranslation();
  const q = useQuery(securityEvidenceQuery(findingId));
  if (!q.data?.packages.length) return null;
  return (
    <Section title={t("security.evidence.title")} description={t("security.evidence.hint")}>
      <div className="flex flex-col gap-4" data-testid="host-evidence">
        {q.data.packages.map((p) => (
          <div key={`${p.at}-${p.trigger}`} className="flex min-w-0 flex-col gap-2">
            <p className="text-sm [overflow-wrap:anywhere]">
              <DateTimeText value={p.at} /> · {translateOptional(`security.evidence.triggers.${p.trigger}`, p.trigger)}
              {p.program && <span className="font-mono text-xs"> {p.program}</span>}
            </p>
            {p.sections.map((s) => (
              <details key={s.name}>
                <summary className="cursor-pointer text-sm font-medium">
                  {translateOptional(`security.evidence.sections.${s.name}`, s.name)} ({s.lines.length})
                </summary>
                <pre tabIndex={0} className="mt-1 max-h-96 overflow-auto rounded-md border bg-muted/50 p-2 font-mono text-xs leading-5">
                  {s.lines.join("\n")}
                </pre>
              </details>
            ))}
            {p.truncated && <p className="text-xs text-muted-foreground">{t("security.evidence.truncated")}</p>}
          </div>
        ))}
      </div>
    </Section>
  );
}
