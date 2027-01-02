package baseline

import (
	"math"
	"testing"
)

func TestCenterIgnoresOutliers(t *testing.T) {
	mid, sigma := Center([]float64{10, 11, 9, 10, 12, 8, 1000})
	if mid != 10 || math.Abs(sigma-MADScale) > 1e-9 {
		t.Errorf("mid %v sigma %v", mid, sigma)
	}
	if !math.IsNaN(Median(nil)) {
		t.Error("a median of nothing")
	}
}
