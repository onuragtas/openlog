package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	lib "github.com/onuragtas/openlog/libs/release"

	"github.com/onuragtas/openlog/internal/updatemsg"
)

// Compose changes of an installed bundle are applied by the updater (docs/operations/upgrading.md "Compose changes", D-196):
//
//   - a changed mounted file: the container is stopped and started, which resolves its file mounts again;
//   - a changed definition or a new default service: `docker compose up` for that service alone, in a one-off container of the Docker CLI
//     image that gets the Docker socket and the project directory (read-only) and nothing else.
//
// The journal .bundle-apply.json is written before the first change and holds what is needed to go back: the inspect data of the containers
// and the content of the mounted files they run with. It makes an interrupted run recoverable at the next start.
const (
	applyJournalFile = ".bundle-apply.json"
	// labelHelperProject is the compose project a helper works on. It is not the compose label: the helper is not part of the project.
	labelHelperProject = labelUpdater + ".project"
	helperStopSeconds  = 60
	maxRestarts        = 8
	maxKeptFile        = 1 << 20
)

// DefaultComposeImage is docker:28.5.2-cli (Compose 2.40.3): the digest of the index, which has linux/amd64 and linux/arm64. The 28 client
// also works with Docker Engines that a 29 client refuses.
const DefaultComposeImage = "docker.io/library/docker@sha256:625d9431a9f54c5a2bc90f24f0e1c3d55b1349fd857dd85035f98c2c9acbdd4d"

const updaterService = "openlog-updater"

// ComposeApplier is implemented by engines that apply the compose changes of an installed bundle (Compose).
type ComposeApplier interface {
	ApplyComposeChanges(ctx context.Context, st *Status, o ApplyOptions) (applied []string, err error)
}

// ApplyOptions say on which occasion compose changes are applied.
type ApplyOptions struct {
	// Running is the version openlog reports.
	Running string
	// AfterUpdate: right after an update, whose backup is fresh and whose steps show what happens even when nothing could be started.
	AfterUpdate bool
	// Retry: a person asked, so changes that failed before are tried again.
	Retry bool
	// Manifest fetches the signed manifest of the running release (nil: not listed in the index).
	Manifest func(context.Context) (*lib.Manifest, error)
	Save     func()
}

// applyJournal is .bundle-apply.json. It holds environments of containers, so its mode is 0600.
type applyJournal struct {
	Version   string           `json:"version"`
	Running   string           `json:"running"`
	StartedAt time.Time        `json:"started_at"`
	Attempts  int              `json:"attempts"`
	Services  []PendingService `json:"services"` // in the order they are applied
	Touched   []string         `json:"touched,omitempty"`
	Done      []string         `json:"done,omitempty"`
	// Before are the containers of every service as they were; a new service has none.
	Before map[string][]*Container `json:"before"`
	// Files is the content of mounted files that the containers run with, where .bundle-previous has another one.
	Files map[string][]byte `json:"files,omitempty"`
	// Pulled: the image with docker compose was downloaded for this, and goes afterwards.
	Pulled bool `json:"pulled,omitempty"`
	// Error is why the changes are undone. Finished: nothing is left to do but to tell the status document.
	Error    string `json:"error,omitempty"`
	Finished bool   `json:"finished,omitempty"`
}

func (e *ComposeEngine) applyJournalPath() string {
	return filepath.Join(e.Cfg.ComposeDir, applyJournalFile)
}

func (e *ComposeEngine) readApplyJournal() (*applyJournal, error) {
	if e.Cfg.ComposeDir == "" {
		return nil, nil
	}
	b, err := os.ReadFile(e.applyJournalPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var j applyJournal
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, fmt.Errorf("%s: %w", applyJournalFile, err)
	}
	return &j, nil
}

func (e *ComposeEngine) writeApplyJournal(j *applyJournal) error {
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return writeFileAtomic(e.applyJournalPath(), b, 0o600)
}

// composeApplies: the updater applies compose changes of this installation (install-server.sh, not switched off).
func (e *ComposeEngine) composeApplies() bool {
	if e.Cfg.ComposeApply != ComposeApplyAuto {
		return false
	}
	v, err := e.installedBundleVersion()
	return err == nil && v != ""
}

// hasWork: something is pending that the updater can apply, its own container apart.
func (c *ComposeChanges) hasWork() bool {
	return c != nil && slices.ContainsFunc(c.Services, func(p PendingService) bool { return p.Service != updaterService })
}

