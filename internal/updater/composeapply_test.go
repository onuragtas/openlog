package updater

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/onuragtas/openlog/internal/updatemsg"
	"github.com/onuragtas/openlog/internal/updatereq"
)

const (
	hostDir   = "/host/openlog-server"
	oldConfig = `x-openlog-compose-version: "0.9.0"
services:
  postgres: {image: "postgres:16"}
  clickhouse:
    image: "clickhouse:25.8"
    volumes: ["./clickhouse/a.xml:/etc/a.xml:ro", "clickhouse-data:/var/lib/clickhouse"]
  openlog:
    image: ${OPENLOG_IMAGE:-openlog:dev}
  openlog-updater:
    image: ${OPENLOG_UPDATER_IMAGE:-${OPENLOG_IMAGE:-openlog:dev}}
`
)

// applyFixture is an install-server.sh installation with ClickHouse, whose `docker compose up` is played by the test.
type applyFixture struct {
	*composeFixture
	dir string
	// ups are the services compose was run for, with the flags that matter; env is the environment of the last run.
	ups []string
	env map[string]string
	// unhealthy says whether a container that starts stays unhealthy.
	unhealthy func(c *Container) bool
}

func newApplyFixture(t *testing.T, bundle map[string]string) *applyFixture {
	t.Helper()
	files := map[string]string{"docker-compose.yml": oldConfig, ".env.example": "", "clickhouse/a.xml": "old"}
	for k, v := range bundle {
		files[k] = v
	}
	base, dir := bundleFixture(t, files, false)
	f := &applyFixture{composeFixture: base, dir: dir, unhealthy: func(*Container) bool { return false }}
	writeFiles(t, dir, map[string]string{"docker-compose.yml": oldConfig, "clickhouse/a.xml": "old"})
	f.docker.files = map[string]string{"/etc/a.xml": "old"}
	for ref, id := range map[string]string{"clickhouse:25.8": "sha256:ch", "postgres:16": "sha256:pg", DefaultComposeImage: "sha256:cli", "docker/other:1": "sha256:other"} {
		f.docker.addImage(ref, id, "")
	}
	f.docker.byName("proj-postgres-1").c.Image = "sha256:pg"
	f.docker.byName("proj-openlog-1").c.Config["Labels"].(map[string]any)[composeConfigHashLabel] = f.hash("openlog")
	asMap(f.docker.byName("proj-postgres-1").c.Config["Labels"])[composeConfigHashLabel] = f.hash("postgres")
	f.add("clickhouse", "sha256:ch", "clickhouse:25.8").c.State.Health = health(true)
	f.add(updaterService, "sha256:img090", img090)
	f.docker.byName("proj-openlog-updater-1").c.Mounts = []Mount{
		{Type: "bind", Source: "/var/run/docker.sock", Destination: "/var/run/docker.sock"}, {Type: "bind", Source: hostDir, Destination: dir}}
	f.engine.Hostname = "proj-openlog-updater-1"
	f.engine.Cfg.HealthTimeout = 150 * time.Millisecond
	f.engine.Cfg.SelfUpdate = SelfUpdateOff
	f.runner.SelfVersion = "0.9.1"
	f.docker.compose = f.up
	f.docker.onStart = func(id string) {
		f.docker.mu.Lock()
		defer f.docker.mu.Unlock()
		c := f.docker.containers[id]
		if s, _ := c.c.Config["Labels"].(map[string]any)[labelService].(string); s == "clickhouse" {
			c.c.State.Health = health(!f.unhealthy(&c.c))
		}
	}
	return f
}

func health(ok bool) *struct {
	Status string `json:"Status"`
} {
	return &struct {
		Status string `json:"Status"`
	}{map[bool]string{true: "healthy", false: "unhealthy"}[ok]}
}

// def is a service of the compose file on disk, and hash stands for compose's config hash of it.
func (f *applyFixture) def(service string) map[string]any {
	b, _ := os.ReadFile(filepath.Join(f.dir, "docker-compose.yml"))
	var m map[string]any
	_ = yaml.Unmarshal(b, &m)
	return asMap(asMap(m["services"])[service])
}

func (f *applyFixture) hash(service string) string {
	b, _ := json.Marshal(f.def(service))
	return fmt.Sprintf("%x", sha256.Sum256(b))[:12]
}

