// Package pkgdb says whether a file is what the package it belongs to shipped (docs/contracts/security-sensor.md §4).
//
// The answer comes from the package manager's own database on the same disk. Somebody with root can change that too, so "as shipped" means "the
// package manager says so", no more. What it is for is the other direction: an ordinary upgrade must not look like an attack.
package pkgdb

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5" // what dpkg stores; compared with its own record, not trusted for anything else
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// DB reads the database of the host's package manager. It is not safe for concurrent use.
type DB struct {
	Root string
	// Run runs rpm; nil = exec.
	Run func(ctx context.Context, args ...string) ([]byte, error)

	// anyOwner is for tests, which do not run as root.
	anyOwner bool

	rpmKnown map[string][]rpmFile
	rpmStamp string
}

func (d *DB) abs(p string) string { return filepath.Join(d.Root+"/", p) }

func (d *DB) exists(p string) bool {
	_, err := os.Stat(d.abs(p))
	return err == nil
}

// Stamp changes whenever packages were installed, upgraded or removed.
func (d *DB) Stamp() string {
	var b strings.Builder
	for _, p := range []string{"/var/lib/dpkg/status", "/var/lib/dpkg/info", "/var/lib/rpm/rpmdb.sqlite", "/var/lib/rpm/rpmdb.sqlite-wal", "/var/lib/rpm/Packages",
		"/var/lib/rpm/Packages.db", "/usr/lib/sysimage/rpm/rpmdb.sqlite", "/usr/lib/sysimage/rpm/rpmdb.sqlite-wal", "/usr/lib/sysimage/rpm/Packages.db"} {
		if fi, err := os.Stat(d.abs(p)); err == nil {
			b.WriteString(strconv.FormatInt(fi.ModTime().UnixNano(), 36) + "/" + strconv.FormatInt(fi.Size(), 36) + " ")
		}
	}
	return b.String()
}

// shells and tools no distribution ships with the setuid bit. dpkg does not record modes, so for these the content proves nothing.
var neverSetuid = regexp.MustCompile(`^(ba|da|z|k|mk|a|c|tc|fi|r?ba)?sh$|^(busybox|env|find|cp|mv|dd|tee|cat|less|more|vi|vim.*|nano|ed|sed|awk|gawk|mawk|perl.*|python.*|ruby.*|php.*|lua.*|node|nmap|tar|zip|rsync|curl|wget|nc.*|socat|make|gcc.*|gdb|strace|docker|systemctl|taskset|nice|timeout|xargs|install|chmod|chown|openssl)$`)

// setuidWindow: a setuid bit that a package's installation script sets is set within this of the installation.
const setuidWindow = 2 * time.Minute

// Annotate sets Package and Pristine of the files.
func (d *DB) Annotate(ctx context.Context, category string, files []sensorevent.File) {
	if len(files) == 0 {
		return
	}
	for i := range files {
		files[i].Package, files[i].Pristine = "", false
	}
	switch {
	case d.exists("/var/lib/dpkg/status"):
		d.dpkg(files)
	case d.exists("/var/lib/rpm") || d.exists("/usr/lib/sysimage/rpm"):
		d.rpm(ctx, files)
	}
	if category == sensorevent.CategorySystemd {
		d.openlogUnits(files)
		d.unitLinks(ctx, files)
	}
}

// Owns returns which of the paths the package manager lists.
func (d *DB) Owns(ctx context.Context, paths []string) map[string]bool {
	files := make([]sensorevent.File, len(paths))
	for i, p := range paths {
		files[i].Path = p
	}
	d.Annotate(ctx, "", files)
	out := map[string]bool{}
	for _, f := range files {
		out[f.Path] = f.Package != ""
	}
	return out
}

