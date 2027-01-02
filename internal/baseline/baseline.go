// Package baseline holds the statistics that say what is normal for a value: the baseline alert rules (docs/contracts/alerting.md §2.12)
// and the automatic detection of sudden changes (§8) both use them.
package baseline

import (
	"math"
	"sort"
)

// MADScale makes the median absolute deviation a consistent estimator of σ for normally distributed data.
const MADScale = 1.4826

// Median returns the median, NaN without values. vs is left as it is.
func Median(vs []float64) float64 {
	if len(vs) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), vs...)
	sort.Float64s(s)
	return sortedMedian(s)
}

func sortedMedian(s []float64) float64 {
	if n := len(s); n%2 == 1 {
		return s[n/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// Center returns the median of the samples and their robust spread.
//
// The centre is the median and the scale is 1.4826 × MAD (the median absolute deviation, scaled so that it estimates σ for normally
// distributed data) rather than mean + standard deviation: a baseline is computed over a history that contains the previous incidents,
// and mean/stddev have a breakdown point of 0 — one past spike raises the centre and inflates the band for the whole lookback, so the
// next real anomaly is swallowed. The median and the MAD only move once half the samples are outliers.
func Center(samples []float64) (mid, sigma float64) {
	mid = Median(samples)
	devs := make([]float64, len(samples))
	for i, v := range samples {
		devs[i] = math.Abs(v - mid)
	}
	sort.Float64s(devs)
	if len(devs) == 0 {
		return mid, math.NaN()
	}
	return mid, MADScale * sortedMedian(devs)
}
