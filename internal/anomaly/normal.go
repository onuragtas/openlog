package anomaly

import (
	"math"
	"slices"
	"time"

	"github.com/onuragtas/openlog/internal/baseline"
)

// Point is the value of a bucket. N is how many requests or page views it was made of (count kinds: how many events were really seen,
// before sampling weights).
type Point struct{ V, N float64 }

var none = Point{V: math.NaN()}

func (p Point) ok() bool { return !math.IsNaN(p.V) }

// Series gives the value of a bucket (unix seconds / StepSeconds). A bucket without data is not a zero: V is NaN.
type Series interface{ At(bucket int64) Point }

// What the normal range is based on.
const (
	BasisWeekly = "season_weekly"
	BasisDaily  = "season_daily"
	BasisRecent = "season_recent"
)

// Band is the normal range of a bucket.
type Band struct {
	// Mid is the middle; Low and High are the edges beyond which a value is worth a word, floors included.
	Mid, Low, High float64
	// midUp and midDown are the highest and lowest middle there is a reason for (the recent hours, a change of the clocks).
	midUp, midDown float64
	// seasonLow and seasonHigh are Low and High without what happened on two of the last days.
	seasonLow, seasonHigh float64
	Basis                 string
	OK                    bool
}

const (
	// LearnBuckets is how much has to be known before anything is said.
	LearnBuckets = day
	// around is how many buckets before and after the same minute of an earlier day are looked at.
	around = 3
	// recentSpan is how far back the recent hours go.
	recentSpan = 3 * hour
	// ceiling is the percentage above which a value is high whatever the scatter of its history.
	ceiling = 92
	// MaxLag is the oldest day that is looked at.
	MaxLag = 28
)

// Lags are the days that are looked at.
var Lags = []int{1, 2, 3, 4, 5, 6, 7, 14, 21, 28}

// Conditions are what the normal range depends on besides the past.
type Conditions struct {
	Sensitivity string
	// First is the first bucket with data.
	First int64
	// Until ends the recent hours: during a change they are those before it. 0 = the bucket itself.
	Until int64
	// Holiday reports whether a bucket is on a day of a holiday calendar; nil = there is none.
	Holiday func(bucket int64) bool
}

func (c *Conditions) holiday(b int64) bool { return c.Holiday != nil && c.Holiday(b) }

func weekend(b int64) bool {
	d := time.Unix(b*StepSeconds, 0).UTC().Weekday()
	return d == time.Saturday || d == time.Sunday
}

// zones change their clocks on all the days on which clocks change for many people. Nobody tells openlog where the users are, so for the
// weeks in which an earlier day may be an hour off, the hour before and after count as well.
var zones = func() []*time.Location {
	var out []*time.Location
	for _, n := range []string{"Europe/Berlin", "America/New_York", "Australia/Sydney", "America/Santiago"} {
		if l, err := time.LoadLocation(n); err == nil {
			out = append(out, l)
		}
	}
	return out
}()

// clockWeeks is how long after a change the earlier days are still on the other side of it: until the weekly range has two of each.
const clockWeeks = 14 * day

func clocksChanged(b int64) bool {
	now, before := time.Unix(b*StepSeconds, 0), time.Unix((b-clockWeeks)*StepSeconds, 0)
	for _, l := range zones {
		_, a := now.In(l).Zone()
		if _, z := before.In(l).Zone(); a != z {
			return true
		}
	}
	return len(zones) == 0
}

// scale maps a value to the scale on which it scatters evenly, and back.
func (s *Signal) scale(v float64) float64 {
	switch s.Kind {
	case kindDuration:
		return math.Log(math.Max(v, 0.01))
	case kindFlow:
		return math.Log(v + 1024)
	case kindCount:
		return v * s.PerBucket
	}
	return v
}

func (s *Signal) unscale(x float64) float64 {
	switch s.Kind {
	case kindDuration:
		return math.Exp(x)
	case kindFlow:
		return math.Max(0, math.Exp(x)-1024)
	case kindCount:
		return math.Max(0, x/s.PerBucket)
	}
	return math.Max(0, x)
}

// spread is the σ that is used: the one of the history, and never less than chance alone explains for a bucket like now.
func (s *Signal) spread(mid, sigma float64, now Point) float64 {
	n := math.Max(now.N, 1)
	switch s.Kind {
	case kindCount:
		weight := 1.0 // a sampled request stands for several, and scatters like it
		if now.ok() && now.N > 0 {
			weight = math.Max(1, s.scale(now.V)/now.N)
		}
		return max(sigma, math.Sqrt(weight*math.Max(mid, 1)), s.Noise*mid)
	case kindDuration:
		return max(sigma, s.Error/math.Sqrt(n), s.Noise)
	case kindShare:
		p := math.Min(math.Max(mid/100, 1/n), 0.5)
		return max(sigma, 100*math.Sqrt(p*(1-p)/n), s.Noise*mid)
	case kindFlow:
		return max(sigma, s.Noise)
	}
	return max(sigma, s.Noise)
}

// minChange is the absolute floor in the unit. On a busy service two percent of errors more are many people.
func (s *Signal) minChange(now Point) float64 {
	if s.Kind == kindShare && now.N >= 1000 {
		return s.MinChange * 0.4
	}
	return s.MinChange
}

