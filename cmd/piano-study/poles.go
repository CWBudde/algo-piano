package main

import (
	"math"
	"math/cmplx"
)

// A pole represents one independently damped component of a partial.
// Fit on the demodulated control grid, then discard that grid completely.
type pole struct {
	Hz, Loss, Release float64
	Real, Imag        float64
}

func (p pole) amp() complex128 { return complex(p.Real, p.Imag) }

func (v *voice) compress(count int, rise, weight float64) {
	v.Rise = rise
	for _, m := range v.Modes {
		target := make([]complex128, len(m.Controls))
		for j, a := range m.Controls {
			target[j] = complex(float64(a[0]), float64(a[1]))
		}
		poles := decompose(target, count, float64(v.Hop)/float64(v.Rate), rise, weight)
		for _, p := range poles {
			p.Hz += m.Hz
			if p.Hz > 0 && p.Hz < float64(v.Rate)/2 {
				v.Poles = append(v.Poles, p)
			}
		}
	}
	v.Modes = nil
	v.compressNoise()
}

func (v *voice) compressNoise() {
	// Retain log spectral envelopes at a small set of attack, sustain
	// and release times. Average interior levels in the log domain.
	if len(v.Noise) == 0 {
		return
	}
	for _, sec := range []float64{0, .023, .046, .09, .18, .4, .8, 1.5, 2.5, 3.5, 3.7, 4.5, 5.5, 5.9, 1e4} {
		k := min(len(v.Noise)-1, int(math.Round(sec*float64(v.Rate)/(noiseN/2))))
		if len(v.Knots) > 0 && k == v.Knots[len(v.Knots)-1] {
			continue
		}
		v.Knots = append(v.Knots, k)
	}
	levels := make([][]float32, len(v.Knots))
	for i, k := range v.Knots {
		levels[i] = make([]float32, len(v.Noise[k]))
		radius := 0
		if i > 0 && i < len(v.Knots)-1 {
			radius = min(k-v.Knots[i-1], v.Knots[i+1]-k) / 2
		}
		for b := range levels[i] {
			var sum float64
			for j := k - radius; j <= k+radius; j++ {
				sum += math.Log(max(1e-14, float64(v.Noise[j][b])))
			}
			levels[i][b] = float32(math.Exp(sum / float64(2*radius+1)))
		}
	}
	v.Noise = levels
}

func attack(t, rise float64) float64 {
	u := min(1, t/rise)
	return u * u * (3 - 2*u)
}

// Greedy matching pursuit with cyclic residual refits. For each frequency
// and decay trial solve the complex gain analytically. Exponential state
// updates keep both trial projection and synthesis linear in duration.
func decompose(target []complex128, count int, dt, rise, weight float64) []pole {
	residual := append([]complex128(nil), target...)
	shape := make([]float64, len(target))
	for j := range shape {
		w := math.Exp(min(5., weight*float64(j)*dt))
		shape[j] = attack(float64(j)*dt, rise) * w
		residual[j] *= complex(w, 0)
	}
	release := int(math.Ceil(3.5 / dt))
	visit := func(p pole, fn func(int, complex128)) {
		z := complex(1., 0)
		step := cmplx.Rect(math.Exp(-p.Loss*dt), 2*math.Pi*p.Hz*dt)
		for j, w := range shape {
			if j == release {
				// The first control after note-off has already decayed for
				// the fractional hop between the event and this control.
				z *= complex(math.Exp(-p.Release*(float64(j)*dt-3.5)), 0)
				step *= complex(math.Exp(-p.Release*dt), 0)
			}
			fn(j, z*complex(w, 0))
			z *= step
		}
	}
	var found []pole
	for pass := 0; pass < 6; pass++ {
		for i := 0; i < count; i++ {
			var best pole
			var quality float64
			try := func(p pole) {
				var dot complex128
				var e float64
				visit(p, func(j int, z complex128) {
					dot += residual[j] * cmplx.Conj(z)
					e += real(z)*real(z) + imag(z)*imag(z)
				})
				if e == 0 {
					return
				}
				score := (real(dot)*real(dot) + imag(dot)*imag(dot)) / e
				if score > quality {
					quality = score
					best = p
					best.Real, best.Imag = real(dot)/e, imag(dot)/e
				}
			}
			if pass == 0 {
				for _, loss := range []float64{.12, .55, 2, 7, 24, 70} {
					for k := -16; k <= 16; k++ {
						try(pole{Hz: float64(k) * max(.125, loss/32), Loss: loss, Release: 1})
					}
				}
				found = append(found, pole{})
			} else {
				prior := found[i]
				visit(prior, func(j int, z complex128) { residual[j] += prior.amp() * z })
				try(prior)
			}
			for _, delta := range []float64{.5, .2, .08, .03, .01, .003} {
				a := best
				for _, sign := range []float64{-1, 1} {
					p := a
					p.Hz += sign * delta * max(1, p.Loss/4)
					try(p)
					p = a
					p.Loss *= 1 + sign*delta
					try(p)
					if release < len(target) {
						p = a
						p.Release = max(0, p.Release+sign*delta*max(1, p.Release))
						try(p)
					}
				}
			}
			found[i] = best
			visit(best, func(j int, z complex128) { residual[j] -= best.amp() * z })
		}
	}
	return found
}

func (v voice) ring(y []float64, ratio float64) {
	for _, p := range v.Poles {
		f := p.Hz * ratio
		if f >= float64(v.Rate)/2 {
			continue
		}
		step := cmplx.Rect(math.Exp(-p.Loss/float64(v.Rate)), 2*math.Pi*f/float64(v.Rate))
		split := min(len(y), v.Rate*7/2)
		z := accumulate(y[:split], p.amp(), step)
		if split < len(y) {
			accumulate(y[split:], z, step*complex(math.Exp(-p.Release/float64(v.Rate)), 0))
		}
	}
	for i := 0; i < min(len(y), int(math.Ceil(v.Rise*float64(v.Rate)))); i++ {
		y[i] *= attack(float64(i)/float64(v.Rate), v.Rise)
	}
}

func (v voice) radiation(frame int, dst []float32) []float32 {
	if len(v.Knots) == 0 {
		return v.Noise[frame]
	}
	for i := 1; i < len(v.Knots); i++ {
		if frame > v.Knots[i] {
			continue
		}
		u := float64(frame-v.Knots[i-1]) / float64(v.Knots[i]-v.Knots[i-1])
		for b, a := range v.Noise[i-1] {
			dst[b] = float32(float64(a) * math.Pow(float64(v.Noise[i][b])/float64(a), u))
		}
		return dst
	}
	return v.Noise[len(v.Noise)-1]
}

// Four independent phases hide the latency of the recursive multiply.
// Return the exact next phase index even for non-multiple release points.
func accumulate(y []float64, z, step complex128) complex128 {
	a := z
	b := a * step
	c := b * step
	d := c * step
	stride := step * step
	stride *= stride
	for len(y) >= 4 {
		y[0] += real(a)
		y[1] += real(b)
		y[2] += real(c)
		y[3] += real(d)
		a *= stride
		b *= stride
		c *= stride
		d *= stride
		y = y[4:]
	}
	for i := range y {
		y[i] += real(a)
		a *= step
	}
	return a
}
