// Who may press the buttons under findings in Telegram, and whether openlog can read the bots (docs/contracts/alerting.md §5.3, D-174). The buttons
// themselves are switched on with the channel (Alerts → Channels).
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { createSecurityTelegramCode, deleteSecurityTelegramLink, securityTelegramQuery, type SecurityTelegram } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { ConfirmAction } from "@/components/fleet/ConfirmAction";
import { WriteGuard } from "@/components/ReadOnly";
import { DateTimeText, FormError } from "@/components/settings/common";
import { ErrorState } from "@/components/StateViews";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { NativeSelect } from "@/components/ui/native-select";

/** What openlog's server says when somebody else reads the bot (internal/alert/notify/telegram_bot.go). */
const SHARED_BOT = "another program reads the updates of this bot";

export function TelegramLinks() {
  const [waiting, setWaiting] = useState(false);
  const q = useQuery(securityTelegramQuery(waiting));
  if (q.isPending) return null;
  if (q.isError) return q.error instanceof ApiError && q.error.status === 404 ? null : <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <TelegramView state={q.data} onWaiting={setWaiting} />;
}

function TelegramView({ state, onWaiting }: { state: SecurityTelegram; onWaiting: (on: boolean) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const refresh = () => void queryClient.invalidateQueries({ queryKey: securityTelegramQuery(false).queryKey });
  const [channel, setChannel] = useState("");
  const chosen = state.channels.find((c) => c.id === channel) ?? state.channels[0];
  const mine = state.links.find((l) => l.mine);
  const code = useMutation({ mutationFn: (channelId: string) => createSecurityTelegramCode(channelId), gcTime: 0 });
  const unlink = useMutation({ mutationFn: (userId: string) => deleteSecurityTelegramLink(userId), onSuccess: refresh });
  const linkedAt = mine?.linked_at;
  // The code was used once the link is newer than it.
  const before = code.variables === undefined ? undefined : code.submittedAt;
  const done = code.isSuccess && !!linkedAt && before !== undefined && Date.parse(linkedAt) >= before - 5_000;
  const waiting = code.isSuccess && !done;
  useEffect(() => onWaiting(waiting), [waiting, onWaiting]);

  return (
    <Section title={t("security.telegram.title")} description={t("security.telegram.hint")}>
      {state.channels.length === 0 ? (
        <p className="text-sm text-muted-foreground" data-testid="telegram-none">
          {t("security.telegram.noChannels")}{" "}
          <Link to="/alerts/channels" className="text-primary underline underline-offset-2">
            {t("security.telegram.toChannels")}
          </Link>
        </p>
      ) : (
        <ul className="flex flex-col gap-2 text-sm" data-testid="telegram-channels">
          {state.channels.map((c) => (
            <li key={c.id} className="flex flex-col gap-0.5">
              <span className="flex flex-wrap items-center gap-2">
                <span className="[overflow-wrap:anywhere]">{c.name}</span>
                {c.bot && <span className="text-muted-foreground">@{c.bot}</span>}
                <Badge variant={c.listening && !c.error ? "success" : "warning"}>{c.listening && !c.error ? t("security.telegram.listening") : t("security.telegram.notListening")}</Badge>
              </span>
              {c.error && (
                <span role="alert" className="text-xs text-destructive-text [overflow-wrap:anywhere]">
                  {c.error.startsWith(SHARED_BOT) ? t("security.telegram.sharedBot") : c.error}
                </span>
              )}
              {c.error.startsWith(SHARED_BOT) && (
                <ol className="list-decimal pl-5 text-xs text-muted-foreground" data-testid="telegram-own-bot">
                  <li>{t("security.telegram.ownBot.create")}</li>
                  <li>{t("security.telegram.ownBot.add")}</li>
                  <li>
                    {t("security.telegram.ownBot.token")}{" "}
                    <Link to="/alerts/channels" className="text-primary underline underline-offset-2">
                      {t("security.telegram.toChannels")}
                    </Link>
                  </li>
                </ol>
              )}
              {c.ignored > 0 && <span className="text-xs text-muted-foreground">{t("security.telegram.ignored", { count: c.ignored })}</span>}
            </li>
          ))}
        </ul>
      )}

      {state.links.length > 0 && (
        <ul className="flex flex-col gap-2 text-sm" data-testid="telegram-links">
          {state.links.map((l) => (
            <li key={l.user_id} className="flex flex-wrap items-center gap-2">
              <span className="[overflow-wrap:anywhere]">{l.email}</span>
              <span className="text-muted-foreground [overflow-wrap:anywhere]">{l.telegram_name}</span>
              {l.mine && <Badge variant="secondary">{t("security.telegram.you")}</Badge>}
              {!l.allowed && <Badge variant="warning">{t("security.telegram.notAllowed")}</Badge>}
              <span className="text-xs text-muted-foreground">
                <DateTimeText value={l.linked_at} relative />
              </span>
              <WriteGuard>
                <ConfirmAction label={t("security.telegram.unlink")} confirmLabel={t("security.telegram.confirmUnlink")} destructive pending={unlink.isPending} onConfirm={() => unlink.mutate(l.user_id)} />
              </WriteGuard>
            </li>
          ))}
        </ul>
      )}
      <FormError error={unlink.error} />

      {chosen && (
        <WriteGuard block>
          <div className="flex flex-wrap items-end gap-3">
            {state.channels.length > 1 && (
              <Field id={`${id}-channel`} label={t("security.telegram.channel")}>
                <NativeSelect id={`${id}-channel`} value={chosen.id} onChange={(e) => setChannel(e.target.value)}>
                  {state.channels.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </NativeSelect>
              </Field>
            )}
            <Button type="button" variant="outline" disabled={code.isPending || chosen.error.startsWith(SHARED_BOT)} onClick={() => code.mutate(chosen.id)}>
              {mine ? t("security.telegram.linkAgain") : t("security.telegram.link")}
            </Button>
          </div>
        </WriteGuard>
      )}
      <FormError error={code.error} />
      {waiting && (
        <div role="status" className="flex flex-col gap-1 rounded-lg border bg-muted/50 px-3 py-2 text-sm" data-testid="telegram-code">
          <p>{t("security.telegram.send", { bot: chosen?.bot ? `@${chosen.bot}` : t("security.telegram.theBot") })}</p>
          <p className="font-mono text-base select-all">{code.data.command}</p>
          <p className="text-xs text-muted-foreground">
            {t("security.telegram.until")} <DateTimeText value={code.data.expires_at} />
          </p>
        </div>
      )}
      {done && (
        <p role="status" className="text-sm text-success-text">
          {t("security.telegram.linked")}
        </p>
      )}
    </Section>
  );
}
