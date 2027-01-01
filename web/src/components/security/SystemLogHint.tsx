// How to switch the system log of a host on. Without it nobody sees logins, sudo or accounts there (docs/contracts/security-operations.md §2).
import { useTranslation } from "react-i18next";
import { CopyCommand } from "@/components/onboarding/CopyCommand";
import { SYSTEM_LOG_COMMAND } from "@/lib/security-operations";

export function SystemLogHint() {
  const { t } = useTranslation();
  return (
    <div className="flex min-w-0 flex-col gap-2 text-sm" data-testid="system-log-hint">
      <p>{t("security.systemLog.how")}</p>
      <CopyCommand label={t("security.systemLog.title")} code={SYSTEM_LOG_COMMAND} />
      <p className="text-muted-foreground">{t("security.systemLog.after")}</p>
    </div>
  );
}
