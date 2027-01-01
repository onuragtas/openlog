import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Check, Copy, Loader2, ShieldCheck } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { confirmTwoFactor, disableTwoFactor, meQuery, renewRecoveryCodes, startTwoFactor, useMe } from "@/api/account";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { FormError, SettingsSection } from "./common";
import { QrCode } from "./QrCode";

type Step = "idle" | "password" | "scan" | "disable" | "renew";

/** Settings → Security: the signed-in user's own second factor (D-169). `onEnabled` runs once the recovery codes are put away. */
export function TwoFactorSettings({ onEnabled }: { onEnabled?: () => void }) {
  const { t } = useTranslation();
  const id = useId();
  const qc = useQueryClient();
  const me = useMe().data;
  const [step, setStep] = useState<Step>("idle");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [codes, setCodes] = useState<string[] | null>(null);

  const refresh = () => qc.invalidateQueries({ queryKey: meQuery().queryKey });
  const go = (next: Step) => {
    setStep(next);
    setPassword("");
    setCode("");
  };
  const start = useMutation({ mutationFn: () => startTwoFactor(password), onSuccess: () => go("scan") });
  const confirm = useMutation({
    mutationFn: () => confirmTwoFactor(code),
    onSuccess: (list) => {
      setCodes(list);
      go("idle");
      start.reset(); // the secret is no longer needed here
    },
  });
  const disable = useMutation({
    mutationFn: () => disableTwoFactor(password, code),
    onSuccess: () => {
      go("idle");
      void refresh();
    },
  });
  const renew = useMutation({
    mutationFn: () => renewRecoveryCodes(password, code),
    onSuccess: (list) => {
      setCodes(list);
      go("idle");
      void refresh();
    },
  });
  const cancel = () => {
    for (const m of [start, confirm, disable, renew]) m.reset();
    go("idle");
  };

  const status = me?.two_factor;
  if (!me?.user || !status) return null;

  const passwordField = (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={`${id}-password`}>{t("settings.twoFactor.password")}</Label>
      <Input id={`${id}-password`} type="password" autoComplete="current-password" autoFocus value={password} onChange={(e) => setPassword(e.target.value)} />
    </div>
  );
  const codeField = (label: string) => (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={`${id}-code`}>{label}</Label>
      <Input id={`${id}-code`} autoComplete="one-time-code" inputMode={step === "scan" ? "numeric" : "text"} maxLength={24} value={code} onChange={(e) => setCode(e.target.value)} />
    </div>
  );
  const buttons = (label: string, pending: boolean, ready: boolean) => (
    <div className="flex gap-2">
      <Button type="submit" disabled={pending || !ready}>
        {pending && <Loader2 className="animate-spin" aria-hidden="true" />}
        {label}
      </Button>
      <Button type="button" variant="ghost" onClick={cancel}>
        {t("common.cancel")}
      </Button>
    </div>
  );
  const form = (run: () => void, children: React.ReactNode) => (
    <form
      className="grid max-w-md gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        run();
      }}
    >
      <input type="text" name="username" autoComplete="username" value={me.user?.email ?? ""} readOnly hidden />
      {children}
    </form>
  );

  return (
    <SettingsSection title={t("settings.twoFactor.title")} description={t("settings.twoFactor.description")}>
      {codes ? (
        <RecoveryCodes
          codes={codes}
          onDone={() => {
            setCodes(null);
            void refresh().then(() => onEnabled?.());
          }}
        />
      ) : step === "password" ? (
        form(() => start.mutate(), (
          <>
            {passwordField}
            <FormError error={start.error} />
            {buttons(t("settings.twoFactor.next"), start.isPending, password !== "")}
          </>
        ))
      ) : step === "scan" && start.data ? (
        form(() => confirm.mutate(), (
          <>
            <p className="text-sm">{t("settings.twoFactor.scan")}</p>
            <QrCode text={start.data.otpauth_uri} label={t("settings.twoFactor.qrLabel")} />
            <div className="text-sm">
              <p className="text-muted-foreground">{t("settings.twoFactor.manual")}</p>
              <code data-testid="totp-secret" className="break-all font-mono text-xs">
                {start.data.secret.replace(/(.{4})(?=.)/g, "$1 ")}
              </code>
            </div>
            {codeField(t("settings.twoFactor.code"))}
            <FormError error={confirm.error} />
            {buttons(t("settings.twoFactor.turnOn"), confirm.isPending, code.trim() !== "")}
          </>
        ))
      ) : step === "disable" || step === "renew" ? (
        form(() => (step === "disable" ? disable : renew).mutate(), (
          <>
            {passwordField}
            {codeField(t("settings.twoFactor.codeOrRecovery"))}
            <FormError error={disable.error ?? renew.error} />
            {buttons(t(step === "disable" ? "settings.twoFactor.turnOff" : "settings.twoFactor.newCodes"), disable.isPending || renew.isPending, password !== "" && code.trim() !== "")}
          </>
        ))
      ) : status.enabled ? (
        <>
          <p className="flex flex-wrap items-center gap-2 text-sm">
            <Badge variant="success">{t("settings.twoFactor.on")}</Badge>
            <span className={status.recovery_codes_left < 3 ? "text-warning" : "text-muted-foreground"}>
              {t("settings.twoFactor.codesLeft", { count: status.recovery_codes_left })}
            </span>
          </p>
          <div className="flex flex-wrap gap-2">
            <Button type="button" variant="outline" onClick={() => go("renew")}>
              {t("settings.twoFactor.newCodes")}
            </Button>
            <Button type="button" variant="outline" onClick={() => go("disable")}>
              {t("settings.twoFactor.turnOff")}
            </Button>
          </div>
        </>
      ) : status.available ? (
        <div>
          <Button type="button" onClick={() => go("password")}>
            <ShieldCheck aria-hidden="true" />
            {t("settings.twoFactor.setUp")}
          </Button>
        </div>
      ) : (
        <p className="text-sm text-muted-foreground">{t("settings.twoFactor.unavailable")}</p>
      )}
    </SettingsSection>
  );
}

/** The recovery codes, which the server shows once. */
function RecoveryCodes({ codes, onDone }: { codes: string[]; onDone: () => void }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  return (
    <div data-testid="recovery-codes" className="flex max-w-md flex-col gap-3 rounded-lg border border-warning/60 bg-warning/10 p-3">
      <p className="text-sm font-medium">{t("settings.twoFactor.recoveryTitle")}</p>
      <p className="text-sm">{t("settings.twoFactor.recoveryNote")}</p>
      <ul className="grid grid-cols-1 gap-1 font-mono text-sm sm:grid-cols-2">
        {codes.map((c) => (
          <li key={c}>{c}</li>
        ))}
      </ul>
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={() => void navigator.clipboard.writeText(codes.join("\n")).then(() => setCopied(true), () => undefined)}>
          {copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
          {copied ? t("settings.copied") : t("common.copy")}
        </Button>
        <Button type="button" onClick={onDone}>
          {t("settings.twoFactor.saved")}
        </Button>
      </div>
    </div>
  );
}
