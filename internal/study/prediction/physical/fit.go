// Package physical compares two single-string contact solvers with shared parameters.
package physical

import (
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const rate = 48000

type stringFit struct{ hz, b, loss, slope, stiffness, position float64 }

func (s stringFit) partial(n float64) float64 { return s.hz * n * math.Sqrt((1+s.b*n*n)/(1+s.b)) }

// FitPanel estimates a shared string and hammer from multiple training velocities.
// All outputs are dry bridge signals. The caller calibrates their level.
func FitPanel(key int, velocities []int, train [][]float64, target int) (modal, dwg []float64, trainingModal [][]float64, err error) {
	s, err := fitString(key, velocities, train, target)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, v := range velocities {
		trainingModal = append(trainingModal, s.render(v, rate, false))
	}
	return s.render(target, rate, false), s.render(target, rate, true), trainingModal, nil
}
func fitString(key int, velocities []int, train [][]float64, target int) (stringFit, error) {
	if key < 21 || key > 108 || len(train) < 2 || len(velocities) != len(train) || target < 1 || target > 127 {
		return stringFit{}, fmt.Errorf("invalid panel")
	}
	for i, x := range train {
		if len(x) != 2*rate || !kit.Finite(x) || kit.RMS(x[:9600]) <= 0 || velocities[i] < 1 || velocities[i] > 127 || (i > 0 && velocities[i] <= velocities[i-1]) {
			return stringFit{}, fmt.Errorf("invalid strike %d", i)
		}
	}
	s := estimate(key, train)
	var ref [][]float64
	for _, x := range train {
		ref = append(ref, bands(x))
	}
	best := math.Inf(1)
	for _, k := range []float64{1e9, 4e9, 16e9, 64e9} {
		for _, p := range []float64{.09, .115, .14, .165} {
			trial := s
			trial.stiffness, trial.position = k, p
			var score float64
			for i, v := range velocities {
				for _, wave := range []bool{false, true} {
					y := bands(trial.render(v, 6144, wave))
					for j, a := range ref[i] {
						score += (a - y[j]) * (a - y[j])
					}
				}
			}
			if score < best {
				best, s = score, trial
			}
		}
	}
	return s, nil
}
func bands(x []float64) []float64 {
	p := kit.PaddedSpectrum(x[:6144], kit.Hann(6144), 8192)
	var out []float64
	for lo := 0; lo < 2048; {
		hi := max(16, lo*2)
		out = append(out, kit.Sum(p[lo:hi]))
		lo = hi
	}
	total := max(kit.Sum(out), 1e-30)
	for i, a := range out {
		out[i] = math.Log(max(a/total, 1e-5))
	}
	return out
}

func estimate(key int, train [][]float64) stringFit {
	const size = 131072
	const bin = float64(rate) / size
	power := make([]float64, size/2+1)
	for _, x := range train {
		p := kit.PaddedSpectrum(x[:rate], kit.Hann(rate), size)
		total := kit.Sum(p)
		for i, a := range p {
			power[i] += a / total
		}
	}
	var s stringFit
	best := -1.
	for cents := -55.; cents <= 55; cents += .5 {
		hz := kit.PitchHz(key) * math.Exp2(cents/1200)
		for j := 0; j <= 60; j++ {
			trial := stringFit{hz: hz, b: 1e-5 * math.Pow(1000, float64(j)/60)}
			score := 0.
			for n := 1.; n <= 18; n++ {
				f := trial.partial(n)
				if f > 14000 {
					break
				}
				k := int(math.Round(f / bin))
				score += math.Sqrt(power[k] + .5*(power[k-1]+power[k+1]))
			}
			if score > best {
				best, s = score, trial
			}
		}
	}
	// Regress log amplitude decay on squared frequency (kHz).
	var xx, xy, sx, sy, sw float64
	for n := 1.; n <= 48; n++ {
		f := s.partial(n)
		if f > 12000 {
			break
		}
		w := math.Sqrt(power[int(math.Round(f/bin))])
		if w < .003 {
			continue
		}
		for _, a := range train {
			early := component(a[:12000], f)
			late := component(a[24000:36000], f)
			y := kit.Clip(2*math.Log(max(early, 1e-20)/max(late, 1e-20)), .15, 12)
			x := f * f / 1e6
			sw += w
			sx += w * x
			sy += w * y
			xx += w * x * x
			xy += w * x * y
		}
	}
	s.slope = kit.Clip((sw*xy-sx*sy)/max(1e-10, sw*xx-sx*sx), 0, 1.5)
	s.loss = kit.Clip((sy-s.slope*sx)/max(1e-10, sw), .15, 12)
	return s
}
func component(x []float64, hz float64) float64 {
	c := 2 * math.Cos(2*math.Pi*hz/rate)
	var a, b float64
	for i, v := range x {
		a, b = c*a-b+v*(1-math.Cos(2*math.Pi*float64(i)/float64(len(x)))), a
	}
	return math.Sqrt(max(0, a*a+b*b-c*a*b))
}