func (f *applyFixture) add(service, imageID, ref string) *fakeContainer {
	def := f.def(service)
	var mounts []Mount
	for _, v := range toStrings(def["volumes"]) {
		p := strings.Split(v, ":")
		if strings.HasPrefix(p[0], "./") {
			mounts = append(mounts, Mount{Type: "bind", Source: filepath.Join(hostDir, p[0]), Destination: p[1]})
		} else {
			mounts = append(mounts, Mount{Type: "volume", Name: "proj_" + p[0], Destination: p[1]})
		}
	}
	f.docker.nextID++
	var c Container
	roundTrip(map[string]any{"Id": fmt.Sprintf("%064x", 0xdef000+f.docker.nextID), "Name": "/proj-" + service + "-1", "Image": imageID,
		"Config": map[string]any{"Image": ref, "Labels": map[string]string{labelProject: "proj", labelService: service,
			composeConfigHashLabel: f.hash(service), labelWorkingDir: hostDir}},
		"HostConfig": map[string]any{"RestartPolicy": map[string]any{"Name": "unless-stopped"}, "Memory": def["mem_limit"], "Binds": def["volumes"]},
		"Mounts":     mounts, "State": map[string]any{"StartedAt": time.Now().UTC().Format(time.RFC3339Nano)}}, &c)
	f.docker.add(c, true)
	return f.docker.containers[c.ID]
}

// up is `docker compose up` for one service.
func (f *applyFixture) up(args, env []string) (int, string) {
	service := args[len(args)-1]
	f.env = envMap(env)
	noStart := slices.Contains(args, "--no-start")
	f.ups = append(f.ups, service+map[bool]string{true: " --no-start"}[noStart])
	def := f.def(service)
	if def == nil {
		return 1, "no such service: " + service
	}
	if def["ports"] != nil && strings.Contains(fmt.Sprint(def["ports"]), "taken") {
		return 1, "Error response from daemon: port is already allocated"
	}
	f.docker.mu.Lock()
	old := f.docker.byName("proj-" + service + "-1")
	ref, _ := interpolate(fmt.Sprint(def["image"]), func(k string) (string, bool) { return f.env[k], true })
	img := f.docker.images[ref]
	if img == nil {
		f.docker.mu.Unlock()
		return 1, "no such image: " + ref
	}
	if old != nil && asMap(old.c.Config["Labels"])[composeConfigHashLabel] == f.hash(service) {
		f.docker.mu.Unlock()
		return 0, "Running"
	}
	if old != nil {
		delete(f.docker.containers, old.c.ID)
	}
	c := f.add(service, img.ID, ref)
	c.running = !noStart
	id, hook := c.c.ID, f.docker.onStart
	f.docker.mu.Unlock()
	hook(id)
	return 0, "Started"
}

func (f *applyFixture) step(name string) StepRecord {
	for _, s := range f.store.st.Steps {
		if s.Name == name {
			return s
		}
	}
	return StepRecord{}
}

func (f *applyFixture) read(t *testing.T, name string) string {
	return readFile(t, filepath.Join(f.dir, filepath.FromSlash(name)))
}

func (f *applyFixture) noHelperLeft(t *testing.T) {
	t.Helper()
	for _, c := range f.docker.containers {
		if strings.Contains(c.c.Name, "updater-compose") {
			t.Errorf("helper %s left", c.c.Name)
		}
	}
	if _, err := os.Stat(f.engine.applyJournalPath()); err == nil {
		t.Error("journal left")
	}
}

func (f *applyFixture) memory(service string) any {
	return f.docker.byName("proj-" + service + "-1").c.HostConfig["Memory"]
}

var moreMemory = strings.Replace(oldConfig, `image: "clickhouse:25.8"`, "image: \"clickhouse:25.8\"\n    mem_limit: 2g", 1)

