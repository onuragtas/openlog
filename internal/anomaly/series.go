package anomaly

import (
	"context"
	"math"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
)

// CurvePoint is a value with the normal range at its time. NaN = not known.
type CurvePoint struct {
	At               time.Time
	Value, Low, High float64
}

// maxCurve bounds the points of a curve; a longer change shows its beginning and how it ended or stands.
const maxCurve = 3 * day

// Curve returns the value from some hours before the change to some after it, with the normal range as it is computed from the stored past.
func Curve(ctx context.Context, sc *query.Scope, a *Anomaly, set Settings, holiday func(int64) bool, now time.Time) ([]CurvePoint, error) {
	s := SignalNamed(a.Signal)
	if s == nil {
		return []CurvePoint{}, nil
	}
	started := a.StartedAt.Unix() / StepSeconds
	from, to := started-6*hour, now.Unix()/StepSeconds
	if a.EndedAt != nil {
		to = min(to, a.EndedAt.Unix()/StepSeconds+2*hour)
	}
	from = max(from, to-maxCurve)
	h := &history{signal: s, points: map[int64]Point{}, alive: map[int64]bool{}, first: math.MaxInt64}
	k := a.Key()
	err := readPoints(ctx, sc, [][2]int64{{from - MaxLag*day - 2*hour, to}}, &pointRow{key: k, signal: a.Signal}, func(p pointRow) {
		if p.key == aliveKey {
			h.alive[p.bucket] = true
			return
		}
		h.points[p.bucket] = p.Point
		h.first = min(h.first, p.bucket)
	})
	if err != nil {
		return nil, err
	}
	out := make([]CurvePoint, 0, to-from)
	for b := from; b < to; b++ {
		c := CurvePoint{At: time.Unix(b*StepSeconds, 0).UTC(), Value: h.At(b).V, Low: math.NaN(), High: math.NaN()}
		cond := Conditions{Sensitivity: set.Sensitivity, First: h.first, Holiday: holiday}
		active := b >= started && (a.EndedAt == nil || b < a.EndedAt.Unix()/StepSeconds)
		if active {
			cond.Until = started
		}
		if band := Normal(s, h, b, cond); band.OK && !(active && band.Basis == BasisRecent) {
			c.Low, c.High = band.Low, band.High
		} else if active {
			c.Low, c.High = a.Low, a.High
		}
		out = append(out, c)
	}
	return out, nil
}

// Holidays returns whether a bucket is on a day of the organization's holiday calendars; nil without one.
func (s *Store) Holidays(ctx context.Context, orgID string) (func(int64) bool, error) {
	return s.holidays(ctx, orgID)
}
