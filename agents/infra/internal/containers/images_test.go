package containers

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
)

func TestImageDigests(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix socket")
	}
	root := shortTempDir(t)
	sock := filepath.Join(root, "run/docker.sock")
	if err := os.MkdirAll(filepath.Dir(sock), 0o755); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	asked := map[string]int{}
	id := func(c string) string { return strings.Repeat(c, 64) }
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch r.URL.Path {
		case "/containers/json":
			_, _ = w.Write([]byte(`[{"Id":"1","Image":"shop/api:1","ImageID":"sha256:aa","State":"running"},{"Id":"2","Image":"shop/api:1","ImageID":"sha256:aa","State":"running"},
				{"Id":"3","Image":"local","ImageID":"sha256:bb","State":"running"},{"Id":"4","Image":"gone","ImageID":"sha256:cc","State":"running"},{"Id":"5","Image":"old","ImageID":"sha256:dd","State":"exited"}]`))
		case "/images/sha256:aa/json":
			_, _ = w.Write([]byte(`{"RepoDigests":["registry.example.com/shop/api@sha256:` + id("a") + `","odd"]}`))
		case "/images/sha256:bb/json":
			_, _ = w.Write([]byte(`{"RepoDigests":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })
	src := NewSource(hostfs.New(root), "/var/run/docker.sock")
	var cs []Container
	for range 2 {
		if cs, err = src.List(context.Background(), 0); err != nil || len(cs) != 5 {
			t.Fatal(cs, err)
		}
	}
	// A server tells "in no registry" from "not known": only the first says something about the image.
	for i, want := range []string{`["registry.example.com/shop/api@sha256:` + id("a") + `"]`, `["registry.example.com/shop/api@sha256:` + id("a") + `"]`, `[]`, `null`, `null`} {
		if got, _ := json.Marshal(cs[i].ImageDigests); string(got) != want {
			t.Errorf("container %s: %s, want %s", cs[i].ID, got, want)
		}
	}
	if asked["/images/sha256:aa/json"] != 1 || asked["/images/sha256:dd/json"] != 0 {
		t.Errorf("asked %v", asked)
	}
}

func TestCRIImageDigest(t *testing.T) {
	ref := "registry.example.com/shop/api@sha256:" + strings.Repeat("a", 64)
	st, err := ParseCRIStatus(pbMsg(nil, 1, pbStr(nil, 9, ref)))
	if err != nil || st.ImageRef != ref {
		t.Fatalf("%+v %v", st, err)
	}
	src := &Source{criLive: map[string]bool{}}
	cs := []Container{{ID: "1", State: "running"}, {ID: "2", State: "running"}}
	src.inspectCRI(cs, func(id string) (CRIStatus, error) {
		if id == "1" {
			return st, nil
		}
		return CRIStatus{ImageRef: "sha256:aaaa"}, nil
	})
	if len(cs[0].ImageDigests) != 1 || cs[0].ImageDigests[0] != ref || cs[1].ImageDigests != nil {
		t.Errorf("%+v", cs)
	}
}