// ApplyComposeChanges implements ComposeApplier. An error before the first change leaves everything as it was, and the next check tries again.
// After a failed change the previous state is restored, and the changes are not tried again before the next release or o.Retry.
func (e *ComposeEngine) ApplyComposeChanges(ctx context.Context, st *Status, o ApplyOptions) ([]string, error) {
	if !e.composeApplies() || !st.ComposeChanges.hasWork() || (st.ComposeChanges.Error != "" && !o.Retry) {
		return nil, nil
	}
	started := false
	begin := func() {
		if !started {
			started = true
			st.Steps = slices.DeleteFunc(slices.Clone(st.Steps), func(s StepRecord) bool { return s.Name == updatemsg.StepComposeApply })
			st.beginStep(updatemsg.StepComposeApply, e.now())
			o.Save()
		}
	}
	if o.AfterUpdate || o.Retry {
		begin()
	}
	applied, detail, err := e.applyCompose(ctx, st, o, begin)
	if started {
		st.endStep(err, detail, e.now())
	}
	return applied, err
}

func (e *ComposeEngine) applyCompose(ctx context.Context, st *Status, o ApplyOptions, begin func()) (applied []string, detail string, err error) {
	if st.ComposeChanges.Error != "" {
		if err := e.stageAgain(ctx, st, o); err != nil {
			return nil, "", fmt.Errorf("compose files of %s: %w", o.Running, err)
		}
		if !st.ComposeChanges.hasWork() {
			return nil, "", nil
		}
	}
	// Nothing is attempted on an installation that is not well: afterwards nobody could tell what caused it.
	if err := e.checkOnce(ctx, o.Running, nil); err != nil {
		return nil, "", fmt.Errorf("nothing was changed, openlog is not ready: %w", err)
	}
	if _, err := os.Stat(filepath.Join(e.Cfg.ComposeDir, bundlePreviousDir, "docker-compose.yml")); err != nil {
		return nil, "", fmt.Errorf("nothing was changed, there are no previous compose files to go back to: %w", err)
	}
	cc := st.ComposeChanges
	j := &applyJournal{Version: cc.Version, Running: o.Running, StartedAt: e.now(), Attempts: 1, Before: map[string][]*Container{}}
	var details, blocked []string
	var keep []PendingService
	var h *composeHelper
	var helperErr error
	for _, p := range cc.Services {
		svc, inFile := e.composeService(p.Service)
		before, err := e.serviceContainers(ctx, p.Service)
		if err != nil {
			return nil, "", err
		}
		recorded := p
		if p.Reason == "files" && lacksEnv(svc, before) {
			p.Reason = "definition" // the new file may read a variable that only a new container has
		}
		switch {
		case p.Service == updaterService:
			keep = append(keep, p)
			details = append(details, updaterService+" is not recreated by itself")
			continue
		case !inFile:
			// Removed from the files: its container may be in use and is left alone.
			details = append(details, p.Service+" is no longer in the compose files and was left as it is")
			continue
		case p.Reason == "definition":
			if h == nil && helperErr == nil {
				h, helperErr = e.newComposeHelper(ctx)
			}
			err := helperErr
			if err == nil {
				err = e.ensureServiceImage(ctx, h, p.Service, svc)
			}
			if err != nil {
				keep = append(keep, recorded)
				blocked = append(blocked, p.Service+": "+err.Error())
				continue
			}
		}
		j.Before[p.Service] = before
		j.Services = append(j.Services, p)
	}
	defer e.dropHelperImage(ctx, h)
	var blockedErr error
	if len(blocked) > 0 {
		blockedErr = fmt.Errorf("not applied: %s", strings.Join(blocked, "; "))
	}
	if len(j.Services) > 0 {
		e.sortServices(j.Services)
		if !o.AfterUpdate && slices.ContainsFunc(j.Services, func(p PendingService) bool { return p.Service == e.Cfg.PostgresService }) {
			if st.BackupFile, err = e.backup(ctx, o.Running); err != nil {
				return nil, "", fmt.Errorf("nothing was changed, the backup failed: %w", err)
			}
		}
		j.Files, j.Pulled = e.runningFiles(ctx, j), h != nil && h.pulled
		if err := e.writeApplyJournal(j); err != nil {
			return nil, "", fmt.Errorf("nothing was changed: %w", err)
		}
		begin()
		e.Log.Info("applying compose changes", "version", j.Version, "services", pendingNames(j.Services))
		err := e.runApply(ctx, j, h)
		// The outcome is in the journal until the status document has it.
		j.Finished, j.Before, j.Files = true, nil, nil
		if werr := e.writeApplyJournal(j); werr != nil {
			e.Log.Error("cannot write the journal", "err", werr)
		}
		e.settleApply(ctx, st, j)
		o.Save()
		_ = os.Remove(e.applyJournalPath())
		if err != nil {
			return nil, "", err
		}
		applied = j.Done
		details = append([]string{strings.Join(applied, ", ")}, details...)
	}
	st.ComposeChanges = nil
	if len(keep) > 0 {
		cc.Services = keep
		st.ComposeChanges = cc
	}
	return applied, strings.Join(details, "; "), blockedErr
}