// openlogUnits recognizes the units that openlog's own updates write: the infra agent verifies a signed release, puts it below /opt/openlog and installs
// the unit that came with it. Equal to that copy, which only root can write, means no more than "as shipped" does for a package, and no less.
func (d *DB) openlogUnits(files []sensorevent.File) {
	for i := range files {
		f := &files[i]
		dir, ok := map[string]string{"openlog-infra-agent.service": "infra-agent", "openlog-security-agent.service": "security-agent",
			"openlog-ebpf-profiler.service": "ebpf-profiler"}[path.Base(f.Path)]
		if !ok || f.Pristine || f.Type != "file" || f.SHA256 == "" || f.UID != 0 {
			continue
		}
		if mode, err := strconv.ParseUint(f.Mode, 8, 32); err != nil || mode&0o022 != 0 {
			continue
		}
		copies, _ := filepath.Glob(d.abs("/opt/openlog/" + dir + "/versions/*/packaging/systemd/" + path.Base(f.Path)))
		for _, c := range copies {
			rel := strings.TrimPrefix(c, strings.TrimSuffix(d.abs("/"), "/"))
			if g, ok := d.stat(rel); ok && g.SHA256 == f.SHA256 && d.rootOnly(rel) {
				f.Package, f.Pristine = "openlog", true
				break
			}
		}
	}
}

// rootOnly reports whether nobody but root can change the file or put another in its place.
func (d *DB) rootOnly(p string) bool {
	for ; p != "/" && p != "."; p = path.Dir(p) {
		fi, err := os.Lstat(d.abs(p))
		if err != nil || fi.Mode()&os.ModeSymlink != 0 || fi.Mode().Perm()&0o022 != 0 {
			return false
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); !ok || (st.Uid != 0 && !d.anyOwner) {
			return false
		}
	}
	return true
}

// unitLinks looks behind the links in /etc/systemd/system: a service that is switched on is a link to its unit, and is as good as that unit.
func (d *DB) unitLinks(ctx context.Context, files []sensorevent.File) {
	known := map[string]*sensorevent.File{}
	for i := range files {
		known[norm(files[i].Path)] = &files[i]
	}
	var ask []sensorevent.File
	var idx []int
	for i := range files {
		f := &files[i]
		if f.Type != "symlink" || f.Pristine {
			continue
		}
		target := f.Target
		if !path.IsAbs(target) {
			target = path.Join(path.Dir(f.Path), target)
		}
		switch base := path.Base(target); {
		case target == "/dev/null":
			// Masked. Debian does that itself for a service whose package was removed.
			f.Pristine = d.exists("/var/lib/systemd/deb-systemd-helper-masked/" + path.Base(f.Path))
			continue
		case base == "debug-shell.service" || strings.HasPrefix(base, "emergency.") || strings.HasPrefix(base, "rescue."):
			continue // a root shell without a password is never right to switch on, whoever shipped it
		}
		if u := known[norm(target)]; u != nil && u.Type == "file" {
			f.Package, f.Pristine = u.Package, u.Pristine
			continue
		}
		// foo@bar.service is an instance of foo@.service, and a link may lead to a unit outside this report.
		if name, _, ok := strings.Cut(path.Base(target), "@"); ok {
			if u := known[norm(path.Join(path.Dir(target), name+"@"+path.Ext(target)))]; u != nil {
				f.Package, f.Pristine = u.Package, u.Pristine
				continue
			}
		}
		if t, ok := d.stat(target); ok && !strings.HasPrefix(target, "/etc/") {
			ask, idx = append(ask, t), append(idx, i)
		}
	}
	if len(ask) > 0 {
		d.Annotate(ctx, "", ask)
		for j, i := range idx {
			files[i].Package, files[i].Pristine = ask[j].Package, ask[j].Pristine
		}
	}
}

// stat describes a file well enough to compare it.
func (d *DB) stat(p string) (sensorevent.File, bool) {
	f := sensorevent.File{Path: p, Type: "file"}
	fi, err := os.Lstat(d.abs(p))
	if err != nil || !fi.Mode().IsRegular() {
		return f, false
	}
	f.Mode, f.Owner, f.Group = strconv.FormatUint(uint64(fi.Mode().Perm()), 8), "root", "root"
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		f.UID = st.Uid
		if st.Uid != 0 {
			f.Owner = ""
		}
	}
	if b, err := os.ReadFile(d.abs(p)); err == nil {
		sum := sha256.Sum256(b)
		f.SHA256 = hex.EncodeToString(sum[:])
	}
	return f, true
}

// norm makes one name of /lib/x and /usr/lib/x: packages use either for the same file.
func norm(p string) string {
	for _, d := range []string{"/lib", "/bin", "/sbin"} {
		if strings.HasPrefix(p, "/usr"+d) {
			return p[len("/usr"):]
		}
	}
	return p
}

