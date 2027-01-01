// Package evidence writes down what a host looks like at the moment the sensor sees something critical, before whoever it is can tidy up
// (docs/contracts/security-sensor.md §11).
//
// It reads /proc and a few directories and files, and starts nothing. Names of files and of environment variables are kept, and the values of a few variables that hold no
// secret; command lines are masked like all others.
package evidence

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Limits of one package.
const (
	maxProcesses   = 1500
	maxConnections = 400
	maxFDs         = 60
	maxEnv         = 100
	maxLogins      = 30
	maxFiles       = 200
	maxWalked      = 20_000
	recentFiles    = time.Hour
)

// fileDirs are where somebody who broke in leaves things first.
var fileDirs = []string{"/tmp", "/var/tmp", "/dev/shm", "/var/www", "/srv/www", "/usr/share/nginx/html"}

// Host is what is looked at.
type Host struct {
	Root string // "" on a host; tests use a directory
	// User names a user id.
	User func(uid uint32) string
	// Containers describes the containers that run, one line each; nil = not known.
	Containers func() []string
	Now        func() time.Time

	booted time.Time
}

func (h *Host) abs(p string) string { return filepath.Join(h.Root+"/", p) }

func (h *Host) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *Host) user(uid uint32) string {
	if h.User != nil {
		return h.User(uid)
	}
	return strconv.FormatUint(uint64(uid), 10)
}

// Process describes one process and the ones that started it. It is asked first, because the process may end any moment; pid 0 = there is none.
func (h *Host) Process(pid uint32) sensorevent.EvidenceSection {
	s := sensorevent.EvidenceSection{Name: sensorevent.EvidenceProcess}
	if pid == 0 {
		return s
	}
	id := strconv.FormatUint(uint64(pid), 10)
	dir := h.abs("/proc/" + id)
	p, ok := h.read(int(pid))
	if !ok {
		s.Lines = []string{"process " + id + " had already ended"}
		return s
	}
	add := func(format string, args ...any) { s.Lines = append(s.Lines, fmt.Sprintf(format, args...)) }
	add("process %d, %s", pid, p.describe(h))
	link := func(name string) string {
		l, _ := os.Readlink(filepath.Join(dir, name))
		return l
	}
	add("program: %s", link("exe"))
	add("directory: %s", link("cwd"))
	if r := link("root"); r != "/" && r != "" {
		add("root directory: %s", r)
	}
	status, _ := os.ReadFile(filepath.Join(dir, "status"))
	for l := range strings.Lines(string(status)) {
		switch k, v, _ := strings.Cut(strings.TrimSpace(l), ":"); k {
		case "Uid", "Gid", "Groups", "NSpid", "TracerPid", "CapEff", "NoNewPrivs", "Seccomp", "VmRSS", "Threads":
			add("%s: %s", k, strings.Join(strings.Fields(v), " "))
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "cgroup")); err == nil {
		for l := range strings.Lines(string(b)) {
			if strings.HasPrefix(l, "0::") || strings.Contains(l, "name=systemd") {
				add("cgroup: %s", strings.TrimSpace(l))
			}
		}
	}
	for parent, n := p.ppid, 0; parent > 0 && n < 20; n++ {
		q, ok := h.read(parent)
		if !ok {
			break
		}
		add("started by %d, %s", parent, q.describe(h))
		parent = q.ppid
	}
	fds, _ := os.ReadDir(filepath.Join(dir, "fd"))
	for i, fd := range fds {
		if i == maxFDs {
			add("and %d more open files", len(fds)-i)
			break
		}
		add("open %s: %s", fd.Name(), link("fd/"+fd.Name()))
	}
	s.Lines = append(s.Lines, environment(filepath.Join(dir, "environ"))...)
	return s
}

// plainEnv are the variables whose value tells something and holds no secret.
var plainEnv = regexp.MustCompile(`^(?:PATH|PWD|OLDPWD|HOME|USER|LOGNAME|SHELL|LANG|TERM|SHLVL|SSH_CONNECTION|SSH_CLIENT|SSH_TTY|LD_PRELOAD|LD_LIBRARY_PATH|HISTFILE|HISTSIZE|HISTCONTROL|container|HOSTNAME|INVOCATION_ID)$`)

