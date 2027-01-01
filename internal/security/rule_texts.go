package security

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/web/src/i18n"
)

// The titles of findings in the language of a message. They are stored in English, and what the rule filled in is taken out of the English sentence and put into the translated
// one, exactly as the consoles do (web/src/lib/rule-text.ts, mobile/lib/src/rule_text.dart). The texts are theirs too (web/src/i18n/rules.tr.json).

type ruleText struct {
	Title     string `json:"title"`
	FindingEN string `json:"finding_en"`
	Finding   string `json:"finding"`
	// In strict mode a finding can have another sentence.
	StrictEN string `json:"strict_en"`
	Strict   string `json:"strict"`

	sentences []ruleSentence
}

type ruleSentence struct {
	pattern    *regexp.Regexp
	names      []string
	translated string
}

var ruleWord = regexp.MustCompile(`\{(\w+)\}`)

func newRuleSentence(en, translated string) ruleSentence {
	s := ruleSentence{translated: translated}
	var b strings.Builder
	at := 0
	for _, m := range ruleWord.FindAllStringSubmatchIndex(en, -1) {
		b.WriteString(regexp.QuoteMeta(en[at:m[0]]) + `([\s\S]*)`)
		s.names = append(s.names, en[m[2]:m[3]])
		at = m[1]
	}
	s.pattern = regexp.MustCompile("^" + b.String() + regexp.QuoteMeta(en[at:]) + "$")
	return s
}

var ruleTexts = sync.OnceValue(func() map[string]*ruleText {
	out := map[string]*ruleText{}
	if json.Unmarshal(i18n.RulesTR, &out) != nil {
		return nil // TestRuleTranslations
	}
	for _, t := range out {
		t.sentences = []ruleSentence{newRuleSentence(t.FindingEN, t.Finding)}
		if t.StrictEN != "" && t.Strict != "" {
			t.sentences = append(t.sentences, newRuleSentence(t.StrictEN, t.Strict))
		}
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
	for _, x := range t.sentences {
		m := x.pattern.FindStringSubmatch(title)
		if m == nil {
			continue
		}
		values := map[string]string{}
		for i, n := range x.names {
			values[n] = m[i+1]
		}
		return ruleWord.ReplaceAllStringFunc(x.translated, func(p string) string {
			name := p[1 : len(p)-1]
			if w, ok := changeWords[values[name]]; ok && name == "Change" {
				return w
			}
			return values[name]
		})
	}
	return title // reworded since, or cut because it was too long
}

// rulesSaying are the built-in rules whose Turkish texts have a phrase in them, whatever the rule filled into the sentence.
func rulesSaying(phrase string) []string {
	out := []string{}
	lower := func(s string) string { return strings.ToLowerSpecial(unicode.TurkishCase, s) }
	if phrase = lower(strings.TrimSpace(phrase)); len(phrase) < 3 {
		return out
	}
	for id, t := range ruleTexts() {
		texts := []string{t.Title}
		for _, s := range []string{t.Finding, t.Strict} {
			if !strings.Contains(s, "{Change}") {
				texts = append(texts, s)
				continue
			}
			for _, w := range changeWords {
				texts = append(texts, strings.ReplaceAll(s, "{Change}", w))
			}
		}
		for _, s := range texts {
			// A phrase across a filled-in word is not found; one before, after or between them is.
			if slices.ContainsFunc(ruleWord.Split(lower(s), -1), func(part string) bool { return strings.Contains(part, phrase) }) {
				out = append(out, id)
				break
			}
		}
	}
	slices.Sort(out)
	return out
}

// RuleTitle is the title of a finding in a language, for the bot.
func RuleTitle(l notify.Lang, f *Finding) string { return findingTitle(l, f.RuleID, f.Title) }

// ruleTitle is the name of a built-in rule in a language.
func ruleTitle(l notify.Lang, ruleID, title string) string {
	if t := ruleTexts()[ruleID]; l == notify.LangTR && t != nil {
		return t.Title
	}
	return title
}
