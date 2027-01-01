package pkgdb

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ShippedFile is a program or library a package installed.
type ShippedFile struct {
	Package string
	// Path is where the file is now, which is another place when it was diverted.
	Path string
	// Digest is an MD5 or a SHA-256, by its length.
	Digest string
}

// Kind is dpkg, rpm or "".
func (d *DB) Kind() string {
	switch {
	case d.exists("/var/lib/dpkg/status"):
		return "dpkg"
	case d.exists("/var/lib/rpm") || d.exists("/usr/lib/sysimage/rpm"):
		return "rpm"
	}
	return ""
}

// programPlaces are where programs and libraries are, as norm writes them. What is elsewhere is documentation, data and configuration.
var programPlaces = regexp.MustCompile(`^/(?:bin|sbin|lib|lib32|lib64|usr/libexec|usr/lib32|usr/lib64)/`)

// Shipped lists the programs and libraries of those of the packages that are installed.
func (d *DB) Shipped(ctx context.Context, names []string) ([]ShippedFile, error) {
	switch d.Kind() {
	case "dpkg":
		return d.dpkgShipped(names)
	case "rpm":
		return d.rpmShipped(ctx, names)
	}
	return nil, errors.New("no dpkg or rpm on this host")
}

func (d *DB) dpkgShipped(names []string) ([]ShippedFile, error) {
	info := d.abs("/var/lib/dpkg/info")
	if _, err := os.ReadDir(info); err != nil {
		return nil, err
	}
	moved := d.diversions()
	var out []ShippedFile
	for _, name := range names {
		lists, _ := filepath.Glob(filepath.Join(info, name+":*.md5sums")) // of a library: libc6:amd64
		if one := filepath.Join(info, name+".md5sums"); len(lists) == 0 {
			lists = []string{one}
		}
		for _, l := range lists {
			scan(l, func(b []byte) {
				if len(b) <= 34 || b[32] != ' ' {
					return
				}
				f := ShippedFile{Package: name, Path: "/" + string(b[34:]), Digest: string(b[:32])}
				if !programPlaces.MatchString(norm(f.Path)) {
					return
				}
				if m, ok := moved[norm(f.Path)]; ok && m.by != name {
					f.Path = m.to
				}
				out = append(out, f)
			})
		}
	}
	return out, nil
}

type diversion struct{ to, by string }

// diversions are files another package, or the administrator, moved out of the way so that one of its own takes their place.
func (d *DB) diversions() map[string]diversion {
	out := map[string]diversion{}
	var l []string
	scan(d.abs("/var/lib/dpkg/diversions"), func(b []byte) { l = append(l, string(b)) })
	for i := 0; i+2 < len(l); i += 3 {
		out[norm(l[i])] = diversion{to: l[i+1], by: l[i+2]}
	}
	return out
}

const (
	shippedFormat = `[%{=NAME}\t%{FILENAMES}\t%{FILEDIGESTS}\t%{FILEFLAGS}\t%{FILEVERIFYFLAGS}\n]`
	rpmConfigFlag = 1
	rpmGhostFlag  = 64
	rpmVerifyHash = 1
)

func (d *DB) rpmShipped(ctx context.Context, names []string) ([]ShippedFile, error) {
	text, err := d.rpmAsk(ctx, append([]string{"-q", "--qf", shippedFormat}, names...)...)
	var out []ShippedFile
	for l := range strings.Lines(text) {
		w := strings.Split(strings.TrimRight(l, "\n"), "\t")
		if len(w) != 5 || w[2] == "" || !programPlaces.MatchString(norm(w[1])) {
			continue // also "package x is not installed"
		}
		flags, _ := strconv.Atoi(w[3])
		verify, _ := strconv.ParseInt(w[4], 10, 64)
		if flags&(rpmConfigFlag|rpmGhostFlag) != 0 || verify&rpmVerifyHash == 0 {
			continue
		}
		out = append(out, ShippedFile{Package: w[0], Path: w[1], Digest: w[2]})
	}
	if len(out) == 0 && err != nil {
		return nil, err
	}
	return out, nil // rpm fails when one of the packages is not installed, and lists the others
}

func (d *DB) rpmAsk(ctx context.Context, args ...string) (string, error) {
	if d.Run != nil {
		b, err := d.Run(ctx, args...)
		return string(b), err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/rpm", args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "HOME=/nonexistent"}
	b, err := cmd.Output()
	return string(b), err
}

// Owners returns the package that lists each path; one that is not in the answer belongs to none. They must be paths that everybody may look at, because rpm is asked without
// privileges.
func (d *DB) Owners(ctx context.Context, paths []string) (map[string]string, error) {
	out := map[string]string{}
	if len(paths) == 0 {
		return out, nil
	}
	switch d.Kind() {
	case "dpkg":
		want := map[string]string{}
		for _, p := range paths {
			want[norm(p)] = p
		}
		info := d.abs("/var/lib/dpkg/info")
		entries, err := os.ReadDir(info)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if pkg, ok := strings.CutSuffix(e.Name(), ".list"); ok {
				scan(filepath.Join(info, e.Name()), func(b []byte) {
					if p, ok := want[norm(string(b))]; ok {
						out[p] = pkg
					}
				})
			}
		}
		return out, nil
	case "rpm":
		text, err := d.rpmAsk(ctx, append([]string{"-qf", "--qf", "%{NAME}\n"}, paths...)...)
		lines := strings.Split(strings.TrimSpace(text), "\n")
		if len(lines) != len(paths) { // a file that two packages share has two lines: ask one by one
			if len(paths) == 1 && text != "" {
				out[paths[0]] = lines[0]
				return out, nil
			}
			if len(paths) == 1 {
				return nil, errors.Join(errors.New("rpm gave no answer"), err)
			}
			for _, p := range paths {
				one, err := d.Owners(ctx, []string{p})
				if err != nil {
					return nil, err
				}
				maps.Copy(out, one)
			}
			return out, nil
		}
		for i, l := range lines {
			if l == "" {
				return nil, errors.Join(errors.New("rpm gave no answer"), err)
			}
			if !strings.Contains(l, " ") { // "file x is not owned by any package"
				out[paths[i]] = l
			}
		}
		return out, nil
	}
	return nil, errors.New("no dpkg or rpm on this host")
}
