package security

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Connections from the internet that reach a host directly (docs/contracts/security-sensor.md §5, D-186). A host that is meant to be behind a proxy or a CDN is reached by
// their addresses only; who knows its own address goes around them, and around everything they check. openlog cannot know which hosts are meant to be public, so nothing is
// a finding until an administrator has said who is expected.

// CategoryInbound are connections a program of a host accepted. Built-in rules only.
const CategoryInbound = "inbound_connection"

const maxInboundExpected = 500

// InboundSettings say who is expected.
type InboundSettings struct {
	Alerts bool
	// Expected are entries "ADDRESS [PORT] [HOST]": an address, a network or any.
	Expected []string
}

type inboundRule struct {
	from netip.Prefix // not valid = any
	port int          // 0 = every port
	host string       // id or name, lower case; "" = every host
}

func parseInbound(s string) (inboundRule, error) {
	var r inboundRule
	w := strings.Fields(s)
	if len(w) == 0 || len(w) > 3 {
		return r, invalid("expected", "%q: must be ADDRESS [PORT] [HOST]", s)
	}
	if !strings.EqualFold(w[0], DestinationAny) {
		p, err := netip.ParsePrefix(w[0])
		if err != nil {
			a, err := netip.ParseAddr(w[0])
			if err != nil {
				return r, invalid("expected", "%q is not an address, a network or any", w[0])
			}
			p = netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen())
		}
		r.from = p.Masked()
	}
	w = w[1:]
	if len(w) > 0 {
		if n, err := strconv.Atoi(w[0]); err == nil {
			if n < 1 || n > 65535 {
				return r, invalid("expected", "%q: the port must be between 1 and 65535", s)
			}
			r.port, w = n, w[1:]
		}
	}
	if len(w) > 1 || len(w) == 1 && len(w[0]) > 300 {
		return r, invalid("expected", "%q: must be ADDRESS [PORT] [HOST]", s)
	}
	if len(w) == 1 {
		r.host = strings.ToLower(w[0])
	}
	if !r.from.IsValid() && r.port == 0 && r.host == "" {
		return r, invalid("expected", "any without a port or a host expects everybody; switch the alerts off instead")
	}
	return r, nil
}

func (r *inboundRule) covers(ip netip.Prefix, port int, hostID, hostName string) bool {
	return (r.port == 0 || r.port == port) && (r.host == "" || r.host == strings.ToLower(hostID) || r.host == strings.ToLower(hostName)) &&
		(!r.from.IsValid() || r.from.Bits() <= ip.Bits() && r.from.Contains(ip.Addr()))
}

// inboundPolicy is InboundSettings as the evaluation needs it.
type inboundPolicy struct {
	alerts bool
	rules  []inboundRule
}

// unexpected are the sources nobody expects. One that cannot be read is not one of them.
func (p *inboundPolicy) unexpected(x *sensorevent.Inbound, hostID, hostName string) []sensorevent.InboundSource {
	var out []sensorevent.InboundSource
	for _, s := range x.Sources {
		ip, err := netip.ParsePrefix(s.IP)
		if err != nil {
			a, err := netip.ParseAddr(s.IP)
			if err != nil {
				continue
			}
			ip = netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen())
		}
		if !slices.ContainsFunc(p.rules, func(r inboundRule) bool { return r.covers(ip, int(x.Port), hostID, hostName) }) {
			out = append(out, s)
		}
	}
	return out
}

// Inbound returns the settings.
func (s *Store) Inbound(ctx context.Context, orgID string) (InboundSettings, error) {
	x := InboundSettings{Expected: []string{}}
	rows, err := s.pool.Query(ctx, `SELECT inbound_alerts, inbound_expected FROM security_settings WHERE org_id = $1`, orgID)
	if err != nil {
		return x, err
	}
	_, err = pgx.ForEachRow(rows, []any{&x.Alerts, &x.Expected}, func() error { return nil })
	return x, err
}

