package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/onuragtas/openlog/internal/migrate/phase"
)

// UpsertHeartbeat records that an instance is alive (component_heartbeats). last_seen uses the
// database clock so instances with skewed clocks are compared fairly.
//
// problem is what is wrong with the instance, "" for nothing. Before migration 0124 the column does not exist: an instance has to count
// as alive then too, because the contract migrations wait for it.
func UpsertHeartbeat(ctx context.Context, q Querier, in phase.Instance, problem string) error {
	if r := []rune(problem); len(r) > 2000 {
		problem = string(r[:2000])
	}
	_, err := q.Exec(ctx, `INSERT INTO component_heartbeats (component, instance_id, version, started_at, last_seen, problem)
		VALUES ($1, $2, $3, $4, now(), $5)
		ON CONFLICT (component, instance_id) DO UPDATE SET version = EXCLUDED.version, last_seen = now(), problem = EXCLUDED.problem`,
		in.Component, in.InstanceID, in.Version, ts(in.StartedAt), problem)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "42703" { // undefined_column
		_, err = q.Exec(ctx, `INSERT INTO component_heartbeats (component, instance_id, version, started_at, last_seen)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (component, instance_id) DO UPDATE SET version = EXCLUDED.version, last_seen = now()`,
			in.Component, in.InstanceID, in.Version, ts(in.StartedAt))
	}
	return err
}

// InstanceHealth is a running process and what is wrong with it. Problem is nil when it did not say (an older release).
type InstanceHealth struct {
	Component  string
	InstanceID string
	Problem    *string
}

// InstancesHealth returns the instances seen within window.
func InstancesHealth(ctx context.Context, q Querier, window time.Duration) ([]InstanceHealth, error) {
	rows, err := q.Query(ctx, `SELECT component, instance_id, problem FROM component_heartbeats
		WHERE last_seen > now() - make_interval(secs => $1) ORDER BY component, instance_id`, window.Seconds())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (InstanceHealth, error) {
		var i InstanceHealth
		return i, r.Scan(&i.Component, &i.InstanceID, &i.Problem)
	})
}

// DeleteHeartbeat removes an instance's row when it stops gracefully.
func DeleteHeartbeat(ctx context.Context, q Querier, component, instanceID string) error {
	_, err := q.Exec(ctx, "DELETE FROM component_heartbeats WHERE component = $1 AND instance_id = $2", component, instanceID)
	return err
}

// LiveInstances returns instances seen within phase.LiveWindow, ordered by component.
func LiveInstances(ctx context.Context, q Querier) ([]phase.Instance, error) {
	rows, err := q.Query(ctx, `SELECT component, instance_id, version, started_at, last_seen FROM component_heartbeats
		WHERE last_seen > now() - make_interval(secs => $1) ORDER BY component, instance_id`, phase.LiveWindow.Seconds())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []phase.Instance{}
	for rows.Next() {
		var in phase.Instance
		if err := rows.Scan(&in.Component, &in.InstanceID, &in.Version, &in.StartedAt, &in.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

// PruneHeartbeats deletes rows not seen for olderThan.
func PruneHeartbeats(ctx context.Context, q Querier, olderThan time.Duration) (int64, error) {
	tag, err := q.Exec(ctx, "DELETE FROM component_heartbeats WHERE last_seen < now() - make_interval(secs => $1)", olderThan.Seconds())
	return tag.RowsAffected(), err
}

// GetSystemState decodes the system_state document key into dst. found is false when absent.
func GetSystemState(ctx context.Context, q Querier, key string, dst any) (updatedAt time.Time, found bool, err error) {
	var raw []byte
	err = q.QueryRow(ctx, "SELECT value, updated_at FROM system_state WHERE key = $1", key).Scan(&raw, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return updatedAt, true, json.Unmarshal(raw, dst)
}

// PutSystemState stores v as the system_state document key.
func PutSystemState(ctx context.Context, q Querier, key string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `INSERT INTO system_state (key, value, updated_at) VALUES ($1, $2::jsonb, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, key, string(b))
	return err
}
