// Package anomaly finds sudden changes without anybody writing a rule (docs/contracts/alerting.md §8, D-204): every service, web site, host
// and program that writes logs is compared with its own past every five minutes.
//
// Layout: signals.go (what is watched and the floors), normal.go (the normal range), detect.go (when a change begins and ends), group.go
// (what belongs together), collect.go and points.go (ClickHouse), store.go (PostgreSQL), message.go (texts), engine.go (the loop).
package anomaly

// Areas.
const (
	AreaService = "service"
	AreaWeb     = "web"
	AreaHost    = "host"
	AreaLog     = "log"
)

// Areas are all of them, in the order they are shown.
var Areas = []string{AreaService, AreaWeb, AreaHost, AreaLog}

// Directions.
const (
	Up   = "up"
	Down = "down"
)

// StepSeconds is the length of a bucket: values are compared as five-minute values.
const StepSeconds = 300

const (
	hour = 3600 / StepSeconds
	day  = 24 * hour
	week = 7 * day
)

// kind is how a value scatters, and so how its normal range is computed.
type kind int

const (
	kindCount    kind = iota // events: scatters at least like a Poisson count
	kindDuration             // a percentile of durations: on a logarithmic scale, and less certain with fewer requests
	kindShare                // percent of N: binomial
	kindLevel                // percent that is measured, such as CPU
	kindFlow                 // bytes per second: on a logarithmic scale
)

// Signal is a value that is watched.
type Signal struct {
	Name string
	Area string
	Unit string
	Kind kind
	// PerBucket is how many events of a bucket one unit stands for (count kinds).
	PerBucket float64
	Up, Down  bool
	// Factor and MinChange are the floors: a change is only worth a word when the value is Factor times the normal one and MinChange (in
	// the unit) away from it. 3 requests instead of 1, or 2 ms instead of 1 ms, are nothing.
	Factor    float64
	MinChange float64
	// MinN is the number of requests or page views below which a bucket says nothing.
	MinN float64
	// MinNormal is the normal value from which a drop is looked for.
	MinNormal float64
	// DropTo is the share of the normal value that a drop has to reach; 0 = 1/Factor.
	DropTo float64
	// Noise is the least relative scatter that is assumed (absolute for levels).
	Noise float64
	// Error is the scatter of the percentile itself: Error / √N on the logarithmic scale.
	Error float64
	// Traffic signals follow people, so a holiday explains a drop.
	Traffic bool
}

// Signals are all signals. The names are part of the API.
var Signals = []Signal{
	{Name: "response_time", Area: AreaService, Unit: "ms", Kind: kindDuration, Up: true, Factor: 1.7, MinChange: 50, MinN: 30, Noise: 0.10, Error: 2.1},
	{Name: "requests", Area: AreaService, Unit: "per_minute", Kind: kindCount, PerBucket: 5, Up: true, Down: true, Factor: 2, MinChange: 10, MinNormal: 10, Noise: 0.10, Traffic: true},
	{Name: "error_rate", Area: AreaService, Unit: "percent", Kind: kindShare, Up: true, Factor: 2, MinChange: 5, MinN: 25, Noise: 0.15},
	{Name: "visitors", Area: AreaWeb, Unit: "count", Kind: kindCount, PerBucket: 1, Up: true, Down: true, Factor: 2, MinChange: 15, MinNormal: 15, Noise: 0.10, Traffic: true},
	{Name: "page_views", Area: AreaWeb, Unit: "per_minute", Kind: kindCount, PerBucket: 5, Up: true, Down: true, Factor: 2.2, MinChange: 8, MinNormal: 8, Noise: 0.12, Traffic: true},
	{Name: "page_load", Area: AreaWeb, Unit: "ms", Kind: kindDuration, Up: true, Factor: 1.7, MinChange: 500, MinN: 20, Noise: 0.10, Error: 1.4},
	{Name: "browser_errors", Area: AreaWeb, Unit: "per_minute", Kind: kindCount, PerBucket: 5, Up: true, Factor: 3, MinChange: 5, Noise: 0.2},
	{Name: "cpu", Area: AreaHost, Unit: "percent", Kind: kindLevel, Up: true, Factor: 1.5, MinChange: 25, Noise: 3},
	{Name: "memory", Area: AreaHost, Unit: "percent", Kind: kindLevel, Up: true, Factor: 1.2, MinChange: 15, Noise: 2},
	{Name: "disk", Area: AreaHost, Unit: "percent", Kind: kindLevel, Up: true, Factor: 1.05, MinChange: 8, Noise: 1},
	{Name: "network_in", Area: AreaHost, Unit: "bytes_per_second", Kind: kindFlow, Up: true, Factor: 4, MinChange: 2 << 20, Noise: 0.25},
	{Name: "network_out", Area: AreaHost, Unit: "bytes_per_second", Kind: kindFlow, Up: true, Factor: 4, MinChange: 2 << 20, Noise: 0.25},
	{Name: "log_lines", Area: AreaLog, Unit: "per_minute", Kind: kindCount, PerBucket: 5, Up: true, Down: true, Factor: 4, MinChange: 100, MinNormal: 40, DropTo: 0.05, Noise: 0.2},
	{Name: "log_errors", Area: AreaLog, Unit: "per_minute", Kind: kindCount, PerBucket: 5, Up: true, Factor: 3, MinChange: 6, Noise: 0.2},
}

var signalByName = func() map[string]*Signal {
	out := map[string]*Signal{}
	for i := range Signals {
		out[Signals[i].Name] = &Signals[i]
	}
	return out
}()

// SignalNamed returns a signal by its name, nil for an unknown one.
func SignalNamed(name string) *Signal { return signalByName[name] }

// Sensitivities.
const (
	SensitivityLow    = "low"
	SensitivityNormal = "normal"
	SensitivityHigh   = "high"
)

// tuning is what a sensitivity changes.
type tuning struct {
	sigmas float64 // how far outside the scatter; three buckets in a row have to be, or two that are half as far again
	floor  float64 // scales Factor−1 and MinChange
}

var tunings = map[string]tuning{
	SensitivityLow:    {sigmas: 4, floor: 1.5},
	SensitivityNormal: {sigmas: 3, floor: 1},
	SensitivityHigh:   {sigmas: 2.5, floor: 0.7},
}
