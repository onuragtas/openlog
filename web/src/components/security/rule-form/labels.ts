// Words for what the server calls by a key (security.ruleForm.* in the locales).
import type { SecurityRuleProblem, SecurityRuleReason } from "@/api/security";
import { translateOptional } from "@/i18n/dynamic";
import i18n from "@/i18n/index";

/** A field of an event, or a name that somebody gave a value, as it is. */
export const fieldLabel = (name: string) => translateOptional(`security.ruleForm.fields.${name.replaceAll(".", "_")}`, name);
export const valueLabel = (value: string) => translateOptional(`security.ruleForm.values.${value}`, value);

/** What is missing, as a thing to add; the server's own words when there are none for it. */
export function problemText(p: SecurityRuleProblem): string {
  const key = `security.ruleForm.problems.${p.code}`;
  return i18n.exists(key) ? (i18n.t as unknown as (k: string, v: object) => string)(key, { message: p.message }) : p.message;
}

const quoted = (values: readonly string[]) => {
  const shown = values.slice(0, 4).map((v) => `"${valueLabel(v)}"`);
  return shown.join(` ${i18n.t("security.ruleForm.or")} `) + (values.length > shown.length ? " ..." : "");
};

/** Why a line does not match. */
export function reasonText(r: SecurityRuleReason): string {
  const t = i18n.t as unknown as (k: string, v: object) => string;
  const args = { field: fieldLabel(r.field), comparison: r.comparison ? t(`security.ruleForm.comparisons.${r.comparison}`, {}) : "", values: quoted(r.values), want: quoted(r.values), got: r.got };
  return t(`security.ruleForm.reasons.${r.code === "program" && !r.got ? "programNone" : r.code}`, args);
}
