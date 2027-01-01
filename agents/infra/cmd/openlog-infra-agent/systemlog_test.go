package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/agents/infra/packaging"
)

func TestSystemLogIsSwitchedOnInEveryFile(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"empty":               {"", "logs:\n  journald:\n    enabled: true\n"},
		"keys of install.sh":  {"license_key: \"a\"\nendpoint: \"b\"\n", "license_key: \"a\"\nendpoint: \"b\"\nlogs:\n  journald:\n    enabled: true\n"},
		"no line break":       {"license_key: \"a\"", "license_key: \"a\"\nlogs:\n  journald:\n    enabled: true\n"},
		"off, with a comment": {"logs:\n  enabled: true\n  journald:\n    enabled: false   # why\n    units: []\n", "logs:\n  enabled: true\n  journald:\n    enabled: true   # why\n    units: []\n"},
		"no journald":         {"logs:\n    # files of the shop\n    files:\n      - path: /srv/*.log\nhost: {}\n", "logs:\n    # files of the shop\n    journald:\n      enabled: true\n    files:\n      - path: /srv/*.log\nhost: {}\n"},
		"no enabled":          {"logs:\n  journald:\n    units: [ssh.service]\n", "logs:\n  journald:\n    enabled: true\n    units: [ssh.service]\n"},
		"nothing under it":    {"logs:\n  journald:\n  files: []\n", "logs:\n  journald:\n    enabled: true\n  files: []\n"},
		"quoted elsewhere":    {"logs:\n  journald:\n    enabled:\n", "logs:\n  journald:\n    enabled: true\n"},
	} {
		out, err := setSystemLog([]byte(tc.in), true)
		if err != nil || string(out) != tc.want {
			t.Errorf("%s: %v\n%s\nwant\n%s", name, err, out, tc.want)
		}
	}
	for name, in := range map[string]string{"one line": "logs: {enabled: true}\n", "collection is off": "logs:\n  enabled: false\n"} {
		if out, err := setSystemLog([]byte(in), true); err == nil {
			t.Errorf("%s: changed into\n%s", name, out)
		}
	}
	// The file that packages install.
	out, err := setSystemLog(packaging.ConfigExample, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	if err := config.Parse(out, cfg); err != nil || !readsSystemLog(cfg) {
		t.Fatalf("%v, reads the log: %t", err, readsSystemLog(cfg))
	}
	if a, b := strings.Count(string(packaging.ConfigExample), "\n"), strings.Count(string(out), "\n"); a != b {
		t.Errorf("%d lines became %d", a, b)
	}
}

func TestSystemLogAutoLeavesWhatIsReadAlready(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the option is for Linux")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	files := "license_key: \"k\"\nlogs:\n  files:\n    - path: /var/log/auth.log\n"
	if err := os.WriteFile(path, []byte(files), 0o640); err != nil {
		t.Fatal(err)
	}
	if code := runConfigure(path, "", "", false, false, "auto"); code != 0 {
		t.Fatal(code)
	}
	if b, _ := os.ReadFile(path); string(b) != files {
		t.Errorf("changed:\n%s", b)
	}
	if code := runConfigure(path, "", "", false, false, "on"); code != 0 {
		t.Fatal(code)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "  journald:\n    enabled: true\n") {
		t.Errorf("not switched on:\n%s", b)
	}
}