// lacksEnv: the service defines a variable that a container does not have. Updaters before D-196 did not report a changed environment.
func lacksEnv(def map[string]any, cs []*Container) bool {
	var names []string
	for k, v := range asMap(def["environment"]) {
		if v != nil { // without a value: passed from the shell, if it is set there
			names = append(names, k)
		}
	}
	for _, kv := range toStrings(def["environment"]) {
		k, _, ok := strings.Cut(kv, "=")
		if ok {
			names = append(names, k)
		}
	}
	for _, c := range cs {
		has := map[string]bool{}
		for _, kv := range toStrings(c.Config["Env"]) {
			k, _, _ := strings.Cut(kv, "=")
			has[k] = true
		}
		if slices.ContainsFunc(names, func(k string) bool { return !has[k] }) {
			return true
		}
	}
	return false
}

// stageAgain installs the compose files of the running release once more: a failed attempt put the previous ones back.
func (e *ComposeEngine) stageAgain(ctx context.Context, st *Status, o ApplyOptions) error {
	installed, err := e.installedBundleVersion()
	if err != nil {
		return err
	}
	if sameVersion(installed, o.Running) {
		st.ComposeChanges.Error = ""
		return nil
	}
	m, err := o.Manifest(ctx)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("the release is not in the index")
	}
	b, detail, err := e.prepareBundle(ctx, &Target{Version: m.ParsedVersion(), Manifest: m}, installed, e.presentServices(ctx))
	if err != nil {
		return err
	}
	if b == nil {
		return errors.New(detail)
	}
	if err := e.installBundle(b, installed); err != nil {
		return err
	}
	e.recordPending(ctx, st, b)
	return nil
}

// sortServices: storage first, one after another, and openlog last.
func (e *ComposeEngine) sortServices(ps []PendingService) {
	rank := func(s string) int {
		switch {
		case s == e.Cfg.PostgresService:
			return 0
		case s == "kafka":
			return 1
		case s == "clickhouse":
			return 2
		case slices.Contains(e.Cfg.Services, s):
			return 4
		}
		return 3
	}
	sort.SliceStable(ps, func(a, b int) bool { return rank(ps[a].Service) < rank(ps[b].Service) })
}

// runApply applies what is left of j, or goes back when something does not work. The error says why the changes are not in place.
func (e *ComposeEngine) runApply(ctx context.Context, j *applyJournal, h *composeHelper) error {
	if j.Error == "" {
		err := func() error {
			for _, p := range j.Services {
				if slices.Contains(j.Done, p.Service) {
					continue
				}
				if !slices.Contains(j.Touched, p.Service) {
					j.Touched = append(j.Touched, p.Service)
				}
				if err := e.writeApplyJournal(j); err != nil {
					return err
				}
				if err := e.applyService(ctx, j, h, p); err != nil {
					return fmt.Errorf("%s: %w", p.Service, err)
				}
				j.Done = append(j.Done, p.Service)
				if err := e.writeApplyJournal(j); err != nil {
					return err
				}
				e.Log.Info("compose change applied", "service", p.Service, "reason", p.Reason)
			}
			return nil
		}()
		if err == nil {
			return nil
		}
		j.Error = err.Error()
		e.Log.Error("a compose change does not work; going back to the previous compose files", "version", j.Version, "err", err)
		if werr := e.writeApplyJournal(j); werr != nil {
			e.Log.Error("cannot write the journal", "err", werr)
		}
	}
	if err := e.undoApply(ctx, j, h); err != nil {
		j.Error += "; going back failed too: " + err.Error()
		e.Log.Error("going back to the previous compose files failed: manual action required", "err", err)
	}
	return errors.New(j.Error)
}

func (e *ComposeEngine) applyService(ctx context.Context, j *applyJournal, h *composeHelper, p PendingService) error {
	before := j.Before[p.Service]
	run := shouldRun(before)
	if p.Reason == "definition" {
		if err := e.composeUp(ctx, h, p.Service, run); err != nil {
			return err
		}
	}
	if !run {
		return nil // stopped by somebody: it stays so, and has the change when it is started
	}
	cs, err := e.serviceContainers(ctx, p.Service)
	if err != nil {
		return err
	}
	for _, c := range cs {
		// Compose does not look into mounted files: a container it left as it was still has the old ones.
		if p.Reason == "files" || len(e.staleFiles(c)) > 0 {
			if err := e.restart(ctx, c); err != nil {
				return err
			}
		}
	}
	return e.waitApplied(ctx, p.Service, j.Running)
}

