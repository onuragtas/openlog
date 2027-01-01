package vuln

import (
	"regexp"
	"slices"
	"strings"
)

// What a person does about a group of findings (D-167).
const (
	ActionUpdate       = "update"        // install the fixed version
	ActionRemove       = "remove"        // the distribution no longer builds the package, so no version will fix it
	ActionReboot       = "reboot"        // the fixed kernel is installed and not running
	ActionUpdateReboot = "update_reboot" // the kernel has a fix that is not installed
	ActionRemoveKernel = "remove_kernel" // only kernels that do not run have it
	ActionSubscription = "subscription"  // the fix is for subscribers
	ActionNoFix        = "no_fix"        // there is none
)

// packageName is what a package can be called. The names come from the hosts and end up in a command that somebody pastes into
// a root shell, so anything else is left out of it.
var packageName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,127}$`)

// Commands returns the shell commands that do the action on a host of the release, to be copied: openlog never runs them. Each
// stands for itself, so that the reboot can wait for the night. There is none for what no command does.
func Commands(action, release string, packages []string) []string {
	d, ok := distributionOf(release)
	if !ok {
		return []string{}
	}
	names := slices.DeleteFunc(slices.Clone(packages), func(p string) bool { return !packageName.MatchString(p) })
	slices.Sort(names)
	list := strings.Join(slices.Compact(names), " ")
	rpm, zypper := rpmTool(d, release)
	reboot := "sudo reboot"
	switch {
	case action == ActionReboot:
		return []string{reboot}
	case action == ActionUpdate && list != "":
		switch {
		case d.scheme == SchemeDpkg:
			return []string{"sudo apt-get update && sudo apt-get install --only-upgrade " + list}
		case d.scheme == SchemeAPK:
			return []string{"sudo apk update && sudo apk upgrade " + list}
		case zypper:
			return []string{"sudo zypper refresh && sudo zypper update " + list}
		}
		return []string{"sudo " + rpm + " upgrade " + list}
	case action == ActionRemove && list != "":
		// The first only shows what goes, which can be more than what was named. The second asks when it is more.
		switch {
		case d.scheme == SchemeDpkg:
			return []string{"apt-get -s remove " + list, "sudo apt-get remove " + list}
		case d.scheme == SchemeAPK:
			return []string{"apk del --simulate " + list, "sudo apk del " + list}
		case zypper:
			return []string{"sudo zypper remove --dry-run " + list, "sudo zypper remove " + list}
		}
		return []string{"sudo " + rpm + " remove --assumeno " + list, "sudo " + rpm + " remove " + list}
	case action == ActionUpdateReboot:
		// A new kernel is a new package, which the kernel's metapackage brings in. Its name differs per host, so the
		// command upgrades everything, as the distribution's own instructions do.
		switch {
		case d.scheme == SchemeDpkg:
			return []string{"sudo apt-get update && sudo apt-get upgrade --with-new-pkgs", reboot}
		case d.scheme == SchemeAPK:
			return []string{"sudo apk update && sudo apk upgrade", reboot}
		case zypper:
			return []string{"sudo zypper refresh && sudo zypper patch", reboot}
		}
		return []string{"sudo " + rpm + " upgrade 'kernel*'", reboot}
	case action == ActionRemoveKernel:
		switch {
		case d.scheme == SchemeDpkg:
			return []string{"sudo apt-get autoremove --purge"}
		case zypper:
			return []string{"sudo zypper purge-kernels"}
		case d.scheme == SchemeRPM && rpm == "dnf":
			return []string{"sudo dnf remove --oldinstallonly"}
		}
	}
	return []string{}
}

func rpmTool(d distribution, release string) (tool string, zypper bool) {
	if release == "Red Hat:7" {
		return "yum", false
	}
	return "dnf", d.name == "SUSE" || d.name == "openSUSE"
}

// Reasons of a note that are about every host, next to BlockedReasons.
const (
	NoteCheck    = "check"     // what to look at when the update changed nothing
	NoteKeptBack = "kept_back" // what apt means when it leaves the kernel out
)

// NoteCommands returns what to run for a note beside the commands of an action: what the repositories have, and for a package
// that may no longer be built also how to remove it.
func NoteCommands(reason, release string, packages []string) []string {
	d, ok := distributionOf(release)
	if !ok {
		return []string{}
	}
	names := slices.DeleteFunc(slices.Clone(packages), func(p string) bool { return !packageName.MatchString(p) })
	slices.Sort(names)
	list := strings.Join(slices.Compact(names), " ")
	switch {
	case reason == NoteKeptBack:
		if d.scheme == SchemeDpkg {
			return []string{"apt-mark showhold"}
		}
		return []string{}
	case list == "" || reason == BlockedHeld:
		return []string{}
	case reason == BlockedDropped:
		return Commands(ActionRemove, release, packages)
	}
	rpm, zypper := rpmTool(d, release)
	check := rpm + " list --showduplicates " + list
	switch {
	case d.scheme == SchemeDpkg:
		check = "apt-cache policy " + list
	case d.scheme == SchemeAPK:
		check = "apk policy " + list
	case zypper:
		check = "zypper info " + list
	}
	out := []string{check}
	if reason == BlockedOthersFixed {
		out = append(out, Commands(ActionRemove, release, packages)...)
	}
	return out
}

// NewestVersion returns the newest of some versions of one package, as the release orders them.
func NewestVersion(release string, versions []string) string {
	newest, scheme := "", SchemeForEcosystem(release)
	for _, v := range versions {
		if v != "" && (newest == "" || Compare(scheme, v, newest) > 0) {
			newest = v
		}
	}
	return newest
}
