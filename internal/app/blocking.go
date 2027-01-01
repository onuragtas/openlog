package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/firewall"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/synthetics"
)

// startBlocking enables /api/v1/security/blocks and /firewalls and returns the leader task that carries blocks out (docs/contracts/blocking.md,
// D-178). Nothing happens before an administrator sets up a firewall. It runs in the api and not in openlog-alert, because the settings of what an
// administrator may have openlog connect to are the api's.
func startBlocking(cfg config.Config, pool *pgxpool.Pool, store *security.Store, srv *api.Server, reg prometheus.Registerer, log *slog.Logger) []leaderTask {
	guard := outboundGuard(cfg.SyntheticsAllowPrivateNetworks(), synthetics.NewOwnServices(ownServices(cfg, pool)...))
	srv.SetBlocking(api.BlockingDeps{Guard: guard, Openlog: ownAddresses(cfg, net.DefaultResolver), Resolver: net.DefaultResolver, PublicURL: cfg.Alert.PublicURL})
	worker := security.NewBlocker(store, security.BlockerOptions{Instance: instanceID(), Guard: guard, Log: log.With("job", "security-firewalls"), Registerer: reg})
	return []leaderTask{{"security-firewalls", worker.Run}}
}

// outboundGuard applies the rules of synthetic checks to firewalls: an administrator of an organization chooses the address there too.
func outboundGuard(allowPrivate bool, own *synthetics.OwnServices) firewall.Guard {
	return func(a netip.Addr, port uint16) error {
		if !allowPrivate {
			if _, err := scantarget.CheckPublicAddr(a); err != nil {
				return errors.New("the address is not a public one, and this installation does not connect to private networks (OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS)")
			}
		}
		if own.Blocks(a, port) {
			return errors.New("this is one of openlog's own databases or internal ports, or a link-local address")
		}
		return nil
	}
}

// ownAddresses reports the addresses of this installation: its network interfaces, what its public names resolve to, and the proxies in front of it.
func ownAddresses(cfg config.Config, r scantarget.Resolver) func(context.Context, netip.Addr) bool {
	var proxies []netip.Prefix
	for _, v := range cfg.API.Auth.TrustedProxies {
		// Whoever trusts every address has not said that every address is a proxy of theirs.
		if p, err := firewall.ParseProtected([]string{v}); err == nil && len(p) == 1 && p[0].Bits() > 0 {
			proxies = append(proxies, p[0])
		}
	}
	var names []string
	for _, v := range []string{cfg.Alert.PublicURL, cfg.Onboarding.IngestPublicURL, cfg.Onboarding.IngestPublicGRPCURL} {
		if u, err := url.Parse(v); err == nil && u.Hostname() != "" {
			names = append(names, u.Hostname())
		}
	}
	return func(ctx context.Context, a netip.Addr) bool {
		if firewall.Contains(proxies, a) {
			return true
		}
		as, _ := net.InterfaceAddrs()
		for _, x := range as {
			if p, err := netip.ParsePrefix(x.String()); err == nil && p.Addr().Unmap() == a {
				return true
			}
		}
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		for _, n := range names {
			if x, err := netip.ParseAddr(strings.Trim(n, "[]")); err == nil {
				if x.Unmap() == a {
					return true
				}
				continue
			}
			found, _ := r.LookupNetIP(ctx, "ip", n)
			for _, x := range found {
				if x.Unmap() == a {
					return true
				}
			}
		}
		return false
	}
}
