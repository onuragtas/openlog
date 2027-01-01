package pkgdb

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func put(t *testing.T, root, p, content string) {
	t.Helper()
	full := filepath.Join(root, p)
	_ = os.MkdirAll(filepath.Dir(full), 0o755)
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func m5(s string) string { h := md5.Sum([]byte(s)); return hex.EncodeToString(h[:]) }
func s2(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func TestDpkg(t *testing.T) {
	root := t.TempDir()
	put(t, root, "/var/lib/dpkg/info/cron.md5sums", m5("unit")+"  lib/systemd/system/cron.service\n"+m5("bash")+"  bin/bash\n")
	put(t, root, "/var/lib/dpkg/status", "Package: cron\nStatus: install ok installed\nConffiles:\n /etc/crontab "+m5("tab")+"\n /etc/old "+m5("x")+" obsolete\nDescription: x\n /etc/trap "+m5("trap")+"\n")
	put(t, root, "/var/lib/ucf/hashfile", m5("sshd")+"  /etc/ssh/sshd_config\n")
	put(t, root, "/usr/lib/systemd/system/cron.service", "unit")
	put(t, root, "/etc/crontab", "tab")
	put(t, root, "/etc/ssh/sshd_config", "sshd")
	put(t, root, "/etc/trap", "trap")
	put(t, root, "/usr/bin/bash", "bash")
	d := &DB{Root: root}
	file := func(p, mode string) sensorevent.File { return sensorevent.File{Path: p, Type: "file", Mode: mode} }
	check := func(category string, f sensorevent.File, pkg string, pristine bool) {
		t.Helper()
		l := []sensorevent.File{f}
		if category == sensorevent.CategorySystemd {
			l = append(l, file("/usr/lib/systemd/system/cron.service", "644"))
		}
		d.Annotate(context.Background(), category, l)
		if l[0].Package != pkg || l[0].Pristine != pristine {
			t.Errorf("%s: %q %t, want %q %t", f.Path+f.Target, l[0].Package, l[0].Pristine, pkg, pristine)
		}
	}
	check("", file("/usr/lib/systemd/system/cron.service", "644"), "cron", true) // listed below /lib
	check("", file("/etc/crontab", "644"), "cron", true)
	check("", file("/etc/crontab", "666"), "cron", false)
	check("", file("/etc/ssh/sshd_config", "644"), "ucf", true)
	check("", file("/etc/trap", "644"), "", false) // a line of the description
	check("", file("/usr/bin/bash", "755"), "cron", true)
	check("", file("/usr/bin/bash", "4755"), "cron", false) // the content is right and the bit is not
	// A setuid program of a system account, set while its package was installed.
	put(t, root, "/var/lib/dpkg/info/at.md5sums", m5("at")+"  usr/bin/at\n")
	put(t, root, "/usr/bin/at", "at")
	at := file("/usr/bin/at", "6755")
	at.UID = 1
	check("", at, "at", true)
	at.UID = 1000
	check("", at, "at", false)
	link := func(target string) sensorevent.File {
		return sensorevent.File{Path: "/etc/systemd/system/multi-user.target.wants/x.service", Type: "symlink", Target: target, Mode: "777"}
	}
	check(sensorevent.CategorySystemd, link("/lib/systemd/system/cron.service"), "cron", true)
	check(sensorevent.CategorySystemd, link("/lib/systemd/system/debug-shell.service"), "", false)
	check(sensorevent.CategorySystemd, link("/etc/systemd/system/mine.service"), "", false)
	check(sensorevent.CategorySystemd, link("/dev/null"), "", false)
	put(t, root, "/var/lib/systemd/deb-systemd-helper-masked/x.service", "")
	check(sensorevent.CategorySystemd, link("/dev/null"), "", true)
	put(t, root, "/etc/crontab", "changed")
	check("", file("/etc/crontab", "644"), "cron", false)
	if o := d.Owns(context.Background(), []string{"/etc/crontab", "/etc/x"}); !o["/etc/crontab"] || o["/etc/x"] {
		t.Error(o)
	}
}

func TestRPM(t *testing.T) {
	root := t.TempDir()
	put(t, root, "/var/lib/rpm/rpmdb.sqlite", "")
	asked := 0
	d := &DB{Root: root, Run: func(context.Context, ...string) ([]byte, error) {
		asked++
		return []byte(strings.Join([]string{"sudo", "/usr/bin/sudo", s2("sudo"), "0104111", "root", "root", ""}, "\t") + "\n" +
			strings.Join([]string{"sudo", "/usr/lib/systemd/system/a.service", "", "0120777", "root", "root", "b.service"}, "\t") + "\n"), nil
	}}
	l := []sensorevent.File{{Path: "/usr/bin/sudo", Type: "file", SHA256: s2("sudo"), Mode: "4111", Owner: "root", Group: "root"},
		{Path: "/usr/bin/sudo", Type: "file", SHA256: s2("sudo"), Mode: "4755", Owner: "root", Group: "root"},
		{Path: "/usr/bin/sudo", Type: "file", SHA256: s2("other"), Mode: "4111", Owner: "root", Group: "root"},
		{Path: "/usr/lib/systemd/system/a.service", Type: "symlink", Target: "b.service"}, {Path: "/etc/x", Type: "file"}}
	d.Annotate(context.Background(), "", l)
	for i, want := range []bool{true, false, false, true, false} {
		if l[i].Pristine != want {
			t.Errorf("%d: %+v", i, l[i])
		}
	}
	d.Annotate(context.Background(), "", l)
	if asked != 1 {
		t.Errorf("rpm was asked %d times about a database that did not change", asked)
	}
	if l[2].Package != "sudo" || l[4].Package != "" {
		t.Errorf("%+v", l)
	}
}

func TestBusy(t *testing.T) {
	root := t.TempDir()
	put(t, root, "/proc/11/comm", "dnf\n")
	put(t, root, "/proc/11/cmdline", "")
	if (&DB{Root: root}).Busy() {
		t.Error("a zombie is not busy")
	}
	put(t, root, "/proc/12/comm", "dpkg\n")
	put(t, root, "/proc/12/cmdline", "dpkg\x00-i")
	if (&DB{Root: root}).Busy() != (os.Getuid() == 0) {
		t.Error("only a package manager of root counts")
	}
}

// What openlog's own update installs is no change; the same path with anything else in it is.
func TestOpenlogUnits(t *testing.T) {
	root := t.TempDir()
	put(t, root, "/var/lib/dpkg/status", "")
	const unit = "/etc/systemd/system/openlog-security-agent.service"
	put(t, root, "/opt/openlog/security-agent/versions/1.2.3/packaging/systemd/openlog-security-agent.service", "shipped")
	d := &DB{Root: root, anyOwner: true}
	for name, c := range map[string]struct {
		f    sensorevent.File
		want bool
	}{
		"as shipped":             {sensorevent.File{Path: unit, Type: "file", Mode: "644", SHA256: s2("shipped")}, true},
		"other content":          {sensorevent.File{Path: unit, Type: "file", Mode: "644", SHA256: s2("ExecStart=/tmp/x")}, false},
		"writable by others":     {sensorevent.File{Path: unit, Type: "file", Mode: "666", SHA256: s2("shipped")}, false},
		"owned by somebody else": {sensorevent.File{Path: unit, Type: "file", Mode: "644", UID: 1000, SHA256: s2("shipped")}, false},
		"another unit":           {sensorevent.File{Path: "/etc/systemd/system/x.service", Type: "file", Mode: "644", SHA256: s2("shipped")}, false},
	} {
		l := []sensorevent.File{c.f}
		d.Annotate(context.Background(), sensorevent.CategorySystemd, l)
		if l[0].Pristine != c.want {
			t.Errorf("%s: pristine %t", name, l[0].Pristine)
		}
	}
	// A copy that anybody can write proves nothing.
	if err := os.Chmod(filepath.Join(root, "/opt/openlog/security-agent/versions"), 0o777); err != nil {
		t.Fatal(err)
	}
	l := []sensorevent.File{{Path: unit, Type: "file", Mode: "644", SHA256: s2("shipped")}}
	if d.Annotate(context.Background(), sensorevent.CategorySystemd, l); l[0].Pristine {
		t.Error("a copy in a directory that others can write was believed")
	}
}
