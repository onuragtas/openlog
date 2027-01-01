// The built-in security rules in the reader's language. Rules and findings come from the server in English; what openlog wrote itself is
// translated here by the id of the rule (i18n/rules.tr.json, kept complete by internal/security/rules_i18n_test.go), and everything
// else, such as a rule of the organization, stays as it came.
import type { SecurityRule } from "@/api/security";
import tr from "@/i18n/rules.tr.json";

interface RuleText {
  title: string;
  finding_en: string;
  finding: string;
  /** In strict mode a finding can have another sentence (internal/security/sigma.go ExpectedRule). */
  strict_en?: string;
  strict?: string;
  description: string;
  remediation: string;
  false_positives: string[];
}

const TEXTS: Record<string, Record<string, RuleText>> = { tr };

/** Values that are words of openlog's own, and not of the host. */
const WORDS: Record<string, Record<string, string>> = {
  tr: { added: "eklendi", modified: "değişti", removed: "silindi", "many at once": "bir seferde çok sayıda", "a service": "bir servis" },
};

export const ruleText = (ruleId: string, lang: string): RuleText | undefined => TEXTS[lang]?.[ruleId];

const PLACEHOLDER = /\{(\w+)\}/g;
const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** The English sentences of a rule, each with its translation. */
const sentencesOf = (t: RuleText): [string, string][] => [[t.finding_en, t.finding], ...(t.strict_en && t.strict ? [[t.strict_en, t.strict] as [string, string]] : [])];

/** Where only the title is known, as in the list of exceptions, the rule is the one whose sentence has the most in common with it. */
function ruleOfTitle(title: string, lang: string): RuleText | undefined {
  const literal = (sentence: string) => sentence.replace(PLACEHOLDER, "").length;
  return Object.values(TEXTS[lang] ?? {})
    .flatMap((t) => sentencesOf(t).map(([en]) => ({ t, en })))
    .filter((x) => patternOf(x.en).test(title))
    .sort((a, b) => literal(b.en) - literal(a.en))[0]?.t;
}

const patternOf = (sentence: string) => new RegExp(`^${sentence.split(PLACEHOLDER).map((part, i) => (i % 2 ? "([\\s\\S]*)" : escape(part))).join("")}$`);

/** The title of a finding: what the rule filled in is taken out of the English sentence and put into the translated one. */
export function findingTitle(f: { rule_id?: string; title: string }, lang: string): string {
  const text = f.rule_id === undefined ? ruleOfTitle(f.title, lang) : ruleText(f.rule_id, lang);
  if (!text) return f.title;
  for (const [sentence, translated] of sentencesOf(text)) {
    const match = patternOf(sentence).exec(f.title);
    if (!match) continue;
    const names = [...sentence.matchAll(PLACEHOLDER)].map((m) => m[1]!);
    const values = new Map(names.map((n, i) => [n, match[i + 1]!]));
    return translated.replace(PLACEHOLDER, (_, n: string) => (n === "Change" ? WORDS[lang]?.[values.get(n)!] : undefined) ?? values.get(n) ?? "");
  }
  return f.title; // reworded since, or cut because it was too long
}

/** A rule with the texts openlog wrote in the reader's language. */
export function translatedRule(rule: SecurityRule, lang: string): SecurityRule {
  const text = rule.builtin ? ruleText(rule.id, lang) : undefined;
  return text ? { ...rule, title: text.title, description: text.description, false_positives: text.false_positives } : rule;
}
