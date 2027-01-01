import { Link } from "@tanstack/react-router";
import { ShieldAlert } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useMe, type Me } from "@/api/account";
import { TwoFactorSettings } from "@/components/settings/TwoFactorSettings";

const waiting = (me: Me | undefined) => (me?.organizations ?? []).filter((o) => o.two_factor_setup_required);

/** Whether the session can act nowhere until its user has set up a second factor. */
export function needsTwoFactorSetup(me: Me | undefined): boolean {
  return !!me?.user && !me.organization && waiting(me).length > 0;
}

/** Shown in place of every page: the organization lets nobody in without a second factor, and this is where to set one up. */
export function TwoFactorGate() {
  const { t } = useTranslation();
  const me = useMe().data;
  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-4">
      <p role="alert" className="flex items-start gap-2 rounded-md border border-warning/60 bg-warning/10 px-3 py-2 text-sm">
        <ShieldAlert className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {t("settings.twoFactor.gate", { org: waiting(me).map((o) => o.name).join(", ") })}
      </p>
      <TwoFactorSettings />
    </div>
  );
}

/** For somebody who is in another organization meanwhile. */
export function TwoFactorBanner() {
  const { t } = useTranslation();
  const me = useMe().data;
  const orgs = waiting(me);
  if (!me?.organization || orgs.length === 0) return null;
  return (
    <div role="status" className="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-warning/60 bg-warning/10 px-4 py-2 text-sm">
      <ShieldAlert className="size-4 shrink-0" aria-hidden="true" />
      <span className="min-w-0 flex-1 break-words">{t("settings.twoFactor.gate", { org: orgs.map((o) => o.name).join(", ") })}</span>
      <Link to="/settings/security" className="text-primary underline-offset-4 hover:underline">
        {t("settings.twoFactor.setUp")}
      </Link>
    </div>
  );
}
