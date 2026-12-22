package main

import (
	"fmt"
	"math"
	"slices"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Multiply each computed wire-force history by its simulated impulse
// response. The longest possible convolution has 48000+1152-1 samples.
type feltFFT struct {
	plan          *algofft.PlanReal[float64, complex128]
	input, output []float64
	spec, tmp     []complex128
	kernels       [][]complex128
}

func feltTransform(n int) feltFFT {
	return feltFFT{plan: kit.Must(algofft.NewPlanReal64(n)), input: make([]float64, n), output: make([]float64, n), spec: make([]complex128, n/2+1), tmp: make([]complex128, n/2+1)}
}
func (f *feltFFT) render(forces [][]float64, length int) []float64 {
	clear(f.spec)
	for i, x := range forces {
		clear(f.input)
		copy(f.input, x)
		kit.Check(f.plan.Forward(f.tmp, f.input))
		for j, h := range f.kernels[i] {
			f.spec[j] += h * f.tmp[j]
		}
	}
	kit.Check(f.plan.Inverse(f.output, f.spec))
	return f.output[:length]
}

type feltBench struct {
	mech         *coupling.Kernel
	attack, full feltFFT
}

func (p speedPanel) prepare(n int) feltBench {
	return p.prepareLoss(n, coupling.WireLoss{})
}

func (p speedPanel) prepareLoss(n int, loss coupling.WireLoss) feltBench {
	return p.prepareKernel(n, loss.NewKernel(p.keys, n, p.b.Modes, p.shape, 120, p.mass))
}

func (p speedPanel) prepareKernel(n int, mech *coupling.Kernel) feltBench {
	k, bank := p.keys[n], p.banks[n]
	b := feltBench{mech, feltTransform(8192), feltTransform(65536)}
	for _, r := range b.mech.Reaction {
		h := make([]float64, 48000)
		h[0] = 1
		bank.Impact.apply(k, 127, h, r)
		y := bank.mix(k, r, h)
		b.attack.kernels = append(b.attack.kernels, kit.RFFT(y[:4800], 8192))
		b.full.kernels = append(b.full.kernels, kit.RFFT(y, 65536))
	}
	return b
}
func (b *feltBench) close() { b.attack.plan.Close(); b.full.plan.Close() }

func TestFeltKernel(t *testing.T) {
	for _, steps := range []int{-2, 0, 4} {
		checkFeltKernel(t, steps, coupling.WireLoss{}, [3]float64{})
	}
	checkFeltKernel(t, 0, coupling.WireLoss{.55, 1.3, 1.8}, unisonFace(.17, -.1))
}

func checkFeltKernel(t *testing.T, steps int, loss coupling.WireLoss, face [3]float64) {
	t.Helper()
	k := calibration{Key: 84, Held: 32, Count: 3, HalfSteps: steps, Hz: 1046, B: .0009, Mass: .005, Position: .12, Stiffness: 12e9, Base: 2, Hammer: 4, RateLoss: .5, GapLeft: .00011, GapRight: -.00003, Cents: .6, Strength: 2, Corner: 800, Low: 55, High: 8900, Decay: 1}
	bank := bridgeBody{Reaction: true, Poles: []bridgePole{{400, .2, false}, {160, .5, true}}, Gains: []float64{-.25, .35}, Impact: &impactLaw{Scale: 11}}
	p := speedPanel{b: pilotBoard(10), keys: []calibration{k}, banks: []bridgeBody{bank}, shape: [][]float64{bodyShape(84, 8)}, mass: []float64{coupling.ScaleMass(84)}}
	b := p.prepareLoss(0, loss)
	defer b.close()
	for _, s := range []coupling.Surface{{}, {Depth: .00025}, {RateSpeed: .05, Depth: .0001, Rounded: true}, {Relax: 248e-6}} {
		s.Face = face
		for _, v := range []int{1, 32, 127} {
			k.GapLeft *= .93
			p.keys[0] = k
			speed := wideLaunch(k, v)
			f := b.mech.Forces(k, s, speed, launchG, letOff)
			if len(f) != 3 {
				t.Fatal("missing forces")
			}
			h, r, a := loss.Impact(s, p.keys, 0, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			if work := b.mech.InputWork(f); !(math.Abs(work-a.Work) < 1e-10*a.Work) {
				t.Fatal("wire work", work, a.Work)
			}
			if !(a.MaxResidual < 1e-10 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0) {
				t.Fatal(a)
			}
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			for _, z := range [][]float64{b.attack.render(f, 4800), b.full.render(f, 48000)} {
				if err := kit.Norm(kit.Sub(z, y[:len(z)])) / kit.Norm(y[:len(z)]); !(err < 1e-8) {
					t.Fatal(s, v, err)
				}
			}
		}
	}
}

type feltSetting struct {
	K calibration
	S coupling.Surface
}

func (b *feltBench) train(x feltSetting, pairs []trainingPair) float64 {
	var score float64
	if len(pairs) != 2 {
		panic("training")
	}
	for _, p := range pairs {
		if p.velocity == x.K.Held {
			panic("held label")
		}
		f := b.mech.Forces(x.K, x.S, oldSpeed(x.K, p.velocity), launchG, letOff)
		if f == nil {
			return 100
		}
		score += .5 * (actionLoss{}).score(actionTake{trainingPair: p}, b.full.render(f, 48000))
	}
	return score
}

type feltStep struct {
	Peak, Wide, Range, Penalty float64
	At                         int
}

func (b *feltBench) sweep(x feltSetting, steps int, limit float64) feltStep {
	var d feltStep
	var pitch, wide, first float64
	for v := 1; v <= steps; v++ {
		f := b.mech.Forces(x.K, x.S, wideLaunch(x.K, v), launchG, letOff)
		if f == nil {
			return feltStep{Peak: 100}
		}
		y := b.attack.render(f, 4800)
		a, z := reactionH1(x.K, y, 1), kit.DB20(kit.RMS(y))
		if !(math.Abs(a) < 1000 && math.Abs(z) < 1000) {
			panic(fmt.Sprint(a, z))
		}
		if v > 1 {
			w := math.Abs(z - wide)
			d.Wide = max(d.Wide, w)
			m := max(w, math.Abs(a-pitch))
			if m > d.Peak {
				d.Peak, d.At = m, v-1
			}
			d.Penalty += math.Pow(max(0, m-1.75), 2)
			if d.Peak > limit {
				return d
			}
		} else {
			first = z
		}
		if v == 32 {
			d.Range = z - first
		}
		pitch, wide = a, z
	}
	return d
}
