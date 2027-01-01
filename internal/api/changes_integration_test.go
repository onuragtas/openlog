//go:build integration

// The inventory change list, its alert condition and the vulnerability order against real ClickHouse (see
// explorer_integration_test.go for the setup).
package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/migrate"
	"github.com/onuragtas/openlog/internal/store/clickhouse"
	"github.com/onuragtas/openlog/internal/tenant"
	"github.com/onuragtas/openlog/schema"
)

func TestInventoryChangesAndPriorityOnClickHouse(t *testing.T) {
	addr := os.Getenv("OPENLOG_TEST_CLICKHOUSE_ADDR")
	if addr == "" {
		t.Skip("OPENLOG_TEST_CLICKHOUSE_ADDR is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	conn, err := clickhouse.OpenRetry(ctx, clickhouse.Options{Addr: []string{addr}, Database: "default", User: "openlog", Password: "openlog"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ms, err := migrate.Load(schema.ClickHouse, "clickhouse", "openlog")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run(ctx, conn, ms, quiet); err != nil {
		t.Fatal(err)
	}
	sfx := strconv.FormatInt(time.Now().UnixNano(), 36)
	tenantA, tenantB := "chg-a-"+sfx, "chg-b-"+sfx
	insert := func(into string, rows ...[]any) {
		t.Helper()
		b, err := conn.PrepareBatch(ctx, "INSERT INTO openlog."+into)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if err := b.Append(r...); err != nil {
				t.Fatal(err)
			}
		}
		if err := b.Send(); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC().Truncate(time.Minute)
	at, prev := now.Add(-2*time.Hour), now.Add(-3*time.Hour)
	for _, tn := range []string{tenantA, tenantB} {
		insert("hosts_local (tenant_id, host_id, host_name, last_seen)", []any{tn, "h1", "web-1", now})
	}
	const cols = "inventory_changes_local (tenant_id, host_id, time, previous_time, category, item_key, kind, old_data, new_data, explained_by, related, recorded_at)"
	port := []any{tenantA, "h1", at, prev, "listening_port", "tcp:0.0.0.0:4444", "added", "", `{"port":4444}`, "", "", now.Add(-5 * time.Minute)}
	insert(cols, port,
		[]any{tenantA, "h1", at, prev, "package", "dpkg:nginx", "changed", `{"version":"1"}`, `{"version":"2"}`, "dpkg:nginx",
			`[{"category":"systemd_unit","key":"nginx.service","kind":"changed"}]`, now.Add(-5 * time.Minute)},
		[]any{tenantA, "h1", at.Add(-20 * 24 * time.Hour), prev.Add(-20 * 24 * time.Hour), "user", "old", "removed", "{}", "", "", "", now.Add(-20 * 24 * time.Hour)},
		[]any{tenantB, "h1", at, prev, "user", "secret", "added", "", "{}", "", "", now.Add(-5 * time.Minute)})
	insert(cols, port) // the same comparison once more

	// A deployment of a service on the host between the two snapshots, and an earlier version to deploy over.
	insert("apm_service_hosts_local (tenant_id, host_id, service_name, service_namespace, deployment_environment, first_seen, last_seen)",
		[]any{tenantA, "h1", "shop", "", "prod", prev.Add(-time.Hour), now})
	const versions = "apm_service_versions_1m_local (tenant_id, service_name, service_namespace, deployment_environment, timestamp, service_version, span_count, first_seen)"
	insert(versions, []any{tenantA, "shop", "", "prod", prev.Add(-30 * time.Minute), "v1", 10.0, prev.Add(-30 * time.Minute)},
		[]any{tenantA, "shop", "", "prod", prev.Add(20 * time.Minute), "v2", 10.0, prev.Add(20 * time.Minute)})

	res, _ := tenant.ParseStatic("key-a=" + tenantA + ",key-b=" + tenantB)
	db := query.New(conn, "openlog", 20*time.Second)
	h := New(config.API{QueryTimeout: 20 * time.Second, MaxRows: 1000}, db, auth.StaticAuthenticator{Resolver: res}, quiet, nil).Handler()
	get := func(key, path string, into any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	type list struct {
		Changes []changeJSON `json:"changes"`
		HasMore bool         `json:"has_more"`
	}
	keys := func(key, params string) []string {
		t.Helper()
		var l list
		get(key, "/api/v1/hosts/h1/changes"+params, &l)
		out := []string{}
		for _, c := range l.Changes {
			out = append(out, c.Key)
		}
		return out
	}
	for params, want := range map[string][]string{
		"":                           {"tcp:0.0.0.0:4444", "dpkg:nginx"},
		"?sort=key":                  {"dpkg:nginx", "tcp:0.0.0.0:4444"},
		"?sort=key&limit=1&offset=1": {"tcp:0.0.0.0:4444"},
		"?category=package":          {"dpkg:nginx"},
		"?kind=added":                {"tcp:0.0.0.0:4444"},
		"?explained=false":           {"tcp:0.0.0.0:4444"},
		"?q=nginx.service":           {"dpkg:nginx"},
		"?q=secret":                  {},
		"?from=" + now.Add(-30*24*time.Hour).Format(time.RFC3339) + "&category=user": {"old"},
	} {
		if got := keys("key-a", params); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", params, got, want)
		}
	}
	if got := keys("key-b", ""); !reflect.DeepEqual(got, []string{"secret"}) {
		t.Errorf("tenant b sees %q", got)
	}
	var l list
	get("key-a", "/api/v1/hosts/h1/changes", &l)
	if d := l.Changes[0].Deployments; len(d) != 1 || d[0].Service != "shop" || d[0].Version != "v2" || d[0].PreviousVersion != "v1" {
		t.Errorf("deployments %+v", d)
	}

	// The alert condition: one event however often it was recorded, gone once the window has passed it.
	sc, err := db.Scope(tenantA)
	if err != nil {
		t.Fatal(err)
	}
	eval := func(cond string, end time.Time) []alert.Sample {
		t.Helper()
		def, err := alert.RuleInput{Name: "x", Type: alert.TypeInventoryChange, Condition: json.RawMessage(cond)}.Validate()
		if err != nil {
			t.Fatal(err)
		}
		r, err := def.Condition.Evaluate(ctx, sc, end, alert.Limits{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := def.Condition.Range(ctx, sc, end.Add(-time.Hour), end, time.Minute, alert.Limits{}); err != nil {
			t.Fatal(err)
		}
		return r.Samples
	}
	got := eval(`{"category":"listening_port","key_pattern":"tcp:*:4444","filters":[{"field":"host.name","op":"eq","values":["web-1"]}]}`, now)
	if len(got) != 1 || got[0].Value != 1 || got[0].Labels["host.name"] != "web-1" || got[0].Labels["item"] != "tcp:0.0.0.0:4444" || got[0].Labels["change"] != "added" {
		t.Errorf("samples %+v", got)
	}
	for _, none := range []string{`{"category":"listening_port","key_pattern":"4445"}`, `{"category":"listening_port","kinds":["removed"]}`,
		`{"category":"listening_port","filters":[{"field":"host.name","op":"eq","values":["db-1"]}]}`,
		`{"category":"package","unexplained_only":true}`, `{"category":"user"}`} {
		if got := eval(none, now); len(got) != 0 {
			t.Errorf("%s: %+v", none, got)
		}
	}
	if got := eval(`{"category":"listening_port"}`, now.Add(20*time.Minute)); len(got) != 0 {
		t.Errorf("after the window: %+v", got)
	}

	// The order of the findings: exploited, running, exposed, severity, EPSS; unknown between yes and no.
	finding := func(host, id, severity, exploited, running, exposed string, epss float32) []any {
		return []any{tenantA, host, host, id, severity, float32(5), "p", exploited, epss, epss, running, exposed, now, now}
	}
	insert("host_vulnerabilities_local (tenant_id, host_id, host_name, vuln_id, severity, score, package, exploited, epss, epss_percentile, running, exposed, first_seen, last_seen)",
		finding("h1", "g-critical-idle", "critical", "no", "no", "no", 0.99),
		finding("h1", "f-critical-unknown", "critical", "no", "unknown", "unknown", 0.1),
		finding("h1", "e-running-low", "low", "no", "yes", "no", 0.1),
		finding("h1", "d-exposed-low", "low", "no", "yes", "yes", 0),
		finding("h1", "c-exposed-low-likely", "low", "no", "yes", "yes", 0.7),
		finding("h1", "b-maybe-exploited", "none", "unknown", "unknown", "unknown", -1),
		finding("h1", "a-exploited", "low", "yes", "unknown", "unknown", 0.5),
		finding("h2", "g-critical-idle", "critical", "no", "unknown", "no", 0.99))
	insert("host_vulnerability_coverage_local (tenant_id, host_id, status, reason, release, os_name, packages, checked_at)",
		[]any{tenantA, "h1", "partial", "old_agent", "Debian:12", "Debian 12", uint32(3), now}, []any{tenantA, "h2", "covered", "", "Debian:12", "Debian 12", uint32(3), now},
		[]any{tenantA, "h3", "not_covered", "unsupported_os", "", "Mint", uint32(3), now}, []any{tenantA, "h4", "not_covered", "unsupported_os", "", "Mint", uint32(3), now},
		[]any{tenantB, "h1", "not_covered", "unknown_os", "", "", uint32(0), now})
	want := []string{"a-exploited", "b-maybe-exploited", "c-exposed-low-likely", "d-exposed-low", "e-running-low", "f-critical-unknown", "g-critical-idle"}
	var findings struct {
		Findings []struct {
			ID      string   `json:"vuln_id"`
			EPSS    *float64 `json:"epss"`
			Running string   `json:"running"`
		} `json:"findings"`
		Coverage *coverageJSON `json:"coverage"`
	}
	get("key-a", "/api/v1/hosts/h1/vulnerabilities", &findings)
	order := []string{}
	for _, f := range findings.Findings {
		order = append(order, f.ID)
		if (f.EPSS == nil) != (f.ID == "b-maybe-exploited") {
			t.Errorf("%s: epss %v", f.ID, f.EPSS)
		}
	}
	if !reflect.DeepEqual(order, want) {
		t.Errorf("host order %q", order)
	}
	if c := findings.Coverage; c == nil || c.Status != "partial" || c.Reason != "old_agent" {
		t.Errorf("host coverage %+v", c)
	}
	var groups struct {
		V        []vulnGroupJSON     `json:"vulnerabilities"`
		Coverage coverageSummaryJSON `json:"coverage"`
	}
	get("key-a", "/api/v1/vulnerabilities", &groups)
	if want := (coverageSummaryJSON{Covered: 1, Partial: 1, NotCovered: 2, Gaps: []coverageGroupJSON{{"not_covered", "unsupported_os", "", "Mint", 2}, {"partial", "old_agent", "Debian:12", "Debian 12", 1}}}); !reflect.DeepEqual(groups.Coverage, want) {
		t.Errorf("coverage %+v", groups.Coverage)
	}
	order = nil
	for _, g := range groups.V {
		order = append(order, g.VulnID)
		// One host knows it does not run and the other does not know: together that is not a no.
		if g.VulnID == "g-critical-idle" && (g.Running != "unknown" || g.Exposed != "no" || g.RunningHosts != 0 || g.Hosts != 2) {
			t.Errorf("merged: %+v", g)
		}
	}
	if !reflect.DeepEqual(order, want) {
		t.Errorf("advisory order %q", order)
	}
}