func environment(file string) []string {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var out []string
	for kv := range strings.SplitSeq(string(b), "\x00") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" || len(out) == maxEnv {
			continue
		}
		if plainEnv.MatchString(k) {
			k += "=" + v
		}
		out = append(out, "environment "+k)
	}
	slices.Sort(out)
	return out
}

// Rest is everything but the process.
func (h *Host) Rest(ctx context.Context) []sensorevent.EvidenceSection {
	procs := h.processes(ctx)
	out := []sensorevent.EvidenceSection{{Name: sensorevent.EvidenceTree, Lines: h.tree(procs)}, {Name: sensorevent.EvidenceConnections, Lines: h.connections(ctx, procs)},
		{Name: sensorevent.EvidenceLogins, Lines: h.logins()}, {Name: sensorevent.EvidenceFiles, Lines: h.files(ctx)}}
	if h.Containers != nil {
		out = append(out, sensorevent.EvidenceSection{Name: sensorevent.EvidenceContainers, Lines: h.Containers()})
	}
	return out
}

// Pack masks the sections and keeps them within the limit. Every section keeps its beginning.
func Pack(trigger, program string, pid uint32, sections []sensorevent.EvidenceSection) sensorevent.Evidence {
	e := sensorevent.Evidence{Trigger: trigger, Program: program, PID: pid, Sections: []sensorevent.EvidenceSection{}}
	left := sensorevent.MaxEvidenceBytes
	for i, s := range sections {
		room := left / (len(sections) - i) // what a short section leaves is for the ones after it
		lines := []string{}
		for _, l := range s.Lines {
			l = clean(l)
			if room -= len(l) + 4; room < 0 {
				e.Truncated = true
				break
			}
			left -= len(l) + 4
			lines = append(lines, l)
		}
		if len(lines) > 0 {
			e.Sections = append(e.Sections, sensorevent.EvidenceSection{Name: s.Name, Lines: lines})
		}
	}
	return e
}

func clean(s string) string {
	s = strings.Map(func(c rune) rune {
		if c < 0x20 || c == 0x7f {
			return ' '
		}
		return c
	}, strings.ToValidUTF8(s, "?"))
	return mask.Truncate(mask.Text(s), sensorevent.MaxEvidenceLine)
}

// ---- processes ----

type proc struct {
	pid, ppid int
	comm, cmd string
	uid       uint32
	started   time.Time
}

func (p *proc) describe(h *Host) string {
	cmd := p.cmd
	if cmd == "" {
		cmd = "[" + p.comm + "]"
	}
	return fmt.Sprintf("user %s, since %s: %s", h.user(p.uid), p.started.UTC().Format(time.DateTime), cmd)
}

func (h *Host) read(pid int) (proc, bool) {
	p := proc{pid: pid}
	dir := h.abs("/proc/" + strconv.Itoa(pid))
	b, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return p, false
	}
	s := string(b)
	i, j := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if i < 0 || j < i {
		return p, false
	}
	p.comm = s[i+1 : j]
	if f := strings.Fields(s[j+1:]); len(f) > 19 {
		p.ppid, _ = strconv.Atoi(f[1])
		ticks, _ := strconv.ParseInt(f[19], 10, 64)
		p.started = h.boot().Add(time.Duration(ticks) * time.Second / 100)
	}
	if fi, err := os.Stat(dir); err == nil {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			p.uid = st.Uid
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "cmdline")); err == nil {
		if len(b) > 4096 {
			b = b[:4096]
		}
		p.cmd = mask.Cmdline("", strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " ")))
	}
	return p, true
}

var bootLine = regexp.MustCompile(`(?m)^btime (\d+)$`)

func (h *Host) boot() time.Time {
	if h.booted.IsZero() {
		h.booted = h.bootTime()
	}
	return h.booted
}

