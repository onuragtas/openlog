package security

import (
	"testing"
	"time"
)

func TestWhenASystemLogIsMissing(t *testing.T) {
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	hourly := func(last time.Time, n int) SystemLogHours {
		x := SystemLogHours{Last: last}
		for i := range n {
			x.Hours = append(x.Hours, last.Truncate(time.Hour).Add(-time.Duration(i)*time.Hour))
		}
		return x
	}
	for name, tc := range map[string]struct {
		x     SystemLogHours
		known bool
		first time.Time
		want  string
	}{
		"just installed":                 {first: ago(30 * time.Minute)},
		"never, after an hour":           {first: ago(61 * time.Minute), want: SystemLogNever},
		"every hour, the next is due":    {x: hourly(ago(65*time.Minute), 24), known: true},
		"every hour, then nothing":       {x: hourly(ago(75*time.Minute), 24), known: true, want: SystemLogStopped},
		"four hours old, then nothing":   {x: hourly(ago(75*time.Minute), 4), known: true, want: SystemLogStopped},
		"twice a day":                    {x: SystemLogHours{Last: ago(11 * time.Hour), Hours: []time.Time{ago(11 * time.Hour), ago(23 * time.Hour)}}, known: true},
		"twice a day, and now for a day": {x: SystemLogHours{Last: ago(27 * time.Hour), Hours: []time.Time{ago(27 * time.Hour), ago(39 * time.Hour)}}, known: true, want: SystemLogStopped},
	} {
		if got := systemLogMissing(tc.x, tc.known, tc.first, now); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
