package main

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

// runIdentity is "-identity". It only reads: run by root before the service ever started, creating a key would leave a
// file the service account cannot open.
func runIdentity(stdout, stderr io.Writer, cfg *config.Config) int {
	keys, err := hostidentity.List(filepath.Join(cfg.StateDir, hostidentity.Subdir))
	if err != nil {
		fmt.Fprintln(stderr, "cannot read the host key (run as root or as the agent's user):", err)
		return 1
	}
	if len(keys) == 0 {
		fmt.Fprintln(stderr, "no host key yet: the agent creates it on its first start")
		return 1
	}
	for _, k := range keys {
		fmt.Fprintln(stdout, "host id:    ", k.HostID())
		fmt.Fprintln(stdout, "fingerprint:", k.Fingerprint())
	}
	return 0
}
