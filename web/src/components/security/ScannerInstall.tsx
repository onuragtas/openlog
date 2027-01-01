// Setting up a scanner (docs/contracts/scanner.md §9, D-170): a one-time code and the command that uses it. The code is in the page only while
// it is open; the key the scanner gets for it is never here.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { createSecurityScannerCode, deleteSecurityScannerCode, securityScannerQuery, SECURITY_LISTS_KEY, type SecurityScanner } from "@/api/security";
import { versionQuery } from "@/api/version";
import { CopyCommand } from "@/components/onboarding/CopyCommand";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { isLoopback, scannerCommand } from "@/lib/scanner-setup";

/** While somebody waits for the command to finish. */
const WAITING_REFRESH_MS = 3_000;

export function ScannerInstall({ scanners, pending }: { scanners: NonNullable<SecurityScanner["scanners"]>; pending: SecurityScanner["pending_code"] }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const version = useQuery(versionQuery()).data?.version;
  const [where, setWhere] = useState<"here" | "elsewhere">("here");
  const [openvas, setOpenvas] = useState(false);
  const refresh = () => queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
  const create = useMutation({ mutationFn: createSecurityScannerCode, onSuccess: refresh, gcTime: 0 }); // done when the page knows the code too
  const drop = useMutation({
    mutationFn: deleteSecurityScannerCode,
    onSettled: () => {
      create.reset();
      void refresh();
    },
  });
  const code = create.data;
  const connected = code && scanners.find((s) => s.id === code.id);
  const waiting = !!code && !connected;
  // The same query as the page's, asked more often.
  useQuery({ ...securityScannerQuery(), refetchInterval: WAITING_REFRESH_MS, enabled: waiting });
  const gone = waiting && pending !== undefined && pending?.id !== code.id && !create.isPending;
  const origin = window.location.origin;
  const command = code?.code ? scannerCommand({ version, code: code.code, apiUrl: where === "elsewhere" ? origin : undefined, openvas }) : null;

  if (connected)
    return (
      <p role="status" data-testid="scanner-connected" className="rounded-lg border border-success/60 bg-success/10 p-3 text-sm">
        {t("security.scanner.install.connected", { name: connected.instance })}
      </p>
    );
  return (
    <div className="flex min-w-0 flex-col gap-3" data-testid="scanner-install">
      {!code && (
        <div className="flex flex-wrap items-center gap-3">
          <WriteGuard>
            <Button type="button" disabled={create.isPending} onClick={() => create.mutate()}>
              {t(scanners.length ? "security.scanner.install.another" : "security.scanner.install.start")}
            </Button>
          </WriteGuard>
          {pending && (
            <span className="text-sm text-muted-foreground">
              {t("security.scanner.install.pending", { email: pending.created_by_email })} <DateTimeText value={pending.expires_at} />
            </span>
          )}
          {pending && (
            <WriteGuard>
              <Button type="button" size="sm" variant="outline" disabled={drop.isPending} onClick={() => drop.mutate(pending.id)}>
                {t("security.scanner.install.drop")}
              </Button>
            </WriteGuard>
          )}
        </div>
      )}
      <FormError error={create.error ?? drop.error} />
      {code && (
        <div className="flex min-w-0 flex-col gap-3 rounded-lg border p-3 text-sm">
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-1 font-medium">{t("security.scanner.install.where")}</legend>
            {(["here", "elsewhere"] as const).map((w) => (
              <label key={w} className="flex items-start gap-2">
                <input type="radio" name={`${id}-where`} className="mt-1" checked={where === w} onChange={() => setWhere(w)} />
                <span>
                  {t(`security.scanner.install.${w}`)} <span className="text-muted-foreground">{t(`security.scanner.install.${w}Hint`)}</span>
                </span>
              </label>
            ))}
          </fieldset>
          <label className="flex items-start gap-2">
            <input type="checkbox" className="mt-1" checked={openvas} onChange={(e) => setOpenvas(e.target.checked)} />
            <span>
              {t("security.scanner.install.openvas")} <span className="text-muted-foreground">{t("security.scanner.install.openvasHint")}</span>
            </span>
          </label>
          {openvas && (
            <p role="note" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2">
              {t(where === "here" ? "security.scanner.install.memoryHere" : "security.scanner.install.memoryElsewhere")}
            </p>
          )}
          {where === "elsewhere" && (isLoopback(origin) || origin.startsWith("http://")) && (
            <p role="note" className="rounded-md border border-warning/60 bg-warning/10 px-3 py-2">
              {t(isLoopback(origin) ? "security.scanner.install.loopback" : "security.scanner.install.plainHttp", { url: origin })}
            </p>
          )}
          {gone ? (
            <p role="alert" className="text-destructive-text">
              {t("security.scanner.install.gone")}
            </p>
          ) : command ? (
            <>
              <p>{t("security.scanner.install.run")}</p>
              <CopyCommand code={command} label={t("security.scanner.install.command")} testId="scanner-command" />
              <p className="text-muted-foreground">
                {t("security.scanner.install.once")} <DateTimeText value={code.expires_at} />. {where === "here" && t("security.scanner.install.dir")}
              </p>
              <p role="status" className="flex items-center gap-2">
                <span className="size-2 animate-pulse rounded-full bg-primary" aria-hidden="true" />
                {t("security.scanner.install.waiting")}
              </p>
            </>
          ) : (
            <p role="alert" className="text-destructive-text">
              {t("security.scanner.install.noCommand", { url: origin })}
            </p>
          )}
          <div className="flex flex-wrap gap-2">
            {gone && (
              <Button type="button" size="sm" onClick={() => create.mutate()}>
                {t("security.scanner.install.again")}
              </Button>
            )}
            <Button type="button" size="sm" variant="outline" disabled={drop.isPending} onClick={() => (gone ? create.reset() : drop.mutate(code.id))}>
              {t(gone ? "common.close" : "security.scanner.install.drop")}
            </Button>
          </div>
        </div>
      )}
      {scanners.length > 0 && !code && (
        <details className="text-sm">
          <summary className="cursor-pointer">{t("security.scanner.install.maintain")}</summary>
          <div className="mt-2 flex min-w-0 flex-col gap-2">
            <p className="text-muted-foreground">{t("security.scanner.install.update")}</p>
            <CopyCommand code={scannerCommand({ version })!} label={t("security.scanner.install.command")} />
            <p className="text-muted-foreground">{t("security.scanner.install.addOpenvas")}</p>
            <CopyCommand code={scannerCommand({ version, openvas: true })!} label={t("security.scanner.install.command")} />
          </div>
        </details>
      )}
    </div>
  );
}
