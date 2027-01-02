package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/hostdeploy"
	"github.com/onuragtas/openlog/internal/security"
)

var overviewNow = time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)

func TestDiskFullAt(t *testing.T) {
	line := func(hours int, used func(h int) float64) (out []diskPoint) {
		for h := hours; h > 0; h-- {
			out = append(out, diskPoint{overviewNow.Add(-time.Duration(h) * time.Hour), used(h)})
		}
		return out
	}
	for name, tc := range map[string]struct {
		points []diskPoint
		used   float64
		days   float64 // 0 = no forecast
	}{
		"grows 2 % a day":     {line(168, func(h int) float64 { return 0.9 - 0.02*float64(h)/24 }), 0.9, 5},
		"does not grow":       {line(168, func(int) float64 { return 0.9 }), 0.9, 0},
		"shrinks":             {line(168, func(h int) float64 { return 0.5 + 0.001*float64(h) }), 0.5, 0},
		"only a few hours":    {line(10, func(h int) float64 { return 0.9 - 0.01*float64(h) }), 0.9, 0},
		"up and down daily":   {line(168, func(h int) float64 { return 0.6 + 0.2*float64(h%24)/24 }), 0.6, 0},
		"full in a long time": {line(168, func(h int) float64 { return 0.5 - 0.0001*float64(h) }), 0.5, 0},
	} {
		at := diskFullAt(tc.points, tc.used, overviewNow)
		if (at == nil) != (tc.days == 0) {
			t.Errorf("%s: %v", name, at)
		} else if at != nil {
			if d := at.Sub(overviewNow).Hours() / 24; d < tc.days-0.1 || d > tc.days+0.1 {
				t.Errorf("%s: full in %.2f days, want %v", name, d, tc.days)
			}
		}
	}
}

func ago(d time.Duration) time.Time { return overviewNow.Add(-d) }

func anomalyOf(id, incident, name, signal string, related ...string) overviewAnomaly {
	a := overviewAnomaly{ID: id, Signal: signal, State: "active", Severity: "critical", StartedAt: formatTime(ago(18 * time.Minute)), Related: related, raw: json.RawMessage(`{"id":"` + id + `"}`)}
	a.Subject.Type, a.Subject.ID, a.Subject.Name = "service", name, name
	if incident != "" {
		a.IncidentID = &incident
	}
	return a
}

