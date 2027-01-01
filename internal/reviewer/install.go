package reviewer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
)

// Claude Code is Anthropic's own software under Anthropic's terms, and not a part of openlog: no image of openlog contains it. When an
// administrator chose the reviewer, or ran the sign-in, this program gets it from Anthropic's release server, as published, and checks it in
// the way Anthropic documents (https://code.claude.com/docs/en/setup, "Binary integrity and code signing"): the release list has to be signed with
// Anthropic's key, and the program has to have the SHA-256 in that list.

const (
	claudeReleases = "https://downloads.claude.ai/claude-code-releases"
	claudeKey      = "https://downloads.claude.ai/keys/claude-code.asc"
	// claudeKeyFingerprint is published in Anthropic's documentation. A key that is not this one is refused.
	claudeKeyFingerprint = "31DDDE24DDFAB679F42D7BD2BAA929FF1A7ECACE"
	// claudeChannel is about a week behind the newest version and leaves out releases with known problems.
	claudeChannel = "stable"

	maxClaude = 1 << 30
)

type installer struct {
	home                  string
	releases, key, finger string
	platform              string
	http                  *http.Client
}

func newInstaller(home string) *installer {
	return &installer{home: home, releases: claudeReleases, key: claudeKey, finger: claudeKeyFingerprint, platform: claudePlatform("/"),
		http: &http.Client{Timeout: 30 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if r.URL.Scheme != "https" || len(via) > 3 {
				return errors.New("unexpected redirect")
			}
			return nil
		}}}
}

// claudePlatform is Anthropic's name for this machine. root is "/" but in tests.
func claudePlatform(root string) string {
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	p := runtime.GOOS + "-" + arch
	if found, _ := filepath.Glob(filepath.Join(root, "lib", "ld-musl-*")); len(found) > 0 {
		p += "-musl"
	}
	return p
}

var claudeVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)

// The layout is that of Anthropic's installer.
func (i *installer) versions() string {
	return filepath.Join(i.home, ".local", "share", "claude", "versions")
}
func (i *installer) link() string { return filepath.Join(i.home, ".local", "bin", "claude") }

// installed is the version that is there; "" = none.
func (i *installer) installed() string {
	target, err := filepath.EvalSymlinks(i.link())
	if err != nil {
		return ""
	}
	if v := filepath.Base(target); claudeVersion.MatchString(v) {
		return v
	}
	return "unknown" // put there by the person
}

func (i *installer) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	var b bytes.Buffer
	err := i.fetch(ctx, url, limit, &b)
	return b.Bytes(), err
}

func (i *installer) fetch(ctx context.Context, url string, limit int64, to io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "openlog-reviewer")
	res, err := i.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", url, res.StatusCode)
	}
	n, err := io.Copy(to, io.LimitReader(res.Body, limit+1))
	if err == nil && n > limit {
		err = fmt.Errorf("%s is larger than expected", url)
	}
	return err
}

// newest is the version of the channel.
func (i *installer) newest(ctx context.Context) (string, error) {
	b, err := i.get(ctx, i.releases+"/"+claudeChannel, 100)
	if err != nil {
		return "", err
	}
	if v := strings.TrimSpace(string(b)); claudeVersion.MatchString(v) {
		return v, nil
	}
	return "", fmt.Errorf("%s does not name a version", i.releases)
}

// checksum reads the signed release list of a version.
func (i *installer) checksum(ctx context.Context, version string) (sum string, size int64, err error) {
	base := i.releases + "/" + version + "/manifest.json"
	manifest, err := i.get(ctx, base, 1<<20)
	if err != nil {
		return "", 0, err
	}
	sig, err := i.get(ctx, base+".sig", 64<<10)
	if err != nil {
		return "", 0, err
	}
	armored, err := i.get(ctx, i.key, 1<<20)
	if err != nil {
		return "", 0, err
	}
	ring, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(armored))
	if err != nil {
		return "", 0, fmt.Errorf("the key of the releases: %w", err)
	}
	var known openpgp.EntityList
	for _, e := range ring {
		if strings.EqualFold(hex.EncodeToString(e.PrimaryKey.Fingerprint), i.finger) {
			known = append(known, e)
		}
	}
	if len(known) == 0 {
		return "", 0, errors.New("the key of the releases is not the one that Anthropic's documentation names")
	}
	if _, err := openpgp.CheckDetachedSignature(known, bytes.NewReader(manifest), bytes.NewReader(sig), nil); err != nil {
		if _, aerr := openpgp.CheckArmoredDetachedSignature(known, bytes.NewReader(manifest), bytes.NewReader(sig), nil); aerr != nil {
			return "", 0, fmt.Errorf("the release list is not signed by Anthropic: %w", err)
		}
	}
	var m struct {
		Version   string `json:"version"`
		Platforms map[string]struct {
			Checksum string `json:"checksum"`
			Size     int64  `json:"size"`
		} `json:"platforms"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		return "", 0, err
	}
	if m.Version != version { // an old list, signed as well
		return "", 0, fmt.Errorf("the release list is for version %s and not for %s", m.Version, version)
	}
	p, ok := m.Platforms[i.platform]
	if !ok || len(p.Checksum) != 64 || p.Size <= 0 || p.Size > maxClaude {
		return "", 0, fmt.Errorf("version %s has no program for %s", version, i.platform)
	}
	return strings.ToLower(p.Checksum), p.Size, nil
}

// install gets the newest version when it is not there yet, and returns the version that is there afterwards. say tells a person what happens.
func (i *installer) install(ctx context.Context, say func(string)) (string, error) {
	version, err := i.newest(ctx)
	if err != nil {
		return "", err
	}
	if i.installed() == version {
		return version, nil
	}
	sum, size, err := i.checksum(ctx, version)
	if err != nil {
		return "", err
	}
	say(fmt.Sprintf("Getting Claude Code %s from %s (%d MB). It is Anthropic's software, under Anthropic's terms.", version, i.releases, size>>20))
	for _, dir := range []string{i.versions(), filepath.Dir(i.link())} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
	}
	tmp, err := os.CreateTemp(i.versions(), ".download-")
	if err != nil {
		return "", err
	}
	defer func() { _ = tmp.Close(); _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	if err := i.fetch(ctx, i.releases+"/"+version+"/"+i.platform+"/claude", size, io.MultiWriter(tmp, h)); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return "", fmt.Errorf("the download has the SHA-256 %s, and the signed release list says %s; it was deleted", got, sum)
	}
	if err := errors.Join(tmp.Chmod(0o755), tmp.Sync(), tmp.Close()); err != nil {
		return "", err
	}
	target := filepath.Join(i.versions(), version)
	if err := os.Rename(tmp.Name(), target); err != nil {
		return "", err
	}
	next := i.link() + ".next"
	_ = os.Remove(next)
	if err := errors.Join(os.Symlink(target, next), os.Rename(next, i.link())); err != nil {
		return "", err
	}
	i.removeOthers(version)
	say("Claude Code " + version + " is installed. Its release list is signed by Anthropic, and the download has the SHA-256 that stands there.")
	return version, nil
}

// removeOthers keeps one version: each is about 300 MB.
func (i *installer) removeOthers(keep string) {
	entries, err := os.ReadDir(i.versions())
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.Name() != keep {
			_ = os.RemoveAll(filepath.Join(i.versions(), e.Name()))
		}
	}
}
