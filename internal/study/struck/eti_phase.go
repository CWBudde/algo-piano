package struck

import (
	"math"
	"math/cmplx"
	"slices"
)

// Positive lag means the upper strike arrives later. Use equal-length
// windows, with enough margin for half a fundamental cycle either way.
func etiLag(lo, hi []float64, limit int) int {
	best, lag := -1., 0
	for d := -limit; d <= limit; d++ {
		var ab, aa, bb float64
		for i := limit; i < len(lo)-limit; i++ {
			a, b := lo[i], hi[i+d]
			ab += a * b
			aa += a * a
			bb += b * b
		}
		if aa*bb > 0 {
			s := ab / math.Sqrt(aa*bb)
			if s > best || s == best && absLag(d) < absLag(lag) {
				best, lag = s, d
			}
		}
	}
	return lag
}

func absLag(d int) int { return max(d, -d) }

type etiAlignment struct {
	lo, hi   []gapMode
	delay    float64
	residual map[int]float64
}

func etiAlign(lo, hi []gapMode, f float64) etiAlignment {
	d := etiLag(gapRender(lo, opening, false), gapRender(hi, opening, false), int(sr/(2*f)))
	a := etiAlignment{lo, hi, float64(d) / sr, make(map[int]float64)}
	// Advance the upper strike in phase only. Keep the attack window
	// and decay envelope fixed, then measure residual group rotations.
	advanced := slices.Clone(hi)
	for i, m := range advanced {
		advanced[i].z *= cmplx.Rect(1, 2*math.Pi*m.hz*a.delay)
	}
	left, right := openingPhasors(lo, f), openingPhasors(advanced, f)
	for h, z := range left {
		if h > 0 && z != 0 && right[h] != 0 {
			a.residual[h] = cmplx.Phase(z * cmplx.Conj(right[h]))
		}
	}
	return a
}

// Rotate both anchors to the interpolated time and phase before mixing.
// At either endpoint the surviving anchor has exactly zero rotation.
func (a etiAlignment) blend(t float64, harmonic bool) []gapMode {
	out := slices.Clone(a.lo)
	for i, m := range out {
		angle := 2 * math.Pi * m.hz * a.delay
		if harmonic {
			angle += a.residual[m.harmonic]
		}
		out[i].z = cmplx.Rect(1-t, -t*angle)*m.z + cmplx.Rect(t, (1-t)*angle)*a.hi[i].z
	}
	return out
}

// fundamentalDrift measures separation in degrees between the two aligned
// fundamental clusters over a 200 ms window starting at sec. The common
// carrier cancels when comparing the phasors.
func (a etiAlignment) fundamentalDrift(f, sec float64) float64 {
	x, y := slices.Clone(a.lo), slices.Clone(a.hi)
	for i, m := range x {
		if m.harmonic != 1 {
			continue
		}
		angle := 2*math.Pi*m.hz*a.delay + a.residual[1]
		step := cmplx.Rect(math.Exp(-m.rate*sec), 2*math.Pi*(m.hz-f)*sec)
		x[i].z *= step
		y[i].z *= step * cmplx.Rect(1, angle)
	}
	z := openingPhasors(x, f)[1] * cmplx.Conj(openingPhasors(y, f)[1])
	if z == 0 {
		return math.NaN()
	}
	return math.Abs(cmplx.Phase(z)) * 180 / math.Pi
}