// One thing is one line, whoever noticed it.
func TestOverviewItemsWithoutDoubles(t *testing.T) {
	full := overviewNow.Add(40 * time.Hour)
	f := overviewFacts{
		now: overviewNow,
		incidents: []alert.Incident{
			{ID: "i-anomaly", Severity: "critical", State: "open", OpenedAt: ago(17 * time.Minute), RuleID: "r1", Labels: map[string]string{"service.name": "api"}},
			{ID: "i-related", Severity: "critical", State: "open", OpenedAt: ago(17 * time.Minute), RuleID: "r1"},
			{ID: "i-disk", Severity: "warning", State: "open", OpenedAt: ago(time.Hour), RuleID: "r2", RuleType: alert.TypeMetricThreshold, SeriesKey: "host.id=h-db|system.filesystem.mountpoint=/data",
				Summary: "system.filesystem.utilization last over 10m is 0.92 (> 0.9) on db-1", Labels: map[string]string{"host.id": "h-db", "host.name": "db-1", "system.filesystem.mountpoint": "/data"}},
			{ID: "i-silent", Severity: "critical", State: "open", OpenedAt: ago(time.Hour), RuleID: "r3", RuleType: alert.TypeNoData, Labels: map[string]string{"host.id": "h-off"}},
			{ID: "i-check", Severity: "warning", State: "acknowledged", AcknowledgedByEmail: "ada@example.com", OpenedAt: ago(time.Hour), RuleID: "r4", Labels: map[string]string{"check.name": "shop"}},
		},
		anomalies: []overviewAnomaly{anomalyOf("a1", "i-anomaly", "api", "response_time", "a2"), anomalyOf("a2", "i-related", "shop", "visitors", "a1"), anomalyOf("a3", "", "worker", "requests")},
		deployments: overviewDeployments{list: []hostdeploy.Deployment{
			{Service: "api", Deployment: apm.Deployment{Time: ago(20 * time.Minute), Version: "1.9.4", PreviousVersion: "1.9.3"}},
			{Service: "api", Deployment: apm.Deployment{Time: ago(3 * time.Hour), Version: "1.9.3", PreviousVersion: "1.9.2"}}},
			hosts: map[string]map[string]bool{"api": {"h-web": true}}},
		hosts:    []overviewHost{{"h-off", "off-1", ago(time.Hour)}, {"h-db", "db-1", ago(time.Minute)}, {"h-gone", "gone-1", ago(50 * time.Hour)}},
		disks:    []overviewDisk{{"h-db", "/srv", 0.96, &full, []string{"/data"}}, {"h-db", "/", 0.6, nil, nil}, {"h-web", "/", 0.7, &full, []string{"/tmp"}}},
		security: overviewSecurity{attacks: []security.Attack{{ID: "at1", Severity: "high", Title: "x", HostNames: []string{"web-2"}, FirstSeenAt: ago(time.Hour)}}, urgent: []security.Finding{{ID: "f1", AttackID: "at1", Severity: "critical"}, {ID: "f2", Severity: "high", Title: "due"}}, urgentN: 2},
		checks:   []overviewItemJSON{{Kind: "check", Severity: "critical", ID: "c1", Name: "shop"}, {Kind: "job", Severity: "warning", ID: "j1", Name: "nightly", Reason: "late"}},
	}
	items := overviewItems(f)
	var got []string
	byID := map[string]overviewItemJSON{}
	for _, x := range items {
		got = append(got, x.Kind+" "+x.ID)
		byID[x.ID] = x
	}
	want := "anomaly a1,anomaly a3,incident i-silent,disk h-web,attack at1,incident i-disk,job j1,finding f2,incident i-check"
	sorted := func(s []string) string { return strings.Join(s, ",") }
	if len(got) != 9 || got[len(got)-1] != "incident i-check" {
		t.Fatalf("got  %s\nwant %s", sorted(got), want)
	}
	for _, x := range strings.Split(want, ",") {
		if !strings.Contains(sorted(got), x) {
			t.Errorf("%s is missing in %s", x, sorted(got))
		}
	}
	if a := byID["a1"]; a.Incident == nil || a.Incident.ID != "i-anomaly" || a.Deployment == nil || a.Deployment.Version != "1.9.4" {
		t.Errorf("the sudden change and its incident: %+v", a)
	}
	if d := byID["i-disk"]; d.FullAt == nil || d.Mount != "/srv" || d.Deployment != nil {
		t.Errorf("the incident about a disk does not say when it is full: %+v", d)
	}
	st := overviewStatus(items, nil, false)
	if st.State != "attention" || st.Total != 8 {
		t.Errorf("%+v", st)
	}
}

func TestOverviewItemsAreGrouped(t *testing.T) {
	f := overviewFacts{now: overviewNow, security: overviewSecurity{urgentN: 300}}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		f.security.urgent = append(f.security.urgent, security.Finding{ID: id, Severity: "critical", Subject: security.Subject{Type: "host", ID: id, Name: "web-" + id}})
		f.incidents = append(f.incidents, alert.Incident{ID: id, RuleID: "r", State: "open", Severity: "warning", OpenedAt: ago(time.Hour)})
	}
	f.incidents[0].State = "acknowledged"
	items := overviewItems(f)
	if len(items) != 3 || items[0].Kind != "finding" || items[0].Count != 300 || len(items[0].Names) != 4 || items[1].Count != 4 || !items[2].Taken {
		b, _ := json.Marshal(items)
		t.Fatalf("%s", b)
	}
	if st := overviewStatus(items, nil, false); st.Total != 2 || st.Counts[0] != (overviewCountJSON{"finding", 300}) {
		t.Errorf("%+v", st)
	}
}

func TestOverviewStatusIsHonest(t *testing.T) {
	gap := []overviewUnknownJSON{{Kind: "sensor_silent", Name: "web-2", Count: 1}}
	for _, tc := range []struct {
		gaps  []overviewUnknownJSON
		isNew bool
		want  string
	}{{nil, false, "ok"}, {gap, false, "partial"}, {nil, true, "new"}} {
		if got := overviewStatus(nil, tc.gaps, tc.isNew).State; got != tc.want {
			t.Errorf("%+v: %s", tc, got)
		}
	}
}

