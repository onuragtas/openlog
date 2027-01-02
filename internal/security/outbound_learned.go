package security

import (
	"context"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// The allowlist of outbound connections that starts by itself (docs/contracts/security-operations.md §8, D-185). Until D-185 a person had to go through what was learned and
// switch the alerts on, and who forgot had none. Now what a host connected to in its first week counts as allowed, is shown for review, and the first connection to somewhere
// else is a finding. Three things keep that from becoming a flood: an address next to a known one, a program that talked to many addresses anyway, and a limit to how many new
// addresses of one program are findings of their own.

const (
	// manyAddresses stands for the addresses of a program past maxSingleDestinations new ones in a day.
	manyAddresses = "many addresses"
	freshOutbound = 24 * time.Hour
	// freshDatagrams is the same for UDP, where a program that asks ever new servers would otherwise be a few findings every day.
	freshDatagrams = 30 * 24 * time.Hour
	learnedKept    = 5 * time.Minute
	learnedSettle  = 2 * time.Minute
)

type outboundKey struct {
	host, program string // stableProgram; host "" = any
	protocol      string // "" = TCP
	port          int
}

// Of UDP (D-190).
const (
	// anyPort stands for the port where many addresses of UDP are one finding.
	anyPort = "any"
	// maxDatagramRows bounds what is remembered of a program on a host. What comes after them is one entry, any address on any port.
	maxDatagramRows = 200

	storedUDP = sensorevent.ProtocolUDP + ":"
)

// storedDestination is how a destination stands in the database, which has no column for the protocol (0163_security_outbound_udp). splitStored reads it back.
func storedDestination(protocol, dest string) string {
	if protocol == sensorevent.ProtocolUDP {
		return storedUDP + dest
	}
	return dest
}

func splitStored(stored string) (protocol, dest string) {
	if dest, ok := strings.CutPrefix(stored, storedUDP); ok {
		return sensorevent.ProtocolUDP, dest
	}
	return "", stored
}

// portText is a port with its protocol as people read it: 443, or 443/udp.
func portText(protocol string, port int) string {
	s := strconv.Itoa(port)
	if protocol != "" {
		s += "/" + protocol
	}
	return s
}

// outboundKeyOf takes the high ports of UDP as one: programs that talk to each other, such as games, calls and file sharing, pick them by chance.
func outboundKeyOf(host, program, protocol string, port int) outboundKey {
	if protocol == sensorevent.ProtocolUDP && port > highPort {
		port = highPort
	}
	return outboundKey{host, stableProgram(program), protocol, port}
}

// learnedOutbound is what was connected to while learning.
type learnedOutbound struct {
	loadedAt time.Time
	cutoff   map[learner]time.Time
	dests    map[outboundKey]map[string]bool
	near     map[outboundKey]map[netip.Prefix]bool
	// ports are those a program used over UDP on a host (key without port). One that used many is told by others where to send.
	ports map[outboundKey]map[int]bool
}

// learner is a host and what it learns: its connections over TCP (protocol "") or over UDP, each from when the sensor first saw them.
type learner struct{ host, protocol string }

// neighborhood is the part of an address that the servers of one service share more often than not.
func neighborhood(dest string) (netip.Prefix, bool) {
	var a netip.Addr
	if p, err := netip.ParsePrefix(dest); err == nil {
		a = p.Addr()
	} else if a, err = netip.ParseAddr(dest); err != nil {
		return netip.Prefix{}, false
	}
	bits := 16
	if a.Is6() {
		bits = 32
	}
	p, err := a.Prefix(bits)
	return p, err == nil
}

func (l *learnedOutbound) add(host, program, protocol, dest string, port int) {
	for _, h := range []string{host, ""} {
		k := outboundKeyOf(h, program, protocol, port)
		if l.dests[k] == nil {
			l.dests[k], l.near[k] = map[string]bool{}, map[netip.Prefix]bool{}
		}
		l.dests[k][dest] = true
		if p, ok := neighborhood(dest); ok {
			l.near[k][p] = true
		}
	}
	if protocol == sensorevent.ProtocolUDP {
		k := outboundKeyOf(host, program, protocol, port)
		port, k.port = k.port, 0
		if l.ports[k] == nil {
			l.ports[k] = map[int]bool{}
		}
		l.ports[k][port] = true
	}
}

// covers reports whether the destination is like what was learned: on this host the same program with many addresses or with one nearby, on another host the very same one.
func (l *learnedOutbound) covers(host, program, protocol, dest string, port int) bool {
	k := outboundKeyOf(host, program, protocol, port)
	if used := l.ports[outboundKey{k.host, k.program, k.protocol, 0}]; len(used) > maxSingleDestinations || used[0] { // 0: more than maxDatagramRows
		return true
	}
	if len(l.dests[k]) > maxSingleDestinations || l.dests[k][dest] {
		return true
	}
	if p, ok := neighborhood(dest); ok && l.near[k][p] {
		return true
	}
	k.host = ""
	return l.dests[k][dest]
}

// learnedOutbound loads what was seen before each host's learning ended, and keeps it for a while: it does not change any more.
func (e *Engine) learnedOutbound(ctx context.Context, orgID string, learning map[learner]time.Time, now time.Time) (*learnedOutbound, error) {
	e.mu.Lock()
	l := e.learned[orgID]
	e.mu.Unlock()
	if l != nil && now.Sub(l.loadedAt) < learnedKept && !now.Before(l.loadedAt) {
		stale := false
		for who := range learning {
			// Around the end of the learning what belongs to it is still being written down.
			end, had := l.cutoff[who]
			stale = stale || !had || !end.After(now) && l.loadedAt.Before(end.Add(learnedSettle))
		}
		if !stale {
			return l, nil
		}
	}
	started, err := e.store.outboundStarted(ctx, orgID, now)
	if err != nil {
		return nil, err
	}
	l = &learnedOutbound{loadedAt: now, cutoff: map[learner]time.Time{}, dests: map[outboundKey]map[string]bool{}, near: map[outboundKey]map[netip.Prefix]bool{},
		ports: map[outboundKey]map[int]bool{}}
	for who, until := range learning {
		l.cutoff[who] = later(until, started)
	}
	rows, err := e.store.pool.Query(ctx, `SELECT host_id, program, destination, port, tool, first_seen FROM security_outbound_seen WHERE org_id = $1 AND destination NOT IN ('internal', 'udp:internal')`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			host, program, dest, tool string
			port                      int
			first                     time.Time
		)
		if err := rows.Scan(&host, &program, &dest, &port, &tool, &first); err != nil {
			return nil, err
		}
		// What a shell itself connected to is never normal.
		protocol, dest := splitStored(dest)
		if until, ok := l.cutoff[learner{host, protocol}]; ok && !first.After(until) && tool != sensorevent.ToolShell {
			l.add(host, program, protocol, dest, port)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.learned[orgID] = l
	e.mu.Unlock()
	return l, nil
}

// outboundStarted is when this version first looked at the connections of an organization.
func (s *Store) outboundStarted(ctx context.Context, orgID string, now time.Time) (time.Time, error) {
	var at time.Time
	err := s.pool.QueryRow(ctx, `INSERT INTO security_settings AS x (org_id, outbound_started_at) VALUES ($1, $2)
		ON CONFLICT (org_id) DO UPDATE SET outbound_started_at = coalesce(x.outbound_started_at, EXCLUDED.outbound_started_at) RETURNING outbound_started_at`, orgID, now).Scan(&at)
	return at.UTC(), err
}

// freshDestinations are the addresses that turned up in the last day, by program. Of UDP they are those of the last 30 days that nobody allowed and the host had not learned.
func (s *Store) freshDestinations(ctx context.Context, orgID string, now time.Time, policy *outboundPolicy) (map[outboundKey]map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id, program, destination, port, first_seen FROM security_outbound_seen WHERE org_id = $1
		AND (first_seen > $2 OR destination LIKE 'udp:%' AND (first_seen > $3 OR destination = 'udp:any' AND last_seen > $3))
		AND destination NOT IN ('internal', 'udp:internal')`, orgID, now.Add(-freshOutbound), now.Add(-freshDatagrams))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[outboundKey]map[string]bool{}
	for rows.Next() {
		var (
			host, program, dest string
			port                int
			first               time.Time
		)
		if err := rows.Scan(&host, &program, &dest, &port, &first); err != nil {
			return nil, err
		}
		protocol, dest := splitStored(dest)
		if protocol == sensorevent.ProtocolUDP {
			scope, ip := seenDestination(dest)
			if policy.allowed(host, program, protocol, scope, ip.String(), port, first) != "false" {
				continue
			}
		}
		k, name := freshKey(host, program, protocol, dest, port)
		if out[k] == nil {
			out[k] = map[string]bool{}
		}
		out[k][name] = true
	}
	return out, rows.Err()
}

// freshKey says what the new destinations of a program are counted by: over TCP the addresses on each port, over UDP the addresses and ports together, because there both change
// from one peer to the next.
func freshKey(host, program, protocol, dest string, port int) (outboundKey, string) {
	if protocol == sensorevent.ProtocolUDP {
		return outboundKey{host, stableProgram(program), protocol, 0}, netJoin(dest, strconv.Itoa(port))
	}
	return outboundKey{host, stableProgram(program), protocol, port}, dest
}

// manyDatagrams is what freshDestinations has of a program that is past maxDatagramRows.
var manyDatagrams = netJoin(DestinationAny, "0")

// fold names a new destination and its port, or all further ones of the program together when it has too many.
func (p *outboundPolicy) fold(host, program, protocol, dest string, port int) (string, string) {
	service := portText(protocol, port)
	if !p.learnedCounts {
		return dest, service
	}
	k, name := freshKey(host, program, protocol, dest, port)
	if p.fresh[k] == nil {
		p.fresh[k] = map[string]bool{}
	}
	if p.fresh[k][name] = true; len(p.fresh[k]) <= maxSingleDestinations && !p.fresh[k][manyDatagrams] {
		return dest, service
	}
	if protocol == sensorevent.ProtocolUDP {
		service = anyPort + "/" + protocol
	}
	return manyAddresses, service
}

// SetOutboundAlerts says whether a connection outside the allowlist is a finding, and whether what was learned belongs to the list. Without that only what a person allowed does.
func (s *Store) SetOutboundAlerts(ctx context.Context, orgID string, on, learned bool, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_settings (org_id, outbound_alerts, outbound_learned, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (org_id) DO UPDATE SET outbound_alerts = EXCLUDED.outbound_alerts, outbound_learned = EXCLUDED.outbound_learned, updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at`, orgID, on, on && learned, nullID(a.UserID), s.clock())
		audit(b, orgID, a, "security.outbound.alerts", "organization", orgID, map[string]any{"enabled": on, "learned": on && learned})
		return tx.SendBatch(ctx, b).Close()
	})
}
