package struck

import (
	"encoding/json"
	"math"
	"math/cmplx"
	"os"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type gapMode struct {
	hz, rate, sustain float64
	z                 complex128
	harmonic          int
}

type gapRoot struct {
	key       int
	hz, level float64
	modes     []gapMode
}

func parseGapRoot(args []string) gapRoot {
	k := kit.Must(strconv.Atoi(args[0]))
	f := kit.Must(strconv.ParseFloat(args[1], 64))
	layer := kit.Must(strconv.Atoi(args[2]))
	return loadGapRoot(k, f, layer, args[3])
}

func loadGapRoot(k int, f float64, layer int, path string) gapRoot {
	kit.Assert(k >= 0 && k <= 127 && f > 0 && f < sr/2 && layer >= 0, "invalid root")
	var poles []modal.Pole
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), &poles))
	r := gapRoot{key: k, hz: f}
	for _, p := range poles {
		kit.Assert(p.Hz > 0 && p.Hz < sr/2 && p.Rate >= 0 && layer < len(p.X) && layer < len(p.Y), "invalid pole or layer for key %d", k)
		r.modes = append(r.modes, gapMode{p.Hz, p.Rate, p.Rate, complex(p.X[layer], p.Y[layer]), int(math.Round(p.Hz / f))})
	}
	r.level = kit.RMS(gapRender(r.modes, opening, false))
	kit.Assert(r.level > 0, "silent root %d", k)
	return r
}

// Integrate each demodulated harmonic over the first 200 ms.
func openingPhasors(modes []gapMode, f float64) map[int]complex128 {
	phase := map[int]complex128{}
	for _, m := range modes {
		delta := m.hz - float64(m.harmonic)*f
		w := complex(-m.rate, 2*math.Pi*delta)
		integral := complex(.2, 0)
		if cmplx.Abs(w) > 1e-8 {
			integral = (cmplx.Exp(.2*w) - 1) / w
		}
		phase[m.harmonic] += m.z * integral
	}
	return phase
}

// Shift each harmonic as a group, preserving beat frequencies.
func (r gapRoot) shift(target float64) []gapMode {
	phase := openingPhasors(r.modes, r.hz)
	var modes []gapMode
	for _, m := range r.modes {
		delta := m.hz - float64(m.harmonic)*r.hz
		m.hz = float64(m.harmonic)*target + delta
		if m.hz > 0 && m.hz < 23000 {
			modes = append(modes, m)
		}
	}
	for i, m := range modes {
		if m.harmonic > 0 {
			modes[i].z *= cmplx.Rect(1, -cmplx.Phase(phase[m.harmonic]))
		}
	}
	return modes
}

// Select sustained partials by amplitude at the end of the opening.
// Exclude weak residues below -40 dB relative to the opening RMS.
type harmonicPeak struct{ rate, peak, energy float64 }

func dominantRates(modes []gapMode, level float64) map[int]harmonicPeak {
	rates := map[int]harmonicPeak{}
	for _, m := range modes {
		h := m.harmonic
		a := cmplx.Abs(m.z) * math.Exp(-.2*m.rate)
		p := rates[h]
		p.energy += a * a
		if h > 0 && a > .01*level && a > p.peak {
			p.peak, p.rate = a, m.rate
		}
		rates[h] = p
	}
	return rates
}

// Reduce only long-lived contributions transposed far from their root.
// A split or beating cluster gives less evidence for a single decay rate.
func adaptiveWeight(distance int, a, b harmonicPeak) float64 {
	if a.energy == 0 || b.energy == 0 {
		return 0
	}
	confidence := min(a.peak*a.peak/a.energy, b.peak*b.peak/b.energy)
	return kit.Clip(float64(distance-6)/12, 0, 1) * confidence
}

func gapMix(lo, hi gapRoot, k int, adaptive bool) []gapMode {
	kit.Assert(lo.key < k && k < hi.key, "target must be strictly between roots")
	t := float64(k-lo.key) / float64(hi.key-lo.key)
	f := lo.hz * math.Pow(hi.hz/lo.hz, t)
	left, right := lo.shift(f), hi.shift(f)
	a, b := dominantRates(left, lo.level), dominantRates(right, hi.level)
	// Match the dominant rates, retaining rate ratios within each cluster.
	// Unmatched partials keep their original decay.
	for side, modes := range [][]gapMode{left, right} {
		gain := (1 - t) / lo.level
		if side == 1 {
			gain = t / hi.level
		}
		for i, m := range modes {
			modes[i].z *= complex(gain, 0)
			p, q := a[m.harmonic], b[m.harmonic]
			x, y := p.rate, q.rate
			if x > 0 && y > 0 {
				base := x
				if side == 1 {
					base = y
				}
				rate := m.rate * ((1-t)*x + t*y) / base
				if adaptive {
					distance := k - lo.key
					if side == 1 {
						distance = hi.key - k
					}
					rate = m.rate + adaptiveWeight(distance, p, q)*max(0, rate-m.rate)
				}
				modes[i].sustain = rate
			}
		}
	}
	mix := append(left, right...)
	level := kit.RMS(gapRender(mix, opening, false))
	kit.Assert(level > 0, "silent mix")
	gain := lo.level * math.Pow(hi.level/lo.level, t) / level
	for i := range mix {
		mix[i].z *= complex(gain, 0)
	}
	return mix
}

func gapRender(modes []gapMode, n int, damped bool) []float64 {
	out := make([]float64, n)
	for _, m := range modes {
		z := m.z
		angle := 2 * math.Pi * m.hz / sr
		step := cmplx.Rect(math.Exp(-m.rate/sr), angle)
		for i := range out {
			if damped && i == opening {
				step = cmplx.Rect(math.Exp(-m.sustain/sr), angle)
			}
			out[i] += real(z)
			z *= step
		}
	}
	for i := range min(768, n) {
		t := float64(i+1) / 768
		out[i] *= t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
	}
	return out
}

func gapStudy(args []string) {
	adaptive := len(args) == 11 && args[0] == "adaptive"
	if adaptive {
		args = args[1:]
	}
	kit.Assert(len(args) == 10, "gap [adaptive] LO_KEY LO_HZ LO_LAYER LO_JSON HI_KEY HI_HZ HI_LAYER HI_JSON TARGET NEW.npy")
	mix := gapMix(parseGapRoot(args[:4]), parseGapRoot(args[4:8]), kit.Must(strconv.Atoi(args[8])), adaptive)
	data := kit.NewArray([][]float64{gapRender(mix, 5*sr, false), gapRender(mix, 5*sr, true)})
	f := kit.Must(os.OpenFile(args[9], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	_, err := f.Write(kit.EncodeNPY(data))
	closeErr := f.Close()
	kit.Check(err)
	kit.Check(closeErr)
}
