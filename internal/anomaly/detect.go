package anomaly

import (
	"math"
	"slices"
)

// Track is the state of one signal of one subject between two buckets.
type Track struct {
	// A change that is building up.
	dir     string
	streak  int
	score   float64
	startsB int64

	Active    bool
	Direction string
	Started   int64 // first bucket outside
	Peak      float64
	Severity  string
	// Band is the normal range when it began. It goes on to count while little is known: the recent hours are the change itself by then.
	Band     Band
	inside   int // buckets inside the range in a row
	relapses int
	missing  int
	// Past are the changes of the last two weeks.
	Past []Past
}

// Past is a change that ended.
type Past struct {
	Direction string
	Peak      float64
	Ended     int64
	// Expected: somebody said that it is normal.
	Expected bool
}

// What a step did.
type stepKind int

const (
	nothing stepKind = iota
	opened
	stays
	closed
)

// Why a change ended (the API's end_reason).
const (
	EndRecovered = "recovered"
	EndNewLevel  = "new_level"
	EndExpected  = "expected"
	EndNoData    = "no_data"
	EndOff       = "off"
)

// Step is the result of one bucket.
type Step struct {
	Kind     stepKind
	Value    float64
	Band     Band
	Score    float64
	Severity string
	Reason   string // closed
	Stopped  bool   // nothing at all arrives
	// Worse: an active change became critical.
	Worse bool
}

const (
	// strong is the score from which two buckets are enough; a smaller change needs three.
	strong       = 1.5
	minStreak    = 2
	weakStreak   = 3        // also for CPU, memory and disk: two short peaks in a row are common
	flowStreak   = 6        // copying something for a quarter of an hour is not news
	holdBuckets  = 3        // inside the range before it is over
	maxHold      = 2 * hour // for a value that goes in and out
	minLength    = 4        // buckets a change lasts at least
	noDataAfter  = 6 * hour // an active change without any data
	coolDown     = 2 * hour // the same change right after its end is the same story
	knownAfter   = 2        // changes in knownFor after which another one must be worse
	knownFor     = 2 * week
	silenceHours = 1   // hours of nothing that count without a sudden drop
	silenceMin   = 500 // events that were expected in them
)

// postpone takes back a change that has just begun but must not be told now. It begins as soon as it may, with the same start.
func (tr *Track) postpone() {
	tr.Active, tr.dir, tr.streak, tr.score, tr.startsB = false, tr.Direction, minStreak, strong, tr.Started
}

// Advance looks at the bucket b. hold: nothing may begin now (data is missing, openlog has just started, a maintenance window).
func Advance(s *Signal, x Series, b int64, c Conditions, tr *Track, hold bool) Step {
	p := x.At(b)
	if tr.Active {
		return advanceActive(s, x, b, c, tr, p)
	}
	tr.Past = slices.DeleteFunc(tr.Past, func(o Past) bool { return b-o.Ended > knownFor })
	reset := func() Step { tr.streak, tr.dir, tr.score = 0, "", 0; return Step{Value: p.V} }
	if hold || !p.ok() || (s.Kind == kindDuration || s.Kind == kindShare) && p.N < s.MinN {
		return reset()
	}
	band := Normal(s, x, b, c)
	if !band.OK {
		return reset()
	}
	dir, score := band.outside(s, p.V)
	if dir == "" || dir == Down && s.Traffic && c.holiday(b) {
		return reset()
	}
	if s.Kind == kindShare && p.V/100*p.N < 10 {
		return reset()
	}
	if tr.streak == 0 || tr.dir != dir {
		tr.dir, tr.streak, tr.score, tr.startsB = dir, 0, math.Inf(1), b
	}
	stopped := dir == Down && p.V <= 0.02*band.midDown
	if !sudden(s, x, tr.startsB, p.V, dir, &band) && !(stopped && s.Traffic && silent(s, x, b, c)) {
		return reset()
	}
	tr.streak++
	tr.score = math.Min(tr.score, score)
	need := weakStreak
	switch {
	case s.Kind == kindFlow:
		need = flowStreak
	case tr.score >= strong && s.Kind != kindLevel:
		need = minStreak
	}
	out := Step{Value: p.V, Band: band, Score: score, Severity: severity(s, p, &band, dir), Stopped: stopped}
	if tr.streak < need {
		return out
	}
	if tr.expected(dir, p.V, b) || out.Severity != SeverityCritical && tr.known(dir, p.V, b) {
		return out
	}
	tr.Active, tr.Direction, tr.Started, tr.Peak, tr.Severity = true, dir, tr.startsB, p.V, out.Severity
	tr.Band = band
	tr.inside, tr.relapses, tr.missing, tr.streak = 0, 0, 0, 0
	out.Kind = opened
	return out
}

// expected: somebody called a change like this one normal in the last week.
func (tr *Track) expected(dir string, v float64, b int64) bool {
	return slices.ContainsFunc(tr.Past, func(o Past) bool {
		return o.Expected && o.Direction == dir && b-o.Ended <= week && (dir == Up && v <= o.Peak*1.3 || dir == Down && v >= o.Peak/1.3)
	})
}