func TestComposeChangesAreAppliedWithTheUpdate(t *testing.T) {
	next := strings.Replace(moreMemory, `postgres: {image: "postgres:16"}`, `postgres: {image: "postgres:16", mem_limit: 1g}`, 1) +
		"  openlog-helper: {image: \"${OPENLOG_IMAGE:-openlog:dev}\"}\n  optional: {image: \"docker/other:1\", profiles: [more]}\n"
	next = strings.Replace(next, "openlog:\n    image: ${OPENLOG_IMAGE:-openlog:dev}\n", "openlog:\n    image: ${OPENLOG_IMAGE:-openlog:dev}\n    mem_limit: 3g\n", 1)
	f := newApplyFixture(t, map[string]string{"docker-compose.yml": next})
	f.check(t, StateSucceeded)
	if want := []string{"postgres", "clickhouse", "openlog-helper", "openlog"}; !slices.Equal(f.ups, want) {
		t.Errorf("compose ran for %v, want %v", f.ups, want)
	}
	if s := f.step(updatemsg.StepComposeApply); s.Status != StepOK || s.Detail != "postgres, clickhouse, openlog-helper, openlog" {
		t.Errorf("step %+v", s)
	}
	if f.memory("clickhouse") != "2g" || f.memory("openlog") != "3g" || f.docker.byName("proj-openlog-helper-1") == nil || f.docker.byName("proj-optional-1") != nil {
		t.Error("definitions not applied")
	}
	// The images of openlog are the running ones, by digest, and nothing but the update's own image was fetched.
	if f.env["OPENLOG_IMAGE"] != img091 || f.docker.byName("proj-openlog-1").c.Config["Image"] != img091 || !slices.Equal(f.docker.pulled, []string{img091}) {
		t.Errorf("env %v pulled %v", f.env, f.docker.pulled)
	}
	if st := f.store.st; st.ComposeChanges != nil || len(st.Notices) != 0 || !slices.Contains(f.audit.actions, "updater.compose_applied") {
		t.Errorf("%+v %+v %v", st.ComposeChanges, st.Notices, f.audit.actions)
	}
	f.noHelperLeft(t)
	f.check(t, StateUpToDate)
	if len(f.ups) != 4 {
		t.Errorf("applied again: %v", f.ups)
	}
}

func TestComposeHelperHasNothingButWhatItNeeds(t *testing.T) {
	f := newApplyFixture(t, map[string]string{"docker-compose.yml": moreMemory})
	f.check(t, StateSucceeded)
	i := slices.IndexFunc(f.docker.created, func(c ContainerSpec) bool { return strings.Contains(c.Name, "updater-compose") })
	c := f.docker.created[i]
	if got := strings.Join(toStrings(c.Config["Cmd"]), " "); got != "compose --ansi never --progress plain -p proj -f /host/openlog-server/docker-compose.yml "+
		"--env-file /host/openlog-server/.env up --detach --no-deps --no-build --pull never --timeout 60 clickhouse" {
		t.Error(got)
	}
	if b := toStrings(c.HostConfig["Binds"]); !slices.Equal(b, []string{"/var/run/docker.sock:/var/run/docker.sock", hostDir + ":" + hostDir + ":ro"}) ||
		c.HostConfig["NetworkMode"] != "none" || c.HostConfig["Privileged"] != nil || c.Config["Image"] != DefaultComposeImage {
		t.Errorf("%+v", c)
	}
}

// A mounted file is applied by a restart of the same container.
func TestComposeFilesAreAppliedByARestart(t *testing.T) {
	f := newApplyFixture(t, map[string]string{"clickhouse/a.xml": "new"})
	before := *f.docker.byName("proj-clickhouse-1")
	f.check(t, StateSucceeded)
	after := f.docker.byName("proj-clickhouse-1")
	if after.c.ID != before.c.ID || after.c.State.StartedAt == before.c.State.StartedAt || len(f.ups) != 0 || f.store.st.ComposeChanges != nil {
		t.Errorf("before %+v after %+v, compose %v", before.c.State, after.c.State, f.ups)
	}
}

