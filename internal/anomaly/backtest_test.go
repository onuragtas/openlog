package anomaly

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"testing"
	"time"
)

// The backtest measures the detection on made-up curves before anybody gets a message from it: how many false alarms a subject gives in a
// week, and how long a real change takes to be seen. The table in docs/contracts/alerting.md §8.9 is its output:
//
//	OPENLOG_BACKTEST_SEEDS=40 go test ./internal/anomaly -run TestBacktest -v

type synthetic struct {
	start int64 // a Monday 00:00 UTC
	pts   []Point
}

func (s *synthetic) At(b int64) Point {
	if i := b - s.start; i >= 0 && i < int64(len(s.pts)) {
		return s.pts[i]
	}
	return none
}

// No clocks change in the eight weeks after the first; in Europe they do 27 days after the second.
var (
	monday      = time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC).Unix() / StepSeconds
	clockMonday = time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC).Unix() / StepSeconds
)

// world is what a curve is made in.
type world struct {
	r *rand.Rand
	// factor of the day, and a slow wave of noise
	dayLevel []float64
	wave     float64
	dst      bool // the clocks change after 27 days
	holiday  int  // a day without a calendar entry; -1 = none
}

func newWorld(seed uint64, days int) *world {
	w := &world{r: rand.New(rand.NewPCG(seed, 7)), holiday: -1}
	for range days {
		w.dayLevel = append(w.dayLevel, math.Exp(w.r.NormFloat64()*0.1))
	}
	return w
}

// people is how active people are, 0 to 1: nights, mornings, weekends.
func (w *world) people(i int, weekend float64) float64 {
	if w.dst && i >= 27*day {
		i += hour
	}
	h := float64(i%day) / hour
	v := 0.04 + 0.96*math.Pow(math.Max(0, math.Sin((h-6)/18*math.Pi)), 1.5)
	if d := (i / day) % 7; d >= 5 {
		v *= weekend
	}
	if i/day == w.holiday { // the night is as always
		v = math.Min(v, 0.04+0.3*(v-0.04))
	}
	return v * w.dayLevel[min(i/day, len(w.dayLevel)-1)]
}

func (w *world) noise(amount float64) float64 {
	w.wave = 0.9*w.wave + w.r.NormFloat64()*amount
	return math.Exp(w.wave)
}

func (w *world) poisson(mean float64) float64 {
	if mean > 50 {
		return math.Max(0, math.Round(mean+w.r.NormFloat64()*math.Sqrt(mean)))
	}
	l, k, p := math.Exp(-mean), 0.0, w.r.Float64()
	for p > l {
		p *= w.r.Float64()
		k++
	}
	return k
}

// curve makes one signal. traffic is the mean number of requests of a bucket, for values that depend on it.
type curve struct {
	name, signal string
	make         func(w *world, i int) Point
	dst          bool
	holiday      bool
}

// percentile is a p95 that scatters as one of n lognormal requests.
func (w *world) percentile(ms, n, err float64) Point {
	if n < 1 {
		return Point{math.NaN(), 0}
	}
	return Point{ms * math.Exp(w.r.NormFloat64()*err/math.Sqrt(n)), n}
}

func requests(perMinute, weekend float64) func(*world, int) Point {
	return func(w *world, i int) Point {
		c := w.poisson(perMinute * 5 * w.people(i, weekend) * w.noise(0.03))
		return Point{c / 5, c}
	}
}

