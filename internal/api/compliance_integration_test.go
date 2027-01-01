//go:build integration

// The compliance view against real PostgreSQL and ClickHouse (see timeline_integration_test.go for the setup).
package api

import (
	"fmt"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/vuln"
	"github.com/onuragtas/openlog/internal/vuln/apps"
)

func TestCompliance(t *testing.T) {
	x := newApmxEnv(t)
	ctx := t.Context()
	now := time.Now().UTC()
	catalog := vuln.NewPGStore(x.pool)
	x.srv.vulnCatalog = catalog
	type body struct {
		Frameworks   []security.Framework `json:"frameworks"`
		UnmappedOpen int                  `json:"unmapped_open"`
	}
	read := func(c *client) map[string]security.Control {
		t.Helper()
		var b body
		x.get(c, "/api/v1/security/compliance", 200, &b)
		out := map[string]security.Control{}
		for _, f := range b.Frameworks {
			for _, ctl := range f.Controls {
				out[ctl.ID] = ctl
			}
		}
		if len(b.Frameworks) != 2 || len(out) < 25 || b.UnmappedOpen != 0 && c != x.owner {
			t.Fatalf("%+v", b)
		}
		return out
	}
	if _, err := x.pool.Exec(ctx, "DELETE FROM vulnerability_sync"); err != nil {
		t.Fatal(err)
	}
	for id, c := range read(x.owner) {
		if c.Status != security.ControlNotMonitored {
			t.Errorf("nothing is connected, and %s is %s", id, c.Status)
		}
	}

	x.insert("logs_local (tenant_id, timestamp, host_id, body, attributes)", []any{x.tenant, now.Add(-time.Hour), "h1", "session opened", map[string]string{"openlog.log.source": "journald"}})
	x.insert("inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time)", []any{x.tenant, "h1", "s1", now.Add(-time.Hour)})
	x.insert("host_vulnerabilities_local (tenant_id, host_id, package, vuln_id, severity, first_seen, last_seen)", []any{x.tenant, "h1", "openssl", "CVE-1", "high", now, now}, []any{x.tenant, "h2", "openssl", "CVE-1", "high", now, now})
	x.insert("service_packages_local (tenant_id, service_name, ecosystem, reported_at, names, versions, loaded)", []any{x.tenant, "shop", "npm", now.Add(-40 * 24 * time.Hour), []string{"a"}, []string{"1"}, []uint8{1}})
	x.insert("apm_service_hosts_local (tenant_id, host_id, service_name, first_seen, last_seen)", []any{x.tenant, "h1", "shop", now.Add(-time.Hour), now.Add(-time.Hour)})
	if err := catalog.MarkSync(ctx, "osv", "Debian:12", now, 1, nil); err != nil {
		t.Fatal(err)
	}
	if err := catalog.MarkSync(ctx, apps.Source, "npm", now.Add(-30*24*time.Hour), 1, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := x.pool.Exec(ctx, `INSERT INTO security_rule_streams (org_id, stream, started_at, next_run_at, last_run_at) VALUES ($1, 'builtin', $2, $2, $2)`, x.orgID, now); err != nil {
		t.Fatal(err)
	}
	actor := security.Actor{}
	if err := x.store.SetRuleEnabled(ctx, x.orgID, "openlog.suspicious-command", false, actor); err != nil {
		t.Fatal(err)
	}
	observe := func(source, rule, key string) security.Observation {
		return security.Observation{Source: source, RuleID: rule, Kind: security.KindEvent, Severity: "high", Title: "x", Subject: security.Subject{Type: "host", ID: "h1"}, Item: "x", ObservedAt: now, EventKey: eventKey(key)}
	}
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{observe(security.SourceRules, "openlog.sudo-refused", "a"), observe(security.SourceRules, "acme.own", "b")}); err != nil {
		t.Fatal(err)
	}
	if _, err := x.store.ApplyRun(ctx, x.orgID, security.Run{Key: "1", Scanner: "nuclei", Scopes: []string{"domain:example.com"}, Status: "complete", StartedAt: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	scanned := security.Observation{Source: "trivy", RuleID: "CVE-1", Kind: security.KindEvent, Severity: "high", Title: "x", Subject: security.Subject{Type: "image", ID: "shop"}, Item: "x", Scope: "image:shop", ObservedAt: now, EventKey: eventKey("c")}
	if _, err := x.store.Observe(ctx, x.orgID, []security.Observation{scanned}); err != nil {
		t.Fatal(err)
	}
	got := read(x.owner)
	for id, want := range map[string]struct {
		status string
		open   int
	}{
		"1.1": {security.ControlCovered, 0}, "7.5": {security.ControlOpen, 2}, "7.6": {security.ControlCovered, 0}, "5.4": {security.ControlOpen, 1},
		"5.1": {security.ControlCovered, 0}, "8.2": {security.ControlCovered, 0}, "A.8.7": {security.ControlNotMonitored, 0},
		"16.5": {security.ControlNotMonitored, 0}, "16.12": {security.ControlNotMonitored, 0},
	} {
		if c := got[id]; c.Status != want.status || c.Open != want.open {
			t.Errorf("%s: %+v, want %+v", id, c, want)
		}
	}
	off := false
	for _, c := range got["A.8.7"].Checks {
		off = off || c.ID == "rule:openlog.suspicious-command" && c.Reason == security.IdleDisabled
	}
	if !off {
		t.Errorf("a rule that is off: %+v", got["A.8.7"].Checks)
	}
	if r := got["16.5"].Checks[0].Reason; r != security.IdleOutdated {
		t.Errorf("advisories of a month ago: %q", r)
	}
	// A console finds the open ones of a scan by their scanner, and those of a rule by the rule.
	for id, want := range map[string]string{"7.5": "[trivy]", "5.4": "[]"} {
		var sources []string
		for _, ch := range got[id].Checks {
			sources = append(sources, ch.Sources...)
		}
		if fmt.Sprint(sources) != want {
			t.Errorf("%s: open findings of %v, want %s", id, sources, want)
		}
	}
	var b body
	x.get(x.owner, "/api/v1/security/compliance", 200, &b)
	if b.UnmappedOpen != 1 {
		t.Errorf("%d findings without a control", b.UnmappedOpen)
	}
	for id, c := range read(x.other) { // the catalog is shared; everything else is not
		if c.Status != security.ControlNotMonitored {
			t.Errorf("another organization sees %s as %s", id, c.Status)
		}
	}
	// A viewer of the organization may not read it.
	var user string
	if err := x.pool.QueryRow(ctx, `SELECT user_id::text FROM memberships WHERE org_id = $1`, x.orgID).Scan(&user); err != nil {
		t.Fatal(err)
	}
	if _, err := x.pool.Exec(ctx, `UPDATE memberships SET role = $2 WHERE org_id = $1`, x.orgID, string(auth.RoleViewer)); err != nil {
		t.Fatal(err)
	}
	x.get(x.owner, "/api/v1/security/compliance", 403, nil)
}
