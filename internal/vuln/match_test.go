package vuln

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func rowsFor() []AffectedRow {
	return []AffectedRow{
		{VulnID: "DSA-1", CVE: "CVE-2026-1", Severity: SeverityCritical, Score: 9.8, Summary: "overflow",
			Affected: Affected{Ecosystem: "Debian:12", Package: "libexample", Introduced: "0", Fixed: "1.2.3-4+deb12u2"}},
		{VulnID: "DSA-2", CVE: "CVE-2026-2", Severity: SeverityMedium, Score: 5.3, Summary: "info leak",
			Affected: Affected{Ecosystem: "Debian:12", Package: "curl", Introduced: "7.88.0-1", Fixed: "7.88.1-10+deb12u5"}},
		{VulnID: "DSA-3", CVE: "CVE-2026-3", Severity: SeverityHigh, Score: 7.5, Summary: "no fix yet",
			Affected: Affected{Ecosystem: "Debian:12", Package: "openssl", Introduced: "3.0.0"}},
		// The same package on another release is patched at another version, which is why the ecosystem
		// carries the release.
		{VulnID: "DSA-4", CVE: "CVE-2026-1", Severity: SeverityCritical, Score: 9.8, Summary: "overflow",
			Affected: Affected{Ecosystem: "Debian:11", Package: "libexample", Introduced: "0", Fixed: "1.1.0-1+deb11u3"}},
	}
}

func TestMatch(t *testing.T) {
	idx := NewIndex(rowsFor())
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	host := Host{TenantID: "t1", HostID: "h1", HostName: "web-1", Release: "Debian:12", Packages: []InstalledPackage{
		{Manager: "dpkg", Name: "libexample", Version: "1.2.3-4+deb12u1"}, // vulnerable
		{Manager: "dpkg", Name: "curl", Version: "7.88.1-10+deb12u5"},     // patched
		{Manager: "dpkg", Name: "openssl", Version: "3.0.11-1"},           // vulnerable, no fix
		{Manager: "dpkg", Name: "bash", Version: "5.2-15"},                // not in the catalog
	}}
	got := idx.Match(host, now)
	if len(got) != 2 {
		t.Fatalf("matches = %d: %+v", len(got), got)
	}
	// Critical first: the order is what the list shows.
	if got[0].VulnID != "DSA-1" || got[0].Severity != SeverityCritical {
		t.Errorf("first match = %+v", got[0])
	}
	if got[0].FixedIn != "1.2.3-4+deb12u2" || got[0].Version != "1.2.3-4+deb12u1" {
		t.Errorf("the finding must carry both versions: %+v", got[0])
	}
	if got[1].VulnID != "DSA-3" || got[1].FixedIn != "" {
		t.Errorf("second match = %+v", got[1])
	}
	for _, m := range got {
		if m.TenantID != "t1" || m.HostID != "h1" || m.HostName != "web-1" {
			t.Errorf("a finding must name its host: %+v", m)
		}
	}
}

// A host of another release must not be matched against the release it is not running.
func TestMatchIsPerRelease(t *testing.T) {
	idx := NewIndex(rowsFor())
	now := time.Now()
	deb11 := Host{TenantID: "t", HostID: "h", Release: "Debian:11",
		Packages: []InstalledPackage{{Manager: "dpkg", Name: "libexample", Version: "1.2.3-4+deb12u1"}}}
	got := idx.Match(deb11, now)
	// 1.2.3 is past Debian 11's fixed 1.1.0-1+deb11u3, so nothing is found — and DSA-1 (Debian 12) is not
	// consulted at all.
	if len(got) != 0 {
		t.Fatalf("matches = %+v", got)
	}
}

func TestMatchDeduplicatesAnAdvisory(t *testing.T) {
	rows := []AffectedRow{
		{VulnID: "DSA-1", Severity: SeverityHigh, Affected: Affected{Ecosystem: "Debian:12", Package: "x", Introduced: "0", Fixed: "2.0"}},
		{VulnID: "DSA-1", Severity: SeverityHigh, Affected: Affected{Ecosystem: "Debian:12", Package: "x", Introduced: "1.0", Fixed: "1.9"}},
	}
	idx := NewIndex(rows)
	host := Host{TenantID: "t", HostID: "h", Release: "Debian:12",
		Packages: []InstalledPackage{{Manager: "dpkg", Name: "x", Version: "1.5"}}}
	// Both ranges match, but the person upgrades the package once.
	if got := idx.Match(host, time.Now()); len(got) != 1 {
		t.Fatalf("matches = %+v", got)
	}
}

