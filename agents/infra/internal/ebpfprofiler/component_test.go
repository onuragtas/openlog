package ebpfprofiler

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	lib "github.com/onuragtas/openlog/libs/release"
)

// The security sensor goes through the same steps with its own artifact, files, unit and account.
func TestApplySecurityAgent(t *testing.T) {
	skipUnsupported(t)
	e, c, ver := newEnv(t), SecurityAgent, "1.0.0"
	e.root = filepath.Join(e.base, "opt", "openlog", "security-agent")
	e.cfg.InstallRoot = e.root
	if err := os.WriteFile(filepath.Join(e.base, "etc", "passwd"), []byte("root:x:0:0::/root:/bin/sh\nopenlog-security-other:x:1:1::/:/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range map[string]string{c.Binary: "sensor", c.UnitFile: "[Unit]\n"} {
		if err := tw.WriteHeader(&tar.Header{Name: c.TopDir(ver, e.goos, e.goarch) + "/" + name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = tw.Write([]byte(body))
	}
	_, _ = tw.Close(), zw.Close()
	sum := sha256.Sum256(buf.Bytes())
	name := c.TopDir(ver, e.goos, e.goarch) + ".tar.gz"
	manifest, err := json.Marshal(lib.Manifest{Schema: 1, Product: lib.Product, Version: ver, Channel: lib.ChannelStable, Artifacts: []lib.Artifact{{Component: c.Name,
		OS: e.goos, Arch: e.goarch, Format: lib.FormatTarGz, Name: name, URL: "https://example.invalid/" + name, SHA256: hex.EncodeToString(sum[:]), Size: int64(buf.Len())}}})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(e.state, c.StateSubdir)
	staged := filepath.Join(dir, StagedDir, ver)
	if err := os.MkdirAll(staged, 0o755); err != nil {
		t.Fatal(err)
	}
	req, _ := json.Marshal(Request{ID: strings.Repeat("ab", 8), Action: ActionInstall, Version: ver, At: e.now})
	for p, data := range map[string][]byte{filepath.Join(staged, ArchiveFile): buf.Bytes(), filepath.Join(staged, ManifestFile): manifest,
		filepath.Join(staged, SignatureFile): signLine(manifest, e.key), filepath.Join(dir, RequestFile): req} {
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	o := ApplyOptions{Sys: e.sys(), StateDir: e.state, StatusDir: e.infra, Config: e.cfg, Trusted: []ed25519.PublicKey{e.key.pub}, OS: e.goos, Arch: e.goarch,
		Now: func() time.Time { return e.now }}
	if st := Apply(context.Background(), o); st != nil {
		t.Fatalf("the profiler took the sensor's request: %+v", st)
	}
	o.Component = c
	st := Apply(context.Background(), o)
	if st == nil || st.Result != ResultApplied || st.Version != ver || st.Unit != c.UnitName {
		t.Fatalf("%+v", st)
	}
	if !e.ran("useradd --system --user-group --home-dir /nonexistent --no-create-home --shell /sbin/nologin openlog-security") {
		t.Errorf("no account: %v", e.runLog)
	}
	for _, p := range []string{filepath.Join(e.root, "current", c.Binary), filepath.Join(e.base, "etc/systemd/system", c.UnitName), filepath.Join(e.infra, c.StatusFile)} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}
