package processor

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// HealthCheckName names CheckWrites in /readyz. The api leader looks for it in component_heartbeats.problem.
const HealthCheckName = "storage_writes"

const (
	// failingAfter is how long inserts fail before it is a problem: a ClickHouse restart is over sooner.
	failingAfter = 2 * time.Minute
	// stuckAfter is how long records may wait in Kafka with nothing stored, without any insert reporting an error.
	stuckAfter = 5 * time.Minute
)

// writeHealth answers whether data reaches ClickHouse. ClickHouse answers a ping when its disk is full, so the dependency check says
// nothing about it. An installation that receives nothing is healthy: only waiting data that is not stored counts.
type writeHealth struct {
	mu           sync.Mutex
	lastSuccess  time.Time
	failingSince time.Time // zero: the last insert worked
	lastErr      string
	waitingSince time.Time // zero: nothing waits in Kafka
	waiting      int64
}

func (w *writeHealth) succeeded(now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lastSuccess, w.failingSince, w.lastErr = now, time.Time{}, ""
	if !w.waitingSince.IsZero() {
		w.waitingSince = now // progress: start counting again
	}
}

func (w *writeHealth) failed(err error, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failingSince.IsZero() {
		w.failingSince = now
	}
	w.lastErr = err.Error()
}

func (w *writeHealth) observeLag(records int64, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.waiting = records
	switch {
	case records == 0:
		w.waitingSince = time.Time{}
	case w.waitingSince.IsZero():
		w.waitingSince = now
	}
}

func (w *writeHealth) check(now time.Time) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	last := "nothing has been stored since this process started"
	if !w.lastSuccess.IsZero() {
		last = "last successful write " + w.lastSuccess.UTC().Format(time.RFC3339)
	}
	if !w.failingSince.IsZero() && now.Sub(w.failingSince) >= failingAfter {
		msg := w.lastErr
		if r := []rune(msg); len(r) > 300 {
			msg = string(r[:300]) + "…"
		}
		return fmt.Errorf("writes to ClickHouse fail since %s (%s): %s", w.failingSince.UTC().Format(time.RFC3339), last, msg)
	}
	if !w.waitingSince.IsZero() && now.Sub(w.waitingSince) >= stuckAfter {
		return fmt.Errorf("%d records wait in Kafka and nothing is stored since %s (%s)", w.waiting, w.waitingSince.UTC().Format(time.RFC3339), last)
	}
	return nil
}

// CheckWrites reports that data does not reach ClickHouse. It is a health check of /readyz, not a readiness check.
func (p *Processor) CheckWrites(context.Context) error { return p.writes.check(p.now()) }
