package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Programs with the setuid or setgid bit can be anywhere. Two walks look for them: a short one over the directories programs are in and
// over those anybody can write to, with every pass, and a slow one over every local file system, which starts once an hour. A program that is
// created somewhere else in between is still seen the moment it is started, by its bit (docs/contracts/security-sensor.md §4).
//
// The slow walk is paid for in CPU time and not in entries: a server with millions of files costs as much per minute as a small one and
// takes longer. Only the first one runs in one go, because the baseline needs all of it.

const (
	deepEvery = time.Hour
	// quickEntries bounds the short walk, so that somebody's source tree in /home does not make it a long one.
	quickEntries = 30_000
	// The CPU time the slow walk may use in one pass of 30 s: between 0.07% and 0.7% of a CPU, as much as the rest of the sensor leaves
	// (AdaptDeepShare).
	minDeepShare = 20 * time.Millisecond
	maxDeepShare = 200 * time.Millisecond
	// The first walk takes turns of firstShare and rests firstRest times as long: about 8% of a CPU until it is done.
	firstShare = 20 * time.Millisecond
	firstRest  = 11
)

// quickDirs are walked in this order until quickEntries is reached.
var quickDirs = []string{"/tmp", "/var/tmp", "/dev/shm", "/usr/bin", "/usr/sbin", "/bin", "/sbin", "/usr/local", "/root", "/opt", "/var/www", "/srv", "/home"}

// skipDirs hold the file systems of containers, which are not the host's, and what the kernel invents.
var skipDirs = []string{"/proc", "/sys", "/var/lib/docker", "/var/lib/containerd", "/var/lib/containers", "/var/lib/kubelet", "/var/lib/lxc", "/snap", "/var/lib/snapd"}

// localFS are the file systems that can hold setuid programs of this host.
var localFS = []string{"ext2", "ext3", "ext4", "xfs", "btrfs", "zfs", "f2fs", "jfs", "reiserfs", "bcachefs", "tmpfs", "overlay"}

type suidState struct {
	found  map[string]bool // everything ever seen with the bit, checked again in every pass
	deepAt time.Time       // start of the last walk over everything
	// deep are the directories this walk has not read yet; deepDone: one walk has been finished.
	deep     []deepDir
	deepDone bool
	share    time.Duration // 0 = minDeepShare
	mounts   []mount
	devs     map[uint64]bool // file systems where the bit has no effect
}

// deepDir is a directory and the file system its walk stays on.
type deepDir struct {
	dir  string
	base uint64
}

type mount struct {
	point, fstype string
	nosuid        bool
}

func (c *Collector) collectSUID(ctx context.Context, n *names) Result {
	s := &c.suid
	if s.found == nil {
		s.found = map[string]bool{}
	}
	s.mounts = c.readMounts()
	s.devs = map[uint64]bool{}
	for _, m := range s.mounts {
		if m.nosuid || !slices.Contains(localFS, m.fstype) {
			if dev, ok := device(c.abs(m.point)); ok {
				s.devs[dev] = true
			}
		}
	}
	// The same file system can be mounted again without the option.
	for _, m := range s.mounts {
		if !m.nosuid && slices.Contains(localFS, m.fstype) {
			if dev, ok := device(c.abs(m.point)); ok {
				delete(s.devs, dev)
			}
		}
	}
	var errs []error
	left := quickEntries
	for _, d := range quickDirs {
		c.walkSUID(ctx, d, &left)
	}
	if len(s.deep) == 0 && time.Since(s.deepAt) >= deepEvery {
		s.deepAt = time.Now()
		for _, root := range c.deepRoots() {
			if dev, ok := device(c.abs(root)); ok && !s.devs[dev] {
				s.deep = append(s.deep, deepDir{root, dev})
			}
		}
	}
	if s.deepDone {
		c.deepWalk(ctx, max(c.suid.share, minDeepShare))
	} else {
		for len(s.deep) > 0 && ctx.Err() == nil {
			rest := time.NewTimer(firstRest * c.deepWalk(ctx, firstShare))
			select {
			case <-ctx.Done():
				rest.Stop()
			case <-rest.C:
			}
		}
		s.deepDone = ctx.Err() == nil
	}
	if err := ctx.Err(); err != nil {
		errs = append(errs, err)
	}
	var out []sensorevent.File
	for p := range s.found {
		fi, err := os.Lstat(c.abs(p))
		if err != nil || !hasBit(fi) {
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
				continue
			}
			delete(s.found, p)
			continue
		}
		f, _ := describe(p, fi, n)
		if f.SHA256, err = hashFile(c.abs(p)); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			errs = append(errs, err)
		}
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b sensorevent.File) int { return strings.Compare(a.Path, b.Path) })
	if len(out) > sensorevent.MaxFiles {
		out = out[:sensorevent.MaxFiles]
		errs = append(errs, fmt.Errorf("more than %d setuid programs; the rest is not watched", sensorevent.MaxFiles))
	}
	return Result{Files: out, Err: errors.Join(errs...)}
}

