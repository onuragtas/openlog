package vuln

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// Some packages of real images, the advisories of the OSV exports about them, and what Trivy 0.77 found in the same images
// (2027-01-01). openlog has to find the same, except where the reason for a difference is known and written down here.
func TestAgainstTrivy(t *testing.T) {
	var images []struct {
		Image      string             `json:"image"`
		OS         osItem             `json:"os"`
		Packages   []InstalledPackage `json:"packages"`
		Advisories []json.RawMessage  `json:"advisories"`
		Trivy      [][3]string        `json:"trivy"` // CVE, installed package, fixed version
	}
	if err := json.Unmarshal(sample(t, "trivy_sample.json"), &images); err != nil {
		t.Fatal(err)
	}
	// Reported by one of the two only.
	known := map[string]string{
		"ubuntu:jammy-20240111 trivy CVE-2026-40558":     "Ubuntu's entry for the CVE leaves the release out although its tracker has a fix (…~surge1)",
		"debian:bookworm-20240110 trivy TEMP-":           "a provisional number of Debian's tracker, which the feed does not carry",
		"debian:bookworm-20240110 trivy DLA-":            "a new time zone database is no vulnerability",
		"debian:bookworm-20240110 openlog CVE-2025-8941": "open according to the feed, unknown to Trivy",
		"rockylinux:9.2 trivy CVE-2018-25032":            "Rocky's feed lacks the advisory: the host is reported as covered in part",
		"rockylinux:9.2 trivy CVE-2024-264":              "as above",
		"rockylinux:9.2 openlog CVE-2023-30079":          "the second CVE of RLSA-2023:4347",
		"ubuntu:jammy-20240111 openlog ":                 "open according to the feed; Trivy leaves out what Ubuntu's tracker calls ignored or deferred, which the feed does not say",
		"ubuntu:noble-20240423 openlog ":                 "as above",
	}
	explained := func(image, tool, id string) bool {
		for k := range known {
			if strings.HasPrefix(image+" "+tool+" "+id, k) {
				return true
			}
		}
		return false
	}
	for _, in := range images {
		h := Host{Packages: in.Packages}
		h.Release, _ = ReleaseFor(in.OS.ID, in.OS.VersionID)
		var rows []AffectedRow
		for _, doc := range in.Advisories {
			v, ok := ParseOSV(doc)
			var extra struct {
				Entries []string `json:"x_entries"` // the entries per CVE that the export has
			}
			_ = json.Unmarshal(doc, &extra)
			entries := map[string]uint32{}
			for _, e := range extra.Entries {
				entries[e] = 1
			}
			if !ok || v.Withdrawn || namesNoFlaw(v) || repeatsEntries(v, entries) {
				continue
			}
			var cves []string
			for _, a := range v.Aliases {
				if strings.HasPrefix(a, "CVE-") {
					cves = append(cves, a)
				}
			}
			for _, a := range v.Affected {
				if a.Ecosystem == h.Release {
					rows = append(rows, AffectedRow{Affected: a, VulnID: v.ID, Severity: v.Severity, CVEs: cves})
				}
			}
		}
		byID := map[string][]string{}
		for _, r := range rows {
			byID[r.VulnID] = r.CVEs
		}
		ours := map[string]Match{}
		for _, m := range NewIndex(rows).Match(h, time.Now()) {
			ids := byID[m.VulnID]
			if len(ids) == 0 {
				ids = []string{m.VulnID}
			}
			for _, id := range ids {
				for _, p := range m.Packages {
					ours[id+" "+p] = m
				}
			}
		}
		theirs := map[string]string{}
		both := 0
		for _, f := range in.Trivy {
			key := f[0] + " " + f[1]
			theirs[key] = f[2]
			m, ok := ours[key]
			if !ok {
				if !explained(in.Image, "trivy", f[0]) {
					t.Errorf("%s: only Trivy finds %s, fixed in %q", in.Image, key, f[2])
				}
				continue
			}
			both++
			if (f[2] == "") != (m.FixedIn == "") && !strings.Contains(key, "libtirpc") { // fixed since Trivy's database was built
				t.Errorf("%s: %s is fixed in %q, openlog says %q (%s)", in.Image, key, f[2], m.FixedIn, m.FixState)
			}
		}
		var extra []string
		for key := range ours {
			if _, ok := theirs[key]; !ok {
				// On Ubuntu the reason is only good for what has no fix, and for a notice without a CVE, which Trivy does not know.
				unexpected := strings.HasPrefix(in.Image, "ubuntu") && ours[key].FixState != FixNone && !strings.HasPrefix(key, "USN-")
				if unexpected || !explained(in.Image, "openlog", key) {
					extra = append(extra, key)
				}
			}
		}
		slices.Sort(extra)
		if len(extra) > 0 {
			t.Errorf("%s: only openlog finds %q", in.Image, extra)
		}
		if both == 0 || both < len(in.Trivy)*3/5 {
			t.Errorf("%s: %d of Trivy's %d findings", in.Image, both, len(in.Trivy))
		}
		t.Logf("%s: Trivy %d, openlog %d, both %d", in.Image, len(theirs), len(ours), both)
	}
}