func TestMatchIgnoresCaseOfThePackageName(t *testing.T) {
	idx := NewIndex([]AffectedRow{{VulnID: "V", Severity: SeverityLow,
		Affected: Affected{Ecosystem: "Debian:12", Package: "LibExample", Introduced: "0", Fixed: "2.0"}}})
	host := Host{TenantID: "t", HostID: "h", Release: "Debian:12",
		Packages: []InstalledPackage{{Manager: "dpkg", Name: "libexample", Version: "1.0"}}}
	if got := idx.Match(host, time.Now()); len(got) != 1 {
		t.Fatalf("a feed and an inventory disagreeing on case must still match: %+v", got)
	}
}

func TestMatchWithoutAnEcosystem(t *testing.T) {
	idx := NewIndex(rowsFor())
	host := Host{TenantID: "t", HostID: "h", Packages: []InstalledPackage{{Name: "libexample", Version: "1.0"}}}
	if got := idx.Match(host, time.Now()); got != nil {
		t.Fatalf("a host whose ecosystem is unknown must produce nothing, got %+v", got)
	}
}

// The rows below are the shapes the real feeds use, shortened.

func dpkg(name, version, source, sourceVersion string) InstalledPackage {
	return InstalledPackage{Manager: "dpkg", Name: name, Version: version, Source: source, SourceVersion: sourceVersion}
}

func rpm(name, version, source, sourceVersion, module string) InstalledPackage {
	return InstalledPackage{Manager: "rpm", Name: name, Version: version, Source: source, SourceVersion: sourceVersion, Module: module}
}

func row(id, release, pkg, fixed string, more ...func(*AffectedRow)) AffectedRow {
	r := AffectedRow{VulnID: id, Severity: SeverityHigh, Affected: Affected{Ecosystem: release, Package: pkg, Introduced: "0", Fixed: fixed}}
	if i := strings.Index(id, "CVE-"); i >= 0 {
		r.CVEs = []string{id[i:]}
	}
	for _, f := range more {
		f(&r)
	}
	return r
}

func cves(list ...string) func(*AffectedRow) { return func(r *AffectedRow) { r.CVEs = list } }
func pro(r *AffectedRow)                     { r.Subscription = SubscriptionUbuntuPro }
func urgency(u string) func(*AffectedRow)    { return func(r *AffectedRow) { r.Urgency = u } }
func module(m string) func(*AffectedRow)     { return func(r *AffectedRow) { r.Module = m } }

