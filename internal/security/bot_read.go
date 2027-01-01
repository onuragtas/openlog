package security

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/mail/templates"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What the bot in the chat answers with (docs/contracts/security-operations.md §11, D-185), without AI and at once.

// MessageLanguage is the language of an organization's messages and answers.
func (s *Store) MessageLanguage(ctx context.Context, orgID string) (notify.Lang, error) {
	var own, locale string
	err := s.pool.QueryRow(ctx, `SELECT coalesce(s.language, ''), coalesce(o.locale, '') FROM organizations o LEFT JOIN security_settings s ON s.org_id = o.id WHERE o.id = $1`, orgID).Scan(&own, &locale)
	return notify.Lang(templates.Resolve(own, locale)), mapErr(err)
}

// Tenant is the tenant of an organization, which telemetry is stored under.
func (s *Store) Tenant(ctx context.Context, orgID string) (string, error) {
	var t string
	err := s.pool.QueryRow(ctx, `SELECT tenant_id FROM organizations WHERE id = $1`, orgID).Scan(&t)
	return t, mapErr(err)
}

// HostRef names a host.
type HostRef struct{ ID, Name string }

// FindHosts returns the host with this name or id, or else those whose name contains it, at most limit.
func (s *Store) FindHosts(ctx context.Context, orgID, q string, limit int) ([]HostRef, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT host_id, max(name) FROM (SELECT host_id, host_name AS name FROM agent_hosts WHERE org_id = $1
			UNION ALL SELECT host_id, host_name FROM security_sensors WHERE org_id = $1
			UNION ALL SELECT subject_id, subject_name FROM security_findings WHERE org_id = $1 AND subject_type = 'host' AND status <> 'resolved') x
		WHERE lower(host_id) = lower($2) OR position(lower($2) IN lower(name)) > 0 GROUP BY host_id
		ORDER BY bool_or(lower(name) = lower($2) OR lower(host_id) = lower($2)) DESC, max(name), host_id LIMIT $3`, orgID, q, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (HostRef, error) {
		var h HostRef
		return h, row.Scan(&h.ID, &h.Name)
	})
	if len(out) > 1 && (strings.EqualFold(out[0].Name, q) || strings.EqualFold(out[0].ID, q)) && !strings.EqualFold(out[1].Name, q) {
		out = out[:1]
	}
	for i := range out {
		out[i].Name = orDefault(out[i].Name, out[i].ID)
	}
	return out, err
}

// HostChange is a change of a host's inventory.
type HostChange struct {
	At             time.Time
	Category, Kind string
	Key            string
	// By is the package whose installation, upgrade or removal explains it.
	By string
}

// ClickHouseChanges reads inventory_changes through the tenant-scoped query layer.
type ClickHouseChanges struct{ DB *query.DB }

// HostChanges returns the newest changes of a host since the given time.
func (c ClickHouseChanges) HostChanges(ctx context.Context, tenantID, hostID string, since time.Time, limit int) ([]HostChange, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.InventoryChanges).Final().Columns("toUnixTimestamp64Nano(time) AS at", "category AS cat", "kind AS knd", "item_key AS ikey", "explained_by AS exby").
		Where("host_id = {host:String} AND time >= fromUnixTimestamp64Milli({since:Int64})").Param("host", hostID).Param("since", since.UnixMilli()).
		OrderBy("time DESC", "cat", "ikey").Limit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HostChange
	for rows.Next() {
		var (
			x  HostChange
			at int64
		)
		if err := rows.Scan(&at, &x.Category, &x.Kind, &x.Key, &x.By); err != nil {
			return nil, err
		}
		x.At = time.Unix(0, at).UTC()
		out = append(out, x)
	}
	return out, rows.Err()
}

// HostBackups is what the sensor of a host knows of its backups.
type HostBackups struct {
	Host     HostRef
	LookedAt time.Time
	// Error is why the check did not run to its end; nothing is then known to be right.
	Error    string
	Notes    []string
	Problems []Finding // open and acknowledged
}

var backupRules = []string{builtinPrefix + "posture-backup-failed", builtinPrefix + "posture-backup-stale", builtinPrefix + "posture-backup-missing", builtinPrefix + "posture-backup-readable"}

// Backups returns the backups of a host, or of every host with a sensor ("").
func (s *Store) Backups(ctx context.Context, orgID, host string) ([]HostBackups, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.host_id, coalesce(nullif(x.host_name, ''), p.host_id), p.reported_at, p.error, ARRAY(SELECT jsonb_array_elements_text(p.notes)) FROM security_posture p
		JOIN security_sensors x ON x.org_id = p.org_id AND x.host_id = p.host_id WHERE p.org_id = $1 AND p.check_name = $2 AND ($3 = '' OR p.host_id = $3) ORDER BY 2, 1 LIMIT 200`, orgID,
		sensorevent.CheckBackups, host)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (HostBackups, error) {
		var h HostBackups
		return h, row.Scan(&h.Host.ID, &h.Host.Name, &h.LookedAt, &h.Error, &h.Notes)
	})
	if err != nil {
		return nil, err
	}
	for i := range out {
		for _, rule := range backupRules {
			list, _, err := s.List(ctx, orgID, Filter{Statuses: []string{StatusOpen, StatusAcknowledged}, RuleID: rule, SubjectType: SubjectHost, SubjectID: out[i].Host.ID, Limit: 20})
			if err != nil {
				return nil, err
			}
			out[i].Problems = append(out[i].Problems, list...)
		}
	}
	return out, nil
}

// HostEvents are what the findings about a host saw since the given time, oldest first.
func (s *Store) HostEvents(ctx context.Context, orgID, hostID string, since time.Time) ([]AttackEvent, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.subject_type = 'host' AND f.subject_id = $2 AND f.last_seen_at >= $3
		ORDER BY f.last_seen_at DESC, f.id LIMIT 200`, orgID, hostID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	a := Attack{FirstSeenAt: since}
	for rows.Next() {
		f, err := scanFinding(rows)
		if err != nil {
			return nil, err
		}
		a.Members = append(a.Members, *f)
	}
	return a.Timeline(), rows.Err()
}

// AttackByPrefix finds an attack by the beginning of its id, which is what a chat shows.
func (s *Store) AttackByPrefix(ctx context.Context, orgID, prefix string) (*Attack, error) {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if len(prefix) < 6 || strings.Trim(prefix, "0123456789abcdef-") != "" {
		return nil, ErrNotFound
	}
	var id string
	if err := s.pool.QueryRow(ctx, `SELECT id::text FROM security_attacks WHERE org_id = $1 AND id::text LIKE $2 || '%' ORDER BY last_seen_at DESC LIMIT 1`, orgID, prefix).Scan(&id); err != nil {
		return nil, mapErr(err)
	}
	return s.Attack(ctx, orgID, id)
}

// hasFirewall reports whether an address can be blocked at all.
func (s *Store) hasFirewall(ctx context.Context, orgID string) (yes bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_firewalls WHERE org_id = $1 AND enabled)`, orgID).Scan(&yes)
	return yes, err
}
