// Package programs finds the executables that the services of this host run and hashes them (docs/contracts/program-origin.md §3).
//
// It looks at processes and not at unit files: what counts is what runs. The file is read through /proc/<pid>/exe, which is the program that was
// started, also when another one has been put at its path since.
package programs

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	maxSize  = 512 << 20
	maxUnits = 20
	// A child of a service counts when it has run for this long: what a service starts for a moment is not what the service is.
	settled = time.Minute
	chunk   = 128 << 10
	// maxPause is enough to stay below the share of a CPU for a chunk; a slow disk must not make the pauses long.
	maxPause = 250 * time.Millisecond
	// rehash: after this a file is read again although nothing about it has changed.
	rehash = 24 * time.Hour
)

// Collector finds and hashes the programs. It is not safe for concurrent use.
type Collector struct {
	Proc string // "" = /proc
	// Listed says which paths belong to installed packages, and Stamp changes when that may have changed.
	Listed func(ctx context.Context, paths []string) (map[string]bool, error)
	Stamp  func() string
	// Share of one CPU that hashing may use, such as 0.005.
	Share float64
	// Pause sleeps; nil = until the time is over or ctx is done.
	Pause func(ctx context.Context, d time.Duration)

	maxSize int64 // tests

	hashes     map[identity]hashed
	owned      map[string]bool
	ownedStamp string
}

// identity is a file as the kernel knows it. The time its inode changed cannot be set by a program, unlike the one its content did.
type identity struct {
	dev, ino     uint64
	size         int64
	mtime, ctime int64
}

type hashed struct {
	sum  string
	at   time.Time
	seen bool
}

type process struct {
	pid, parent int
	unit        string
	started     uint64 // clock ticks after the boot
}

// found is a program before it is hashed.
type found struct {
	path  string
	id    identity
	file  *os.File
	units []string
}

func (c *Collector) proc(parts ...string) string {
	root := c.Proc
	if root == "" {
		root = "/proc"
	}
	return filepath.Join(append([]string{root}, parts...)...)
}

// Collect returns what runs now. With an error nothing is known.
func (c *Collector) Collect(ctx context.Context) (sensorevent.Programs, error) {
	out := sensorevent.Programs{Programs: []sensorevent.Program{}}
	list, err := c.processes()
	if err != nil {
		return out, err
	}
	programs := map[string]*found{}
	scripts := map[string]*found{}
	defer func() {
		for _, f := range programs {
			f.file.Close()
		}
	}()
	for _, p := range list {
		exe, err := os.Readlink(c.proc(strconv.Itoa(p.pid), "exe"))
		if err != nil {
			continue // it has ended, or is a kernel thread
		}
		exe = strings.TrimSuffix(exe, " (deleted)")
		if !filepath.IsAbs(exe) || len(exe) > sensorevent.MaxPath || strings.HasPrefix(exe, "/memfd:") {
			continue // a program without a file is a finding of its own (openlog.sensor-fileless)
		}
		if t := sensorevent.Tool(exe); t == sensorevent.ToolInterpreter || t == sensorevent.ToolShell {
			if p.parent == 0 { // the service itself, and not something it runs
				add(scripts, exe, &found{path: exe}, p.unit)
			}
			continue
		}
		if distribution(exe) {
			continue
		}
		f, err := os.OpenFile(c.proc(strconv.Itoa(p.pid), "exe"), os.O_RDONLY|syscall.O_CLOEXEC, 0)
		if err != nil {
			continue
		}
		id, ok := identify(f)
		key := fmt.Sprint(exe, "\x00", id.dev, "/", id.ino)
		if !ok || programs[key] != nil || len(programs) >= 4*sensorevent.MaxPrograms {
			if g := programs[key]; ok && g != nil {
				g.add(p.unit)
			}
			f.Close()
			continue
		}
		programs[key] = &found{path: exe, id: id, file: f, units: []string{p.unit}}
	}

	if err := c.dropPackaged(ctx, programs); err != nil {
		return out, fmt.Errorf("package manager: %w", err)
	}
	var all []*found
	for _, f := range programs {
		all = append(all, f)
	}
	for _, f := range scripts {
		all = append(all, f)
	}
	sort.Slice(all, func(i, j int) bool {
		// Programs with a hash first: they are what is checked, when there are too many.
		if (all[i].file == nil) != (all[j].file == nil) {
			return all[j].file == nil
		}
		return all[i].path < all[j].path || all[i].path == all[j].path && all[i].id.ino < all[j].id.ino
	})
	if len(all) > sensorevent.MaxPrograms {
		all, out.Truncated = all[:sensorevent.MaxPrograms], true
	}
	for k, h := range c.hashes {
		h.seen = false
		c.hashes[k] = h
	}
	for _, f := range all {
		sort.Strings(f.units)
		p := sensorevent.Program{Path: f.path, Units: f.units[:min(len(f.units), maxUnits)], Size: f.id.size}
		if f.file == nil {
			p.Skipped, p.Size = sensorevent.SkippedInterpreter, 0
		} else if p.SHA256, err = c.hash(ctx, f); err != nil {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			if p.Skipped = sensorevent.SkippedUnreadable; errors.Is(err, errTooLarge) {
				p.Skipped = sensorevent.SkippedTooLarge
			}
		}
		out.Programs = append(out.Programs, p)
	}
	for k, h := range c.hashes {
		if !h.seen {
			delete(c.hashes, k)
		}
	}
	return out, nil
}