func curves() []curve {
	return []curve{
		{name: "busy shop", signal: "requests", make: requests(2000, 1.2)},
		{name: "office tool, empty at weekends", signal: "requests", make: requests(300, 0.05)},
		{name: "small service", signal: "requests", make: requests(15, 0.6)},
		{name: "tiny service", signal: "requests", make: requests(1, 0.6)},
		{name: "busy shop, clocks change", signal: "requests", make: requests(2000, 1.2), dst: true},
		{name: "busy shop, holiday nobody entered", signal: "requests", make: requests(2000, 1.2), holiday: true},
		{name: "growing by half in 4 weeks", signal: "requests", make: func(w *world, i int) Point {
			return requests(500*(1+0.5*float64(i)/(28*day)), 0.8)(w, i)
		}},
		{name: "restarts at deployments", signal: "requests", make: func(w *world, i int) Point {
			p := requests(600, 0.7)(w, i)
			if i%(3*day) == 15*hour { // four of the five minutes are missing
				return Point{p.V / 5, p.N / 5}
			}
			return p
		}},
		{name: "jobs at random times", signal: "requests", make: func() func(*world, int) Point {
			left := map[*world]int{}
			return func(w *world, i int) Point {
				if left[w] == 0 && w.r.Float64() < 2.0/day {
					left[w] = 3 + w.r.IntN(8)
				}
				if left[w] > 0 {
					left[w]--
					c := w.poisson(600)
					return Point{c / 5, c}
				}
				return Point{0, 0}
			}
		}()},
		{name: "restless shop with crawlers", signal: "requests", make: func() func(*world, int) Point {
			left, extra := map[*world]int{}, map[*world]float64{}
			return func(w *world, i int) Point {
				if left[w] == 0 && w.r.Float64() < 1.0/day { // up to as much again, for up to an hour
					left[w], extra[w] = 2+w.r.IntN(10), 500*w.r.Float64()
				}
				p := requests(500, 0.8)(w, i)
				p.V *= w.noise(0.06)
				if left[w] > 0 {
					left[w]--
					p.V += extra[w]
				}
				return Point{p.V, p.V * 5}
			}
		}()},
		{name: "busy shop", signal: "response_time", make: func(w *world, i int) Point {
			load := w.people(i, 1.2)
			return w.percentile(180*(1+0.5*load)*w.noise(0.03), 10000*load, 2.1)
		}},
		{name: "restless service", signal: "response_time", make: func(w *world, i int) Point {
			ms := 300 * w.noise(0.12)
			if w.r.Float64() < 0.01 { // a slow report
				ms *= 4
			}
			return w.percentile(ms, 2000*w.people(i, 0.7), 2.1)
		}},
		{name: "small service", signal: "response_time", make: func(w *world, i int) Point {
			return w.percentile(250*w.noise(0.05), w.poisson(75*w.people(i, 0.6)), 2.1)
		}},
		{name: "busy shop", signal: "error_rate", make: func(w *world, i int) Point {
			n := 10000 * w.people(i, 1.2)
			return Point{100 * w.poisson(n*0.005*w.noise(0.1)) / n, n}
		}},
		{name: "small service", signal: "error_rate", make: func(w *world, i int) Point {
			n := math.Max(1, w.poisson(75*w.people(i, 0.6)))
			return Point{100 * math.Min(n, w.poisson(n*0.01)) / n, n}
		}},
		{name: "web site", signal: "visitors", make: func(w *world, i int) Point {
			c := w.poisson(80 * w.people(i, 0.7) * w.noise(0.04))
			return Point{c, c}
		}},
		{name: "web site", signal: "page_views", make: requests(60, 0.7)},
		{name: "web site", signal: "page_load", make: func(w *world, i int) Point {
			return w.percentile(1400*w.noise(0.04), w.poisson(150*w.people(i, 0.7)), 1.4)
		}},
		{name: "web site, errors in bursts", signal: "browser_errors", make: func(w *world, i int) Point {
			c := w.poisson(3 * w.people(i, 0.7))
			if w.r.Float64() < 0.005 {
				c += w.poisson(20)
			}
			return Point{c / 5, c}
		}},
		{name: "web server", signal: "cpu", make: func(w *world, i int) Point {
			return Point{math.Min(100, 10+40*w.people(i, 1)*w.noise(0.05)+2*w.r.NormFloat64()), 1}
		}},
		{name: "backup at 02:00, job on Sundays", signal: "cpu", make: func(w *world, i int) Point {
			v := 8 + 2*w.r.NormFloat64()
			if h := i % day; h >= 2*hour && h < 2*hour+9 {
				v += 70
			}
			if h := i % week; h >= 6*day+4*hour && h < 6*day+5*hour {
				v += 60
			}
			return Point{math.Max(0, v), 1}
		}},
		{name: "job every hour", signal: "cpu", make: func(w *world, i int) Point {
			v := 12 + 2*w.r.NormFloat64()
			if i%hour < 2 {
				v += 65
			}
			return Point{math.Max(0, v), 1}
		}},
		{name: "short spikes", signal: "cpu", make: func(w *world, i int) Point {
			v := 15 + 3*w.r.NormFloat64()
			if w.r.Float64() < 0.02 {
				v += 60
			}
			return Point{math.Max(0, v), 1}
		}},
		{name: "slowly filling", signal: "memory", make: func(w *world, i int) Point {
			return Point{math.Min(97, 40+30*float64(i%(14*day))/(14*day)+w.r.NormFloat64()), 1}
		}},
		{name: "slowly filling, log rotation", signal: "disk", make: func(w *world, i int) Point {
			return Point{math.Min(97, 50+20*float64(i)/(56*day)+3*float64(i%day)/day), 1}
		}},
		{name: "transfers now and then", signal: "network_in", make: func() func(*world, int) Point {
			left := map[*world]int{}
			return func(w *world, i int) Point {
				if left[w] == 0 && w.r.Float64() < 0.5/day {
					left[w] = 1 + w.r.IntN(6)
				}
				v := 300e3 * (0.2 + w.people(i, 1)) * math.Exp(w.r.NormFloat64()*0.3)
				if left[w] > 0 {
					left[w]--
					v += 20e6
				}
				return Point{v, 1}
			}
		}()},
		{name: "chatty program", signal: "log_lines", make: func(w *world, i int) Point {
			c := w.poisson(3000 * w.people(i, 1) * w.noise(0.1))
			return Point{c / 5, c}
		}},
		{name: "errors in bursts", signal: "log_errors", make: func(w *world, i int) Point {
			c := w.poisson(1)
			if w.r.Float64() < 0.01 {
				c += w.poisson(30)
			}
			return Point{c / 5, c}
		}},
	}
}

