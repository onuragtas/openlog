package posture

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// restartLoop: systemd started a service again this many times since the last look, which is about an hour ago. A service that fails now and then does not get there.
const restartLoop = 10

var errNoSystemd = errors.New("systemd does not run on this host")

// unit are the properties of a unit.
type unit map[string]string

// units asks systemd for properties of the loaded units that match. Reading them needs no privilege, and this asks for nothing else.
func (h *Host) units(ctx context.Context, pattern string, properties ...string) ([]unit, error) {
	run := h.Systemctl
	if run == nil {
		if !h.exists("/run/systemd/system") {
			return nil, errNoSystemd
		}
		run = systemctl
	}
	text, err := run(ctx, "show", "--all", "--no-pager", "--property=Id,"+strings.Join(properties, ","), "--", pattern)
	if err != nil {
		return nil, fmt.Errorf("systemctl show %s: %w", pattern, err)
	}
	var out []unit
	for block := range strings.SplitSeq(text, "\n\n") {
		u := unit{}
		for l := range strings.Lines(block) {
			if k, v, ok := strings.Cut(strings.TrimRight(l, "\n"), "="); ok {
				u[k] = v
			}
		}
		if u["Id"] != "" {
			out = append(out, u)
		}
	}
	return out, nil
}

func systemctl(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemctl", args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "HOME=/nonexistent"}
	b, err := cmd.Output()
	return string(b), err
}

// services reports services that systemd starts again and again, and those it has given up on for that reason.
func (h *Host) services(ctx context.Context, r *result) error {
	list, err := h.units(ctx, "*.service", "NRestarts", "ActiveState", "Result", "Restart")
	if err != nil {
		return err
	}
	now, before := map[string]int64{}, h.Memory.Restarts
	recent := before != nil && h.now().Sub(h.Memory.RestartsAt) < 3*time.Hour
	for _, u := range list {
		id := u["Id"]
		n, _ := strconv.ParseInt(u["NRestarts"], 10, 64)
		if n > 0 {
			now[id] = n
		}
		since := n - before[id]
		if since < 0 {
			since = n // it was started by hand in between, which sets the count to zero
		}
		// A service that systemd restarts is in this state only after it has stopped doing so. Its result says so in some versions and how the service ended in others.
		gaveUp := u["ActiveState"] == "failed" && (u["Result"] == "start-limit-hit" || u["Restart"] != "no" && n >= 3)
		switch {
		case gaveUp:
			r.add(sensorevent.StateServiceRestarts, id, "given up", "%s ended so often right after it was started that systemd does not start it any more", id)
		case recent && since >= restartLoop:
			r.add(sensorevent.StateServiceRestarts, id, "", "systemd started %s again %d times since %s", id, since, h.Memory.RestartsAt.UTC().Format("15:04 UTC"))
		}
	}
	h.Memory.Restarts, h.Memory.RestartsAt = now, h.now()
	return nil
}

// reboot reports that an update waits for a restart of the host. Which updates are missing is known from the packages (internal/vuln).
func (h *Host) reboot(_ context.Context, r *result) error {
	if h.exists("/run/reboot-required") || h.exists("/var/run/reboot-required") {
		s, _ := h.read("/run/reboot-required.pkgs")
		for_ := "installed updates"
		if f := strings.Fields(s); len(f) > 0 {
			for_ = strings.Join(f[:min(len(f), 10)], ", ")
		}
		r.add(sensorevent.StateRebootPending, "host", "", "the host has to be restarted for %s to take effect", for_)
		return nil
	}
	release, err := h.read("/proc/sys/kernel/osrelease")
	if err != nil {
		return err
	}
	release = strings.TrimSpace(release)
	boot := h.bootTime()
	kernels, _ := filepath.Glob(h.abs("/boot/vmlinuz-*"))
	for _, k := range kernels {
		v := strings.TrimPrefix(filepath.Base(k), "vmlinuz-")
		fi, err := lstat(k)
		if err != nil || !fi.Mode().IsRegular() || v == release || strings.Contains(v, "rescue") || boot.IsZero() {
			continue
		}
		if at, ok := changed(fi); ok && at.After(boot.Add(5*time.Minute)) {
			r.add(sensorevent.StateRebootPending, "host", "", "the kernel %s was installed after the host was started, and %s still runs", v, release)
			return nil
		}
	}
	return nil
}

