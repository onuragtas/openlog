package security

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// Settings are the security settings of one organization.
type Settings struct {
	// FixDays is how many days a finding of each severity may stay open. info has no target.
	FixDays map[string]int
	// ChannelIDs receive findings when no alert routing rule matches.
	ChannelIDs []string
	// NotifySeverity is the mildest severity that is sent at once; what is milder waits for the digest.
	NotifySeverity string
	DigestEnabled  bool
	DigestHour     int
	DigestTimezone string
	// DigestDaily sends the digest also when nothing is new, so that its absence says something.
	DigestDaily bool
	// DecoyUsers are SSH accounts that exist for an intruder only; Language that of the messages, "" = the organization's (options.go).
	DecoyUsers []string
	Language   string
	// LogKeepDays is how long the lines about logins, sudo and accounts are kept (log_keep.go).
	LogKeepDays int
}

// DefaultSettings are used until an organization changes them.
func DefaultSettings() *Settings {
	return &Settings{FixDays: map[string]int{SeverityCritical: 1, SeverityHigh: 7, SeverityMedium: 30, SeverityLow: 90}, ChannelIDs: []string{},
		NotifySeverity: SeverityHigh, DigestEnabled: true, DigestHour: 8, DigestTimezone: "UTC", DecoyUsers: []string{}, LogKeepDays: DefaultLogKeepDays}
}

// Settings returns the organization's settings.
func (s *Store) Settings(ctx context.Context, orgID string) (*Settings, error) {
	out := DefaultSettings()
	var c, h, m, l int
	err := s.pool.QueryRow(ctx, `SELECT fix_days_critical, fix_days_high, fix_days_medium, fix_days_low, channel_ids::text[], digest_enabled, digest_hour,
		digest_timezone, notify_severity FROM security_settings WHERE org_id = $1`, orgID).Scan(&c, &h, &m, &l, &out.ChannelIDs, &out.DigestEnabled, &out.DigestHour, &out.DigestTimezone, &out.NotifySeverity)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	out.FixDays = map[string]int{SeverityCritical: c, SeverityHigh: h, SeverityMedium: m, SeverityLow: l}
	return out, s.loadOptions(ctx, orgID, out)
}

// UpdateSettings replaces the organization's settings. An empty NotifySeverity keeps the stored one: an older console does not know it.
func (s *Store) UpdateSettings(ctx context.Context, orgID string, in Settings, a Actor) (*Settings, error) {
	for _, sev := range Severities[:4] {
		if d := in.FixDays[sev]; d < 1 || d > 365 {
			return nil, invalid("fix_days."+sev, "must be between 1 and 365")
		}
	}
	if in.NotifySeverity != "" && !slices.Contains(Severities[:4], in.NotifySeverity) {
		return nil, invalid("notify_severity", "must be one of critical, high, medium, low")
	}
	if in.DigestHour < 0 || in.DigestHour > 23 {
		return nil, invalid("digest_hour", "must be between 0 and 23")
	}
	if in.DigestTimezone == "" {
		in.DigestTimezone = "UTC"
	}
	if _, err := time.LoadLocation(in.DigestTimezone); err != nil || in.DigestTimezone == "Local" {
		return nil, invalid("digest_timezone", "unknown IANA time zone")
	}
	if err := in.normalizeOptions(); err != nil {
		return nil, err
	}
	ids := slices.Clone(in.ChannelIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > 20 {
		return nil, invalid("channel_ids", "at most 20 channels")
	}
	for _, id := range ids {
		if !validID(id) {
			return nil, invalid("channel_ids", "unknown channel")
		}
	}
	if ids == nil {
		ids = []string{}
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var known int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM alert_channels WHERE org_id = $1 AND id = ANY($2::uuid[])`, orgID, ids).Scan(&known); err != nil {
			return err
		}
		if known != len(ids) {
			return invalid("channel_ids", "unknown channel")
		}
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_settings (org_id, fix_days_critical, fix_days_high, fix_days_medium, fix_days_low, channel_ids, digest_enabled,
			digest_hour, digest_timezone, updated_by, updated_at, notify_severity) VALUES ($1, $2, $3, $4, $5, $6::uuid[], $7, $8, $9, $10, $11, coalesce(nullif($12, ''), 'high'))
			ON CONFLICT (org_id) DO UPDATE SET fix_days_critical = EXCLUDED.fix_days_critical, fix_days_high = EXCLUDED.fix_days_high,
			fix_days_medium = EXCLUDED.fix_days_medium, fix_days_low = EXCLUDED.fix_days_low, channel_ids = EXCLUDED.channel_ids,
			digest_enabled = EXCLUDED.digest_enabled, digest_hour = EXCLUDED.digest_hour, digest_timezone = EXCLUDED.digest_timezone,
			updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at, notify_severity = coalesce(nullif($12, ''), security_settings.notify_severity)`,
			orgID, in.FixDays[SeverityCritical], in.FixDays[SeverityHigh], in.FixDays[SeverityMedium], in.FixDays[SeverityLow], ids, in.DigestEnabled,
			in.DigestHour, in.DigestTimezone, nullID(a.UserID), s.clock(), in.NotifySeverity)
		in.queueOptions(b, orgID)
		audit(b, orgID, a, "security.settings.update", "organization", orgID, map[string]any{"notify_severity": in.NotifySeverity, "fix_days": in.FixDays, "channel_ids": ids,
			"digest_enabled": in.DigestEnabled, "digest_hour": in.DigestHour, "digest_timezone": in.DigestTimezone, "digest_daily": in.DigestDaily,
			"decoy_users": in.DecoyUsers, "language": in.Language, "log_keep_days": in.LogKeepDays})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.Settings(ctx, orgID)
}

// ScanScope is the state of one scope of an external scanner.
type ScanScope struct {
	Scanner        string
	Scope          string
	LastStatus     string
	LastStartedAt  *time.Time
	LastFinishedAt *time.Time
	LastCompleteAt *time.Time
	NextDueAt      *time.Time
	// Overdue: the announced next run has not come. NextDueAt is cleared once that was reported, the finding about it stays.
	Overdue bool
}

// ScanScopes lists what external scanners reported about, so that a scope without findings can be told from one nobody scans.
func (s *Store) ScanScopes(ctx context.Context, orgID string) ([]ScanScope, error) {
	rows, err := s.pool.Query(ctx, `SELECT scanner, scope, last_status, last_started_at, last_finished_at, last_complete_started_at, next_due_at,
		coalesce(next_due_at < now(), false) OR EXISTS (SELECT 1 FROM security_findings f WHERE f.org_id = x.org_id AND f.source = 'openlog'
			AND f.rule_id = 'openlog.scan-overdue' AND f.subject_id = x.scanner AND f.scope = 'scan:' || x.scanner || '/' || x.scope AND f.status <> 'resolved')
		FROM security_scan_scopes x WHERE org_id = $1 ORDER BY scanner, scope LIMIT 1000`, orgID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ScanScope, error) {
		var x ScanScope
		return x, row.Scan(&x.Scanner, &x.Scope, &x.LastStatus, &x.LastStartedAt, &x.LastFinishedAt, &x.LastCompleteAt, &x.NextDueAt, &x.Overdue)
	})
	if out == nil {
		out = []ScanScope{}
	}
	return out, err
}
