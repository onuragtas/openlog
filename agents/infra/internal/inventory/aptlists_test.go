package inventory

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs"
)

func TestCompareDebVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"24.2.8-1ubuntu1~24.04.1", "25.2.8-0ubuntu0.24.04.2", -1},
		{"25.2.8-0ubuntu0.24.04.10", "25.2.8-0ubuntu0.24.04.4", 1},
		{"1.0~rc1", "1.0", -1}, {"1.0", "1.0-0", 0}, {"1:0.9", "2.0", 1}, {"1.0a", "1.0+", -1}, {"1.0a", "1.0", 1},
		{"2.0-1~bpo12+1", "2.0-1", -1}, {"1.01", "1.1", 0}, {"1.0-1+b1", "1.0-1", 1}, {"", "1", -1}, {"0:1", "1", 0},
	} {
		for _, r := range []struct {
			a, b string
			want int
		}{c, {c.b, c.a, -c.want}} {
			if got := compareDebVersions(r.a, r.b); min(max(got, -1), 1) != r.want {
				t.Errorf("%q %q: %d, want %d", r.a, r.b, got, r.want)
			}
		}
	}
}

// aptHost writes the lists of repositories: "suite" → packages as "name version arch [source]".
func aptHost(t *testing.T, release map[string]string, lists map[string][]string) *hostfs.FS {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, aptListsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for suite, r := range release {
		if err := os.WriteFile(filepath.Join(dir, "archive.example.com_dists_"+suite+"_InRelease"), []byte("-----BEGIN PGP SIGNED MESSAGE-----\nHash: SHA512\n\n"+r+"\nSHA256:\n Origin: nobody\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for suite, pkgs := range lists {
		var b strings.Builder
		for _, p := range pkgs {
			f := strings.SplitN(p, " ", 4)
			fmt.Fprintf(&b, "Package: %s\nArchitecture: %s\nVersion: %s\n", f[0], f[2], f[1])
			if len(f) == 4 {
				fmt.Fprintf(&b, "Source: %s\n", f[3])
			}
			// A line longer than the buffer, which goes on like a field.
			b.WriteString("Depends: " + strings.Repeat("x", 64<<10-len("Depends: ")) + "Version: 99\nDescription: x\n Version: 98\n\n")
		}
		if err := os.WriteFile(filepath.Join(dir, "archive.example.com_dists_"+suite+"_main_binary-amd64_Packages"), []byte(strings.TrimSuffix(b.String(), "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return hostfs.New(root)
}

func TestAptOffers(t *testing.T) {
	const old, fixed = "24.2.8-1ubuntu1~24.04.1", "25.2.8-0ubuntu0.24.04.4"
	fs := aptHost(t, map[string]string{"noble": "Origin: Ubuntu", "noble-updates": "Origin: Ubuntu", "noble-backports": "Origin: Ubuntu\nNotAutomatic: yes\nButAutomaticUpgrades: yes",
		"experimental": "Origin: Ubuntu\nNotAutomatic: yes", "vendor": "Origin: Vendor"},
		map[string][]string{
			"noble": {"libglapi-mesa 24.0.5-1ubuntu1 amd64 mesa", "libgbm1 24.0.5-1ubuntu1 amd64 mesa", "curl 8.5.0-2 amd64", "fromports 1.0-1 amd64", "nginx-core 1.24-1 amd64 nginx", "moved 1-1 amd64 a", "data 1-1 all slow"},
			// Ubuntu keeps the last build of a package it no longer builds in the same list, which is what the real one looks like.
			"noble-updates":   {"libglapi-mesa " + old + " amd64 mesa", "libgbm1 " + fixed + " amd64 mesa", "moved 1-2 amd64 b", "a 9-1 amd64", "slow 2-1 all slow", "rebuilt 2.0-1+b1 amd64 rebuilt (2.0-1)"},
			"noble-backports": {"curl 9.0-1~bpo1 amd64", "fromports 2.0-1~bpo2 amd64"},
			"experimental":    {"curl 10-1 amd64"},
			"vendor":          {"nginx 1.28-1~noble amd64"},
		})
	dpkg := func(name, version, arch, source, sourceVersion string) Package {
		p := Package{Manager: "dpkg", Name: name, Version: version, Arch: arch}
		p.setSource(source, sourceVersion)
		return p
	}
	pkgs := []Package{
		dpkg("dpkg", "1", "amd64", "", ""),
		dpkg("libglapi-mesa", old, "amd64", "mesa", ""),
		dpkg("libgbm1", "25.2.8-0ubuntu0.24.04.2", "amd64", "mesa", ""),
		dpkg("libgbm1", fixed, "amd64", "mesa", ""),
		dpkg("curl", "8.5.0-2", "amd64", "", ""),                 // newer only where apt does not take it from
		dpkg("fromports", "2.0-1~bpo1", "amd64", "", ""),         // except for what came from there
		dpkg("nginx-core", "1.24-1", "amd64", "nginx", ""),       // somebody else's nginx says nothing about Ubuntu's
		dpkg("moved", "1-2", "amd64", "a", ""),                   // another source builds it now
		dpkg("slowlib", "1-1", "amd64", "slow", ""),              // only the part for all architectures is built yet
		dpkg("rebuilt", "1.0-1+b2", "amd64", "rebuilt", "1.0-1"), // the versions are the source's
		{Manager: "rpm", Name: "curl", Version: "1"},
	}
	want := []string{"", "dropped " + fixed, "candidate " + fixed, "", "", "candidate 2.0-1~bpo2", "", "", "", "candidate 2.0-1", ""}

	var o aptOffers
	now := time.Now()
	read := func(at time.Time) bool {
		t.Helper()
		ok := o.annotate(fs, "ubuntu", pkgs, at)
		for range 1000 {
			o.mu.Lock()
			running := o.running
			o.mu.Unlock()
			if !running {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		return ok
	}
	if read(now) {
		t.Error("the lists were not read yet")
	}
	if !read(now) {
		t.Fatal("the lists were read")
	}
	for i, p := range pkgs {
		got := ""
		if p.Candidate != "" {
			got = "candidate " + p.Candidate
		}
		if p.DroppedIn != "" {
			got += "dropped " + p.DroppedIn
		}
		if got != want[i] {
			t.Errorf("%s %s: %q, want %q", p.Name, p.Version, got, want[i])
		}
	}

	// The lists are read again when they changed, and not more often than that.
	reads := o.reads
	read(now.Add(2 * aptRescanGap))
	if o.reads != reads {
		t.Error("read again without a change")
	}
	list := filepath.Join(fs.Root(), aptListsDir, "archive.example.com_dists_noble_main_binary-amd64_Packages")
	if err := os.Chtimes(list, now.Add(time.Minute), now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	read(now.Add(aptRescanGap / 2))
	if o.reads != reads {
		t.Error("read again too soon")
	}
	read(now.Add(3 * aptRescanGap))
	if o.reads != reads+1 {
		t.Error("not read again after a change")
	}
	// A package it did not look for is not known, and so the answer is none at all.
	pkgs = append(pkgs, dpkg("new", "1", "amd64", "", ""))
	if read(now.Add(3*aptRescanGap + time.Minute)) {
		t.Error("claims to know a package it did not look for")
	}
	// A list that cannot be read leaves a gap.
	if err := os.Rename(list, list+".lz4"); err != nil {
		t.Fatal(err)
	}
	if read(now.Add(9 * aptRescanGap)) {
		t.Error("claims to know what is in a compressed list")
	}
}

func TestDpkgHold(t *testing.T) {
	got := ParseDpkgStatus([]byte("Package: a\nStatus: hold ok installed\nVersion: 1\n\nPackage: b\nStatus: install ok installed\nVersion: 1\n"))
	if !slices.EqualFunc(got, []bool{true, false}, func(p Package, hold bool) bool { return p.Hold == hold }) {
		t.Errorf("%+v", got)
	}
}
