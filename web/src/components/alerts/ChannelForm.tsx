import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ExternalLink, Send } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { createAlertChannel, testAlertChannel, updateAlertChannel, type AlertChannel, type AlertChannelInput, type AlertChannelTestResult, type AlertChannelType } from "@/api/alerts";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Field } from "./fields";

/** The guide in the reader's language. */
const telegramDocsUrl = (language: string) => `https://github.com/onuragtas/openlog/blob/master/docs/${language === "tr" ? "tr/" : ""}guide/telegram-alerts.md`;

const TYPES: AlertChannelType[] = ["slack", "email", "webhook", "teams", "pagerduty", "opsgenie", "telegram"];
const REGIONS = ["us", "eu"] as const;
const PRIORITIES = ["P1", "P2", "P3", "P4", "P5"] as const;

export interface ChannelFormProps {
  /** null for a new one */
  channel: AlertChannel | null;
  onDone: () => void;
  /** The server made a signing secret, which it shows only once. */
  onGenerated: (secret: string) => void;
  /** After each save, also when the form stays open for the result of a test. */
  onSaved?: (channel: AlertChannel) => void;
}

/** Router-free, so that it also opens beside another form. */
export function ChannelForm({ channel: initial, onDone, onGenerated, onSaved }: ChannelFormProps) {
  const { t, i18n } = useTranslation();
  const uid = useId();
  const queryClient = useQueryClient();
  // A test needs a saved channel. What was created for one is changed by the next save, and not created twice.
  const [channel, setChannel] = useState(initial);
  const [result, setResult] = useState<AlertChannelTestResult | Error | null>(null);
  const [name, setName] = useState(channel?.name ?? "");
  const [type, setType] = useState<AlertChannelType>(channel?.type ?? "slack");
  const [enabled, setEnabled] = useState(channel?.enabled ?? true);
  const [url, setUrl] = useState("");
  const [hmac, setHmac] = useState("");
  const [to, setTo] = useState((channel?.config.to ?? []).join(", "));
  const smtp0 = channel?.config.smtp;
  const [override, setOverride] = useState(!!smtp0);
  const [smtp, setSmtp] = useState({ host: smtp0?.host ?? "", port: String(smtp0?.port ?? 587), username: smtp0?.username ?? "", from: smtp0?.from ?? "", tls: smtp0?.tls ?? "starttls" });
  const [password, setPassword] = useState("");
  // On-call providers (alerting.md §5.3): the integration/API key is a secret, the rest is channel config.
  const pd0 = channel?.config.pagerduty;
  const og0 = channel?.config.opsgenie;
  const [providerKey, setProviderKey] = useState("");
  const [region, setRegion] = useState(pd0?.region ?? og0?.region ?? "us");
  const [priority, setPriority] = useState(og0?.priority ?? "");
  const [responder, setResponder] = useState(og0?.responders?.[0]?.name ?? "");
  const [tags, setTags] = useState((og0?.tags ?? []).join(", "));
  const onCall = type === "pagerduty" || type === "opsgenie";
  const tg0 = channel?.config.telegram;
  const [botToken, setBotToken] = useState("");
  const [chatId, setChatId] = useState(tg0?.chat_id ?? "");
  const [threadId, setThreadId] = useState(tg0?.message_thread_id ? String(tg0.message_thread_id) : "");
  const language0 = channel?.config.language ?? "";
  // Nobody who reads the console in Turkish expects a new channel to write English.
  const [language, setLanguage] = useState(channel ? language0 : i18n.language.startsWith("tr") ? "tr" : language0);
  const [buttons, setButtons] = useState(tg0?.buttons ?? false);
  const id = (n: string) => `${uid}-${n}`;

  const save = useMutation({
    mutationFn: async (andTest: boolean) => {
      const input: AlertChannelInput = { name: name.trim(), type, enabled, config: {}, secrets: {} };
      if (type === "email") {
        input.config = { to: to.split(",").map((s) => s.trim()).filter(Boolean) };
        if (override) input.config.smtp = { host: smtp.host.trim(), port: Number(smtp.port) || 587, username: smtp.username.trim(), from: smtp.from.trim(), tls: smtp.tls as "starttls" | "tls" | "none" };
        if (password) input.secrets = { smtp_password: password };
      } else if (type === "pagerduty") {
        input.config = { pagerduty: { region } };
        if (providerKey.trim()) input.secrets = { routing_key: providerKey.trim() };
      } else if (type === "opsgenie") {
        input.config = {
          opsgenie: {
            region,
            priority,
            responders: responder.trim() ? [{ type: "team", name: responder.trim() }] : [],
            tags: tags.split(",").map((s) => s.trim()).filter(Boolean),
          },
        };
        if (providerKey.trim()) input.secrets = { api_key: providerKey.trim() };
      } else if (type === "telegram") {
        input.config = { telegram: { chat_id: chatId.trim(), ...(threadId.trim() ? { message_thread_id: Number(threadId) } : {}), ...(buttons ? { buttons } : {}) } };
        if (botToken.trim()) input.secrets = { bot_token: botToken.trim() };
      } else {
        if (url.trim()) input.secrets = { url: url.trim() };
        if (type === "webhook" && hmac) input.secrets = { ...input.secrets, hmac_secret: hmac };
      }
      // An older server does not know the field and refuses it, so it is sent only when it says something or did.
      if (language || language0) input.config = { ...input.config, language };
      setResult(null);
      const saved = await (channel ? updateAlertChannel(channel.id, input) : createAlertChannel(input));
      setChannel(saved);
      const secret = saved.generated_secrets?.hmac_secret;
      if (secret) onGenerated(secret);
      onSaved?.(saved);
      if (andTest) setResult(await testAlertChannel(saved.id).catch((e: unknown) => (e instanceof Error ? e : new Error(String(e)))));
      return andTest;
    },
    onSuccess: (andTest) => {
      // With a test the form stays: its result is what the person waits for, and a wrong address is corrected here.
      if (!andTest) onDone();
    },
    onSettled: () => void queryClient.invalidateQueries({ queryKey: ["alerts", "channels"] }),
  });

  return (
    <form
      className="flex flex-col gap-4"
      data-testid="channel-form"
      onSubmit={(e) => {
        e.preventDefault();
        // In a dialog over the rule form, whose own submit would hear this one through React's tree.
        e.stopPropagation();
        const button = (e.nativeEvent as SubmitEvent).submitter as HTMLButtonElement | null;
        save.mutate(button?.value === "test");
      }}
    >
      <div className="grid gap-4 sm:grid-cols-3">
        <Field id={id("name")} label={t("alerts.channels.name")}>
          <Input id={id("name")} required value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field id={id("type")} label={t("alerts.channels.type")}>
          <NativeSelect id={id("type")} value={type} disabled={!!channel} onChange={(e) => setType(e.target.value as AlertChannelType)}>
            {TYPES.map((ty) => (
              <option key={ty} value={ty}>
                {t(`alerts.channels.types.${ty}`)}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <label className="flex items-center gap-2 self-end pb-2 text-sm">
          <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
          {t("alerts.channels.enabled")}
        </label>
      </div>
      {type === "email" ? (
        <div className="flex flex-col gap-4">
          <Field id={id("to")} label={t("alerts.channels.to")} hint={t("alerts.channels.toHint")}>
            <Input id={id("to")} value={to} placeholder="oncall@example.com" onChange={(e) => setTo(e.target.value)} aria-describedby={`${id("to")}-hint`} />
          </Field>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={override} onChange={(e) => setOverride(e.target.checked)} />
            {t("alerts.channels.smtpOverride")}
          </label>
          {override && (
            <div className="grid gap-4 sm:grid-cols-3">
              <Field id={id("host")} label={t("alerts.channels.smtpHost")}>
                <Input id={id("host")} value={smtp.host} onChange={(e) => setSmtp({ ...smtp, host: e.target.value })} />
              </Field>
              <Field id={id("port")} label={t("alerts.channels.smtpPort")}>
                <Input id={id("port")} inputMode="numeric" value={smtp.port} onChange={(e) => setSmtp({ ...smtp, port: e.target.value })} />
              </Field>
              <Field id={id("tls")} label={t("alerts.channels.smtpTls")}>
                <NativeSelect id={id("tls")} value={smtp.tls} onChange={(e) => setSmtp({ ...smtp, tls: e.target.value as "starttls" | "tls" | "none" })}>
                  <option value="starttls">STARTTLS</option>
                  <option value="tls">TLS</option>
                  <option value="none">none</option>
                </NativeSelect>
              </Field>
              <Field id={id("user")} label={t("alerts.channels.smtpUsername")}>
                <Input id={id("user")} autoComplete="off" value={smtp.username} onChange={(e) => setSmtp({ ...smtp, username: e.target.value })} />
              </Field>
              <Field id={id("pw")} label={t("alerts.channels.smtpPassword")} hint={channel?.secret_hints.smtp_password ? t("alerts.channels.urlKeep", { hint: channel.secret_hints.smtp_password }) : undefined}>
                <Input id={id("pw")} type="password" autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
              </Field>
              <Field id={id("from")} label={t("alerts.channels.smtpFrom")}>
                <Input id={id("from")} value={smtp.from} placeholder="alerts@example.com" onChange={(e) => setSmtp({ ...smtp, from: e.target.value })} />
              </Field>
            </div>
          )}
        </div>
      ) : onCall ? (
        <div className="grid gap-4 sm:grid-cols-3">
          <Field
            id={id("key")}
            label={t(type === "pagerduty" ? "alerts.channels.routingKey" : "alerts.channels.apiKey")}
            hint={
              channel?.secret_hints.routing_key || channel?.secret_hints.api_key
                ? t("alerts.channels.urlKeep", { hint: channel.secret_hints.routing_key ?? channel.secret_hints.api_key ?? "" })
                : t(type === "pagerduty" ? "alerts.channels.routingKeyHint" : "alerts.channels.apiKeyHint")
            }
          >
            <Input id={id("key")} type="password" autoComplete="new-password" value={providerKey} onChange={(e) => setProviderKey(e.target.value)} />
          </Field>
          <Field id={id("region")} label={t("alerts.channels.region")}>
            <NativeSelect id={id("region")} value={region} onChange={(e) => setRegion(e.target.value as (typeof REGIONS)[number])}>
              {REGIONS.map((r) => (
                <option key={r} value={r}>
                  {t(`alerts.channels.regions.${r}`)}
                </option>
              ))}
            </NativeSelect>
          </Field>
          {type === "opsgenie" && (
            <>
              <Field id={id("priority")} label={t("alerts.channels.priority")}>
                <NativeSelect id={id("priority")} value={priority} onChange={(e) => setPriority(e.target.value as (typeof PRIORITIES)[number] | "")}>
                  <option value="">{t("alerts.channels.priorityAuto")}</option>
                  {PRIORITIES.map((p) => (
                    <option key={p} value={p}>
                      {p}
                    </option>
                  ))}
                </NativeSelect>
              </Field>
              <Field id={id("responder")} label={t("alerts.channels.responderTeam")}>
                <Input id={id("responder")} value={responder} placeholder="ops" onChange={(e) => setResponder(e.target.value)} />
              </Field>
              <Field id={id("tags")} label={t("alerts.channels.tags")} hint={t("alerts.channels.tagsHint")}>
                <Input id={id("tags")} value={tags} placeholder="payments, tier-1" onChange={(e) => setTags(e.target.value)} />
              </Field>
            </>
          )}
        </div>
      ) : type === "telegram" ? (
        <div className="grid gap-4 sm:grid-cols-3">
          <Field id={id("token")} label={t("alerts.channels.botToken")} hint={channel?.secret_hints.bot_token ? t("alerts.channels.urlKeep", { hint: channel.secret_hints.bot_token }) : t("alerts.channels.botTokenHint")}>
            <Input id={id("token")} type="password" autoComplete="new-password" required={!channel} value={botToken} onChange={(e) => setBotToken(e.target.value)} aria-describedby={`${id("token")}-hint`} />
          </Field>
          <Field id={id("chat")} label={t("alerts.channels.chatId")} hint={t("alerts.channels.chatIdHint")}>
            <Input id={id("chat")} autoComplete="off" required value={chatId} placeholder="-1001234567890" onChange={(e) => setChatId(e.target.value)} aria-describedby={`${id("chat")}-hint`} />
          </Field>
          <Field id={id("thread")} label={t("alerts.channels.threadId")} hint={t("alerts.channels.threadIdHint")}>
            <Input id={id("thread")} inputMode="numeric" pattern="[0-9]*" autoComplete="off" value={threadId} onChange={(e) => setThreadId(e.target.value)} aria-describedby={`${id("thread")}-hint`} />
          </Field>
          <div className="flex flex-col gap-1 sm:col-span-3">
            <label className="flex w-fit items-center gap-2 text-sm">
              <input type="checkbox" checked={buttons} onChange={(e) => setButtons(e.target.checked)} aria-describedby={`${id("buttons")}-hint`} />
              {t("alerts.channels.buttons")}
            </label>
            <p id={`${id("buttons")}-hint`} className="max-w-prose text-xs text-muted-foreground">
              {t("alerts.channels.buttonsHint")}
            </p>
          </div>
          <details className="text-sm sm:col-span-3" data-testid="chat-id-help">
            <summary className="w-fit cursor-pointer text-primary hover:underline">{t("alerts.channels.chatIdHelp.title")}</summary>
            <ol className="mt-2 flex max-w-prose list-decimal flex-col gap-1 pl-5 text-muted-foreground">
              <li>{t("alerts.channels.chatIdHelp.start")}</li>
              <li>{t("alerts.channels.chatIdHelp.link")}</li>
              <li>{t("alerts.channels.chatIdHelp.updates")}</li>
            </ol>
            <a href={telegramDocsUrl(i18n.resolvedLanguage ?? "en")} target="_blank" rel="noreferrer" className="mt-2 inline-flex items-center gap-1 text-primary hover:underline">
              {t("alerts.channels.chatIdHelp.docs")}
              <ExternalLink className="size-3.5" aria-hidden="true" />
            </a>
          </details>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          <Field id={id("url")} label={t("alerts.channels.url")} hint={channel?.secret_hints.url ? t("alerts.channels.urlKeep", { hint: channel.secret_hints.url }) : undefined}>
            <Input id={id("url")} type="url" autoComplete="off" value={url} placeholder="https://" onChange={(e) => setUrl(e.target.value)} />
          </Field>
          {type === "webhook" && (
            <Field id={id("hmac")} label={t("alerts.channels.hmacSecret")} hint={channel?.secret_hints.hmac_secret ? t("alerts.channels.urlKeep", { hint: channel.secret_hints.hmac_secret }) : t("alerts.channels.hmacHint")}>
              <Input id={id("hmac")} type="password" autoComplete="new-password" value={hmac} onChange={(e) => setHmac(e.target.value)} />
            </Field>
          )}
        </div>
      )}
      <Field id={id("language")} label={t("alerts.channels.language")} hint={t("alerts.channels.languageHint")} className="sm:w-80">
        <NativeSelect id={id("language")} value={language} onChange={(e) => setLanguage(e.target.value as typeof language)} aria-describedby={`${id("language")}-hint`}>
          <option value="">{t("alerts.channels.languageDefault")}</option>
          <option value="en">English</option>
          <option value="tr">Türkçe</option>
        </NativeSelect>
      </Field>
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" value="save" disabled={save.isPending}>
          {channel ? t("alerts.channels.save") : t("alerts.channels.create")}
        </Button>
        <Button type="submit" value="test" variant="outline" disabled={save.isPending}>
          <Send aria-hidden="true" />
          {t("alerts.channels.saveAndTest")}
        </Button>
        <Button type="button" variant="ghost" onClick={onDone}>
          {/* Saved for the test already, so there is nothing to cancel. */}
          {channel !== initial ? t("alerts.channels.done") : t("alerts.cancel")}
        </Button>
        <FormError error={save.error} />
      </div>
      {save.isPending && save.variables && <p role="status" className="text-xs text-muted-foreground">{t("alerts.channels.testing")}</p>}
      {result && <TestResult result={result} />}
    </form>
  );
}

export function TestResult({ result }: { result: AlertChannelTestResult | Error }) {
  const { t } = useTranslation();
  if (result instanceof Error) return <FormError error={result} />;
  return result.success ? (
    <p role="status" className="text-xs text-success-text">
      {t("alerts.channels.testOk", { status: result.status_code, ms: result.duration_ms })}
    </p>
  ) : (
    <p role="alert" className="text-xs text-destructive-text">
      {t("alerts.channels.testFailed", { error: result.error, status: result.status_code })}
    </p>
  );
}
