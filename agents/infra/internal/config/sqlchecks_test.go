package config

import (
	"strings"
	"testing"
	"time"
)

const goodSQLCheck = `
sql_checks:
  - name: paid-without-payment
    engine: postgresql
    endpoint: 127.0.0.1:5432
    database: shop
    username: openlog_check
    password: env:OPENLOG_CHECK_PASSWORD
    query: |
      -- every paid order has a payment
      SELECT o.id FROM orders o LEFT JOIN payments p ON p.order_id = o.id WHERE o.paid AND p.id IS NULL;
`

func TestSQLChecks(t *testing.T) {
	cfg := Default()
	cfg.LicenseKey, cfg.Endpoint = "x", "http://127.0.0.1:4318"
	if err := Parse([]byte(goodSQLCheck), cfg); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(true); err != nil {
		t.Fatal(err)
	}
	c := cfg.SQLChecks[0]
	if c.EffectiveInterval() != 5*time.Minute || c.EffectiveTimeout() != 5*time.Second || c.EffectiveMaxRows() != 1000 || strings.HasSuffix(c.Statement(), ";") {
		t.Errorf("%+v", c)
	}
	for name, change := range map[string][2]string{
		"sql_checks[0].name":     {"paid-without-payment", "Paid Orders"},
		"sql_checks[0].engine":   {"engine: postgresql", "engine: oracle"},
		"sql_checks[0].endpoint": {"127.0.0.1:5432", "localhost"},
		"sql_checks[0].database": {"database: shop", "database: ''"},
		"sql_checks[0].username": {"username: openlog_check", "username: ''"},
		"sql_checks[0].password": {"env:OPENLOG_CHECK_PASSWORD", "file:relative"},
		"sql_checks[0].query":    {"SELECT o.id", "DELETE o.id"},
		"sql_checks[0].interval": {"    query:", "    interval: 1s\n    query:"},
		"sql_checks[0].timeout":  {"    query:", "    timeout: 2m\n    query:"},
		"sql_checks[0].max_rows": {"    query:", "    max_rows: 1000000\n    query:"},
	} {
		cfg := Default()
		cfg.LicenseKey, cfg.Endpoint = "x", "http://127.0.0.1:4318"
		if err := Parse([]byte(strings.Replace(goodSQLCheck, change[0], change[1], 1)), cfg); err != nil {
			t.Fatal(err)
		}
		if err := cfg.Validate(true); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The name is what a metric and an alert are about.
	cfg.SQLChecks = append(cfg.SQLChecks, c)
	if err := cfg.Validate(true); err == nil || !strings.Contains(err.Error(), "used twice") {
		t.Errorf("two checks with one name: %v", err)
	}
	cfg.SQLChecks[0].Password = "hunter2"
	if w := strings.Join(cfg.Warnings(), "\n"); !strings.Contains(w, "sql_checks[0].password is a literal") || strings.Contains(w, "hunter2") {
		t.Errorf("warnings %q", w)
	}
}
