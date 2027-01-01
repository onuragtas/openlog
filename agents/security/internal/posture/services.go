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
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "HOME=/nonexistent", "TZ=UTC"}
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
	h.offHost = copies{away: h.foreignMount()}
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
	if err := h.withoutBackup(r, jobs); err != nil {
		return err
	}
	if c := h.offHost; len(c.jobs) > 0 && !c.away {
		r.add(sensorevent.StateBackupLocal, "host", "", "the backups of this host (%s) stay on it: nothing in the jobs copies them to another machine. If another machine fetches them, accept this finding",
			strings.Join(c.jobs[:min(len(c.jobs), 10)], ", "))
	}
	return nil
}

// copies is what is known about where the backups go.
type copies struct {
	jobs []string
	// away: a job or a program takes them off the host, or nobody can tell, as with a directory of another machine that is mounted here.
	away bool
}

// awayWord is a tool or a target that is another machine. restic and borg keep their repository on the same disk when they are told to, and are taken at their word.
var awayWord = regexp.MustCompile(`(?i)\b(?:rclone|restic|borg|borgmatic|duplicity|duplicati|kopia|aws\s+(?:--\S+\s+)*s3|s3cmd|s5cmd|s4cmd|mc\s+(?:cp|mirror)|gsutil|gcloud\s+storage|azcopy|b2|scp|sftp|lftp|ftp|wal-g|wal-e|pgbackrest|barman|rsnapshot|zfs\s+send|btrfs\s+send|ssh|megacmd|swift\s+upload|ncftpput)\b|\brsync\b[^\n|;]*\s\S+:|\bcurl\b[^\n|;]*\s(?:-T|--upload-file|-F|--data-binary)\b|\brsync://`)

// awayCopy is a job that is not called a backup and copies files to another machine.
var awayCopy = regexp.MustCompile(`\b(?:rclone|s3cmd|s5cmd|aws\s+s3|azcopy|gsutil|scp|sftp|lftp)\b|\brsync\b.*\s\S+:`)

var foreignFS = regexp.MustCompile(`(?m) - (?:nfs4?|cifs|smb3|fuse\.(?:sshfs|s3fs|rclone|glusterfs|ceph|juicefs|gcsfuse)|ceph|glusterfs|9p) `)

// foreignMount reports whether a directory of another machine is mounted. A job may write there, and its command does not say that it is one.
func (h *Host) foreignMount() bool {
	b, err := readPlain(h.abs("/proc/1/mountinfo"), 4<<20)
	return err == nil && foreignFS.Match(b)
}

// job notes what a job runs. The command and the script it starts are searched for a word that means another machine, and nothing of them is kept.
func (h *Host) job(name, command string) {
	c := &h.offHost
	if !slices.Contains(c.jobs, name) {
		c.jobs = append(c.jobs, name)
	}
	if awayWord.MatchString(command) {
		c.away = true
	}
	for _, w := range words(command) {
		w = strings.Trim(w, ";,")
		if !path.IsAbs(w) || strings.HasPrefix(w, "/dev/") || strings.ContainsAny(w, "$*") {
			continue
		}
		b, err := readIn(h.Root, w, 256<<10)
		switch {
		case err != nil || len(b) < 2:
		case string(b[:2]) != "#!": // a program of its own: what it does cannot be told
			if !shellLike.MatchString(path.Base(w)) && !interpreters.MatchString(path.Base(w)) && !localDump.MatchString(path.Base(w)) {
				c.away = true
			}
		case awayWord.Match(b):
			c.away = true
		}
	}
}

// localDump are programs that write where they are told on this host.
var localDump = regexp.MustCompile(`^(?:pg_dump(?:all)?|pg_basebackup|mysqldump|mariadb-dump|mongodump|redis-cli|sqlite3|tar|gzip|zstd|xz|cp|find|docker|podman|test|env|nice|ionice|flock|timeout|systemd-cat|logger|mkdir|date|rm|mv|cat|savelog|true|false)$`)

func (h *Host) backupTimers(ctx context.Context, r *result, jobs *int) error {
	timers, err := h.units(ctx, "*.timer", "Unit", "ActiveState", "UnitFileState", "LastTriggerUSec")
	if err != nil {
		return err
	}
	services, err := h.units(ctx, "*.service", "Result", "ExecMainStatus", "ExecStart")
	if err != nil {
		return err
	}
	var running []string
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
			// One that came with a package and was never switched on is none. One that ran until somebody switched it off is.
			if slices.Contains(h.Memory.BackupTimers, id) {
				running = append(running, id)
				r.add(sensorevent.StateBackupStale, id, "", "the timer %s ran until it was switched off, so the backup is not made any more", id)
			}
		case !on:
			*jobs++
			r.add(sensorevent.StateBackupStale, id, "", "the timer %s is enabled and does not run, so the backup is not made", id)
		default:
			*jobs++
			running = append(running, id)
			h.job(id, execPath(s["ExecStart"]))
			if res := s["Result"]; res != "" && res != "success" {
				r.add(sensorevent.StateBackupFailed, id, "", "the last run of %s ended with %s (exit status %s)", t["Unit"], res, s["ExecMainStatus"])
			} else if age := h.now().Sub(timestamp(t["LastTriggerUSec"])); h.BackupHours > 0 && t["LastTriggerUSec"] != "" && age > time.Duration(h.BackupHours)*time.Hour && age < 10*365*24*time.Hour {
				r.add(sensorevent.StateBackupStale, id, "", "%s last ran more than %d hours ago, which is the limit set on this host", t["Unit"], h.BackupHours)
			}
		}
	}
	// A timer whose unit file is gone is not missed: whoever deletes it has replaced it.
	h.Memory.BackupTimers = running
	return nil
}

// execPath is the command in what systemctl shows as "{ path=/x ; argv[]=/x --y ; ignore_errors=no ; ... }".
func execPath(s string) string {
	var out []string
	for part := range strings.SplitSeq(s, " ; ") {
		if _, v, ok := strings.Cut(part, "argv[]="); ok {
			out = append(out, v)
		}
	}
	return strings.Join(out, "\n")
}

// timestamp reads "Fri 2027-01-01 03:00:01 UTC", which is how systemctl shows a time.
func timestamp(s string) time.Time {
	// --timestamp=unix came later than the versions this runs with.
	t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", s)
	if err != nil { // "n/a": it has not run yet
		return time.Time{}
	}
	return t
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
				if l = strings.TrimSpace(l); l == "" || l[0] == '#' || cronAssign.MatchString(l) {
					continue
				}
				if !backupWord.MatchString(l) {
					h.offHost.away = h.offHost.away || awayCopy.MatchString(l) // a job of its own that carries the copies away
					continue
				}
				h.cronJob(r, l, c.user, fi, jobs)
			}
		}
	}
	for _, d := range []string{"hourly", "daily", "weekly", "monthly"} {
		found, _ := filepath.Glob(h.abs("/etc/cron." + d + "/*"))
		for _, f := range found {
			if name := filepath.Base(f); backupWord.MatchString(name) && !strings.Contains(name, ".") && !notBackup.MatchString(name) {
				*jobs++
				h.job("cron."+d+"/"+name, "/etc/cron."+d+"/"+name)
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
	h.job("cron: "+name, command)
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
	if h.BackupHours > 0 {
		limit = time.Duration(h.BackupHours) * time.Hour
	}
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
