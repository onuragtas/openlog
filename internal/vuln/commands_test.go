package vuln

import (
	"reflect"
	"testing"
	"time"
)

func TestCommands(t *testing.T) {
	for _, c := range []struct {
		action, release string
		packages, want  []string
	}{
		{ActionUpdate, "Ubuntu:24.04", []string{"openssl", "libssl3t64", "openssl"}, []string{"sudo apt-get update && sudo apt-get install --only-upgrade libssl3t64 openssl"}},
		{ActionUpdate, "AlmaLinux:9", []string{"openssl-libs"}, []string{"sudo dnf upgrade openssl-libs"}},
		{ActionUpdate, "Red Hat:7", []string{"openssl"}, []string{"sudo yum upgrade openssl"}},
		{ActionUpdate, "Alpine:v3.20", []string{"busybox"}, []string{"sudo apk update && sudo apk upgrade busybox"}},
		{ActionUpdate, "SUSE:15.6", []string{"curl"}, []string{"sudo zypper refresh && sudo zypper update curl"}},
		// A host says what its packages are called, and somebody pastes this into a root shell.
		{ActionUpdate, "Debian:12", []string{"curl", "x; rm -rf ~", "$(id)", "--allow-downgrades", "a\nb"}, []string{"sudo apt-get update && sudo apt-get install --only-upgrade curl"}},
		{ActionUpdate, "Debian:12", []string{"`id`"}, []string{}},
		{ActionReboot, "Debian:12", nil, []string{"sudo reboot"}},
		{ActionUpdateReboot, "Ubuntu:22.04", nil, []string{"sudo apt-get update && sudo apt-get upgrade --with-new-pkgs", "sudo reboot"}},
		{ActionUpdateReboot, "Rocky Linux:9", nil, []string{"sudo dnf upgrade 'kernel*'", "sudo reboot"}},
		{ActionRemoveKernel, "Debian:12", nil, []string{"sudo apt-get autoremove --purge"}},
		{ActionRemove, "Ubuntu:24.04", []string{"libglapi-mesa", "; reboot"}, []string{"apt-get -s remove libglapi-mesa", "sudo apt-get remove libglapi-mesa"}},
		{ActionRemove, "Red Hat:7", []string{"x"}, []string{"sudo yum remove --assumeno x", "sudo yum remove x"}},
		{ActionRemove, "Debian:12", []string{"; reboot"}, []string{}},
		{ActionNoFix, "Debian:12", []string{"curl"}, []string{}},
		{ActionUpdate, "Windows", []string{"curl"}, []string{}},
	} {
		if got := Commands(c.action, c.release, c.packages); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s on %s: %q, want %q", c.action, c.release, got, c.want)
		}
	}
}

func TestNewestVersion(t *testing.T) {
	// As text, .9 would come after .10.
	if got := NewestVersion("Ubuntu:24.04", []string{"3.0.13-0ubuntu3.9", "", "3.0.13-0ubuntu3.10"}); got != "3.0.13-0ubuntu3.10" {
		t.Error(got)
	}
}

func TestMatchKernel(t *testing.T) {
	const noble = "Ubuntu:24.04"
	rows := []AffectedRow{row("UBUNTU-CVE-1", noble, "linux", "6.8.0-51.52"), row("UBUNTU-CVE-2", noble, "linux", "6.8.0-60.63"), row("UBUNTU-CVE-3", noble, "linux", "6.8.0-45.45")}
	image := func(release, version string) InstalledPackage {
		return dpkg("linux-image-"+release+"-generic", version, "linux-signed", version)
	}
	host := Host{Release: noble, facts: runtimeFacts{kernel: "6.8.0-45-generic"}, Packages: []InstalledPackage{
		image("6.8.0-40", "6.8.0-40.40"), image("6.8.0-45", "6.8.0-45.45"), image("6.8.0-51", "6.8.0-51.52"), dpkg("linux-modules-6.8.0-45-generic", "6.8.0-45.45", "linux", "")}}
	got := map[string]Match{}
	for _, m := range NewIndex(rows).Match(host, time.Now()) {
		got[m.VulnID] = m
	}
	// The version is the running kernel's, although an older one comes first by name.
	if m := got["UBUNTU-CVE-1"]; m.Exposure.Running != Yes || m.Version != "6.8.0-45.45" || m.FixInstalled != "6.8.0-51-generic" {
		t.Errorf("fixed by a reboot: %+v", m)
	}
	if m := got["UBUNTU-CVE-2"]; m.Exposure.Running != Yes || m.FixInstalled != "" {
		t.Errorf("the installed kernel has this one too: %+v", m)
	}
	if m := got["UBUNTU-CVE-3"]; m.Exposure.Running != No || m.Version != "6.8.0-40.40" || m.FixInstalled != "" {
		t.Errorf("only the old kernel has it: %+v", m)
	}
}
