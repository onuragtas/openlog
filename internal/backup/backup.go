// Package backup makes the scheduled PostgreSQL backups of a Docker Compose installation (D-168). openlog-updater runs it, because it can
// already run pg_dump in the postgres container and has the backup directory mounted. It is independent of updates: it also runs with
// OPENLOG_UPDATER_MODE=notify or off, as long as the container runs.
//
// A backup holds the PostgreSQL database: users, organizations, keys, rules, dashboards. It holds neither telemetry nor .env.
package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/objstore"
	"github.com/onuragtas/openlog/internal/serversettings"
)

const (
	// StateKey is the system_state document with the last result.
	StateKey = "postgres_backup"
	// filePrefix differs from the "openlog-" of the backups made before an update, whose retention counts files.
	filePrefix = "daily-"
	timeLayout = "20060102T150405Z"
	retryAfter = time.Hour
	// MaxAge is when the last good backup is too old: two missed days minus the time a backup may take.
	MaxAge = 50 * time.Hour
	// maxObjectBytes is the largest object of a single S3 PUT.
	maxObjectBytes = 5 << 30
)

// State is the last result, for the console, /metrics and the warning.
type State struct {
	Enabled       bool       `json:"enabled"`
	CheckedAt     time.Time  `json:"checked_at"`
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	LastSuccessAt *time.Time `json:"last_success_at,omitempty"`
	LastFile      string     `json:"last_file,omitempty"`
	SizeBytes     int64      `json:"size_bytes,omitempty"`
	Error         string     `json:"error,omitempty"`
	// Since is when backups began to be expected: an installation without a good one yet is measured from here.
	Since *time.Time `json:"since,omitempty"`
	// The copy outside the server.
	CopyConfigured    bool       `json:"copy_configured"`
	CopyLastSuccessAt *time.Time `json:"copy_last_success_at,omitempty"`
	CopyError         string     `json:"copy_error,omitempty"`
	CopySince         *time.Time `json:"copy_since,omitempty"`
}

func old(last, since *time.Time, now time.Time) bool {
	if last == nil {
		last = since
	}
	return last != nil && now.Sub(*last) > MaxAge
}

// Stale says why the last good backup is too old, "" when it is not (or backups are off).
func (s State) Stale(now time.Time) string {
	at := func(t *time.Time) string {
		if t == nil {
			return "never"
		}
		return t.UTC().Format("2006-01-02 15:04 UTC")
	}
	switch {
	case !s.Enabled:
		return ""
	case old(s.LastSuccessAt, s.Since, now):
		msg := "Last good backup of the PostgreSQL database: " + at(s.LastSuccessAt) + "."
		if s.Error != "" {
			msg += " Last error: " + s.Error
		}
		return msg
	case s.CopyConfigured && old(s.CopyLastSuccessAt, s.CopySince, now):
		msg := "The backup exists on the server, but the last copy to S3 is from: " + at(s.CopyLastSuccessAt) + "."
		if s.CopyError != "" {
			msg += " Last error: " + s.CopyError
		}
		return msg
	}
	return ""
}

// Dumper writes a dump of the database.
type Dumper interface {
	// Dump writes a pg_dump custom-format archive to w.
	Dump(ctx context.Context, w io.Writer) error
	// Version is the version of openlog that runs, for the file name: a restore needs the same one.
	Version(ctx context.Context) (string, error)
}

// Store keeps the state.
type Store interface {
	Load(ctx context.Context) (State, bool, error)
	Save(ctx context.Context, s State) error
}

// Job makes the backups.
type Job struct {
	Dir      string
	Dumper   Dumper
	Store    Store
	Settings func(ctx context.Context) (serversettings.Backup, error)
	// Objects opens the S3 target (default: S3Store).
	Objects func(t config.BackupS3) objstore.Store
	Log     *slog.Logger
	Now     func() time.Time
	// FreeBytes returns the free space of the directory (default: statfs).
	FreeBytes func(dir string) (uint64, error)

	state  State
	loaded bool
}

// S3Store opens a target. Without keys the AWS credential chain is used.
func S3Store(t config.BackupS3) objstore.Store {
	s := &objstore.S3{BaseURL: t.URL, Region: t.Region, AccessKeyID: t.AccessKeyID, SecretAccessKey: t.SecretAccessKey}
	if t.AccessKeyID == "" {
		s.Credentials = objstore.DefaultChain(objstore.ChainOptions{Region: t.Region})
	}
	return s
}