func generate(c curve, seed uint64, days int) *synthetic {
	w := newWorld(seed, days)
	w.dst = c.dst
	if c.holiday {
		w.holiday = 31 // a Thursday
	}
	s := &synthetic{start: monday}
	if c.dst {
		s.start = clockMonday
	}
	for i := range days * day {
		p := c.make(w, i)
		if i%(9*day) >= 5*day+600/5 && i%(9*day) < 5*day+600/5+3 { // openlog was away for a quarter of an hour
			p = none
		}
		s.pts = append(s.pts, p)
	}
	return s
}

func seeds(def int) int {
	if n, err := strconv.Atoi(os.Getenv("OPENLOG_BACKTEST_SEEDS")); err == nil && n > 0 {
		return n
	}
	return def
}

// run walks over the buckets from..to and returns where changes were reported.
func run(s *Signal, x *synthetic, from, to int64, sensitivity string, tr *Track) []int64 {
	var out []int64
	gap := 0
	for b := from; b < to; b++ {
		if !x.At(b).ok() && s.Kind != kindDuration {
			gap = 2
		}
		st := Advance(s, x, b, Conditions{Sensitivity: sensitivity, First: x.start}, tr, gap > 0)
		if gap > 0 {
			gap--
		}
		if st.Kind == opened {
			out = append(out, b)
		}
	}
	return out
}

func TestBacktestFalseAlarms(t *testing.T) {
	n := seeds(2)
	const days = 56
	total, signals := map[string]float64{}, 0
	lines := []string{fmt.Sprintf("%-16s %-34s %8s %8s | %8s %8s %8s", "signal", "curve", "week 1", "week 2-3", "low", "normal", "high")}
	for _, c := range curves() {
		s := SignalNamed(c.signal)
		rates := map[string][3]float64{}
		for _, sens := range []string{SensitivityLow, SensitivityNormal, SensitivityHigh} {
			var r [3]float64
			for seed := range n {
				x := generate(c, uint64(seed+1), days)
				for _, b := range run(s, x, x.start, x.start+days*day, sens, &Track{}) {
					switch d := (b - x.start) / day; {
					case d < 7:
						r[0]++
					case d < 21:
						r[1] += 0.5
					default:
						r[2] += 1.0 / 5
					}
				}
			}
			for i := range r {
				r[i] /= float64(n)
			}
			rates[sens] = r
			total[sens] += r[2]
		}
		signals++
		m := rates[SensitivityNormal]
		lines = append(lines, fmt.Sprintf("%-16s %-34s %8.2f %8.2f | %8.2f %8.2f %8.2f", c.signal, c.name, m[0], m[1], rates["low"][2], m[2], rates["high"][2]))
		if m[2] > 1 && c.name != "jobs at random times" && c.name != "transfers now and then" && c.name != "restless shop with crawlers" {
			t.Errorf("%s of %q: %.2f false alarms a week", c.signal, c.name, m[2])
		}
	}
	lines = append(lines, fmt.Sprintf("mean per signal and week after three weeks: low %.3f, normal %.3f, high %.3f", total["low"]/float64(signals), total["normal"]/float64(signals), total["high"]/float64(signals)))
	for _, l := range lines {
		t.Log(l)
	}
}

