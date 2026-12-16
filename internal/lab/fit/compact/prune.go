package compact

import (
	"math"
	"math/cmplx"
	"sort"
)

// Keep the strongest damped components. The score discounts short
// transients and gives quieter upper partials a chance to survive.
func (v *voice) prune(limit int, tilt float64) {
	if limit == 0 || limit >= len(v.Poles) {
		return
	}
	rank := func(p pole) float64 {
		duration := float64(v.Samples) / float64(v.Rate)
		if p.Loss > 0 {
			duration = -math.Expm1(-2*p.Loss*duration) / (2 * p.Loss)
		}
		return cmplx.Abs(p.amp()) * math.Sqrt(duration) * math.Pow(p.Hz, tilt)
	}
	sort.SliceStable(v.Poles, func(i, j int) bool { return rank(v.Poles[i]) > rank(v.Poles[j]) })
	v.Poles = v.Poles[:limit]
}