func TestFleetChart(t *testing.T) {
	o := &overviewRun{times: []int64{1, 2}}
	v := func(a, b float64) []*float64 { return []*float64{&a, &b} }
	four := map[string][]*float64{"a": v(.1, .1), "b": v(.2, .2), "c": v(.3, .3), "d": v(.4, .4)}
	if c := o.fleetChart(four, nil); len(c.Hosts) != 4 || c.RestCount != 0 {
		t.Errorf("one host more than the named ones is not a band: %+v", c)
	}
	four["e"] = []*float64{nil, v(.123456, 0)[0]}
	c := o.fleetChart(four, map[string]string{"d": "db-1"})
	if len(c.Hosts) != 3 || c.Hosts[0].HostName != "db-1" || c.RestCount != 2 || *c.RestLow[0] != .1 || *c.RestHigh[1] != .1235 {
		b, _ := json.Marshal(c)
		t.Errorf("%s", b)
	}
}

// A server without GET /anomalies leaves the section out; one with it has its entries in the list. Both are asked through the server itself.
func TestOverviewAsksForAnomalies(t *testing.T) {
	s, _ := newTestServer(t)
	get := func(h http.Handler, path string) (int, map[string]any) {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("openlog-license-key", "key-a")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		out := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	if code, out := get(s.srv.Handler, "/api/v1/overview"); code != 200 || out["anomalies"] != nil || out["new"] != true || out["security"] != nil {
		t.Fatalf("%d %v", code, out)
	}
	if code, _ := get(s.srv.Handler, "/api/v1/overview?range=2d"); code != 400 {
		t.Errorf("range=2d: %d", code)
	}

	s, _ = newTestServer(t)
	mux := http.NewServeMux()
	mux.Handle("/", s.srv.Handler)
	mux.HandleFunc("GET /api/v1/anomalies", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("openlog-license-key") != "key-a" {
			t.Error("asked without the credentials of the caller")
		}
		if r.URL.Query().Get("state") == "ended" {
			writeJSON(w, 200, map[string]any{"anomalies": []any{}})
			return
		}
		writeJSON(w, 200, map[string]any{"total": 1, "coverage": map[string]any{"watched": 4}, "anomalies": []any{map[string]any{"id": "a1", "severity": "warning", "started_at": "2027-01-02T10:00:00Z",
			"subject": map[string]any{"type": "service", "name": "api"}, "a_new_field": 1}}})
	})
	mux.HandleFunc("GET /api/v1/anomalies/a1", func(w http.ResponseWriter, _ *http.Request) {
		v := 2.
		writeJSON(w, 200, anomalyDetailJSON{Series: []anomalyPointJSON{{T: formatTime(time.UnixMilli(1_798_900_000_000)), Value: &v}}})
	})
	s.srv.Handler = mux
	_, out := get(mux, "/api/v1/overview")
	b, _ := json.Marshal(out)
	for _, want := range []string{`"a_new_field":1`, `"watched":4`, `"series":[{"normal_high":null,"normal_low":null,"t":1798900000000,"value":2}]`, `"state":"attention"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("%s is missing in %s", want, b)
		}
	}
}

func TestOverviewCache(t *testing.T) {
	var c overviewCache
	var made atomic.Int32
	slow := func() ([]byte, error) { made.Add(1); time.Sleep(20 * time.Millisecond); return []byte("x"), nil }
	a, b := overviewKey{org: "a", rng: "24h"}, overviewKey{org: "a", rng: "24h", security: true}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = c.get(context.Background(), overviewNow, a, slow) }()
	}
	wg.Wait()
	if made.Load() != 1 {
		t.Errorf("made %d times for 20 readers", made.Load())
	}
	_, _ = c.get(context.Background(), overviewNow, b, slow)
	_, _ = c.get(context.Background(), overviewNow.Add(overviewRanges["24h"].fresh), a, slow)
	if made.Load() != 3 {
		t.Errorf("another role and a later reader get their own: %d", made.Load())
	}
	if _, err := c.get(context.Background(), overviewNow, overviewKey{org: "z", rng: "24h"}, func() ([]byte, error) { return nil, errors.New("no") }); err == nil {
		t.Error("the error is lost")
	}
	if got, err := c.get(context.Background(), overviewNow, overviewKey{org: "z", rng: "24h"}, slow); err != nil || string(got) != "x" {
		t.Error("an error was kept")
	}
}
