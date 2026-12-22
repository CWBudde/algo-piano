package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One hammer, no free force samples. The panel, mass, launch and acoustic
// transfer functions stay fixed even in the single-take diagnostic.
const (
	inverseStarts = 10
	inverseBudget = 4096
)

type inverseScore struct {
	Level, Score, Attack, Upper, Tail float64
	Curve, Second                     [22]float64
}

func (a inverseScore) allowed(base inverseScore) bool {
	return math.Abs(a.Level-base.Level) <= 1 && a.Score <= base.Score+.005 &&
		a.Attack <= base.Attack+.005 && a.Upper <= base.Upper+.005 && a.Tail >= 0
}

// Reuse FFT storage in the inner loop. Check the result independently
// against the campaign spectra and scores after freezing the search.
type inverseMeter struct {
	fft    feltFFT
	window []float64
	bands  [1024]int
}

func newInverseMeter(k calibration) inverseMeter {
	m := inverseMeter{fft: feltTransform(4096), window: kit.Hann(4096)}
	for j := range m.bands {
		m.bands[j] = c6Bin(k, float64(j)*48000/4096)
	}
	return m
}

func (m *inverseMeter) measure(y []float64, target view) inverseScore {
	scale := kit.RMS(y[:9600])
	a := inverseScore{Level: kit.DB20(scale)}
	for i := range a.Curve {
		for j, w := range m.window {
			m.fft.input[j] = w * y[2048*i+j] / scale
		}
		kit.Check(m.fft.plan.Forward(m.fft.tmp, m.fft.input))
		var signal, ref, second, refSecond float64
		var total, upper, norm [2]float64
		for j, band := range m.bands {
			z := m.fft.tmp[j]
			p := real(z)*real(z) + imag(z)*imag(z)
			mag := math.Sqrt(p)
			power := target.power[i][j]
			if band == 1 {
				signal += p
				ref += power * power
			} else if band == 2 {
				second += p
				refSecond += power * power
			}
			for h, r := range [2]float64{target.mono[i][j], power} {
				d := (mag - r) * (mag - r)
				total[h] += d
				norm[h] += r * r
				if band >= 2 {
					upper[h] += d
				}
			}
		}
		a.Curve[i] = kit.DB10(signal / ref)
		a.Second[i] = kit.DB10(second / refSecond)
		for h := range 2 {
			den := max(1, math.Sqrt(norm[h]))
			e := math.Sqrt(total[h]) / den
			a.Score += e / 44
			a.Upper += math.Sqrt(upper[h]) / den / 44
			if i < 2 {
				a.Attack += e / 4
			}
		}
	}
	a.Tail = kit.RMS(a.Curve[5:])
	return a
}

type inverseRun struct {
	Case, Held, Start, Tried, Passed, Improved int
	X                                          feltSetting
	Objective, Peak, Rise                      float64
}

func inverseDraw(x feltSetting, r *rand.Rand) feltSetting {
	// Mix broad restarts, multivariate steps and very fine moves along
	// individual coordinates near active constraints.
	width := math.Exp2(-float64(r.IntN(11)))
	count := 1 + r.IntN(4)
	if r.IntN(8) == 0 {
		width = 1
		count = 10
	}
	a, b := 0., 0.
	if f := x.S.Face; f != ([3]float64{}) {
		a, b = (f[0]-f[2])/2, (1-f[1])/2
	}
	for _, axis := range r.Perm(10)[:count] {
		d := width * r.NormFloat64()
		switch axis {
		case 0:
			x.K.GapLeft = kit.Clip(x.K.GapLeft+.00015*d, -.00015, .00015)
		case 1:
			x.K.GapRight = kit.Clip(x.K.GapRight+.00015*d, -.00015, .00015)
		case 2:
			x.K.Stiffness = kit.Clip(x.K.Stiffness*math.Exp(d), 1e9, 64e9)
		case 3:
			x.K.RateLoss = kit.Clip(x.K.RateLoss+.4*d, 0, .75)
		case 4:
			x.S.RateSpeed = kit.Clip(x.S.RateSpeed*math.Exp(2*d), .01, 1)
		case 5:
			x.S.Gradient = kit.Clip(x.S.Gradient+4000*d, 0, 12000)
		case 6:
			x.S.Depth = kit.Clip(x.S.Depth+.00025*d, 0, .00025)
			if r.IntN(4) == 0 {
				x.S.Rounded = !x.S.Rounded
			}
		case 7:
			a = kit.Clip(a+.2*d, -.2, .2)
			x.S.Face = unisonFace(a, b)
		case 8:
			b = kit.Clip(b+.12*d, -.12, .12)
			x.S.Face = unisonFace(a, b)
		case 9:
			x.K.HalfSteps = r.IntN(3) - 1
		}
	}
	return x
}

