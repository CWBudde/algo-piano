package struck

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One knot of a sparse oscillator envelope. Oscillators at the same
// frequency share a time origin. The sine-squared lobes overlap by half,
// so successive equal gains make one uninterrupted sinusoid. Each lobe
// and its derivative vanish at either edge, including for isolated peaks.
type etiRidgeKnot struct {
	center, half int
	hz           float64
	gain         complex128
}

func (r etiRidgeKnot) span(n int) (int, int) {
	return max(0, r.center-r.half), min(n, r.center+r.half)
}

// Fit the two quadratures jointly. Keep them separate here because the
// attack, clipped end windows and very low tones can break orthogonality.
// Coordinate descent revisits the lobes after subtracting their neighbors.
func (r *etiRidgeKnot) project(residual []float64, work []complex128) {
	lo, hi := r.span(len(residual))
	w := kit.Hann(2*r.half + 1)
	angle := 2 * math.Pi * r.hz / sr
	z, step := cmplx.Rect(1, angle*float64(lo)), cmplx.Rect(1, angle)
	var xx, xy, yy, rx, ry float64
	for i := lo; i < hi; i++ {
		a := w[i-r.center+r.half]
		if i < 12 {
			a *= .5 - .5*math.Cos(math.Pi*float64(i)/12)
		}
		x, y := a*real(z), -a*imag(z)
		work[i-lo] = complex(x, y)
		xx += x * x
		xy += x * y
		yy += y * y
		rx += residual[i] * x
		ry += residual[i] * y
		z *= step
	}
	det := xx*yy - xy*xy
	if det <= 1e-8*(xx+yy)*(xx+yy) {
		return
	}
	a, b := (rx*yy-ry*xy)/det, (ry*xx-rx*xy)/det
	r.gain += complex(a, b)
	for j, v := range work[:hi-lo] {
		residual[lo+j] -= a*real(v) + b*imag(v)
	}
}

// Spectral peaks propose frequencies only. No bins are kept for synthesis.
// Use short supports for attack detail, then longer ones to resolve
// inharmonic ringing. Restrict steady-state corrections to local peaks
// clear of the surrounding floor, with no assumed harmonic grid.
func etiRidgeFit(x []float64, key int) []etiRidgeKnot {
	type scale struct{ half, end, limit int }
	scales := []scale{
		{sr / 50, sr / 4, 14},     // 40 ms
		{sr / 250, sr / 4, 6},     // 8 ms
		{2 * sr / 25, len(x), 10}, // 160 ms
		{sr / 25, len(x), 3},      // 80 ms
	}
	var knots []etiRidgeKnot
	work := make([]complex128, 4*sr/25)
	residual := slices.Clone(x)
	minHz := min(50., .5*kit.PitchHz(key))
	for _, s := range scales {
		length := 2 * s.half
		n := 1
		for n < 2*length {
			n *= 2
		}
		bin := float64(sr) / float64(n)
		width := int(math.Ceil(float64(n) / float64(length)))
		power := etiPowerWindow(length, n)
		buf := make([]float64, length)
		for center := 0; center <= s.end; center += s.half {
			clear(buf)
			copy(buf[max(0, s.half-center):], residual[max(0, center-s.half):min(len(x), center+s.half)])
			p := power(buf)
			type peak struct{ hz, power float64 }
			var peaks []peak
			for i := max(1, int(math.Ceil(minHz/bin))); i <= n/3; i++ {
				v := p[i]
				if v < 1e-10 || v <= p[i-1] || v < p[i+1] {
					continue
				}
				if center >= sr/4 {
					// Estimate background outside the central Hann lobe.
					noise := kit.Mean(p[i+3*width : i+9*width])
					if i >= 9*width {
						noise = min(noise, kit.Mean(p[i-9*width:i-3*width]))
					}
					if v < 6*noise {
						continue
					}
				}
				// Parabolic refinement on the log-power spectrum.
				l := math.Log(max(p[i-1], 1e-24) / v)
				h := math.Log(max(p[i+1], 1e-24) / v)
				hz := bin * (float64(i) + .5*(l-h)/(l+h))
				peaks = append(peaks, peak{hz, v})
			}
			slices.SortStableFunc(peaks, func(a, b peak) int { return cmp.Compare(b.power, a.power) })
			first := len(knots)
			for _, p := range peaks {
				if len(knots)-first >= s.limit {
					break
				}
				hz := p.hz
				// Keep an established ridge locked across neighboring windows
				// while small local detuning is carried by the complex envelope.
				best := .35 * sr / float64(length)
				for j := first - 1; j >= 0; j-- {
					q := knots[j]
					if q.half != s.half || q.center != center-s.half {
						break
					}
					if d := math.Abs(q.hz - p.hz); d < best {
						best, hz = d, q.hz
					}
				}
				if slices.ContainsFunc(knots[first:], func(q etiRidgeKnot) bool { return math.Abs(q.hz-hz) < 1.5*sr/float64(length) }) {
					continue
				}
				r := etiRidgeKnot{center: center, half: s.half, hz: hz}
				r.project(residual, work)
				if cmplx.Abs(r.gain) > 0 {
					knots = append(knots, r)
				}
			}
		}
	}
	for pass := range 5 {
		for i := range knots {
			if pass%2 == 0 {
				i = len(knots) - 1 - i
			}
			knots[i].project(residual, work)
		}
	}
	return knots
}

// Playback uses only start, scale, carrier and complex excitation. No
// analysis buffers or residual samples are needed for reconstruction.
func etiRidgeAdd(out []float64, knots []etiRidgeKnot) (params, updates int) {
	for _, r := range knots {
		lo, hi := r.span(len(out))
		w := kit.Hann(2*r.half + 1)
		angle := 2 * math.Pi * r.hz / sr
		z, step := r.gain*cmplx.Rect(1, angle*float64(lo)), cmplx.Rect(1, angle)
		for i := lo; i < hi; i++ {
			a := w[i-r.center+r.half]
			if i < 12 {
				a *= .5 - .5*math.Cos(math.Pi*float64(i)/12)
			}
			out[i] += a * real(z)
			z *= step
		}
		params += 5
		updates += hi - lo
	}
	return params, updates
}

func etiNovelRidges(x []float64, key int, modes []gapMode) (out []float64, params int, updates int) {
	kit.Assert(len(x) == 6*sr, "expected six-second strike")
	base := gapRender(modes, len(x), false)
	out, params, updates = etiDynamicAttack(x, base, modes)
	knots := etiRidgeFit(kit.Sub(x, out), key)
	p, u := etiRidgeAdd(out, knots)
	return out, params + p + 4*len(modes), updates + u + len(modes)*len(x)
}
