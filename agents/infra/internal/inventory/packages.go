package inventory

import (
	"context"
	"os/exec"
	"sort"
	"strings"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
	"github.com/onuragtas/openlog/agents/infra/internal/rpmdb"
)

// Package is the body of a "package" item.
type Package struct {
	Manager string `json:"manager"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
	// Source is the source package (dpkg, apk, rpm), which is what a distribution's security advisories name. It is always
	// set there, also when it is the package's own name: its absence tells the server that this agent does not know.
	Source string `json:"source,omitempty"`
	// SourceVersion is set when it is not Version: a library with a version of its own, a binary-only rebuild ("+b1"), or an
	// rpm, whose source has no epoch.
	SourceVersion string `json:"source_version,omitempty"`
	// Module is the "name:stream" of a modular rpm.
	Module string `json:"module,omitempty"`
	// Hold: somebody told dpkg to keep this version (apt-mark hold).
	Hold bool `json:"hold,omitempty"`
	// Candidate is a newer version that the host's repositories offer, and DroppedIn the newer version of the source that the
	// distribution builds without this package (aptlists.go). Both are versions of the source, as SourceVersion is, and both are
	// only known where OSInfo.PackageLists says so.
	Candidate string `json:"candidate,omitempty"`
	DroppedIn string `json:"dropped_in,omitempty"`
}

// Key returns <manager>:<name>.
func (p Package) Key() string { return p.Manager + ":" + p.Name }

// Package database locations, also used for change fingerprints.
const (
	DpkgStatusPath   = "/var/lib/dpkg/status"
	ApkInstalledPath = "/lib/apk/db/installed"
	RpmDBDir         = "/var/lib/rpm"
)

// RpmSQLitePaths are the rpmdb.sqlite locations in lookup order (Fedora 36+
// moved the database to /usr/lib/sysimage/rpm and keeps /var/lib/rpm as a link).
var RpmSQLitePaths = []string{"/var/lib/rpm/rpmdb.sqlite", "/usr/lib/sysimage/rpm/rpmdb.sqlite"}

// RpmFingerprintPaths are stamped for change detection.
var RpmFingerprintPaths = []string{
	RpmDBDir, "/var/lib/rpm/rpmdb.sqlite", "/var/lib/rpm/rpmdb.sqlite-wal", "/var/lib/rpm/Packages",
	"/usr/lib/sysimage/rpm/rpmdb.sqlite", "/usr/lib/sysimage/rpm/rpmdb.sqlite-wal", "/usr/lib/sysimage/rpm/Packages.db",
}

// ParseDpkgStatus parses /var/lib/dpkg/status and returns installed packages.
func ParseDpkgStatus(data []byte) []Package {
	var out []Package
	for _, para := range paragraphs(string(data)) {
		fields := map[string]string{}
		for line := range strings.Lines(para) {
			if line == "" || line[0] == ' ' || line[0] == '\t' {
				continue // continuation line
			}
			k, v, ok := strings.Cut(line, ":")
			if ok {
				fields[k] = strings.TrimSpace(v)
			}
		}
		st := strings.Fields(fields["Status"])
		if fields["Package"] == "" || len(st) < 3 || st[2] != "installed" {
			continue
		}
		p := Package{Manager: "dpkg", Name: fields["Package"], Version: fields["Version"], Arch: fields["Architecture"], Hold: st[0] == "hold"}
		p.setSource(parseDpkgSource(fields["Source"]))
		out = append(out, p)
	}
	return out
}

// parseDpkgSource parses the Source field, "name" or "name (version)". dpkg leaves it out when it would repeat the package's
// own name and version.
func parseDpkgSource(field string) (name, version string) {
	name, rest, _ := strings.Cut(field, " ")
	return name, strings.Trim(strings.TrimSpace(rest), "()")
}

func (p *Package) setSource(name, version string) {
	if p.Source = name; name == "" {
		p.Source = p.Name
	}
	if version != p.Version {
		p.SourceVersion = version
	}
}

// ParseApkInstalled parses the Alpine /lib/apk/db/installed database.
func ParseApkInstalled(data []byte) []Package {
	var out []Package
	for _, para := range paragraphs(string(data)) {
		p := Package{Manager: "apk"}
		origin := ""
		for line := range strings.Lines(para) {
			line = strings.TrimRight(line, "\n")
			if len(line) < 2 || line[1] != ':' {
				continue
			}
			switch line[0] {
			case 'P':
				p.Name = line[2:]
			case 'V':
				p.Version = line[2:]
			case 'A':
				p.Arch = line[2:]
			case 'o':
				origin = line[2:]
			}
		}
		if p.Name != "" {
			p.setSource(origin, "")
			out = append(out, p)
		}
	}
	return out
}

// collectRPM reads rpmdb.sqlite directly (RHEL/Rocky/Alma 9+, Fedora 33+).
// Older Berkeley DB (RHEL 7/8) and ndb (SUSE) databases are read by running
// "rpm -qa" when an rpm binary is available to the agent (with --root when
// host.root_path is not "/"); otherwise they are skipped.
func collectRPM(fs *hostfs.FS) []Package {
	var pkgs []rpmdb.Package
	found := false
	for _, p := range RpmSQLitePaths {
		if _, err := fs.Stat(p); err != nil {
			continue
		}
		found = true
		var err error
		if pkgs, err = rpmdb.ReadSQLite(fs.Path(p)); err == nil {
			break
		}
		pkgs = nil
	}
	if len(pkgs) == 0 {
		legacy := false
		for _, p := range []string{"/var/lib/rpm/Packages", "/usr/lib/sysimage/rpm/Packages.db"} {
			if _, err := fs.Stat(p); err == nil {
				legacy = true
			}
		}
		if legacy || found {
			if rpmPath, err := exec.LookPath("rpm"); err == nil {
				pkgs, _ = rpmdb.ReadCLI(context.Background(), rpmPath, fs.Root())
			}
		}
	}
	out := make([]Package, 0, len(pkgs))
	for _, p := range pkgs {
		pkg := Package{Manager: "rpm", Name: p.Name, Version: p.Version, Arch: p.Arch, Module: p.Module}
		if p.SourceName != "" { // not in a header: then it is not known, and not the package's own name
			pkg.setSource(p.SourceName, p.SourceVersion)
		}
		out = append(out, pkg)
	}
	return out
}

func collectPackages(fs *hostfs.FS) []Package {
	var out []Package
	if b, err := fs.ReadFile(DpkgStatusPath); err == nil {
		out = append(out, ParseDpkgStatus(b)...)
	}
	if b, err := fs.ReadFile(ApkInstalledPath); err == nil {
		out = append(out, ParseApkInstalled(b)...)
	}
	out = append(out, collectRPM(fs)...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key() < out[j].Key() })
	return out
}

func paragraphs(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n\n")
}
