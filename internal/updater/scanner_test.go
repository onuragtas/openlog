package updater

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	scanRepo = "reg.test/openlog-scanner"
	scan090  = scanRepo + ":0.9.0"
	scan091  = scanRepo + "@sha256:5c091"
	scanName = "proj-openlog-scanner-1"
)

// withScanner adds the scanner of 0.9.0 to the installation and the scanner's image to the manifest of 0.9.1.
func withScanner(t *testing.T, image string) *composeFixture {
	t.Helper()
	f := newComposeFixture(t)
	for ref, v := range map[string]string{scan090: "0.9.0", scan091: "0.9.1", "own/scanner:1": "0.9.0", scanRepo + ":0.9.1": "0.9.1", scanRepo + ":0.9.2": "0.9.2"} {
		f.docker.addImage(ref, "sha256:"+safeName(ref), v)
	}
	f.docker.images[scanRepo+":0.9.1"].RepoDigests = []string{scan091}
	f.source.manifests["0.9.1"] = strings.Replace(f.source.manifests["0.9.1"], `"images":{`, `"images":{"openlog-scanner":"`+scan091+`",`, 1)
	var c Container
	roundTrip(map[string]any{"Id": "scan1", "Name": "/" + scanName, "Image": f.docker.images[image].ID,
		"Config": map[string]any{"Image": image, "Env": []string{"OPENLOG_SCANNER_INSTANCE=compose"},
			"Labels": map[string]string{labelProject: "proj", labelService: "openlog-scanner"}},
		"HostConfig": map[string]any{"Binds": []string{"proj_scanner-state:/var/lib/openlog-scanner:rw"}, "ReadonlyRootfs": true, "NetworkMode": "proj_scanner"}}, &c)
	f.docker.add(c, true)
	if err := os.WriteFile(f.envFile, []byte("OPENLOG_SECRETS_KEY=s3cret\nOPENLOG_SCANNER_IMAGE="+image+"\nOPENLOG_SCANNER_POLL_SECONDS=30\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *composeFixture) check(t *testing.T, state string) {
	t.Helper()
	if err := f.runner.RunOnce(t.Context()); err != nil || f.store.st.State != state {
		t.Fatalf("%v %+v", err, f.store.st)
	}
}

func (f *composeFixture) followers() string {
	for _, s := range f.store.st.Steps {
		if s.Name == "followers" {
			return s.Status
		}
	}
	return ""
}

func (f *composeFixture) wantScanner(t *testing.T, updated bool) {
	t.Helper()
	c := f.docker.byName(scanName)
	if c == nil || !c.running || f.docker.byName(scanName+preUpdateSuffix) != nil {
		t.Fatalf("scanner %+v", c)
	}
	env, _ := os.ReadFile(f.envFile)
	inEnv := strings.Contains(string(env), "OPENLOG_SCANNER_IMAGE="+scan091+"\n")
	if got := c.c.Config["Image"] == scan091; got != updated || inEnv != updated || (c.c.ID == "scan1") == updated {
		t.Fatalf("updated: container %v, .env %v, want %v\n%s", got, inEnv, updated, env)
	}
}

func TestScannerFollowsOpenlog(t *testing.T) {
	f := withScanner(t, scan090)
	f.docker.imageList = []ImageSummary{
		{ID: f.docker.images[scan090].ID, RepoTags: []string{scan090}, Created: 900},
		{ID: "sha256:old", RepoTags: []string{scanRepo + ":0.8.0"}, Created: 800},
		{ID: "sha256:own", RepoTags: []string{"own/scanner:0.8.0"}, Created: 800},
	}
	f.check(t, StateSucceeded)
	f.wantScanner(t, true)
	if f.followers() != "ok" {
		t.Errorf("steps %+v", f.store.st.Steps)
	}
	if !slices.Equal(f.docker.removed, []string{"sha256:old"}) {
		t.Errorf("removed %v", f.docker.removed)
	}
	// The scanner gets its own new settings of .env and nobody else's secrets.
	env := toStrings(f.docker.byName(scanName).c.Config["Env"])
	if !slices.Equal(env, []string{"OPENLOG_SCANNER_INSTANCE=compose", "OPENLOG_SCANNER_POLL_SECONDS=30"}) {
		t.Errorf("env %v", env)
	}
	// Nothing is left to do.
	f.check(t, StateUpToDate)
	if slices.Contains(f.audit.actions, "updater.scanner_updated") {
		t.Errorf("audit %v", f.audit.actions)
	}
}

func TestScannerDoesNotUndoTheUpdate(t *testing.T) {
	noStart := func(f *composeFixture) *int {
		n := 0
		f.docker.startErr = func(c *Container) error {
			if strings.TrimPrefix(c.Name, "/") == scanName && c.ID != "scan1" {
				n++
				return errors.New("no such program")
			}
			return nil
		}
		return &n
	}
	t.Run("does not start", func(t *testing.T) {
		f := withScanner(t, scan090)
		n := noStart(f)
		f.check(t, StateSucceeded)
		f.wantScanner(t, false)
		f.check(t, StateUpToDate) // and it is not stopped again for the same image
		if f.wantScanner(t, false); *n != 1 {
			t.Errorf("tried %d times", *n)
		}
	})
	t.Run("pull fails, later it works", func(t *testing.T) {
		f := withScanner(t, scan090)
		img := f.docker.images[scan091]
		delete(f.docker.images, scan091)
		f.check(t, StateSucceeded)
		if f.wantScanner(t, false); f.followers() != "failed" {
			t.Errorf("steps %+v", f.store.st.Steps)
		}
		f.docker.images[scan091] = img
		f.check(t, StateUpToDate)
		f.wantScanner(t, true)
	})
}

func TestScannerStays(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T) *composeFixture{
		"own image": func(t *testing.T) *composeFixture { return withScanner(t, "own/scanner:1") },
		"release without a scanner": func(t *testing.T) *composeFixture {
			f := withScanner(t, scan090)
			f.source.manifests["0.9.1"] = manifestJSON("0.9.1", "stable", "0.9.0", img091)
			return f
		},
		"no digest": func(t *testing.T) *composeFixture {
			f := withScanner(t, scan090)
			f.source.manifests["0.9.1"] = strings.Replace(f.source.manifests["0.9.1"], scan091, scanRepo+":0.9.1", 1)
			return f
		},
		"same image under its tag": func(t *testing.T) *composeFixture { return withScanner(t, scanRepo+":0.9.1") },
		"newer":                    func(t *testing.T) *composeFixture { return withScanner(t, scanRepo+":0.9.2") },
	} {
		t.Run(name, func(t *testing.T) {
			f := prepare(t)
			f.check(t, StateSucceeded)
			f.wantScanner(t, false)
			f.check(t, StateUpToDate)
			f.wantScanner(t, false)
		})
	}
	t.Run("stopped", func(t *testing.T) {
		f := withScanner(t, scan090)
		f.docker.containers["scan1"].running = false
		f.check(t, StateSucceeded)
		if c := f.docker.containers["scan1"]; c == nil || c.running {
			t.Errorf("a stopped scanner was started: %+v", c)
		}
	})
}

// The updater that installed 0.9.1 did not know the scanner: the next check of the new one brings it along.
func TestScannerCatchesUp(t *testing.T) {
	setup := func(t *testing.T) *composeFixture {
		f := withScanner(t, scan090)
		app := f.docker.containers[f.oldID]
		app.c.Image, app.c.Config["Image"] = "sha256:img091", img091
		return f
	}
	t.Run("auto", func(t *testing.T) {
		f := setup(t)
		f.check(t, StateUpToDate)
		f.wantScanner(t, true)
		if !slices.Equal(f.audit.actions, []string{"updater.scanner_updated"}) {
			t.Errorf("audit %v", f.audit.actions)
		}
		if f.docker.containers[f.oldID] == nil {
			t.Error("openlog was recreated")
		}
	})
	t.Run("notify", func(t *testing.T) {
		f := setup(t)
		f.runner.Cfg.Mode = ModeNotify
		f.check(t, StateUpToDate)
		f.wantScanner(t, false)
	})
	t.Run("outside the window", func(t *testing.T) {
		f := setup(t)
		f.runner.Cfg.MaintenanceWindows, _ = ParseWindows("sun 02:00-03:00")
		f.runner.Now = func() time.Time { return time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC) }
		f.check(t, StateUpToDate)
		f.wantScanner(t, false)
	})
}

func TestScannerImageOfTheMirror(t *testing.T) {
	f := withScanner(t, scan090)
	const mirrored = "mirror.test/apm/openlog-scanner@sha256:5c091"
	f.docker.addImage("mirror.test/apm/openlog@sha256:091", "sha256:img091", "0.9.1")
	f.docker.addImage(mirrored, "sha256:mirrored", "0.9.1")
	f.engine.Cfg.ImageRepository, f.runner.Cfg.ImageRepository = "mirror.test/apm/openlog", "mirror.test/apm/openlog"
	f.check(t, StateSucceeded)
	if c := f.docker.byName(scanName); c.c.Config["Image"] != mirrored {
		t.Errorf("image %v", c.c.Config["Image"])
	}
}
