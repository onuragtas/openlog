package ebpfprofiler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
)

// packaged is a host with the .deb or .rpm of a component that may be taken over: the program at the top of the root, current pointing at the root, the
// unit in /usr/lib. The profiler's names are used, because the release archives of the other tests have them.
func packaged(t *testing.T) (*env, Component) {
	t.Helper()
	e, c := newEnv(t), Profiler
	e.cfg.Mode = config.EBPFProfilerModeUpdate
	for p, data := range map[string]string{filepath.Join(e.root, BinaryRel): "packaged", e.pkgUnitPath(): "[Unit]\nDescription=packaged\n"} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(e.root, filepath.Join(e.root, "current")); err != nil {
		t.Fatal(err)
	}
	e.component = c
	return e, c
}

func (e *env) running() string {
	e.t.Helper()
	b, err := os.ReadFile(filepath.Join(e.root, "current", BinaryRel))
	if err != nil {
		e.t.Fatal(err)
	}
	return string(b)
}

func TestApplyKeepsAPackageCurrent(t *testing.T) {
	skipUnsupported(t)
	e, _ := packaged(t)
	e.stage("1.1.0", "")
	if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied || st.Version != "1.1.0" {
		t.Fatalf("%+v", st)
	}
	if got := e.running(); got != "profiler binary 1.1.0" {
		t.Errorf("current runs %q", got)
	}
	// Enabling a unit that runs does nothing: without the restart the old program goes on.
	if !e.ran("systemctl --job-mode=ignore-dependencies restart " + UnitName) {
		t.Errorf("not restarted: %v", e.runLog)
	}
	// The unit of the version is used, not the package's, and the package's files are untouched.
	if b, _ := os.ReadFile(e.unitPath()); !strings.Contains(string(b), "1.1.0") {
		t.Errorf("unit %q", b)
	}
	if b, _ := os.ReadFile(e.pkgUnitPath()); !strings.Contains(string(b), "packaged") {
		t.Errorf("the package's unit was changed: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(e.root, BinaryRel)); string(b) != "packaged" {
		t.Errorf("the package's program was changed: %q", b)
	}
}

// Whatever goes wrong with the first version, the host ends with the sensor its package installed.
func TestApplyGoesBackToThePackage(t *testing.T) {
	skipUnsupported(t)
	for name, later := range map[string]bool{"does not start": false, "does not stay up": true} {
		t.Run(name, func(t *testing.T) {
			e, _ := packaged(t)
			e.stage("1.1.0", "")
			var st *Status
			if later {
				if st = e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied {
					t.Fatalf("%+v", st)
				}
				st = e.apply(ActionRollback, "")
			} else {
				e.failActive = "1.1.0"
				st = e.apply(ActionInstall, "1.1.0")
			}
			if st.Result != ResultRolledBack || st.Version != "" {
				t.Fatalf("%+v", st)
			}
			if got := e.running(); got != "packaged" {
				t.Errorf("current runs %q", got)
			}
			for _, p := range []string{e.unitPath(), filepath.Join(e.root, "versions"), filepath.Join(e.root, MarkerFile)} {
				if _, err := os.Lstat(p); !os.IsNotExist(err) {
					t.Errorf("%s is left: %v", p, err)
				}
			}
			if last := e.runLog[len(e.runLog)-2]; last != "systemctl --job-mode=ignore-dependencies restart "+UnitName {
				t.Errorf("the packaged version was not started: %v", e.runLog)
			}
		})
	}
}

func TestApplyRollsBackToTheVersionBefore(t *testing.T) {
	skipUnsupported(t)
	e := newEnv(t)
	for _, v := range []string{"1.0.0", "1.1.0"} {
		e.stage(v, "")
		if st := e.apply(ActionInstall, v); st.Result != ResultApplied {
			t.Fatalf("%+v", st)
		}
	}
	// The request is written by the unprivileged agent: it cannot choose the version.
	if st := e.apply(ActionRollback, "0.9.0"); st.Result != ResultRejected {
		t.Fatalf("%+v", st)
	}
	if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied {
		t.Fatalf("%+v", st)
	}
	e.stage("1.2.0", "")
	if st := e.apply(ActionInstall, "1.2.0"); st.Result != ResultApplied || st.Previous != "1.1.0" {
		t.Fatalf("%+v", st)
	}
	if st := e.apply(ActionRollback, "1.1.0"); st.Result != ResultRolledBack || st.Version != "1.1.0" {
		t.Fatalf("%+v", st)
	}
	if got := e.running(); got != "profiler binary 1.1.0" {
		t.Errorf("current runs %q", got)
	}
	if _, err := os.Stat(e.binPath("1.2.0")); !os.IsNotExist(err) {
		t.Errorf("the version that failed is still there: %v", err)
	}
}

func TestManagerModeUpdate(t *testing.T) {
	skipUnsupported(t)
	run := func(t *testing.T, e *env, c Component) bool {
		mf, sig, _ := e.release(t, "1.0.0", "linux")
		m := e.manager("linux", func(o *Options) {
			o.Component, o.OwnManifest = c, func() ([]byte, []byte, error) { return mf, sig, nil }
		})
		m.Evaluate(context.Background())
		_, ok := e.readRequest()
		return ok
	}
	t.Run("updates a package", func(t *testing.T) {
		e, c := packaged(t)
		if !run(t, e, c) {
			t.Fatalf("no request: %+v", e.readState())
		}
	})
	t.Run("installs nothing by itself", func(t *testing.T) {
		e := newEnv(t)
		e.cfg.Mode = config.EBPFProfilerModeUpdate
		if run(t, e, Profiler) {
			t.Fatal("it was installed on a host that has none")
		}
	})
	t.Run("leaves a package alone in mode manual", func(t *testing.T) {
		e, c := packaged(t)
		e.cfg.Mode = config.EBPFProfilerModeManual
		if run(t, e, c) {
			t.Fatal("the package was taken over")
		}
	})
	t.Run("does not install again what it went back from", func(t *testing.T) {
		e, c := packaged(t)
		writeState(t, e, State{RequestID: "00000000000000aa", Action: ActionRollback, Failed: "1.0.0", Phase: StateRolledBack, ChangedAt: e.now.Add(-48 * time.Hour)})
		if run(t, e, c) {
			t.Fatal("the version that failed is installed again")
		}
	})
}

// A version that crashes over and over is up whenever somebody happens to look.
func TestManagerVerifyNoticesACrashLoop(t *testing.T) {
	skipUnsupported(t)
	for restarts, want := range map[int]string{1: StateApplied, 7: StateRestarting} {
		e := newEnv(t)
		e.fakeInstall("1.1.0", "linux", true)
		e.unitActive = true
		writeStatus(t, e, Status{RequestID: "00000000000000cc", Result: ResultApplied, Target: "1.1.0", Version: "1.1.0", Previous: "1.0.0", At: e.now})
		writeState(t, e, State{RequestID: "00000000000000cc", Action: ActionInstall, Operation: OpUpgrade, Version: "1.1.0", Phase: StateConfirming, HealthAt: e.now})
		e.now = e.now.Add(time.Hour)
		m := e.manager("linux", func(o *Options) { o.UnitRestarts = func(context.Context) int { return restarts } })
		m.Evaluate(context.Background())
		if st := e.readState(); st.Phase != want {
			t.Errorf("%d restarts: %+v", restarts, st)
		}
	}
}

// The installer restarts the agent right after it installed a sensor. What was being downloaded then is no failure, which would wait for an hour, and
// nothing that blocks every later update.
func TestManagerStartsAgainAfterAnInterruptedDownload(t *testing.T) {
	skipUnsupported(t)
	install := func(e *env, c Component, ctx context.Context) {
		mf, sig, _ := e.release(t, "1.0.0", "linux")
		m := e.manager("linux", func(o *Options) {
			o.Component, o.OwnManifest = c, func() ([]byte, []byte, error) { return mf, sig, nil }
		})
		m.Startup()
		m.Evaluate(ctx)
	}
	t.Run("stopped", func(t *testing.T) {
		e, c := packaged(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		install(e, c, ctx)
		if st := e.readState(); st.Phase != "" {
			t.Fatalf("%+v", st)
		}
		install(e, c, context.Background())
		if _, ok := e.readRequest(); !ok {
			t.Errorf("not started again: %+v", e.readState())
		}
	})
	t.Run("killed", func(t *testing.T) {
		e, c := packaged(t)
		writeState(t, e, State{RequestID: "00000000000000aa", Action: ActionInstall, Version: "1.0.0", Phase: StateDownloading, ChangedAt: e.now.Add(-time.Minute)})
		install(e, c, context.Background())
		if _, ok := e.readRequest(); !ok {
			t.Errorf("not started again: %+v", e.readState())
		}
	})
}

func (e *env) write(p, data string) {
	e.t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o755); err != nil {
		e.t.Fatal(err)
	}
}

// What the host's owner switched off stays off: no update starts it again, and the report says why it is behind.
func TestManagerLeavesAStoppedServiceAlone(t *testing.T) {
	skipUnsupported(t)
	for _, c := range []struct {
		unit Unit
		want string // part of the detail; "" = updated
	}{
		{Unit{File: "enabled", Active: "active"}, ""},
		{Unit{File: "enabled", Active: "failed"}, ""},
		{Unit{File: "enabled", Active: "activating"}, ""},
		{Unit{File: "disabled", Active: "inactive"}, "is disabled"},
		{Unit{File: "disabled", Active: "active"}, ""}, // it does not start at boot, but nobody stopped it
		{Unit{File: "masked", Active: "inactive"}, "is masked"},
		{Unit{File: "enabled", Active: "inactive"}, "is stopped"},
	} {
		e, _ := packaged(t)
		e.unit = c.unit
		mf, sig, _ := e.release(t, "1.0.0", "linux")
		m := e.manager("linux", func(o *Options) { o.OwnManifest = func() ([]byte, []byte, error) { return mf, sig, nil } })
		m.Evaluate(context.Background())
		if _, ok := e.readRequest(); ok != (c.want == "") {
			t.Errorf("%+v: request %t", c.unit, ok)
		}
		if r := m.Report(); c.want != "" && (r.Status != StatusHeld || !strings.Contains(r.Detail, c.want)) {
			t.Errorf("%+v: %+v", c.unit, r)
		}
	}
}

// Between the health check and the installation the owner may have stopped it: that is no reason to go back, which would start it.
func TestManagerVerifyDoesNotStartAStoppedService(t *testing.T) {
	skipUnsupported(t)
	e := newEnv(t)
	e.fakeInstall("1.1.0", "linux", true)
	e.unit = Unit{File: "disabled", Active: "inactive"}
	writeStatus(t, e, Status{RequestID: "00000000000000cc", Result: ResultApplied, Target: "1.1.0", Version: "1.1.0", Previous: "1.0.0", At: e.now})
	writeState(t, e, State{RequestID: "00000000000000cc", Action: ActionInstall, Version: "1.1.0", Phase: StateConfirming, HealthAt: e.now})
	e.manager("linux", nil).Evaluate(context.Background())
	if st := e.readState(); st.Phase != StateApplied {
		t.Errorf("%+v", st)
	}
}

// A drop-in with its own ExecStart keeps the old program running under the new unit.
func TestManagerVerifyNoticesAnotherProgram(t *testing.T) {
	skipUnsupported(t)
	e := newEnv(t)
	e.fakeInstall("1.1.0", "linux", true)
	e.unitActive = true
	e.unit.Exe = filepath.Join(e.root, BinaryRel)
	writeStatus(t, e, Status{RequestID: "00000000000000cc", Result: ResultApplied, Target: "1.1.0", Version: "1.1.0", Previous: "1.0.0", At: e.now})
	writeState(t, e, State{RequestID: "00000000000000cc", Action: ActionInstall, Version: "1.1.0", Phase: StateConfirming, HealthAt: e.now})
	e.manager("linux", nil).Evaluate(context.Background())
	if st := e.readState(); st.Action != ActionRollback || !strings.Contains(st.Error, "ExecStart") {
		t.Errorf("%+v", st)
	}
}

func TestManagerKnowsTheVersionOfThePackage(t *testing.T) {
	skipUnsupported(t)
	for version, want := range map[string]bool{"0.9.0": true, "1.0.0": false, "1.1.0": false} {
		e, _ := packaged(t)
		e.write(filepath.Join(e.root, BinaryRel), "#!/bin/sh\necho openlog-ebpf-profiler "+version+" '(commit x, built y)'\n")
		mf, sig, _ := e.release(t, "1.0.0", "linux")
		m := e.manager("linux", func(o *Options) { o.OwnManifest = func() ([]byte, []byte, error) { return mf, sig, nil } })
		if r := m.Report(); r.CurrentVersion != version || r.Managed != ManagedPackage {
			t.Errorf("%+v", r)
		}
		m.Evaluate(context.Background())
		if _, ok := e.readRequest(); ok != want {
			t.Errorf("package %s: request %t", version, ok)
		}
	}
}

// Every try restarts the infra agent, so going back that did not work is no reason for another one.
func TestManagerDoesNotRepeatAFailedRollback(t *testing.T) {
	skipUnsupported(t)
	e, _ := packaged(t)
	writeState(t, e, State{RequestID: "00000000000000aa", Action: ActionRollback, Failed: "1.0.0", Phase: StateFailed, ChangedAt: e.now.Add(-48 * time.Hour)})
	mf, sig, _ := e.release(t, "1.0.0", "linux")
	e.manager("linux", func(o *Options) { o.OwnManifest = func() ([]byte, []byte, error) { return mf, sig, nil } }).Evaluate(context.Background())
	if _, ok := e.readRequest(); ok {
		t.Error("the version that failed is installed again")
	}
}

func TestApplyRespectsTheHost(t *testing.T) {
	skipUnsupported(t)
	t.Run("disabled", func(t *testing.T) {
		e, _ := packaged(t)
		e.disabled, e.stopped = true, true
		e.stage("1.1.0", "")
		if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultRejected || !strings.Contains(st.Error, "disabled") || e.running() != "packaged" {
			t.Fatalf("%+v", st)
		}
	})
	t.Run("masked", func(t *testing.T) {
		e, _ := packaged(t)
		if err := os.Symlink(os.DevNull, e.unitPath()); err != nil {
			t.Fatal(err)
		}
		e.stage("1.1.0", "")
		if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultRejected || !strings.Contains(st.Error, "masked") {
			t.Fatalf("%+v", st)
		}
	})
	t.Run("running, but not at boot", func(t *testing.T) {
		e, _ := packaged(t)
		e.disabled = true
		e.stage("1.1.0", "")
		if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied || e.ran("systemctl enable "+UnitName) {
			t.Fatalf("%+v %v", st, e.runLog)
		}
	})
	t.Run("a unit of its own", func(t *testing.T) {
		e, _ := packaged(t)
		e.write(e.unitPath(), "[Unit]\nDescription=by hand\n")
		e.stage("1.1.0", "")
		if st := e.apply(ActionInstall, "1.1.0"); st.Result == ResultApplied || !strings.Contains(st.Error, "made on this host") {
			t.Fatalf("%+v", st)
		}
	})
	t.Run("switched off after an update", func(t *testing.T) {
		e, _ := packaged(t)
		e.stage("1.1.0", "")
		if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied {
			t.Fatalf("%+v", st)
		}
		e.stopped, e.runLog = true, nil
		if st := e.apply(ActionUninstall, ""); st.Result != ResultUninstalled || e.running() != "packaged" {
			t.Fatalf("%+v", st)
		}
		for _, l := range e.runLog {
			if strings.Contains(l, "restart") || strings.HasPrefix(l, "systemctl enable") {
				t.Errorf("started: %v", e.runLog)
			}
		}
	})
}

// An agent before 0.1.179 wrote the unit, the service did not start, and the package was installed later. That file is nobody's decision.
func TestTheUnitOfAnEarlierReleaseIsReplaced(t *testing.T) {
	skipUnsupported(t)
	left, err := os.ReadFile("testdata/openlog-ebpf-profiler-0.1.89.service")
	if err != nil {
		t.Fatal(err)
	}
	e, _ := packaged(t)
	e.write(e.unitPath(), string(left))
	if !ownUnit(e.unitPath(), nil) {
		t.Fatal("not known")
	}
	e.stage("1.1.0", "")
	if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied || st.UnitSHA256 == "" {
		t.Fatalf("%+v", st)
	}
	e.write(e.unitPath(), string(left)+"# changed here\n")
	if ownUnit(e.unitPath(), nil) {
		t.Error("a changed one belongs to the host")
	}
}

// Copied there by hand, program and unit: there is no unit in /usr/lib to go back to.
func TestApplyGivesAHandMadeUnitBack(t *testing.T) {
	skipUnsupported(t)
	e, _ := packaged(t)
	if err := os.Remove(e.pkgUnitPath()); err != nil {
		t.Fatal(err)
	}
	e.write(e.unitPath(), "[Unit]\nDescription=by hand\n")
	e.stage("1.1.0", "")
	if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied {
		t.Fatalf("%+v", st)
	}
	if st := e.apply(ActionRollback, ""); st.Result != ResultRolledBack {
		t.Fatalf("%+v", st)
	}
	if b, _ := os.ReadFile(e.unitPath()); !strings.Contains(string(b), "by hand") {
		t.Errorf("unit %q", b)
	}
}

// The scripts of packages up to 0.1.177 do not know about the unit in /etc.
func TestApplyRemovesTheUnitOfARemovedPackage(t *testing.T) {
	skipUnsupported(t)
	e, _ := packaged(t)
	e.stage("1.1.0", "")
	if st := e.apply(ActionInstall, "1.1.0"); st.Result != ResultApplied || st.UnitSHA256 == "" {
		t.Fatalf("%+v", st)
	}
	again := func() {
		Apply(context.Background(), ApplyOptions{Sys: e.sys(), StateDir: e.state, StatusDir: e.infra, Config: e.cfg})
	}
	again()
	if _, err := os.Stat(e.unitPath()); err != nil {
		t.Fatalf("the unit of an installed profiler was deleted: %v", err)
	}
	if err := os.RemoveAll(e.root); err != nil {
		t.Fatal(err)
	}
	again()
	if _, err := os.Stat(e.unitPath()); !os.IsNotExist(err) {
		t.Errorf("the unit is left: %v", err)
	}
	e.write(e.unitPath(), "[Unit]\nDescription=by hand\n")
	again()
	if _, err := os.Stat(e.unitPath()); err != nil {
		t.Errorf("a unit made by hand was deleted: %v", err)
	}
}