func TestABrokenComposeChangeIsUndone(t *testing.T) {
	port := strings.Replace(oldConfig, `image: "clickhouse:25.8"`, "image: \"clickhouse:25.8\"\n    ports: [\"taken:1\"]", 1)
	for name, tc := range map[string]struct {
		bundle map[string]string
		reason string
	}{
		"file":       {map[string]string{"clickhouse/a.xml": "broken"}, "clickhouse: not healthy within"},
		"definition": {map[string]string{"docker-compose.yml": strings.Replace(moreMemory, "2g", "1k", 1)}, "clickhouse: not healthy within"},
		"compose":    {map[string]string{"docker-compose.yml": port}, "port is already allocated"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newApplyFixture(t, tc.bundle)
			f.unhealthy = func(c *Container) bool {
				return c.HostConfig["Memory"] == "1k" || f.read(t, "clickhouse/a.xml") == "broken"
			}
			f.check(t, StateSucceeded) // the update itself is fine
			st := f.store.st
			if f.read(t, "docker-compose.yml") != oldConfig || f.read(t, "clickhouse/a.xml") != "old" || f.read(t, bundleVersionFile) != "0.9.0\n" {
				t.Error("the previous files are not back")
			}
			if c := f.docker.byName("proj-clickhouse-1"); c.c.State.Health.Status != "healthy" || c.c.HostConfig["Memory"] != nil || !c.running {
				t.Errorf("clickhouse %+v", c.c)
			}
			if s := f.step(updatemsg.StepComposeApply); s.Status != StepFailed || !strings.Contains(s.Detail, tc.reason) {
				t.Errorf("step %+v", s)
			}
			if len(st.Notices) != 1 || st.Notices[0].Code != updatemsg.ComposeApplyFailed || !strings.Contains(st.Notices[0].Params["reason"], tc.reason) ||
				st.Notices[0].Params["services"] != "clickhouse" || st.Notices[0].Params["directory"] != hostDir || !slices.Contains(f.audit.actions, "updater.compose_apply_failed") {
				t.Fatalf("notices %+v %v", st.Notices, f.audit.actions)
			}
			f.noHelperLeft(t)

			// Not tried again on schedule, but when a person asks.
			ups, started := len(f.ups), f.docker.byName("proj-clickhouse-1").c.State.StartedAt
			f.check(t, StateUpToDate)
			if len(f.ups) != ups || f.docker.byName("proj-clickhouse-1").c.State.StartedAt != started || len(f.store.st.Notices) != 1 {
				t.Fatalf("tried again: %v %+v", f.ups, f.store.st.Notices)
			}
			if name == "compose" {
				return
			}
			f.unhealthy = func(*Container) bool { return false }
			if _, err := f.runner.run(t.Context(), &updatereq.Request{Action: updatereq.ActionCheck}); err != nil {
				t.Fatal(err)
			}
			if f.store.st.ComposeChanges != nil || len(f.store.st.Notices) != 0 || f.read(t, bundleVersionFile) != "0.9.1\n" {
				t.Errorf("after a person's check: %+v %+v", f.store.st.ComposeChanges, f.store.st.Notices)
			}
		})
	}
}

// pendingFromBefore is an installation whose files were installed by an updater that did not apply them.
func pendingFromBefore(t *testing.T, compose string, services ...PendingService) *applyFixture {
	t.Helper()
	f := newApplyFixture(t, nil)
	f.source.channels["stable"] = []string{"0.9.0"}
	writeFiles(t, f.dir, map[string]string{"docker-compose.yml": compose, ".bundle-previous/docker-compose.yml": oldConfig, ".bundle-previous/.bundle-version": "0.8.9\n"})
	for i, p := range services {
		if c := f.docker.byName("proj-" + p.Service + "-1"); c != nil && p.Reason == "definition" {
			services[i].ConfigHash = asMap(c.c.Config["Labels"])[composeConfigHashLabel].(string)
		}
	}
	f.store.st = Status{ComposeChanges: &ComposeChanges{Version: "0.9.0", InstalledAt: time.Now().UTC(), Services: services}}
	f.store.found = true
	return f
}

var chDefinition = PendingService{Service: "clickhouse", Reason: "definition"}

func TestChangesPendingFromEarlierAreApplied(t *testing.T) {
	f := pendingFromBefore(t, moreMemory, chDefinition)
	f.check(t, StateUpToDate)
	if f.memory("clickhouse") != "2g" || f.store.st.ComposeChanges != nil || f.step(updatemsg.StepComposeApply).Status != StepOK {
		t.Errorf("%+v", f.store.st)
	}
}

// The updater that installed the files saw only the new file, not the variable it reads.
func TestAMountedFileWithANewVariable(t *testing.T) {
	f := pendingFromBefore(t, strings.Replace(moreMemory, "mem_limit: 2g", "environment: {LIMIT: \"1\"}", 1), PendingService{Service: "clickhouse", Reason: "files"})
	f.check(t, StateUpToDate)
	if !slices.Equal(f.ups, []string{"clickhouse"}) || f.store.st.ComposeChanges != nil {
		t.Errorf("compose %v, %+v", f.ups, f.store.st.ComposeChanges)
	}
}

// Without the image of compose, such a file must not be forgotten.
func TestAMountedFileThatHasToWait(t *testing.T) {
	f := pendingFromBefore(t, strings.Replace(moreMemory, "mem_limit: 2g", "environment: {LIMIT: \"1\"}", 1), PendingService{Service: "clickhouse", Reason: "files"})
	delete(f.docker.images, DefaultComposeImage)
	f.check(t, StateUpToDate)
	f.check(t, StateUpToDate)
	if n := f.store.st.Notices; len(n) != 1 || f.store.st.ComposeChanges.Services[0].Reason != "files" {
		t.Errorf("notices %+v, %+v", n, f.store.st.ComposeChanges)
	}
}

