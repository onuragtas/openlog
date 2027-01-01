// Taking over what another tool knew: exceptions, what is expected, and notes, from one JSON file (docs/contracts/security-operations.md §14, D-185).
// The first step only says what would happen.
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { importSecurity, SECURITY_LISTS_KEY, type SecurityImportReport } from "@/api/security";
import { Field, Section } from "@/components/alerts/fields";
import { FormError } from "@/components/settings/common";
import { Button } from "@/components/ui/button";
import { translateOptional } from "@/i18n/dynamic";
import { importCounts, parseImport } from "@/lib/security-operations";
import { SecurityWrite } from "./parts";

const EXAMPLE = `{
  "format": "openlog-security-import",
  "version": 1,
  "exceptions": [
    {"rule_id": "openlog.sensor-web-account-shell", "host": "web-1", "item": "*", "reason": "Makes the PDF invoices", "expires_at": "2027-03-01"}
  ],
  "expected": [{"kind": "ssh_login", "user": "deploy", "network": "192.0.2.0/24", "reason": "CI"}],
  "outbound": [{"program": "/usr/bin/php", "destination": "203.0.113.7", "port": 443}],
  "ports": [{"port": 9100, "program": "/usr/bin/node_exporter"}],
  "decoy_users": ["svc-archive-old"],
  "notes": [{"scope": "host", "value": "web-1", "text": "Runs the shop"}]
}`;

export function ImportSection() {
  const { t } = useTranslation();
  const id = useId();
  const queryClient = useQueryClient();
  const [text, setText] = useState("");
  const file = parseImport(text);
  const run = useMutation({
    mutationFn: (dry: boolean) => {
      if (typeof file === "string") throw new Error(file);
      return importSecurity(file, dry);
    },
    onSuccess: (r) => {
      if (r.saved) void queryClient.invalidateQueries({ queryKey: SECURITY_LISTS_KEY });
    },
  });
  // What was looked at is not what is there any more.
  const change = (v: string) => {
    run.reset();
    setText(v);
  };
  const report = run.data;
  const ready = report && !report.saved && importCounts(report).length > 0;
  return (
    <Section title={t("security.import.title")} description={t("security.import.hint")}>
      <details>
        <summary className="cursor-pointer text-sm font-medium">{t("security.import.example")}</summary>
        <pre className="mt-2 overflow-x-auto rounded-lg border bg-muted/40 p-3 text-xs">{EXAMPLE}</pre>
        <p className="mt-1 text-xs text-muted-foreground">{t("security.import.exampleHint")}</p>
      </details>
      <SecurityWrite block>
        <form
          className="flex flex-col gap-4"
          data-testid="security-import"
          onSubmit={(e) => {
            e.preventDefault();
            run.mutate(!ready);
          }}
        >
          <Field id={`${id}-file`} label={t("security.import.file")}>
            <input
              id={`${id}-file`}
              type="file"
              accept=".json,application/json"
              className="text-sm"
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) void f.text().then(change);
              }}
            />
          </Field>
          <Field id={`${id}-text`} label={t("security.import.text")} error={typeof file === "string" && file !== "empty" ? t(`security.import.problems.${file}`) : undefined}>
            <textarea id={`${id}-text`} rows={6} spellCheck={false} autoCapitalize="off" className="rounded-md border border-input bg-background px-3 py-2 font-mono text-xs shadow-xs" value={text} onChange={(e) => change(e.target.value)} />
          </Field>
          <FormError error={run.error} />
          {report && <Report report={report} />}
          <div>
            <Button type="submit" disabled={run.isPending || typeof file === "string" || report?.saved}>
              {ready ? t("security.import.save") : t("security.import.check")}
            </Button>
          </div>
        </form>
      </SecurityWrite>
    </Section>
  );
}

function Report({ report: r }: { report: SecurityImportReport }) {
  const { t } = useTranslation();
  const counts = importCounts(r);
  return (
    <div role="status" className="flex flex-col gap-2 rounded-lg border bg-muted/40 p-3 text-sm" data-testid="import-report">
      <p className="font-medium">{counts.length === 0 ? t("security.import.nothing") : r.saved ? t("security.import.saved") : t("security.import.preview")}</p>
      {counts.length > 0 && (
        <ul className="list-disc pl-4">
          {counts.map(([k, n]) => (
            <li key={k}>
              {translateOptional(`security.import.lists.${k}`, k)}: {n}
            </li>
          ))}
        </ul>
      )}
      {r.accepted_findings > 0 && <p>{t(r.saved ? "security.import.accepted" : "security.import.wouldAccept", { count: r.accepted_findings })}</p>}
      {r.problems.length > 0 && (
        <div role="alert">
          <p className="font-medium">{t("security.import.wrong", { count: r.problems.length })}</p>
          <ul className="max-h-60 list-disc overflow-auto pl-4">
            {r.problems.map((p, i) => (
              <li key={i} className="[overflow-wrap:anywhere]">
                {t("security.import.entry", { list: translateOptional(`security.import.lists.${p.list}`, p.list), number: p.index + 1 })}: {p.problem}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
