package updater

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/updatereq"
)

func TestConsoleSettingsOfTheUpdater(t *testing.T) {
	load := func(env map[string]string) Config {
		c, err := LoadConfig(func(k string) string { return env[k] })
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	night, broken := "sun 02:00-03:00", "someday"
	set := serversettings.Stored{UpdaterInterval: "30m", UpdaterMaintenanceWindow: &night}
	var serr error
	r := &Runner{Cfg: load(map[string]string{"OPENLOG_UPDATER_INTERVAL": "1h"}), Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Settings: func(context.Context) (serversettings.Stored, error) { return set, serr }}
	ctx := context.Background()
	r.applySettings(ctx, 0)
	if r.Cfg.Interval != 30*time.Minute || len(r.Cfg.MaintenanceWindows) != 1 {
		t.Fatalf("not applied: %s %v", r.Cfg.Interval, r.Cfg.MaintenanceWindows)
	}
	// A value that cannot be read must not open the window.
	set.UpdaterMaintenanceWindow = &broken
	r.applySettings(ctx, 0)
	serr = errors.New("down")
	r.applySettings(ctx, 0)
	if len(r.Cfg.MaintenanceWindows) != 1 {
		t.Fatal("the window was lost")
	}
	serr, set = nil, serversettings.Stored{}
	r.applySettings(ctx, 0)
	if r.Cfg.Interval != DefaultInterval || len(r.Cfg.MaintenanceWindows) != 0 {
		t.Fatalf("not back to the defaults: %s %v", r.Cfg.Interval, r.Cfg.MaintenanceWindows)
	}
	// The environment wins.
	set = serversettings.Stored{UpdaterInterval: "30m", UpdaterMaintenanceWindow: &night}
	r.Cfg = load(map[string]string{"OPENLOG_UPDATER_INTERVAL": "6h", "OPENLOG_UPDATER_MAINTENANCE_WINDOW": "mon-fri 01:00-02:00"})
	r.applySettings(ctx, 0)
	if r.Cfg.Interval != 6*time.Hour || !r.Cfg.IntervalFixed || !r.Cfg.WindowFixed {
		t.Fatalf("the environment was overridden: %+v", r.Cfg)
	}
	if spec := NewWindowStatus(r.Cfg.MaintenanceWindows, time.Now()).Spec; !strings.HasPrefix(spec, "mon") {
		t.Fatalf("window %q", spec)
	}
}

// An updater that starts while PostgreSQL is away does not know the window yet: it must not update, and it must once it knows.
func TestNoUpdateBeforeTheWindowIsKnown(t *testing.T) {
	f := newComposeFixture(t)
	err := errors.New("connection refused")
	f.runner.Settings = func(context.Context) (serversettings.Stored, error) { return serversettings.Stored{}, err }
	if rerr := f.runner.RunOnce(context.Background()); rerr == nil || f.store.st.State != StateError || len(f.docker.pulled) != 0 {
		t.Fatalf("%v, state %s, pulled %v", rerr, f.store.st.State, f.docker.pulled)
	}
	err = nil
	if rerr := f.runner.RunOnce(context.Background()); rerr != nil || f.store.st.State != StateSucceeded {
		t.Fatalf("%v, state %s", rerr, f.store.st.State)
	}
}

// Kubernetes: the request is answered, not left open.
func TestBackupRequestWithoutBackups(t *testing.T) {
	q := &updatereq.MemQueue{}
	ctx := context.Background()
	if err := q.Enqueue(ctx, &updatereq.Request{Action: updatereq.ActionBackup}, 0); err != nil {
		t.Fatal(err)
	}
	r := &Runner{Requests: q, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	req, _ := q.Claim(ctx)
	_ = r.HandleRequest(ctx, req)
	got, _ := q.LatestBackup(ctx)
	if got.State != updatereq.StateFailed || !strings.Contains(got.Message, "Docker Compose") {
		t.Fatalf("%+v", got)
	}
	if l, _ := q.Latest(ctx); l != nil {
		t.Fatalf("a backup is shown as an update request: %+v", l)
	}
}
