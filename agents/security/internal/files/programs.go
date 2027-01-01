package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// programDirs are where a program only needs its name to be started. Packages put theirs there, and so does somebody who wants to be taken for one.
var programDirs = []string{"/usr/bin", "/usr/sbin", "/bin", "/sbin", "/usr/local/bin", "/usr/local/sbin"}

const (
	// hashShare is the part of a CPU that hashing gets, and hashRest the longest pause between two pieces.
	hashShare = 0.005
	hashRest  = time.Second
	// busyFor: after this the answer of a package manager that is still running is taken as it is. Whoever has root can keep one running.
	busyFor = 3 * time.Minute
)

// Ownership is what the package manager says.
type Ownership interface {
	Kind() string
	Stamp() string
	Busy() bool
	Listed(ctx context.Context, paths []string) (map[string]bool, error)
}

type programState struct {
	stamp     string
	owned     map[string]bool
	busySince time.Time
}

// hashed is the hash of a file as it was when its inode had this stamp. The time an inode changed cannot be set by a program.
type hashedFile struct {
	id, sum string
	seen    bool
}

// collectPrograms lists the programs no package owns. Ownership is asked anew when packages changed, and a file is hashed anew when its inode did: reading everything in
// these directories again every minute would cost more than all the rest of the sensor.
func (c *Collector) collectPrograms(ctx context.Context, n *names) Result {
	if c.Packages == nil || c.Packages.Kind() == "" {
		return Result{Skip: true} // nobody says what belongs there
	}
	s := &c.programs
	if c.Packages.Busy() {
		if s.busySince.IsZero() {
			s.busySince = time.Now()
		}
		if time.Since(s.busySince) < busyFor {
			return Result{Skip: true}
		}
	} else {
		s.busySince = time.Time{}
	}
	if stamp := c.Packages.Stamp(); stamp != s.stamp || s.owned == nil {
		s.stamp, s.owned = stamp, map[string]bool{}
	}
	type entry struct {
		path string
		fi   fs.FileInfo
		to   string // what a link leads to
	}
	var (
		all  []entry
		ask  []string
		seen = map[string]bool{}
	)
	for _, d := range programDirs {
		real, err := filepath.EvalSymlinks(c.abs(d))
		if err != nil || seen[real] {
			continue
		}
		seen[real] = true
		rel, err := filepath.Rel(c.Root+"/", real)
		if err != nil {
			continue
		}
		entries, err := os.ReadDir(real)
		if err != nil {
			continue
		}
		for _, e := range entries {
			p := path.Join("/", rel, e.Name())
			if e.IsDir() || Unpacking(p) || len(p) > sensorevent.MaxPath {
				continue
			}
			if s.owned[p] {
				continue
			}
			fi, err := e.Info()
			if err != nil || fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 == 0 {
				continue
			}
			all = append(all, entry{path: p, fi: fi})
			if _, known := s.owned[p]; !known {
				ask = append(ask, p)
			}
		}
	}
	if err := c.askOwned(ctx, ask); err != nil {
		return Result{Skip: true}
	}
	all = slices.DeleteFunc(all, func(e entry) bool { return s.owned[e.path] })
	ask = ask[:0]
	for i := range all {
		e := &all[i]
		if e.fi.Mode()&fs.ModeSymlink == 0 {
			continue
		}
		if to, err := os.Readlink(c.abs(e.path)); err == nil && strings.HasPrefix(to, "/etc/alternatives/") {
			e.to = "-"
			continue
		}
		if real, err := filepath.EvalSymlinks(c.abs(e.path)); err == nil {
			if rel, err := filepath.Rel(c.Root+"/", real); err == nil {
				if e.to = path.Join("/", rel); slices.Contains(programDirs, path.Dir(e.to)) {
					e.to = "-" // what it leads to is looked at itself
				} else if _, known := s.owned[e.to]; !known {
					ask = append(ask, e.to)
				}
			}
		}
	}
	if err := c.askOwned(ctx, ask); err != nil {
		return Result{Skip: true}
	}
	r := &reader{c: c, category: sensorevent.CategoryPrograms, names: n}
	for _, e := range all {
		if e.to == "-" || e.to != "" && s.owned[e.to] {
			continue
		}
		f, ok := describe(e.path, e.fi, n)
		if !ok {
			continue
		}
		if len(r.files) >= sensorevent.MaxFiles {
			r.over = true
			break
		}
		if f.Type == "symlink" {
			f.Target, _ = os.Readlink(c.abs(e.path))
		} else {
			var err error
			if f.SHA256, err = c.hashOnce(ctx, e.path); errors.Is(err, fs.ErrNotExist) {
				continue
			} else if err != nil {
				r.fail(err)
			}
		}
		r.files = append(r.files, f)
	}
	c.forget()
	return r.result()
}

func (c *Collector) askOwned(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	listed, err := c.Packages.Listed(ctx, paths)
	if err != nil {
		return err
	}
	for _, p := range paths {
		c.programs.owned[p] = listed[p]
	}
	return nil
}

// hashOnce is hashFile for files that are large and seldom change.
func (c *Collector) hashOnce(ctx context.Context, p string) (string, error) {
	f, fi, err := openRegular(c.abs(p))
	if errors.Is(err, errNotRegular) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	if fi.Size() > maxHashed {
		return fmt.Sprintf("size:%d", fi.Size()), nil
	}
	id := fmt.Sprint(fi.Size(), "/", stampOf(fi))
	if h, ok := c.hashes[p]; ok && h.id == id {
		h.seen = true
		c.hashes[p] = h
		return h.sum, nil
	}
	if c.Room != nil {
		c.Room(ctx)
	}
	sum, err := pacedHash(ctx, f)
	if err != nil {
		return "", err
	}
	if c.hashes == nil {
		c.hashes = map[string]hashedFile{}
	}
	c.hashes[p] = hashedFile{id: id, sum: sum, seen: true}
	return sum, nil
}

// forget drops the hashes of files that were not met since the last call.
func (c *Collector) forget() {
	for p, h := range c.hashes {
		if !h.seen {
			delete(c.hashes, p)
			continue
		}
		h.seen = false
		c.hashes[p] = h
	}
}

func pacedHash(ctx context.Context, f io.Reader) (string, error) {
	runtime.LockOSThread() // the time is counted for this thread
	defer runtime.UnlockOSThread()
	h, buf, last := sha256.New(), make([]byte, 256<<10), threadTime()
	for {
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if err == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
		used := threadTime() - last
		if used < 2*time.Millisecond {
			continue
		}
		t := time.NewTimer(min(time.Duration(float64(used)/hashShare), hashRest))
		select {
		case <-ctx.Done():
			t.Stop()
			return "", ctx.Err()
		case <-t.C:
		}
		last = threadTime()
	}
}
