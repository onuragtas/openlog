package security

import (
	"strings"
	"testing"
)

func TestWhatWeakensTheProtection(t *testing.T) {
	d := func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	for name, tc := range map[string]struct {
		action        string
		details       map[string]any
		before        map[string]any // nil = the first change
		want          string         // kinds
		cannotBeUndon bool
	}{
		"rule off":                         {action: "security.rule.disable", want: ProtectionRuleOff},
		"own rule deleted":                 {action: "security.rule.delete", details: d("source", "title: x"), want: ProtectionRuleDeleted},
		"severity lowered":                 {action: "security.rule.update", details: d("severity", "low"), before: d("severity", "high"), want: ProtectionRuleLowered, cannotBeUndon: true},
		"severity raised":                  {action: "security.rule.update", details: d("severity", "critical"), before: d("severity", "high")},
		"digest off":                       {action: "security.settings.update", details: d("digest_enabled", false), want: ProtectionDigestOff},
		"digest was off":                   {action: "security.settings.update", details: d("digest_enabled", false), before: d("digest_enabled", false)},
		"fix targets":                      {action: "security.settings.update", details: d("digest_enabled", true)},
		"threshold raised from the normal": {action: "security.settings.update", details: d("digest_enabled", true, "notify_severity", "critical"), want: ProtectionThreshold},
		"threshold lowered":                {action: "security.settings.update", details: d("digest_enabled", true, "notify_severity", "low")},
		"threshold put back to the normal": {action: "security.settings.update", details: d("digest_enabled", true, "notify_severity", "high"), before: d("notify_severity", "low"), want: ProtectionThreshold},
		"a decoy removed":                  {action: "security.settings.update", details: d("decoy_users", []any{"a1b"}), before: d("decoy_users", []any{"a1b", "c2d"}), want: ProtectionDecoys},
		"an evening's mute for one rule":   {action: "alert.mute.create", details: d("everything", false)},
		"everything muted":                 {action: "alert.mute.create", details: d("everything", true, "name", "x"), want: ProtectionMute},
		"a wide exception":                 {action: "security.exception.pattern.create", details: d("wide", true, "rule", "openlog.sensor-*"), want: ProtectionException},
		"a narrow exception":               {action: "security.exception.pattern.create", details: d("wide", false)},
		"outbound alerts off":              {action: "security.outbound.alerts", details: d("enabled", false), want: ProtectionOutboundOff},
		"outbound alerts on":               {action: "security.outbound.alerts", details: d("enabled", true)},
		"inbound alerts never were on":     {action: "security.inbound.update", details: d("alerts", false)},
		"inbound alerts off":               {action: "security.inbound.update", details: d("alerts", false), before: d("alerts", true), want: ProtectionInboundOff},
		"learning ended":                   {action: "security.learning.end", details: d("rule_id", ""), want: ProtectionLearning, cannotBeUndon: true},
		"strict mode on":                   {action: "security.rule.strict", details: d("strict", true)},
		"strict mode off":                  {action: "security.rule.strict", details: d("strict", false), want: ProtectionStrictOff},
		"scans never were on":              {action: "security.scanner.settings.update", details: d("enabled", false)},
		"scans off":                        {action: "security.scanner.settings.update", details: d("enabled", false), before: d("enabled", true), want: ProtectionScannerOff},
		"reviews no longer automatic":      {action: "security.review.settings.update", details: d("enabled", true, "automatic", false), before: d("enabled", true, "automatic", true), want: ProtectionReviewOff},
		"another model":                    {action: "security.review.settings.update", details: d("enabled", true, "automatic", false), before: d("enabled", true, "automatic", false)},
		"firewall off":                     {action: "security.firewall.update", details: d("enabled", false, "name", "edge"), before: d("enabled", true), want: ProtectionFirewall, cannotBeUndon: true},
		"origin of programs":               {action: "security.origin.settings.update", details: d("state", "preview"), before: d("state", "on"), want: ProtectionOriginOff},
		"identity lowered":                 {action: "host_identity.mode", details: d("from", "enforce", "to", "observe"), want: ProtectionIdentity},
		"identity raised":                  {action: "host_identity.mode", details: d("from", "observe", "to", "enforce")},
		"own backups off":                  {action: "installation_settings.update", details: d("backup_enabled", false), want: ProtectionBackupOff, cannotBeUndon: true},
		"restore test off":                 {action: "installation_settings.update", details: d("backup_restore_test", false), want: ProtectionBackupTestOff, cannotBeUndon: true},
		"backup key replaced":              {action: "installation_settings.update", details: d("backup_recipients", []any{"b"}, "backup_recipients_before", []any{"a"}), want: ProtectionBackupKey, cannotBeUndon: true},
		"first backup key":                 {action: "installation_settings.update", details: d("backup_recipients", []any{"b"}, "backup_recipients_before", nil)},
		"another time for the backup":      {action: "installation_settings.update", details: d("backup_at", "04:00")},
		"sensor removed":                   {action: "security.sensor.forget", details: d("name", "web-1"), want: ProtectionSensor, cannotBeUndon: true},
	} {
		e := auditEntry{action: tc.action, target: "t", details: tc.details}
		var before *auditEntry
		if tc.before != nil {
			before = &auditEntry{details: tc.before}
		}
		var kinds []string
		for _, w := range e.weakens(before) {
			kinds = append(kinds, w.kind)
			if (w.undo == nil) != tc.cannotBeUndon {
				t.Errorf("%s: undo %v", name, w.undo)
			}
			if protectionTexts[w.kind] == "" {
				t.Errorf("%s has no text", w.kind)
			}
		}
		if got := strings.Join(kinds, ","); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestPatterns(t *testing.T) {
	o := Observation{RuleID: "openlog.sensor-web-account-shell", Item: "www-data: /usr/bin/dash from /usr/sbin/php-fpm8.2", Subject: Subject{Type: SubjectHost, ID: "h1"}}
	for _, tc := range []struct {
		p            ExceptionPattern
		covers, wide bool
	}{
		{ExceptionPattern{RuleID: o.RuleID, Item: "www-data: /usr/bin/dash from *"}, true, false},
		{ExceptionPattern{RuleID: o.RuleID, Item: "www-data: /usr/bin/dash from *", HostID: "h2"}, false, false},
		{ExceptionPattern{RuleID: o.RuleID, Item: "*", HostID: "h1"}, true, false},
		{ExceptionPattern{RuleID: o.RuleID, Item: "*"}, true, true},
		{ExceptionPattern{RuleID: "openlog.sensor-*", Item: "*dash*", HostID: "h1"}, true, true},
		{ExceptionPattern{RuleID: o.RuleID, Item: "dash"}, false, false},
		{ExceptionPattern{RuleID: o.RuleID, Item: "www-data: /usr/bin/dash"}, false, false},
		{ExceptionPattern{RuleID: o.RuleID, Item: "*dash*dash*"}, false, false},
	} {
		if got := tc.p.covers(&o); got != tc.covers || tc.p.wide() != tc.wide {
			t.Errorf("%+v: covers %t, wide %t", tc.p, got, tc.p.wide())
		}
	}
	if got := likePattern(`a_b%c\*d`); got != `a\_b\%c\\%d` {
		t.Errorf("%q", got)
	}
}
