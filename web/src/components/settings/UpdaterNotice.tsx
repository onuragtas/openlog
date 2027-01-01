// A notice of openlog-updater with the command that settles it, and what the command does.
import { useTranslation } from "react-i18next";
import { CommandBlockView } from "@/components/onboarding/CommandBlockView";
import { noticeCommand } from "@/lib/update-commands";

export function UpdaterNotice({ code, text, params }: { code?: string; text: string; params?: Record<string, string> }) {
  const { t } = useTranslation();
  const c = noticeCommand(code ?? "", params);
  return (
    <div role="note" className="flex flex-col gap-2" data-testid="updater-notice">
      <p className="text-warning-text">{text}</p>
      {c && (
        <>
          <p>{t("update.fix.run")}</p>
          <CommandBlockView block={{ id: `update-${code}`, label: "install", lang: "sh", code: c.command, containsKey: false }} title={t("update.fix.command")} licenseKey="" revealed />
          <ul className="list-disc pl-5 text-sm text-muted-foreground">
            {c.kind === "installer" ? (
              <>
                <li>{t("update.fix.keeps")}</li>
                <li>{params?.services ? t("update.fix.restartsSome", { services: params.services }) : t("update.fix.restarts")}</li>
                {c.directoryUnknown && <li>{t("update.fix.otherDirectory")}</li>}
              </>
            ) : (
              c.directoryUnknown && <li>{t("update.fix.inDirectory")}</li>
            )}
            <li>{t("update.fix.gone")}</li>
          </ul>
        </>
      )}
    </div>
  );
}