// shouldRun: a service that somebody stopped is not started. New ones, running ones and jobs that had ended well are.
func shouldRun(before []*Container) bool {
	if len(before) == 0 {
		return true
	}
	return slices.ContainsFunc(before, func(c *Container) bool {
		return c.State.Running || c.State.Status == "running" || c.State.Status == "restarting" ||
			(c.State.Status == "exited" && c.State.ExitCode == 0 && restartPolicyName(c.HostConfig["RestartPolicy"]) == "no")
	})
}

func (e *ComposeEngine) restart(ctx context.Context, c *Container) error {
	if err := e.Docker.StopContainer(ctx, c.ID, max(stopTimeout(c), helperStopSeconds*time.Second)); err != nil {
		return fmt.Errorf("stop: %w", err)
	}
	if err := e.Docker.StartContainer(ctx, c.ID); err != nil {
		return fmt.Errorf("start: %w", err)
	}
	return nil
}

func (e *ComposeEngine) waitApplied(ctx context.Context, service, running string) error {
	if err := e.waitService(ctx, service); err != nil {
		return err
	}
	if err := e.waitHealthy(ctx, running, nil); err != nil {
		return fmt.Errorf("openlog: %w", err)
	}
	return nil
}

// waitService waits until every container of the service is healthy, keeps running (no health check) or ended well (a job).
func (e *ComposeEngine) waitService(ctx context.Context, service string) error {
	hctx, cancel := context.WithTimeout(ctx, e.Cfg.HealthTimeout)
	defer cancel()
	for stable := 0; ; {
		cs, err := e.serviceContainers(hctx, service)
		state := "no container"
		ok, checked := len(cs) > 0, true
		for _, c := range cs {
			state = c.State.Status
			job := restartPolicyName(c.HostConfig["RestartPolicy"]) == "no"
			switch {
			case c.RestartCount >= maxRestarts:
				return fmt.Errorf("does not start (%d restarts): %s", c.RestartCount, e.tail(ctx, c.ID))
			case c.State.Status == "running" && c.State.Health != nil:
				state += ", " + c.State.Health.Status
				ok = ok && c.State.Health.Status == "healthy"
			case c.State.Status == "running":
				checked = false
			case c.State.Status == "exited" && job && c.State.ExitCode == 0:
			case c.State.Status == "exited" && job, c.State.Status == "dead":
				return fmt.Errorf("does not start (exit code %d): %s", c.State.ExitCode, e.tail(ctx, c.ID))
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if err != nil {
			state, ok = err.Error(), false
		}
		if ok {
			if stable++; checked || stable >= 4 {
				return nil
			}
		} else {
			stable = 0
		}
		select {
		case <-hctx.Done():
			msg := ""
			if len(cs) > 0 {
				msg = ": " + e.tail(ctx, cs[0].ID)
			}
			return fmt.Errorf("not healthy within %s (%s)%s", e.Cfg.HealthTimeout, state, msg)
		case <-time.After(e.poll()):
		}
	}
}

// tail is the end of a container's log in one short line.
func (e *ComposeEngine) tail(ctx context.Context, id string) string {
	logs, err := e.Docker.ContainerLogs(context.WithoutCancel(ctx), id, 20)
	if err != nil {
		return err.Error()
	}
	e.Log.Warn("logs of the failed container", "tail", lastLines(logs, 20))
	return shorten(lastLines(logs, 2), 300)
}

func shorten(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return "…" + string(r[len(r)-n:])
	}
	return s
}

// undoApply brings the previous compose files back, and every service that was touched to what it was.
func (e *ComposeEngine) undoApply(ctx context.Context, j *applyJournal, h *composeHelper) error {
	errs := []error{e.restorePrevious(j)}
	for _, p := range j.Services {
		if !slices.Contains(j.Touched, p.Service) {
			continue
		}
		if err := e.undoService(ctx, j, h, p); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Service, err))
			continue
		}
		e.Log.Info("previous compose definition restored", "service", p.Service)
	}
	errs = append(errs, e.waitHealthy(ctx, j.Running, nil))
	return errors.Join(errs...)
}