func (j *Job) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}

// slot is the last scheduled time at or before now.
func slot(at string, now time.Time) time.Time {
	t, err := time.Parse("15:04", at)
	if err != nil {
		t, _ = time.Parse("15:04", serversettings.DefaultBackupAt)
	}
	s := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, time.UTC)
	if s.After(now) {
		s = s.AddDate(0, 0, -1)
	}
	return s
}

// due reports whether a backup has to be made now. The first one is due at once; a failed one is tried again after an hour.
func due(s State, set serversettings.Backup, now time.Time) bool {
	if !set.Enabled {
		return false
	}
	at := slot(set.At, now)
	done := s.LastSuccessAt != nil && !s.LastSuccessAt.Before(at)
	if done && set.S3.URL != "" {
		done = s.CopyLastSuccessAt != nil && !s.CopyLastSuccessAt.Before(at)
	}
	return !done && (s.LastAttemptAt == nil || s.LastAttemptAt.Before(at) || now.Sub(*s.LastAttemptAt) >= retryAfter)
}

func (j *Job) refresh(ctx context.Context) (serversettings.Backup, error) {
	if !j.loaded {
		if s, ok, err := j.Store.Load(ctx); err == nil {
			j.loaded = true
			if ok {
				j.state = s
			}
		}
	}
	set, err := j.Settings(ctx)
	if err != nil {
		return set, err
	}
	now, before := j.now(), j.state
	j.state.Enabled, j.state.CopyConfigured = set.Enabled, set.Enabled && set.S3.URL != ""
	if !j.state.Enabled {
		j.state.Since = nil
	} else if j.state.Since == nil {
		j.state.Since = &now
	}
	if !j.state.CopyConfigured {
		j.state.CopySince, j.state.CopyError = nil, ""
	} else if j.state.CopySince == nil {
		j.state.CopySince = &now
	}
	if j.state.Enabled != before.Enabled || j.state.CopyConfigured != before.CopyConfigured || now.Sub(before.CheckedAt) >= 5*time.Minute {
		j.save(ctx)
	}
	return set, nil
}

func (j *Job) save(ctx context.Context) {
	j.state.CheckedAt = j.now()
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := j.Store.Save(sctx, j.state); err != nil {
		j.Log.Warn("cannot store the backup status", "err", err)
	}
}

// Tick makes a backup when one is due. It is called every few seconds.
func (j *Job) Tick(ctx context.Context) {
	set, err := j.refresh(ctx)
	if err != nil {
		j.Log.Debug("cannot read the backup settings", "err", err)
		return
	}
	if !due(j.state, set, j.now()) {
		return
	}
	if _, err := j.run(ctx, set); errors.Is(err, errNotReady) {
		j.Log.Debug("no backup yet", "err", err)
	} else if err != nil {
		j.Log.Error("scheduled backup failed", "err", err, "retry_in", retryAfter)
	}
}

// RunNow makes a backup because somebody asked for one, whether or not the schedule is on. It returns what to tell them.
func (j *Job) RunNow(ctx context.Context) (string, error) {
	set, err := j.refresh(ctx)
	if err != nil {
		return "", fmt.Errorf("cannot read the backup settings: %w", err)
	}
	return j.run(ctx, set)
}

