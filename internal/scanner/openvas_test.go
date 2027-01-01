package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// fakeVTs is a small feed in the format of Greenbone's vt-metadata.json.
func fakeVTs(t *testing.T, change func(vts []map[string]any) []map[string]any) string {
	t.Helper()
	oid := func(n string) string { return "1.3.6.1.4.1.25623.1.0." + n }
	entry := func(n, name, family, category string, tag map[string]any, refs ...map[string]any) map[string]any {
		return map[string]any{"oid": oid(n), "name": name, "family": family, "category": category, "tag": tag, "references": refs}
	}
	list := []map[string]any{
		entry("103697", "Options for Brute Force NVTs", "Settings", "settings", map[string]any{"cvss_base_vector": "AV:L/AC:H/Au:N/C:N/I:N/A:N"}),
		entry("1", "Redis Server No Password (TCP)", "Databases", "gather_info", map[string]any{"qod_type": "remote_active", "severity_vector": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:L/I:L/A:L",
			"cvss_base_vector": "AV:N/AC:L/Au:N/C:P/I:P/A:P", "solution": "Set a\n  password.", "summary": "The server has\n  none."}, map[string]any{"class": "URL", "id": "https://redis.io/x"}, map[string]any{"class": "cve", "id": "CVE-2020-1938"}),
		entry("2", "Guessed from the banner", "General", "gather_info", map[string]any{"qod_type": "remote_banner_unreliable", "cvss_base_vector": "AV:N/AC:L/Au:N/C:C/I:C/A:C"}),
		entry("3", "With a number", "General", "attack", map[string]any{"qod": 99, "cvss_base_vector": "AV:N/AC:L/Au:N/C:C/I:C/A:C"}),
		entry("4", "Only a note", "General", "gather_info", map[string]any{"qod_type": "exploit", "cvss_base_vector": "AV:N/AC:L/Au:N/C:N/I:N/A:N"}),
		entry("5", "A vector of the future", "General", "gather_info", map[string]any{"qod_type": "exploit", "severity_vector": "CVSS:9/AV:N"}),
		entry("66", "Denial", "Denial of Service", "denial", map[string]any{}), entry("67", "Kills", "General", "kill_host", map[string]any{}),
		entry("68", "Default password", "Default Accounts", "attack", map[string]any{}), entry("69", "Guesses", "Brute force attacks", "attack", map[string]any{}),
		entry("70", "Package", "Debian Local Security Checks", "gather_info", map[string]any{}), entry("71", "Old", "General", "gather_info", map[string]any{"deprecated": true}),
	}
	for i := range 1200 {
		list = append(list, entry(fmt.Sprint(900000+i), "Filler", "General", "gather_info", map[string]any{}))
	}
	if change != nil {
		list = change(list)
	}
	dir := t.TempDir()
	b, _ := json.Marshal(list)
	if err := os.WriteFile(filepath.Join(dir, metadataFile), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin_feed_info.inc"), []byte("PLUGIN_SET = \"202612310547\";\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// fakeEngined is openvasd as the prototype saw it.
type fakeEngined struct {
	mu      sync.Mutex
	request map[string]any
	results []openvasResult
	status  string // what the scan ends as; "" = runs until it is stopped
	actions []string
	stopped bool
}

func (f *fakeEngined) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("X-API-KEY") != "k" && !strings.HasPrefix(r.URL.Path, "/health") {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("api-version", "1")
	status := func() string {
		switch {
		case f.stopped:
			return "stopped"
		case f.status == "":
			return "running"
		}
		return f.status
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/health/ready", r.Method == "HEAD" && r.URL.Path == "/scans":
	case r.Method == "POST" && r.URL.Path == "/scans":
		_ = json.NewDecoder(r.Body).Decode(&f.request)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`"s1"`))
	case r.Method == "POST" && r.URL.Path == "/scans/s1":
		var in struct{ Action string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.actions = append(f.actions, in.Action)
		f.stopped = f.stopped || in.Action == "stop"
		w.WriteHeader(204)
	case r.URL.Path == "/scans/s1/status":
		_, _ = fmt.Fprintf(w, `{"status":%q,"host_info":{"all":1,"scanning":{"10.0.0.1":40}}}`, status())
	case r.URL.Path == "/scans/s1/results":
		var a, b int
		_, _ = fmt.Sscanf(r.URL.Query().Get("range"), "%d-%d", &a, &b)
		_ = json.NewEncoder(w).Encode(f.results[min(a, len(f.results)):min(b+1, len(f.results))])
	case r.Method == "DELETE" && r.URL.Path == "/scans/s1":
		if status() == "running" {
			w.WriteHeader(409)
			return
		}
		f.actions = append(f.actions, "delete")
		w.WriteHeader(204)
	default:
		w.WriteHeader(404)
	}
}

func startEngined(t *testing.T, f *fakeEngined, feed string) *OpenVAS {
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	o := NewOpenVAS(srv.URL, "k", feed)
	o.poll = 5 * time.Millisecond
	return o
}

func alarm(n string, port int) openvasResult {
	return openvasResult{Type: "alarm", OID: "1.3.6.1.4.1.25623.1.0." + n, Port: port, Protocol: "tcp", Message: "seen"}
}

func TestOpenVAS(t *testing.T) {
	f := &fakeEngined{status: "succeeded"}
	for i := range resultsPage + 5 { // the findings are on the second page
		f.results = append(f.results, openvasResult{ID: int64(i), Type: "host_detail"})
	}
	f.results = append(f.results, alarm("1", 6379), alarm("2", 6379), alarm("3", 0), alarm("4", 6379), alarm("5", 6379), openvasResult{Type: "host_end"})
	o := startEngined(t, f, fakeVTs(t, nil))
	if st := o.Status(t.Context()); !st.Ready || st.Feed != "202612310547" {
		t.Fatalf("%+v", st)
	}
	o2 := startEngined(t, f, o.feed)
	o2.key = "wrong"
	if st := o2.Status(t.Context()); st.Ready || st.Error == "" {
		t.Fatalf("ready with a wrong key: %+v", st)
	}
	j := testJob()
	j.MinQoD = 70
	var phases []string
	list, err := o.Scan(t.Context(), j, func(p string, _ int) { phases = append(phases, p) })
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, x := range list {
		got[strings.TrimPrefix(x.RuleID, "1.3.6.1.4.1.25623.1.0.")+" "+x.Item] = x.Severity
	}
	if len(got) != 3 || got["1 6379/tcp"] != "high" || got["3 general/tcp"] != "critical" || got["5 6379/tcp"] != "medium" {
		t.Fatalf("%v", got)
	}
	r := list[0]
	if r.Title != "Redis Server No Password (TCP)" || r.Remediation != "Set a password." || r.Evidence[0].Attributes["cve"] != "CVE-2020-1938" || r.Evidence[0].Attributes["cvss"] != "7.3" ||
		!slices.Equal(r.References, []string{"https://redis.io/x", "https://nvd.nist.gov/vuln/detail/CVE-2020-1938"}) {
		t.Fatalf("%+v", r)
	}
	if !slices.Equal(f.actions, []string{"start", "delete"}) {
		t.Fatalf("%v", f.actions)
	}

	// What was asked for.
	body, _ := json.Marshal(f.request)
	target := f.request["target"].(map[string]any)
	if hosts := target["hosts"].([]any); len(hosts) != 1 || hosts[0] != "10.0.0.1" {
		t.Fatalf("%v", hosts)
	}
	if _, has := target["credentials"]; has {
		t.Fatal("credentials")
	}
	for _, unwanted := range []string{"66", "67", "68", "69", "70", "71"} {
		if strings.Contains(string(body), `"1.3.6.1.4.1.25623.1.0.`+unwanted+`"`) {
			t.Errorf("check %s was asked for", unwanted)
		}
	}
	for _, wanted := range []string{`"oid":"1.3.6.1.4.1.25623.1.0.103697","parameters":[{"id":3,"value":"yes"},{"id":4,"value":"yes"}]`, `{"id":"safe_checks","value":"1"}`, `{"id":"test_empty_vhost","value":"1"}`} {
		if !strings.Contains(string(body), wanted) {
			t.Errorf("%s is missing", wanted)
		}
	}
	j.MinQoD = 0
	if list, err = o.Scan(t.Context(), j, func(string, int) {}); err != nil || len(list) != 4 {
		t.Fatalf("%d without the filter, %v", len(list), err)
	}
}

// The identity of a finding is the rule, the subject and the item. A new feed may change everything else.
func TestAFeedUpdateKeepsTheFinding(t *testing.T) {
	f := &fakeEngined{status: "succeeded", results: []openvasResult{alarm("1", 6379)}}
	before, err := startEngined(t, f, fakeVTs(t, nil)).Scan(t.Context(), testJob(), func(string, int) {})
	if err != nil {
		t.Fatal(err)
	}
	f.results[0].Message = "seen again, 26 hours later"
	after, err := startEngined(t, f, fakeVTs(t, func(l []map[string]any) []map[string]any {
		l[1]["name"], l[1]["family"] = "Redis Without Authentication", "General"
		l[1]["tag"] = map[string]any{"qod_type": "exploit", "severity_vector": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H"}
		l[1]["references"] = []any{}
		return l
	})).Scan(t.Context(), testJob(), func(string, int) {})
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || len(after) != 1 || before[0].RuleID != after[0].RuleID || before[0].Item != after[0].Item || after[0].Severity != "critical" {
		t.Fatalf("%+v\n%+v", before, after)
	}
}

func TestAnOpenVASScanThatSawLess(t *testing.T) {
	log := func(n string, port int) openvasResult {
		r := alarm(n, port)
		r.Type = "log"
		return r
	}
	for _, c := range []struct {
		name    string
		f       *fakeEngined
		feed    func([]map[string]any) []map[string]any
		problem string
		partial bool
		found   int
	}{
		{"no open port", &fakeEngined{status: "succeeded", results: []openvasResult{{Type: "host_start"}, {Type: "host_end"}}}, nil, "no open port", false, 0},
		{"the engine failed", &fakeEngined{status: "failed", results: []openvasResult{alarm("1", 6379)}}, nil, `"failed"`, true, 1},
		{"a check timed out", &fakeEngined{status: "succeeded", results: []openvasResult{alarm("1", 6379), {Type: "error", Message: "NVT timed out after 320 seconds."}}}, nil, "1 checks did not finish", true, 1},
		{"ssh turned the scanner away", &fakeEngined{status: "succeeded", results: []openvasResult{alarm("1", 6379), log("10267", 22)}}, nil, "PerSourcePenaltyExemptList", true, 1},
		{"ssh answered", &fakeEngined{status: "succeeded", results: []openvasResult{alarm("1", 6379), log("10267", 22), log("105565", 22)}}, nil, "", false, 1},
		{"no switch against password guessing", &fakeEngined{status: "succeeded"}, func(l []map[string]any) []map[string]any { return l[1:] }, "password guessing", false, 0},
		{"a feed that is still being copied", &fakeEngined{status: "succeeded"}, func(l []map[string]any) []map[string]any { return l[:5] }, "incomplete", false, 0},
	} {
		list, err := startEngined(t, c.f, fakeVTs(t, c.feed)).Scan(t.Context(), testJob(), func(string, int) {})
		_, partial := err.(*Incomplete) //nolint:errorlint // returned as it is
		if (err == nil) != (c.problem == "") || (err != nil && !strings.Contains(err.Error(), c.problem)) || partial != c.partial || len(list) != c.found {
			t.Errorf("%s: %d findings, %v", c.name, len(list), err)
		}
	}
}

func TestStoppingStopsTheEngineAndKeepsWhatWasFound(t *testing.T) {
	f := &fakeEngined{results: []openvasResult{alarm("1", 6379)}}
	o := startEngined(t, f, fakeVTs(t, nil))
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	list, err := o.Scan(ctx, testJob(), func(string, int) {})
	if err == nil || len(list) != 1 || !slices.Equal(f.actions, []string{"start", "stop", "delete"}) {
		t.Fatalf("%d findings, %v, %v", len(list), err, f.actions)
	}
}

// The engine connects to whatever it is told, so the last check is here.
func TestTheEngineIsNeverGivenAnAddressItMayNotScan(t *testing.T) {
	f := &fakeEngined{status: "succeeded"}
	o := startEngined(t, f, fakeVTs(t, nil))
	for _, list := range [][]string{{"127.0.0.1"}, {"169.254.169.254"}, {"8.8.8.8"}, {"::1"}, {"10.0.0.0/8"}, {"example.com"}, {"fd00:ec2::254"}, {}, {"10.0.0.1", "10.0.0.2"}} {
		j := testJob()
		j.Addresses = list
		if _, err := o.Scan(t.Context(), j, func(string, int) {}); err == nil || f.request != nil {
			t.Errorf("%v: %v", list, err)
		}
	}
	if _, err := scantarget.CheckHostAddr(netip.MustParseAddr("10.0.0.1")); err != nil {
		t.Fatal(err)
	}
}