func (e *ComposeEngine) undoService(ctx context.Context, j *applyJournal, h *composeHelper, p PendingService) error {
	before := j.Before[p.Service]
	if len(before) == 0 {
		return e.removeService(ctx, p.Service) // it was new; its volumes stay
	}
	run := shouldRun(before)
	if p.Reason == "definition" {
		err := errors.New("no helper")
		if h != nil {
			err = e.composeUp(ctx, h, p.Service, run)
		}
		if err == nil && run {
			err = e.waitService(ctx, p.Service)
		}
		if err == nil {
			return nil
		}
		// The previous files may hold a change that never ran either (two releases in between). The containers as they were do work.
		e.Log.Warn("the previous compose files do not bring the service back; recreating its containers as they were", "service", p.Service, "err", err)
		if err := e.recreateAsBefore(ctx, p.Service, before); err != nil {
			return err
		}
	} else if run {
		cs, err := e.serviceContainers(ctx, p.Service)
		if err != nil {
			return err
		}
		for _, c := range cs {
			if err := e.restart(ctx, c); err != nil {
				return err
			}
		}
	}
	if !run {
		return nil
	}
	return e.waitService(ctx, p.Service)
}

// removeService removes the containers of a service; volumes are kept.
func (e *ComposeEngine) removeService(ctx context.Context, service string) error {
	cs, err := e.serviceContainers(ctx, service)
	if err != nil {
		return err
	}
	for _, c := range cs {
		if c.State.Running {
			_ = e.Docker.StopContainer(ctx, c.ID, max(stopTimeout(c), helperStopSeconds*time.Second))
		}
		if err := e.Docker.RemoveContainer(ctx, c.ID); err != nil {
			return err
		}
	}
	return nil
}

func (e *ComposeEngine) recreateAsBefore(ctx context.Context, service string, before []*Container) error {
	if err := e.removeService(ctx, service); err != nil {
		return err
	}
	for _, old := range before {
		img, err := e.Docker.InspectImage(ctx, old.Image)
		if err != nil {
			return err
		}
		ref, _ := old.Config["Image"].(string)
		if cur, err := e.Docker.InspectImage(ctx, ref); err != nil || cur.ID != old.Image {
			ref = old.Image // the name points to another image by now
		}
		id, err := e.Docker.CreateContainer(ctx, buildSpec(old, containerName(old), ref, old.Image, img))
		if err != nil {
			return err
		}
		if !shouldRun([]*Container{old}) {
			continue
		}
		if err := e.Docker.StartContainer(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// restorePrevious copies .bundle-previous back, with .bundle-version, and then the files the containers really ran with.
func (e *ComposeEngine) restorePrevious(j *applyJournal) error {
	dir := e.Cfg.ComposeDir
	prev := filepath.Join(dir, bundlePreviousDir)
	err := filepath.WalkDir(prev, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(prev, p)
		if err != nil {
			return err
		}
		return copyFile(p, filepath.Join(dir, rel))
	})
	errs := []error{err}
	for rel, content := range j.Files {
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			continue
		}
		errs = append(errs, writeFileAtomic(filepath.Join(dir, filepath.FromSlash(rel)), content, 0o644))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("previous compose files: %w", err)
	}
	return nil
}

// staleFiles returns the files of the project directory (relative) that are mounted into the container and newer than its start, with their
// mount points.
func (e *ComposeEngine) staleFiles(c *Container) map[string]string {
	started, err := time.Parse(time.RFC3339Nano, c.State.StartedAt)
	hostDir := composeWorkingDir(c)
	if err != nil || hostDir == "" {
		return nil
	}
	out := map[string]string{}
	for _, m := range c.Mounts {
		if m.Type != "bind" {
			continue
		}
		rel, err := filepath.Rel(hostDir, m.Source)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		fi, err := os.Stat(filepath.Join(e.Cfg.ComposeDir, rel))
		if err == nil && fi.Mode().IsRegular() && fi.ModTime().After(started) {
			out[filepath.ToSlash(rel)] = m.Destination
		}
	}
	return out
}

// runningFiles reads the mounted files the containers run with, as far as .bundle-previous does not have them: with more than one release since
// the start of a container, its files are in neither directory.
func (e *ComposeEngine) runningFiles(ctx context.Context, j *applyJournal) map[string][]byte {
	out := map[string][]byte{}
	for _, cs := range j.Before {
		for _, c := range cs {
			if !c.State.Running {
				continue
			}
			for rel, dst := range e.staleFiles(c) {
				var buf bytes.Buffer
				code, _, err := e.Docker.Exec(ctx, c.ID, []string{"cat", dst}, &limitWriter{w: &buf, n: maxKeptFile})
				if err != nil || code != 0 {
					e.Log.Debug("cannot read a mounted file of a running container", "container", containerName(c), "file", dst, "err", err)
					continue
				}
				prev, err := os.ReadFile(filepath.Join(e.Cfg.ComposeDir, bundlePreviousDir, filepath.FromSlash(rel)))
				if err != nil || !bytes.Equal(prev, buf.Bytes()) {
					out[rel] = buf.Bytes()
				}
			}
		}
	}
	return out
}

// limitWriter fails after n bytes.
type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.n -= len(p); l.n < 0 {
		return 0, errors.New("too large")
	}
	return l.w.Write(p)
}

