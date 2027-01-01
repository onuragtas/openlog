package sensor

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/pkgdb"
	"github.com/onuragtas/openlog/agents/security/internal/programs"
	"github.com/onuragtas/openlog/agents/security/internal/queue"
	"github.com/onuragtas/openlog/agents/security/internal/send"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	programsEvery = 5 * time.Minute
	// A report that says the same is the sign that it still is so.
	programsFull = time.Hour
	// programsShare is the part of the budget that hashing gets, and only while the sensor uses less than programsRoom of it all together.
	programsShare = 0.25
	programsRoom  = 0.7
)

// programLoop reports which programs the services of the host run (docs/contracts/program-origin.md §3). openlog compares them with what a CI built.
func (s *Sensor) programLoop(ctx context.Context) {
	if !s.cfg.Programs {
		return
	}
	db := &pkgdb.DB{} // the other loops use theirs at the same time
	c := &programs.Collector{Listed: db.Listed, Stamp: db.Stamp, Share: s.cfg.CPUPercent / 100 * programsShare}
	c.Pause = func(ctx context.Context, d time.Duration) {
		sleep(ctx, d)
		for !s.roomFor(programsRoom) && sleep(ctx, budgetTick) {
		}
	}
	var (
		last []byte
		at   time.Time
	)
	// After the files were read for the first time, and not at the same second on every host of a fleet.
	for wait := startGrace + rand.N(time.Minute); sleep(ctx, wait); wait = programsEvery {
		rep, err := c.Collect(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil { // silence, which openlog does not take for an answer
			s.log.Warn("running programs not read", "error", err)
			continue
		}
		now, err := json.Marshal(rep)
		if err != nil || bytes.Equal(now, last) && time.Since(at) < programsFull {
			continue
		}
		s.enqueue([]send.Event{{Kind: sensorevent.KindPrograms, At: time.Now(), Body: rep}}, queue.PriorityFiles)
		last, at = now, time.Now()
	}
}

// waitForRoom holds large files back while the sensor is busy with something else. Not forever: who keeps it busy must not be able to hide a file.
func (s *Sensor) waitForRoom(ctx context.Context) {
	for range 6 {
		if s.roomFor(programsRoom) || !sleep(ctx, budgetTick) {
			return
		}
	}
}

// roomFor reports whether the sensor gives up nothing and uses less than this part of its CPU budget, hashing included.
func (s *Sensor) roomFor(part float64) bool {
	s.stMu.Lock()
	defer s.stMu.Unlock()
	return s.level == 0 && s.cpu < part*s.cfg.CPUPercent
}
