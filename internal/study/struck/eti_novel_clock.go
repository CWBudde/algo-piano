package struck

import (
	"cmp"
	"encoding/json"
	"fmt"

	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
)

// The clock maps elapsed time to distance travelled in nominal-pitch
// samples. Estimate the repeat lag, including fractional samples, jointly
// across partials rather than following a possibly weak fundamental.
const etiClockHop = sr / 50

func etiClock(x []float64, key int) []float64 {
	nominal := float64(sr) / kit.PitchHz(key)
	speeds := make([]float64, 1+(len(x)-1)/etiClockHop)
	lo, hi := int(.96*nominal), int(1.04*nominal)
	for j := range speeds {
		start := max(0, min(len(x)-hi-3*etiClockHop, j*etiClockHop-(hi+3*etiClockHop)/2))
		loss := make([]float64, hi-lo+1)
		for k := range loss {
			lag := lo + k
			for i := start; i < start+3*etiClockHop; i += 4 {
				d := x[i] - x[i+lag]
				loss[k] += d * d
			}
		}
		k := slices.Index(loss, slices.Min(loss))
		lag := float64(k + lo)
		if k > 0 && k < len(loss)-1 {
			a, b, c := loss[k-1], loss[k], loss[k+1]
			if a+c > 2*b {
				lag += .5 * (a - c) / (a + c - 2*b)
			}
		}
		speeds[j] = nominal / lag
	}
	for j := range speeds {
		m := slices.Clone(speeds[max(0, j-2):min(len(speeds), j+3)])
		slices.Sort(m)
		if math.Abs(speeds[j]-m[len(m)/2]) > .002 {
			speeds[j] = m[len(m)/2]
		}
	}
	return speeds
}

func etiClockPositions(n int, speeds []float64) []float64 {
	p := make([]float64, n)
	for i := 1; i < n; i++ {
		j := (i - 1) / etiClockHop
		t := (float64((i-1)%etiClockHop) + .5) / etiClockHop
		p[i] = p[i-1] + (1-t)*speeds[j] + t*speeds[min(j+1, len(speeds)-1)]
	}
	return p
}

// Bandlimited interpolation on the two grids. The analytical carriers
// stay below 16 kHz even at the largest permitted clock deviation.
func etiClockSample(x []float64, t float64) float64 {
	j := int(math.Floor(t))
	if t == float64(j) && j >= 0 && j < len(x) {
		return x[j]
	}
	var sum, w float64
	const radius = 16
	for i := j - radius + 1; i <= j+radius; i++ {
		a := math.Pi * (t - float64(i))
		v := math.Sin(a) / a * (.42 + .5*math.Cos(a/radius) + .08*math.Cos(2*a/radius))
		if i >= 0 && i < len(x) {
			sum += v * x[i]
		}
		w += v
	}
	return sum / w
}

// Each atom stores a grid address (scale, center and bin) and two real
// quadratures. Only active samples need an oscillator update.
type etiClockAtom struct {
	Size, Center int
	Bin          float64
	Gain         complex128
}

func (a *etiClockAtom) apply(dst []float64, work []complex128) int {
	n := a.Size
	start := a.Center - n/2
	lo, hi := max(0, start), min(len(dst), start+n)
	step := cmplx.Rect(1, 2*math.Pi*a.Bin/float64(n))
	win := cmplx.Rect(1, 2*math.Pi/float64(n))
	z, w := cmplx.Rect(1, cmplx.Phase(step)*float64(lo-start)), cmplx.Rect(1, cmplx.Phase(win)*float64(lo-start))
	if work == nil {
		for i := lo; i < hi; i++ {
			dst[i] += real(z*a.Gain) * (.5 - .5*real(w))
			z *= step
			w *= win
		}
		return hi - lo
	}
	var xx, xy, yy, rx, ry float64
	for i := lo; i < hi; i++ {
		v := z * complex(.5-.5*real(w), 0)
		work[i-lo] = v
		x, y := real(v), -imag(v)
		xx += x * x
		xy += x * y
		yy += y * y
		rx += dst[i] * x
		ry += dst[i] * y
		z *= step
		w *= win
	}
	if det := xx*yy - xy*xy; det > 1e-10*xx*yy {
		delta := complex((rx*yy-ry*xy)/det, (ry*xx-rx*xy)/det)
		a.Gain += delta
		for i := lo; i < hi; i++ {
			dst[i] -= real(work[i-lo] * delta)
		}
	}
	return hi - lo
}

type etiClockPeak struct {
	atom  etiClockAtom
	score float64
}