// serviceContainers inspects the containers of a service, one-off ones and those of an unfinished update apart.
func (e *ComposeEngine) serviceContainers(ctx context.Context, service string) ([]*Container, error) {
	cs, err := e.Docker.ListContainers(ctx, map[string]string{labelProject: e.Cfg.Project, labelService: service})
	if err != nil {
		return nil, err
	}
	var out []*Container
	for _, c := range cs {
		if c.Labels[labelOneoff] == "True" || strings.HasSuffix(c.Name(), preUpdateSuffix) {
			continue
		}
		full, err := e.Docker.InspectContainer(ctx, c.ID)
		if IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, full)
	}
	return out, nil
}

// composeHelper is what `docker compose` needs to run in a container of its own.
type composeHelper struct {
	image  string
	pulled bool
	// dir is the project directory on the host and env file its .env; compose resolves relative mounts against dir.
	dir, envFile string
	socket       string
	env          []string
}

// newComposeHelper finds out how to run compose for this project, and gets its image. An error means that nothing was changed.
func (e *ComposeEngine) newComposeHelper(ctx context.Context) (*composeHelper, error) {
	socket, ok := strings.CutPrefix(e.Cfg.DockerHost, "unix://")
	if !ok {
		return nil, fmt.Errorf("docker compose needs the Docker socket, and DOCKER_HOST is %s", e.Cfg.DockerHost)
	}
	self, err := e.ownContainer(ctx)
	if err != nil {
		return nil, err
	}
	h := &composeHelper{image: e.Cfg.ComposeImage, dir: composeWorkingDir(self)}
	dirOK := false
	for _, m := range self.Mounts {
		switch filepath.Clean(m.Destination) {
		case filepath.Clean(socket):
			h.socket = m.Source
		case filepath.Clean(e.Cfg.ComposeDir):
			// Docker Desktop reports the path of its virtual machine, which ends with the one of the computer.
			dirOK = h.dir != "" && (filepath.Clean(m.Source) == filepath.Clean(h.dir) || strings.HasSuffix(m.Source, h.dir))
		}
	}
	if h.socket == "" || !dirOK || !filepath.IsAbs(h.dir) {
		return nil, errors.New("the Docker socket or the directory of the compose files on the host is not known from the mounts of openlog-updater")
	}
	rel, err := filepath.Rel(e.Cfg.ComposeDir, e.Cfg.EnvFile)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("%s is not in the directory of the compose files", e.Cfg.EnvFile)
	}
	h.envFile = path.Join(h.dir, filepath.ToSlash(rel))

	// The images of openlog are the ones that run now, by digest: the shell environment wins over .env, and nothing is pulled.
	for _, v := range []struct{ name, service string }{
		{"OPENLOG_IMAGE", e.Cfg.Services[0]}, {"OPENLOG_UPDATER_IMAGE", updaterService},
		{"OPENLOG_SCANNER_IMAGE", ScannerComponent}, {"OPENLOG_RENDERER_IMAGE", "openlog-renderer"},
	} {
		cs, err := e.serviceContainers(ctx, v.service)
		if err != nil {
			return nil, err
		}
		if len(cs) == 0 {
			if v.service == e.Cfg.Services[0] {
				return nil, errors.New("the running image of openlog is not known")
			}
			continue
		}
		ref, err := e.pinnedImage(ctx, cs[0])
		if err != nil {
			return nil, err
		}
		h.env = append(h.env, v.name+"="+ref)
	}
	// COMPOSE_* variables of .env must not change what is done here.
	h.env = append(h.env, "COMPOSE_REMOVE_ORPHANS=false", "COMPOSE_IGNORE_ORPHANS=true", "DOCKER_HOST=unix:///var/run/docker.sock", "HOME=/tmp")

	if _, err := e.Docker.InspectImage(ctx, h.image); err != nil {
		pctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		if err := e.Docker.PullImage(pctx, h.image); err != nil {
			return nil, fmt.Errorf("the image with docker compose is not available (OPENLOG_UPDATER_COMPOSE_IMAGE): %w", err)
		}
		h.pulled = true
	}
	return h, nil
}

