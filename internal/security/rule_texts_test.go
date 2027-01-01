package security

import (
	"slices"
	"testing"

	"github.com/onuragtas/openlog/internal/alert/notify"
)

// The same examples as web/src/lib/rule-text.test.ts and mobile/test/rule_text_test.dart: a message and the page behind its link say the same.
func TestFindingTitlesInTurkish(t *testing.T) {
	for _, tc := range []struct{ rule, title, want string }{
		{"openlog.ssh-login-new-source", "SSH login from a new source: alice from 203.0.113.9", ""},
		{"openlog.ssh-login-new-source", "SSH login that is not expected: alice from 203.0.113.9", "Beklenmeyen SSH girişi: alice, kaynak 203.0.113.9"},
		{"openlog.sensor-database-shell", "Database server /usr/lib/postgresql/17/bin/postgres started /usr/bin/dash", "Veritabanı sunucusu /usr/lib/postgresql/17/bin/postgres, /usr/bin/dash başlattı"},
		{"openlog.host-new-port", "New listening port: tcp 80 by {x}", "Yeni dinleyen port: tcp 80 by {x}"},
		{"openlog.host-new-port", "Something else", "Something else"},
		{"acme.own", "New listening port: x", "New listening port: x"},
	} {
		got := findingTitle(notify.LangTR, tc.rule, tc.title)
		if tc.want == "" && got == tc.title || tc.want != "" && got != tc.want {
			t.Errorf("%s: %q", tc.title, got)
		}
		if en := findingTitle(notify.LangEN, tc.rule, tc.title); en != tc.title {
			t.Errorf("%q in English is %q", tc.title, en)
		}
	}
}

// What a person reads on the page is what they search for.
func TestRulesAreFoundByTheirTurkishTexts(t *testing.T) {
	for phrase, rule := range map[string]string{"sistem logunu": "openlog.log-tampering", "ZAMANLANMIŞ İŞ EKLENDİ": "openlog.sensor-cron", "Yeni dinleyen port": "openlog.host-new-port",
		"Beklenmeyen SSH": "openlog.ssh-login-new-source"} {
		if got := rulesSaying(phrase); !slices.Contains(got, rule) || len(got) > 12 {
			t.Errorf("%q: %q", phrase, got)
		}
	}
	for _, phrase := range []string{"", "a", "  ", "{User}", "no such words here"} {
		if got := rulesSaying(phrase); len(got) != 0 {
			t.Errorf("%q: %q", phrase, got)
		}
	}
}
