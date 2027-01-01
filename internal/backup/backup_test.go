package backup

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/objstore"
	"github.com/onuragtas/openlog/internal/serversettings"
)

type fakeDumper struct {
	body    string
	err     error
	version string
	verErr  error
	n       int
}

func (f *fakeDumper) Dump(_ context.Context, w io.Writer, _ string) error {
	f.n++
	_, _ = io.WriteString(w, f.body)
	return f.err
}
func (f *fakeDumper) Version(context.Context) (string, error) { return f.version, f.verErr }

type memStore struct {
	s  State
	ok bool
}

func (m *memStore) Load(context.Context) (State, bool, error) { return m.s, m.ok, nil }
func (m *memStore) Save(_ context.Context, s State) error     { m.s, m.ok = s, true; return nil }

type failingStore struct{ objstore.Local }

func (failingStore) Put(context.Context, string, io.ReadSeeker, int64) error {
	return errors.New("s3 put: HTTP 403: AccessDenied")
}

type env struct {
	*Job
	d     *fakeDumper
	store *memStore
	set   serversettings.Backup
	now   time.Time
	ctx   context.Context
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{d: &fakeDumper{body: "PGDMP data", version: "0.1.157"}, store: &memStore{}, ctx: context.Background(),
		set: serversettings.Backup{Enabled: true, At: "02:30", KeepDays: 7}, now: time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)}
	e.Job = &Job{Dir: t.TempDir(), Dumper: e.d, Store: e.store, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now: func() time.Time { return e.now }, FreeBytes: func(string) (uint64, error) { return 1 << 40, nil },
		Settings: func(context.Context) (serversettings.Backup, error) { return e.set, nil }}
	return e
}

func (e *env) files(t *testing.T) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(e.Dir, "*"))
	for i := range m {
		m[i] = filepath.Base(m[i])
	}
	return m
}

func TestScheduleAndRetention(t *testing.T) {
	e := newEnv(t)
	// Backups made before an update, and anything else, are not this job's to delete.
	for _, f := range []string{"openlog-20200101T000000Z-0.1.0.dump", "daily-notes.dump"} {
		_ = os.WriteFile(filepath.Join(e.Dir, f), []byte("x"), 0o600)
	}
	e.Tick(e.ctx) // the first one is made at once
	e.now = e.now.Add(time.Minute)
	e.Tick(e.ctx)
	if e.d.n != 1 || e.store.s.LastFile != "daily-20270110T120000Z-0.1.157.dump" || e.store.s.SizeBytes != 10 {
		t.Fatalf("%d dumps, %+v", e.d.n, e.store.s)
	}
	if fi, _ := os.Stat(filepath.Join(e.Dir, e.store.s.LastFile)); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode())
	}
	for range 24 * 20 { // 20 days, every hour
		e.now = e.now.Add(time.Hour)
		e.Tick(e.ctx)
	}
	if e.d.n != 21 {
		t.Errorf("%d backups in 20 days", e.d.n)
	}
	daily := 0
	for _, f := range e.files(t) {
		if strings.HasPrefix(f, "daily-2") {
			daily++
		}
	}
	if fs := strings.Join(e.files(t), " "); daily != 7 || !strings.Contains(fs, "openlog-20200101T000000Z-0.1.0.dump") || !strings.Contains(fs, "daily-notes.dump") {
		t.Errorf("%d daily backups left: %s", daily, fs)
	}
	e.set.Enabled = false
	e.now = e.now.Add(24 * time.Hour)
	e.Tick(e.ctx)
	if e.d.n != 21 || e.store.s.Enabled || e.store.s.Stale(e.now.Add(1000*time.Hour)) != "" {
		t.Errorf("switched off: %d dumps, %+v", e.d.n, e.store.s)
	}
	// On request it still runs.
	if msg, err := e.RunNow(e.ctx); err != nil || !strings.Contains(msg, "daily-") || e.d.n != 22 {
		t.Errorf("%q %v", msg, err)
	}
}