func TestMatchBySource(t *testing.T) {
	const jammy, bookworm, nine = "Ubuntu:22.04", "Debian:12", "Rocky Linux:9"
	for _, c := range []struct {
		name string
		rel  string
		rows []AffectedRow
		pkgs []InstalledPackage
		want []string
	}{
		{"one row for all that was built from the source", jammy, []AffectedRow{row("UBUNTU-CVE-1", jammy, "openssl", "3.0.2-0ubuntu1.16")},
			[]InstalledPackage{dpkg("libssl3", "3.0.2-0ubuntu1.15", "openssl", ""), dpkg("openssl", "3.0.2-0ubuntu1.15", "openssl", "")},
			[]string{"UBUNTU-CVE-1 openssl [libssl3 openssl] 3.0.2-0ubuntu1.15 available 3.0.2-0ubuntu1.16"}},
		{"a library with a version of its own, and a rebuild", bookworm, []AffectedRow{row("DEBIAN-CVE-1", bookworm, "glibc", "2.36-9+deb12u7"), row("DEBIAN-CVE-2", bookworm, "lvm2", "2.03.16-3")},
			[]InstalledPackage{dpkg("libc6", "2.36-9+deb12u4", "glibc", ""), dpkg("libdevmapper1.02.1", "2:1.02.185-2", "lvm2", "2.03.16-2"), dpkg("locales", "2.36-9+deb12u7+b1", "glibc", "2.36-9+deb12u7")},
			[]string{"DEBIAN-CVE-1 glibc [libc6] 2.36-9+deb12u4 available 2.36-9+deb12u7", "DEBIAN-CVE-2 lvm2 [libdevmapper1.02.1] 2.03.16-2 available 2.03.16-3"}},
		{"an old agent finds what is called like its source", bookworm, []AffectedRow{row("DEBIAN-CVE-1", bookworm, "openssl", "3.1")},
			[]InstalledPackage{dpkg("openssl", "3.0", "", ""), dpkg("libssl3", "3.0", "", "")}, []string{"DEBIAN-CVE-1 openssl [openssl] 3.0 available 3.1"}},
		{"a fix for subscribers", jammy, []AffectedRow{row("UBUNTU-CVE-1", jammy, "x", "1.0-1ubuntu1+esm1", pro)},
			[]InstalledPackage{dpkg("x", "1.0-1ubuntu1", "x", "")}, []string{"UBUNTU-CVE-1 x [x] 1.0-1ubuntu1 subscription Ubuntu Pro 1.0-1ubuntu1+esm1"}},
		{"on a host that has the subscription", jammy, []AffectedRow{row("UBUNTU-CVE-1", jammy, "x", "1.0-1ubuntu1+esm1", pro)},
			[]InstalledPackage{dpkg("x", "1.0-1ubuntu1", "x", ""), dpkg("y", "2+esm3", "y", "")}, []string{"UBUNTU-CVE-1 x [x] 1.0-1ubuntu1 available 1.0-1ubuntu1+esm1"}},
		{"fixed for everybody too, and either is enough", jammy, []AffectedRow{row("UBUNTU-CVE-1", jammy, "x", "3+esm1", pro), row("UBUNTU-CVE-1", jammy, "x", "4")},
			[]InstalledPackage{dpkg("x", "3", "x", "")}, []string{"UBUNTU-CVE-1 x [x] 3 available 4"}},
		{"the subscriber's version is fixed", jammy, []AffectedRow{row("UBUNTU-CVE-1", jammy, "x", "3+esm1", pro), row("UBUNTU-CVE-1", jammy, "x", "4")},
			[]InstalledPackage{dpkg("x", "3+esm1", "x", "")}, []string{}},
		{"no fix, and none coming", bookworm, []AffectedRow{row("DEBIAN-CVE-1", bookworm, "x", ""), row("DEBIAN-CVE-2", bookworm, "x", "", urgency("unimportant"))},
			[]InstalledPackage{dpkg("x", "3", "x", "")}, []string{"DEBIAN-CVE-1 x [x] 3 none", "DEBIAN-CVE-2 x [x] 3 wont_fix"}},
		{"a bulletin repeats its CVEs, and stands in for those without an entry", bookworm,
			[]AffectedRow{row("DSA-1", bookworm, "x", "4", cves("CVE-1")), row("DEBIAN-CVE-1", bookworm, "x", "4"), row("DSA-2", bookworm, "x", "5", cves("CVE-1", "CVE-3"))},
			[]InstalledPackage{dpkg("x", "3", "x", "")}, []string{"DEBIAN-CVE-1 x [x] 3 available 4", "DSA-2 x [x] 3 available 5"}},
		{"the kernel, and not its headers", bookworm, []AffectedRow{row("DEBIAN-CVE-1", bookworm, "linux", "6.1.90-1")},
			[]InstalledPackage{dpkg("linux-image-6.1.0-18-amd64", "6.1.76-1", "linux-signed-amd64", "6.1.76+1"), dpkg("linux-libc-dev", "6.1.76-1", "linux", "")},
			[]string{"DEBIAN-CVE-1 linux [linux-image-6.1.0-18-amd64] 6.1.76-1 available 6.1.90-1"}},
		{"rpm lists the packages, each with its own version", nine, []AffectedRow{row("RLSA-1", nine, "openssl", "1:3.0.7-28.el9"), row("RLSA-1", nine, "openssl-libs", "1:3.0.7-28.el9")},
			[]InstalledPackage{rpm("openssl", "1:3.0.7-27.el9", "openssl", "3.0.7-27.el9", ""), rpm("openssl-libs", "1:3.0.7-27.el9", "openssl", "3.0.7-27.el9", "")},
			[]string{"RLSA-1 openssl [openssl openssl-libs] 1:3.0.7-27.el9 available 1:3.0.7-28.el9"}},
		{"an rpm advisory that names only the source", nine, []AffectedRow{row("RLSA-1", nine, "openssl", "1:3.0.7-28.el9")},
			[]InstalledPackage{rpm("openssl-libs", "1:3.0.7-27.el9", "openssl", "3.0.7-27.el9", "")}, []string{"RLSA-1 openssl [openssl-libs] 3.0.7-27.el9 available 3.0.7-28.el9"}},
		{"or one of those it built", nine, []AffectedRow{row("RLSA-1", nine, "glibc", "0:2.34-100.el9_4.2")},
			[]InstalledPackage{rpm("glibc", "2.34-60.el9", "glibc", "2.34-60.el9", ""), rpm("glibc-common", "2.34-60.el9", "glibc", "2.34-60.el9", "")},
			[]string{"RLSA-1 glibc [glibc glibc-common] 2.34-60.el9 available 2.34-100.el9_4.2"}},
		{"another repository's build", bookworm, []AffectedRow{row("DEBIAN-CVE-1", bookworm, "nginx", ""), row("DEBIAN-CVE-2", bookworm, "nginx", "1.26.0-1")},
			[]InstalledPackage{dpkg("nginx", "1.25.3-1~bookworm", "nginx", "")}, []string{"DEBIAN-CVE-2 nginx [nginx] 1.25.3-1~bookworm available 1.26.0-1"}},
		{"and is fixed, whatever the epoch the source does not have", nine, []AffectedRow{row("RLSA-1", nine, "openssl", "1:3.0.7-28.el9")},
			[]InstalledPackage{rpm("openssl-libs", "1:3.0.7-28.el9", "openssl", "3.0.7-28.el9", "")}, []string{}},
		{"another stream of the module, and no module", nine, []AffectedRow{row("RLSA-20", nine, "nodejs", "1:20.9.0-1.module+el9+1", module("nodejs:20")), row("RLSA-0", nine, "nodejs", "1:19.0-1.el9")},
			[]InstalledPackage{rpm("nodejs", "1:18.1.0-1.module+el9+1", "nodejs", "18.1.0-1.module+el9+1", "nodejs:18")}, []string{}},
		{"the same stream", nine, []AffectedRow{row("RLSA-18", nine, "nodejs", "1:18.2.0-1.module+el9+1", module("nodejs:18"))},
			[]InstalledPackage{rpm("nodejs", "1:18.1.0-1.module+el9+1", "nodejs", "", "nodejs:18")}, []string{"RLSA-18 nodejs [nodejs] 1:18.1.0-1.module+el9+1 available 1:18.2.0-1.module+el9+1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := []string{}
			for _, m := range NewIndex(c.rows).Match(Host{Release: c.rel, Packages: c.pkgs}, time.Now()) {
				got = append(got, strings.TrimSpace(fmt.Sprint(m.VulnID, " ", m.Package, " ", m.Packages, " ", m.Version, " ", m.FixState, " ", strings.TrimSpace(m.FixedIn+m.Subscription+" "+m.SubscriptionFix))))
			}
			slices.Sort(got)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

// Ubuntu's own versions look a lot like those of the vendors that build for it.
func TestVendorBuild(t *testing.T) {
	for version, want := range map[string]bool{
		"1.25.3-1~bookworm": true, "1.25.3-1~jammy": true, "15.5-1.pgdg120+1": true, "5:24.0.7-1~debian.12~bookworm": true, "5:24.0.7-1~ubuntu.22.04~jammy": true,
		"18.19.0-1nodesource1": true, "8.0.35-1debian12": true, "8.0.35-1ubuntu22.04": true, "8.2.13-1+0~20231124.15+debian12~1.gbp1": true,
		"3.7.3-4ubuntu1.3": false, "2.35-0ubuntu3.6": false, "1:4.8.1-2ubuntu2.1": false, "3.0.2-0ubuntu1.12": false, "2:8.39-13ubuntu0.22.04.1": false,
		"1.9.2-2ubuntu0.20.04.1": false, "1.22.1-9+deb12u1": false, "2.36-9+deb12u4": false, "249.11-0ubuntu3.11": false,
	} {
		if vendorBuild.MatchString(version) != want {
			t.Errorf("%s: want %v", version, want)
		}
	}
}

func TestCoverage(t *testing.T) {
	old, now := []InstalledPackage{dpkg("bash", "5", "", "")}, []InstalledPackage{dpkg("bash", "5", "bash", "")}
	for _, c := range []struct {
		h              Host
		stored         bool
		status, reason string
	}{
		{Host{Release: "Debian:12", Packages: now}, true, Covered, ""},
		{Host{Release: "Debian:12", Packages: old}, true, Partial, ReasonOldAgent},
		{Host{Release: "AlmaLinux:9", Packages: old}, true, Covered, ""}, // its advisories list the installed names
		{Host{Release: "Rocky Linux:9", Packages: now}, true, Partial, ReasonIncompleteFeed},
		{Host{Release: "Ubuntu:23.10", Packages: now}, false, NotCovered, ReasonNoAdvisories},
		{Host{Release: "Debian:12"}, true, NotCovered, ReasonNoPackages},
		{Host{Reason: ReasonUnsupportedOS, Packages: now}, false, NotCovered, ReasonUnsupportedOS},
	} {
		if got := c.h.Coverage(c.stored); got.Status != c.status || got.Reason != c.reason {
			t.Errorf("%+v: %s %s", c.h, got.Status, got.Reason)
		}
	}
}
