//go:build integration

package security

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

type publicAddresses map[string][]netip.Addr

func (p publicAddresses) PublicAddresses(context.Context, string, time.Time) (map[string][]netip.Addr, error) {
	return p, nil
}

func TestWhatTheInternetReaches(t *testing.T) {
	e := newSensorEnv(t)
	e.exec(`DELETE FROM security_exposure`) // it is asked for every organization
	e.exec(`INSERT INTO vulnerability_exploited (cve, name, date_added) VALUES ('CVE-2099-20001', 'x', '2027-01-01') ON CONFLICT DO NOTHING`)
	defer e.exec(`DELETE FROM vulnerability_exploited WHERE cve = 'CVE-2099-20001'`)
	var asked []string
	answers := map[string]string{"/8.8.8.8": `{"ip":"8.8.8.8","ports":[443,22,5432,8080,99999],"tags":[],"vulns":["CVE-2099-20002","CVE-2099-20001","<b>"]}`, "/1.1.1.1": `{"ports":[2375],"tags":["cdn"]}`}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		if r.Header.Get("User-Agent") != "openlog" || r.URL.RawQuery != "" || r.Method != http.MethodGet {
			t.Errorf("sent %s %v", r.URL, r.Header)
		}
		switch a := answers[r.URL.Path]; a {
		case "":
			w.WriteHeader(http.StatusNotFound)
		case "down":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			_, _ = w.Write([]byte(a))
		}
	}))
	defer srv.Close()
	hosts := publicAddresses{"h1": {netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("1.1.1.1")}, "h2": nil}
	x := &ExposureIndex{URL: srv.URL, UserAgent: "openlog", pause: time.Millisecond}
	e.en.o.Exposure, e.en.o.PublicAddresses = x, hosts
	_, err := e.s.UpdateExposureSettings(e.ctx, e.org, ExposureSettings{Enabled: true, Addresses: []string{"9.9.9.9"}, AllowedPorts: []int{443, 22}}, e.actor)
	e.must(err)
	for _, bad := range []ExposureSettings{{Addresses: []string{"10.0.0.1"}}, {Addresses: []string{"8.8.8.0/24"}}, {AllowedPorts: []int{0}}} {
		if _, err := e.s.UpdateExposureSettings(e.ctx, e.org, bad, e.actor); err == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
	open := func() string {
		t.Helper()
		l, _, err := e.s.List(e.ctx, e.org, Filter{Statuses: []string{StatusOpen}, Limit: 50})
		e.must(err)
		var out []string
		for _, f := range l {
			if r, ok := strings.CutPrefix(f.RuleID, "openlog.exposure-"); ok {
				out = append(out, fmt.Sprintf("%s:%s:%s:%s", r, f.Severity, f.Subject.ID, f.Item))
			}
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	e.sensorTick(10 * time.Second) // lists the addresses
	e.must(x.round(e.ctx, e.s))
	e.must(x.round(e.ctx, e.s)) // one request per address and day
	slices.Sort(asked)
	if got := strings.Join(asked, " "); got != "/1.1.1.1 /8.8.8.8 /9.9.9.9" {
		t.Fatal(got)
	}
	e.sensorTick(exposureJudge)
	const want = "port:medium:h1:8.8.8.8 8080 sensitive-port:high:h1:8.8.8.8 5432 vulnerability:critical:h1:8.8.8.8 vulnerabilities"
	if got := open(); got != strings.Replace(want, "critical", "high", 1) {
		t.Fatal(got)
	}

	// The index is down: nothing closes, and it is left alone for a while.
	e.advance(exposureAsk)
	answers["/8.8.8.8"], answers["/1.1.1.1"], answers["/9.9.9.9"], asked = "down", "down", "down", nil
	if err := x.round(e.ctx, e.s); err == nil || len(asked) != 3 {
		t.Fatalf("%v %v", err, asked)
	}
	e.advance(time.Minute)
	e.must(x.round(e.ctx, e.s))
	e.sensorTick(exposureJudge)
	if got := open(); len(asked) != 3 || got == "" {
		t.Fatalf("%v %q", asked, got)
	}
	// The next day the database is closed.
	e.advance(exposureAsk)
	answers["/8.8.8.8"] = `{"ports":[443,22]}`
	e.must(x.round(e.ctx, e.s))
	e.sensorTick(exposureJudge)
	if got := open(); got != "" {
		t.Fatal(got)
	}
	// Switched off, nobody is asked.
	_, err = e.s.UpdateExposureSettings(e.ctx, e.org, ExposureSettings{}, e.actor)
	e.must(err)
	e.advance(2 * exposureAsk)
	asked = nil
	e.must(x.round(e.ctx, e.s))
	if len(asked) != 0 {
		t.Fatalf("asked %v although it is switched off", asked)
	}
	// An address that its host no longer reports goes; one of a host that is silent stays.
	_, err = e.s.UpdateExposureSettings(e.ctx, e.org, ExposureSettings{Enabled: true}, e.actor)
	e.must(err)
	hosts["h1"] = hosts["h1"][:1]
	e.sensorTick(exposureList)
	if l, _ := e.s.ExposedAddresses(e.ctx, e.org); len(l) != 1 {
		t.Fatalf("%+v", l)
	}
	delete(hosts, "h1")
	e.sensorTick(exposureList)
	if l, _ := e.s.ExposedAddresses(e.ctx, e.org); len(l) != 1 {
		t.Fatalf("%+v", l)
	}
}

// The public addresses of a host, from its newest inventory. Private ones and those of documentation are never asked about.
func TestPublicAddressesOfHosts(t *testing.T) {
	e := newSensorEnv(t)
	put := func(host, snapshot string, at time.Time, data string) {
		t.Helper()
		e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.inventory_items_local (tenant_id, host_id, snapshot_id, snapshot_time, category, item_key, data) VALUES (?, ?, ?, ?, 'network_interface', 'eth0', ?)`,
			e.tenant, host, snapshot, at, data))
		e.must(e.conn.Exec(e.ctx, `INSERT INTO openlog.inventory_snapshots_local (tenant_id, host_id, snapshot_id, snapshot_time, item_count) VALUES (?, ?, ?, ?, 1)`, e.tenant, host, snapshot, at))
	}
	now := time.Now().UTC()
	put("h1", "old", now.Add(-time.Hour), `{"name":"eth0","addresses":["9.9.9.9/24"]}`)
	put("h1", "new", now, `{"name":"eth0","addresses":["8.8.8.8/24","10.0.0.5/24","192.0.2.7/24","2001:4860:4860::8888/64","fe80::1/64"]}`)
	put("h2", "s", now, `{"name":"eth0","addresses":["10.0.0.6/24"]}`)
	put("h3", "s", now.Add(-72*time.Hour), `{"name":"eth0","addresses":["1.1.1.1/24"]}`)
	got, err := ClickHouseOS{DB: e.db}.PublicAddresses(e.ctx, e.tenant, now.Add(-osRecent))
	e.must(err)
	if s := fmt.Sprint(got); s != "map[h1:[8.8.8.8 2001:4860:4860::8888] h2:[]]" {
		t.Fatal(s)
	}
}
