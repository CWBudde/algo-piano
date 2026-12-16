// Package modal fits measured damped sinusoids jointly across recorded strikes.
// It implements the struck study's multiscale pursuit and pole refinement
// without the Steinway solver's assumptions about tuning or layer count.
package modal

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"

	algofft "github.com/cwbudde/algo-fft"
)

const sr = 48000
const maxHz = 15000

// Pole shares frequency and exponential decay rate (per second) across layers.
// Each layer starts with complex excitation X+iY.
type Pole struct {
	Hz, Rate float64
	X, Y     []float64
}

// Options controls one joint fit.
type Options struct {
	Modes    int     // Number of poles.
	Passes   int     // Refinement sweeps after pursuit. Zero skips the final sweeps.
	Duration float64 // Seconds to fit, truncating or zero-padding each layer.
	MinHz    float64 // Zero selects the original 75 Hz search / 70 Hz refinement floors.
}

// Fit takes one mono 48 kHz recording per layer, starting at strike onset.
// It normalizes each layer to unit RMS over the first 200 ms, as in the study.
func Fit(layers [][]float64, opts Options) ([]Pole, error) {
	if len(layers) == 0 || opts.Modes <= 0 || opts.Passes < 0 ||
		!(opts.Duration >= .2 && opts.Duration*sr < float64(math.MaxInt/len(layers)/8)) ||
		!(opts.MinHz >= 0 && opts.MinHz < maxHz) {
		return nil, fmt.Errorf("invalid modal fit options %+v for %d layers", opts, len(layers))
	}
	s := solver{layers: len(layers), searchHz: opts.MinHz, minHz: opts.MinHz}
	if opts.MinHz == 0 {
		s.searchHz, s.minHz = 75, 70
	}
	if err := s.initialize(layers, int(math.Round(opts.Duration*sr))); err != nil {
		return nil, err
	}
	var poles []Pole
	for len(poles) < opts.Modes {
		size := min(1+len(poles)/6, 7, opts.Modes-len(poles))
		batch, err := s.pick(size)
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			return nil, fmt.Errorf("no spectral peak found after %d modes", len(poles))
		}
		for _, p := range batch {
			s.improve(&p, 6)
			poles = append(poles, p)
		}
		if len(poles)%20 < len(batch) {
			for i := range poles {
				s.improve(&poles[i], 2)
			}
		}
	}
	for pass := range opts.Passes {
		for i := range poles {
			if pass%2 == 1 {
				i = len(poles) - i - 1
			}
			s.improve(&poles[i], 2)
		}
	}
	return poles, nil
}

type solver struct {
	projection      []float64 // Scratch for the four per-layer dot products.
	layers          int
	searchHz, minHz float64
	residual        []float64 // Interleaved layers share one oscillator recurrence.
	scale           []float64
	plans           []trial
}

type trial struct {
	rate                   float64
	window, scratch, power []float64
	spec                   []complex128
	fft                    func([]complex128, []float64) error
	norm                   float64
}

func (s *solver) initialize(layers [][]float64, n int) error {
	s.projection = make([]float64, 4*s.layers)
	s.residual = make([]float64, n*s.layers)
	s.scale = make([]float64, n)
	for i := range s.scale {
		t := min(1., float64(i+1)/(sr*.016))
		rise := t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
		s.scale[i] = rise * (1 + min(3., float64(i)/sr))
	}
	for l, layer := range layers {
		var q float64
		for i, x := range layer[:min(n, len(layer))] {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return fmt.Errorf("layer %d: non-finite sample at %d", l, i)
			}
			if i < sr/5 {
				q += x * x
			}
			s.residual[i*s.layers+l] = x * (1 + min(3., float64(i)/sr))
		}
		gain := math.Sqrt(float64(sr/5) / q)
		if gain == 0 || math.IsInf(gain, 0) {
			return fmt.Errorf("layer %d: silent or invalid first 200 ms", l)
		}
		for i := range min(n, len(layer)) {
			s.residual[i*s.layers+l] *= gain
		}
	}
	// Slow modes need finer frequency resolution than short transients.
	for k, r := range []float64{.65, 3.8, 17, 75} {
		size := 262144 >> (2 * k)
		p := trial{rate: r, window: make([]float64, min(size, n)), scratch: make([]float64, size),
			power: make([]float64, size/2+1), spec: make([]complex128, size/2+1)}
		if f, err := algofft.NewFastPlanReal64(size); err == nil {
			p.fft = func(dst []complex128, x []float64) error { f.Forward(dst, x); return nil }
		} else {
			a, err := algofft.NewPlanReal64(size)
			if err != nil {
				return err
			}
			p.fft = a.Forward
		}
		for i := range p.window {
			v := math.Exp(-r*float64(i)/sr) * s.scale[i]
			p.window[i] = v
			p.norm += v * v
		}
		s.plans = append(s.plans, p)
	}
	return nil
}

func clip(x, a, b float64) float64 { return min(b, max(a, x)) }

type peak struct{ hz, rate, quality float64 }

