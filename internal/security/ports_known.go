package security

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// The known listening ports as people see them (docs/contracts/security-operations.md §7, D-185): a list, one marked as expected by hand, and one taken back.

// KnownPort is a port that is not new.
type KnownPort struct {
	ID               string
	HostID, HostName string // "" = every host
	Protocol         string
	Port             int    // 0 = every port above 32767 that the program takes
	Program          string // without its version numbers, which read "#"
	State            string // learned, reported or expected
	FirstSeen        time.Time
	LastSeen         time.Time
	DecidedByEmail   string
	Note             string
}

// PortFilter selects known ports.
type PortFilter struct {
	State  string // "" = any
	HostID string // the host's own and those of every host
	Query  string
	Limit  int
	Offset int
}

const knownPortSelect = `SELECT x.id::text, x.host_id, coalesce(h.host_name, ''), x.protocol, x.port, x.program, x.state, x.first_seen, x.last_seen, coalesce(u.email, ''), x.note
	FROM security_ports x LEFT JOIN users u ON u.id = x.decided_by` + hostNameJoin

func scanKnownPort(row pgx.CollectableRow) (KnownPort, error) {
	var p KnownPort
	return p, row.Scan(&p.ID, &p.HostID, &p.HostName, &p.Protocol, &p.Port, &p.Program, &p.State, &p.FirstSeen, &p.LastSeen, &p.DecidedByEmail, &p.Note)
}

// KnownPorts lists what people decided first, then what was learned, each by host and port.
func (s *Store) KnownPorts(ctx context.Context, orgID string, f PortFilter) ([]KnownPort, int, error) {
	const where = ` WHERE x.org_id = $1 AND x.state <> 'removed' AND ($2 = '' OR x.state = $2) AND ($3 = '' OR x.host_id IN ($3, '')) AND ($4 = '' OR position(lower($4) IN
		lower(concat_ws(' ', x.protocol, nullif(x.port, 0), x.program, x.host_id, h.host_name, x.note))) > 0)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_ports x`+hostNameJoin+where, orgID, f.State, f.HostID, f.Query).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, knownPortSelect+where+` ORDER BY x.state <> 'expected', coalesce(h.host_name, x.host_id), x.port, x.protocol, x.id LIMIT $5 OFFSET $6`,
		orgID, f.State, f.HostID, f.Query, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanKnownPort)
	return out, total, err
}

func newKnownPort(protocol string, port int, program string) (knownPort, error) {
	p := OpenPort{Protocol: orDefault(strings.ToLower(strings.TrimSpace(protocol)), "tcp"), Port: port, Program: strings.TrimSpace(program)}
	if p.Protocol != "tcp" && p.Protocol != "udp" {
		return knownPort{}, invalid("protocol", "must be tcp or udp")
	}
	if port < 0 || port > 65535 {
		return knownPort{}, invalid("port", "must be between 1 and 65535, or 0 for every port above %d", highPort-1)
	}
	if p.Program == "" || len(p.Program) > 600 || oneLine(p.Program, 600) != p.Program {
		return knownPort{}, invalid("program", "must be the path of a program, or %s and the name of a container image", imagePrefix)
	}
	return p.known(""), nil
}

// ExpectPort marks a port as expected on a host, or on every host (""). An open finding about it closes with the next look at the host's ports.
func (s *Store) ExpectPort(ctx context.Context, orgID, host, protocol string, port int, program, note string, a Actor) (*KnownPort, error) {
	k, err := newKnownPort(protocol, port, program)
	if err != nil {
		return nil, err
	}
	if host = strings.TrimSpace(host); len(host) > 256 || oneLine(host, 256) != host {
		return nil, invalid("host_id", "must be one line of at most 256 bytes")
	}
	if err := s.expectPort(ctx, orgID, host, k, note, a); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, knownPortSelect+` WHERE x.org_id = $1 AND x.host_id = $2 AND x.protocol = $3 AND x.port = $4 AND x.program = $5`, orgID, host, k.protocol, k.port, k.program)
	if err != nil {
		return nil, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, scanKnownPort)
	return &p, mapErr(err)
}

func (s *Store) expectPort(ctx context.Context, orgID, host string, k knownPort, note string, a Actor) error {
	now, note := s.clock(), Clean(note, 1000)
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_ports (org_id, host_id, protocol, port, program, state, first_seen, last_seen, decided_by, note) VALUES ($1, $2, $3, $4, $5, 'expected', $6, $6, $7, $8)
			ON CONFLICT (org_id, host_id, protocol, port, program) DO UPDATE SET state = 'expected', decided_by = EXCLUDED.decided_by, note = EXCLUDED.note`,
			orgID, host, k.protocol, k.port, k.program, now, nullID(a.UserID), note)
		lookAgain(b, orgID, host)
		audit(b, orgID, a, "security.port.expect", "host", orDefault(host, "*"), map[string]any{"port": k.label(k.program), "note": Clean(note, 500)})
		return tx.SendBatch(ctx, b).Close()
	})
}

// RemovePort takes a port back. On its host it is new the next time it is seen, also while the host still learns. One of every host is only no longer allowed there: a host that
// had learned it itself keeps it.
func (s *Store) RemovePort(ctx context.Context, orgID, id string, a Actor) error {
	if !validID(id) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var k knownPort
		if err := tx.QueryRow(ctx, `SELECT host_id, protocol, port, program FROM security_ports WHERE org_id = $1 AND id = $2 AND state <> 'removed' FOR UPDATE`, orgID, id).
			Scan(&k.host, &k.protocol, &k.port, &k.program); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		if k.host == "" {
			b.Queue(`DELETE FROM security_ports WHERE id = $1`, id)
		} else {
			b.Queue(`UPDATE security_ports SET state = 'removed', decided_by = NULL, note = '' WHERE id = $1`, id)
		}
		lookAgain(b, orgID, k.host)
		audit(b, orgID, a, "security.port.remove", "host", orDefault(k.host, "*"), map[string]any{"port": k.label(k.program)})
		return tx.SendBatch(ctx, b).Close()
	})
}

// lookAgain has the newest inventory judged once more, which otherwise happens when the next one arrives.
func lookAgain(b *pgx.Batch, orgID, host string) {
	b.Queue(`UPDATE security_port_hosts SET snapshot_at = snapshot_at - interval '1 second' WHERE org_id = $1 AND ($2 = '' OR host_id = $2)`, orgID, host)
}