// pinnedImage is a reference to exactly the image the container runs: its digest, or its tag while that still names the same image.
func (e *ComposeEngine) pinnedImage(ctx context.Context, c *Container) (string, error) {
	ref, _ := c.Config["Image"].(string)
	if strings.Contains(ref, "@sha256:") {
		return ref, nil
	}
	img, err := e.Docker.InspectImage(ctx, c.Image)
	if err != nil {
		return "", fmt.Errorf("image of %s: %w", containerName(c), err)
	}
	for _, d := range img.RepoDigests {
		if repositoryOf(d) == repositoryOf(ref) {
			return d, nil
		}
	}
	if cur, err := e.Docker.InspectImage(ctx, ref); err != nil || cur.ID != c.Image {
		return "", fmt.Errorf("%s runs an image that %s no longer names", containerName(c), ref)
	}
	return ref, nil
}

// ensureServiceImage pulls the image of a service when its tag is new. An image of openlog is never pulled here: only digests of the signed
// manifest are, in the update itself.
func (e *ComposeEngine) ensureServiceImage(ctx context.Context, h *composeHelper, service string, def map[string]any) error {
	expr, _ := def["image"].(string)
	shell := map[string]string{}
	for _, kv := range h.env {
		k, v, _ := strings.Cut(kv, "=")
		shell[k] = v
	}
	var dot *dotenv
	if b, err := os.ReadFile(e.Cfg.EnvFile); err == nil {
		dot, _ = parseDotenv(b)
	}
	ref, ok := interpolate(expr, func(k string) (string, bool) {
		if v, ok := shell[k]; ok {
			return v, true
		}
		v, _ := dot.lookup(k)
		return v, true
	})
	if !ok || ref == "" {
		return fmt.Errorf("its image %q cannot be read", expr)
	}
	_, err := e.Docker.InspectImage(ctx, ref)
	if err == nil || !IsNotFound(err) {
		return err
	}
	if name := path.Base(repositoryOf(ref)); name == ImageComponent || strings.HasPrefix(name, ImageComponent+"-") {
		return fmt.Errorf("its image %s is not on this server", ref)
	}
	pctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	return e.Docker.PullImage(pctx, ref)
}

// composeUp runs `docker compose up` for one service, without its dependencies. run=false creates the container and does not start it.
func (e *ComposeEngine) composeUp(ctx context.Context, h *composeHelper, service string, run bool) error {
	if h == nil {
		return errors.New("docker compose is not available")
	}
	mode := "--detach"
	if !run {
		mode = "--no-start"
	}
	id, err := e.Docker.CreateContainer(ctx, ContainerSpec{
		Name: fmt.Sprintf("%s-updater-compose-%d", e.Cfg.Project, time.Now().UnixNano()),
		Config: map[string]any{
			"Image": h.image, "Entrypoint": []string{"docker"}, "Env": h.env, "User": "0:0", "WorkingDir": "/tmp",
			"Cmd": []string{"compose", "--ansi", "never", "--progress", "plain", "-p", e.Cfg.Project, "-f", path.Join(h.dir, "docker-compose.yml"),
				"--env-file", h.envFile, "up", mode, "--no-deps", "--no-build", "--pull", "never", "--timeout", fmt.Sprint(helperStopSeconds), service},
			"Labels": map[string]string{labelUpdater: "compose", labelHelperProject: e.Cfg.Project},
		},
		HostConfig: map[string]any{
			"Binds":       []string{h.socket + ":/var/run/docker.sock", h.dir + ":" + h.dir + ":ro"},
			"NetworkMode": "none", "ReadonlyRootfs": true, "Tmpfs": map[string]string{"/tmp": "size=16m"},
			// root without capabilities could not read a .env of another owner.
			"CapDrop": []string{"ALL"}, "CapAdd": []string{"DAC_OVERRIDE"}, "SecurityOpt": []string{"no-new-privileges:true"},
			"RestartPolicy": map[string]any{"Name": "no"},
		},
	})
	if err != nil {
		return fmt.Errorf("docker compose: %w", err)
	}
	defer func() { _ = e.Docker.RemoveContainer(context.WithoutCancel(ctx), id) }()
	if err := e.Docker.StartContainer(ctx, id); err != nil {
		return fmt.Errorf("docker compose: %w", err)
	}
	wctx, cancel := context.WithTimeout(ctx, e.Cfg.HealthTimeout+2*time.Minute)
	defer cancel()
	code, err := e.Docker.WaitContainer(wctx, id)
	if err != nil {
		return fmt.Errorf("docker compose up: %w", err)
	}
	if code != 0 {
		logs, _ := e.Docker.ContainerLogs(context.WithoutCancel(ctx), id, 30)
		e.Log.Warn("docker compose up failed", "service", service, "code", code, "tail", lastLines(logs, 20))
		return fmt.Errorf("docker compose up exited %d: %s", code, shorten(lastLines(logs, 2), 300))
	}
	return e.properNames(ctx, service)
}

