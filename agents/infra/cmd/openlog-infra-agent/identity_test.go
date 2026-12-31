package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

func TestRunIdentity(t *testing.T) {
	cfg := config.Default()
	cfg.StateDir = t.TempDir()
	var out, errOut bytes.Buffer
	if code := runIdentity(&out, &errOut, cfg); code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "no host key yet") {
		t.Fatalf("before the first start: %d %q %q", code, &out, &errOut)
	}
	k, _, err := hostidentity.LoadOrCreate(filepath.Join(cfg.StateDir, hostidentity.Subdir), "host-1")
	if err != nil {
		t.Fatal(err)
	}
	if code := runIdentity(&out, &errOut, cfg); code != 0 {
		t.Fatalf("exit code %d: %s", code, &errOut)
	}
	got := strings.Fields(strings.ReplaceAll(out.String(), "\n", " "))
	if !strings.Contains(out.String(), "host-1") || strings.Join(got[len(got)-16:], "") != k.Fingerprint() {
		t.Fatalf("output = %q", &out)
	}
}
