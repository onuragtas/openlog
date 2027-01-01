package posture

import (
	"context"
	"crypto/md5" // what dpkg records
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/onuragtas/openlog/agents/security/internal/pkgdb"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// watchedPackages are the ones whose programs decide who gets in, and those an intruder replaces so as not to be seen. Names of Debian and of Red Hat.
var watchedPackages = []string{
	"openssh-server", "openssh-client", "openssh-clients", "openssh-sftp-server", "openssh", "sudo", "login", "passwd", "util-linux", "util-linux-core", "shadow-utils",
	"libpam-modules", "libpam-modules-bin", "libpam-runtime", "libpam0g", "libpam0t64", "pam", "pam-libs",
	"libc6", "libc-bin", "glibc", "glibc-common", "coreutils", "coreutils-common", "coreutils-single", "gnu-coreutils", "rust-coreutils", "procps", "procps-ng", "libproc2-0", "findutils", "iproute2", "iproute",
	"net-tools", "bash", "dash", "systemd", "systemd-libs", "libsystemd0", "libsystemd-shared", "cron", "cron-daemon-common", "cronie", "grep", "sed", "tar", "kmod", "openssl", "openssl-libs", "libssl3", "libssl3t64",
	"curl", "libcurl", "libcurl4", "lsof", "psmisc", "auditd", "audit", "rsyslog", "ca-certificates"}

var pamPlaces = []string{"/usr/lib/security", "/usr/lib64/security", "/lib/security", "/lib64/security", "/usr/lib/*/security", "/lib/*/security"}

const maxProgram = 256 << 20

// packageFiles reports programs that are not what their package installed, and PAM modules no package installed: either lets somebody in who should not be, or hides them.
// Files that are missing are no finding, because images of containers and small installations leave many out.
func (h *Host) packageFiles(ctx context.Context, r *result) error {
	db := h.pkgs()
	if db.Kind() == "" {
		return fmt.Errorf("there is no dpkg or rpm on this host to compare with")
	}
	if db.Busy() {
		return ErrLater // the database is written after the files
	}
	stamp := db.Stamp()
	shipped, err := db.Shipped(ctx, watchedPackages)
	if err != nil {
		return err
	}
	if len(shipped) == 0 {
		return fmt.Errorf("the package database lists no files")
	}
	seen := map[string]bool{}
	for i := range shipped {
		f := &shipped[i]
		if ctx.Err() != nil {
			return ctx.Err()
		}
		full, err := inRoot(h.Root, f.Path)
		if gone(err) {
			continue
		}
		if err != nil {
			return err
		}
		if rel, err := filepath.Rel(h.Root+"/", full); err == nil {
			f.Path = "/" + rel // one name of a file, whichever the package uses: /bin/ps is /usr/bin/ps
		}
		if seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		sum, err := h.digest(f, full)
		switch {
		case gone(err):
		case err != nil:
			return err
		case sum != f.Digest:
			r.add(sensorevent.StatePackageFile, f.Path, f.Package, "%s is not the file the package %s installed (its checksum is %s, the package's is %s)", f.Path, f.Package, short(sum), short(f.Digest))
		}
	}
	if err := h.pamModules(ctx, db, r); err != nil {
		return err
	}
	if db.Busy() || db.Stamp() != stamp {
		return ErrLater
	}
	return nil
}

func short(s string) string { return s[:min(len(s), 12)] }

func (h *Host) digest(f *pkgdb.ShippedFile, full string) (string, error) {
	in, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", err
	}
	defer in.Close()
	if fi, err := in.Stat(); err != nil || !fi.Mode().IsRegular() {
		return "something that is no file", err
	}
	var sum hash.Hash = md5.New()
	if len(f.Digest) == 64 {
		sum = sha256.New()
	}
	buf, left := make([]byte, 256<<10), maxProgram
	for left > 0 {
		n, err := in.Read(buf)
		sum.Write(buf[:n])
		left -= n
		h.pace()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func (h *Host) pamModules(ctx context.Context, db packages, r *result) error {
	seen := map[string]bool{}
	var paths []string
	for _, place := range pamPlaces {
		found, _ := filepath.Glob(h.abs(path.Join(place, "*.so")))
		for _, full := range found {
			real, err := filepath.EvalSymlinks(full)
			if err != nil || seen[real] {
				continue
			}
			seen[real] = true
			if rel, err := filepath.Rel(h.Root+"/", real); err == nil {
				paths = append(paths, "/"+rel)
			}
		}
	}
	owners, err := db.Owners(ctx, paths)
	if err != nil {
		return err
	}
	h.pace()
	for _, p := range paths {
		if owners[p] == "" {
			r.add(sensorevent.StatePAMUnowned, p, "", "no package installed the sign-in module %s", p)
		}
	}
	return nil
}

// ---- kernel ----

const (
	taintOutOfTree = 1 << 12 // O
	taintUnsigned  = 1 << 13 // E
)

// kernel reports modules that come from outside the kernel and from no package, and the trace such a module left when none is to be seen.
func (h *Host) kernel(ctx context.Context, r *result) error {
	s, err := h.read("/proc/sys/kernel/tainted")
	if err != nil {
		return err
	}
	taint, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return fmt.Errorf("/proc/sys/kernel/tainted: %w", err)
	}
	if taint&(taintOutOfTree|taintUnsigned) == 0 {
		return nil
	}
	boot, _ := h.read("/proc/sys/kernel/random/boot_id")
	boot = strings.TrimSpace(boot)
	entries, err := os.ReadDir(h.abs("/sys/module"))
	if err != nil {
		return err
	}
	release, _ := h.read("/proc/sys/kernel/osrelease")
	files := h.moduleFiles(strings.TrimSpace(release))
	db := h.pkgs()
	visible := false
	for _, e := range entries {
		b, err := readPlain(h.abs(path.Join("/sys/module", e.Name(), "taint")), 100) // one that is built in has none
		if err != nil || !strings.ContainsAny(string(b), "OE") {
			continue
		}
		visible = true
		file := files[strings.ReplaceAll(e.Name(), "-", "_")]
		switch owner, err := h.moduleOwner(ctx, db, e.Name(), file); {
		case err != nil:
			return err
		case owner != "":
			r.note("the kernel module %s is not part of the kernel and comes from the package %s; not reported", e.Name(), owner)
		case file == "":
			r.add(sensorevent.StateKernelModule, e.Name(), "", "the kernel module %s (%s) is not part of the kernel, and there is no file of it in the directory of the running kernel", e.Name(), strings.TrimSpace(string(b)))
		default:
			r.add(sensorevent.StateKernelModule, e.Name(), "", "the kernel module %s (%s) is not part of the kernel, and no package installed %s", e.Name(), strings.TrimSpace(string(b)), file)
		}
	}
	if visible {
		h.Memory.TaintBoot = boot
		return nil
	}
	if boot != "" && h.Memory.TaintBoot == boot {
		r.note("a kernel module that is not part of the kernel was loaded and is not any more; the kernel remembers it until the next boot")
		return nil
	}
	r.add(sensorevent.StateKernelHidden, "kernel", "", "a module that is unsigned or not part of the kernel was loaded since the last boot (taint %d), and no loaded module is one", taint)
	return nil
}

// moduleFiles maps the names of the modules of a kernel to their files.
func (h *Host) moduleFiles(release string) map[string]string {
	out := map[string]string{}
	dir := path.Join("/lib/modules", release)
	b, err := readIn(h.Root, path.Join(dir, "modules.dep"), 32<<20)
	if err != nil {
		return out
	}
	for l := range strings.Lines(string(b)) {
		p, _, ok := strings.Cut(l, ":")
		if name, _, isModule := strings.Cut(path.Base(p), ".ko"); ok && isModule {
			out[strings.ReplaceAll(name, "-", "_")] = path.Join(dir, p)
		}
	}
	return out
}

// moduleOwner names the package a module comes from, also when DKMS built it on this host from the sources of a package.
func (h *Host) moduleOwner(ctx context.Context, db packages, name, file string) (string, error) {
	if file == "" || db.Kind() == "" {
		return "", nil
	}
	owners, err := db.Owners(ctx, []string{file})
	if owners[file] != "" || err != nil {
		return owners[file], err
	}
	built, _ := filepath.Glob(h.abs("/var/lib/dkms/*/*/*/*/module/*.ko*"))
	i := slices.IndexFunc(built, func(p string) bool {
		n, _, _ := strings.Cut(filepath.Base(p), ".ko")
		return strings.ReplaceAll(n, "-", "_") == strings.ReplaceAll(name, "-", "_")
	})
	if i < 0 {
		return "", nil
	}
	rel, err := filepath.Rel(h.abs("/var/lib/dkms"), built[i])
	if err != nil {
		return "", nil
	}
	f := strings.Split(rel, string(filepath.Separator)) // name/version/kernel/architecture/module/file
	source := path.Join("/usr/src", f[0]+"-"+f[1], "dkms.conf")
	owners, err = db.Owners(ctx, []string{source})
	return owners[source], err
}

// ModuleSource finds the file of a module of the running kernel, and the package it comes from.
func (h *Host) ModuleSource(ctx context.Context, name string) (owner, file string, err error) {
	release, err := h.read("/proc/sys/kernel/osrelease")
	if err != nil {
		return "", "", err
	}
	file = h.moduleFiles(strings.TrimSpace(release))[strings.ReplaceAll(name, "-", "_")]
	owner, err = h.moduleOwner(ctx, h.pkgs(), name, file)
	return owner, file, err
}
