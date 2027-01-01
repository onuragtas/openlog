//go:build integration

package security

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/objstore"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

type refusing struct{ objstore.Local }

func (refusing) Put(context.Context, string, io.ReadSeeker, int64) error {
	return errors.New("s3 put: HTTP 403: AccessDenied")
}

func TestExportOfSecurityLogs(t *testing.T) {
	e := newSensorEnv(t)
	e.exec(`DELETE FROM system_state WHERE key = $1`, ExportStateKey)
	e.now = e.clock().Truncate(exportSlice).Add(exportDelay)
	at := e.clock().Add(-10 * time.Minute)
	// Not the whole day before, for every organization other tests left.
	e.must(postgres.PutSystemState(e.ctx, e.s.pool, ExportStateKey, ExportState{Until: e.clock().Add(-time.Hour).Truncate(exportSlice)}))
	e.log(at, "h1", "sshd", "Accepted publickey for alice from 192.0.2.7")
	e.log(at, "h1", "nginx", "GET /private?token=1")
	e.logs([]LogRecord{{At: at, HostID: "h1", HostName: "h1", Body: "type=USER_AUTH msg=audit(1)", Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/var/log/audit/audit.log"}},
		{At: at, HostID: "h1", HostName: "h1", Body: "app says audit.log", Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/srv/app/app.log"}}})
	e.sendAt("h1", sensorevent.KindProcess, map[string]any{"program": "/usr/bin/id"}, at, at)
	e.exec(`INSERT INTO audit_log (org_id, action, created_at) VALUES ($1, 'rule.disabled', $2)`, e.org, at)

	private, public, _ := backup.NewKey()
	dir := t.TempDir()
	set := serversettings.Backup{SecurityLogs: true, Recipients: []string{public}, S3: config.BackupS3{URL: "https://s3.example.com/b/"}}
	var to objstore.Store = refusing{}
	x := &Exporter{Store: e.s, DB: e.db, Log: quiet(), Now: e.clock, Settings: func(context.Context) (serversettings.Backup, error) { return set, nil },
		Objects: func(config.BackupS3) objstore.Store { return to }}
	state := func() (s ExportState) {
		e.must(e.s.pool.QueryRow(e.ctx, "SELECT value FROM system_state WHERE key = $1", ExportStateKey).Scan(&s))
		return s
	}
	if err := x.Once(e.ctx); err == nil || !strings.Contains(err.Error(), "AccessDenied") { // the quarters before have no records
		t.Fatal(err)
	}
	if s := state(); !strings.Contains(s.Error, "AccessDenied") || s.Problem(e.clock()) != "" {
		t.Fatalf("%+v", s)
	}
	e.advance(exportStale)
	if p := state().Problem(e.clock()); !strings.Contains(p, "AccessDenied") {
		t.Errorf("%q", p)
	}
	to = objstore.Local{Dir: dir}
	e.must(x.Once(e.ctx))
	if s := state(); s.Error != "" || s.LastSuccessAt == nil || !s.Until.Equal(e.clock().Add(-exportDelay).Truncate(exportSlice)) {
		t.Fatalf("%+v", s)
	}

	var text strings.Builder
	files, _ := filepath.Glob(filepath.Join(dir, "security-logs", e.org, "*", "*", "*", "*"))
	for _, f := range files {
		if !strings.HasSuffix(f, ".ndjson.gz.age") {
			t.Errorf("%s is not encrypted", f)
			continue
		}
		b, err := os.ReadFile(f)
		e.must(err)
		var plain bytes.Buffer
		e.must(backup.Decrypt(strings.NewReader(private), bytes.NewReader(b), &plain))
		gz, err := gzip.NewReader(&plain)
		e.must(err)
		_, err = io.Copy(&text, gz)
		e.must(err)
	}
	for _, want := range []string{"Accepted publickey for alice", "USER_AUTH", "/usr/bin/id", "rule.disabled"} {
		if strings.Count(text.String(), want) != 1 {
			t.Errorf("%q is in the copy %d times", want, strings.Count(text.String(), want))
		}
	}
	for _, not := range []string{"token=1", "app says"} {
		if strings.Contains(text.String(), not) {
			t.Errorf("%q is in the copy", not)
		}
	}
	// A quarter of an hour without anything makes no object.
	e.advance(exportSlice)
	e.must(x.Once(e.ctx))
	if again, _ := filepath.Glob(filepath.Join(dir, "security-logs", e.org, "*", "*", "*", "*")); len(again) != len(files) {
		t.Errorf("%d objects, %d before", len(again), len(files))
	}
}

func TestInstallationFindings(t *testing.T) {
	e := newEngineEnv(t)
	open := func(org string) int {
		return e.count(`SELECT count(*) FROM security_findings WHERE org_id = $1 AND scope = 'installation' AND status <> 'resolved'`, org)
	}
	failed := map[string]string{InstallationRestoreFailed: "pg_restore exited 1"}
	e.must(e.s.SyncInstallation(e.ctx, e.org, failed))
	e.must(e.s.SyncInstallation(e.ctx, e.org, failed))
	if n := open(e.org); n != 1 {
		t.Fatalf("%d findings", n)
	}
	e.must(e.s.SyncInstallation(e.ctx, e.org, map[string]string{InstallationRestoreFailed: "x", InstallationBackupExposed: "key.txt"}))
	if n := open(e.org); n != 2 {
		t.Fatalf("%d findings", n)
	}
	// Another organization is told from now on.
	var other string
	e.must(e.s.pool.QueryRow(e.ctx, `INSERT INTO organizations (name, tenant_id) VALUES ('Other', 'other-' || gen_random_uuid()) RETURNING id::text`).Scan(&other))
	e.must(e.s.SyncInstallation(e.ctx, other, failed))
	if a, b := open(e.org), open(other); a != 0 || b != 1 {
		t.Errorf("%d findings of the former, %d of the new one", a, b)
	}
	e.must(e.s.SyncInstallation(e.ctx, other, nil))
	if n := open(other); n != 0 {
		t.Errorf("%d findings left", n)
	}
}