func (s *solver) pick(count int) ([]Pole, error) {
	peaks := make([]peak, 0, 5000)
	for _, p := range s.plans {
		clear(p.power)
		for l := range s.layers {
			for i, w := range p.window {
				p.scratch[i] = w * s.residual[i*s.layers+l]
			}
			if err := p.fft(p.spec, p.scratch); err != nil {
				return nil, err
			}
			for i, c := range p.spec {
				p.power[i] += real(c)*real(c) + imag(c)*imag(c)
			}
		}
		df := float64(sr) / float64(len(p.scratch))
		for i := 1; i < len(p.power)-1; i++ {
			if p.power[i] < p.power[i-1] || p.power[i] <= p.power[i+1] {
				continue
			}
			f := df * float64(i)
			if f < s.searchHz || f > maxHz {
				continue
			}
			delta := .5 * (p.power[i-1] - p.power[i+1]) / (p.power[i-1] + p.power[i+1] - 2*p.power[i])
			relative := f / 1500
			bonus := math.Pow(1+relative*relative, .72)
			peaks = append(peaks, peak{f + delta*df, p.rate, p.power[i] / p.norm * bonus})
		}
	}
	slices.SortFunc(peaks, func(a, b peak) int {
		if a.quality > b.quality {
			return -1
		}
		if a.quality < b.quality {
			return 1
		}
		return 0
	})
	var out []Pole
outer:
	for _, a := range peaks {
		for _, b := range out {
			if math.Abs(b.Hz-a.hz) < max(18., .65*max(a.rate, b.Rate)) {
				continue outer
			}
		}
		out = append(out, Pole{Hz: clip(a.hz, s.minHz, maxHz), Rate: a.rate, X: make([]float64, s.layers), Y: make([]float64, s.layers)})
		if len(out) == count {
			break
		}
	}
	return out, nil
}

func (s *solver) add(p Pole, sign float64) {
	z := complex(sign, 0)
	w := cmplx.Rect(math.Exp(-p.Rate/sr), 2*math.Pi*p.Hz/sr)
	stop := min(len(s.scale), int(18*sr/p.Rate))
	for i := 0; i < stop; i++ {
		x, y := real(z)*s.scale[i], -imag(z)*s.scale[i]
		e := s.residual[i*s.layers : (i+1)*s.layers]
		for l, v := range e {
			e[l] = v + (p.X[l]*x + p.Y[l]*y)
		}
		z *= w
	}
}

type proj struct {
	x, y, dx, dy           []float64
	e, et, ett, xx, xy, yy float64
}

func (s *solver) project(p Pole) proj {
	buf, n := s.projection, s.layers
	clear(buf)
	r := proj{x: buf[:n], y: buf[n : 2*n], dx: buf[2*n : 3*n], dy: buf[3*n:]}
	z := complex(1., 0)
	w := cmplx.Rect(math.Exp(-p.Rate/sr), 2*math.Pi*p.Hz/sr)
	stop := min(len(s.scale), int(18*sr/p.Rate))
	for i := 0; i < stop; i++ {
		x, y := real(z)*s.scale[i], -imag(z)*s.scale[i]
		e := s.residual[i*s.layers : (i+1)*s.layers]
		t := float64(i) * (1. / sr)
		r.xx += x * x
		r.xy += x * y
		r.yy += y * y
		u := .5 * (x*x + y*y)
		r.et += u * t
		r.ett += u * t * t
		tx, ty := t*x, t*y
		for l, v := range e {
			r.x[l] += x * v
			r.y[l] += y * v
			r.dx[l] += tx * v
			r.dy[l] += ty * v
		}
		z *= w
	}
	r.e = .5 * (r.xx + r.yy)
	return r
}

// Solve the two regularized normal equations for each strike, then
// pool the gradients for the shared frequency and decay corrections.
func solve(p *Pole, r proj) (float64, float64, float64) {
	ridge := .002
	xx, yy := r.xx+ridge, r.yy+ridge
	d := xx*yy - r.xy*r.xy
	var quality, dhz, dr, mag float64
	mean := r.et / r.e
	for l := range p.X {
		x, y := (r.x[l]*yy-r.y[l]*r.xy)/d, (r.y[l]*xx-r.x[l]*r.xy)/d
		p.X[l], p.Y[l] = x, y
		quality += r.x[l]*x + r.y[l]*y
		mag += x*x + y*y
		dx, dy := r.dx[l]-mean*r.x[l], r.dy[l]-mean*r.y[l]
		dhz += -y*dx + x*dy
		dr -= x*dx + y*dy
	}
	factor := max(1e-16, mag*(r.ett-r.et*mean))
	return quality, dhz / (2 * math.Pi * factor), dr / factor
}

// Restore one mode to the residual, update it, and subtract its best fit.
func (s *solver) improve(p *Pole, reps int) {
	s.add(*p, 1)
	best, hz, rate := solve(p, s.project(*p))
	// Keep the accepted excitation intact on rejected updates.
	a := Pole{X: make([]float64, s.layers), Y: make([]float64, s.layers)}
	for i := 0; i < reps; i++ {
		if math.Abs(hz)+math.Abs(rate) < .00001 {
			break
		}
		a.Hz = clip(p.Hz+clip(hz, -max(.75, p.Rate*.16), max(.75, p.Rate*.16)), s.minHz, maxHz)
		a.Rate = clip(p.Rate+clip(rate, -max(.3, p.Rate*.6), max(.5, p.Rate*.9)), .045, 145)
		v, x, y := solve(&a, s.project(a))
		if v > best {
			*p, a = a, *p
			best, hz, rate = v, x, y
		} else {
			hz *= .4
			rate *= .4
		}
	}
	s.add(*p, -1)
}