func TestPendingChangesWait(t *testing.T) {
	for name, set := range map[string]func(f *applyFixture){
		"notify": func(f *applyFixture) { f.runner.Cfg.Mode = ModeNotify },
		"window": func(f *applyFixture) {
			f.runner.Cfg.MaintenanceWindows, _ = ParseWindows("sat 02:00-03:00")
			f.runner.Now = func() time.Time { return time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC) }
		},
		"off":           func(f *applyFixture) { f.engine.Cfg.ComposeApply = ComposeApplyOff },
		"not installed": func(f *applyFixture) { _ = os.Remove(filepath.Join(f.dir, bundleVersionFile)) },
		"no image": func(f *applyFixture) {
			delete(f.docker.images, DefaultComposeImage)
			f.docker.pullErr = errors.New("no route to host")
		},
		"not ready": func(f *applyFixture) {
			f.engine.Health = func(context.Context, string) (string, bool, error) { return "0.9.0", false, nil }
		},
	} {
		t.Run(name, func(t *testing.T) {
			compose := strings.Replace(moreMemory, "mem_limit: 2g", "ports: [\"9363:9363\"]", 1)
			f := pendingFromBefore(t, compose, chDefinition)
			set(f)
			before := f.docker.byName("proj-clickhouse-1").c.ID
			f.check(t, StateUpToDate)
			if f.docker.byName("proj-clickhouse-1").c.ID != before || len(f.ups) != 0 || f.read(t, "docker-compose.yml") != compose || len(f.store.st.Steps) != 0 {
				t.Errorf("something was changed: %v %+v", f.ups, f.store.st.Steps)
			}
			if n := f.store.st.Notices; len(n) != 1 || n[0].Code != updatemsg.ComposeChangesPending {
				t.Errorf("notices %+v", n)
			}
			f.noHelperLeft(t)
		})
	}
}

// A limit is not something the notice can see; it must still not be forgotten before the window opens.
func TestAnInvisibleChangeIsNotForgotten(t *testing.T) {
	f := pendingFromBefore(t, moreMemory, chDefinition)
	f.runner.Cfg.Mode = ModeNotify
	f.check(t, StateUpToDate)
	if len(f.store.st.Notices) != 0 || f.store.st.ComposeChanges == nil {
		t.Fatalf("%+v %+v", f.store.st.Notices, f.store.st.ComposeChanges)
	}
	f.runner.Cfg.Mode = ModeAuto
	f.check(t, StateUpToDate)
	if f.memory("clickhouse") != "2g" {
		t.Error("not applied")
	}
}

func TestWhatIsNotApplied(t *testing.T) {
	compose := strings.Replace(moreMemory, "  openlog-updater:\n", "  openlog-updater:\n    ports: [\"1:1\"]\n", 1)
	f := pendingFromBefore(t, compose, chDefinition, PendingService{Service: updaterService, Reason: "definition"}, PendingService{Service: "gone", Reason: "definition"})
	f.docker.byName("proj-clickhouse-1").running = false // somebody stopped it
	f.check(t, StateUpToDate)
	if !slices.Equal(f.ups, []string{"clickhouse --no-start"}) || f.docker.byName("proj-clickhouse-1").running {
		t.Errorf("compose %v", f.ups)
	}
	if n := f.store.st.Notices; len(n) != 1 || n[0].Params["services"] != updaterService {
		t.Errorf("notices %+v", n)
	}
	f.check(t, StateUpToDate)
	if len(f.ups) != 1 {
		t.Errorf("again: %v", f.ups)
	}
}

// With two releases since the start of a container, .bundle-previous already has the change that does not work.
func TestUndoingWhatThePreviousFilesDoNotKnow(t *testing.T) {
	broken := strings.Replace(moreMemory, "2g", "1k", 1)
	f := pendingFromBefore(t, broken, chDefinition)
	writeFiles(t, f.dir, map[string]string{".bundle-previous/docker-compose.yml": broken, "clickhouse/a.xml": "broken", ".bundle-previous/clickhouse/a.xml": "broken"})
	f.unhealthy = func(c *Container) bool {
		return c.HostConfig["Memory"] == "1k" || f.read(t, "clickhouse/a.xml") == "broken"
	}
	f.check(t, StateUpToDate)
	c := f.docker.byName("proj-clickhouse-1")
	if c.c.HostConfig["Memory"] != nil || c.c.State.Health.Status != "healthy" || f.read(t, "clickhouse/a.xml") != "old" {
		t.Errorf("%+v %q", c.c, f.read(t, "clickhouse/a.xml"))
	}
	if r := f.store.st.ComposeChanges.Error; strings.Contains(r, "going back failed") {
		t.Error(r)
	}
}

