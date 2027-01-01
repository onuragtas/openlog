import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { createBackupKey, installationQuery, patchInstallation, type InstallationSettings } from "@/api/installation";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { copyText } from "@/lib/clipboard";
import { FormError } from "./common";

/** The private key in what somebody pasted: the key alone, or the whole key file. */
const privateKeyIn = (text: string): string => /AGE-SECRET-KEY-1[0-9A-Z]+/i.exec(text)?.[0].toUpperCase() ?? "";

/**
 * Encryption of the backups: the public keys they are encrypted for. A new private key is shown here once, and encryption goes on only after it was pasted
 * back, because a backup nobody has the key of is lost.
 */
export function BackupEncryption({ backup: b }: { backup: InstallationSettings["backup"] }) {
  const { t } = useTranslation();
  const id = useId();
  const qc = useQueryClient();
  const keys = b.recipients ?? [];
  const fixed = b.sources.recipients === "environment";
  const [pasted, setPasted] = useState("");
  const [own, setOwn] = useState<string | null>(null);
  const [removing, setRemoving] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const make = useMutation({ mutationFn: createBackupKey });
  const reset = () => {
    make.reset();
    setPasted("");
    setOwn(null);
    setRemoving(null);
    setCopied(false);
  };
  const save = useMutation({
    mutationFn: (recipients: string[]) => patchInstallation({ backup: { recipients } }),
    onSuccess: (next) => {
      qc.setQueryData(installationQuery().queryKey, next);
      reset();
    },
  });
  const key = make.data;
  const same = key !== undefined && privateKeyIn(pasted) === key.private_key.toUpperCase();

  return (
    <div role="group" aria-labelledby={`${id}-title`} className="flex flex-col gap-3 border-t pt-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 id={`${id}-title`} className="text-sm font-medium">
          {t("server.backup.encryption.title")}
        </h3>
        <Badge variant={keys.length > 0 ? "success" : "warning"}>{t(keys.length > 0 ? "server.backup.encryption.on" : "server.backup.encryption.off")}</Badge>
      </div>
      <p className="text-sm text-muted-foreground">{t("server.backup.encryption.description")}</p>
      {b.encryption_warning && (
        <p role="alert" className="text-sm text-destructive-text">
          {b.encryption_warning}
        </p>
      )}
      {keys.length > 0 && !b.encrypted && <p className="text-sm text-muted-foreground">{t("server.backup.encryption.fromNext")}</p>}
      {keys.map((k) => (
        <div key={k} className="flex flex-wrap items-center gap-2">
          <code className="text-xs break-all">{k}</code>
          {!fixed &&
            (removing === k ? (
              <>
                <span className="text-sm">{t(keys.length === 1 ? "server.backup.encryption.removeLast" : "server.backup.encryption.removeOne")}</span>
                <Button type="button" size="sm" variant="destructive" disabled={save.isPending} onClick={() => save.mutate(keys.filter((x) => x !== k))}>
                  {t("server.backup.encryption.removeConfirm")}
                </Button>
                <Button type="button" size="sm" variant="ghost" onClick={() => setRemoving(null)}>
                  {t("common.cancel")}
                </Button>
              </>
            ) : (
              <Button type="button" size="sm" variant="ghost" onClick={() => setRemoving(k)}>
                {t("server.remove")}
              </Button>
            ))}
        </div>
      ))}
      {fixed ? (
        <p className="text-xs text-muted-foreground">{t("server.fixed", { name: "OPENLOG_BACKUP_RECIPIENTS" })}</p>
      ) : key ? (
        <div data-testid="backup-key" className="flex flex-col gap-3 rounded-lg border border-warning/60 bg-warning/10 p-3">
          <p className="text-sm font-medium">{t("server.backup.encryption.keep")}</p>
          <pre className="overflow-x-auto rounded bg-background p-2 text-xs">{key.key_file}</pre>
          <div>
            <Button type="button" size="sm" variant="outline" onClick={() => void copyText(key.key_file).then(setCopied)}>
              {t(copied ? "settings.copied" : "common.copy")}
            </Button>
          </div>
          <div className="flex max-w-xl flex-col gap-1.5">
            <Label htmlFor={`${id}-paste`}>{t("server.backup.encryption.paste")}</Label>
            <Input id={`${id}-paste`} type="password" autoComplete="off" value={pasted} onChange={(e) => setPasted(e.target.value)} />
            <p className="text-xs text-muted-foreground">{t(pasted !== "" && !same ? "server.backup.encryption.different" : "server.backup.encryption.pasteHelp")}</p>
          </div>
          <div className="flex gap-2">
            <Button type="button" size="sm" disabled={!same || save.isPending} onClick={() => save.mutate([...keys, key.public_key])}>
              {t("server.backup.encryption.use")}
            </Button>
            <Button type="button" size="sm" variant="ghost" onClick={reset}>
              {t("common.cancel")}
            </Button>
          </div>
        </div>
      ) : own !== null ? (
        <div className="flex max-w-xl flex-col gap-1.5">
          <Label htmlFor={`${id}-own`}>{t("server.backup.encryption.ownLabel")}</Label>
          <Input id={`${id}-own`} placeholder="age1…" autoComplete="off" value={own} onChange={(e) => setOwn(e.target.value)} />
          <p className="text-xs text-muted-foreground">{t("server.backup.encryption.ownHelp")}</p>
          <div className="flex gap-2">
            <Button type="button" size="sm" disabled={!/^\s*age1/.test(own) || save.isPending} onClick={() => save.mutate([...keys, own.trim()])}>
              {t("server.backup.encryption.use")}
            </Button>
            <Button type="button" size="sm" variant="ghost" onClick={reset}>
              {t("common.cancel")}
            </Button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          <Button type="button" size="sm" variant="outline" disabled={make.isPending} onClick={() => make.mutate()}>
            {t(keys.length > 0 ? "server.backup.encryption.makeAnother" : "server.backup.encryption.make")}
          </Button>
          <Button type="button" size="sm" variant="ghost" onClick={() => setOwn("")}>
            {t("server.backup.encryption.own")}
          </Button>
        </div>
      )}
      <FormError error={make.error ?? save.error} />
    </div>
  );
}
