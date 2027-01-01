package updater

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	lib "github.com/onuragtas/openlog/libs/release"
)

// ScannerComponent is the key of openlog-scanner's image in manifest.images, and the name of its compose service. Releases before it was
// added do not have it: then the scanner stays as it is.
const ScannerComponent = "openlog-scanner"

// labelImageVersion is the release an image was built for.
const labelImageVersion = "org.opencontainers.image.version"

// scannerUpdate is what has to be done to bring the scanner of the compose project to a release.
type scannerUpdate struct {
	image      string // repository@sha256 of the signed manifest, the repository possibly replaced by the mirror's
	containers []ContainerSummary
	previous   map[string]bool // image ids they run now
}

// scanners returns the running scanner containers of the project. One that somebody stopped stays stopped.
func (e *ComposeEngine) scanners(ctx context.Context) []ContainerSummary {
	if slices.Contains(e.Cfg.Services, ScannerComponent) {
		return nil
	}
	cs, err := e.Docker.ListContainers(ctx, map[string]string{labelProject: e.Cfg.Project, labelService: ScannerComponent})
	if err != nil {
		e.Log.Warn("cannot list containers", "service", ScannerComponent, "err", err)
		return nil
	}
	return slices.DeleteFunc(cs, func(c ContainerSummary) bool {
		return c.Labels[labelOneoff] == "True" || strings.HasSuffix(c.Name(), preUpdateSuffix) || (c.State != "running" && c.State != "restarting")
	})
}

// scannerUpdate compares the scanners with the release of m; nil = nothing to do. Only the digest of the signed manifest is ever installed,
// and only in place of an image of the same repository or of the mirror's: any other image is somebody's choice and stays.
func (e *ComposeEngine) scannerUpdate(ctx context.Context, scanners []ContainerSummary, m *lib.Manifest) *scannerUpdate {
	if m == nil || len(scanners) == 0 {
		return nil
	}
	signed := m.Images[ScannerComponent]
	_, digest, ok := strings.Cut(signed, "@")
	if !ok || !strings.HasPrefix(digest, "sha256:") {
		return nil
	}
	u := &scannerUpdate{image: signed, previous: map[string]bool{}}
	if e.Cfg.ImageRepository != "" {
		u.image = rewriteRepository(signed, e.Cfg.ImageRepository+"-scanner")
	}
	for _, s := range scanners {
		c, err := e.Docker.InspectContainer(ctx, s.ID)
		if err != nil {
			e.Log.Warn("cannot inspect the scanner", "name", s.Name(), "err", err)
			continue
		}
		ref, _ := c.Config["Image"].(string)
		if repo := repositoryOf(ref); ref == u.image || (repo != repositoryOf(signed) && repo != repositoryOf(u.image)) {
			continue
		}
		if img, err := e.Docker.InspectImage(ctx, c.Image); err == nil {
			// The same image under its tag, or a newer one than this release's.
			if slices.ContainsFunc(img.RepoDigests, func(d string) bool { return strings.HasSuffix(d, "@"+digest) }) {
				continue
			}
			labels, _ := img.Config["Labels"].(map[string]any)
			label, _ := labels[labelImageVersion].(string)
			if v, err := lib.ParseVersion(label); err == nil && m.ParsedVersion().Less(v) {
				continue
			}
		}
		u.containers = append(u.containers, s)
		u.previous[c.Image] = true
	}
	if len(u.containers) == 0 {
		return nil
	}
	return u
}

// updateScanner pulls the image before it stops anything. A scanner that does not start gets its old container back.
func (e *ComposeEngine) updateScanner(ctx context.Context, u *scannerUpdate, envFor envFunc) (string, error) {
	if err := e.Docker.PullImage(ctx, u.image); err != nil {
		return "", fmt.Errorf("%s: %w", ScannerComponent, err)
	}
	detail, err := e.recreateFollowers(ctx, u.containers, u.image, ownEnv(envFor, "OPENLOG_SCANNER_"))
	if err != nil {
		e.failedScanner = u.image
		return detail, err
	}
	if e.Cfg.EnvFile != "" {
		if err := rewriteEnvFile(e.Cfg.EnvFile, "OPENLOG_SCANNER_IMAGE", u.image); err != nil {
			return detail, fmt.Errorf("update %s: %w", e.Cfg.EnvFile, err)
		}
	}
	if d := e.removeOldImages(ctx, u.image, u.previous); d != "" {
		detail += " (" + d + ")"
	}
	return detail, nil
}

// ownEnv keeps settings that are not the helper's out of its container. With an old or unreadable compose file the refresh adds OPENLOG_*
// variables of .env that it cannot place, secrets among them, and the scanner and the reviewer are to have none but their own (prefix).
func ownEnv(envFor envFunc, prefix string) envFunc {
	if envFor == nil {
		return nil
	}
	return func(service string, env []string) envMerge {
		had := map[string]bool{}
		for _, kv := range env {
			k, _, _ := strings.Cut(kv, "=")
			had[k] = true
		}
		foreign := func(k string) bool {
			return !had[k] && strings.HasPrefix(k, "OPENLOG_") && !strings.HasPrefix(k, prefix)
		}
		m := envFor(service, env)
		m.env = slices.DeleteFunc(slices.Clone(m.env), func(kv string) bool {
			k, _, _ := strings.Cut(kv, "=")
			return foreign(k)
		})
		m.changed = slices.DeleteFunc(slices.Clone(m.changed), foreign)
		return m
	}
}

// CatchUp implements CatchUpper: it brings a scanner that is older than the running openlog to its release. That happens when the updater
// that installed the release did not know the scanner yet, or when the scanner could not be updated with it. An image that did not start is
// not tried again until this process restarts: every attempt interrupts the scanner.
func (e *ComposeEngine) CatchUp(ctx context.Context, manifest func(context.Context) (*lib.Manifest, error)) (string, error) {
	scanners := e.scanners(ctx)
	if len(scanners) == 0 {
		return "", nil
	}
	m, err := manifest(ctx)
	if err != nil {
		return "", err
	}
	u := e.scannerUpdate(ctx, scanners, m)
	if u == nil || u.image == e.failedScanner {
		return "", nil
	}
	c, err := e.Docker.InspectContainer(ctx, u.containers[0].ID)
	if err != nil {
		return "", err
	}
	envFor, _ := e.envPlanner(c, nil, m.ParsedVersion())
	return e.updateScanner(ctx, u, envFor)
}

// updateFollowers moves openlog-reviewer and the scanner to the release that was just installed.
func (e *ComposeEngine) updateFollowers(ctx context.Context, reviewers []ContainerSummary, scanner *scannerUpdate, image string, envFor envFunc) (string, error) {
	detail, err := e.recreateFollowers(ctx, reviewers, image, ownEnv(envFor, "OPENLOG_REVIEWER_"))
	if scanner == nil {
		return detail, err
	}
	d, serr := e.updateScanner(ctx, scanner, envFor)
	if detail != "" && d != "" {
		detail += ", "
	}
	return detail + d, errors.Join(err, serr)
}
