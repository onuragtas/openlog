package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/onuragtas/openlog/internal/serversettings"
)

// The restore test (D-188): once a week the backup that was just made is restored into a database of its own and its rows are counted.
//
// An encrypted backup can only be opened with the owner's key, which the server does not have. So the backup that will be tested is
// encrypted for a second key too, which exists in the memory of this process only and is forgotten when the test is over. That is why a
// test always belongs to a new backup.

const (
	testEvery   = 7*24*time.Hour - 12*time.Hour // a backup a little earlier than a week ago must not move it by a day every week
	testTimeout = 3 * time.Hour
	// TestMaxAge is when the last good restore test is too old: two missed weeks.
	TestMaxAge = 15 * 24 * time.Hour
	// testReserve stays free on the disk while the copy exists.
	testReserve = 2 << 30
)

// Restorer restores a dump into a throw-away PostgreSQL server that has nothing to do with the running one.
type Restorer interface {
	// TestRestore reads size bytes of a dump, restores them and returns the rows of each table. Everything it made is gone afterwards.
	TestRestore(ctx context.Context, dump io.Reader, size int64) (map[string]int64, error)
	// CleanTestRestore removes what a test left behind that was interrupted.
	CleanTestRestore(ctx context.Context) error
}

// errNoSpace: the test did not run; that says nothing about the backup.
var errNoSpace = errors.New("not enough free space for a restore test")

func testDue(s State, set serversettings.Backup, now time.Time) bool {
	return set.RestoreTest && (s.TestLastSuccessAt == nil || now.Sub(*s.TestLastSuccessAt) >= testEvery)
}

// RestoreProblem says why it is not known that a backup can be restored, "" when it is (or the test is off).
func (s State) RestoreProblem(now time.Time) string {
	if !s.Enabled || !s.TestEnabled {
		return ""
	}
	last := s.TestLastSuccessAt
	if s.TestError != "" && !s.TestSkipped {
		return "The backup " + s.TestFile + " could not be restored in the weekly test: " + s.TestError
	}
	if last == nil {
		last = s.TestSince
	}
	if last == nil || now.Sub(*last) <= TestMaxAge {
		return ""
	}
	msg := "No backup has been restored as a test since " + last.UTC().Format("2006-01-02") + "."
	if s.TestError != "" {
		msg += " " + s.TestError
	}
	return msg
}

// EncryptionProblem says what makes the encrypted backups useless or worthless, "" when nothing does.
func (s State) EncryptionProblem() string {
	switch {
	case !s.Enabled || !s.Encrypted:
		return ""
	case s.KeyNearby != "":
		return "The private key of the backups is on the server, in the file " + s.KeyNearby + ". Whoever takes the backups from there has the key too: keep it somewhere else and delete the file."
	case s.FilesError != "":
		return "The last backup is without the settings of the server, and stored passwords cannot be decrypted without them: " + s.FilesError
	}
	return ""
}

func (j *Job) testSpace(snap Snapshot, plain int64) error {
	free, dir := j.FreeBytes, j.TestDir
	if free == nil {
		free = freeBytes
	}
	if dir == "" {
		dir = "/"
	}
	// Without a count the size of the database is guessed from the compressed dump.
	db := uint64(max(snap.DatabaseBytes, 8*plain))
	need := db + db/2 + uint64(plain) + testReserve
	if f, err := free(dir); err != nil {
		return fmt.Errorf("%w: %w", errNoSpace, err)
	} else if f < need {
		return fmt.Errorf("%w: %d MB free, %d MB needed", errNoSpace, f>>20, need>>20)
	}
	return nil
}

// test restores the file name and compares it with the snapshot it was made from.
func (j *Job) test(ctx context.Context, name string, plain int64, snap Snapshot, key *age.X25519Identity) error {
	started := j.now()
	j.state.TestLastAttemptAt, j.state.TestFile = &started, name
	tables, err := j.restoreCopy(ctx, name, plain, snap, key)
	if err == nil {
		err = compareTables(snap.Tables, tables)
	}
	j.state.TestError, j.state.TestSkipped = "", false
	if err != nil {
		j.state.TestError, j.state.TestSkipped = clip(err.Error()), errors.Is(err, errNoSpace)
		j.save(ctx)
		return err
	}
	j.state.TestLastSuccessAt, j.state.TestTables, j.state.TestRows = &started, len(tables), 0
	for _, n := range tables {
		j.state.TestRows += n
	}
	j.state.TestCompared = snap.Tables != nil
	j.state.TestSeconds = int64(j.now().Sub(started).Seconds())
	j.save(ctx)
	j.Log.Info("backup restored as a test", "file", name, "tables", j.state.TestTables, "rows", j.state.TestRows, "compared", j.state.TestCompared, "seconds", j.state.TestSeconds)
	return nil
}

func (j *Job) restoreCopy(ctx context.Context, name string, plain int64, snap Snapshot, key *age.X25519Identity) (map[string]int64, error) {
	if err := j.testSpace(snap, plain); err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(j.Dir, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var r io.Reader = f
	if key != nil {
		if r, err = age.Decrypt(f, key); err != nil {
			return nil, err
		}
	}
	tctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	return j.Restorer.TestRestore(tctx, r, plain)
}

// compareTables compares the rows of the copy with those of the original. want is nil when they could not be counted.
func compareTables(want, got map[string]int64) error {
	if len(got) == 0 {
		return errors.New("the restored database has no tables")
	}
	if want == nil {
		return nil
	}
	var wrong []string
	for t, n := range want {
		if m, ok := got[t]; !ok {
			wrong = append(wrong, t+" is missing")
		} else if m != n {
			wrong = append(wrong, fmt.Sprintf("%s has %d rows instead of %d", t, m, n))
		}
	}
	if len(wrong) == 0 {
		return nil
	}
	slices.Sort(wrong)
	more := ""
	if n := len(wrong) - 5; n > 0 {
		wrong, more = wrong[:5], fmt.Sprintf(" and %d more", n)
	}
	return errors.New("the restored database differs: " + strings.Join(wrong, ", ") + more)
}
