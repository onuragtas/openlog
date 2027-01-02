package hostidentity

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	wire "github.com/onuragtas/openlog/libs/release/hostidentity"

	"github.com/onuragtas/openlog/internal/auth"
)

// maxPendingKeys bounds the undecided keys kept per host; the ones not seen for longest go first. Whoever holds a
// license key can create them.
const maxPendingKeys = 20

// PGStore implements IngestStore and ManagerStore on PostgreSQL (migrations/postgres/0111_host_identity.sql).
type PGStore struct{ pool *pgxpool.Pool }

var (
	_ IngestStore  = (*PGStore)(nil)
	_ ManagerStore = (*PGStore)(nil)
)

// NewPGStore wraps a pool.
func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---- ingest ----

// LoadOrg implements IngestStore.
func (s *PGStore) LoadOrg(ctx context.Context, tenantID string) (Org, error) {
	o := Org{Hosts: map[string]Binding{}}
	var mode string
	if err := s.pool.QueryRow(ctx, `SELECT id::text, host_identity_mode FROM organizations WHERE tenant_id = $1`, tenantID).
		Scan(&o.ID, &mode); err != nil {
		return Org{}, mapErr(err)
	}
	if o.Mode = Mode(mode); o.Mode == ModeOff {
		return o, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT host_id, public_key, status, secrets_allowed FROM host_identities WHERE org_id = $1`, o.ID)
	if err != nil {
		return Org{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id, status string
			key        []byte
			secrets    bool
		)
		if err := rows.Scan(&id, &key, &status, &secrets); err != nil {
			return Org{}, err
		}
		o.Hosts[id] = Binding{PublicKey: [32]byte(key), Status: status, Secrets: secrets}
	}
	return o, rows.Err()
}

// Enrol implements IngestStore. The primary key decides the race; the loser reads the winner's row.
func (s *PGStore) Enrol(ctx context.Context, h HostKey, key [32]byte, addr string, at time.Time) (Binding, error) {
	for range 3 {
		tag, err := s.pool.Exec(ctx, `INSERT INTO host_identities (org_id, host_id, public_key, enrolled_at, enrolled_from, last_verified_at)
			VALUES ($1, $2, $3, $4, $5, $4) ON CONFLICT (org_id, host_id) DO NOTHING`, h.OrgID, h.HostID, key[:], at, addr)
		if err != nil {
			return Binding{}, err
		}
		if tag.RowsAffected() == 1 {
			return Binding{PublicKey: key, Status: StatusActive}, nil
		}
		var (
			b      Binding
			stored []byte
		)
		err = s.pool.QueryRow(ctx, `SELECT public_key, status, secrets_allowed FROM host_identities WHERE org_id = $1 AND host_id = $2`, h.OrgID, h.HostID).
			Scan(&stored, &b.Status, &b.Secrets)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // removed between the two statements
		}
		if err != nil {
			return Binding{}, err
		}
		b.PublicKey = [32]byte(stored)
		return b, nil
	}
	return Binding{}, errors.New("host identity: binding keeps changing")
}

// WriteObservations implements IngestStore. Rows are written in key order, so replicas writing the same hosts wait for
// each other instead of deadlocking.
func (s *PGStore) WriteObservations(ctx context.Context, o Observations) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if len(o.Verified) > 0 {
			var orgs, hosts []string
			var at []time.Time
			for h, t := range o.Verified {
				orgs, hosts, at = append(orgs, h.OrgID), append(hosts, h.HostID), append(at, t)
			}
			// A row another replica is writing right now is as fresh as this one would make it.
			if _, err := tx.Exec(ctx, `WITH due AS (
					SELECT i.org_id, i.host_id, n.at
					FROM host_identities i JOIN unnest($1::uuid[], $2::text[], $3::timestamptz[]) AS n(org_id, host_id, at)
						ON i.org_id = n.org_id AND i.host_id = n.host_id
					WHERE i.last_verified_at IS NULL OR i.last_verified_at < n.at - interval '1 minute'
					FOR NO KEY UPDATE OF i SKIP LOCKED)
				UPDATE host_identities i SET last_verified_at = due.at FROM due
				WHERE i.org_id = due.org_id AND i.host_id = due.host_id`, orgs, hosts, at); err != nil {
				return fmt.Errorf("verified hosts: %w", err)
			}
		}
		if len(o.Candidates) > 0 {
			keys := sortedKeys(o.Candidates, func(a, b CandidateKey) int {
				if c := compareHost(a.HostKey, b.HostKey); c != 0 {
					return c
				}
				return slices.Compare(a.PublicKey[:], b.PublicKey[:])
			})
			var orgs, hosts, addrs []string
			var pubs [][]byte
			var counts []int64
			var first, last []time.Time
			for _, k := range keys {
				t := o.Candidates[k]
				orgs, hosts, pubs = append(orgs, k.OrgID), append(hosts, k.HostID), append(pubs, slices.Clone(k.PublicKey[:]))
				counts, first, last, addrs = append(counts, t.Count), append(first, t.First), append(last, t.Last), append(addrs, t.Addr)
			}
			// One writer per host at a time: replicas that do not see each other's rows would each keep maxPendingKeys of
			// their own. Taken in one order, and before any row of the two tables below, so writers cannot deadlock.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(k) FROM (
					SELECT DISTINCT hashtextextended('host_identity:' || org_id::text || ':' || host_id, 0) AS k
					FROM unnest($1::uuid[], $2::text[]) AS n(org_id, host_id) ORDER BY k) l`, orgs, hosts); err != nil {
				return fmt.Errorf("lock other keys: %w", err)
			}
			// A key that became the bound one since it was seen is not a candidate any more.
			if _, err := tx.Exec(ctx, `INSERT INTO host_identity_candidates AS c (org_id, host_id, public_key, requests, first_seen_at, last_seen_at, last_addr)
				SELECT n.org_id, n.host_id, n.public_key, n.requests, n.first_at, n.last_at, n.addr
				FROM unnest($1::uuid[], $2::text[], $3::bytea[], $4::bigint[], $5::timestamptz[], $6::timestamptz[], $7::text[])
					AS n(org_id, host_id, public_key, requests, first_at, last_at, addr)
				JOIN host_identities i ON i.org_id = n.org_id AND i.host_id = n.host_id AND i.public_key <> n.public_key
				ORDER BY n.org_id, n.host_id, n.public_key
				ON CONFLICT (org_id, host_id, public_key) DO UPDATE SET requests = c.requests + EXCLUDED.requests,
					last_seen_at = GREATEST(c.last_seen_at, EXCLUDED.last_seen_at), last_addr = EXCLUDED.last_addr`,
				orgs, hosts, pubs, counts, first, last, addrs); err != nil {
				return fmt.Errorf("other keys: %w", err)
			}
			if _, err := tx.Exec(ctx, `DELETE FROM host_identity_candidates c USING (
					SELECT org_id, host_id, public_key, row_number() OVER (PARTITION BY org_id, host_id ORDER BY last_seen_at DESC, public_key) AS n
					FROM host_identity_candidates
					WHERE status = 'pending' AND (org_id, host_id) IN (SELECT * FROM unnest($1::uuid[], $2::text[]))) x
				WHERE x.n > $3 AND c.org_id = x.org_id AND c.host_id = x.host_id AND c.public_key = x.public_key`,
				orgs, hosts, maxPendingKeys); err != nil {
				return fmt.Errorf("other keys: %w", err)
			}
		}
		if len(o.Failures) > 0 {
			keys := sortedKeys(o.Failures, func(a, b FailureKey) int {
				if c := compareHost(a.HostKey, b.HostKey); c != 0 {
					return c
				}
				return strings.Compare(a.Reason, b.Reason)
			})
			var orgs, hosts, reasons, addrs []string
			var counts []int64
			var first, last []time.Time
			for _, k := range keys {
				t := o.Failures[k]
				orgs, hosts, reasons = append(orgs, k.OrgID), append(hosts, k.HostID), append(reasons, k.Reason)
				counts, first, last, addrs = append(counts, t.Count), append(first, t.First), append(last, t.Last), append(addrs, t.Addr)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO host_identity_failures AS f (org_id, host_id, reason, requests, first_at, last_at, last_addr)
				SELECT n.org_id, n.host_id, n.reason, n.requests, n.first_at, n.last_at, n.addr
				FROM unnest($1::uuid[], $2::text[], $3::text[], $4::bigint[], $5::timestamptz[], $6::timestamptz[], $7::text[])
					AS n(org_id, host_id, reason, requests, first_at, last_at, addr)
				JOIN host_identities i ON i.org_id = n.org_id AND i.host_id = n.host_id
				ORDER BY n.org_id, n.host_id, n.reason
				ON CONFLICT (org_id, host_id, reason) DO UPDATE SET requests = f.requests + EXCLUDED.requests,
					last_at = GREATEST(f.last_at, EXCLUDED.last_at), last_addr = EXCLUDED.last_addr`,
				orgs, hosts, reasons, counts, first, last, addrs); err != nil {
				return fmt.Errorf("failed checks: %w", err)
			}
		}
		if len(o.Sensors) > 0 {
			keys := sortedKeys(o.Sensors, compareHost)
			var orgs, hosts, names []string
			var at []time.Time
			for _, k := range keys {
				c := o.Sensors[k]
				orgs, hosts, names, at = append(orgs, k.OrgID), append(hosts, k.HostID), append(names, c.HostName), append(at, c.At)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO security_sensors AS s (org_id, host_id, host_name, first_contact_at, last_contact_at)
				SELECT n.org_id, n.host_id, left(n.name, 300), n.at, n.at
				FROM unnest($1::uuid[], $2::text[], $3::text[], $4::timestamptz[]) AS n(org_id, host_id, name, at)
				JOIN organizations o ON o.id = n.org_id
				ORDER BY n.org_id, n.host_id
				ON CONFLICT (org_id, host_id) DO UPDATE SET last_contact_at = GREATEST(s.last_contact_at, EXCLUDED.last_contact_at),
					host_name = CASE WHEN EXCLUDED.host_name <> '' THEN EXCLUDED.host_name ELSE s.host_name END`, orgs, hosts, names, at); err != nil {
				return fmt.Errorf("sensors: %w", err)
			}
		}
		return nil
	})
}