// collect appends the values around a bucket.
func collect(out []float64, s *Signal, x Series, at int64) []float64 {
	for b := at - around; b <= at+around; b++ {
		if p := x.At(b); p.ok() && (s.Kind != kindDuration && s.Kind != kindShare || p.N >= s.MinN) {
			out = append(out, s.scale(p.V))
		}
	}
	return out
}

// Normal computes the normal range of the bucket b.
func Normal(s *Signal, x Series, b int64, c Conditions) Band {
	if c.First == 0 || b-c.First < LearnBuckets {
		return Band{}
	}
	t, ok := tunings[c.Sensitivity]
	if !ok {
		t = tunings[SensitivityNormal]
	}
	var weekly, daily, all []int
	for _, l := range Lags {
		at := b - int64(l)*day
		if at-hour < c.First || c.holiday(at) != c.holiday(b) && c.holiday(at) {
			continue
		}
		if len(collect(nil, s, x, at)) < around+1 {
			continue
		}
		all = append(all, l)
		if l%7 == 0 {
			weekly = append(weekly, l)
		}
		if weekend(at) == weekend(b) {
			daily = append(daily, l)
		}
	}
	now := x.At(b)
	out := Band{Mid: math.NaN(), midUp: math.Inf(-1), midDown: math.Inf(1)}
	low, high := math.Inf(1), math.Inf(-1)
	lags, sigmas, floor := weekly, t.sigmas, t.floor
	add := func(samples []float64, middle bool) {
		if len(samples) < around+1 {
			return
		}
		mid, sigma := baseline.Center(samples)
		w := sigmas * s.spread(mid, sigma, now)
		low, high = math.Min(low, s.unscale(mid-w)), math.Max(high, s.unscale(mid+w))
		v := s.unscale(mid)
		out.midUp, out.midDown = math.Max(out.midUp, v), math.Min(out.midDown, v)
		if middle || math.IsNaN(out.Mid) {
			out.Mid = v
		}
	}
	switch {
	case len(weekly) >= 3:
		out.Basis = BasisWeekly
	case len(daily) >= 3:
		out.Basis, lags = BasisDaily, daily
	default:
		// Little is known, or nothing about a day like this: everything that is known counts, and it takes more to be told.
		out.Basis, lags, sigmas, floor = BasisRecent, all, sigmas*1.4, floor*1.6
		until := b - 2
		if c.Until > 0 {
			until = min(until, c.Until)
		}
		var recent []float64
		for i := until - recentSpan; i < until; i++ {
			if p := x.At(i); p.ok() {
				recent = append(recent, s.scale(p.V))
			}
		}
		add(recent, false)
	}
	if c.holiday(b) {
		sigmas, floor = sigmas*1.5, floor*1.5
	}
	samples := make([]float64, 0, len(lags)*(2*around+1))
	shifts := []int64{0}
	if clocksChanged(b) {
		shifts = []int64{0, -hour, hour}
	}
	for _, shift := range shifts {
		samples = samples[:0]
		for _, l := range lags {
			samples = collect(samples, s, x, b-int64(l)*day+shift)
		}
		add(samples, shift == 0)
	}
	if math.IsNaN(out.Mid) {
		return Band{}
	}

	if s.Unit == "percent" {
		high = math.Min(high, ceiling) // a history that scatters a lot would leave nothing above it
	}
	if out.midDown*s.PerBucket >= 30 {
		low = math.Max(low, 0.1*out.midDown) // and nothing below it
	}
	factor := 1 + (s.Factor-1)*floor
	change := s.minChange(now) * floor
	high = max(high, out.midUp*factor, out.midUp+change)
	drop := 1 / factor
	if s.DropTo > 0 {
		drop = s.DropTo
	}
	low = math.Max(0, min(low, out.midDown*drop, out.midDown-change))
	out.seasonLow, out.seasonHigh = low, high

	// What happened at this time on two of these days is not news. This is also how a new level becomes the normal one.
	like := daily
	if len(like) < 2 {
		like = all
	}
	var tops, bottoms []float64
	for _, l := range like {
		var vs []float64
		for _, shift := range shifts {
			vs = collect(vs, s, x, b-int64(l)*day+shift)
		}
		if len(vs) < 4 {
			continue
		}
		slices.Sort(vs)
		tops, bottoms = append(tops, s.unscale(vs[len(vs)-2])), append(bottoms, s.unscale(vs[1]))
	}
	if len(tops) >= 2 {
		slices.Sort(tops)
		slices.Sort(bottoms)
		high, low = math.Max(high, tops[len(tops)-2]*1.15), math.Min(low, bottoms[1]/1.15)
	}
	if s.Unit == "percent" {
		high = math.Min(high, 100)
	}
	out.Low, out.High, out.OK = low, high, true
	return out
}

// outside returns the direction in which v leaves the range, and how far: 1 is the edge, 2 twice as far from the middle.
func (b *Band) outside(s *Signal, v float64) (string, float64) {
	switch {
	case s.Up && v > b.High && b.High > 0:
		return Up, math.Min((v-b.midUp)/math.Max(b.High-b.midUp, 1e-9), 1000)
	case s.Down && v < b.Low && b.midDown >= s.MinNormal:
		return Down, (b.midDown - v) / math.Max(b.midDown-b.Low, 1e-9)
	}
	return "", 0
}