// SetInbound replaces them.
func (s *Store) SetInbound(ctx context.Context, orgID string, in InboundSettings, a Actor) (InboundSettings, error) {
	out := InboundSettings{Alerts: in.Alerts, Expected: []string{}}
	for _, e := range in.Expected {
		if e = strings.Join(strings.Fields(e), " "); e == "" || slices.Contains(out.Expected, e) {
			continue
		}
		if _, err := parseInbound(e); err != nil {
			return out, err
		}
		out.Expected = append(out.Expected, e)
	}
	if len(out.Expected) > maxInboundExpected {
		return out, invalid("expected", "at most %d entries", maxInboundExpected)
	}
	return out, s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_settings (org_id, inbound_alerts, inbound_expected, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (org_id) DO UPDATE SET inbound_alerts = EXCLUDED.inbound_alerts, inbound_expected = EXCLUDED.inbound_expected,
				updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`, orgID, out.Alerts, out.Expected, nullID(a.UserID), s.clock())
		audit(b, orgID, a, "security.inbound.update", "organization", orgID, map[string]any{"alerts": out.Alerts, "expected": len(out.Expected)})
		return tx.SendBatch(ctx, b).Close()
	})
}

func (s *Store) inboundPolicy(ctx context.Context, orgID string) (*inboundPolicy, error) {
	x, err := s.Inbound(ctx, orgID)
	p := &inboundPolicy{alerts: x.Alerts}
	for _, e := range x.Expected {
		if r, err := parseInbound(e); err == nil { // written by a newer version
			p.rules = append(p.rules, r)
		}
	}
	return p, err
}

// inboundObservations make one finding of a program and port, however many addresses came.
func (s *sensorRun) inboundObservations(r *SensorRow) []Observation {
	var x sensorevent.Inbound
	if s.inbound == nil || !s.inbound.alerts || json.Unmarshal([]byte(r.Detail), &x) != nil || x.Port == 0 {
		return nil
	}
	list := s.inbound.unexpected(&x, r.HostID, r.HostName)
	if len(list) == 0 {
		return nil
	}
	n, names := uint64(0), []string{}
	slices.SortStableFunc(list, func(a, b sensorevent.InboundSource) int { return int(min(b.Count, 1<<30)) - int(min(a.Count, 1<<30)) })
	for i, a := range list {
		if n += a.Count; i < 20 {
			names = append(names, a.IP)
		}
	}
	program, port := orDefault(x.Program, "a program that has ended"), strconv.Itoa(int(x.Port))
	what := "addresses that are not expected"
	if len(list) == 1 {
		what = "address that is not expected"
	}
	text := fmt.Sprintf("%d %s connected to %s on port %s (%d connections): %s", len(list), what, program, port, n, strings.Join(names, ", "))
	if len(list) > len(names) {
		text += fmt.Sprintf(" and %d more", len(list)-len(names))
	}
	e := newEvent(CategoryInbound, r, map[string]string{"Image": program, "Port": port, "Container": yes(x.Container)})
	// Not the address: one of many would tie this finding to whatever else it did.
	e.context = map[string]string{CtxProcess: x.Program}
	return s.match(&e, text)
}

// InboundSeen is what reached one program of a host in the last day.
type InboundSeen struct {
	HostID, HostName, Program string
	Port                      int
	Connections               int64
	// Unexpected are the addresses no entry covers, at most maxInboundShown of them; UnexpectedCount counts all.
	Unexpected      []string
	UnexpectedCount int
	LastAt          time.Time
}

const (
	maxInboundShown = 10
	maxInboundRows  = 20_000
)

// InboundSeen sums up the reports of the last day, so that an administrator sees what the alerts would say before switching them on.
func (x InboundSettings) Seen(ctx context.Context, sc *query.Scope, now time.Time) ([]InboundSeen, error) {
	p := &inboundPolicy{}
	for _, e := range x.Expected {
		if r, err := parseInbound(e); err == nil {
			p.rules = append(p.rules, r)
		}
	}
	rows, err := sc.Query(ctx, sc.From(query.SecurityEvents).Columns("host_id AS hid", "host_name AS hname", "toUnixTimestamp64Milli(timestamp) AS ts", "detail AS d").
		Where("kind = {kind:String}").Param("kind", sensorevent.KindInbound).
		Where("timestamp >= fromUnixTimestamp64Milli({since:Int64})").Param("since", now.Add(-24*time.Hour).UnixMilli()).OrderBy("ts DESC").Limit(maxInboundRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct {
		host, program string
		port          uint16
	}
	sums, others := map[key]*InboundSeen{}, map[key]map[string]bool{}
	for rows.Next() {
		var (
			host, name, detail string
			ts                 int64
			in                 sensorevent.Inbound
		)
		if err := rows.Scan(&host, &name, &ts, &detail); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(detail), &in) != nil {
			continue
		}
		k := key{host, in.Program, in.Port}
		s := sums[k]
		if s == nil {
			s = &InboundSeen{HostID: host, HostName: name, Program: in.Program, Port: int(in.Port), LastAt: time.UnixMilli(ts).UTC(), Unexpected: []string{}}
			sums[k], others[k] = s, map[string]bool{}
		}
		s.Connections += int64(min(in.Connections, 1<<50))
		for _, a := range p.unexpected(&in, host, name) {
			if others[k][a.IP] = true; len(others[k]) > 100_000 {
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]InboundSeen, 0, len(sums))
	for k, s := range sums {
		s.UnexpectedCount = len(others[k])
		if all := sortedKeys(others[k]); len(all) > 0 {
			s.Unexpected = all[:min(len(all), maxInboundShown)]
		}
		out = append(out, *s)
	}
	slices.SortFunc(out, func(a, b InboundSeen) int {
		if a.UnexpectedCount != b.UnexpectedCount {
			return b.UnexpectedCount - a.UnexpectedCount
		}
		return strings.Compare(a.HostName+a.Program+strconv.Itoa(a.Port), b.HostName+b.Program+strconv.Itoa(b.Port))
	})
	return out[:min(len(out), 200)], nil
}
