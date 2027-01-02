// Step 3: what the rule would have done with what is stored, and what it makes of a line somebody pastes. Everything here comes from the server, which
// tries the rule with the code that evaluates it.
import { Check, X } from "lucide-react";
import { useId, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { SecurityRulePreview, SecurityRulePreviewExample, SecurityRulePreviewLine, SecurityRulePreviewRun, SecurityRuleTest } from "@/api/security";
import { DateTimeText } from "@/components/settings/common";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { translateOptional } from "@/i18n/dynamic";
import i18n from "@/i18n/index";
import { formatNumber } from "@/lib/format";
import { expectedOf, withSample } from "@/lib/security-rule";
import { cn } from "@/lib/utils";
import { SecuritySeverityBadge } from "../parts";
import { LineText } from "./Line";
import { reasonText } from "./labels";

export type PreviewHours = 1 | 24 | 168;

const stamp = (iso: string, locale: string) => new Intl.DateTimeFormat(locale, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }).format(new Date(iso));

/** The result in one sentence. */
export function useVerdict(run: SecurityRulePreviewRun | null | undefined, hours: PreviewHours, log: boolean): { text: string; tone: "good" | "warn" | "quiet" } | null {
  const { t, i18n } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  if (!run) return null;
  const period = t(`security.ruleForm.inHours.h${hours}`);
  const lines = (count: number) => t(log ? "security.ruleForm.try.line" : "security.ruleForm.try.event", { count });
  switch (run.verdict) {
    case "too_many":
      return { tone: "warn", text: t("security.ruleForm.try.tooMany", { findings: t("security.ruleForm.try.finding", { count: run.findings_per_day }) }) };
    case "learning":
      return { tone: "good", text: t("security.ruleForm.try.learning", { period, count: run.findings, formatted: formatNumber(run.findings, locale) }) };
    case "fine":
      return { tone: "good", text: t("security.ruleForm.try.fine", { period, findings: t("security.ruleForm.try.finding", { count: run.findings }), lines: lines(run.reported) }) };
    case "no_events":
      return { tone: "warn", text: t("security.ruleForm.try.no_events") };
    default:
      return { tone: "quiet", text: run.matched > 0 ? t("security.ruleForm.try.nothingRepeat", { period, lines: lines(run.matched) }) : t("security.ruleForm.try.nothing", { period }) };
  }
}

function Histogram({ run }: { run: SecurityRulePreviewRun }) {
  const { t } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const top = Math.max(1, ...run.buckets.map((b) => b.count));
  return (
    <figure className="flex flex-col gap-1">
      <figcaption className="text-xs text-muted-foreground">{t("security.ruleForm.try.chart")}</figcaption>
      <div className="flex h-16 items-end gap-0.5 border-b" role="img" aria-label={`${t("security.ruleForm.try.chart")}: ${run.buckets.filter((b) => b.count > 0).map((b) => `${stamp(b.at, locale)}: ${b.count}`).join(", ")}`} data-testid="preview-histogram">
        {run.buckets.map((b) => (
          <div key={b.at} title={`${stamp(b.at, locale)}: ${formatNumber(b.count, locale)}`} className="flex h-full flex-1 items-end">
            <div className="w-full rounded-t-sm bg-primary" style={{ height: b.count === 0 ? 0 : `${Math.max(6, (b.count / top) * 100)}%` }} />
          </div>
        ))}
      </div>
      <div className="flex justify-between text-xs text-muted-foreground">
        <span>{stamp(run.from, locale)}</span>
        <span>{stamp(run.to, locale)}</span>
      </div>
    </figure>
  );
}

function FindingCard({ run }: { run: SecurityRulePreviewRun }) {
  const { t } = useTranslation();
  const g = run.groups[0];
  if (!g) return null;
  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-1 2xl:grid-cols-2">
      <section className="min-w-0">
        <h4 className="mb-1 text-xs text-muted-foreground">{t("security.ruleForm.try.findingCard")}</h4>
        <div className="flex flex-col gap-1.5 rounded-lg border bg-card p-3 shadow-xs" data-testid="preview-finding">
          <div className="flex flex-wrap items-center gap-2">
            <SecuritySeverityBadge severity={g.severity} />
            <span className="text-xs text-muted-foreground">{g.host_name || g.host_id}</span>
          </div>
          <p className="text-sm font-medium [overflow-wrap:anywhere]">{g.title}</p>
          {g.item && <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{g.item}</p>}
          <p className="text-xs text-muted-foreground">
            {t("security.ruleForm.try.times", { count: g.count })}, <DateTimeText value={g.last_at} relative />
          </p>
        </div>
        {run.findings > 1 && <p className="mt-1 text-xs text-muted-foreground">{t("security.ruleForm.try.more", { count: run.findings - 1 })}</p>}
      </section>
      {g.message && (
        <section className="min-w-0">
          <h4 className="mb-1 text-xs text-muted-foreground">{t("security.ruleForm.try.message")}</h4>
          <p className="rounded-lg rounded-tl-none bg-muted px-3 py-2 text-xs whitespace-pre-wrap [overflow-wrap:anywhere]" data-testid="preview-message">
            {g.message}
          </p>
        </section>
      )}
    </div>
  );
}

