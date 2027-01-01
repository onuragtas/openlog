//go:build integration

// The restore test against a real Docker and PostgreSQL. It starts its own containers (olb4-restore-*) and removes them:
//
//	OPENLOG_TEST_DOCKER=1 go test -tags integration -count=1 -run RestoreWithDocker ./internal/updater
package updater

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/migrations"
)

type fileState struct {
	s  backup.State
	ok bool
}

func (m *fileState) Load(context.Context) (backup.State, bool, error) { return m.s, m.ok, nil }
func (m *fileState) Save(_ context.Context, s backup.State) error     { m.s, m.ok = s, true; return nil }

// versioned answers the version, which needs a running openlog otherwise.
type versioned struct{ *ComposeEngine }

func (versioned) Version(context.Context) (string, error) { return "0.0.1", nil }

func TestRestoreWithDocker(t *testing.T) {
	if os.Getenv("OPENLOG_TEST_DOCKER") == "" {
		t.Skip("OPENLOG_TEST_DOCKER is not set")
	}
	ctx, log := context.Background(), slog.New(slog.NewTextHandler(io.Discard, nil))
	docker := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %s: %v: %s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	const project = "olb4-restore"
	_ = exec.Command("docker", "rm", "-fv", project+"-postgres").Run()
	docker("run", "-d", "--name", project+"-postgres", "--label", labelProject+"="+project, "--label", labelService+"=postgres",
		"-e", "POSTGRES_USER=openlog", "-e", "POSTGRES_PASSWORD=x", "-e", "POSTGRES_DB=openlog", "-p", "127.0.0.1::5432", "postgres:16-alpine")
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-fv", project+"-postgres").Run() })

	dc, err := NewDockerClient(strings.TrimSpace(docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}")))
	if err != nil {
		t.Fatal(err)
	}
	e := &ComposeEngine{Docker: dc, Log: log, Poll: 500 * time.Millisecond,
		Cfg: Config{Project: project, PostgresService: "postgres", PGDumpUser: "openlog", PGDumpDatabase: "openlog"}}
	if err := e.waitPostgres(ctx, docker("inspect", "--format", "{{.Id}}", project+"-postgres")); err != nil {
		t.Fatal(err)
	}
	addr := strings.Split(docker("port", project+"-postgres", "5432"), "\n")[0]
	pool, err := postgres.Open(ctx, postgres.Options{DSN: "postgres://openlog@" + addr + "/openlog?sslmode=disable", Password: "x", MaxConns: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ms, err := postgres.LoadMigrations(migrations.PostgresFS(), "postgres")
	if err != nil {
		t.Fatal(err)
	}
	if err := postgres.Migrate(ctx, pool, ms, log); err != nil {
		t.Fatal(err)
	}
	exe := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exe(`INSERT INTO audit_log (action, details) SELECT 'x', jsonb_build_object('n', n, 'text', md5(n::text)) FROM generate_series(1, 20000) n`)
	exe(`CREATE SCHEMA "odd schema"; CREATE TABLE "odd schema"."a table" (x int); INSERT INTO "odd schema"."a table" VALUES (1), (2)`)

	_, public, _ := backup.NewKey()
	dir, state := t.TempDir(), &fileState{}
	env := filepath.Join(t.TempDir(), ".env")
	_ = os.WriteFile(env, []byte("A=b\n"), 0o600)
	set := serversettings.Backup{Enabled: true, At: "02:30", KeepDays: 7, RestoreTest: true}
	job := &backup.Job{Dir: dir, Dumper: versioned{e}, Store: state, Log: log, Restorer: e, TestDir: dir, EnvFile: env,
		Snapshots: backup.PGSnapshots{Pool: pool, Database: "openlog"}, Settings: func(context.Context) (serversettings.Backup, error) { return set, nil }}

	// Rows that arrive while the dump is made are in neither count.
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				_, _ = pool.Exec(ctx, `INSERT INTO audit_log (action) VALUES ('busy')`)
			}
		}
	}()
	defer close(stop)
	for _, keys := range [][]string{nil, {public}} {
		set.Recipients = keys
		msg, err := job.TestNow(ctx)
		if err != nil || !state.s.TestCompared || state.s.TestRows < 20000 || state.s.TestTables < 100 || state.s.Encrypted != (keys != nil) {
			t.Fatalf("%v: %q %v %+v", keys, msg, err, state.s)
		}
		t.Logf("%s in %d s", msg, state.s.TestSeconds)
		if left := docker("ps", "-aq", "--filter", "label="+labelRestoreTest+"="+project); left != "" {
			t.Errorf("containers left: %s", left)
		}
		time.Sleep(1100 * time.Millisecond) // file names have seconds
	}

	// A dump that is damaged, or that misses something, is found out.
	f, err := os.ReadFile(filepath.Join(dir, firstPlain(t, dir)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.TestRestore(ctx, strings.NewReader(string(f[:len(f)/2])), int64(len(f)/2)); err == nil || !strings.Contains(err.Error(), "pg_restore") {
		t.Errorf("half a dump: %v", err)
	}
	if _, err := e.TestRestore(ctx, strings.NewReader("PGDMP"), 100); err == nil {
		t.Error("a file shorter than it says was accepted")
	}
	if left := docker("ps", "-aq", "--filter", "label="+labelRestoreTest+"="+project); left != "" {
		t.Errorf("containers left: %s", left)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_database`).Scan(&n); err != nil || n != 4 {
		t.Errorf("%d databases on the live server, %v", n, err)
	}
}

func firstPlain(t *testing.T, dir string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, "daily-*.dump"))
	if len(m) == 0 {
		t.Fatal("no unencrypted backup")
	}
	return filepath.Base(m[0])
}
