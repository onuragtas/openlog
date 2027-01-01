// How hard a host is to break, measured by its settings (docs/contracts/security-sensor.md §10, D-186). One number and two lists, and no finding for each: most of it is
// advice. The words come from the server, so that a new setting needs no new console.
import { useTranslation } from "react-i18next";
import type { SecuritySensorDetail } from "@/api/security";
import { Section } from "@/components/alerts/fields";
import { Badge } from "@/components/ui/badge";

type Control = NonNullable<NonNullable<SecuritySensorDetail["checks"]>[number]["controls"]>[number];

function Controls({ list }: { list: Control[] }) {
  const { i18n } = useTranslation();
  const tr = (i18n.resolvedLanguage ?? "en").startsWith("tr");
  return (
    <ul className="mt-2 flex flex-col gap-2">
      {list.map((c) => (
        <li key={c.id} className="flex min-w-0 flex-col gap-0.5">
          <span className="text-sm [overflow-wrap:anywhere]">{tr ? c.title.tr : c.title.en}</span>
          <span className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{c.value}</span>
          {!c.ok && c.fix && <code className="text-xs [overflow-wrap:anywhere]">{c.fix}</code>}
        </li>
      ))}
    </ul>
  );
}

export function HostHardening({ checks }: { checks: SecuritySensorDetail["checks"] }) {
  const { t } = useTranslation();
  const controls = checks?.find((c) => c.check === "hardening")?.controls;
  if (!controls?.length) return null; // an older sensor or server does not know them
  const missing = controls.filter((c) => !c.ok);
  const right = controls.filter((c) => c.ok);
  return (
    <Section title={t("security.host.hardening.title")} description={t("security.host.hardening.hint")}>
      <div className="flex flex-col gap-3" data-testid="host-hardening">
        <p className="flex flex-wrap items-center gap-2 text-sm">
          <Badge variant={missing.length === 0 ? "success" : "outline"}>{Math.round((100 * right.length) / controls.length)}%</Badge>
          {t("security.host.hardening.score", { right: right.length, total: controls.length })}
        </p>
        {missing.length > 0 && (
          <details>
            <summary className="cursor-pointer text-sm font-medium">{t("security.host.hardening.missing", { count: missing.length })}</summary>
            <Controls list={missing} />
          </details>
        )}
        {right.length > 0 && (
          <details>
            <summary className="cursor-pointer text-sm font-medium">{t("security.host.hardening.right", { count: right.length })}</summary>
            <Controls list={right} />
          </details>
        )}
      </div>
    </Section>
  );
}
