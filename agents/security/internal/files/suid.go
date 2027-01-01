package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Programs with the setuid or setgid bit can be anywhere. Two walks look for them: a short one over the directories programs are in and
// over those anybody can write to, with every pass, and a slow one over every local file system once an hour. A program that is created
// somewhere else in between is still seen the moment it is started, by its bit (docs/contracts/security-sensor.md §4).

const (
	deepEvery = time.Hour
	// quickEntries bounds the short walk, so that somebody's source tree in /home does not make it a long one.
	quickEntries = 30_000
	// deepPause is slept after every deepBatch entries.
	deepBatch = 500
	deepPause = 5 * time.Millisecond
)

// quickDirs are walked in this order until quickEntries is reached.
var quickDirs = []string{"/tmp", "/var/tmp", "/dev/shm", "/usr/bin", "/usr/sbin", "/bin", "/sbin", "/usr/local", "/root", "/opt", "/var/www", "/srv", "/home"}

// skipDirs hold the file systems of containers, which are not the host's, and what the kernel invents.
var skipDirs = []string{"/proc", "/sys", "/var/lib/docker", "/var/lib/containerd", "/var/lib/containers", "/var/lib/kubelet", "/var/lib/lxc", "/snap", "/var/lib/snapd"}

// localFS are the file systems that can hold setuid programs of this host.
var localFS = []string{"ext2", "ext3", "ext4", "xfs", "btrfs", "zfs", "f2fs", "jfs", "reiserfs", "bcachefs", "tmpfs", "overlay"}

type suidState struct {
	found  map[string]bool // everything ever seen with the bit, checked again in every pass
	deepAt time.Time
	mounts []mount
	devs   map[uint64]bool // file systems where the bit has no effect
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
		c.walkSUID(ctx, d, &left, false)
	}
	if time.Since(s.deepAt) >= deepEvery {
		for _, root := range c.deepRoots() {
			all := -1
			c.walkSUID(ctx, root, &all, true)
		}
		if ctx.Err() == nil {
			s.deepAt = time.Now()
		}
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

// walkSUID looks at the files below dir until left runs out (negative = no limit). slow pauses, and stays on one file system.
func (c *Collector) walkSUID(ctx context.Context, dir string, left *int, slow bool) {
	real, err := filepath.EvalSymlinks(c.abs(dir))
	if err != nil {
		return
	}
	base, ok := device(real)
	if !ok || c.suid.devs[base] {
		return
	}
	seen := 0
	rootRel, err := filepath.Rel(c.Root+"/", real)
	if err != nil {
		return
	}
	type level struct{ dir string }
	stack := []level{{path.Join("/", rootRel)}}
	for len(stack) > 0 && ctx.Err() == nil {
		d := stack[len(stack)-1].dir
		stack = stack[:len(stack)-1]
		if d != "/" && skipped(d) {
			continue
		}
		if slow {
			if dev, ok := device(c.abs(d)); !ok || dev != base {
				continue
			}
		}
		entries, err := os.ReadDir(c.abs(d))
		if err != nil {
			continue // gone, or a FUSE mount that lets nobody in
		}
		for _, e := range entries {
			if *left == 0 {
				return
			}
			*left--
			if seen++; slow && seen%deepBatch == 0 {
				time.Sleep(deepPause)
			}
			p := path.Join(d, e.Name())
			if e.IsDir() {
				stack = append(stack, level{p})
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
	}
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