// ---- dpkg ----

type shipped struct{ pkg, md5 string }

func (d *DB) dpkg(files []sensorevent.File) {
	want := map[string][]int{}
	for i := range files {
		want[norm(files[i].Path)] = append(want[norm(files[i].Path)], i)
	}
	found := map[string][]shipped{}
	add := func(p, pkg, sum string) {
		if p = norm(p); want[p] != nil {
			found[p] = append(found[p], shipped{pkg, sum})
		}
	}
	info := d.abs("/var/lib/dpkg/info")
	entries, _ := os.ReadDir(info)
	for _, e := range entries {
		pkg, ok := strings.CutSuffix(e.Name(), ".md5sums")
		if !ok {
			continue
		}
		scan(filepath.Join(info, e.Name()), func(l []byte) {
			if len(l) > 34 && l[32] == ' ' {
				add("/"+string(l[34:]), pkg, string(l[:32]))
			}
		})
	}
	// Configuration files are not in the lists above but in the status file, below the package they belong to.
	pkg, conf := "", false
	scan(d.abs("/var/lib/dpkg/status"), func(l []byte) {
		switch {
		case bytes.HasPrefix(l, []byte("Package: ")):
			pkg, conf = string(l[9:]), false
		case bytes.HasPrefix(l, []byte("Conffiles:")):
			conf = true
		case conf && len(l) > 0 && l[0] == ' ':
			if w := strings.Fields(string(l)); len(w) >= 2 {
				add(w[0], pkg, w[1])
			}
		default:
			conf = false
		}
	})
	// Files that ucf installs, /etc/ssh/sshd_config among them: what the package would have put there.
	scan(d.abs("/var/lib/ucf/hashfile"), func(l []byte) {
		if w := strings.Fields(string(l)); len(w) == 2 {
			add(w[1], "ucf", w[0])
		}
	})
	override := map[string]bool{}
	scan(d.abs("/var/lib/dpkg/statoverride"), func(l []byte) {
		if w := strings.Fields(string(l)); len(w) == 4 {
			override[norm(w[3])+" "+strings.TrimLeft(w[2], "0")] = true
		}
	})
	for p, list := range found {
		for _, i := range want[p] {
			f := &files[i]
			f.Package = list[0].pkg
			if f.Type != "file" || f.Mode == "" {
				continue
			}
			sum := md5File(d.abs(f.Path))
			j := slices.IndexFunc(list, func(s shipped) bool { return s.md5 == sum })
			if sum == "" || j < 0 {
				continue
			}
			f.Package = list[j].pkg
			mode, _ := strconv.ParseUint(f.Mode, 8, 32)
			switch {
			case mode&0o022 != 0: // others can write to it: nobody ships that
			case mode&0o6000 == 0:
				f.Pristine = f.UID == 0
			case f.UID >= 1000: // the account of a person; packages use the system's (at belongs to daemon)
			default:
				f.Pristine = !neverSetuid.MatchString(path.Base(f.Path)) && (override[p+" "+f.Mode] || d.setByInstallation(f))
			}
		}
	}
}

// setByInstallation reports whether the mode of the file was last changed while its package was being installed. dpkg keeps no modes; the time the
// inode changed is the best there is, and only root can have set it wrongly.
func (d *DB) setByInstallation(f *sensorevent.File) bool {
	at, ok := ctime(d.abs(f.Path))
	if !ok {
		return false
	}
	for _, name := range []string{f.Package + ".list", f.Package + ".md5sums"} {
		if installed, ok := ctime(d.abs("/var/lib/dpkg/info/" + name)); ok {
			if diff := at.Sub(installed); diff < setuidWindow && diff > -setuidWindow {
				return true
			}
		}
	}
	return false
}

func ctime(full string) (time.Time, bool) {
	fi, err := os.Lstat(full)
	if err != nil {
		return time.Time{}, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}, false
	}
	return changeTime(st), true
}

func scan(file string, fn func(line []byte)) {
	f, err := os.Open(file)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 16<<10), 1<<20)
	for sc.Scan() {
		fn(sc.Bytes())
	}
}

