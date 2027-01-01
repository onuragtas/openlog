// Package backup makes the scheduled PostgreSQL backups of a Docker Compose installation (D-168). openlog-updater runs it, because it can
// already run pg_dump in the postgres container and has the backup directory mounted. It is independent of updates: it also runs with
// OPENLOG_UPDATER_MODE=notify or off, as long as the container runs.
//
// A backup holds the PostgreSQL database: users, organizations, keys, rules, findings, dashboards. An encrypted one (crypt.go) holds .env in a
// second file, because without OPENLOG_SECRETS_KEY the passwords in the database cannot be read; an unencrypted one never does. Telemetry
// is in neither.
package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"filippo.io/age"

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

	// CanEncrypt says that this updater knows encryption. An older one would go on writing unencrypted backups.
	CanEncrypt bool `json:"can_encrypt,omitempty"`
	// Encrypted is the last file; FilesError says why .env is not beside it.
	Encrypted  bool   `json:"encrypted,omitempty"`
	FilesError string `json:"files_error,omitempty"`
	// KeyNearby is a file on the server that holds a private key.
	KeyNearby string `json:"key_nearby,omitempty"`

	// The weekly restore test (drill.go).
	TestEnabled       bool       `json:"test_enabled,omitempty"`
	TestSince         *time.Time `json:"test_since,omitempty"`
	TestLastAttemptAt *time.Time `json:"test_last_attempt_at,omitempty"`
	TestLastSuccessAt *time.Time `json:"test_last_success_at,omitempty"`
	TestFile          string     `json:"test_file,omitempty"`
	TestTables        int        `json:"test_tables,omitempty"`
	TestRows          int64      `json:"test_rows,omitempty"`
	// TestCompared: the rows were compared with those of the original, not only counted.
	TestCompared bool   `json:"test_compared,omitempty"`
	TestSeconds  int64  `json:"test_seconds,omitempty"`
	TestError    string `json:"test_error,omitempty"`
	// TestSkipped: the last test did not run, so TestError says nothing about the backup.
	TestSkipped bool `json:"test_skipped,omitempty"`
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
	// Dump writes a pg_dump custom-format archive to w, made from an exported snapshot ("" = its own).
	Dump(ctx context.Context, w io.Writer, snapshot string) error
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
	// Snapshots counts the rows a dump holds; nil = they are not known.
	Snapshots Snapshots
	// Restorer runs the restore test; nil = there is none.
	Restorer Restorer
	// TestDir is a directory on the disk the test uses (default "/": a container's own files are where Docker keeps them).
	TestDir string
	// EnvFile is the .env of the installation.
	EnvFile string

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
			if j.Restorer != nil {
				if err := j.Restorer.CleanTestRestore(ctx); err != nil {
					j.Log.Debug("cannot look for the rest of an interrupted restore test", "err", err)
				}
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
	if j.state.TestEnabled = j.state.Enabled && set.RestoreTest && j.Restorer != nil; !j.state.TestEnabled {
		j.state.TestSince = nil
	} else if j.state.TestSince == nil {
		j.state.TestSince = &now
	}
	if now.Sub(before.CheckedAt) >= 5*time.Minute {
		j.state.KeyNearby = ""
		if len(set.Recipients) > 0 {
			j.state.KeyNearby = privateKeyIn(j.Dir, envDir(j.EnvFile))
		}
	}
	if j.state.Enabled != before.Enabled || j.state.TestEnabled != before.TestEnabled || j.state.CopyConfigured != before.CopyConfigured || now.Sub(before.CheckedAt) >= 5*time.Minute {
		j.save(ctx)
	}
	return set, nil
}