function SampleButtons({ line, tests, onTests }: { line: SecurityRulePreviewLine; tests: SecurityRuleTest[]; onTests: (tests: SecurityRuleTest[]) => void }) {
  const { t } = useTranslation();
  const now = expectedOf(tests, line.test);
  return (
    <span className="inline-flex gap-1">
      {(["match", "clean"] as const).map((e) => (
        <Button key={e} type="button" size="sm" variant={now === e ? "secondary" : "ghost"} className="h-7 px-2 font-normal" aria-pressed={now === e} onClick={() => onTests(withSample(tests, line.test, e))}>
          {t(e === "match" ? "security.ruleForm.try.shouldMatch" : "security.ruleForm.try.shouldNot")}
        </Button>
      ))}
    </span>
  );
}

function Examples({ title, list, tests, onTests, showReasons }: { title: string; list: SecurityRulePreviewExample[]; tests: SecurityRuleTest[]; onTests: ((tests: SecurityRuleTest[]) => void) | null; showReasons?: boolean }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  if (list.length === 0) return null;
  const shown = all ? list : list.slice(0, 3);
  return (
    <section>
      <h4 className="mb-1 text-sm font-medium">{title}</h4>
      <ul className="flex flex-col divide-y rounded-lg border">
        {shown.map((x, i) => (
          <li key={i} className="flex flex-col gap-1 px-3 py-2" data-testid={showReasons ? "missed-line" : "matched-line"}>
            <div className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
              <DateTimeText value={x.at} relative />
              <span>{x.host_name || x.host_id}</span>
              {x.program && <span className="font-mono">{x.program}</span>}
            </div>
            <LineText line={x} />
            {showReasons && x.reasons[0] && <p className="text-xs text-muted-foreground">{reasonText(x.reasons[0])}</p>}
            {onTests && <SampleButtons line={x} tests={tests} onTests={onTests} />}
          </li>
        ))}
      </ul>
      {list.length > shown.length && (
        <Button type="button" variant="link" size="sm" className="px-0" onClick={() => setAll(true)}>
          {t("security.ruleForm.try.showAll", { count: list.length - shown.length })}
        </Button>
      )}
    </section>
  );
}

/** What the rule makes of one line, and why. */
export function LineResult({ line }: { line: SecurityRulePreviewLine }) {
  const { t } = useTranslation();
  const repeat = line.reasons.find((r) => r.code === "repeat");
  return (
    <div className={cn("flex flex-col gap-1 rounded-md border-l-4 bg-muted/40 px-3 py-2 text-sm", line.match ? "border-success" : "border-destructive")} data-testid="line-result">
      <LineText line={line} />
      {line.match ? (
        <p className="flex items-center gap-1.5 font-medium text-success-text">
          <Check className="size-4 shrink-0" aria-hidden="true" />
          {repeat ? t("security.ruleForm.try.yesCounts", { count: Number(repeat.got) }) : t("security.ruleForm.try.yes")}
        </p>
      ) : (
        <>
          <p className="flex items-center gap-1.5 font-medium text-destructive-text">
            <X className="size-4 shrink-0" aria-hidden="true" />
            {t("security.ruleForm.try.no")}
          </p>
          <ul className="list-disc pl-5 [overflow-wrap:anywhere]">
            {line.reasons.slice(0, 5).map((r, i) => (
              <li key={i}>{reasonText(r)}</li>
            ))}
          </ul>
        </>
      )}
      {line.match && line.title && <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{line.title}</p>}
    </div>
  );
}