func add(to map[string]*found, key string, f *found, unit string) {
	if to[key] == nil {
		to[key] = f
	}
	to[key].add(unit)
}

func (f *found) add(unit string) {
	if !slices.Contains(f.units, unit) {
		f.units = append(f.units, unit)
	}
}

func identify(f *os.File) (identity, bool) {
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return identity{}, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return identity{}, false
	}
	return identity{dev: uint64(st.Dev), ino: st.Ino, size: fi.Size(), mtime: fi.ModTime().UnixNano(), ctime: changed(st).UnixNano()}, true
}

// distribution reports whether a path is where only the distribution puts programs. Anything in /usr/local, /opt, /srv or a home directory is not.
func distribution(p string) bool {
	for _, d := range []string{"/usr/bin/", "/usr/sbin/", "/usr/lib/", "/usr/lib32/", "/usr/lib64/", "/usr/libexec/", "/bin/", "/sbin/", "/lib/", "/lib64/", "/snap/"} {
		if strings.HasPrefix(p, d) {
			return true
		}
	}
	return false
}

// dropPackaged removes the programs of packages. Going through the package database costs something, so its answer is kept until it changes.
func (c *Collector) dropPackaged(ctx context.Context, programs map[string]*found) error {
	if c.Listed == nil {
		return nil
	}
	stamp := c.Stamp()
	if stamp != c.ownedStamp {
		c.owned = nil
	}
	var ask []string
	for _, f := range programs {
		if _, known := c.owned[f.path]; !known && !slices.Contains(ask, f.path) {
			ask = append(ask, f.path)
		}
	}
	if len(ask) > 0 {
		listed, err := c.Listed(ctx, ask)
		if err != nil {
			return err
		}
		if c.owned == nil || len(c.owned) > 10_000 {
			c.owned = map[string]bool{}
		}
		for _, p := range ask {
			c.owned[p] = listed[p]
		}
		c.ownedStamp = stamp
	}
	for k, f := range programs {
		if c.owned[f.path] {
			f.file.Close()
			delete(programs, k)
		}
	}
	return nil
}

var errTooLarge = errors.New("too large")

