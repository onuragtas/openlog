package security

import (
	"encoding/json"
	"regexp"
	"strings"
	"sync"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/web/src/i18n"
)

// The titles of findings in the language of a message. They are stored in English, and what the rule filled in is taken out of the English sentence and put into the translated
// one, exactly as the consoles do (web/src/lib/rule-text.ts, mobile/lib/src/rule_text.dart). The texts are theirs too (web/src/i18n/rules.tr.json).

type ruleText struct {
	FindingEN string `json:"finding_en"`
	Finding   string `json:"finding"`

	pattern *regexp.Regexp
	names   []string
}

var ruleWord = regexp.MustCompile(`\{(\w+)\}`)

var ruleTexts = sync.OnceValue(func() map[string]*ruleText {
	out := map[string]*ruleText{}
	if json.Unmarshal(i18n.RulesTR, &out) != nil {
		return nil // TestRuleTranslations
	}
	for _, t := range out {
		var b strings.Builder
		at := 0
		b.WriteString("^")
		for _, m := range ruleWord.FindAllStringSubmatchIndex(t.FindingEN, -1) {
			b.WriteString(regexp.QuoteMeta(t.FindingEN[at:m[0]]) + `([\s\S]*)`)
			t.names = append(t.names, t.FindingEN[m[2]:m[3]])
			at = m[1]
		}
		b.WriteString(regexp.QuoteMeta(t.FindingEN[at:]) + "$")
		t.pattern = regexp.MustCompile(b.String())
	}
	return out
})

// changeWords are values that are words of openlog's own.
var changeWords = map[string]string{ChangeAdded: "eklendi", ChangeModified: "değişti", ChangeRemoved: "silindi"}

// findingTitle translates the title of a built-in rule's finding. Any other stays as it is.
func findingTitle(l notify.Lang, ruleID, title string) string {
	if l != notify.LangTR {
		return title
	}
	t := ruleTexts()[ruleID]
	if t == nil {
		return title
	}
	m := t.pattern.FindStringSubmatch(title)
	if m == nil {
		return title // reworded since, or cut because it was too long
	}
	values := map[string]string{}
	for i, n := range t.names {
		values[n] = m[i+1]
	}
	return ruleWord.ReplaceAllStringFunc(t.Finding, func(p string) string {
		name := p[1 : len(p)-1]
		if w, ok := changeWords[values[name]]; ok && name == "Change" {
			return w
		}
		return values[name]
	})
}

// RuleTitle is the title of a finding in a language, for the bot.
func RuleTitle(l notify.Lang, f *Finding) string { return findingTitle(l, f.RuleID, f.Title) }
