package security

import (
	"context"
	"fmt"
	"time"
)

// Whether the protection itself works (docs/contracts/security-operations.md §4, D-185). openlog can take in and store data while nobody evaluates it or nobody is told; from
// outside that looks healthy. The heartbeat to an outside service stops then.

const (
	// stalledRules is how long ago the rules may have been evaluated last, and how far behind they may be. They run every minute, those over the sensor every ten seconds.
	stalledRules = 10 * time.Minute
	// stalledDelivery is how long a message may be due. One that failed and waits for another try, or for the end of a mute, is not due.
	stalledDelivery = 15 * time.Minute
)

// Stalled says what of the protection stands still, "" when nothing does. rules is false where the rules are switched off for the installation.
func (s *Store) Stalled(ctx context.Context, rules bool) (string, error) {
	now := s.clock()
	ago := func(at time.Time) string { return now.Sub(at).Truncate(time.Minute).String() }
	check := func(what, sql string, args ...any) (string, error) {
		var (
			n      int
			oldest *time.Time
		)
		if err := s.pool.QueryRow(ctx, sql, args...).Scan(&n, &oldest); err != nil {
			return "", fmt.Errorf("%s: %w", what, err)
		}
		if n == 0 || oldest == nil {
			return "", nil
		}
		return fmt.Sprintf(what, ago(*oldest)), nil
	}
	type probe struct {
		what, sql string
		limit     time.Duration
	}
	var probes []probe
	if rules {
		probes = append(probes,
			// The cursor says how far the logs were read; before the first run only the start is known.
			probe{"security rules are not evaluated: the last logs they saw are %s old", `SELECT count(*), min(least(coalesce(x.last_run_at, x.started_at), coalesce(x.cursor_at, x.started_at)))
				FROM security_rule_streams x JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
				WHERE x.stream = 'builtin' AND least(coalesce(x.last_run_at, x.started_at), coalesce(x.cursor_at, x.started_at)) < $1`, stalledRules},
			probe{"events of the security sensors are not evaluated: the last ones that were are %s old", `SELECT count(*), min(least(x.last_run_at, x.cursor_at))
				FROM security_sensor_streams x JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
				WHERE x.cursor_at IS NOT NULL AND least(x.last_run_at, x.cursor_at) < $1 AND EXISTS (SELECT 1 FROM security_sensors h WHERE h.org_id = x.org_id)`, stalledRules},
			probe{"security findings are not sent: one has been waiting for %s", `SELECT count(*), min(send_at) FROM security_notices n JOIN organizations o ON o.id = n.org_id AND o.deleted_at IS NULL
				WHERE n.send_at < $1`, stalledDelivery})
	}
	probes = append(probes, probe{"notifications are not delivered: one has been due for %s", `SELECT count(*), min(n.next_attempt_at) FROM alert_notifications n
		JOIN organizations o ON o.id = n.org_id AND o.deleted_at IS NULL WHERE n.status = 'pending' AND n.next_attempt_at < $1
		AND NOT EXISTS (SELECT 1 FROM alert_notifications p WHERE p.incident_id = n.incident_id AND p.channel_id IS NOT DISTINCT FROM n.channel_id AND p.seq < n.seq
			AND p.status IN ('pending', 'sending'))`, stalledDelivery})
	for _, p := range probes {
		if msg, err := check(p.what, p.sql, now.Add(-p.limit)); err != nil || msg != "" {
			return msg, err
		}
	}
	return "", nil
}