// livenessGap: an ingest process that did not write for longer was not listening in between.
const livenessGap = time.Minute

// Alive implements LivenessStore.
func (s *PGStore) Alive(ctx context.Context, instance string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO ingest_liveness AS l (instance, since, last_at) VALUES ($1, $2, $2)
		ON CONFLICT (instance) DO UPDATE SET since = CASE WHEN l.last_at < $3 THEN EXCLUDED.since ELSE l.since END, last_at = EXCLUDED.last_at`,
		instance, at, at.Add(-livenessGap))
	return err
}

func compareHost(a, b HostKey) int {
	if c := strings.Compare(a.OrgID, b.OrgID); c != 0 {
		return c
	}
	return strings.Compare(a.HostID, b.HostID)
}

func sortedKeys[K comparable, V any](m map[K]V, cmp func(a, b K) int) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, cmp)
	return keys
}

// ---- administration ----

// Overview implements ManagerStore.
func (s *PGStore) Overview(ctx context.Context, orgID string, since time.Time) (Overview, error) {
	var (
		o    Overview
		mode string
	)
	err := s.pool.QueryRow(ctx, `SELECT o.host_identity_mode,
			(SELECT count(*) FROM host_identities i WHERE i.org_id = o.id AND i.status = 'active'),
			(SELECT count(*) FROM host_identities i WHERE i.org_id = o.id AND i.status = 'revoked'),
			(SELECT count(*) FROM host_identities i WHERE i.org_id = o.id AND i.status = 'active' AND NOT i.secrets_allowed),
			(SELECT count(DISTINCT c.host_id) FROM host_identity_candidates c WHERE c.org_id = o.id AND c.status = 'pending'),
			(SELECT count(DISTINCT f.host_id) FROM host_identity_failures f WHERE f.org_id = o.id AND f.last_at >= $2),
			(SELECT count(*) FROM agent_hosts h WHERE h.org_id = o.id AND h.last_sync_at >= $2
				AND NOT EXISTS (SELECT 1 FROM host_identities i WHERE i.org_id = h.org_id AND i.host_id = h.host_id))
		FROM organizations o WHERE o.id = $1`, orgID, since).
		Scan(&mode, &o.Active, &o.Revoked, &o.Unapproved, &o.Pending, &o.Failing, &o.Unenrolled)
	o.Mode = Mode(mode)
	return o, mapErr(err)
}

// SetMode implements ManagerStore.
func (s *PGStore) SetMode(ctx context.Context, orgID string, m Mode, a Actor, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var old string
		if err := tx.QueryRow(ctx, `SELECT host_identity_mode FROM organizations WHERE id = $1 FOR UPDATE`, orgID).Scan(&old); err != nil {
			return mapErr(err)
		}
		if old == string(m) {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE organizations SET host_identity_mode = $2 WHERE id = $1`, orgID, string(m)); err != nil {
			return err
		}
		return audit(ctx, tx, orgID, a, "host_identity.mode", "organization", orgID, map[string]any{"from": old, "to": string(m)}, at)
	})
}

