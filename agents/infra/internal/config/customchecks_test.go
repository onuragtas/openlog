package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const customChecksYAML = `
custom_checks:
  databases:
    - name: shop
      engine: postgresql
      endpoint: 127.0.0.1:5432
      database: shop
      username: openlog_check
      password: env:OPENLOG_CHECK_PASSWORD
  definitions: DEFS
`

const definitionsYAML = `
checks:
  - name: wallet-balance
    title: Balance does not match its transactions
    severity: critical
    database: shop
    columns: [{name: id}, {name: owner, mask: hash}]
    interval: 10m
    query: SELECT id, owner FROM wallet
`

func TestCustomChecks(t *testing.T) {
	load := func(cfgFrom, cfgTo, defFrom, defTo string) (*Config, error) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "checks.yaml")
		if err := os.WriteFile(path, []byte(strings.Replace(definitionsYAML, defFrom, defTo, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg := Default()
		if err := Parse([]byte(strings.Replace(strings.Replace(customChecksYAML, cfgFrom, cfgTo, 1), "DEFS", path, 1)), cfg); err != nil {
			t.Fatal(err)
		}
		return cfg, cfg.Validate(false)
	}
	cfg, err := load("", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if d := cfg.CustomChecks.Databases[0]; d.SQLFromOpenlog || d.EffectiveValues() != "shown" {
		t.Errorf("defaults: %+v", d)
	}
	if c := cfg.CustomChecks.Checks[0]; c.Definition.Kind != "rows" || c.Definition.IntervalSeconds != 600 || c.Definition.Columns[1].Mask != "hash" {
		t.Errorf("%+v", c)
	}
	for want, change := range map[string][4]string{
		"databases[0].name":     {"name: shop", "name: My Shop"},
		"databases[0].engine":   {"engine: postgresql", "engine: oracle"},
		"databases[0].endpoint": {"127.0.0.1:5432", "localhost"},
		"databases[0].username": {"username: openlog_check", "username: ''"},
		"databases[0].values":   {"      username", "      values: all\n      username"},
		"max_timeout":           {"      username", "      max_timeout: 2m\n      username"},
		"is not in custom":      {"", "", "database: shop", "database: other"},
		"severity":              {"", "", "severity: critical", "severity: bad"},
		"must be one SELECT":    {"", "", "SELECT id", "UPDATE id"},
		"interval_seconds":      {"", "", "interval: 10m", "interval: 10s"},
		"whole seconds":         {"", "", "interval: 10m", "interval: 61500ms"},
		"checks[0].name":        {"", "", "name: wallet-balance", "name: 'Wallet balance'"},
		"field unknown":         {"", "", "title:", "unknown:"},
	} {
		if _, err := load(change[0], change[1], change[2], change[3]); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	cfg, _ = load("      username", "      sql_from_openlog: true\n      username", "", "")
	if w := strings.Join(cfg.Warnings(), "\n"); !strings.Contains(w, "can read everything") {
		t.Errorf("%s", w)
	}
}
