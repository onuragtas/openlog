package updater

import (
	"context"
	"fmt"
	"strings"
)

// removeOldImages removes the images of openlog, or of its scanner, that an update leaves behind: each is some 300 MB, and nothing else ever removes them. The
// running version and the one before it stay, so a manual step back needs no download.
//
// It only considers images of the repository that the new image came from, and of those only the ones that carry no other name, that no
// container uses and that are older than the previous version. Anything that goes wrong is a line in the step, never a failed update.
func (e *ComposeEngine) removeOldImages(ctx context.Context, newImage string, previous map[string]bool) string {
	if !e.Cfg.ImageCleanup {
		return ""
	}
	images, err := e.Docker.ListImages(ctx)
	if err != nil {
		e.Log.Warn("cannot list images; old openlog images stay", "err", err)
		return ""
	}
	containers, err := e.Docker.ListContainers(ctx, nil)
	if err != nil {
		e.Log.Warn("cannot list containers; old openlog images stay", "err", err)
		return ""
	}
	used := map[string]bool{}
	for _, c := range containers {
		used[c.ImageID] = true
	}
	var limit int64 // creation time of the oldest previous image
	for _, img := range images {
		if previous[img.ID] && (limit == 0 || img.Created < limit) {
			limit = img.Created
		}
	}
	repo := repositoryOf(newImage)
	removed, failed := 0, 0
	for _, img := range images {
		if used[img.ID] || previous[img.ID] || img.Created >= limit || !onlyIn(repo, img) {
			continue
		}
		if err := e.Docker.RemoveImage(ctx, img.ID); err != nil {
			failed++
			e.Log.Warn("cannot remove an old openlog image", "image", img.ID, "err", err)
			continue
		}
		removed++
		e.Log.Info("old openlog image removed", "image", img.ID, "names", append(img.RepoTags, img.RepoDigests...))
	}
	switch {
	case removed == 0 && failed == 0:
		return ""
	case failed > 0:
		return fmt.Sprintf("%d old image(s) removed, %d could not be removed", removed, failed)
	}
	return fmt.Sprintf("%d old image(s) removed", removed)
}

// repositoryOf returns the repository of an image reference, without tag and digest.
func repositoryOf(ref string) string {
	ref, _, _ = strings.Cut(ref, "@")
	if i := strings.LastIndexByte(ref, ':'); i > strings.LastIndexByte(ref, '/') {
		ref = ref[:i]
	}
	return ref
}

// onlyIn reports whether the image has a name and every name is in repo.
func onlyIn(repo string, img ImageSummary) bool {
	named := false
	for _, n := range append(append([]string(nil), img.RepoTags...), img.RepoDigests...) {
		if n == "<none>:<none>" || n == "<none>@<none>" {
			continue
		}
		if repositoryOf(n) != repo {
			return false
		}
		named = true
	}
	return named && repo != ""
}
