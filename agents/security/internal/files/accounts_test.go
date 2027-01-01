package files

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestAccounts(t *testing.T) {
	root := tempRoot(t)
	put(t, root, "/etc/passwd", "root:x:0:0:root:/root:/bin/bash\nwww-data:x:33:33::/var/www:/usr/sbin/nologin\nalice::1000:27::/home/alice:/bin/sh\n", 0o644)
	put(t, root, "/etc/group", "root:x:0:\nsudo:x:27:bob\nusers:x:100:alice\n", 0o644)
	put(t, root, "/etc/shadow", "alice:$6$hunter2:1::::::\n", 0o640)
	c := &Collector{Root: root}
	read := func() map[string]sensorevent.File {
		return byPath(c.Collect(context.Background(), sensorevent.CategoryAccounts))
	}
	m := read()
	if a := m["/etc/passwd"].Accounts; len(a) != 3 || !a[0].Login || a[1].Login || !a[2].NoPassword || a[2].UID != 1000 {
		t.Errorf("%+v", a)
	}
	if g := m["/etc/group"].Groups; len(g) != 2 || !slices.Equal(g[1].Members, []string{"alice", "bob"}) { // by her main group, and by name
		t.Errorf("%+v", g)
	}
	s := m["/etc/shadow"]
	if s.SHA256 != "" || s.Stamp == "" || s.Size != 0 {
		t.Errorf("shadow was read: %+v", s)
	}
	time.Sleep(10 * time.Millisecond)
	put(t, root, "/etc/shadow", "alice::1::::::\n", 0o640)
	if read()["/etc/shadow"].Stamp == s.Stamp {
		t.Error("a change of shadow was not seen")
	}
	// What the sandbox of the service puts over it says nothing.
	if err := os.Remove(filepath.Join(root, "/etc/shadow")); err != nil {
		t.Fatal(err)
	}
	put(t, root, "/etc/shadow", "", 0)
	if _, ok := read()["/etc/shadow"]; ok {
		t.Error("the file of the sandbox was taken for shadow")
	}
	put(t, root, "/proc/1/root/etc/shadow", "x", 0o640)
	if f := read()["/etc/shadow"]; f.Mode != "640" {
		t.Errorf("%+v", f)
	}
}

type fakeOwner struct {
	kind, stamp string
	busy        bool
	owned       []string
	asked       int
}

func (o *fakeOwner) Kind() string  { return o.kind }
func (o *fakeOwner) Stamp() string { return o.stamp }
func (o *fakeOwner) Busy() bool    { return o.busy }
func (o *fakeOwner) Listed(_ context.Context, paths []string) (map[string]bool, error) {
	o.asked++
	out := map[string]bool{}
	for _, p := range paths {
		out[p] = slices.Contains(o.owned, p)
	}
	return out, nil
}

func TestProgramsWithoutPackage(t *testing.T) {
	root := tempRoot(t)
	db := &fakeOwner{kind: "dpkg", stamp: "1", owned: []string{"/usr/bin/ls", "/usr/lib/git-core/git-x"}}
	c := &Collector{Root: root, Packages: db}
	for p, mode := range map[string]os.FileMode{"/usr/bin/ls": 0o755, "/usr/bin/notes.txt": 0o644, "/usr/bin/kworker": 0o755, "/usr/local/bin/tool": 0o755, "/usr/bin/x.dpkg-new": 0o755, "/opt/app/app": 0o755,
		"/usr/lib/git-core/git-x": 0o755} {
		put(t, root, p, p, mode)
	}
	for l, to := range map[string]string{"/bin": "usr/bin", "/usr/bin/vi": "/etc/alternatives/vi", "/usr/bin/git-x": "../lib/git-core/git-x", "/usr/local/bin/app": "../../../opt/app/app", "/usr/bin/w": "kworker"} {
		if err := os.Symlink(to, filepath.Join(root, l)); err != nil {
			t.Fatal(err)
		}
	}
	paths := func() string {
		r := c.Collect(context.Background(), sensorevent.CategoryPrograms)
		if r.Err != nil || r.Skip {
			t.Fatalf("%v %t", r.Err, r.Skip)
		}
		var out []string
		for _, f := range r.Files {
			out = append(out, f.Path)
			if f.Type == "file" && len(f.SHA256) != 64 {
				t.Errorf("%+v", f)
			}
		}
		return strings.Join(out, " ")
	}
	const want = "/usr/bin/kworker /usr/local/bin/app /usr/local/bin/tool"
	if got := paths(); got != want {
		t.Fatalf("got %s", got)
	}
	asked := db.asked
	if got := paths(); got != want || db.asked != asked {
		t.Errorf("%s; the package manager was asked %d times more", got, db.asked-asked)
	}
	put(t, root, "/usr/bin/curl", "x", 0o755)
	db.busy = true
	if r := c.Collect(context.Background(), sensorevent.CategoryPrograms); !r.Skip {
		t.Error("judged while packages are being installed")
	}
	db.busy, db.stamp, db.owned = false, "2", append(db.owned, "/usr/bin/curl", "/usr/local/bin/tool")
	if got := paths(); got != "/usr/bin/kworker /usr/local/bin/app" {
		t.Errorf("after the installation: %s", got)
	}
	db.kind = ""
	if r := c.Collect(context.Background(), sensorevent.CategoryPrograms); !r.Skip {
		t.Error("judged without a package manager")
	}
}

func TestWatched(t *testing.T) {
	root := tempRoot(t)
	put(t, root, "/srv/app/conf/a.yml", "1", 0o644)
	put(t, root, "/etc/hosts", "1", 0o644)
	c := &Collector{Root: root}
	if r := c.Collect(context.Background(), sensorevent.CategoryWatched); !r.Skip {
		t.Error("nothing is named")
	}
	c.Watched = []string{"/etc/hosts", "/srv/app"}
	a := byPath(c.Collect(context.Background(), sensorevent.CategoryWatched))
	if len(a) != 2 {
		t.Fatalf("%+v", a)
	}
	put(t, root, "/etc/hosts", "2", 0o644)
	b := byPath(c.Collect(context.Background(), sensorevent.CategoryWatched))
	if a["/etc/hosts"].SHA256 == b["/etc/hosts"].SHA256 || a["/srv/app/conf/a.yml"].SHA256 != b["/srv/app/conf/a.yml"].SHA256 {
		t.Error("the change was not seen, or another file changed")
	}
	if d := c.WatchDirs(); !slices.Contains(d, "/etc") || !slices.Contains(d, "/srv/app/conf") {
		t.Errorf("%q", d)
	}
}
