package posture

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func lstat(full string) (fs.FileInfo, error) { return os.Lstat(full) }

// backupDirs looks at the directories backups usually are in.
func (h *Host) backupDirs(ctx context.Context, r *result, jobs *int) error {
	seen := map[string]bool{}
	for _, pattern := range backupPlaces {
		found, _ := filepath.Glob(h.abs(pattern))
		for _, full := range found {
			fi, err := lstat(full)
			if err != nil || !fi.IsDir() || seen[full] {
				continue
			}
			rel, err := filepath.Rel(h.Root+"/", full)
			if err != nil {
				continue
			}
			seen[full] = true
			if err := h.backupDir(ctx, r, full, "/"+rel, jobs); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *Host) backupDir(ctx context.Context, r *result, full, dir string, jobs *int) error {
	type file struct {
		path string
		at   time.Time
		size int64
	}
	var all []file
	readable := ""
	count, left := 0, maxBackupFiles
	err := h.walk(ctx, full, &left, func(p string, fi fs.FileInfo) {
		f := file{p, fi.ModTime(), fi.Size()}
		all = append(all, f)
		if fi.Mode().Perm()&0o004 != 0 && fi.Size() > 0 && archive.MatchString(p) && h.openToAll(filepath.Dir(p)) {
			count++
			if readable == "" || p < readable {
				readable = p
			}
		}
	})
	if gone(err) {
		return nil
	}
	if err != nil && !errors.Is(err, errTooMany) { // a repository with many files: the newest is among them or it is not; nothing is said about their age
		return err
	}
	if len(all) == 0 {
		return nil
	}
	*jobs++
	if count > 0 {
		r.add(sensorevent.StateBackupReadable, dir, "", "every user of the host can read %d files in %s, among them %s", count, dir, path.Base(readable))
	}
	if err != nil {
		return nil
	}
	slices.SortFunc(all, func(a, b file) int { return b.at.Compare(a.at) })
	if n := all[0]; n.size == 0 && archive.MatchString(n.path) {
		r.add(sensorevent.StateBackupFailed, dir, "empty", "the newest backup in %s, %s of %s, is empty", dir, filepath.Base(n.path), n.at.UTC().Format(time.DateOnly))
	}
	// How often backups come is read from the last ones. One that somebody made by hand has no rhythm, and its age is no problem.
	runs := []time.Time{all[0].at}
	for _, f := range all {
		if runs[len(runs)-1].Sub(f.at) >= runGap {
			if runs = append(runs, f.at); len(runs) > 8 {
				break
			}
		}
	}
	if limit := time.Duration(h.BackupHours) * time.Hour; limit > 0 && len(runs) >= 3 { // one or two are somebody's archive
		if age := h.now().Sub(runs[0]); age > limit {
			r.add(sensorevent.StateBackupStale, dir, "", "the newest backup in %s is of %s, and the limit set on this host is %d hours", dir, runs[0].UTC().Format(time.DateTime), h.BackupHours)
		}
		return nil
	}
	if len(runs) < 5 {
		return nil
	}
	var gaps []time.Duration
	for i := 1; i < len(runs); i++ {
		gaps = append(gaps, runs[i-1].Sub(runs[i]))
	}
	slices.Sort(gaps)
	usual := gaps[len(gaps)/2]
	// Irregular ones are somebody's archive.
	if gaps[len(gaps)-1] > 4*usual || usual > 40*24*time.Hour {
		return nil
	}
	if age := h.now().Sub(runs[0]); age > 3*usual && age > 2*24*time.Hour {
		r.add(sensorevent.StateBackupStale, dir, "", "the newest backup in %s is of %s; before that one came about every %s", dir, runs[0].UTC().Format(time.DateOnly), every(usual))
	}
	return nil
}

func every(d time.Duration) string {
	if n := int((d + 12*time.Hour) / (24 * time.Hour)); n > 1 {
		return strconv.Itoa(n) + " days"
	}
	return "day"
}

// openToAll reports whether everybody can get to the directory.
func (h *Host) openToAll(dir string) bool {
	for d := dir; ; d = filepath.Dir(d) {
		fi, err := lstat(d)
		if err != nil || fi.Mode().Perm()&0o001 == 0 {
			return false
		}
		if d == h.abs("/") || d == "/" || d == "." {
			return true
		}
	}
}

// withoutBackup reports databases with data of some age on a host on which nothing looks like a backup.
func (h *Host) withoutBackup(r *result, jobs int) error {
	procs, err := h.procs()
	if err != nil {
		return err
	}
	byID := h.containers(procs)
	for i := range procs {
		t := procs[i].title()
		// A program that makes them is running, or PostgreSQL hands its log to one or to another server.
		if procs[i].comm == "postgres" && (strings.Contains(t, "archiver") || strings.Contains(t, "walreceiver") || strings.Contains(t, "walsender")) || backupWord.MatchString(path.Base(procs[i].args[0])) {
			jobs++
			h.offHost.away = true // where it goes cannot be told
		}
	}
	for _, c := range byID {
		if backupWord.MatchString(c.name) || backupWord.MatchString(c.image) {
			jobs++
			h.offHost.away = true
		}
	}
	if jobs > 0 {
		return nil
	}
	for _, d := range h.servers(procs, byID) {
		dir := ""
		switch d.engine {
		case "PostgreSQL":
			if dir, _ = option(d.args[1:], "-D", "--pgdata"); dir == "" {
				dir = h.environ(&d.process)["PGDATA"]
			}
		case "MySQL", "MariaDB":
			if dir, _ = option(d.args[1:], "--datadir"); dir == "" {
				dir = "/var/lib/mysql"
			}
		case "MongoDB":
			if dir, _ = option(d.args[1:], "--dbpath"); dir == "" {
				if dir = "/data/db"; d.where == nil {
					dir = "/var/lib/mongodb"
				}
			}
		}
		if dir == "" {
			continue // what is in a cache can be made again
		}
		since, ok := h.oldest(h.procRoot(&d.process), dir)
		if ok && h.now().Sub(since) > backupGrace {
			r.add(sensorevent.StateBackupMissing, d.String(), "", "%s holds data since %s, and nothing on this host looks like a backup: no timer, no cron job, no directory. A backup that another machine makes is not seen from here",
				&d, since.UTC().Format(time.DateOnly))
		}
	}
	return nil
}

// oldest is when the oldest file of a data directory was written, which is about when the database was set up.
func (h *Host) oldest(root, dir string) (time.Time, bool) {
	full, err := inRoot(root, dir)
	if err != nil {
		return time.Time{}, false
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return time.Time{}, false
	}
	var at time.Time
	for _, e := range entries {
		if fi, err := e.Info(); err == nil && !e.IsDir() && (at.IsZero() || fi.ModTime().Before(at)) {
			at = fi.ModTime()
		}
	}
	return at, !at.IsZero()
}
