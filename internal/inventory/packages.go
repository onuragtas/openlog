package inventory

import (
	"path"
	"regexp"
	"strings"
)

// Which package does an executable or a service belong to? The inventory does not say: it lists package names and not
// the files they own. A name is therefore the only evidence, and it counts only when it is unambiguous, because both
// uses of the answer are about security. A wrong "nginx did this" would hide a change, and a wrong "not running" would
// push a finding down the list.

// systemDirs are where a distribution's packages put executables. The same name under /usr/local, /opt or a home
// directory was put there by someone else and says nothing about the package.
var systemDirs = []string{"/usr/bin/", "/usr/sbin/", "/bin/", "/sbin/", "/usr/lib/", "/usr/libexec/", "/lib/", "/lib64/", "/usr/lib64/"}

// InSystemDir reports whether an executable is where the package manager installs them.
func InSystemDir(exe string) bool {
	for _, d := range systemDirs {
		if strings.HasPrefix(exe, d) {
			return true
		}
	}
	return false
}

// programs maps a package to the programs it runs when they are not named after it. Keys are without the role and
// version suffixes baseName removes.
var programs = map[string][]string{
	"apache2":    {"apache2"},
	"bind9":      {"named"},
	"bind":       {"named"},
	"chrony":     {"chronyd"},
	"containerd": {"containerd", "containerd-shim-runc-v2"},
	"cronie":     {"crond"},
	"cups":       {"cupsd"},
	"dbus":       {"dbus-daemon", "dbus-broker"},
	"docker":     {"dockerd"},
	"docker-ce":  {"dockerd"},
	"docker.io":  {"dockerd"},
	"exim4":      {"exim4"},
	"httpd":      {"httpd"},
	"mariadb":    {"mariadbd", "mysqld"},
	"mysql":      {"mysqld"},
	"openssh":    {"sshd", "ssh"},
	"openvpn":    {"openvpn"},
	"php":        {"php-fpm"},
	"postfix":    {"master"},
	"postgresql": {"postgres", "postgresql"},
	"redis":      {"redis-server", "redis-check-rdb"},
	"rsyslog":    {"rsyslogd"},
	"samba":      {"smbd", "nmbd", "winbindd"},
	"squid":      {"squid"},
	"udev":       {"systemd-udevd"},
}

var (
	// roleSuffix is the part of a package name that says which piece of the software it is.
	roleSuffix = regexp.MustCompile(`-(server|daemon|core|bin|full|light|extras|fpm)$`)
	// versionSuffix is a version in the name: postgresql-16, mysql-server-8.0, php8.3.
	versionSuffix = regexp.MustCompile(`-?[0-9]+(\.[0-9]+)*$`)
	unitSuffix    = regexp.MustCompile(`\.[a-z]+$`)
	nameVersion   = regexp.MustCompile(`[0-9]+(\.[0-9]+)*`)
	dirVersion    = regexp.MustCompile(`/([0-9]+(?:\.[0-9]+)*)/`)
)

// baseName reduces a package or program name to the software's: "mysql-server-core-8.0" is "mysql".
func baseName(name string) string {
	for {
		short := roleSuffix.ReplaceAllString(versionSuffix.ReplaceAllString(name, ""), "")
		// Never down to nothing, or to a stub that would equal unrelated names.
		if short == name || len(short) < 3 {
			return name
		}
		name = short
	}
}

// PackageRuns reports whether a program (an executable's base name, or a unit's name without its suffix) is certainly
// the package's own. False means "cannot tell", never "is not".
func PackageRuns(pkg, program string) bool {
	if pkg == "" || program == "" {
		return false
	}
	pkg, program = strings.ToLower(pkg), strings.ToLower(program)
	if pkg == program {
		return true
	}
	if !versionsAgree(nameVersion.FindString(pkg), nameVersion.FindString(program)) {
		return false
	}
	base := baseName(pkg)
	// A client or a library shares its software's name and is not what runs.
	for _, part := range []string{"client", "lib", "dev", "doc", "utils", "tools", "module", "mod", "data", "plugin"} {
		if strings.HasPrefix(pkg, part) || strings.Contains(pkg, "-"+part) {
			return false
		}
	}
	short := baseName(program)
	if base == short {
		return true
	}
	for _, p := range programs[base] {
		if p == program || p == short {
			return true
		}
	}
	return false
}

// versionsAgree: python3 may be python3.11, and python2.7 may not. Without a version on one side there is nothing to say.
func versionsAgree(a, b string) bool {
	return a == "" || b == "" || a == b || strings.HasPrefix(a, b+".") || strings.HasPrefix(b, a+".")
}

// PackageRunsExe is PackageRuns for a full path, which can also name the version (/usr/lib/postgresql/16/bin/postgres).
func PackageRunsExe(pkg, exe string) bool {
	if !InSystemDir(exe) || !PackageRuns(pkg, path.Base(exe)) {
		return false
	}
	if m := dirVersion.FindStringSubmatch(exe); m != nil {
		return versionsAgree(nameVersion.FindString(pkg), m[1])
	}
	return true
}

// shipsFor is PackageRuns for what a package installs besides programs: Debian puts units and accounts into -common.
func shipsFor(pkg, name string) bool {
	return PackageRuns(strings.TrimSuffix(pkg, "-common"), name)
}

// packageForUnit finds the changed package that owns a unit, by the unit's name and by the program it starts.
func packageForUnit(names []string, unit, execStart string) string {
	stem := unitSuffix.ReplaceAllString(unit, "")
	stem, _, _ = strings.Cut(stem, "@")
	argv0, _, _ := strings.Cut(strings.TrimLeft(execStart, "-@:+!"), " ")
	program := ""
	if InSystemDir(argv0) {
		program = path.Base(argv0)
	}
	best := ""
	for _, name := range names {
		ours := shipsFor(name, stem) || shipsFor(name, program) ||
			// systemd ships units with names of their own (emergency.service, rescue.service) and starts its own helpers in them.
			name == "systemd" && (strings.HasPrefix(stem, "systemd-") || strings.Contains(argv0, "/systemd/") || program == "systemctl")
		if ours && len(name) > len(best) {
			best = name
		}
	}
	return best
}

// osPackage matches the packages that carry the release files and the kernel, which is what the "os" item describes.
var osPackage = regexp.MustCompile(`^(base-files|lsb-release|os-release|alpine-release|alpine-baselayout.*|[a-z]+-release(-.*)?|linux-(image|base|generic|virtual|lts|virt).*|kernel(-core)?)$`)