func etiClockScan(x []float64, n int) []etiClockPeak {
	fft := fourier.NewFFT(n)
	frame := make([]float64, n)
	bins := make([]complex128, n/2+1)
	win := kit.Hann(n + 1)
	var peaks []etiClockPeak
	for center := 0; center < len(x)+n/4; center += n / 2 {
		start := center - n/2
		clear(frame)
		norm := 0.
		for i := max(0, start); i < min(len(x), start+n); i++ {
			w := win[i-start]
			frame[i-start] = w * x[i]
			norm += w * w
		}
		fft.Coefficients(bins, frame)
		power := func(j int) float64 { return real(bins[j] * cmplx.Conj(bins[j])) }
		first := max(2, int(math.Ceil(28.*float64(n)/sr)))
		for k := first; k <= 15000*n/sr; k++ {
			p := power(k)
			if p < 1e-14 || p < power(k+1) || k > first && p <= power(k-1) {
				continue
			}
			bin := float64(k)
			if p > power(k-1) {
				l, h := math.Log(max(power(k-1)/p, 1e-12)), math.Log(max(power(k+1)/p, 1e-12))
				bin += .5 * (l - h) / (l + h)
			}
			peaks = append(peaks, etiClockPeak{etiClockAtom{n, center, bin, 0}, p / norm})
		}
	}
	return peaks
}

// Fit a sparse dictionary of overlapping wave packets in the tine clock.
// Early rounds favor coherent lines. Later rounds spend the remaining
// budget on local detail. Re-project after every group to prevent adjacent
// resolutions from fitting the same energy twice.
func etiClockFit(x []float64, budget int) []etiClockAtom {
	residual := slices.Clone(x)
	var atoms []etiClockAtom
	work := make([]complex128, 262144)
	for pass := 0; pass < 12 && len(atoms) < budget; pass++ {
		var peaks []etiClockPeak
		for _, n := range []int{1024, 4096, 16384, 65536, 262144} {
			peaks = append(peaks, etiClockScan(residual, n)...)
		}
		slices.SortFunc(peaks, func(a, b etiClockPeak) int { return cmp.Compare(b.score, a.score) })
		before := len(atoms)
		for _, p := range peaks {
			a := p.atom
			if len(atoms) == budget || len(atoms)-before >= max(24, budget/7) || p.score < peaks[0].score*1e-5 {
				break
			}
			clash := false
			for _, b := range atoms[before:] {
				if 2*math.Abs(float64(a.Center-b.Center)) < float64(a.Size+b.Size) && math.Abs(a.Bin/float64(a.Size)-b.Bin/float64(b.Size)) < 2.5/float64(min(a.Size, b.Size)) {
					clash = true
					break
				}
			}
			if clash {
				continue
			}
			a.apply(residual, work)
			atoms = append(atoms, a)
		}
		if before == len(atoms) {
			break
		}
	}
	for pass := 0; pass < 3; pass++ {
		for j := range atoms {
			if pass%2 == 0 {
				j = len(atoms) - j - 1
			}
			atoms[j].apply(residual, work)
		}
	}
	return atoms
}

func etiFitClock(x []float64, key int) etiClockModel {
	return etiFitClockAt(x, etiClock(x, key))
}

func etiFitClockAt(x, speeds []float64) etiClockModel {
	pos := etiClockPositions(len(x), speeds)
	u := make([]float64, int(pos[len(pos)-1])+1)
	j := 0
	for i := range u {
		for j+1 < len(pos)-1 && pos[j+1] < float64(i) {
			j++
		}
		u[i] = etiClockSample(x, float64(j)+(float64(i)-pos[j])/(pos[j+1]-pos[j]))
	}
	return etiClockModel{Speeds: speeds, Atoms: etiClockFit(u, 1440)}
}

// The six-second patch contains no recorded samples. Rendering reconstructs
// the warped signal from finite-duration oscillators and reads it on the
// integrated phase trajectory.
type etiClockModel struct {
	Speeds []float64
	Atoms  []etiClockAtom
}

func (m etiClockModel) render() ([]float64, int, int) {
	speeds, atoms := m.Speeds, m.Atoms
	pos := etiClockPositions(6*sr, speeds)
	u := make([]float64, int(pos[len(pos)-1])+1)
	updates := 0
	for _, a := range atoms {
		updates += a.apply(u, nil)
	}
	y := make([]float64, len(pos))
	for i, t := range pos {
		y[i] = etiClockSample(u, t)
	}
	return y, len(speeds) + 5*len(atoms), updates
}

// Store real and imaginary excitation explicitly for a portable JSON patch.
func (a etiClockAtom) MarshalJSON() ([]byte, error) {
	return json.Marshal([5]float64{float64(a.Size), float64(a.Center), a.Bin, real(a.Gain), imag(a.Gain)})
}
func (a *etiClockAtom) UnmarshalJSON(b []byte) error {
	var v []float64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if len(v) != 5 || v[0] < 1024 || v[0] > 262144 || v[1] < 0 || v[1] > 8*sr || v[2] <= 0 || v[2] >= v[0]/2 {
		return fmt.Errorf("invalid clock atom")
	}
	*a = etiClockAtom{int(v[0]), int(v[1]), v[2], complex(v[3], v[4])}
	return nil
}