// change is something that really happens from a bucket on.
type change struct {
	name, signal, curve string
	apply               func(p Point) Point
	// least is the share that has to be seen.
	least float64
}

func scaled(f float64) func(Point) Point {
	return func(p Point) Point { return Point{p.V * f, math.Max(1, p.N*f)} }
}

func changes() []change {
	slower := func(f float64) func(Point) Point { return func(p Point) Point { return Point{p.V * f, p.N} } }
	failing := func(share float64) func(Point) Point { return func(p Point) Point { return Point{p.V + share, p.N} } }
	return []change{
		{"no requests at all", "requests", "busy shop", func(Point) Point { return Point{0, 0} }, 0.95},
		{"no requests at all", "requests", "small service", func(Point) Point { return Point{0, 0} }, 0},
		{"70% fewer requests", "requests", "busy shop", scaled(0.3), 0.9},
		{"40% fewer requests", "requests", "busy shop", scaled(0.6), 0},
		{"3 times the requests", "requests", "busy shop", scaled(3), 0.9},
		{"3 times the requests", "requests", "small service", scaled(3), 0},
		{"no visitors at all", "visitors", "web site", func(Point) Point { return Point{0, 0} }, 0.6},
		{"response time doubled", "response_time", "busy shop", slower(2), 0.95},
		{"response time 4 times", "response_time", "small service", slower(4), 0},
		{"10% of requests fail", "error_rate", "busy shop", failing(10), 0.95},
		{"30% of requests fail", "error_rate", "small service", failing(30), 0},
		{"page load 3 times", "page_load", "web site", slower(3), 0.6},
		{"CPU at 95%", "cpu", "web server", func(Point) Point { return Point{95, 1} }, 0.9},
		{"memory +40", "memory", "slowly filling", func(p Point) Point { return Point{math.Min(99, p.V+40), 1} }, 0.5},
		{"10 times the log lines", "log_lines", "chatty program", scaled(10), 0.9},
		{"50 errors a minute in the log", "log_errors", "errors in bursts", func(p Point) Point { return Point{p.V + 50, p.N + 250} }, 0.95},
	}
}

func TestBacktestDelay(t *testing.T) {
	n := seeds(2) * 20
	byName := map[string]curve{}
	for _, c := range curves() {
		byName[c.signal+c.name] = c
	}
	t.Logf("%-32s %-16s %-28s %6s %10s %10s", "change", "signal", "curve", "seen", "median", "95%")
	for _, ch := range changes() {
		c, s := byName[ch.signal+ch.curve], SignalNamed(ch.signal)
		r := rand.New(rand.NewPCG(11, 3))
		var delays []float64
		for seed := range n {
			x := generate(c, uint64(seed+100), 42)
			// Somewhere in week 5 or 6, at a minute inside a bucket; that bucket is hit in part.
			at := x.start + int64(28*day+r.IntN(12)*day+9*hour+r.IntN(12*hour)) // while people are there
			part := r.Float64()
			for i := range int64(6 * hour) {
				p := &x.pts[at-x.start+i]
				if q := ch.apply(*p); i > 0 || part < 0.5 {
					*p = q
				}
			}
			tr := &Track{}
			for _, b := range run(s, x, at-6, at+2*hour, SensitivityNormal, tr) {
				if b >= at {
					delays = append(delays, float64(b-at+1)*5-part*5+1.5)
					break
				}
			}
		}
		sort.Float64s(delays)
		seen := float64(len(delays)) / float64(n)
		median, late := math.NaN(), math.NaN()
		if len(delays) > 0 {
			median, late = delays[len(delays)/2], delays[len(delays)*95/100]
		}
		t.Logf("%-32s %-16s %-28s %5.0f%% %7.0f min %7.0f min", ch.name, ch.signal, ch.curve, 100*seen, median, late)
		if seen < ch.least || ch.least > 0 && median > 20 {
			t.Errorf("%s: seen %.2f after %.0f minutes", ch.name, seen, median)
		}
	}
}