// hash reads a program slowly: it waits after every piece, so that reading a large one is not noticed.
func (c *Collector) hash(ctx context.Context, f *found) (string, error) {
	limit := c.maxSize
	if limit == 0 {
		limit = maxSize
	}
	if f.id.size > limit {
		return "", errTooLarge
	}
	if h, ok := c.hashes[f.id]; ok && time.Since(h.at) < rehash {
		h.seen = true
		c.hashes[f.id] = h
		return h.sum, nil
	}
	h, buf := sha256.New(), make([]byte, chunk)
	var total int64
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		start := time.Now()
		n, err := f.file.Read(buf)
		h.Write(buf[:n])
		if total += int64(n); total > limit {
			return "", errTooLarge
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if c.Share > 0 {
			c.pause(ctx, min(time.Duration(float64(time.Since(start))*(1/c.Share-1)), maxPause))
		}
	}
	if now, ok := identify(f.file); !ok || now != f.id {
		return "", errors.New("changed while it was read")
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if c.hashes == nil {
		c.hashes = map[identity]hashed{}
	}
	c.hashes[f.id] = hashed{sum: sum, at: time.Now(), seen: true}
	return sum, nil
}

func (c *Collector) pause(ctx context.Context, d time.Duration) {
	if c.Pause != nil {
		c.Pause(ctx, d)
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// ---- processes ----

// processes returns the processes of services. parent is 0 for the ones a service consists of: their parent is not of the same service.
func (c *Collector) processes() ([]process, error) {
	entries, err := os.ReadDir(c.proc())
	if err != nil {
		return nil, err
	}
	up, err := c.uptime()
	if err != nil {
		return nil, err
	}
	var list []process
	units := map[int]string{}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 1 {
			continue
		}
		cg, err := os.ReadFile(c.proc(e.Name(), "cgroup"))
		if err != nil {
			continue
		}
		unit := serviceOf(cg)
		if unit == "" {
			continue
		}
		p := process{pid: pid, unit: unit}
		stat, err := os.ReadFile(c.proc(e.Name(), "stat"))
		if err != nil || !p.parse(stat) {
			continue
		}
		units[pid] = unit
		list = append(list, p)
	}
	out := list[:0]
	for _, p := range list {
		if units[p.parent] != p.unit {
			p.parent = 0
		} else if up-float64(p.started)/clockTicks < settled.Seconds() {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

// clockTicks per second (USER_HZ) is 100 on every architecture there are sensors for.
const clockTicks = 100

func (c *Collector) uptime() (float64, error) {
	b, err := os.ReadFile(c.proc("uptime"))
	if err != nil {
		return 0, err
	}
	first, _, _ := strings.Cut(string(b), " ")
	return strconv.ParseFloat(first, 64)
}

// parse reads the parent and the start time. The name in parentheses can hold anything, so the fields are counted from the last one.
func (p *process) parse(stat []byte) bool {
	i := bytes.LastIndexByte(stat, ')')
	if i < 0 {
		return false
	}
	f := strings.Fields(string(stat[i+1:])) // from the third field on
	if len(f) < 20 {
		return false
	}
	var err1, err2 error
	p.parent, err1 = strconv.Atoi(f[1])
	p.started, err2 = strconv.ParseUint(f[19], 10, 64)
	return err1 == nil && err2 == nil
}

var containerID = regexp.MustCompile(`[0-9a-f]{64}`)

// serviceOf returns the systemd service of a cgroup file, "" when the process is of a user, of a container or of no service.
func serviceOf(cgroup []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(cgroup))
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), ":", 3)
		if len(parts) != 3 || parts[1] != "" && parts[1] != "name=systemd" {
			continue
		}
		unit := ""
		for s := range strings.SplitSeq(parts[2], "/") {
			switch {
			case s == "user.slice":
				return ""
			case strings.HasSuffix(s, ".service"):
				unit = s
			case unit != "" && containerID.MatchString(s):
				return "" // a container that a service runs; its image is what counts
			}
		}
		if unit != "" {
			return unit[:min(len(unit), 300)]
		}
	}
	return ""
}