func hasBit(fi fs.FileInfo) bool {
	return fi.Mode().IsRegular() && (fi.Mode()&fs.ModeSetuid != 0 || fi.Mode()&fs.ModeSetgid != 0 && fi.Mode()&0o010 != 0)
}

func device(full string) (uint64, bool) {
	fi, err := os.Stat(full)
	if err != nil {
		return 0, false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint64(st.Dev), true
}

// walkSUID looks at the files below dir until left runs out.
func (c *Collector) walkSUID(ctx context.Context, dir string, left *int) {
	real, err := filepath.EvalSymlinks(c.abs(dir))
	if err != nil {
		return
	}
	base, ok := device(real)
	if !ok || c.suid.devs[base] {
		return
	}
	rootRel, err := filepath.Rel(c.Root+"/", real)
	if err != nil {
		return
	}
	stack := []string{path.Join("/", rootRel)}
	for len(stack) > 0 && *left > 0 && ctx.Err() == nil {
		d := stack[len(stack)-1]
		stack = append(stack[:len(stack)-1], c.readSUID(d, left)...)
	}
}

// deepWalk goes on with the walk over everything until it has used share of CPU time, and returns what it used.
func (c *Collector) deepWalk(ctx context.Context, share time.Duration) time.Duration {
	s := &c.suid
	runtime.LockOSThread() // the time is counted for this thread
	defer runtime.UnlockOSThread()
	start := threadTime()
	used := time.Duration(0)
	for len(s.deep) > 0 && ctx.Err() == nil && used < share {
		d := s.deep[len(s.deep)-1]
		s.deep = s.deep[:len(s.deep)-1]
		// It stays on one file system: the others are walked from their own mount points.
		if dev, ok := device(c.abs(d.dir)); ok && dev == d.base {
			all := math.MaxInt
			for _, sub := range c.readSUID(d.dir, &all) {
				s.deep = append(s.deep, deepDir{sub, d.base})
			}
		}
		used = threadTime() - start
	}
	return used
}

// AdaptDeepShare gives the slow walk more or less of the budget. used and limit are percents of a CPU over the last minute, the walk
// included. It backs off fast and comes back slowly, and never stops: a walk that takes longer is better than none.
func (c *Collector) AdaptDeepShare(used, limit float64) {
	s := max(c.suid.share, minDeepShare)
	if used > 0.75*limit {
		s /= 2
	} else if used < 0.6*limit {
		s = s * 5 / 4
	}
	c.suid.share = min(max(s, minDeepShare), maxDeepShare)
}

// threadTime is the CPU time the calling thread has used.
func threadTime() time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(rusageThread, &ru); err != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// readSUID looks at the files of one directory and returns the directories in it.
func (c *Collector) readSUID(d string, left *int) (dirs []string) {
	if d != "/" && skipped(d) {
		return nil
	}
	entries, err := os.ReadDir(c.abs(d))
	if err != nil {
		return nil // gone, or a FUSE mount that lets nobody in
	}
	for _, e := range entries {
		if *left == 0 {
			return dirs
		}
		*left--
		p := path.Join(d, e.Name())
		if e.IsDir() {
			dirs = append(dirs, p)
			continue
		}
		if !e.Type().IsRegular() {
			continue
		}
		if fi, err := e.Info(); err == nil && hasBit(fi) && !strings.ContainsRune(p, 0) && len(p) <= sensorevent.MaxPath {
			if st, ok := fi.Sys().(*syscall.Stat_t); ok && c.suid.devs[uint64(st.Dev)] {
				continue
			}
			c.suid.found[p] = true
		}
	}
	return dirs
}

func skipped(p string) bool {
	return slices.ContainsFunc(skipDirs, func(s string) bool { return p == s || strings.HasPrefix(p, s+"/") })
}

func (c *Collector) deepRoots() []string {
	var out []string
	for _, m := range c.suid.mounts {
		if !m.nosuid && slices.Contains(localFS, m.fstype) && !skipped(m.point) && !slices.Contains(out, m.point) {
			out = append(out, m.point)
		}
	}
	if len(out) == 0 {
		out = []string{"/"}
	}
	return out
}

// readMounts reads the mounts of the host and not those of this service, whose sandbox changes them.
func (c *Collector) readMounts() []mount {
	b, err := os.ReadFile(c.abs("/proc/1/mountinfo"))
	if err != nil {
		if b, err = os.ReadFile(c.abs("/proc/self/mountinfo")); err != nil {
			return nil
		}
	}
	return parseMounts(string(b))
}

func parseMounts(s string) []mount {
	var out []mount
	for l := range strings.Lines(s) {
		left, right, ok := strings.Cut(l, " - ")
		f, r := strings.Fields(left), strings.Fields(right)
		if !ok || len(f) < 6 || len(r) < 1 {
			continue
		}
		point := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(f[4])
		out = append(out, mount{point: point, fstype: r[0], nosuid: slices.Contains(strings.Split(f[5], ","), "nosuid")})
	}
	return out
}
