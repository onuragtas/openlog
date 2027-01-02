package anomaly

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// holidays returns whether a bucket is on a day of one of the organization's holiday calendars; nil without one. The days are those of the time
// zones in which the organization's recurring mutes use the calendars. Without such a zone half a day on either side counts as well.
func (s *Store) holidays(ctx context.Context, orgID string) (func(int64) bool, error) {
	rows, _ := s.pool.Query(ctx, `SELECT DISTINCT d FROM alert_holiday_calendars c, unnest(c.dates) d WHERE c.org_id = $1`, orgID)
	dates, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(dates) == 0 {
		return nil, err
	}
	rows, _ = s.pool.Query(ctx, `SELECT DISTINCT coalesce(schedule->>'timezone', '') FROM alert_mutes WHERE org_id = $1 AND jsonb_array_length(coalesce(schedule->'holiday_calendar_ids', '[]'::jsonb)) > 0`, orgID)
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var zones []*time.Location
	for _, n := range names {
		if l, err := time.LoadLocation(n); err == nil && n != "" {
			zones = append(zones, l)
		}
	}
	return holidayFunc(dates, zones), nil
}

func holidayFunc(dates []string, zones []*time.Location) func(int64) bool {
	days := map[string]bool{}
	for _, d := range dates {
		days[d] = true
	}
	on := func(t time.Time) bool { return days[t.Format(time.DateOnly)] || days[t.Format("01-02")] }
	memo := map[int64]bool{} // by hour: every value asks for the same ones
	return func(b int64) bool {
		h := b / hour
		if v, ok := memo[h]; ok {
			return v
		}
		t, v := time.Unix(h*3600, 0).UTC(), false
		for _, z := range zones {
			v = v || on(t.In(z))
		}
		if len(zones) == 0 {
			v = on(t.Add(-12*time.Hour)) || on(t) || on(t.Add(12*time.Hour))
		}
		memo[h] = v
		return v
	}
}
