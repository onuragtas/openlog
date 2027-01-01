package security

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"testing"
)

// The consoles show the built-in rules in Turkish from web/src/i18n/rules.tr.json, by id, and fall back to the English of
// the rule file. A rule that is added or reworded without its translation fails here.
func TestRuleTranslations(t *testing.T) {
	src, err := os.ReadFile("../../web/src/i18n/rules.tr.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]struct {
		Title          string   `json:"title"`
		FindingEN      string   `json:"finding_en"`
		StrictEN       string   `json:"strict_en"`
		Strict         string   `json:"strict"`
		Finding        string   `json:"finding"`
		Description    string   `json:"description"`
		Remediation    string   `json:"remediation"`
		FalsePositives []string `json:"false_positives"`
	}
	if err := json.Unmarshal(src, &texts); err != nil {
		t.Fatal(err)
	}
	rules, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	placeholder := regexp.MustCompile(`\{\w+\}`)
	fields := func(s string) []string {
		out := placeholder.FindAllString(s, -1)
		slices.Sort(out)
		return out
	}
	for _, b := range rules {
		r := b.rule
		text, ok := texts[r.ID]
		if !ok {
			t.Errorf("%s has no translation", r.ID)
			continue
		}
		delete(texts, r.ID)
		if text.FindingEN != r.FindingTitle {
			t.Errorf("%s: the translation is of %q, and the title is %q now", r.ID, text.FindingEN, r.FindingTitle)
		}
		if !slices.Equal(fields(text.Finding), fields(r.FindingTitle)) {
			t.Errorf("%s: %q does not name what %q does", r.ID, text.Finding, r.FindingTitle)
		}
		// In strict mode a finding can have another sentence.
		if r.Expected != nil && r.Expected.FindingTitle != r.FindingTitle {
			if text.StrictEN != r.Expected.FindingTitle || !slices.Equal(fields(text.Strict), fields(text.StrictEN)) {
				t.Errorf("%s: the sentence of the strict mode is %q, and the translation is %q of %q", r.ID, r.Expected.FindingTitle, text.Strict, text.StrictEN)
			}
		}
		if text.Title == "" || text.Description == "" || text.Remediation == "" || len(text.FalsePositives) != len(r.FalsePositives) {
			t.Errorf("%s: a part of the translation is missing", r.ID)
		}
	}
	for id := range texts {
		t.Errorf("%s is translated and is not a rule", id)
	}
}