// hostWhere selects hosts by state; "" is every host.
var hostWhere = map[string]string{
	"":           "true",
	"pending":    "EXISTS (SELECT 1 FROM host_identity_candidates c WHERE c.org_id = i.org_id AND c.host_id = i.host_id AND c.status = 'pending')",
	"failing":    "EXISTS (SELECT 1 FROM host_identity_failures f WHERE f.org_id = i.org_id AND f.host_id = i.host_id AND f.last_at >= $3)",
	"revoked":    "i.status = 'revoked'",
	"unapproved": "i.status = 'active' AND NOT i.secrets_allowed",
}

const hostCols = `i.host_id, COALESCE(h.host_name, ''), i.public_key, i.status, i.enrolled_at, i.enrolled_from,
	i.last_verified_at, i.approved_at, COALESCE(u.email, ''), i.revoked_at, i.secrets_allowed`

const hostFrom = ` FROM host_identities i
	LEFT JOIN agent_hosts h ON h.org_id = i.org_id AND h.host_id = i.host_id
	LEFT JOIN users u ON u.id = i.approved_by `

func scanHost(r pgx.Row) (Host, error) {
	var (
		h   Host
		key []byte
	)
	if err := r.Scan(&h.HostID, &h.HostName, &key, &h.Status, &h.EnrolledAt, &h.EnrolledFrom, &h.LastVerifiedAt, &h.ApprovedAt,
		&h.ApprovedBy, &h.RevokedAt, &h.PasswordsAllowed); err != nil {
		return h, mapErr(err)
	}
	h.Fingerprint = wire.Fingerprint(ed25519.PublicKey(key))
	return h, nil
}