func TestFailedBackup(t *testing.T) {
	e := newEnv(t)
	e.Tick(e.ctx)
	good := e.store.s.LastFile
	e.now = e.now.Add(24 * time.Hour)
	for name, prepare := range map[string]func(){
		"pg_dump exited": func() { e.d.err = errors.New("pg_dump exited 1") },
		"no archive":     func() { e.d.err, e.d.body = nil, "error: something" },
		"enough space":   func() { e.d.body = "PGDMP data"; e.FreeBytes = func(string) (uint64, error) { return 1 << 20, nil } },
	} {
		prepare()
		if _, err := e.RunNow(e.ctx); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
		e.d.err, e.d.body, e.FreeBytes = nil, "PGDMP data", func(string) (uint64, error) { return 1 << 40, nil }
	}
	if fs := e.files(t); len(fs) != 1 || fs[0] != good || e.store.s.LastFile != good || e.store.s.Error == "" {
		t.Fatalf("files %v, state %+v", fs, e.store.s)
	}
	n := e.d.n
	e.now = e.now.Add(30 * time.Minute)
	e.Tick(e.ctx)
	if e.d.n != n {
		t.Error("tried again too early")
	}
	e.now = e.now.Add(31 * time.Minute)
	e.Tick(e.ctx)
	if e.d.n != n+1 || e.store.s.Error != "" {
		t.Errorf("not tried again after an hour: %+v", e.store.s)
	}
}

func TestStale(t *testing.T) {
	e := newEnv(t)
	e.d.verErr = errors.New("connection refused")
	e.Tick(e.ctx)
	if e.d.n != 0 {
		t.Fatal("an installation that still starts was backed up")
	}
	e.d.err = errors.New("no running \"postgres\" container")
	e.now = e.now.Add(time.Hour)
	e.Tick(e.ctx)
	if m := e.store.s.Stale(e.now); m != "" {
		t.Fatalf("too early: %s", m)
	}
	if m := e.store.s.Stale(e.now.Add(MaxAge)); !strings.Contains(m, "never") || !strings.Contains(m, "postgres") {
		t.Fatalf("never backed up: %q", m)
	}
	e.d.err, e.d.verErr = nil, nil
	if _, err := e.RunNow(e.ctx); err != nil {
		t.Fatal(err)
	}
	if m := e.store.s.Stale(e.now.Add(MaxAge - time.Minute)); m != "" {
		t.Fatalf("not old yet: %s", m)
	}
	if m := e.store.s.Stale(e.now.Add(MaxAge + time.Minute)); m == "" {
		t.Fatal("an old backup was not noticed")
	}
}

func TestCopyOutsideTheServer(t *testing.T) {
	e := newEnv(t)
	bucket := objstore.Local{Dir: t.TempDir()}
	var target config.BackupS3
	e.set.S3 = config.BackupS3{URL: "https://s3.example.com/b/", AccessKeyID: "id", SecretAccessKey: "secret"}
	e.Objects = func(t config.BackupS3) objstore.Store { target = t; return bucket }
	e.Tick(e.ctx)
	if _, _, err := bucket.Open(e.ctx, e.store.s.LastFile); err != nil || target != e.set.S3 || e.store.s.CopyLastSuccessAt == nil {
		t.Fatalf("not copied: %v %+v", err, e.store.s)
	}
	// The local backup works and the copy does not: still a problem, after the same time.
	e.Objects = func(config.BackupS3) objstore.Store { return failingStore{} }
	for range 3 {
		e.now = e.now.Add(24 * time.Hour)
		e.Tick(e.ctx)
	}
	if s := e.store.s; s.Error != "" || !strings.Contains(s.CopyError, "AccessDenied") || !strings.Contains(s.Stale(e.now), "copy to S3") {
		t.Fatalf("%+v: %q", s, s.Stale(e.now))
	}
	e.set.S3Err = errors.New("unknown key")
	if _, err := e.RunNow(e.ctx); err == nil || !strings.Contains(err.Error(), "OPENLOG_SECRETS_KEY") {
		t.Fatalf("%v", err)
	}
}
