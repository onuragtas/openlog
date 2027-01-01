package updater

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/backup"
)

// The restore test of the backups (internal/backup, D-188): a second PostgreSQL container from the image of the running one, without a
// network, with half a processor and little memory. It shares nothing with the running server, neither the process nor the volume, so
// nothing that happens in it can reach the live database.

const (
	labelRestoreTest = "org.openlog.restore-test"
	restoreTestFile  = "openlog-restore-test.dump"
	// restoreTestLife ends the container's server even when the updater is gone.
	restoreTestLife   = "14400"
	restoreTestMemory = 512 << 20
)

// restoreTestStart gives the container the lowest priority for the disk before it starts the image's own entrypoint.
const restoreTestStart = `ionice -c 3 -p $$ 2>/dev/null
if command -v timeout >/dev/null 2>&1; then exec timeout ` + restoreTestLife + ` docker-entrypoint.sh "$@"; fi
exec docker-entrypoint.sh "$@"`

// The copy is thrown away, so it need not survive a power failure. That spares a slow disk most of the work.
var restoreTestCommand = []string{"postgres", "-c", "fsync=off", "-c", "synchronous_commit=off", "-c", "full_page_writes=off", "-c", "wal_level=minimal",
	"-c", "max_wal_senders=0", "-c", "max_wal_size=256MB", "-c", "shared_buffers=64MB", "-c", "maintenance_work_mem=64MB",
	"-c", "max_parallel_maintenance_workers=0", "-c", "max_parallel_workers_per_gather=0", "-c", "autovacuum=off"}

func (e *ComposeEngine) postgresContainer(ctx context.Context) (*ContainerSummary, error) {
	cs, err := e.Docker.ListContainers(ctx, map[string]string{labelProject: e.Cfg.Project, labelService: e.Cfg.PostgresService})
	if err != nil {
		return nil, err
	}
	for i := range cs {
		if cs[i].State == "running" {
			return &cs[i], nil
		}
	}
	return nil, fmt.Errorf("no running %q container in project %q", e.Cfg.PostgresService, e.Cfg.Project)
}

// CleanTestRestore implements backup.Restorer.
func (e *ComposeEngine) CleanTestRestore(ctx context.Context) error {
	cs, err := e.Docker.ListContainers(ctx, map[string]string{labelRestoreTest: e.Cfg.Project})
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range cs {
		errs = append(errs, e.Docker.RemoveContainerAndVolumes(ctx, c.ID))
	}
	return errors.Join(errs...)
}

// TestRestore implements backup.Restorer. The command is the one of docs/operations/upgrading.md.
func (e *ComposeEngine) TestRestore(ctx context.Context, dump io.Reader, size int64) (map[string]int64, error) {
	pg, err := e.postgresContainer(ctx)
	if err != nil {
		return nil, err
	}
	image := pg.ImageID
	if image == "" {
		image = pg.Image
	}
	if err := e.CleanTestRestore(ctx); err != nil {
		return nil, err
	}
	password := make([]byte, 16)
	_, _ = rand.Read(password)
	id, err := e.Docker.CreateContainer(ctx, ContainerSpec{
		Name: e.Cfg.Project + "-restore-test",
		Config: map[string]any{
			"Image": image, "Entrypoint": []string{"sh", "-c", restoreTestStart, "sh"}, "Cmd": restoreTestCommand,
			"Env":    []string{"POSTGRES_USER=" + e.Cfg.PGDumpUser, "POSTGRES_DB=" + e.Cfg.PGDumpDatabase, "POSTGRES_PASSWORD=" + hex.EncodeToString(password)},
			"Labels": map[string]string{labelRestoreTest: e.Cfg.Project},
		},
		HostConfig: map[string]any{"NetworkMode": "none", "Memory": restoreTestMemory, "MemorySwap": restoreTestMemory, "NanoCpus": 500_000_000,
			"CpuShares": 128, "PidsLimit": 200, "RestartPolicy": map[string]any{"Name": "no"}, "SecurityOpt": []string{"no-new-privileges"}},
	})
	if err != nil {
		return nil, fmt.Errorf("the container for the test: %w", err)
	}
	defer func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		if err := e.Docker.RemoveContainerAndVolumes(cctx, id); err != nil {
			e.Log.Warn("cannot remove the container of the restore test", "id", id, "err", err)
		}
	}()
	if err := e.Docker.PutFile(ctx, id, "/", restoreTestFile, size, dump); err != nil {
		return nil, fmt.Errorf("reading the backup: %w", err)
	}
	if err := e.Docker.StartContainer(ctx, id); err != nil {
		return nil, err
	}
	if err := e.waitPostgres(ctx, id); err != nil {
		return nil, err
	}
	if _, err := e.execIn(ctx, id, "pg_restore", "-U", e.Cfg.PGDumpUser, "-d", e.Cfg.PGDumpDatabase, "--exit-on-error", "/"+restoreTestFile); err != nil {
		return nil, err
	}
	out, err := e.execIn(ctx, id, "psql", "-U", e.Cfg.PGDumpUser, "-d", e.Cfg.PGDumpDatabase, "-qAt", "-F", " ", "-v", "ON_ERROR_STOP=1",
		"-c", "CREATE FUNCTION pg_temp.openlog_rows(t text) RETURNS bigint LANGUAGE plpgsql AS $$DECLARE n bigint; BEGIN EXECUTE 'SELECT count(*) FROM ONLY ' || t INTO n; RETURN n; END$$",
		"-c", "SELECT name, pg_temp.openlog_rows(quoted) FROM ("+backup.TablesSQL+") t (name, quoted)")
	if err != nil {
		return nil, err
	}
	tables := map[string]int64{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		i := strings.LastIndexByte(line, ' ')
		if i < 0 {
			continue
		}
		n, err := strconv.ParseInt(line[i+1:], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("counting the rows: %q", line)
		}
		tables[line[:i]] = n
	}
	return tables, nil
}

// waitPostgres waits for the server. The image's first start runs a server for its own setup, which does not listen on TCP.
func (e *ComposeEngine) waitPostgres(ctx context.Context, id string) error {
	poll := e.Poll
	if poll <= 0 {
		poll = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for {
		if _, err := e.execIn(ctx, id, "pg_isready", "-q", "-h", "127.0.0.1", "-U", e.Cfg.PGDumpUser); err == nil {
			return nil
		}
		if c, err := e.Docker.InspectContainer(ctx, id); err == nil && !c.State.Running {
			logs, _ := e.Docker.ContainerLogs(context.WithoutCancel(ctx), id, 5)
			return fmt.Errorf("the PostgreSQL of the test stopped: %s", strings.TrimSpace(logs))
		}
		select {
		case <-ctx.Done():
			return errors.New("the PostgreSQL of the test did not start in time")
		case <-time.After(poll):
		}
	}
}

func (e *ComposeEngine) execIn(ctx context.Context, id string, cmd ...string) (string, error) {
	var out bytes.Buffer
	code, stderr, err := e.Docker.Exec(ctx, id, cmd, &out)
	if err != nil {
		return "", fmt.Errorf("%s: %w", cmd[0], err)
	}
	if code != 0 {
		return "", fmt.Errorf("%s exited %d: %s", cmd[0], code, strings.TrimSpace(stderr))
	}
	return out.String(), nil
}