// Hosts implements ManagerStore.
func (s *PGStore) Hosts(ctx context.Context, orgID string, f HostFilter) ([]Host, error) {
	where, ok := hostWhere[f.State]
	if !ok {
		return nil, fmt.Errorf("host identity: unknown state %q", f.State)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+hostCols+hostFrom+`
		WHERE i.org_id = $1 AND i.host_id > $2 AND ($3::timestamptz IS NOT NULL) AND `+where+`
			AND ($4 = '' OR position(lower($4) IN lower(i.host_id)) > 0 OR position(lower($4) IN lower(COALESCE(h.host_name, ''))) > 0)
		ORDER BY i.host_id LIMIT $5`, orgID, f.After, f.FailingSince, f.Query, f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Host
	for rows.Next() {
		h, err := scanHost(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.details(ctx, orgID, out)
}

// Host implements ManagerStore.
func (s *PGStore) Host(ctx context.Context, orgID, hostID string) (Host, error) {
	h, err := scanHost(s.pool.QueryRow(ctx, `SELECT `+hostCols+hostFrom+`WHERE i.org_id = $1 AND i.host_id = $2`, orgID, hostID))
	if err != nil {
		return h, err
	}
	hs := []Host{h}
	err = s.details(ctx, orgID, hs)
	return hs[0], err
}

// details fills the other keys and the failed checks of hosts.
func (s *PGStore) details(ctx context.Context, orgID string, hosts []Host) error {
	if len(hosts) == 0 {
		return nil
	}
	ids, at := make([]string, len(hosts)), map[string]*Host{}
	for i := range hosts {
		ids[i], at[hosts[i].HostID] = hosts[i].HostID, &hosts[i]
	}
	rows, err := s.pool.Query(ctx, `SELECT host_id, public_key, status, requests, first_seen_at, last_seen_at, last_addr
		FROM host_identity_candidates WHERE org_id = $1 AND host_id = ANY($2)
		ORDER BY host_id, status = 'pending' DESC, last_seen_at DESC, public_key`, orgID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id  string
			key []byte
			c   Candidate
		)
		if err := rows.Scan(&id, &key, &c.Status, &c.Requests, &c.FirstSeenAt, &c.LastSeenAt, &c.LastAddress); err != nil {
			return err
		}
		c.Fingerprint = wire.Fingerprint(ed25519.PublicKey(key))
		at[id].Candidates = append(at[id].Candidates, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows, err = s.pool.Query(ctx, `SELECT host_id, reason, requests, first_at, last_at, last_addr
		FROM host_identity_failures WHERE org_id = $1 AND host_id = ANY($2) ORDER BY host_id, last_at DESC, reason`, orgID, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id string
			f  Failure
		)
		if err := rows.Scan(&id, &f.Reason, &f.Requests, &f.FirstAt, &f.LastAt, &f.LastAddress); err != nil {
			return err
		}
		at[id].Failures = append(at[id].Failures, f)
	}
	return rows.Err()
}

// lockHost locks the binding, the first step of every decision about a host.
func lockHost(ctx context.Context, tx pgx.Tx, orgID, hostID string) (Binding, error) {
	var (
		b   Binding
		key []byte
	)
	err := tx.QueryRow(ctx, `SELECT public_key, status FROM host_identities WHERE org_id = $1 AND host_id = $2 FOR UPDATE`, orgID, hostID).
		Scan(&key, &b.Status)
	if err != nil {
		return b, mapErr(err)
	}
	b.PublicKey = [32]byte(key)
	return b, nil
}

// Approve implements ManagerStore.
func (s *PGStore) Approve(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		old, err := lockHost(ctx, tx, orgID, hostID)
		if err != nil {
			return err
		}
		// The key in force: bound by first use, and now vouched for by a person.
		if wire.Fingerprint(old.PublicKey[:]) == fingerprint && old.Status == StatusActive {
			if _, err := tx.Exec(ctx, `UPDATE host_identities SET secrets_allowed = true, approved_by = $3, approved_at = $4
				WHERE org_id = $1 AND host_id = $2`, orgID, hostID, a.userID(), at); err != nil {
				return err
			}
			return audit(ctx, tx, orgID, a, "host_identity.approve", "host", hostID, map[string]any{"fingerprint": fingerprint}, at)
		}
		var (
			key  []byte
			addr string
		)
		if err := tx.QueryRow(ctx, `DELETE FROM host_identity_candidates
			WHERE org_id = $1 AND host_id = $2 AND encode(sha256(public_key), 'hex') = $3
			RETURNING public_key, last_addr`, orgID, hostID, fingerprint).Scan(&key, &addr); err != nil {
			return mapErr(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE host_identities SET public_key = $3, status = 'active', enrolled_at = $4, enrolled_from = $5,
				last_verified_at = NULL, approved_by = $6, approved_at = $4, revoked_at = NULL, secrets_allowed = true
			WHERE org_id = $1 AND host_id = $2`, orgID, hostID, key, at, addr, a.userID()); err != nil {
			return err
		}
		// The previous key stays on record: a clone or a thief using it afterwards shows up as such, not as new.
		status := CandidateReplaced
		if old.Status == StatusRevoked {
			status = CandidateRejected
		}
		if _, err := tx.Exec(ctx, `INSERT INTO host_identity_candidates (org_id, host_id, public_key, status, first_seen_at, last_seen_at, decided_by, decided_at)
			VALUES ($1, $2, $3, $4, $5, $5, $6, $5)
			ON CONFLICT (org_id, host_id, public_key) DO UPDATE SET status = EXCLUDED.status, decided_by = EXCLUDED.decided_by, decided_at = EXCLUDED.decided_at`,
			orgID, hostID, old.PublicKey[:], status, at, a.userID()); err != nil {
			return err
		}
		// These counts were about the key that has just been accepted.
		if _, err := tx.Exec(ctx, `DELETE FROM host_identity_failures WHERE org_id = $1 AND host_id = $2 AND reason IN ($3, $4)`,
			orgID, hostID, wire.ReasonKeyMismatch, wire.ReasonRevoked); err != nil {
			return err
		}
		return audit(ctx, tx, orgID, a, "host_identity.approve", "host", hostID, map[string]any{
			"fingerprint": fingerprint, "previous_fingerprint": wire.Fingerprint(old.PublicKey[:])}, at)
	})
}

// Reject implements ManagerStore.
func (s *PGStore) Reject(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE host_identity_candidates SET status = 'rejected', decided_by = $4, decided_at = $5
			WHERE org_id = $1 AND host_id = $2 AND encode(sha256(public_key), 'hex') = $3`, orgID, hostID, fingerprint, a.userID(), at)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, orgID, a, "host_identity.reject", "host", hostID, map[string]any{"fingerprint": fingerprint}, at)
	})
}

// Revoke implements ManagerStore.
func (s *PGStore) Revoke(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		b, err := lockHost(ctx, tx, orgID, hostID)
		if err != nil {
			return err
		}
		if wire.Fingerprint(b.PublicKey[:]) != fingerprint {
			return ErrChanged
		}
		if b.Status == StatusRevoked {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE host_identities SET status = 'revoked', revoked_at = $3 WHERE org_id = $1 AND host_id = $2`,
			orgID, hostID, at); err != nil {
			return err
		}
		return audit(ctx, tx, orgID, a, "host_identity.revoke", "host", hostID, map[string]any{"fingerprint": fingerprint}, at)
	})
}

// Forget implements ManagerStore.
func (s *PGStore) Forget(ctx context.Context, orgID, hostID string, a Actor, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var key []byte
		if err := tx.QueryRow(ctx, `DELETE FROM host_identities WHERE org_id = $1 AND host_id = $2 RETURNING public_key`, orgID, hostID).
			Scan(&key); err != nil {
			return mapErr(err)
		}
		return audit(ctx, tx, orgID, a, "host_identity.forget", "host", hostID, map[string]any{"fingerprint": wire.Fingerprint(key)}, at)
	})
}

// audit writes in the transaction of the change: one is never stored without the other.
func audit(ctx context.Context, tx pgx.Tx, orgID string, a Actor, action, targetType, targetID string, details map[string]any, at time.Time) error {
	b, err := json.Marshal(auth.WithDevice(details, a.Device, a.Elevated))
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_log (org_id, actor_user_id, actor_email, actor_api_key_id, actor_api_key_name,
			action, target_type, target_id, details, ip, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb, $10, $11)`,
		orgID, a.userID(), a.Email, uuidOrNil(a.APIKeyID), a.APIKeyName, action, targetType, targetID, string(b), a.IP, at)
	return err
}

func (a Actor) userID() *string { return uuidOrNil(a.UserID) }

func uuidOrNil(id string) *string {
	if _, err := uuid.Parse(id); err != nil {
		return nil
	}
	return &id
}
