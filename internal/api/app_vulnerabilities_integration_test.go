//go:build integration

package api

import (
	"slices"
	"testing"
	"time"
)

func TestServiceLibraries(t *testing.T) {
	x := newApmxEnv(t)
	now := time.Now().UTC().Truncate(time.Second)
	const pkgs = "service_packages_local (tenant_id, service_name, deployment_environment, host_id, ecosystem, service_version, runtime, reported_at, names, versions, loaded, truncated)"
	x.insert(pkgs,
		[]any{x.tenant, "shop", "prod", "h1", "npm", "2.0", "nodejs 22", now.Add(-200 * time.Hour), []string{"lodash", "express"}, []string{"4.17.20", "4.18.2"}, []uint8{0, 1}, false},
		[]any{x.tenant, "shop", "prod", "h2", "npm", "2.0", "nodejs 22", now.Add(-time.Hour), []string{"lodash"}, []string{"4.17.21"}, []uint8{1}, true},
		[]any{x.tenant, "shop", "prod", "replaced", "npm", "1.0", "", now.Add(-100 * time.Hour), []string{"old"}, []string{"1"}, []uint8{1}, false},
		[]any{x.tenant, "shop", "prod", "h1", "Maven", "2.0", "", now, []string{"a:b"}, []string{"1"}, []uint8{0}, false},
		[]any{"someone-else", "shop", "prod", "h1", "npm", "", "", now, []string{"secret"}, []string{"1"}, []uint8{1}, false})
	hosts := "apm_service_hosts_local (tenant_id, host_id, service_name, service_namespace, deployment_environment, first_seen, last_seen)"
	x.insert(hosts, []any{x.tenant, "h1", "shop", "", "prod", now, now}, []any{x.tenant, "h2", "shop", "", "prod", now, now},
		[]any{x.tenant, "replaced", "shop", "", "prod", now.Add(-99 * time.Hour), now.Add(-99 * time.Hour)})
	finding := func(tenant, service, pkg, id, sev, exploited, loaded string, epss float32, resolved time.Time) []any {
		return []any{tenant, service, "prod", "npm", pkg, id, "", sev, float32(5), []string{"1"}, "2", uint32(1), loaded, exploited, epss, epss, now.Add(-time.Hour), now, resolved}
	}
	open := time.Unix(0, 0).UTC()
	x.insert("service_vulnerabilities_local (tenant_id, service_name, deployment_environment, ecosystem, package, vuln_id, cve, severity, score, versions, fixed_in, host_count, loaded, exploited, epss, epss_percentile, first_seen, last_seen, resolved_at)",
		finding(x.tenant, "shop", "lodash", "c-high-used", "high", "no", "yes", 0.1, open), finding(x.tenant, "shop", "lodash", "d-critical-installed", "critical", "no", "unknown", 0.9, open),
		finding(x.tenant, "shop", "lodash", "a-exploited", "low", "yes", "unknown", -1, open), finding(x.tenant, "shop", "express", "fixed", "critical", "yes", "yes", 0.9, now),
		finding(x.tenant, "api", "qs", "b-other-service", "medium", "unknown", "yes", 0.1, open), finding("someone-else", "shop", "secret", "secret", "critical", "yes", "yes", 1, open))

	type findings struct {
		Findings []appVulnJSON     `json:"findings"`
		Counts   map[string]uint64 `json:"severity_counts"`
		HasMore  bool              `json:"has_more"`
	}
	ids := func(params string) ([]string, findings) {
		t.Helper()
		var f findings
		x.get(x.owner, "/api/v1/service-vulnerabilities"+params, 200, &f)
		out := []string{}
		for _, v := range f.Findings {
			out = append(out, v.VulnID)
		}
		return out, f
	}
	got, f := ids("")
	if !slices.Equal(got, []string{"a-exploited", "b-other-service", "c-high-used", "d-critical-installed"}) || f.Counts["critical"] != 1 || f.Counts["none"] != 0 {
		t.Errorf("%q %v", got, f.Counts)
	}
	if f.Findings[0].EPSS != nil || f.Findings[2].EPSS == nil || f.Findings[0].FixedIn != "2" {
		t.Errorf("%+v", f.Findings[0])
	}
	for params, want := range map[string][]string{"?service=api": {"b-other-service"}, "?severity=critical": {"d-critical-installed"}, "?q=LODA&sort=severity&limit=1": {"d-critical-installed"},
		"?service=shop&limit=1&offset=1": {"c-high-used"}, "?environment=staging": {}, "?ecosystem=npm&q=c-high": {"c-high-used"}} {
		if got, _ := ids(params); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", params, got, want)
		}
	}
	x.get(x.owner, "/api/v1/service-vulnerabilities?severity=x", 400, nil)

	var p struct {
		Packages []servicePackageJSON `json:"packages"`
		Reports  []packageReportJSON  `json:"reports"`
	}
	x.get(x.owner, "/api/v1/apm/services/shop/packages?environment=prod", 200, &p)
	if len(p.Reports) != 3 || len(p.Packages) != 3 {
		t.Fatalf("%+v", p)
	}
	lodash := p.Packages[2]
	if lodash.Name != "lodash" || !slices.Equal(lodash.Versions, []string{"4.17.20", "4.17.21"}) || lodash.Hosts != 2 || lodash.Loaded != "yes" || lodash.Vulnerabilities != 3 || lodash.Severity != "critical" {
		t.Errorf("%+v", lodash)
	}
	if p.Packages[0].Name != "a:b" || p.Packages[0].Loaded != "unknown" || p.Packages[1].Vulnerabilities != 0 {
		t.Errorf("%+v", p.Packages)
	}
	if r := p.Reports[0]; r.Ecosystem != "Maven" || r.Matched || !p.Reports[1].Matched || !p.Reports[1].Truncated {
		t.Errorf("%+v", p.Reports)
	}
	x.get(x.owner, "/api/v1/apm/services/shop/packages?q=EXPR", 200, &p)
	if len(p.Packages) != 1 || p.Packages[0].Name != "express" {
		t.Errorf("%+v", p.Packages)
	}
	x.get(x.other, "/api/v1/apm/services/shop/packages", 200, &p)
	if len(p.Packages) != 0 || len(p.Reports) != 0 {
		t.Errorf("another organization sees %+v", p)
	}
}
