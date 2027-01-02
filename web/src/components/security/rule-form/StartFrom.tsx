// What a new rule starts from: a line of the log, a template, or nothing.
import { useMutation, useQuery } from "@tanstack/react-query";
import { FileText, Search } from "lucide-react";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { convertSecurityRule, securityRuleLinesQuery, securityRuleTemplatesQuery, type SecurityRuleForm } from "@/api/security";
import { DateTimeText, FormError } from "@/components/settings/common";
import { EmptyState, ErrorState, LoadingState } from "@/components/StateViews";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { emptyForm } from "@/lib/security-rule";
import type { PreviewHours } from "./TryIt";

function useDelayed<T>(value: T, ms: number): T {
  const [late, setLate] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setLate(value), ms);
    return () => clearTimeout(timer);
  }, [value, ms]);
  return late;
}

function PickLine({ onStart }: { onStart: (form: SecurityRuleForm) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const [q, setQ] = useState("");
  const [program, setProgram] = useState("");
  const [hours, setHours] = useState<PreviewHours>(24);
  const late = useDelayed(`${q}\n${program}`, 400).split("\n");
  const lines = useQuery(securityRuleLinesQuery({ q: late[0]!.trim() || undefined, program: late[1]!.trim() || undefined, hours }));
  const use = useMutation({ mutationFn: (line: { program: string; message: string }) => convertSecurityRule({ line }), onSuccess: (r) => r.form && onStart(r.form) });
  return (
    <div className="flex flex-col gap-3" data-testid="pick-line">
      <div className="grid gap-3 sm:grid-cols-[1fr_12rem_auto]">
        <div className="relative flex flex-col gap-1.5">
          <Label htmlFor={`${id}-q`}>{t("security.ruleForm.start.search")}</Label>
          <Search className="pointer-events-none absolute bottom-2.5 left-2.5 size-4 text-muted-foreground" aria-hidden="true" />
          <Input id={`${id}-q`} type="search" autoFocus className="pl-8" maxLength={200} value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-program`}>{t("security.ruleForm.start.program")}</Label>
          <Input id={`${id}-program`} className="font-mono" maxLength={200} spellCheck={false} autoCapitalize="off" value={program} onChange={(e) => setProgram(e.target.value)} />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-hours`}>{t("security.ruleForm.start.period")}</Label>
          <NativeSelect id={`${id}-hours`} value={hours} onChange={(e) => setHours(Number(e.target.value) as PreviewHours)}>
            {([1, 24, 168] as const).map((h) => (
              <option key={h} value={h}>
                {t(`security.ruleForm.hours.h${h}`)}
              </option>
            ))}
          </NativeSelect>
        </div>
      </div>
      <FormError error={use.error} />
      {lines.isPending ? (
        <LoadingState />
      ) : lines.isError ? (
        <ErrorState error={lines.error} onRetry={() => void lines.refetch()} />
      ) : lines.data.length === 0 ? (
        <EmptyState>{t("security.ruleForm.start.none")}</EmptyState>
      ) : (
        <ul className="flex max-h-[28rem] flex-col divide-y overflow-auto rounded-lg border">
          {lines.data.map((l, i) => (
            <li key={i}>
              <button type="button" disabled={use.isPending} className="flex w-full flex-col gap-1 px-3 py-2 text-left hover:bg-accent" data-testid="start-line" onClick={() => use.mutate({ program: l.program, message: l.message })}>
                <span className="flex flex-wrap gap-x-2 text-xs text-muted-foreground">
                  <span className="font-mono font-medium text-foreground">{l.program}</span>
                  <span>{l.host_name || l.host_id}</span>
                  <DateTimeText value={l.at} relative />
                  {l.similar > 1 && <span>{t("security.ruleForm.start.similar", { count: l.similar })}</span>}
                </span>
                <span className="line-clamp-3 font-mono text-xs [overflow-wrap:anywhere]">{l.message}</span>
                <span className="sr-only">{t("security.ruleForm.start.use")}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

const card = "flex h-full w-full flex-col gap-1 rounded-lg border bg-background p-3 text-left hover:border-primary hover:bg-accent aria-pressed:border-primary";

export function StartFrom({ onStart }: { onStart: (form: SecurityRuleForm) => void }) {
  const { t, i18n } = useTranslation();
  const [picking, setPicking] = useState(false);
  const templates = useQuery(securityRuleTemplatesQuery(i18n.resolvedLanguage === "tr" ? "tr" : "en"));
  return (
    <section className="flex flex-col gap-4 rounded-xl border bg-card p-4" data-testid="rule-start">
      <h3 className="font-medium">{t("security.ruleForm.start.title")}</h3>
      <ul className="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
        <li>
          <button type="button" className={card} aria-pressed={picking} onClick={() => setPicking(!picking)}>
            <span className="flex items-center gap-2 text-sm font-medium">
              <FileText className="size-4 text-primary" aria-hidden="true" />
              {t("security.ruleForm.start.line")}
            </span>
            <span className="text-xs text-muted-foreground">{t("security.ruleForm.start.lineHint")}</span>
          </button>
        </li>
        {!picking &&
          templates.data?.map((x) => (
            <li key={x.id}>
              <button type="button" className={card} onClick={() => onStart(x.form)} data-testid={`template-${x.id}`}>
                <span className="text-sm font-medium">{x.name}</span>
                <span className="text-xs text-muted-foreground">{x.description}</span>
              </button>
            </li>
          ))}
        {!picking && (
          <li>
            <button type="button" className={card} onClick={() => onStart(emptyForm())}>
              <span className="text-sm font-medium">{t("security.ruleForm.start.empty")}</span>
              <span className="text-xs text-muted-foreground">{t("security.ruleForm.start.emptyHint")}</span>
            </button>
          </li>
        )}
      </ul>
      {picking && <PickLine onStart={onStart} />}
    </section>
  );
}
