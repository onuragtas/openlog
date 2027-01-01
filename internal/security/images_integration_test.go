//go:build integration

package security

import (
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/vuln"
)

// One finding per image, however many containers run it; what the matcher cannot say closes nothing.
func TestContainerImages(t *testing.T) {
	e := newSensorEnv(t)
	store := vuln.NewPGStore(e.s.pool)
	crit := vuln.VulnerablePackage{Package: "openssl", Version: "3.0.11", FixedIn: "3.0.15", Severity: "critical", CVEs: []string{"CVE-1", "CVE-2"}}
	hosts := []vuln.ImageHost{{HostID: "h1", HostName: "web-1", Containers: []string{"api", "api-2"}}, {HostID: "h2", Containers: []string{"api"}}}
	save := func(list ...vuln.Image) {
		t.Helper()
		for i := range list {
			list[i].TenantID = e.tenant
		}
		e.must(store.SaveImages(e.ctx, list, e.clock()))
	}
	open := func() string {
		t.Helper()
		list, _, err := e.s.List(e.ctx, e.org, Filter{Statuses: []string{StatusOpen}, Limit: 50})
		e.must(err)
		var out []string
		for _, f := range list {
			if f.RuleID == "openlog.no-security-channel" {
				continue // nobody set one up here
			}
			out = append(out, strings.TrimPrefix(f.RuleID, "openlog.image-")+"/"+f.Subject.Type+"/"+f.Subject.ID+"/"+f.Severity)
		}
		return strings.Join(out, " ")
	}
	e.sensorTick(10 * time.Second) // nothing was matched yet
	save(vuln.Image{ID: "sha256:aa", References: []string{"shop/api:3"}, Hosts: hosts, Coverage: vuln.Covered, Vulnerable: []vuln.VulnerablePackage{crit}},
		vuln.Image{ID: "sha256:bb", References: []string{"postgres:12"}, Hosts: hosts[:1], Coverage: vuln.Covered, Versions: map[string]string{"PG_VERSION": "12.1"}})
	e.sensorTick(imageEvery)
	if got := open(); got != "critical-packages/image/shop/api:3/high unsupported/image/postgres:12/high" && got != "unsupported/image/postgres:12/high critical-packages/image/shop/api:3/high" {
		t.Fatal(got)
	}
	text := func() string {
		list, _, err := e.s.List(e.ctx, e.org, Filter{RuleID: "openlog.image-critical-packages", Limit: 1})
		e.must(err)
		f, err := e.s.Get(e.ctx, e.org, list[0].ID)
		e.must(err)
		return f.Evidence[len(f.Evidence)-1].Text
	}
	if got := text(); got != "Runs on web-1 (api, api-2), h2 (api). openssl 3.0.11 (CVE-1, CVE-2; fixed in 3.0.15)" {
		t.Errorf("%s", got)
	}
	// Another package while it is open; then the image is fixed, and the other could not be read this time.
	e.advance(time.Hour)
	zlib := crit
	zlib.Package = "zlib"
	save(vuln.Image{ID: "sha256:aa", References: []string{"shop/api:3"}, Hosts: hosts, Coverage: vuln.Covered, Vulnerable: []vuln.VulnerablePackage{crit, zlib}},
		vuln.Image{ID: "sha256:bb", References: []string{"postgres:12"}, Hosts: hosts[:1], Coverage: vuln.NotCovered, Reason: "not_read"})
	e.sensorTick(imageEvery)
	if got := text(); !strings.Contains(got, "zlib") {
		t.Errorf("%s", got)
	}
	e.advance(time.Hour)
	save(vuln.Image{ID: "sha256:ab", References: []string{"shop/api:3"}, Hosts: hosts, Coverage: vuln.Covered}, vuln.Image{ID: "sha256:bb", References: []string{"postgres:12"}, Coverage: vuln.NotCovered, Reason: "not_read"})
	e.sensorTick(imageEvery)
	if got := open(); got != "unsupported/image/postgres:12/high" {
		t.Fatal(got)
	}
	// The matcher stands still: an empty list a day later is no news. A fresh empty one is.
	e.exec(`DELETE FROM container_images WHERE tenant_id = $1`, e.tenant)
	e.advance(imageFresh)
	e.sensorTick(imageEvery)
	if got := open(); got == "" {
		t.Fatal("closed by silence")
	}
	save()
	e.sensorTick(imageEvery)
	if got := open(); got != "" {
		t.Fatal(got)
	}
}
