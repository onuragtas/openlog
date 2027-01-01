package backup

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/objstore"
)

// fakeRestorer "restores" by reading the dump.
type fakeRestorer struct {
	tables  map[string]int64
	err     error
	read    []string
	sizes   []int64
	cleaned int
}

func (f *fakeRestorer) TestRestore(_ context.Context, r io.Reader, size int64) (map[string]int64, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	f.read, f.sizes = append(f.read, string(b)), append(f.sizes, size)
	return f.tables, f.err
}
func (f *fakeRestorer) CleanTestRestore(context.Context) error { f.cleaned++; return nil }

type fakeSnapshots struct{ s Snapshot }

func (f fakeSnapshots) With(_ context.Context, fn func(Snapshot) error) error { return fn(f.s) }

func decrypted(t *testing.T, private, path string) []byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out bytes.Buffer
	if err := Decrypt(strings.NewReader(private), f, &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestEncryptedBackup(t *testing.T) {
	e := newEnv(t)
	private, public, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	install := t.TempDir()
	e.EnvFile = filepath.Join(install, ".env")
	if err := os.WriteFile(e.EnvFile, []byte("OPENLOG_SECRETS_KEY=topsecret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.Snapshots = fakeSnapshots{Snapshot{ID: "1", Tables: map[string]int64{"public.users": 3}}}
	e.Tick(e.ctx) // before: not encrypted, and without .env
	plain := e.store.s.LastFile
	e.set.Recipients = []string{public}
	e.set.S3 = config.BackupS3{URL: "https://s3.example.com/b/"}
	bucket := objstore.Local{Dir: t.TempDir()}
	e.Objects = func(config.BackupS3) objstore.Store { return bucket }
	e.now = e.now.Add(24 * time.Hour)
	e.Tick(e.ctx)

	s := e.store.s
	if s.LastFile != "daily-20270111T120000Z-0.1.157.dump.age" || !s.Encrypted || s.FilesError != "" || s.EncryptionProblem() != "" {
		t.Fatalf("%+v", s)
	}
	for _, name := range e.files(t) {
		if name == plain || name == StateFile {
			continue
		}
		b, _ := os.ReadFile(filepath.Join(e.Dir, name))
		for _, secret := range []string{"PGDMP", "topsecret", private} {
			if bytes.Contains(b, []byte(secret)) {
				t.Errorf("%s holds %q", name, secret)
			}
		}
	}
	if got := string(decrypted(t, private, filepath.Join(e.Dir, s.LastFile))); got != "PGDMP data" {
		t.Errorf("dump = %q", got)
	}
	files := strings.TrimSuffix(s.LastFile, ".dump.age") + ".files.age"
	tr, got := tar.NewReader(bytes.NewReader(decrypted(t, private, filepath.Join(e.Dir, files)))), map[string]string{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		got[h.Name] = string(b)
	}
	var m Manifest
	if err := json.Unmarshal([]byte(got["manifest.json"]), &m); err != nil || m.Dump != s.LastFile || m.Tables["public.users"] != 3 || m.DumpBytes != 10 {
		t.Errorf("manifest %v: %+v", err, m)
	}
	if got[".env"] != "OPENLOG_SECRETS_KEY=topsecret\n" {
		t.Errorf("files: %v", got)
	}
	for _, name := range []string{s.LastFile, files} {
		if r, _, err := bucket.Open(e.ctx, name); err != nil {
			t.Errorf("%s was not copied: %v", name, err)
		} else {
			r.Close()
		}
	}

	// Both files of a backup go together, and the unencrypted ones from before go too.
	for range 10 {
		e.now = e.now.Add(24 * time.Hour)
		e.Tick(e.ctx)
	}
	dumps, extras := 0, 0
	for _, f := range e.files(t) {
		switch {
		case strings.HasSuffix(f, ".dump.age"):
			dumps++
		case strings.HasSuffix(f, ".files.age"):
			extras++
		case strings.HasSuffix(f, ".dump"):
			t.Errorf("%s was kept", f)
		}
	}
	if dumps != 7 || extras != 7 {
		t.Errorf("%d dumps and %d second files", dumps, extras)
	}
}

func TestDecryptRefuses(t *testing.T) {
	private, public, _ := NewKey()
	other, _, _ := NewKey()
	path := filepath.Join(t.TempDir(), "x.age")
	if _, _, err := WriteDump(path, []string{public}, func(w io.Writer) error { _, err := w.Write([]byte("PGDMP data")); return err }); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	changed := bytes.Clone(b)
	changed[len(changed)-1] ^= 1
	for name, c := range map[string]struct {
		key  string
		file []byte
		want string
	}{
		"another key": {other, b, "another key"},
		"no key":      {"something", b, "AGE-SECRET-KEY-"},
		"changed":     {private, changed, "damaged"},
		"cut off":     {private, b[:len(b)-5], "damaged"},
	} {
		if err := Decrypt(strings.NewReader(c.key), bytes.NewReader(c.file), io.Discard); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A key that cannot be used must not lead to an unencrypted backup.
func TestNoBackupWithoutEncryptionWhenItIsOn(t *testing.T) {
	e := newEnv(t)
	e.set.Recipients = []string{"age1nonsense"}
	if _, err := e.RunNow(e.ctx); err == nil || e.d.n != 0 || len(e.files(t)) != 0 {
		t.Fatalf("%v, %d dumps, %v", err, e.d.n, e.files(t))
	}
}

func TestEncryptionProblems(t *testing.T) {
	e := newEnv(t)
	private, public, _ := NewKey()
	e.set.Recipients = []string{public}
	e.EnvFile = filepath.Join(t.TempDir(), ".env")
	e.Tick(e.ctx)
	if s := e.store.s; s.LastSuccessAt == nil || !strings.Contains(s.EncryptionProblem(), "without the settings") {
		t.Fatalf("%q", s.EncryptionProblem())
	}
	_ = os.WriteFile(filepath.Join(filepath.Dir(e.EnvFile), "key.txt"), []byte(KeyFile(private, public, e.now)), 0o600)
	e.now = e.now.Add(6 * time.Minute)
	e.Tick(e.ctx)
	if s := e.store.s; !strings.Contains(s.EncryptionProblem(), "key.txt") {
		t.Fatalf("a private key beside the backups was not noticed: %q", s.EncryptionProblem())
	}
}

func TestRestoreTest(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		e := newEnv(t)
		r := &fakeRestorer{tables: map[string]int64{"public.users": 3, "public.keys": 0}}
		e.Restorer, e.set.RestoreTest = r, true
		e.Snapshots = fakeSnapshots{Snapshot{Tables: map[string]int64{"public.users": 3, "public.keys": 0}}}
		if encrypted {
			_, public, _ := NewKey()
			e.set.Recipients = []string{public} // nobody here has the private key
		}
		e.Tick(e.ctx)
		if s := e.store.s; r.cleaned != 1 || len(r.read) != 1 || r.read[0] != "PGDMP data" || r.sizes[0] != 10 || s.TestLastSuccessAt == nil || s.TestTables != 2 || s.TestRows != 3 ||
			!s.TestCompared || s.TestFile != s.LastFile {
			t.Fatalf("encrypted %v: %+v %+v", encrypted, r, s)
		}
		for range 28 {
			e.now = e.now.Add(24 * time.Hour)
			e.Tick(e.ctx)
		}
		if len(r.read) != 5 {
			t.Errorf("encrypted %v: %d tests in 4 weeks", encrypted, len(r.read))
		}
		// A backup that loses rows is a good backup to pg_dump, and not to the test.
		r.tables = map[string]int64{"public.users": 2}
		if _, err := e.TestNow(e.ctx); err == nil || !strings.Contains(err.Error(), "public.keys is missing, public.users has 2 rows instead of 3") {
			t.Errorf("%v", err)
		}
		if p := e.store.s.RestoreProblem(e.now); !strings.Contains(p, "could not be restored") {
			t.Errorf("%q", p)
		}
		if e.store.s.Stale(e.now) != "" {
			t.Error("the backup itself was made")
		}
		r.tables = map[string]int64{"public.users": 3, "public.keys": 0}
		if msg, err := e.TestNow(e.ctx); err != nil || !strings.Contains(msg, "2 tables, 3 rows") || e.store.s.RestoreProblem(e.now) != "" {
			t.Errorf("%q %v", msg, err)
		}
		e.set.RestoreTest = false
		n := len(r.read)
		e.now = e.now.Add(30 * 24 * time.Hour)
		e.Tick(e.ctx)
		if len(r.read) != n || e.store.s.RestoreProblem(e.now) != "" {
			t.Error("switched off, and it still ran or is missed")
		}
	}
}

func TestRestoreTestNeedsSpace(t *testing.T) {
	e := newEnv(t)
	r := &fakeRestorer{tables: map[string]int64{"public.users": 1}}
	e.Restorer, e.set.RestoreTest = r, true
	e.Snapshots = fakeSnapshots{Snapshot{DatabaseBytes: 10 << 30}}
	e.FreeBytes = func(dir string) (uint64, error) {
		if dir == "/" {
			return 16 << 30, nil // 10 GB, half as much again, and 2 GB that stay free
		}
		return 1 << 40, nil
	}
	e.Tick(e.ctx)
	s := e.store.s
	if len(r.read) != 0 || s.LastSuccessAt == nil || !s.TestSkipped || s.RestoreProblem(e.now) != "" {
		t.Fatalf("%+v", s)
	}
	// It says so only when no test ran for two weeks.
	for range 16 {
		e.now = e.now.Add(24 * time.Hour)
		e.Tick(e.ctx)
	}
	if p := e.store.s.RestoreProblem(e.now); !strings.Contains(p, "No backup has been restored") || !strings.Contains(p, "MB needed") {
		t.Errorf("%q", p)
	}
}
