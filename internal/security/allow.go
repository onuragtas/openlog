package security

import (
	"context"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// "This is expected" for a new port or a new connection (docs/contracts/security-operations.md §7 and §8, D-185): the entry goes where the evaluation looks, and the findings it
// covers are closed.

// RuleNewPort learns from the inventory (ports.go).
const RuleNewPort = builtinPrefix + "host-new-port"

// Kinds of what AllowFinding can allow.
const (
	AllowPort     = "port"
	AllowOutbound = "outbound"
)

// AllowKind says what a finding can be marked as expected as; "" = nothing here.
func (f *Finding) AllowKind() string {
	if f.Source != SourceRules || f.Subject.Type != SubjectHost {
		return ""
	}
	switch f.RuleID {
	case RuleNewPort:
		if _, ok := portOfLabel(f.Item); ok {
			return AllowPort
		}
	case RuleOutbound:
		if _, ok := outboundOfItem(f.Item); ok {
			return AllowOutbound
		}
	}
	return ""
}

// portOfLabel reads knownPort.label back.
func portOfLabel(s string) (k knownPort, ok bool) {
	protocol, rest, ok := strings.Cut(s, " ")
	port, who, ok2 := strings.Cut(rest, " by ")
	if !ok || !ok2 || protocol != "tcp" && protocol != "udp" {
		return k, false
	}
	k.protocol = protocol
	if !strings.HasPrefix(port, "above ") {
		n, err := strconv.Atoi(port)
		if err != nil {
			return k, false
		}
		k.port = n
	}
	if image, is := strings.CutPrefix(who, "a container of "); is {
		who = imagePrefix + image
	} else if who == "an unknown program" {
		who = ""
	}
	k.program = Clean(stableProgram(who), 600)
	return k, true
}

// outboundOfItem reads the item of openlog.sensor-outbound back: "<program> to <destination>:<port>".
func outboundOfItem(s string) (r OutboundRule, ok bool) {
	i := strings.LastIndex(s, " to ")
	j := strings.LastIndexByte(s, ':')
	if i < 1 || j < i {
		return r, false
	}
	port, err := strconv.Atoi(s[j+1:])
	if err != nil {
		return r, false
	}
	r = OutboundRule{Program: s[:i], Destination: s[i+len(" to ") : j], Port: port, Decision: OutboundAllow}
	if r.Destination == manyAddresses {
		r.Destination = DestinationAny
	}
	return r, r.Destination != ""
}

// AllowFinding marks what a finding is about as expected, on its host or on every host, and closes the findings that covers. It returns how many those were.
func (s *Store) AllowFinding(ctx context.Context, orgID, id string, everyHost bool, note string, a Actor) (int, error) {
	f, err := s.Get(ctx, orgID, id)
	if err != nil {
		return 0, err
	}
	host := f.Subject.ID
	if everyHost {
		host = ""
	}
	item := f.Item
	switch f.AllowKind() {
	case AllowPort:
		k, _ := portOfLabel(f.Item)
		err = s.expectPort(ctx, orgID, host, k, note, a)
	case AllowOutbound:
		r, _ := outboundOfItem(f.Item)
		r.HostID, r.Note = host, note
		if r.Destination == DestinationAny {
			item = r.Program + " to *:" + strconv.Itoa(r.Port)
		}
		err = s.DecideOutbound(ctx, orgID, []OutboundRule{r}, a)
	default:
		return 0, ErrConflict
	}
	if err != nil {
		return 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT f.id::text FROM security_findings f WHERE f.org_id = $1 AND f.source = $2 AND f.rule_id = $3 AND f.item LIKE $4 AND f.subject_type = 'host'
		AND ($5 = '' OR f.subject_id = $5) AND f.status <> 'resolved' ORDER BY f.id LIMIT $6`, orgID, SourceRules, f.RuleID, likePattern(item), host, MaxBulk)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	closed, err := s.SetStatus(ctx, orgID, ids, StatusResolved, orDefault(Clean(note, 1000), "expected"), a)
	return len(closed), err
}

// expectPort marks a port as expected on a host, or on every host ("").
func (s *Store) expectPort(ctx context.Context, orgID, host string, k knownPort, note string, a Actor) error {
	now, note := s.clock(), Clean(note, 1000)
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_ports (org_id, host_id, protocol, port, program, state, first_seen, last_seen, decided_by, note) VALUES ($1, $2, $3, $4, $5, 'expected', $6, $6, $7, $8)
			ON CONFLICT (org_id, host_id, protocol, port, program) DO UPDATE SET state = 'expected', decided_by = EXCLUDED.decided_by, note = EXCLUDED.note`,
			orgID, host, k.protocol, k.port, k.program, now, nullID(a.UserID), note)
		audit(b, orgID, a, "security.port.expect", "host", orDefault(host, "*"), map[string]any{"port": k.label(k.program), "note": Clean(note, 500)})
		return tx.SendBatch(ctx, b).Close()
	})
}