// errNotReady: a new installation is still starting.
var errNotReady = errors.New("openlog does not answer yet")

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (j *Job) run(ctx context.Context, set serversettings.Backup) (string, error) {
	version, err := j.Dumper.Version(ctx)
	// The database of an installation that is still starting for the first time is empty and not worth a backup.
	if err != nil && j.state.LastAttemptAt == nil && j.state.Since != nil && j.now().Sub(*j.state.Since) < 30*time.Minute {
		return "", fmt.Errorf("%w: %w", errNotReady, err)
	}
	if version == "" {
		version = "unknown"
	}
	// Once begun, a backup is not cut off by a shutdown signal half way through the file; it has its own time limit.
	started := j.now()
	j.state.LastAttemptAt = &started
	name := filePrefix + started.Format(timeLayout) + "-" + unsafeChars.ReplaceAllString(version, "_") + ".dump"
	size, err := j.dump(ctx, name)
	if err != nil {
		j.state.Error = clip(err.Error())
		j.save(ctx)
		return "", err
	}
	j.state.LastSuccessAt, j.state.LastFile, j.state.SizeBytes, j.state.Error = &started, name, size, ""
	j.save(ctx)
	j.prune(set.KeepDays, started)
	msg := fmt.Sprintf("%s (%d bytes)", name, size)
	j.Log.Info("PostgreSQL backup written", "file", name, "bytes", size)
	if set.S3.URL == "" {
		return msg, nil
	}
	if err := j.copy(ctx, set, name, size); err != nil {
		j.state.CopyError = clip(err.Error())
		j.save(ctx)
		return "", fmt.Errorf("the backup %s was written, the copy to S3 failed: %w", name, err)
	}
	j.state.CopyLastSuccessAt, j.state.CopyError = &started, ""
	j.save(ctx)
	j.Log.Info("PostgreSQL backup copied to S3", "file", name)
	return msg + ", copied to S3", nil
}

func (j *Job) dump(ctx context.Context, name string) (int64, error) {
	if err := os.MkdirAll(j.Dir, 0o750); err != nil {
		return 0, err
	}
	partials, _ := filepath.Glob(filepath.Join(j.Dir, filePrefix+"*.partial")) // of a process that ended half way
	for _, p := range partials {
		_ = os.Remove(p)
	}
	free := j.FreeBytes
	if free == nil {
		free = freeBytes
	}
	// The backups share a disk with the databases: a backup must not be what fills it.
	need := uint64(j.state.SizeBytes)*2 + 200<<20
	if f, err := free(j.Dir); err == nil && f < need {
		return 0, fmt.Errorf("not enough space for a backup: %d MB free, %d MB needed", f>>20, need>>20)
	}
	path := filepath.Join(j.Dir, name)
	f, err := os.OpenFile(path+".partial", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	dctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	err = j.Dumper.Dump(dctx, f)
	if serr := f.Sync(); err == nil {
		err = serr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	var size int64
	if fi, serr := os.Stat(path + ".partial"); serr == nil {
		size = fi.Size()
	}
	if err == nil {
		err = checkArchive(path+".partial", size)
	}
	if err == nil {
		err = os.Rename(path+".partial", path)
	}
	if err != nil {
		_ = os.Remove(path + ".partial")
		return 0, err
	}
	return size, nil
}

// checkArchive refuses a file that is no pg_dump archive.
func checkArchive(path string, size int64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 5)
	if _, err := io.ReadFull(f, head); err != nil || string(head) != "PGDMP" {
		return fmt.Errorf("pg_dump wrote no archive (%d bytes)", size)
	}
	return nil
}

func (j *Job) copy(ctx context.Context, set serversettings.Backup, name string, size int64) error {
	if set.S3Err != nil {
		return errors.New("the stored secret key cannot be decrypted (OPENLOG_SECRETS_KEY changed?): enter it again")
	}
	if size > maxObjectBytes {
		return errors.New("the backup is larger than 5 GB, the limit of a single upload")
	}
	open := j.Objects
	if open == nil {
		open = S3Store
	}
	f, err := os.Open(filepath.Join(j.Dir, name))
	if err != nil {
		return err
	}
	defer f.Close()
	cctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	return open(set.S3).Put(cctx, name, f, size)
}

// prune deletes scheduled backups older than keepDays. The newest one always stays. Files of other names are never touched.
func (j *Job) prune(keepDays int, now time.Time) {
	files, _ := filepath.Glob(filepath.Join(j.Dir, filePrefix+"*.dump"))
	sort.Strings(files) // names begin with a UTC time
	for i, f := range files {
		stamp, _, _ := strings.Cut(strings.TrimPrefix(filepath.Base(f), filePrefix), "-")
		at, err := time.Parse(timeLayout, stamp)
		if err != nil || i == len(files)-1 || now.Sub(at) < time.Duration(keepDays)*24*time.Hour {
			continue
		}
		if err := os.Remove(f); err != nil {
			j.Log.Warn("cannot remove an old backup", "file", f, "err", err)
		}
	}
}

func freeBytes(dir string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil //nolint:unconvert // the type differs per platform
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 500 {
		return string(r[:500]) + "…"
	}
	return s
}
