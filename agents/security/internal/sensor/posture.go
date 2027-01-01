package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/config"
	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/agents/security/internal/posture"
	"github.com/onuragtas/openlog/agents/security/internal/queue"
	"github.com/onuragtas/openlog/agents/security/internal/send"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

const (
	// The checks wait until the files were read for the first time, which costs the most.
	checksStart = time.Minute
	checksTick  = time.Minute
	checkAgain  = 10 * time.Minute // after a bad moment
	// A result that did not change is repeated this often, for a server that lost it or learned to read it since.
	checkRepeat = 6 * time.Hour
	// The checks get between 0.1% and 0.3% of a CPU, as much as the rest leaves. The walk for setuid programs fills what is left up to 60% of the limit
	// (files.AdaptDeepShare), so this gives way only above that.
	minCheckShare = 0.001
	maxCheckShare = 0.003
)

func (s *Sensor) checksFile() string { return filepath.Join(s.cfg.StateDir, "checks.json") }

// postureLoop runs the checks of how the host is set up, one after the other on one thread, whose CPU time is what is rationed.
func (s *Sensor) postureLoop(ctx context.Context) {
	if !s.cfg.Checks || !sleep(ctx, checksStart) {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	share := maxCheckShare
	h := s.checkedHost()
	h.SelfRead = readsItself(ctx, s.cfg.Decoys, s.cfg.Watched)
	h.Pace = posture.Pacer(ctx, func() float64 {
		s.stMu.Lock()
		used := s.cpu
		s.stMu.Unlock()
		share = checkShare(share, used, s.cfg.CPUPercent)
		return share
	})
	type told struct {
		last sensorevent.Posture
		at   time.Time
		due  time.Time
	}
	state := map[string]*told{}
	for {
		ran := false
		for _, c := range posture.Checks() {
			t := state[c.Name]
			if t == nil {
				t = &told{}
				state[c.Name] = t
			}
			if time.Now().Before(t.due) {
				continue
			}
			ran = true
			p, ok := h.Run(ctx, c)
			if ctx.Err() != nil {
				return
			}
			if !ok {
				t.due = time.Now().Add(checkAgain)
				continue
			}
			t.due = time.Now().Add(c.Every)
			if reflect.DeepEqual(p, t.last) && time.Since(t.at) < checkRepeat {
				continue
			}
			if p.Error != "" && p.Error != t.last.Error {
				s.log.Warn("check not completed", "check", c.Name, "error", p.Error)
			}
			s.enqueue([]send.Event{{Kind: sensorevent.KindPosture, At: time.Now(), Body: p}}, queue.PriorityFiles)
			t.last, t.at = p, time.Now()
		}
		if ran {
			if b, err := json.Marshal(h.Memory); err == nil {
				if err := os.WriteFile(s.checksFile(), b, 0o600); err != nil {
					s.log.Warn("state of the checks not saved", "error", err)
				}
			}
			debug.FreeOSMemory()
		}
		next := time.NewTimer(checksTick)
		select {
		case <-ctx.Done():
			next.Stop()
			return
		case <-next.C:
		case name := <-s.recheck:
			next.Stop()
			if t := state[name]; t != nil {
				t.due = time.Time{}
			}
		}
	}
}

// checkShare adapts the share of the checks to what the whole sensor used over the last minute. It is asked at every rest, so it moves slowly up and fast down.
func checkShare(share, used, limit float64) float64 {
	switch {
	case used > 0.75*limit:
		share /= 2
	case used < 0.65*limit:
		share *= 1.1
	}
	return min(max(share, minCheckShare), maxCheckShare)
}

func configured(cfg *config.Config) *posture.Host {
	h := &posture.Host{Decoys: cfg.Decoys, BackupHours: cfg.BackupHours}
	s := &Sensor{cfg: *cfg}
	h.Guarded = func() []string {
		var out []string
		for _, g := range s.guardedFiles() {
			out = append(out, g.path)
		}
		return out
	}
	return h
}

func (s *Sensor) checkedHost() *posture.Host {
	h := configured(&s.cfg)
	if b, err := os.ReadFile(s.checksFile()); err == nil {
		_ = json.Unmarshal(b, &h.Memory)
	}
	return h
}

// Check runs every check once without sending anything, for -checks.
func Check(ctx context.Context, cfg *config.Config) []sensorevent.Posture {
	h := configured(cfg)
	h.SelfRead = readsItself(ctx, cfg.Decoys, cfg.Watched)
	var out []sensorevent.Posture
	for _, c := range posture.Checks() {
		p, ok := h.Run(ctx, c)
		if !ok {
			p = sensorevent.Posture{Check: c.Name, Error: "a package manager is running; try again when it is done"}
		}
		out = append(out, p)
	}
	return out
}

// ---- decoys ----

// recentStarts remembers the programs that were started in the last seconds, to say which of them may have opened a decoy.
type recentStarts struct {
	mu   sync.Mutex
	list [256]struct {
		at   time.Time
		text string
	}
	next int
}

func (r *recentStarts) add(p *sensorevent.Process, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	x := &r.list[r.next%len(r.list)]
	x.at, x.text = now, fmt.Sprintf("%s (user %s, process %d)", p.CommandLine, p.User, p.PID)
	r.next++
}

// naming returns the programs started in the last seconds whose command line names the file.
func (r *recentStarts) naming(file string, now time.Time) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for i := range r.list {
		x := &r.list[i]
		if now.Sub(x.at) < 10*time.Second && strings.Contains(x.text, path.Base(file)) && !slices.Contains(out, x.text) && len(out) < 5 {
			out = append(out, x.text)
		}
	}
	return out
}

// decoyLoop reports that a decoy was opened. Several openings within a minute are one event.
func (s *Sensor) decoyLoop(ctx context.Context) {
	if len(s.cfg.Decoys) == 0 {
		return
	}
	own := readsItself(ctx, s.cfg.Decoys, s.cfg.Watched)
	opened := make(chan string, 64)
	go watchDecoys(ctx, slices.DeleteFunc(slices.Clone(s.cfg.Decoys), func(d string) bool { return slices.Contains(own, d) }), opened, s.log)
	pending := map[string]uint32{}
	told := map[string]time.Time{}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	tell := func(p string, n uint32, now time.Time) {
		told[p] = now
		s.log.Warn("a decoy file was opened", "path", p)
		s.enqueue([]send.Event{{Kind: sensorevent.KindDecoy, At: now, Body: sensorevent.Decoy{Path: p, Programs: s.recent.naming(p, now), Count: n}}}, queue.PriorityFiles)
		s.takeEvidence("decoy_read", p, 0)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-opened:
			pending[p]++
		case now := <-tick.C: // a moment later the kernel has said which programs were started
			for p, n := range pending {
				if now.Sub(told[p]) >= time.Minute {
					tell(p, n, now)
					delete(pending, p)
				}
			}
		}
	}
}

// readsItself returns the decoys the sensor itself opens all the time, because of where they are. They would report the sensor.
func readsItself(ctx context.Context, decoys, watched []string) []string {
	if len(decoys) == 0 {
		return nil
	}
	var out []string
	c := &files.Collector{Watched: watched}
	for _, category := range sensorevent.Categories {
		if category == sensorevent.CategorySUID {
			continue
		}
		for _, f := range c.Collect(ctx, category).Files {
			if slices.Contains(decoys, f.Path) {
				out = append(out, f.Path)
			}
		}
	}
	return out
}
