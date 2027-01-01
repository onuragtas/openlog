package updater

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestUpdateRemovesOldImages(t *testing.T) {
	const repo = "reg.test/openlog"
	f := newComposeFixture(t)
	prev := f.docker.containers[f.oldID].c.Image
	// Somebody else's container runs an old openlog image.
	var other Container
	roundTrip(map[string]any{"Id": "other1", "Name": "/other-1", "Image": "sha256:inuse", "Config": map[string]any{"Image": repo + ":0.8.5"}}, &other)
	f.docker.add(other, false)
	digest := func(d string) []string { return []string{repo + "@sha256:" + d} }
	f.docker.imageList = []ImageSummary{
		{ID: "sha256:img091", RepoDigests: digest("91"), Created: 1000},
		{ID: prev, RepoDigests: digest("90"), RepoTags: []string{repo + ":0.9.0"}, Created: 900},
		{ID: "sha256:old1", RepoDigests: digest("89"), Created: 800},
		{ID: "sha256:old2", RepoTags: []string{repo + ":0.8.8"}, Created: 700},
		{ID: "sha256:stuck", RepoDigests: digest("87"), Created: 600},
		{ID: "sha256:inuse", RepoDigests: digest("85"), Created: 500},
		{ID: "sha256:newer", RepoTags: []string{repo + ":0.10.0-beta.1"}, Created: 950},
		{ID: "sha256:renderer", RepoTags: []string{repo + "-renderer:0.8.0"}, Created: 100},
		{ID: "sha256:fork", RepoTags: []string{"ghcr.io/somebody/openlog:0.8.0"}, Created: 100},
		{ID: "sha256:two-names", RepoTags: []string{repo + ":0.8.1", "backup/openlog:0.8.1"}, Created: 100},
		{ID: "sha256:postgres", RepoTags: []string{"postgres:16-alpine"}, Created: 100},
		{ID: "sha256:unnamed", RepoTags: []string{"<none>:<none>"}, Created: 100},
	}
	if err := f.runner.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.docker.removed; !slices.Equal(got, []string{"sha256:old1", "sha256:old2"}) {
		t.Errorf("removed %v", got)
	}
	st := f.store.st
	if st.State != StateSucceeded {
		t.Errorf("an image that cannot be removed must not fail the update: %s %s", st.State, st.Error)
	}
	for _, s := range st.Steps {
		if s.Name == "cleanup" && (s.Status != StepOK || !strings.Contains(s.Detail, "2 old image(s) removed, 1 could not be removed")) {
			t.Errorf("cleanup step %+v", s)
		}
	}
}

func TestImageCleanupIsOptional(t *testing.T) {
	for name, prepare := range map[string]func(f *composeFixture){
		"switched off":    func(f *composeFixture) { f.engine.Cfg.ImageCleanup = false },
		"list fails":      func(f *composeFixture) { f.docker.listErr = errors.New("boom") },
		"previous unseen": func(f *composeFixture) { f.docker.imageList = f.docker.imageList[1:] },
	} {
		f := newComposeFixture(t)
		f.docker.imageList = []ImageSummary{
			{ID: f.docker.containers[f.oldID].c.Image, Created: 900, RepoTags: []string{"reg.test/openlog:0.9.0"}},
			{ID: "sha256:old1", Created: 800, RepoTags: []string{"reg.test/openlog:0.8.0"}}}
		prepare(f)
		if err := f.runner.RunOnce(context.Background()); err != nil || f.store.st.State != StateSucceeded || len(f.docker.removed) != 0 {
			t.Errorf("%s: %v, state %s, removed %v", name, err, f.store.st.State, f.docker.removed)
		}
	}
}

func TestRepositoryOf(t *testing.T) {
	for ref, want := range map[string]string{
		"reg.test/openlog@sha256:abc": "reg.test/openlog", "localhost:25000/openlog:0.9.1": "localhost:25000/openlog",
		"localhost:25000/openlog": "localhost:25000/openlog", "openlog:dev": "openlog", "openlog:dev@sha256:abc": "openlog",
	} {
		if got := repositoryOf(ref); got != want {
			t.Errorf("%s: %s, want %s", ref, got, want)
		}
	}
}
