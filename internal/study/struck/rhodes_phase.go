package struck

import (
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Demodulate against each signal's own approximate carrier. Removing
// the carrier before phase differencing avoids a high-note wrap limit.
const phaseHop = sr / 100
const phaseHalf = 8 * phaseHop
const turn = 2 * math.Pi

type phaseTrack struct {
	hz    float64
	lines [][]complex128
	level float64
}

func phaseAnalyze(x []float64, k int) phaseTrack {
	return phaseBands(x, gapPitch(x, k))
}

func phaseBands(x []float64, hz float64) phaseTrack {
	t := phaseTrack{hz: hz, level: kit.RMS(x[:opening])}
	n := 1 + (len(x)-2*phaseHalf)/phaseHop
	w := slices.Clone(kit.Hann(2 * phaseHalf))
	for j := range w {
		w[j] *= 4 / float64(len(w)-1)
	}
	mixed := make([]complex128, len(x))
	for h := 1; h <= 12 && float64(h)*hz <= 12000; h++ {
		step := cmplx.Rect(1, -turn*float64(h)*hz/sr)
		z := complex(1., 0.)
		for i, y := range x {
			mixed[i] = complex(y, 0) * z
			z *= step
		}
		line := make([]complex128, n)
		for i := range line {
			seg := mixed[i*phaseHop:]
			var a complex128
			for j, v := range w {
				a += seg[j] * complex(v, 0)
			}
			line[i] = a
		}
		t.lines = append(t.lines, line)
	}
	return t
}

func phaseTime(i int) float64 { return float64(phaseHalf+i*phaseHop) / sr }
func (p phaseTrack) db(h, i int) float64 {
	return kit.DB20(max(1e-12, cmplx.Abs(p.lines[h-1][i])/(math.Sqrt2*p.level)))
}
func (p phaseTrack) hzAt(i int) float64 {
	if i < 3 || i+3 >= len(p.lines[0]) {
		return math.NaN()
	}
	for j := i - 3; j <= i+3; j++ {
		if p.db(1, j) < -45 {
			return math.NaN()
		}
	}
	d := cmplx.Phase(p.lines[0][i+3]*cmplx.Conj(p.lines[0][i-3])) / (turn * .06)
	if math.Abs(d) > min(6., p.hz*.04) {
		return math.NaN()
	}
	return p.hz + d
}

// Within a 100 ms interval compare the observed harmonic phase advance
// to h times the fundamental advance. Constant phase offsets cancel.
func (p phaseTrack) drift(h, i int) (float64, float64) {
	a := p.lines[h-1]
	b := p.lines[0]
	raw := cmplx.Phase(a[i] * cmplx.Conj(a[i-10]))
	common := float64(h) * cmplx.Phase(b[i]*cmplx.Conj(b[i-10]))
	return raw, math.Remainder(raw-common, turn)
}

func phaseUnit(z complex128) complex128 {
	return z / complex(max(1e-30, cmplx.Abs(z)), 0)
}

// Preserve direct sound, attack, noise and off-grid components. Replace
// only narrowband model carriers by the same envelopes rotated by h
// times the observed H1 phase error. No gain or harmonic phase fitting.
// A second output holds a single H1 phase offset for comparison.
func phaseAlign(y []float64, ref, model phaseTrack) (aligned, fixed []float64) {
	n := len(model.lines[0])
	rot := make([]complex128, n)
	for i := range n {
		t := phaseTime(i)
		if t <= .2 || math.IsNaN(ref.hzAt(i)) || math.IsNaN(model.hzAt(i)) {
			continue
		}
		rot[i] = phaseUnit(ref.lines[0][i] * cmplx.Conj(model.lines[0][i]))
	}
	return phaseRotate(y, ref, model, rot)
}

// A zero rotation marks an unreliable frame. The same rotations can
// be shared by multiple readouts demodulated at the same frequency.
func phaseRotate(y []float64, ref, model phaseTrack, rot []complex128) (aligned, fixed []float64) {
	aligned, fixed = slices.Clone(y), slices.Clone(y)
	n := len(model.lines[0])
	weights := make([]float64, n)
	first := -1
	for i, z := range rot {
		if z == 0 {
			continue
		}
		if first < 0 {
			first = i
		}
		weights[i] = 1
	}
	if first < 0 {
		return
	}
	// Taper on both sides of any gap in the common phase estimate.
	for i := range weights {
		for d := 1; d <= 4; d++ {
			if i-d < 0 || i+d >= n || weights[i-d] == 0 || weights[i+d] == 0 {
				weights[i] = min(weights[i], .5-.5*math.Cos(math.Pi*float64(d)/5))
				break
			}
		}
	}
	offset := rot[first] * cmplx.Rect(1, turn*(ref.hz-model.hz)*phaseTime(first))
	rpow := slices.Clone(rot)
	off := offset
	for j := range min(len(ref.lines), len(model.lines)) {
		h := float64(j + 1)
		ms, rs := cmplx.Rect(1, turn*h*model.hz/sr), cmplx.Rect(1, turn*h*ref.hz/sr)
		mc, rc := cmplx.Rect(1, turn*h*model.hz*phaseTime(0)), cmplx.Rect(1, turn*h*ref.hz*phaseTime(0))
		line := model.lines[j]
		for i := 0; i+1 < n; i++ {
			a, b := line[i]*complex(weights[i], 0), line[i+1]*complex(weights[i+1], 0)
			c, d := a*rpow[i], b*rpow[i+1]
			da, dc := (b-a)/phaseHop, (d-c)/phaseHop
			start := phaseHalf + i*phaseHop
			for k := range phaseHop {
				original := a * mc
				aligned[start+k] += real(c*rc - original)
				fixed[start+k] += real(original * (off - 1))
				mc *= ms
				rc *= rs
				a += da
				c += dc
			}
		}
		for i := range rpow {
			rpow[i] *= rot[i]
		}
		off *= offset
	}
	return
}
