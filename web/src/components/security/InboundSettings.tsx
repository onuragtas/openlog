// Who may reach hosts from the internet (docs/contracts/security-sensor.md §5, D-186). openlog cannot know which hosts are meant to be public, so the alerts are off until
// somebody has said who is expected; what connected in the last day shows what they would say.
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { ApiError } from "@/api/client";
import { securityInboundQuery, updateSecurityInbound, type SecurityInbound, type SecurityInboundSettings } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { WriteGuard } from "@/components/ReadOnly";
import { FormError } from "@/components/settings/common";
import { ErrorState } from "@/components/StateViews";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";

export function InboundSettings() {
  const q = useQuery(securityInboundQuery());
  if (q.isPending) return null;
  // An older server does not watch them.
  if (q.isError) return q.error instanceof ApiError && q.error.status === 404 ? null : <ErrorState error={q.error} onRetry={() => void q.refetch()} />;
  return <InboundForm inbound={q.data} />;
}

function InboundForm({ inbound }: { inbound: SecurityInbound }) {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [alerts, setAlerts] = useState(inbound.alerts_enabled);
  const [expected, setExpected] = useState(inbound.expected.join("\n"));
  const save = useMutation({
    mutationFn: (input: SecurityInboundSettings) => updateSecurityInbound(input),
    onSuccess: (next) => {
      setExpected(next.expected.join("\n"));
      void queryClient.invalidateQueries({ queryKey: securityInboundQuery().queryKey });
    },
  });
  return (
    <form
      data-testid="inbound-settings"
      onChange={() => save.isSuccess && save.reset()}
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ alerts_enabled: alerts, expected: expected.split("\n").filter((l) => l.trim()) });
      }}
    >
      <Section title={t("security.inbound.title")} description={t("security.inbound.hint")}>
        <label className="flex w-fit items-start gap-2 text-sm">
          <input type="checkbox" className="mt-1" checked={alerts} onChange={(e) => setAlerts(e.target.checked)} />
          <span>{t("security.inbound.alerts")}</span>
        </label>
        <Field id={`${id}-expected`} label={t("security.inbound.expected")} hint={t("security.inbound.expectedHint")} className="max-w-xl">
          <textarea
            id={`${id}-expected`}
            aria-describedby={`${id}-expected-hint`}
            rows={5}
            spellCheck={false}
            className="rounded-md border border-input bg-background px-3 py-2 font-mono text-sm shadow-xs"
            placeholder={"203.0.113.0/24\nany 25\nany 443 mail-1"}
            value={expected}
            onChange={(e) => setExpected(e.target.value)}
          />
        </Field>
        <div className="flex flex-wrap items-center gap-3">
          <WriteGuard>
            <Button type="submit" disabled={save.isPending}>
              {t("security.inbound.save")}
            </Button>
          </WriteGuard>
          <FormError error={save.error} />
          {save.isSuccess && (
            <p role="status" className="text-sm text-success-text">
              {t("security.settings.saved")}
            </p>
          )}
        </div>
        <details>
          <summary className="cursor-pointer text-sm font-medium">{t("security.inbound.seen", { count: inbound.seen.length })}</summary>
          {inbound.seen.length === 0 ? (
            <p className="mt-2 text-sm text-muted-foreground">{t("security.inbound.none")}</p>
          ) : (
            <Table mobile="stack" data-testid="inbound-seen">
              <TableHeader>
                <TableRow>
                  <TableHead>{t("security.inbound.host")}</TableHead>
                  <TableHead>{t("security.inbound.program")}</TableHead>
                  <TableHead>{t("security.inbound.unexpected")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {inbound.seen.map((s) => (
                  <TableRow key={`${s.host_id} ${s.program} ${s.port}`} className="align-top">
                    <TableCell className="[overflow-wrap:anywhere] whitespace-normal">{s.host_name || s.host_id}</TableCell>
                    <TableCell label={t("security.inbound.program")} className="font-mono text-xs [overflow-wrap:anywhere] whitespace-normal">
                      {s.program || "–"}:{s.port}
                    </TableCell>
                    <TableCell label={t("security.inbound.unexpected")} className="[overflow-wrap:anywhere] whitespace-normal">
                      {s.unexpected_count === 0 ? t("security.inbound.allExpected") : t("security.inbound.addresses", { count: s.unexpected_count, list: s.unexpected.join(", ") })}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </details>
      </Section>
    </form>
  );
}