// decoys says whether the files that are meant to be found are there. That one was opened is reported at once and not here (the sensor watches them).
func (h *Host) decoys(_ context.Context, r *result) error {
	if len(h.Decoys) == 0 {
		r.note("no decoy files are named on this host")
		return nil
	}
	there := 0
	for _, d := range h.Decoys {
		if slices.Contains(h.SelfRead, d) {
			return fmt.Errorf("%s cannot be a decoy: the sensor itself reads it every minute", d)
		}
		fi, err := lstat(h.abs(d))
		switch {
		case gone(err):
			r.add(sensorevent.StateDecoyMissing, d, "", "the decoy file %s is not there, so nobody can find it", d)
		case err != nil:
			return err
		case !fi.Mode().IsRegular():
			r.add(sensorevent.StateDecoyMissing, d, "", "the decoy %s is not a regular file, and is not watched", d)
		default:
			there++
		}
	}
	r.note("%d decoy files are watched", there)
	return nil
}

// ---- backups ----

// backupWord is part of the name or of the command of a job that makes backups.
var backupWord = regexp.MustCompile(`(?i)(?:backup|bkup|(?:pg_|pg-|mysql|mariadb-|mongo|sql|db[_-]?)dump|pg_basebackup|\brestic\b|\bborg(?:matic|backup)?\b|\bduplicity\b|\brclone\b|\bbarman\b|\bxtrabackup\b|\bwal-g\b|\brsnapshot\b|\bkopia\b)[\w.-]*`)

// notBackup are jobs of the distribution that keep a copy of its own database.
var notBackup = regexp.MustCompile(`^(?:dpkg-db-backup|snapd\.|apport|fwupd|plocate)`)

var backupPlaces = []string{"/backup", "/backups", "/srv/backup*", "/srv/*/backup*", "/var/backups/*", "/root/backup*", "/root/*/backup*", "/home/*/backup*", "/home/*/*/backup*",
	"/opt/backup*", "/opt/*/backup*", "/var/lib/*/backup*", "/var/opt/gitlab/backups", "/mnt/backup*", "/mnt/*/backup*", "/data/backup*"}

// archive is a file that holds a copy of data, by its name.
var archive = regexp.MustCompile(`(?i)\.(?:sql|dump|bak|archive|rdb|bson|tar|tgz|gz|bz2|xz|zst|lz4|7z|zip|db|sqlite3?)$`)

const (
	maxBackupFiles = 20_000
	// A database that is younger has not had the time to get a backup.
	backupGrace = 7 * 24 * time.Hour
	runGap      = 6 * time.Hour // files written closer together are one backup
)

// backups reports backup jobs that fail, directories in which backups stopped to arrive, are empty or can be read by everybody, and databases without any backup.
// Nothing of a backup is read.
func (h *Host) backups(ctx context.Context, r *result) error {
	jobs := 0
	err := h.backupTimers(ctx, r, &jobs)
	if errors.Is(err, errNoSystemd) {
		err = nil
	}
	if err != nil {
		return err
	}
	if err := h.backupCron(r, &jobs); err != nil {
		return err
	}
	if err := h.backupDirs(ctx, r, &jobs); err != nil {
		return err
	}
	return h.withoutBackup(r, jobs)
}

func (h *Host) backupTimers(ctx context.Context, r *result, jobs *int) error {
	timers, err := h.units(ctx, "*.timer", "Unit", "ActiveState", "UnitFileState")
	if err != nil {
		return err
	}
	services, err := h.units(ctx, "*.service", "Result", "ExecMainStatus", "ExecStart")
	if err != nil {
		return err
	}
	byID := map[string]unit{}
	for _, s := range services {
		byID[s["Id"]] = s
	}
	for _, t := range timers {
		id, s := t["Id"], byID[t["Unit"]]
		if notBackup.MatchString(id) || !backupWord.MatchString(id) && !backupWord.MatchString(t["Unit"]) && !backupWord.MatchString(s["ExecStart"]) {
			continue
		}
		on := t["ActiveState"] == "active"
		switch {
		case !on && t["UnitFileState"] != "enabled":
			continue // came with a package and was never switched on
		case !on:
			*jobs++
			r.add(sensorevent.StateBackupStale, id, "", "the timer %s is enabled and does not run, so the backup is not made", id)
		default:
			*jobs++
			if res := s["Result"]; res != "" && res != "success" {
				r.add(sensorevent.StateBackupFailed, id, "", "the last run of %s ended with %s (exit status %s)", t["Unit"], res, s["ExecMainStatus"])
			}
		}
	}
	return nil
}