func inverseReversal(f [][]float64, mass, speed float64) bool {
	if len(f) != 3 || len(f[0]) == 0 {
		return false
	}
	var j float64
	for _, wire := range f {
		if !(slices.Min(wire) >= 0) {
			return false
		}
		j += kit.Sum(wire) / 48000
	}
	// Require reversal by the last load. Gravity acts until the hammer
	// retreats through let-off. A direct solve checks that ordering.
	return speed-j/mass-launchG*float64(len(f[0]))/48000 < 0 && j < 2*mass*speed
}

func (b *feltBench) inverseSearch(seed feltSetting, pairs []trainingPair, mode, start int) inverseRun {
	k := seed.K
	if mode != 1 && mode != 2 || len(pairs) != 3-mode {
		panic("inverse split")
	}
	for _, p := range pairs {
		if (p.velocity == k.Held) != (mode == 2) {
			panic("held label")
		}
	}
	meter := newInverseMeter(k)
	defer meter.fft.plan.Close()
	var refs [2]inverseScore
	var heldDB float64
	render := func(x feltSetting, v int) []float64 {
		speed := oldSpeed(x.K, v)
		f := b.mech.Forces(x.K, x.S, speed, launchG, letOff)
		if !inverseReversal(f, k.Mass, speed) {
			return nil
		}
		return b.full.render(f, 48000)
	}
	if mode == 1 {
		heldDB = db(render(seed, k.Held))
	}
	objective := func(x feltSetting, base bool) float64 {
		var sum float64
		for i, p := range pairs {
			y := render(x, p.velocity)
			if y == nil || !base && math.Abs(db(y)-refs[i].Level) > 1 {
				return math.Inf(1)
			}
			z := meter.measure(y, p.ref)
			if base {
				refs[i] = z
			}
			if !z.allowed(refs[i]) {
				return math.Inf(1)
			}
			sum += z.Tail * z.Tail
		}
		return math.Sqrt(sum / float64(len(pairs)))
	}
	control := b.combinedStep(seed, 100)
	result := inverseRun{Case: mode, Held: k.Held, Start: start, X: seed, Objective: objective(seed, true), Peak: control.Peak, Rise: control.Range}
	if !(result.Objective < 100 && result.Peak <= 2.85) {
		panic("inverse baseline")
	}
	rng := rand.New(rand.NewPCG(uint64(1993+k.Held*100+mode), uint64(start+731)))
	for range inverseBudget {
		parent := result.X
		if rng.IntN(6) == 0 {
			parent = seed
		}
		x := inverseDraw(parent, rng)
		if x == result.X || x == seed {
			continue
		}
		result.Tried++
		score := objective(x, false)
		if !(score < 100) {
			continue
		}
		result.Passed++
		if score >= result.Objective {
			continue
		}
		// Protect the predicted attack at the unlabelled command too.
		if mode == 1 {
			y := render(x, k.Held)
			if y == nil || !(math.Abs(db(y)-heldDB) <= 1) {
				continue
			}
		}
		d := b.combinedStep(x, 2.85)
		if !(d.Peak <= 2.85 && math.Abs(d.Range-control.Range) <= 1.5) {
			continue
		}
		result.Improved++
		result.X, result.Objective, result.Peak, result.Rise = x, score, d.Peak, d.Range
	}
	return result
}

func inverseFilename(dir string, mode int) string {
	return filepath.Join(dir, fmt.Sprintf("inverse-%d.json", mode))
}

func TestC6InverseFit(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(s.Keys, train)
	// Freeze the train-only runs before exposing any omitted target
	// to the separate, deliberately retrospective optimization.
	for mode := 1; mode <= 2; mode++ {
		rows := make([]inverseRun, 3*inverseStarts)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			l := j % 3
			i := idx[l]
			pairs := train[i]
			if mode == 2 {
				z := d.Data.Targets[84][l]
				pairs = []trainingPair{{grandGrid[l], view{z.Mono, z.Power}}}
			}
			p, n := feltPanel(s, s.Keys[i], x[i])
			b := p.prepare(n)
			defer b.close()
			r := b.inverseSearch(x[i], pairs, mode, j/3)
			rows[j] = r
			t.Log(mode, r.Held, r.Start, r.Tried, r.Passed, r.Improved, r.Objective)
		})
		kit.Check(os.WriteFile(inverseFilename(dir, mode), kit.Must(json.Marshal(rows)), 0600))
	}
}
