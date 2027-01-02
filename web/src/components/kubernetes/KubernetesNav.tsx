import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { TAB_LINK, TabStrip } from "@/components/TabStrip";

const SECTIONS = [
  { to: "/kubernetes", key: "overview" },
  { to: "/kubernetes/workloads", key: "workloads" },
  { to: "/kubernetes/pods", key: "pods" },
  { to: "/kubernetes/nodes", key: "nodes" },
] as const;

/** Section links of the Kubernetes screens; the selected cluster and time range travel along. */
export function KubernetesNav({ active }: { active: (typeof SECTIONS)[number]["key"] }) {
  const { t } = useTranslation();
  return (
    <TabStrip label={t("kubernetes.nav.label")} className="mb-4">
      {SECTIONS.map((s) => (
        <Link
          key={s.key}
          to={s.to}
          search={(prev: Record<string, unknown>) => ({ range: prev.range, from: prev.from, to: prev.to, cluster: prev.cluster }) as never}
          aria-current={active === s.key ? "page" : undefined}
          data-status={active === s.key ? "active" : undefined}
          className={TAB_LINK}
        >
          {t(`kubernetes.nav.${s.key}`)}
        </Link>
      ))}
    </TabStrip>
  );
}