func md5File(full string) string {
	f, err := os.OpenFile(full, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, io.LimitReader(f, 256<<20)); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ---- rpm ----

// rpm is asked and not read from its files: there are three formats of them. It is asked once for everything after the database has changed, and only what can matter
// here is kept. Asking for single files (rpm -qf) does not work: rpm wants to look at the file, runs without the sensor's capabilities, and /etc/sudoers.d is closed to it.
func (d *DB) rpmLines(ctx context.Context, fn func(line string)) error {
	if d.Run != nil {
		b, err := d.Run(ctx, "-qa", "--qf", rpmFormat)
		for l := range strings.Lines(string(b)) {
			fn(l)
		}
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/rpm", "-qa", "--qf", rpmFormat)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "HOME=/nonexistent"}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 0, 16<<10), 1<<20)
	for sc.Scan() {
		fn(sc.Text())
	}
	return cmd.Wait()
}

const rpmFormat = `[%{=NAME}\t%{FILENAMES}\t%{FILEDIGESTS}\t%{FILEMODES:octal}\t%{FILEUSERNAME}\t%{FILEGROUPNAME}\t%{FILELINKTOS}\n]`

// rpmPlaces are where watched files are, as norm writes them; setuid programs are kept wherever they are.
var rpmPlaces = []string{"/etc/", "/lib/systemd/", "/lib/security/", "/lib64/security/", "/var/spool/cron/"}

// rpmFile is one line of rpmFormat: package, path, digest, mode, owner, group, target.
type rpmFile []string

func (d *DB) rpmLoad(ctx context.Context) {
	stamp := d.Stamp()
	if d.rpmKnown != nil && d.rpmStamp == stamp {
		return
	}
	known := map[string][]rpmFile{}
	err := d.rpmLines(ctx, func(l string) {
		w := strings.Split(strings.TrimRight(l, "\n"), "\t")
		if len(w) != 7 {
			return
		}
		p := norm(w[1])
		mode, _ := strconv.ParseUint(w[3], 8, 32)
		if mode&0o170000 == 0o040000 { // a directory
			return
		}
		if mode&0o6000 != 0 || slices.ContainsFunc(rpmPlaces, func(place string) bool { return strings.HasPrefix(p, place) }) {
			for i := range w {
				w[i] = strings.Clone(w[i])
			}
			known[p] = append(known[p], w)
		}
	})
	if err != nil {
		return // what was known stays; the next question asks again
	}
	d.rpmKnown, d.rpmStamp = known, stamp
}

func (d *DB) rpm(ctx context.Context, files []sensorevent.File) {
	d.rpmLoad(ctx)
	for i := range files {
		f := &files[i]
		for _, w := range d.rpmKnown[norm(f.Path)] {
			if f.Package == "" || !f.Pristine {
				f.Package = w[0]
			}
			f.Pristine = f.Pristine || rpmSame(f, w)
		}
	}
}

func rpmSame(f *sensorevent.File, w rpmFile) bool {
	full, err := strconv.ParseUint(w[3], 8, 32)
	if err != nil {
		return false
	}
	if f.Type == "symlink" {
		return f.Target != "" && f.Target == w[6]
	}
	mode := strconv.FormatUint(full&0o7777, 8)
	return f.SHA256 != "" && f.SHA256 == w[2] && f.Mode == mode && f.Owner == w[4] && f.Group == w[5]
}

// ---- running package managers ----

var managers = []string{"dpkg", "rpm", "dnf", "dnf5", "yum", "microdnf", "zypper", "tdnf"}

// Busy reports whether a package manager is changing files right now. Between unpacking a file and writing down that it did, its own database disagrees with the
// disk. Only a process of root counts: everybody can give a process that name.
func (d *DB) Busy() bool {
	entries, err := os.ReadDir(d.abs("/proc"))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name()[0] < '0' || e.Name()[0] > '9' {
			continue
		}
		dir := d.abs(path.Join("/proc", e.Name()))
		b, err := os.ReadFile(filepath.Join(dir, "comm"))
		if err != nil || !slices.Contains(managers, strings.TrimSpace(string(b))) {
			continue
		}
		if cmd, err := os.ReadFile(filepath.Join(dir, "cmdline")); err != nil || len(cmd) == 0 {
			continue // it has ended, and nobody has collected it
		}
		if fi, err := os.Stat(dir); err == nil {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Uid == 0 {
				return true
			}
		}
	}
	return false
}