// known: it has just ended, or there were enough of its kind lately and this one is not worse.
func (tr *Track) known(dir string, v float64, b int64) bool {
	n, worst := 0, math.NaN()
	for _, o := range tr.Past {
		if o.Direction != dir {
			continue
		}
		if b-o.Ended <= coolDown {
			return true
		}
		n++
		if math.IsNaN(worst) || (dir == Up) == (o.Peak > worst) {
			worst = o.Peak
		}
	}
	return n >= knownAfter && (dir == Up && v < worst*1.3 || dir == Down && v > worst/1.3)
}

// sudden: most of the way out of the range was made since the hour before. What drifts away over hours is not a sudden change, and on a
// holiday that nobody entered the morning traffic never falls, it just does not come.
func sudden(s *Signal, x Series, start int64, v float64, dir string, band *Band) bool {
	var ref []float64
	for _, span := range []int64{hour, 3 * hour} {
		ref = ref[:0]
		for b := start - span; b < start; b++ {
			if p := x.At(b); p.ok() && (s.Kind != kindDuration && s.Kind != kindShare || p.N >= s.MinN/2) {
				ref = append(ref, p.V)
			}
		}
		if len(ref) >= 6 {
			break
		}
	}
	if len(ref) < 6 {
		return false
	}
	slices.Sort(ref)
	mid := ref[len(ref)/2]
	if dir == Up {
		return v > ref[len(ref)-2] && v-mid >= 0.6*(v-band.midUp)
	}
	return v < ref[1] && (mid-v >= 0.6*(band.midDown-v) || v <= 0.3*mid && mid*s.PerBucket >= 20)
}

// silent: nothing for an hour in which hundreds were expected, as when a site that broke at night stays empty in the morning.
func silent(s *Signal, x Series, b int64, c Conditions) bool {
	expected := 0.0
	for i := b - silenceHours*hour + 1; i <= b; i++ {
		if p := x.At(i); !p.ok() || p.V > 0 {
			return false
		}
		if band := Normal(s, x, i, c); band.OK && band.Basis != BasisRecent {
			expected += band.midDown * s.PerBucket
		}
	}
	return expected >= silenceMin
}

func advanceActive(s *Signal, x Series, b int64, c Conditions, tr *Track, p Point) Step {
	out := Step{Kind: stays, Value: p.V, Severity: tr.Severity}
	end := func(reason string) Step {
		tr.Active = false
		tr.Past = append(tr.Past, Past{Direction: tr.Direction, Peak: tr.Peak, Ended: b})
		out.Kind, out.Reason = closed, reason
		return out
	}
	c.Until = tr.Started
	if !p.ok() || (s.Kind == kindDuration || s.Kind == kindShare) && p.N < s.MinN {
		out.Value = math.NaN()
		if tr.missing++; tr.missing >= noDataAfter {
			return end(EndNoData)
		}
		return out
	}
	tr.missing = 0
	band := Normal(s, x, b, c)
	if !band.OK || band.Basis == BasisRecent {
		band = tr.Band
	}
	out.Band = band
	if sev := severity(s, p, &band, tr.Direction); sev == SeverityCritical && tr.Severity != sev {
		tr.Severity, out.Severity, out.Worse = sev, sev, true
	}
	// It is over when the value is well inside the range, not when it touches the edge. What the last days were like counts to the edge.
	season := p.V <= band.seasonHigh
	back := p.V <= band.midUp+0.7*(band.seasonHigh-band.midUp) || !season && p.V <= band.High
	if tr.Direction == Down {
		season = p.V >= band.seasonLow
		back = p.V >= band.midDown-0.7*(band.midDown-band.seasonLow) || !season && p.V >= band.Low
	}
	if !back {
		if tr.inside > 0 {
			tr.relapses++
		}
		tr.inside = 0
		if (tr.Direction == Up) == (p.V > tr.Peak) {
			tr.Peak = p.V
		}
		_, out.Score = band.outside(s, p.V)
		return out
	}
	tr.inside++
	if tr.inside >= min(holdBuckets<<min(tr.relapses, 4), maxHold) && b-tr.Started >= minLength {
		if season {
			return end(EndRecovered)
		}
		return end(EndNewLevel)
	}
	return out
}

// Severities, as those of alert rules.
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
)

// severity: critical is the loss of most of the traffic of something busy, and a busy service whose requests fail.
func severity(s *Signal, p Point, band *Band, dir string) string {
	critical := false
	switch {
	case dir == Down && s.Traffic:
		busy := map[string]float64{"requests": 60, "visitors": 30, "page_views": 30}[s.Name]
		critical = band.midDown >= busy && p.V <= 0.2*band.midDown
	case s.Name == "error_rate":
		critical = p.V >= 20 && p.N >= 300
	}
	if critical {
		return SeverityCritical
	}
	return SeverityWarning
}

// Big reports a change that is worth a message when only big ones are wanted.
func Big(severity string, value, mid float64) bool {
	if severity == SeverityCritical {
		return true
	}
	return mid <= 0 || value >= 3*mid || value <= mid/3
}
