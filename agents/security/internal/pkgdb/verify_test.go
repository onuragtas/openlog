package pkgdb

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func tree(t *testing.T, files map[string]string) *DB {
	t.Helper()
	root := t.TempDir()
	for p, s := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &DB{Root: root}
}

func paths(l []ShippedFile) []string {
	var out []string
	for _, f := range l {
		out = append(out, f.Package+" "+f.Path+" "+f.Digest[:2])
	}
	slices.Sort(out)
	return out
}

func TestShippedByDpkg(t *testing.T) {
	sum := func(c string) string { return strings.Repeat(c, 16) }
	d := tree(t, map[string]string{
		"/var/lib/dpkg/status":                         "Package: procps\n",
		"/var/lib/dpkg/info/procps.md5sums":            sum("aa") + "  usr/bin/ps\n" + sum("bb") + "  usr/share/doc/procps/README\n" + sum("cc") + "  sbin/halt\n",
		"/var/lib/dpkg/info/libc6:arm64.md5sums":       sum("dd") + "  lib/aarch64-linux-gnu/libc.so.6\n",
		"/var/lib/dpkg/info/other.md5sums":             sum("ee") + "  usr/bin/other\n",
		"/var/lib/dpkg/info/libpam-modules:arm64.list": "/.\n/lib/aarch64-linux-gnu/security/pam_unix.so\n",
		// molly-guard takes the place of halt; the real one is beside it.
		"/var/lib/dpkg/diversions": "/usr/sbin/halt\n/usr/lib/molly-guard/halt\nmolly-guard\n",
	})
	got, err := d.Shipped(context.Background(), []string{"procps", "libc6", "not-installed"})
	if want := []string{"libc6 /lib/aarch64-linux-gnu/libc.so.6 dd", "procps /usr/bin/ps aa", "procps /usr/lib/molly-guard/halt cc"}; err != nil || !slices.Equal(paths(got), want) {
		t.Fatalf("%q %v, want %q", paths(got), err, want)
	}
	// One name for /lib and /usr/lib.
	owners, err := d.Owners(context.Background(), []string{"/usr/lib/aarch64-linux-gnu/security/pam_unix.so", "/usr/lib/aarch64-linux-gnu/security/pam_x.so"})
	if want := map[string]string{"/usr/lib/aarch64-linux-gnu/security/pam_unix.so": "libpam-modules:arm64"}; err != nil || !maps.Equal(owners, want) {
		t.Fatalf("%v %v", owners, err)
	}
}

func TestShippedByRPM(t *testing.T) {
	d := tree(t, map[string]string{"/var/lib/rpm/rpmdb.sqlite": ""})
	sha := strings.Repeat("ab", 32)
	d.Run = func(_ context.Context, args ...string) ([]byte, error) {
		if args[0] == "-qf" {
			var b strings.Builder
			for _, p := range args[3:] {
				if strings.Contains(p, "pam_x") {
					b.WriteString("file " + p + " is not owned by any package\n")
				} else {
					b.WriteString("pam\n")
				}
			}
			return []byte(b.String()), errors.New("exit status 1")
		}
		return []byte("sudo\t/usr/bin/sudo\t" + sha + "\t0\t4294967295\nsudo\t/etc/sudoers\t" + sha + "\t17\t4294967295\nsudo\t/usr/lib/tmpfiles.d/x\t" + sha + "\t64\t4294967295\n" +
			"sudo\t/usr/libexec/sudo/x.so\t" + sha + "\t0\t4294967294\npackage cron is not installed\n"), errors.New("exit status 1")
	}
	got, err := d.Shipped(context.Background(), []string{"sudo", "cron"})
	if want := []string{"sudo /usr/bin/sudo ab"}; err != nil || !slices.Equal(paths(got), want) {
		t.Fatalf("%q %v", paths(got), err)
	}
	owners, err := d.Owners(context.Background(), []string{"/usr/lib64/security/pam_unix.so", "/usr/lib64/security/pam_x.so"})
	if want := map[string]string{"/usr/lib64/security/pam_unix.so": "pam"}; err != nil || !maps.Equal(owners, want) {
		t.Fatalf("%v %v", owners, err)
	}
	// No answer is not the same as "belongs to nobody".
	d.Run = func(context.Context, ...string) ([]byte, error) { return nil, errors.New("database is locked") }
	if _, err := d.Owners(context.Background(), []string{"/a", "/b"}); err == nil {
		t.Fatal("no error")
	}
	if _, err := d.Shipped(context.Background(), []string{"sudo"}); err == nil {
		t.Fatal("no error")
	}
}

// Small images of Ubuntu put a note in the place of /usr/bin/man and tell dpkg so.
func TestListedKnowsDiversions(t *testing.T) {
	root := t.TempDir()
	for p, s := range map[string]string{"/var/lib/dpkg/status": "", "/var/lib/dpkg/info/man-db.list": "/usr/bin/man\n",
		"/var/lib/dpkg/diversions": "/usr/bin/mandb\n/usr/bin/mandb.REAL\n:\n"} {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := (&DB{Root: root}).Listed(context.Background(), []string{"/bin/man", "/usr/bin/mandb", "/usr/bin/mandb.REAL", "/usr/bin/x"})
	if err != nil || !got["/bin/man"] || !got["/usr/bin/mandb"] || !got["/usr/bin/mandb.REAL"] || got["/usr/bin/x"] {
		t.Fatalf("%v %v", got, err)
	}
}