func (h *Host) bootTime() time.Time {
	b, _ := os.ReadFile(h.abs("/proc/stat"))
	if m := bootLine.FindSubmatch(b); m != nil {
		n, _ := strconv.ParseInt(string(m[1]), 10, 64)
		return time.Unix(n, 0)
	}
	return time.Time{}
}

func (h *Host) processes(ctx context.Context) []proc {
	entries, _ := os.ReadDir(h.abs("/proc"))
	var out []proc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || ctx.Err() != nil {
			continue
		}
		if p, ok := h.read(pid); ok {
			out = append(out, p)
		}
	}
	return out
}

// tree lists the processes below the ones that started them. Threads of the kernel are left out.
func (h *Host) tree(procs []proc) []string {
	children := map[int][]int{}
	there := map[int]bool{}
	for _, p := range procs {
		there[p.pid] = true
	}
	for i, p := range procs {
		parent := p.ppid
		if !there[parent] {
			parent = 0
		}
		children[parent] = append(children[parent], i)
	}
	var out []string
	var walk func(parent, depth int)
	walk = func(parent, depth int) {
		for _, i := range children[parent] {
			p := &procs[i]
			if p.pid == 2 && p.comm == "kthreadd" || p.pid == parent {
				continue
			}
			if len(out) >= maxProcesses {
				return
			}
			out = append(out, strings.Repeat("· ", min(depth, 20))+strconv.Itoa(p.pid)+" "+p.describe(h))
			walk(p.pid, depth+1)
		}
	}
	walk(0, 0)
	return out
}

// ---- connections ----

var states = map[string]string{"01": "connected", "02": "connecting", "03": "being accepted", "0A": "listening"}

func (h *Host) connections(ctx context.Context, procs []proc) []string {
	type socket struct{ text, inode string }
	var list []socket
	want := map[string]string{}
	for _, t := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := os.Open(h.abs("/proc/1/net/" + t))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			w := strings.Fields(sc.Text())
			if len(w) < 10 {
				continue
			}
			state := states[w[3]]
			if strings.HasPrefix(t, "udp") {
				if state = "listening"; w[3] == "01" {
					state = "connected"
				}
			}
			local, ok1 := address(w[1])
			remote, ok2 := address(w[2])
			if state == "" || !ok1 || !ok2 {
				continue
			}
			s := socket{text: strings.TrimSuffix(t, "6") + " " + state + " " + local.String(), inode: w[9]}
			if state != "listening" {
				s.text += " with " + remote.String()
			}
			list = append(list, s)
			want[w[9]] = ""
		}
		f.Close()
	}
	// Who is at the other end matters more than who waits.
	slices.SortStableFunc(list, func(a, b socket) int {
		x, y := strings.Contains(a.text, " listening "), strings.Contains(b.text, " listening ")
		switch {
		case x == y:
			return 0
		case y:
			return -1
		}
		return 1
	})
	for i := range procs {
		if ctx.Err() != nil {
			break
		}
		dir := h.abs("/proc/" + strconv.Itoa(procs[i].pid) + "/fd")
		fds, _ := os.ReadDir(dir)
		for _, fd := range fds {
			l, err := os.Readlink(filepath.Join(dir, fd.Name()))
			if err != nil {
				continue
			}
			if inode, ok := strings.CutPrefix(l, "socket:["); ok {
				inode = strings.TrimSuffix(inode, "]")
				if who, ok := want[inode]; ok && who == "" {
					want[inode] = fmt.Sprintf("%s (process %d)", procs[i].comm, procs[i].pid)
				}
			}
		}
	}
	var out []string
	for i, s := range list {
		if i == maxConnections {
			out = append(out, fmt.Sprintf("and %d more", len(list)-i))
			break
		}
		if who := want[s.inode]; who != "" {
			s.text += " " + who
		}
		out = append(out, s.text)
	}
	return out
}