func TestInterruptedComposeChangesAreRecovered(t *testing.T) {
	interrupted := func(t *testing.T, attempts int) *applyFixture {
		f := pendingFromBefore(t, moreMemory, chDefinition)
		before, _ := f.engine.serviceContainers(t.Context(), "clickhouse")
		j := &applyJournal{Version: "0.9.0", Running: "0.9.0", Attempts: attempts, Services: f.store.st.ComposeChanges.Services,
			Touched: []string{"clickhouse"}, Before: map[string][]*Container{"clickhouse": before}}
		if err := f.engine.writeApplyJournal(j); err != nil {
			t.Fatal(err)
		}
		if fi, _ := os.Stat(f.engine.applyJournalPath()); fi.Mode().Perm() != 0o600 {
			t.Errorf("journal mode %v", fi.Mode())
		}
		// The old container is gone, the new one was never created, and the helper is still there.
		delete(f.docker.containers, before[0].ID)
		var h Container
		roundTrip(map[string]any{"Id": "h1", "Name": "/proj-updater-compose-1", "Config": map[string]any{"Labels": map[string]string{labelUpdater: "compose", labelHelperProject: "proj"}}}, &h)
		f.docker.add(h, true)
		f.store.st.Steps = []StepRecord{{Name: updatemsg.StepComposeApply, Status: StepRunning}}
		f.source.manifests["0.9.0"] = manifestJSON("0.9.0", "stable", "", img090)
		f.runner.SelfUpdate = true
		if err := f.engine.Recover(t.Context()); err != nil {
			t.Fatal(err)
		}
		f.check(t, StateUpToDate)
		if f.step(updatemsg.StepComposeApply).Status == StepRunning || f.runner.selfUpdateTarget == nil || f.runner.selfUpdateTarget.Image != img090 {
			t.Errorf("steps %+v, self-update %+v", f.store.st.Steps, f.runner.selfUpdateTarget)
		}
		f.noHelperLeft(t)
		return f
	}
	f := interrupted(t, 1)
	if f.memory("clickhouse") != "2g" || f.store.st.ComposeChanges != nil {
		t.Errorf("first: %+v", f.store.st.ComposeChanges)
	}
	f = interrupted(t, 2)
	if f.memory("clickhouse") != nil || f.read(t, "docker-compose.yml") != oldConfig || len(f.store.st.Notices) != 1 || f.store.st.Notices[0].Params["reason"] != "interrupted twice" {
		t.Errorf("second: %+v", f.store.st.Notices)
	}
}

func TestTheNameOfAnInterruptedRecreateIsCompleted(t *testing.T) {
	f := newApplyFixture(t, nil)
	c := f.docker.byName("proj-clickhouse-1")
	c.c.Name = "/0123456789ab_proj-clickhouse-1"
	if err := f.engine.properNames(t.Context(), "clickhouse"); err != nil || f.docker.byName("proj-clickhouse-1") != c {
		t.Errorf("%v %s", err, c.c.Name)
	}
}

func TestOnlyImagesOfOthersArePulled(t *testing.T) {
	for image, want := range map[string]bool{"clickhouse:26.1": true, "reg.test/openlog-new:0.9.0": false, "openlog:0.9.0": false} {
		f := pendingFromBefore(t, strings.Replace(oldConfig, "clickhouse:25.8", image, 1), chDefinition)
		f.docker.images[image] = nil
		f.check(t, StateUpToDate)
		// The fake registry has none of them: what is asked for shows in the detail.
		cc := f.store.st.ComposeChanges
		if cc == nil || cc.Error != "" || len(f.ups) != 0 {
			t.Errorf("%s: %+v, compose %v", image, cc, f.ups)
		}
		svc, _ := f.engine.composeService("clickhouse")
		h, err := f.engine.newComposeHelper(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := f.engine.ensureServiceImage(t.Context(), h, "clickhouse", svc); err == nil || strings.Contains(err.Error(), "manifest unknown") != want {
			t.Errorf("%s: %v, pulled %v", image, err, want)
		}
	}
}