function Samples({ preview, tests, onTests }: { preview: SecurityRulePreview; tests: SecurityRuleTest[]; onTests: (tests: SecurityRuleTest[]) => void }) {
  const { t } = useTranslation();
  return (
    <details open={preview.tests.some((x) => !x.ok) || undefined}>
      <summary className="cursor-pointer text-sm font-medium">
        {t("security.ruleForm.try.samples")} <span className="font-normal text-muted-foreground tabular-nums">({tests.length})</span>
      </summary>
      <p className="mt-1 text-xs text-muted-foreground">{t("security.ruleForm.try.samplesHint")}</p>
      {preview.tests.length === tests.length && tests.length > 0 && (
        <ul className="mt-2 flex flex-col divide-y rounded-lg border">
          {preview.tests.map((x, i) => (
            <li key={i} className="flex items-start gap-2 px-3 py-2" data-testid="rule-sample">
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <p className="flex flex-wrap items-center gap-2 text-xs">
                  <Badge variant="outline">{t(x.expect === "match" ? "security.ruleForm.try.sampleMatch" : "security.ruleForm.try.sampleClean")}</Badge>
                  <span className={x.ok ? "text-success-text" : "font-medium text-destructive-text"}>{t(x.ok ? "security.ruleForm.try.sampleOk" : "security.ruleForm.try.sampleWrong")}</span>
                </p>
                <LineText line={x} />
                {!x.ok && x.reasons[0] && x.reasons[0].code !== "repeat" && <p className="text-xs text-muted-foreground">{reasonText(x.reasons[0])}</p>}
              </div>
              <Button type="button" variant="ghost" size="icon" className="size-7" aria-label={`${t("security.ruleForm.remove")}: ${x.text}`} onClick={() => onTests(tests.filter((_, j) => j !== i))}>
                <X aria-hidden="true" />
              </Button>
            </li>
          ))}
        </ul>
      )}
    </details>
  );
}

export function TryIt({
  preview,
  hours,
  log,
  missing,
  status,
  controls,
  pasted,
  onPasted,
  tests,
  onTests,
}: {
  preview: SecurityRulePreview | undefined;
  hours: PreviewHours;
  log: boolean;
  missing: readonly string[];
  /** A failure of the preview itself. */
  status: ReactNode;
  controls: ReactNode;
  pasted: string;
  onPasted: (v: string) => void;
  tests: SecurityRuleTest[];
  /** null: the samples cannot be changed here, because the rule is open as YAML. */
  onTests: ((tests: SecurityRuleTest[]) => void) | null;
}) {
  const { t } = useTranslation();
  const locale = i18n.resolvedLanguage ?? "en";
  const id = useId();
  const run = preview?.run;
  const verdict = useVerdict(run, hours, log);
  const partial = run && run.limit !== "";
  return (
    <div className="flex flex-col gap-4">
      {controls}
      {status}
      {missing.length > 0 && (
        <div role="status" className="rounded-lg border bg-muted/50 px-3 py-2 text-sm" data-testid="preview-missing">
          <p className="font-medium">{t("security.ruleForm.try.broken")}</p>
          <ul className="list-disc pl-5">
            {missing.map((m) => (
              <li key={m} className="[overflow-wrap:anywhere]">
                {m}
              </li>
            ))}
          </ul>
        </div>
      )}
      {run && verdict && (
        <>
          <p
            role="status"
            data-testid="preview-verdict"
            className={cn("rounded-lg border px-3 py-2 text-sm font-medium", verdict.tone === "good" && "border-success/50 bg-success/10", verdict.tone === "warn" && "border-warning/60 bg-warning/15", verdict.tone === "quiet" && "bg-muted/50")}
          >
            {verdict.text}
          </p>
          {(partial || run.notes.length > 0) && (
            <ul className="flex flex-col gap-1 text-xs text-muted-foreground" data-testid="preview-notes">
              {partial && <li>{t("security.ruleForm.try.partial", { from: stamp(run.covered_from, locale), to: stamp(run.covered_to, locale) })}</li>}
              {run.notes.map((n) => (
                <li key={n.code}>{n.count > 0 ? (i18n.t as unknown as (k: string, v: object) => string)(`security.ruleForm.try.notes.${n.code}`, { count: n.count }) : translateOptional(`security.ruleForm.try.notes.${n.code}`, n.code)}</li>
              ))}
            </ul>
          )}
          {run.reported > 0 && <Histogram run={run} />}
          <FindingCard run={run} />
        </>
      )}
      {log && (
        <div className="flex flex-col gap-1.5">
          <Label htmlFor={`${id}-own`}>{t("security.ruleForm.try.own")}</Label>
          <textarea
            id={`${id}-own`}
            rows={2}
            className="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs pointer-coarse:text-base"
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
            aria-describedby={`${id}-own-hint`}
            value={pasted}
            onChange={(e) => onPasted(e.target.value)}
          />
          <p id={`${id}-own-hint`} className="text-xs text-muted-foreground">
            {t("security.ruleForm.try.ownHint")}
          </p>
          {pasted.trim() !== "" &&
            missing.length === 0 &&
            preview?.lines.map((l, i) => (
              <div key={i} className="flex flex-col gap-1">
                <LineResult line={l} />
                {onTests && <SampleButtons line={l} tests={tests} onTests={onTests} />}
              </div>
            ))}
        </div>
      )}
      {run && <Examples title={t("security.ruleForm.try.matches")} list={run.examples} tests={tests} onTests={onTests} />}
      {run && <Examples showReasons title={t("security.ruleForm.try.missed")} list={run.missed} tests={tests} onTests={onTests} />}
      {preview && onTests && <Samples preview={preview} tests={tests} onTests={onTests} />}
    </div>
  );
}
