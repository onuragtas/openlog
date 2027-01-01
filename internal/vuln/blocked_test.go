package vuln

import (
	"reflect"
	"testing"
	"time"
)

// Ubuntu 24.04 went from mesa 24.2.8 to 25.2.8, which no longer builds libglapi-mesa: the versions are those of a real host.
func TestBlocked(t *testing.T) {
	const (
		noble = "Ubuntu:24.04"
		old   = "24.2.8-1ubuntu1~24.04.1"
		fixed = "25.2.8-0ubuntu0.24.04.2"
		new   = "25.2.8-0ubuntu0.24.04.4"
	)
	rows := []AffectedRow{row("UBUNTU-CVE-1", noble, "mesa", fixed), row("UBUNTU-CVE-2", noble, "linux", "6.8.0-60.63")}
	with := func(name, version string, change func(*InstalledPackage)) InstalledPackage {
		p := dpkg(name, version, "mesa", "")
		if change != nil {
			change(&p)
		}
		return p
	}
	dropped := func(p *InstalledPackage) { p.DroppedIn = new }
	held := func(p *InstalledPackage) { p.Hold, p.Candidate = true, new }
	offers := func(v string) func(*InstalledPackage) { return func(p *InstalledPackage) { p.Candidate = v } }
	for name, c := range map[string]struct {
		lists    bool
		packages []InstalledPackage
		blocked  map[string]string
		offered  string
		by       string
	}{
		"no longer built": {true, []InstalledPackage{with("libglapi-mesa", old, dropped), with("libgbm1", new, nil)}, map[string]string{"libglapi-mesa": "dropped"}, new, "dropped"},
		"the rest of the source can be updated": {true, []InstalledPackage{with("libglapi-mesa", old, dropped), with("libgbm1", old, offers(new))},
			map[string]string{"libglapi-mesa": "dropped"}, new, ""},
		"an ordinary update": {true, []InstalledPackage{with("libgbm1", old, offers(new))}, nil, "", ""},
		"on hold":            {true, []InstalledPackage{with("libgbm1", old, held), with("libgl1-mesa-dri", new, nil)}, map[string]string{"libgbm1": "held"}, new, "held"},
		"nothing newer":      {true, []InstalledPackage{with("libgbm1", old, nil)}, map[string]string{"libgbm1": "not_offered"}, "", "not_offered"},
		"newer, and not new enough": {true, []InstalledPackage{with("libgbm1", old, offers("25.2.8-0ubuntu0.24.04.1"))}, map[string]string{"libgbm1": "not_offered"},
			"25.2.8-0ubuntu0.24.04.1", "not_offered"},
		// An agent that does not look at the repositories: the same as a partial upgrade, and so only a hint.
		"an older agent":                     {false, []InstalledPackage{with("libglapi-mesa", old, nil), with("libgbm1", new, nil)}, map[string]string{"libglapi-mesa": "others_fixed"}, "", "others_fixed"},
		"an older agent, nothing is updated": {false, []InstalledPackage{with("libglapi-mesa", old, nil), with("libgbm1", old, nil)}, nil, "", ""},
	} {
		got := NewIndex(rows).Match(Host{Release: noble, Packages: c.packages, packageLists: c.lists}, time.Now())
		if len(got) != 1 {
			t.Fatalf("%s: %d findings", name, len(got))
		}
		m := got[0]
		if !reflect.DeepEqual(m.Blocked, c.blocked) || m.Offered != c.offered || m.FixState != FixAvailable || m.FixedIn != fixed {
			t.Errorf("%s: %v, offered %q, fix %s in %q", name, m.Blocked, m.Offered, m.FixState, m.FixedIn)
		}
		if by := BlockedBy(m.Blocked, m.Packages); by != c.by {
			t.Errorf("%s: blocked by %q, want %q", name, by, c.by)
		}
	}
	// Every release of a kernel is a package of its own, so the next one never has the last one's. That is no reason to remove it.
	kernel := dpkg("linux-image-6.8.0-45-generic", "6.8.0-45.45", "linux-signed", "")
	kernel.DroppedIn = "6.8.0-60.63"
	if got := NewIndex(rows).Match(Host{Release: noble, Packages: []InstalledPackage{kernel}, packageLists: true}, time.Now()); len(got) != 1 || got[0].Blocked != nil {
		t.Errorf("a kernel: %+v", got)
	}
}

func TestNoteCommands(t *testing.T) {
	for _, c := range []struct {
		reason, release string
		want            []string
	}{
		{NoteCheck, "Ubuntu:24.04", []string{"apt-cache policy libgbm1"}},
		{NoteCheck, "AlmaLinux:9", []string{"dnf list --showduplicates libgbm1"}},
		{NoteKeptBack, "Ubuntu:24.04", []string{"apt-mark showhold"}},
		{NoteKeptBack, "AlmaLinux:9", []string{}},
		{BlockedHeld, "Debian:12", []string{}},
		{BlockedNotOffered, "Debian:12", []string{"apt-cache policy libgbm1"}},
		{BlockedOthersFixed, "Debian:12", []string{"apt-cache policy libgbm1", "apt-get -s remove libgbm1", "sudo apt-get remove libgbm1"}},
		{BlockedOthersFixed, "openSUSE:15.6", []string{"zypper info libgbm1", "sudo zypper remove --dry-run libgbm1", "sudo zypper remove libgbm1"}},
		{BlockedOthersFixed, "Alpine:v3.20", []string{"apk policy libgbm1", "apk del --simulate libgbm1", "sudo apk del libgbm1"}},
		{BlockedDropped, "Debian:12", []string{"apt-get -s remove libgbm1", "sudo apt-get remove libgbm1"}},
	} {
		if got := NoteCommands(c.reason, c.release, []string{"libgbm1", "$(id)"}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s on %s: %q, want %q", c.reason, c.release, got, c.want)
		}
		if got := NoteCommands(c.reason, c.release, []string{"$(id)"}); len(got) > 0 && c.reason != NoteKeptBack {
			t.Errorf("%s without a name: %q", c.reason, got)
		}
	}
}
