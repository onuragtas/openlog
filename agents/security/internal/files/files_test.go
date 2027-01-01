package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func tempRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir()) // macOS: /var is a link
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func put(t *testing.T, root, p, content string, mode os.FileMode) {
	t.Helper()
	full := filepath.Join(root, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(full, mode); err != nil {
		t.Fatal(err)
	}
}

func byPath(r Result) map[string]sensorevent.File {
	m := map[string]sensorevent.File{}
	for _, f := range r.Files {
		m[f.Path] = f
	}
	return m
}

const ed25519 = "AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"

func TestAuthorizedKeys(t *testing.T) {
	root := tempRoot(t)
	put(t, root, "/etc/passwd", "root:x:0:0:root:/root:/bin/bash\nalice:x:1000:1000::/home/alice:/bin/sh\n", 0o644)
	put(t, root, "/etc/ssh/sshd_config", "Port 22\nMatch User x\n  authorizedkeysfile .ssh/authorized_keys /etc/keys/%u\n", 0o644)
	put(t, root, "/etc/keys/alice", "ssh-ed25519 "+ed25519+" alice@example.com\n", 0o644)
	put(t, root, "/home/alice/.ssh/authorized_keys", `# comment
from="203.0.113.0/24",command="backup --token hunter2 x" ssh-ed25519 `+ed25519+` somebody
not a key
`, 0o600)
	put(t, root, "/home/ldap-user/.ssh/authorized_keys", "", 0o600) // not in /etc/passwd
	r := (&Collector{Root: root}).Collect(context.Background(), sensorevent.CategoryAuthorizedKeys)
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	got := byPath(r)
	if len(got) != 3 {
		t.Fatalf("%v", got)
	}
	f := got["/home/alice/.ssh/authorized_keys"]
	if f.User != "alice" || f.Mode != "600" || len(f.Keys) != 1 {
		t.Fatalf("%+v", f)
	}
	k := f.Keys[0]
	// The fingerprint ssh-keygen -l prints for this key.
	if k.Type != "ssh-ed25519" || !strings.HasPrefix(k.Fingerprint, "SHA256:") || k.Fingerprint != got["/etc/keys/alice"].Keys[0].Fingerprint {
		t.Errorf("%+v", k)
	}
	if !strings.Contains(k.Options, "from=") || strings.Contains(k.Options, "hunter2") {
		t.Errorf("options %q", k.Options)
	}
}

func TestCollect(t *testing.T) {
	root := tempRoot(t)
	put(t, root, "/usr/lib/systemd/system/a.service", "x", 0o644)
	if err := os.Symlink("usr/lib", filepath.Join(root, "lib")); err != nil {
		t.Fatal(err)
	}
	put(t, root, "/etc/systemd/system/b.service.d/override.conf", "x", 0o644)
	wants := filepath.Join(root, "etc/systemd/system/multi-user.target.wants")
	if err := os.MkdirAll(wants, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/usr/lib/systemd/system/a.service", filepath.Join(wants, "a.service")); err != nil {
		t.Fatal(err)
	}
	c := &Collector{Root: root}
	got := byPath(c.Collect(context.Background(), sensorevent.CategorySystemd))
	if len(got) != 3 || got["/usr/lib/systemd/system/a.service"].SHA256 == "" || got["/etc/systemd/system/multi-user.target.wants/a.service"].Target == "" {
		t.Fatalf("/lib is a link to /usr/lib, and a file has one name: %v", got)
	}
	put(t, root, "/etc/sudoers.d/x", "1", 0o440)
	a := byPath(c.Collect(context.Background(), sensorevent.CategorySudoers))["/etc/sudoers.d/x"]
	fi, _ := os.Stat(filepath.Join(root, "/etc/sudoers.d/x"))
	_ = os.Chmod(filepath.Join(root, "/etc/sudoers.d/x"), 0o600)
	put(t, root, "/etc/sudoers.d/x", "2", 0o440)
	_ = os.Chtimes(filepath.Join(root, "/etc/sudoers.d/x"), fi.ModTime(), fi.ModTime()) // the size and the time are as before
	if b := byPath(c.Collect(context.Background(), sensorevent.CategorySudoers))["/etc/sudoers.d/x"]; a.SHA256 == b.SHA256 {
		t.Fatal("a change with the old time and size was not seen")
	}
}

func TestSUID(t *testing.T) {
	root := tempRoot(t)
	put(t, root, "/usr/bin/sudo", "sudo", 0o755|os.ModeSetuid)
	put(t, root, "/usr/bin/ls", "ls", 0o755)
	put(t, root, "/var/lib/hidden/sh", "sh", 0o755|os.ModeSetuid)
	put(t, root, "/var/lib/docker/overlay2/x/sudo", "sudo", 0o755|os.ModeSetuid)
	c := &Collector{Root: root}
	got := byPath(c.Collect(context.Background(), sensorevent.CategorySUID))
	if len(got) != 2 || got["/usr/bin/sudo"].Mode != "4755" || got["/var/lib/hidden/sh"].SHA256 == "" {
		t.Fatalf("%v", got)
	}
	put(t, root, "/tmp/.x/sh", "sh", 0o755|os.ModeSetuid)
	_ = os.Chmod(filepath.Join(root, "/var/lib/hidden/sh"), 0o755)
	got = byPath(c.Collect(context.Background(), sensorevent.CategorySUID))
	if _, ok := got["/tmp/.x/sh"]; !ok || len(got) != 2 {
		t.Fatalf("the short walk: %v", got)
	}
}

func TestParseMounts(t *testing.T) {
	m := parseMounts("22 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n30 22 0:25 / /my\\040tmp rw,nosuid,nodev - tmpfs tmpfs rw\nbroken\n")
	if len(m) != 2 || m[0].fstype != "ext4" || m[0].nosuid || m[1].point != "/my tmp" || !m[1].nosuid {
		t.Fatalf("%+v", m)
	}
}

// After the first walk, which has to be complete for the baseline, a walk over everything is spread over passes: its cost per pass does not
// grow with the number of files, and it still gets to the end.
func TestSUIDDeepWalkIsSpread(t *testing.T) {
	root := t.TempDir()
	for i := range 2000 {
		d := filepath.Join(root, "data", fmt.Sprint(i%20), fmt.Sprint(i))
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "f"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dev, ok := device(root)
	if !ok {
		t.Fatal("no device")
	}
	c := &Collector{Root: root}
	c.suid.found, c.suid.devs = map[string]bool{}, map[uint64]bool{}
	c.suid.deep = []deepDir{{"/", dev}}
	target := filepath.Join(root, "data", "0", "0", "f")
	if err := os.Chmod(target, 0o755|os.ModeSetuid); err != nil {
		t.Fatal(err)
	}
	c.deepWalk(t.Context(), time.Nanosecond)
	if len(c.suid.deep) == 0 {
		t.Fatal("one turn walked everything")
	}
	turns := 1
	for ; len(c.suid.deep) > 0 && turns < 10_000; turns++ {
		c.deepWalk(t.Context(), time.Nanosecond)
	}
	if turns < 2 || !c.suid.found["/data/0/0/f"] {
		t.Fatalf("%d turns, found %v", turns, c.suid.found)
	}
	// Another file system below is left to its own walk.
	c.suid.deep = []deepDir{{"/", dev + 1}}
	if c.deepWalk(t.Context(), time.Hour); len(c.suid.deep) != 0 {
		t.Fatal("crossed into another file system")
	}
}

// The walk takes what the rest of the sensor leaves of the budget, and never nothing.
func TestDeepShareFollowsTheBudget(t *testing.T) {
	c := &Collector{}
	for range 30 {
		c.AdaptDeepShare(0.5, 2)
	}
	if c.suid.share != maxDeepShare {
		t.Fatalf("idle: %v", c.suid.share)
	}
	c.AdaptDeepShare(1.3, 2) // between the two thresholds
	if c.suid.share != maxDeepShare {
		t.Fatalf("in balance: %v", c.suid.share)
	}
	c.AdaptDeepShare(1.9, 2)
	if c.suid.share != maxDeepShare/2 {
		t.Fatalf("near the limit: %v", c.suid.share)
	}
	for range 10 {
		c.AdaptDeepShare(5, 2)
	}
	if c.suid.share != minDeepShare {
		t.Fatalf("over the limit: %v", c.suid.share)
	}
}