var (
	cronAssign = regexp.MustCompile(`^\s*[A-Za-z_][A-Za-z0-9_]*\s*=`)
	cronLog    = regexp.MustCompile(`>>?\s*(/[^\s;&|]+)`)
)

func (h *Host) backupCron(r *result, jobs *int) error {
	for _, c := range []struct {
		pattern string
		user    bool // has a field for the user
	}{{"/etc/crontab", true}, {"/etc/cron.d/*", true}, {"/var/spool/cron/crontabs/*", false}, {"/var/spool/cron/*", false}} {
		found, _ := filepath.Glob(h.abs(c.pattern))
		for _, full := range found {
			fi, err := lstat(full)
			if err != nil || !fi.Mode().IsRegular() {
				continue
			}
			b, err := readPlain(full, maxConfig)
			if err != nil {
				if gone(err) {
					continue
				}
				return err
			}
			for l := range strings.Lines(string(b)) {
				if l = strings.TrimSpace(l); l == "" || l[0] == '#' || cronAssign.MatchString(l) || !backupWord.MatchString(l) {
					continue
				}
				h.cronJob(r, l, c.user, fi, jobs)
			}
		}
	}
	for _, d := range []string{"hourly", "daily", "weekly", "monthly"} {
		found, _ := filepath.Glob(h.abs("/etc/cron." + d + "/*"))
		for _, f := range found {
			if name := filepath.Base(f); backupWord.MatchString(name) && !strings.Contains(name, ".") {
				*jobs++
			}
		}
	}
	return nil
}

// cronJob looks at one line. cron keeps no results, so what can be known is whether its program is there and whether its log is still written.
func (h *Host) cronJob(r *result, l string, user bool, file fs.FileInfo, jobs *int) {
	f := strings.Fields(l)
	n := 5
	if strings.HasPrefix(l, "@") {
		n = 1
	}
	schedule := f[:min(n, len(f))]
	if user {
		n++
	}
	if len(f) <= n {
		return
	}
	command := strings.Join(f[n:], " ")
	name := backupWord.FindString(command)
	if name == "" || notBackup.MatchString(name) {
		return
	}
	*jobs++
	if prog := f[n]; path.IsAbs(prog) && !strings.ContainsAny(prog, `$*?;&|'"`) {
		name = path.Base(prog)
		if _, err := inRoot(h.Root, prog); gone(err) {
			r.add(sensorevent.StateBackupFailed, "cron: "+name, "", "the job starts %s, which does not exist", prog)
			return
		}
	}
	m := cronLog.FindStringSubmatch(command)
	if m == nil || strings.HasPrefix(m[1], "/dev/") || strings.ContainsAny(m[1], "$%`") {
		return
	}
	limit := 2*cronEvery(schedule) + 24*time.Hour
	old := func(t time.Time) bool { return h.now().Sub(t) > limit }
	// A log that is not there yet, or a job that was changed lately, says nothing.
	if full, err := inRoot(h.Root, m[1]); err == nil && old(file.ModTime()) {
		if fi, err := lstat(full); err == nil && old(fi.ModTime()) {
			r.add(sensorevent.StateBackupStale, "cron: "+name, "", "the log of the job, %s, was last written %s", m[1], fi.ModTime().UTC().Format(time.DateOnly))
		}
	}
}

// cronEvery is the longest time between two runs, roughly.
func cronEvery(f []string) time.Duration {
	const day = 24 * time.Hour
	if len(f) == 1 {
		switch f[0] {
		case "@hourly":
			return time.Hour
		case "@daily", "@midnight":
			return day
		case "@weekly":
			return 7 * day
		case "@monthly":
			return 31 * day
		}
		return 366 * day
	}
	switch {
	case len(f) < 5 || f[3] != "*":
		return 366 * day
	case f[2] != "*" && !strings.HasPrefix(f[2], "*/"):
		return 31 * day
	case f[4] != "*":
		return 7 * day
	case f[2] != "*":
		return 16 * day
	}
	return day
}