var composeTempName = regexp.MustCompile(`^[0-9a-f]{12}_(.+)$`)

// properNames ends a rename that an interrupted compose left open: it creates a replacement as "<old id>_<name>", and a later run keeps that.
func (e *ComposeEngine) properNames(ctx context.Context, service string) error {
	cs, err := e.serviceContainers(ctx, service)
	if err != nil {
		return err
	}
	for _, c := range cs {
		m := composeTempName.FindStringSubmatch(containerName(c))
		if m == nil {
			continue
		}
		if err := e.Docker.RenameContainer(ctx, c.ID, m[1]); err != nil {
			return fmt.Errorf("rename %s: %w", containerName(c), err)
		}
	}
	return nil
}

// dropHelperImage removes the image when this run downloaded it: it is needed again in some release at best.
func (e *ComposeEngine) dropHelperImage(ctx context.Context, h *composeHelper) {
	if h == nil || !h.pulled {
		return
	}
	if img, err := e.Docker.InspectImage(ctx, h.image); err == nil {
		if err := e.Docker.RemoveImage(ctx, img.ID); err != nil {
			e.Log.Debug("cannot remove the image with docker compose", "err", err)
		}
	}
}

// settleApply writes the outcome of j into the status document.
func (e *ComposeEngine) settleApply(ctx context.Context, st *Status, j *applyJournal) {
	cc := st.ComposeChanges
	if cc == nil {
		cc = &ComposeChanges{Version: j.Version, Services: j.Services}
	}
	if j.Error == "" {
		cc.Services = slices.DeleteFunc(slices.Clone(cc.Services), func(p PendingService) bool { return slices.Contains(j.Done, p.Service) })
		st.ComposeChanges = cc
		if len(cc.Services) == 0 {
			st.ComposeChanges = nil
		}
		return
	}
	cc.Error, cc.InstalledAt = j.Error, e.now()
	for i, p := range cc.Services {
		if p.Reason == "definition" {
			cc.Services[i].ConfigHash = e.configHash(ctx, p.Service)
		}
	}
	st.ComposeChanges = cc
}

// takeApplyOutcome settles a run that Recover finished, and reports whether there was one.
func (e *ComposeEngine) takeApplyOutcome(ctx context.Context, st *Status) {
	j, err := e.readApplyJournal()
	if err != nil {
		e.Log.Error("cannot read the journal of the compose changes", "err", err)
		return
	}
	if j == nil || !j.Finished {
		return
	}
	e.settleApply(ctx, st, j)
	for i := range st.Steps {
		if s := &st.Steps[i]; s.Name == updatemsg.StepComposeApply && s.Status == StepRunning {
			now := e.now()
			s.Status, s.Detail, s.FinishedAt = StepOK, strings.Join(j.Done, ", "), &now
			if j.Error != "" {
				s.Status, s.Detail = StepFailed, j.Error
			}
		}
	}
	_ = os.Remove(e.applyJournalPath())
}

// recoverApply completes a run that a crash or a reboot interrupted. One that is interrupted a second time is undone instead.
func (e *ComposeEngine) recoverApply(ctx context.Context) error {
	j, err := e.readApplyJournal()
	if err != nil {
		// Unreadable: without it nothing can be undone, and it would be in the way for good.
		_ = os.Rename(e.applyJournalPath(), e.applyJournalPath()+".broken")
		return err
	}
	if j == nil || j.Finished {
		return nil
	}
	e.Log.Warn("found interrupted compose changes", "version", j.Version, "attempt", j.Attempts, "touched", j.Touched, "done", j.Done)
	helpers, err := e.Docker.ListContainers(ctx, map[string]string{labelUpdater: "compose", labelHelperProject: e.Cfg.Project})
	if err != nil {
		return err
	}
	for _, c := range helpers {
		if err := e.Docker.RemoveContainer(ctx, c.ID); err != nil {
			return err
		}
	}
	h, herr := e.newComposeHelper(ctx)
	if h != nil {
		h.pulled = h.pulled || j.Pulled
	}
	defer e.dropHelperImage(ctx, h)
	needed := slices.ContainsFunc(j.Services, func(p PendingService) bool { return p.Reason == "definition" && !slices.Contains(j.Done, p.Service) })
	switch {
	case j.Error != "":
	case j.Attempts >= 2:
		j.Error = "interrupted twice"
	case needed && herr != nil:
		j.Error = "interrupted: " + herr.Error()
	}
	j.Attempts++
	if err := e.writeApplyJournal(j); err != nil {
		return err
	}
	_ = e.runApply(ctx, j, h) // the outcome is in j
	j.Finished, j.Before, j.Files = true, nil, nil
	return e.writeApplyJournal(j)
}
