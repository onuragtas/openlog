package security

import (
	"bytes"
	"embed"
	"fmt"
	"path"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

//go:embed check_templates/*.yml
var checkTemplateFiles embed.FS

// CheckTemplate is a query to start from. Its tables are invented; who uses it puts in their own.
type CheckTemplate struct {
	ID              string               `yaml:"id" json:"id"`
	Name            Text                 `yaml:"name" json:"name"`
	Description     Text                 `yaml:"description" json:"description"`
	Severity        string               `yaml:"severity" json:"severity"`
	Kind            string               `yaml:"kind" json:"kind"`
	Columns         []customcheck.Column `yaml:"columns" json:"columns"`
	Operator        string               `yaml:"operator" json:"operator"`
	Threshold       float64              `yaml:"threshold" json:"threshold"`
	IntervalSeconds int                  `yaml:"interval_seconds" json:"interval_seconds"`
	// SQL by engine: postgresql, mysql.
	SQL     map[string]string `yaml:"sql" json:"sql"`
	Example yaml.Node         `yaml:"example" json:"-"`
}

// CheckTemplates returns the templates. A broken one cannot be released: TestCheckTemplates fails.
var CheckTemplates = sync.OnceValues(func() ([]CheckTemplate, error) {
	files, err := checkTemplateFiles.ReadDir("check_templates")
	if err != nil {
		return nil, err
	}
	out := make([]CheckTemplate, 0, len(files))
	for _, f := range files {
		src, err := checkTemplateFiles.ReadFile(path.Join("check_templates", f.Name()))
		if err != nil {
			return nil, err
		}
		var t CheckTemplate
		dec := yaml.NewDecoder(bytes.NewReader(src))
		dec.KnownFields(true)
		if err := dec.Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), err)
		}
		out = append(out, t)
	}
	return out, nil
})
