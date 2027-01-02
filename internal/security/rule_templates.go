package security

import (
	"bytes"
	"embed"
	"fmt"
	"path"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed rule_templates/*.yml
var ruleTemplateFiles embed.FS

type ruleTemplate struct {
	ID          string `yaml:"id"`
	Name        Text   `yaml:"name"`
	Description Text   `yaml:"description"`
	Title       Text   `yaml:"title"`
	Finding     Text   `yaml:"finding"`
	Remediation Text   `yaml:"remediation"`
	Rule        string `yaml:"rule"`
}

// RuleTemplate is a rule to start from, in one language.
type RuleTemplate struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Form        *RuleForm `json:"form"`
}

// A broken one cannot be released: TestRuleTemplates fails.
var ruleTemplates = sync.OnceValues(func() ([]ruleTemplate, error) {
	files, err := ruleTemplateFiles.ReadDir("rule_templates")
	if err != nil {
		return nil, err
	}
	out := make([]ruleTemplate, 0, len(files))
	for _, f := range files {
		src, err := ruleTemplateFiles.ReadFile(path.Join("rule_templates", f.Name()))
		if err != nil {
			return nil, err
		}
		var t ruleTemplate
		dec := yaml.NewDecoder(bytes.NewReader(src))
		dec.KnownFields(true)
		if err := dec.Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), err)
		}
		out = append(out, t)
	}
	return out, nil
})

// RuleTemplates returns the rules to start from, with the texts of a finding in the language they will be read in.
func RuleTemplates(language string) ([]RuleTemplate, error) {
	list, err := ruleTemplates()
	if err != nil {
		return nil, err
	}
	out := make([]RuleTemplate, 0, len(list))
	for _, t := range list {
		in := func(x Text) string {
			if language == "tr" {
				return x.TR
			}
			return x.EN
		}
		f, reason := FormOf(t.Rule, true)
		if reason != "" {
			return nil, fmt.Errorf("rule template %s: %s", t.ID, reason)
		}
		f.Title, f.FindingTitle, f.Remediation = in(t.Title), in(t.Finding), in(t.Remediation)
		out = append(out, RuleTemplate{ID: t.ID, Name: in(t.Name), Description: in(t.Description), Form: f})
	}
	return out, nil
}
