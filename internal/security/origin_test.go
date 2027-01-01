package security

import (
	"strings"
	"testing"
)

func TestCovers(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"/opt/*/*", "/opt/shop/api", true},
		{"/opt/*/*", "/opt/shop/bin/api", false},
		{"/opt/**", "/opt/shop/bin/api", true},
		{"/opt/**", "/opt", false},
		{"/opt/**", "/optical/api", false},
		{"/srv/*/current/**", "/srv/shop/current/bin/api", true},
		{"/srv/*/current/**", "/srv/shop/old/bin/api", false},
		{"/usr/local/bin/shop-*", "/usr/local/bin/shop-api", true},
	} {
		if got := covers(c.pattern, c.path); got != c.want {
			t.Errorf("%s %s: %v", c.pattern, c.path, got)
		}
	}
}

func TestOriginSettings(t *testing.T) {
	for _, bad := range []OriginSettings{{State: "maybe"}, {State: OriginOn}, {State: OriginPreview, Paths: []string{"opt/x"}}, {State: OriginOff, Paths: []string{"/opt/**/x"}},
		{State: OriginOff, Paths: []string{"/opt/[x"}}, {State: OriginOff, ImagePrefixes: []string{"*"}}, {State: OriginOff, Paths: []string{"/a\x00b"}}} {
		if bad.normalize() == nil {
			t.Errorf("%+v is accepted", bad)
		}
	}
	x := OriginSettings{State: OriginOn, Paths: []string{" /opt/*/* ", "/opt/*/*", ""}}
	if err := x.normalize(); err != nil || len(x.Paths) != 1 || x.ImagePrefixes == nil {
		t.Errorf("%+v %v", x, err)
	}
}

func TestArtifacts(t *testing.T) {
	h := strings.Repeat("aB", 32)
	for _, bad := range []Artifact{{}, {Path: "x"}, {SHA256: h[:63]}, {SHA256: h, Digest: "sha256:" + h}, {Digest: h}, {Digest: "sha512:" + h}, {SHA256: strings.Repeat("g", 64)}} {
		if _, _, _, err := bad.row(0); err == nil {
			t.Errorf("%+v is accepted", bad)
		}
	}
	if kind, name, hash, err := (Artifact{Image: "a/b", Digest: "sha256:" + h}).row(0); err != nil || kind != OriginImage || name != "a/b" || hash != strings.ToLower(h) {
		t.Error(kind, name, hash, err)
	}
}

func TestImageName(t *testing.T) {
	for in, want := range map[string]string{"registry.example.com:5000/shop/api:1.2": "registry.example.com:5000/shop/api", "registry.example.com:5000/api": "registry.example.com:5000/api",
		"api@sha256:aa": "api", "api:1@sha256:aa": "api"} {
		if got := imageName(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
