package api

import (
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// The audit of a database can be in order while its log never reaches openlog. That must not look clean.
func TestAWatchWithoutALogIsNotClean(t *testing.T) {
	now := time.Now()
	state := func(status string, line *time.Time, watch bool) string {
		c := &security.Check{State: &security.CheckRunState{StartedAt: now, LastLineAt: line, Result: customcheck.Result{Status: status, StartedAt: now}}}
		if watch {
			c.Definition.Watch = &security.DatabaseWatch{}
		} else {
			c.Definition.Query = &customcheck.Query{}
		}
		return checkResponse(c).State.Status
	}
	for _, tc := range []struct {
		status string
		line   *time.Time
		watch  bool
		want   string
	}{{"ok", nil, true, "no_log"}, {"ok", &now, true, "ok"}, {"violated", nil, true, "violated"}, {"ok", nil, false, "ok"}} {
		if got := state(tc.status, tc.line, tc.watch); got != tc.want {
			t.Errorf("%+v: %s", tc, got)
		}
	}
}
