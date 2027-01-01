import { expect, it } from "vitest";
import type { SecurityRule } from "@/api/security";
import { findingTitle, ruleText, translatedRule } from "./rule-text";

it("puts what the rule found into the translated title", () => {
  const f = (rule_id: string, title: string) => ({ rule_id, title });
  expect(findingTitle(f("openlog.account-created", "Account created: mallory"), "tr")).toBe("Hesap oluşturuldu: mallory");
  expect(findingTitle(f("openlog.ssh-login-new-source", "SSH login from a new source: ada from 192.0.2.7"), "tr")).toBe("Yeni bir kaynaktan SSH girişi: ada, kaynak 192.0.2.7");
  expect(findingTitle(f("openlog.ssh-login-new-source", "SSH login that is not expected: ada from 192.0.2.7"), "tr")).toBe("Beklenmeyen SSH girişi: ada, kaynak 192.0.2.7");
  expect(findingTitle(f("openlog.sensor-cron", "Scheduled job modified: /etc/cron.d/x"), "tr")).toBe("Zamanlanmış iş değişti: /etc/cron.d/x");
  // A value is text, whatever it looks like.
  expect(findingTitle(f("openlog.account-created", "Account created: $& {user}"), "tr")).toBe("Hesap oluşturuldu: $& {user}");
  // The list of exceptions does not say which rule it was. Two sentences fit this one, and the closer one is meant.
  expect(findingTitle({ title: "Shell connected to 192.0.2.7:443 as www-data" }, "tr")).toBe("Kabuk 192.0.2.7:443 adresine bağlandı, kullanıcı www-data");
  // English, a rule of the organization, a finding of a scanner and a sentence this console does not know stay as they are.
  expect(findingTitle(f("openlog.account-created", "Account created: mallory"), "en")).toBe("Account created: mallory");
  expect(findingTitle(f("acme.own", "Account created: mallory"), "tr")).toBe("Account created: mallory");
  expect(findingTitle(f("openlog.account-created", "An account appeared"), "tr")).toBe("An account appeared");
});

it("translates a built-in rule and leaves one that only has its id", () => {
  const rule = { id: "openlog.sudo-refused", builtin: true, title: "sudo was refused", description: "d", false_positives: [] as string[] } as unknown as SecurityRule;
  expect(translatedRule(rule, "tr").title).toBe(ruleText("openlog.sudo-refused", "tr")!.title);
  expect(translatedRule({ ...rule, builtin: false }, "tr").title).toBe("sudo was refused");
});
