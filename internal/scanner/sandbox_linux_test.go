package scanner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/internal/confine"
)

// TestMain lets the test binary stand in for openlog-scanner, which starts its programs through itself.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == SandboxArg {
		_, _ = os.Stderr.WriteString(confine.Exec(os.Args[2:]).Error())
		os.Exit(126)
	}
	os.Exit(m.Run())
}

func TestProgramsCannotReadTheKeyFile(t *testing.T) {
	if err := confine.CanHide(); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	state, work := filepath.Join(dir, "state"), filepath.Join(dir, "work")
	for _, d := range []string{state, work, filepath.Join(work, "a"), filepath.Join(work, "b")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(state, credentialsFile)
	if err := os.WriteFile(key, []byte("ola_secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(state, filepath.Join(work, "link")); err != nil {
		t.Fatal(err)
	}
	hiddenDir = state
	defer func() { hiddenDir = "" }()
	run := func(script string) (string, error) {
		var out strings.Builder
		stderr, err := program(t.Context(), work, nil, "/bin/sh", []string{"-c", script}, func(l []byte) error { out.Write(l); return nil })
		return out.String() + stderr, err
	}
	for _, script := range []string{"cat " + key, "cat " + work + "/link/" + credentialsFile, "ls " + state, "echo x > " + key, "rm " + key, "sh -c 'cat " + key + "'",
		"cat /proc/self/root" + key, "mv " + key + " " + work, "touch " + state + "/new"} {
		if out, err := run(script); err == nil || strings.Contains(out, "ola_secret") {
			t.Errorf("%s: %v %q", script, err, out)
		}
	}
	// What the programs need goes on as before, moving files between directories included.
	if out, err := run("echo x > " + work + "/a/f && mv " + work + "/a/f " + work + "/b/f && cat " + work + "/b/f && ls /usr >/dev/null && head -c1 /dev/urandom >/dev/null"); err != nil || out != "x" {
		t.Errorf("%v %q", err, out)
	}
	if b, err := os.ReadFile(key); err != nil || string(b) != "ola_secret" {
		t.Errorf("%q %v", b, err)
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Fatal(err)
	}
}
