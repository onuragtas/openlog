package inventory

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
)

// fakeDocker answers the two requests that reading an image needs. A path that ends with / is a directory, and a value that starts with -> a link.
type fakeDocker struct {
	files map[string]map[string]string // container -> path -> content
	info  map[string]string
	asked int
	down  bool
}

func (f *fakeDocker) Stream(_ context.Context, uri string) (io.ReadCloser, error) {
	f.asked++
	u, _ := url.Parse(uri)
	parts := strings.Split(u.Path, "/") // /containers/<id>/json
	if f.down || u.Query().Has("follow") {
		return nil, errors.New("down")
	}
	if parts[3] == "json" {
		return io.NopCloser(strings.NewReader(f.info[parts[2]])), nil
	}
	name := u.Query().Get("path")
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	found := false
	for p, body := range f.files[parts[2]] {
		if p != name && !strings.HasPrefix(p, name+"/") {
			continue
		}
		found = true
		h := &tar.Header{Name: p, Typeflag: tar.TypeReg, Size: int64(len(body)), Mode: 0o644}
		if to, ok := strings.CutPrefix(body, "->"); ok {
			h.Typeflag, h.Linkname, h.Size, body = tar.TypeSymlink, to, 0, ""
		}
		_ = w.WriteHeader(h)
		_, _ = w.Write([]byte(body))
	}
	_ = w.Close()
	if !found {
		return nil, errors.New("docker API: HTTP 404")
	}
	return io.NopCloser(&b), nil
}

const dpkgTwo = "Package: libssl3\nStatus: install ok installed\nVersion: 3.0.15-1\nSource: openssl\n\nPackage: bash\nStatus: install ok installed\nVersion: 5.2-1\nArchitecture: amd64\n"

func TestImages(t *testing.T) {
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	elf := bytes.HasPrefix(self, []byte("\x7fELF")) // not where the tests run on macOS
	f := &fakeDocker{
		info: map[string]string{
			"c1": `{"Path":"docker-entrypoint.sh","Config":{"Image":"postgres:16","Env":["PG_VERSION=16.4-1.pgdg120+1","POSTGRES_PASSWORD=s3cret","PG_MAJOR=16","NODE_VERSION=$(reboot)"]}}`,
			"c2": `{"Path":"/app/server","Config":{"Image":"shop/api:3"}}`, "c3": `{"Path":"/server","Config":{"Image":"gcr.io/distroless/x"}}`,
			"c4": `{"Path":"/server","Config":{}}`, "c5": `{"Path":"/x","Config":{}}`,
		},
		files: map[string]map[string]string{
			"c1": {"/var/lib/dpkg/status": dpkgTwo, "/etc/os-release": "->../usr/lib/os-release", "/usr/lib/os-release": "ID=debian\nVERSION_ID=\"12\"\nPRETTY_NAME=\"Debian GNU/Linux 12\"\n"},
			"c2": {"/lib/apk/db/installed": "P:musl\nV:1.2.5-r0\no:musl\n\n", "/etc/os-release": "ID=alpine\nVERSION_ID=3.20.3\n", "/app/server": "->server-v3", "/app/server-v3": string(self)},
			"c3": {"/var/lib/dpkg/status.d/base": "Package: base-files\nVersion: 12.4\n", "/var/lib/dpkg/status.d/base.md5sums": "x"},
			"c4": {"/server": "#!/bin/sh"},
			"c5": {"/var/lib/rpm/Packages": "x"},
		}}
	run := func(id, name, image, ref string) Container {
		return Container{ID: id, Name: name, Image: ref, ImageID: image, State: "running", Runtime: "docker"}
	}
	cs := []Container{run("c1", "db", "sha256:1", "postgres:16"), run("c1b", "db2", "sha256:1", "sha256:1"), run("c2", "api", "sha256:2", strings.Repeat("a", 64)), run("c3", "d", "sha256:3", "gcr.io/distroless/x"),
		run("c4", "s", "sha256:4", "scratch"), run("c5", "old", "sha256:5", "centos:7"),
		{ID: "x", ImageID: "sha256:6", State: "exited", Runtime: "docker"}, {ID: "y", ImageID: "sha256:7", State: "running", Runtime: "containerd"}}
	m := &Images{Source: f, TmpDir: t.TempDir()}
	got := m.Read(cs)
	if len(got) != 5 {
		t.Fatalf("%d images", len(got))
	}
	db := got[0]
	if b, _ := json.Marshal(db); string(b) != `{"image_id":"sha256:1","references":["postgres:16"],"containers":["db","db2"],"os_id":"debian","os_version_id":"12","os_name":"Debian GNU/Linux 12","manager":"dpkg",`+
		`"packages":[["bash","5.2-1","bash"],["libssl3","3.0.15-1","openssl"]],"versions":{"PG_MAJOR":"16","PG_VERSION":"16.4-1.pgdg120+1"}}` {
		t.Errorf("%s", b)
	}
	if api := got[1]; api.Manager != "apk" || !slices.Equal(api.References, []string{"shop/api:3"}) || elf != strings.HasPrefix(api.Go, "go1.") {
		t.Errorf("%+v", api)
	}
	if x := got[2]; len(x.Packages) != 1 || x.Packages[0][0] != "base-files" || x.Skipped != "" {
		t.Errorf("%+v", x)
	}
	if got[3].Skipped != ImageNoPackages || got[4].Skipped != ImageRPMFormat {
		t.Errorf("%+v %+v", got[3], got[4])
	}
	if left, _ := os.ReadDir(m.TmpDir); len(left) != 0 {
		t.Errorf("%d files are left", len(left))
	}

	// Read once, whatever happens to the containers; and one that could not be read is tried again.
	n := f.asked
	if again := m.Read(cs[:2]); f.asked != n || len(again) != 1 || len(again[0].Packages) != 2 {
		t.Errorf("asked %d times more", f.asked-n)
	}
	f.down = true
	if x := m.Read(cs[2:3]); x[0].Skipped != ImageNotRead {
		t.Errorf("%+v", x)
	}
	f.down = false
	if x := m.Read(cs[2:3]); x[0].Skipped != "" {
		t.Errorf("%+v", x)
	}
}
