package agent

import (
	"log/slog"
	"path/filepath"

	"github.com/onuragtas/openlog/agents/infra/internal/config"
	"github.com/onuragtas/openlog/libs/release/hostidentity"
)

// loadIdentity returns the host's signing key, creating it on the first start (docs/contracts/host-identity.md).
//
// Without a durable host id or a writable state directory it returns nil and the agent sends unsigned requests, as
// agents before this feature did: monitoring data matters more than its proof, and a throwaway key would claim the
// host id and lock out the next start.
func loadIdentity(cfg *config.Config, hostID string, durable bool, log *slog.Logger) *hostidentity.Key {
	if !cfg.Host.IdentityEnabled() {
		return nil
	}
	if !durable {
		log.Warn("requests are not signed: host.id does not survive a restart")
		return nil
	}
	key, created, err := hostidentity.LoadOrCreate(filepath.Join(cfg.StateDir, hostidentity.Subdir), hostID)
	switch {
	case key == nil:
		log.Error("requests are not signed: the host key cannot be read or stored", "error", err)
		return nil
	case err != nil:
		log.Error("host key file has unsafe permissions", "error", err)
	}
	if created {
		log.Info("host key created", "host_id", hostID, "fingerprint", key.Fingerprint())
	} else {
		log.Info("host key loaded", "host_id", hostID, "fingerprint", key.Fingerprint())
	}
	return key
}