func (j *Job) save(ctx context.Context) {
	j.state.CheckedAt, j.state.CanEncrypt = j.now(), true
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
	if _, err := j.run(ctx, set, testDue(j.state, set, j.now())); errors.Is(err, errNotReady) {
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
	return j.run(ctx, set, testDue(j.state, set, j.now()))
}

// TestNow makes a backup and restores it as a test, because somebody asked for it.
func (j *Job) TestNow(ctx context.Context) (string, error) {
	set, err := j.refresh(ctx)
	if err != nil {
		return "", fmt.Errorf("cannot read the backup settings: %w", err)
	}
	if j.Restorer == nil {
		return "", errors.New("a restore test is not possible here")
	}
	msg, err := j.run(ctx, set, true)
	if err != nil {
		return "", err
	}
	if j.state.TestError != "" {
		return "", errors.New(j.state.TestError)
	}
	return fmt.Sprintf("%s, restored as a test: %d tables, %d rows", msg, j.state.TestTables, j.state.TestRows), nil
}

func envDir(file string) string {
	if file == "" {
		return ""
	}
	return filepath.Dir(file)
}

// errNotReady: a new installation is still starting.
var errNotReady = errors.New("openlog does not answer yet")

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (j *Job) run(ctx context.Context, set serversettings.Backup, test bool) (string, error) {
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
	test = test && j.Restorer != nil
	base := filePrefix + started.Format(timeLayout) + "-" + unsafeChars.ReplaceAllString(version, "_")
	d, err := j.dump(ctx, base, set.Recipients, test)
	if err != nil {
		j.state.Error = clip(err.Error())
		j.save(ctx)
		return "", err
	}
	names := []string{d.name}
	j.state.Encrypted, j.state.FilesError = len(d.recipients) > 0, ""
	if j.state.Encrypted {
		m := Manifest{Version: version, CreatedAt: started, Dump: d.name, DumpBytes: d.plain, Tables: d.snap.Tables}
		if _, err := writeExtras(filepath.Join(j.Dir, base+filesSuffix), d.recipients, j.EnvFile, m); err != nil {
			j.state.FilesError = clip(err.Error())
			j.Log.Error("the backup is without .env", "err", err)
		} else {
			names = append(names, base+filesSuffix)
		}
	}
	j.state.LastSuccessAt, j.state.LastFile, j.state.SizeBytes, j.state.Error = &started, d.name, d.size, ""
	j.save(ctx)
	j.prune(set.KeepDays, started)
	msg := fmt.Sprintf("%s (%d bytes)", d.name, d.size)
	j.Log.Info("PostgreSQL backup written", "file", d.name, "bytes", d.size, "encrypted", j.state.Encrypted)
	var copyErr error
	if set.S3.URL != "" {
		for _, name := range names {
			if copyErr == nil {
				copyErr = j.copy(ctx, set, name)
			}
		}
		if copyErr != nil {
			j.state.CopyError = clip(copyErr.Error())
			copyErr = fmt.Errorf("the backup %s was written, the copy to S3 failed: %w", d.name, copyErr)
		} else {
			j.state.CopyLastSuccessAt, j.state.CopyError = &started, ""
			msg += ", copied to S3"
			j.Log.Info("PostgreSQL backup copied to S3", "file", d.name)
		}
		j.save(ctx)
	}
	// Last, because it takes the longest. Its result is its own: the backup was made.
	if test {
		if err := j.test(ctx, d.name, d.plain, d.snap, d.testKey); errors.Is(err, errNoSpace) {
			j.Log.Warn("no restore test", "err", err)
		} else if err != nil {
			j.Log.Error("the backup could not be restored as a test", "file", d.name, "err", err)
		}
	}
	if copyErr != nil {
		return "", copyErr
	}
	return msg, nil
}

// dumped is a backup that was written.
type dumped struct {
	name        string
	size, plain int64
	snap        Snapshot
	recipients  []age.Recipient // the owner's; empty = not encrypted
	testKey     *age.X25519Identity
}

func (j *Job) dump(ctx context.Context, base string, keys []string, test bool) (dumped, error) {
	d := dumped{name: base + ".dump"}
	var err error
	if d.recipients, err = recipientsOf(keys); err != nil {
		return d, err
	}
	to := d.recipients
	if len(to) > 0 {
		d.name += encryptedSuffix
		if test {
			if d.testKey, err = age.GenerateX25519Identity(); err != nil {
				return d, err
			}
			to = append(slices.Clone(to), d.testKey.Recipient())
		}
	}
	if err := os.MkdirAll(j.Dir, 0o750); err != nil {
		return d, err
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
		return d, fmt.Errorf("not enough space for a backup: %d MB free, %d MB needed", f>>20, need>>20)
	}
	dctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	write := func(s Snapshot) error {
		d.snap = s
		var err error
		d.size, d.plain, err = writeDump(filepath.Join(j.Dir, d.name), to, func(w io.Writer) error { return j.Dumper.Dump(dctx, w, s.ID) })
		return err
	}
	// Rows are counted for the test and for the manifest of an encrypted backup. Nobody would read them otherwise.
	if j.Snapshots != nil && (test || len(d.recipients) > 0) {
		return d, j.Snapshots.With(dctx, write)
	}
	return d, write(Snapshot{})
}

func (j *Job) copy(ctx context.Context, set serversettings.Backup, name string) error {
	if set.S3Err != nil {
		return errors.New("the stored secret key cannot be decrypted (OPENLOG_SECRETS_KEY changed?): enter it again")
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
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if fi.Size() > maxObjectBytes {
		return errors.New("the backup is larger than 5 GB, the limit of a single upload")
	}
	cctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	return open(set.S3).Put(cctx, name, f, fi.Size())
}

// prune deletes scheduled backups older than keepDays. The newest one always stays. Files of other names are never touched.
func (j *Job) prune(keepDays int, now time.Time) {
	byTime := map[string][]string{} // the files of one backup have the same time
	for _, pattern := range []string{"*.dump", "*.dump" + encryptedSuffix, "*" + filesSuffix} {
		files, _ := filepath.Glob(filepath.Join(j.Dir, filePrefix+pattern))
		for _, f := range files {
			stamp, _, _ := strings.Cut(strings.TrimPrefix(filepath.Base(f), filePrefix), "-")
			if _, err := time.Parse(timeLayout, stamp); err == nil {
				byTime[stamp] = append(byTime[stamp], f)
			}
		}
	}
	stamps := slices.Sorted(maps.Keys(byTime))
	for i, stamp := range stamps {
		at, _ := time.Parse(timeLayout, stamp)
		if i == len(stamps)-1 || now.Sub(at) < time.Duration(keepDays)*24*time.Hour {
			continue
		}
		for _, f := range byTime[stamp] {
			if err := os.Remove(f); err != nil {
				j.Log.Warn("cannot remove an old backup", "file", f, "err", err)
			}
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
