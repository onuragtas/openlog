package openlog

import (
	"context"
	"encoding/json"
	"io"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/agents/go/internal/fakeotlp"
)

func TestBuildPackages(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Path: "git.acme.example/secret-project", Version: "(devel)"}, Deps: []*debug.Module{
		{Path: "golang.org/x/net", Version: "v0.20.0"},
		{Path: "example.com/a", Version: "v1.0.0", Replace: &debug.Module{Path: "example.com/fork", Version: "v1.0.1"}},
		{Path: "example.com/b", Version: "v1.0.0", Replace: &debug.Module{Path: "../b"}},
		{Path: "example.com/c", Version: "(devel)"},
		{Path: "git.acme.example/platform/auth", Version: "v1.2.0"}, // the application's own server
		{Path: "git.acme.corp/x", Version: "v1.0.0"},
		{Path: "10.1.2.3/x", Version: "v1.0.0"},
		{Path: "example.com:8443/x", Version: "v1.0.0"},
		{Path: "vendored/x", Version: "v1.0.0"},
	}}
	got, truncated := buildPackages(info, "go1.26.1 X:jsonv2")
	want := [][3]any{{"stdlib", "1.26.1", 1}, {"golang.org/x/net", "v0.20.0", 1}, {"example.com/fork", "v1.0.1", 1}}
	if !reflect.DeepEqual(got, want) || truncated {
		t.Errorf("%v %v", got, truncated)
	}
	if got, _ := buildPackages(&debug.BuildInfo{}, "devel go1.27-abcdef"); len(got) != 0 {
		t.Errorf("a toolchain without a version: %v", got)
	}
	many := &debug.BuildInfo{}
	for range maxPackages + 1 {
		many.Deps = append(many.Deps, &debug.Module{Path: "example.com/m", Version: "v1"})
	}
	if got, truncated := buildPackages(many, ""); len(got) != maxPackages || !truncated {
		t.Errorf("%d modules, truncated %v", len(got), truncated)
	}
}

func TestModulesOfAPublicHostAreNotPrivate(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/acme/shop"}, Deps: []*debug.Module{{Path: "github.com/gin-gonic/gin", Version: "v1.9.0"}}}
	if got, _ := buildPackages(info, ""); len(got) != 1 {
		t.Errorf("%v", got)
	}
}

func TestPackagesAreSentOncePerStart(t *testing.T) {
	for _, on := range []bool{true, false} {
		srv := fakeotlp.NewHTTP()
		shutdown, err := start(context.Background(), env(nil), io.Discard, append(baseOpts(srv.URL), WithReportPackages(on)))
		if err != nil {
			t.Fatal(err)
		}
		if err := shutdown(context.Background()); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, rl := range srv.Logs() {
			for _, sl := range rl.ScopeLogs {
				for _, r := range sl.LogRecords {
					if r.EventName != packagesEvent {
						continue
					}
					n++
					var list [][]any
					body := r.Body.GetStringValue()
					// A test binary may be built without its dependencies' versions, but it has a toolchain.
					if err := json.Unmarshal([]byte(body), &list); err != nil || len(list) == 0 || list[0][0] != "stdlib" {
						t.Errorf("%v: %.200s", err, body)
					}
					if a := attrMap(r.Attributes); a["app.packages.ecosystem"] != "Go" || strings.Contains(body, "agents/go\"") {
						t.Errorf("%v %.200s", a, body)
					}
				}
			}
		}
		if want := map[bool]int{true: 1, false: 0}[on]; n != want {
			t.Errorf("%d lists with the option %v", n, on)
		}
		srv.Close()
	}
}

func BenchmarkBuildPackages(b *testing.B) {
	for b.Loop() {
		info, _ := debug.ReadBuildInfo()
		list, _ := buildPackages(info, "go1.26.1")
		_, _ = json.Marshal(list)
	}
}