func address(s string) (netip.AddrPort, bool) {
	a, p, ok := strings.Cut(s, ":")
	port, err := strconv.ParseUint(p, 16, 16)
	if !ok || err != nil || len(a) != 8 && len(a) != 32 {
		return netip.AddrPort{}, false
	}
	b := make([]byte, 0, 16)
	for i := 0; i < len(a); i += 8 {
		v, err := strconv.ParseUint(a[i:i+8], 16, 32)
		if err != nil {
			return netip.AddrPort{}, false
		}
		b = binary.LittleEndian.AppendUint32(b, uint32(v))
	}
	ip, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(ip.Unmap(), uint16(port)), true
}

// ---- logins ----

// layout is where a record of /var/log/wtmp has its parts. Machines that once ran 32-bit programs keep their shorter times.
type layout struct{ size, seconds int }

func wtmpLayout(arch string) layout {
	if arch == "arm64" || arch == "riscv64" || arch == "loong64" {
		return layout{400, 344}
	}
	return layout{384, 340}
}

func (h *Host) logins() []string {
	l := wtmpLayout(runtime.GOARCH)
	return append(h.wtmp("/run/utmp", "signed in now", l), h.wtmp("/var/log/wtmp", "signed in", l)...)
}

func (h *Host) wtmp(file, what string, l layout) []string {
	f, err := os.Open(h.abs(file))
	if err != nil {
		return nil
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.Size()%int64(l.size) != 0 {
		return nil
	}
	var out []string
	rec := make([]byte, l.size)
	for off, n := fi.Size()-int64(l.size), 0; off >= 0 && n < 2000 && len(out) < maxLogins; off, n = off-int64(l.size), n+1 {
		if _, err := f.ReadAt(rec, off); err != nil {
			break
		}
		kind := binary.LittleEndian.Uint16(rec)
		text := func(from, size int) string {
			b := rec[from : from+size]
			if i := slices.Index(b, 0); i >= 0 {
				b = b[:i]
			}
			return string(b)
		}
		at := time.Unix(int64(binary.LittleEndian.Uint32(rec[l.seconds:])), 0).UTC().Format(time.DateTime)
		switch kind {
		case 7: // USER_PROCESS
			s := what + ": " + text(44, 32) + " at " + at + " on " + text(8, 32)
			if from := text(76, 256); from != "" {
				s += " from " + from
			}
			out = append(out, s)
		case 2: // BOOT_TIME
			if what == "signed in" {
				out = append(out, "the host was started at "+at)
			}
		}
	}
	return out
}

// ---- files ----

func (h *Host) files(ctx context.Context) []string {
	type file struct {
		path string
		fi   fs.FileInfo
		at   time.Time
	}
	var all []file
	left := maxWalked
	since := h.now().Add(-recentFiles)
	for _, d := range fileDirs {
		top := h.abs(d)
		_ = filepath.WalkDir(top, func(p string, e fs.DirEntry, err error) error {
			if left--; left < 0 || ctx.Err() != nil {
				return fs.SkipAll
			}
			if err != nil {
				return nil //nolint:nilerr // gone, or nobody's business
			}
			fi, err := e.Info()
			if err != nil || e.IsDir() {
				return nil
			}
			// The time of the inode: that of the content can be set to anything.
			at := fi.ModTime()
			if t, ok := changed(fi); ok && t.After(at) {
				at = t
			}
			if at.After(since) {
				rel, _ := filepath.Rel(top, p)
				all = append(all, file{path.Join(d, rel), fi, at})
			}
			return nil
		})
	}
	slices.SortFunc(all, func(a, b file) int { return b.at.Compare(a.at) })
	var out []string
	for i, f := range all {
		if i == maxFiles {
			out = append(out, fmt.Sprintf("and %d more", len(all)-i))
			break
		}
		owner := ""
		if st, ok := f.fi.Sys().(*syscall.Stat_t); ok {
			owner = h.user(st.Uid)
		}
		out = append(out, fmt.Sprintf("%s %s %s %d bytes, %s", f.at.UTC().Format(time.DateTime), f.fi.Mode(), owner, f.fi.Size(), f.path))
	}
	return out
}
