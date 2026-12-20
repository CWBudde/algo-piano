package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reconstruct the change from the gravity control to guard on C6.
// Keep the original field and the same three wires throughout. No
// calibration or choice of settings uses the soft recording here.
func c6Corner(base, guard feltSetting, mask int) feltSetting {
	x := base
	if mask&1 != 0 {
		x.K.GapLeft = guard.K.GapLeft
	}
	if mask&2 != 0 {
		x.K.GapRight = guard.K.GapRight
	}
	if mask&4 != 0 {
		x.K.RateLoss = guard.K.RateLoss
	}
	if mask&8 != 0 {
		x.S.RateSpeed = guard.S.RateSpeed
	}
	return x
}

// Group the actual distance change by inharmonic partial. Keep a
// separate bin (zero) for all remaining frequencies.
func c6Bin(k calibration, hz float64) int {
	for n := 1; n <= 10; n++ {
		f := k.Hz * float64(n) * math.Sqrt(1+k.B*float64(n*n))
		if math.Abs(hz-f) < 60 {
			return n
		}
	}
	return 0
}

func c6Split(k calibration, ref, original, current [][]float64) [11]float64 {
	var parts [11]float64
	for i, r := range ref {
		x, y := kit.Sub(r, original[i]), kit.Sub(r, current[i])
		denom := (kit.Norm(x) + kit.Norm(y)) * max(1, kit.Norm(r)) * float64(len(ref))
		if denom == 0 {
			continue
		}
		for j, u := range x {
			parts[c6Bin(k, float64(j)*48000/4096)] += (y[j]*y[j] - u*u) / denom
		}
	}
	return parts
}

func TestC6Split(t *testing.T) {
	k := calibration{Hz: 1051, B: .0028}
	if c6Bin(k, 1051) != 1 || c6Bin(k, 2110) != 2 || c6Bin(k, 150) != 0 {
		t.Fatal("partial bins")
	}
	x, y := make([]float64, 1024), make([]float64, 1024)
	x[90], y[180] = 3, 4
	parts := c6Split(k, [][]float64{make([]float64, 1024)}, [][]float64{x}, [][]float64{y})
	if math.Abs(parts[1]+9./7) > 1e-12 || math.Abs(parts[2]-16./7) > 1e-12 {
		t.Fatal(parts)
	}
}

func c6Forces(f [][]float64, hz float64) (first [3]int, impulse [3]float64, band [3]float64) {
	var total float64
	var coherent [3]complex128
	var magnitude [3]float64
	for j, wire := range f {
		first[j] = -1
		var z [3]complex128
		for i, q := range wire {
			if q == 0 {
				continue
			}
			if first[j] == -1 {
				first[j] = i
			}
			impulse[j] += q
			total += q
			for l := range z {
				z[l] += cmplx.Rect(q, -2*math.Pi*hz*float64(l+1)*float64(i)/48000)
			}
		}
		for l, a := range z {
			coherent[l] += a
			magnitude[l] += cmplx.Abs(a)
		}
	}
	for l := range band {
		impulse[l] /= total
		band[l] = kit.DB20(cmplx.Abs(coherent[l]) / magnitude[l])
	}
	return
}

func TestMatchedC6(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	i := slices.IndexFunc(r.Keys, func(k calibration) bool { return k.Key == 84 && k.Held == 32 })
	k := r.Keys[i]
	base := feltSetting{K: k}
	guard := combinedSettings(dir, r, true)[i]
	if c6Corner(base, guard, 15) != guard {
		t.Fatal("incomplete intervention")
	}
	var ref [3][][]float64
	for j, v := range grandGrid {
		tr := combinedMotion(r, i, base, v)
		ref[j] = decaySpectra(r.Bodies[i].mix(k, tr.force, tr.impact))
	}
	probes, bands := make([]string, 16), make([]string, 16)
	kit.Parallel(16, runtime.GOMAXPROCS(0), func(mask int) {
		x := c6Corner(base, guard, mask)
		p, n := feltPanel(r, k, x)
		b := p.prepare(n)
		defer b.close()
		peak := b.combinedStep(x, 100)
		var levels, split strings.Builder
		for j, v := range grandGrid {
			tr := combinedMotion(r, i, x, v)
			y := r.Bodies[i].mix(x.K, tr.force, tr.impact)
			f := b.mech.Forces(x.K, x.S, oldSpeed(k, v), launchG, letOff)
			if len(f) != 3 || !(kit.Norm(kit.Sub(y, b.full.render(f, 48000))) < 1e-8*kit.Norm(y)) {
				panic("wire replay")
			}
			first, weights, cancel := c6Forces(f, k.Hz)
			spectra := decaySpectra(y)
			target := d.Data.Targets[84][j]
			mono, attack, sustain := distance(target.Mono, spectra)
			power, _, _ := distance(target.Power, spectra)
			fmt.Fprintf(&levels, "%d,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g\n", mask, v, .5*(mono+power), mono, power, attack, sustain, peak.Peak, peak.Range, kit.DB20(kit.RMS(y[:9600])), campaignDecay(y), tr.audit.Work/tr.audit.Input, first[0], first[1], first[2], weights[0], weights[1], weights[2], cancel[0], cancel[1], cancel[2], tr.audit.MaxResidual)
			for view, recording := range [][][]float64{target.Mono, target.Power} {
				parts := c6Split(k, recording, ref[j], spectra)
				orig, _, _ := distance(recording, ref[j])
				now, _, _ := distance(recording, spectra)
				var sum float64
				for bin, value := range parts {
					sum += value
					fmt.Fprintf(&split, "%d,%d,%d,%d,%g\n", mask, v, view, bin, value)
				}
				if math.Abs(now-orig-sum) > 1e-10 {
					panic("C6 distance")
				}
			}
		}
		probes[mask], bands[mask] = levels.String(), split.String()
	})
	feltWrite(dir, "c6", "Mask,Velocity,Score,Mono,Power,Attack,Sustain,Peak,Rise,AttackDB,DecayDB,Transfer,FirstL,FirstM,FirstR,ShareL,ShareM,ShareR,Cancel1,Cancel2,Cancel3,Residual", probes)
	feltWrite(dir, "c6-parts", "Mask,Velocity,View,Bin,Delta", bands)
}

// Sensitivity map only. Span the two fitted changes independently,
// retaining the guard material and the original acoustic field. Do not
// select a new fit from these held scores.
func TestMatchedC6Map(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	i := slices.IndexFunc(r.Keys, func(k calibration) bool { return k.Key == 84 && k.Held == 32 })
	k := r.Keys[i]
	guard := combinedSettings(dir, r, true)[i]
	const size = 33
	rows := make([]string, size)
	kit.Parallel(size, runtime.GOMAXPROCS(0), func(l int) {
		p, n := feltPanel(r, k, guard)
		b := p.prepare(n)
		defer b.close()
		var out strings.Builder
		for j := range size {
			x := guard
			x.K.GapLeft = k.GapLeft + float64(l)/(size-1)*(guard.K.GapLeft-k.GapLeft)
			x.K.GapRight = k.GapRight + float64(j)/(size-1)*(guard.K.GapRight-k.GapRight)
			step := b.combinedStep(x, 100)
			cost := b.train(x, train[i])
			if !(cost < 100 && step.Peak < 100) {
				panic("missing C6 strike")
			}
			var worst float64
			if step.Peak <= 2.85 {
				for g := range 9 {
					gap := combinedGap(g)
					div := 1
					if g == 4 {
						div = 4
					}
					var lo, hi [2]float64
					for a := 0; a <= 31*div; a++ {
						v := 1 + float64(a)/float64(div)
						f := b.mech.Forces(x.K, x.S, combinedSpeed(k, v, gap), launchG, gap)
						if f == nil {
							panic("missing C6 probe")
						}
						y := b.attack.render(f, 4800)
						values := [2]float64{reactionH1(k, y, 1), kit.DB20(kit.RMS(y))}
						// Each interval shares its endpoint with the next.
						if a > 0 {
							for h, w := range values {
								lo[h] = min(lo[h], w)
								hi[h] = max(hi[h], w)
								worst = max(worst, hi[h]-lo[h])
							}
						}
						if a%div == 0 {
							lo, hi = values, values
						}
					}
				}
			}
			f := b.mech.Forces(x.K, x.S, oldSpeed(k, 32), launchG, letOff)
			if f == nil {
				panic("missing C6 prediction")
			}
			y := decaySpectra(b.full.render(f, 48000))
			m, _, _ := distance(d.Data.Targets[84][0].Mono, y)
			w, _, _ := distance(d.Data.Targets[84][0].Power, y)
			fmt.Fprintf(&out, "%d,%d,%g,%g,%g,%g,%g\n", l, j, cost, step.Peak, step.Range, worst, .5*(m+w))
		}
		rows[l] = out.String()
	})
	feltWrite(dir, "c6-map", "Left,Right,Train,Peak,Rise,Quiet,Soft", rows)
}

// Resolve the soft first partial in time. Keep the three contact forces
// fixed and propagate each through its own linear response. Compare the
// sum against the direct integrator before measuring interference.
func TestMatchedC6Time(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	i := slices.IndexFunc(r.Keys, func(k calibration) bool { return k.Key == 84 && k.Held == 32 })
	k := r.Keys[i]
	target := d.Data.Targets[84][0]
	var output strings.Builder
	for _, stage := range []string{"base", "guard", "contact"} {
		x := combinedSettings(dir, r, stage == "guard")[i]
		s := r
		if stage == "contact" {
			x = combinedContacts(dir, r)[i]
			s = combinedBanks(dir, r, "combined", false)
		}
		p, n := feltPanel(s, k, x)
		b := p.prepare(n)
		f := b.mech.Forces(x.K, x.S, oldSpeed(k, 32), launchG, letOff)
		tr := combinedMotion(s, i, x, 32)
		y := s.Bodies[i].mix(x.K, tr.force, tr.impact)
		b.c6Trace(&output, stage, k, target, f, y)
		b.close()
	}
	feltWrite(dir, "c6-time", "Stage,Frame,VsMono,VsPower,Interference,SeparateDB,LevelDB", []string{output.String()})
}

func c6BandPower(k calibration, values []float64) float64 {
	var e float64
	for j, v := range values {
		if c6Bin(k, float64(j)*48000/4096) == 1 {
			e += v * v
		}
	}
	return e
}

func (b *feltBench) c6Trace(output *strings.Builder, stage string, k calibration, target multiTarget, f [][]float64, y []float64) {
	power := func(y []float64, j int) float64 {
		z := kit.Spectrum(y[j*2048:j*2048+4096], kit.Hann(4096))
		var sum float64
		for n, a := range z {
			if c6Bin(k, float64(n)*48000/4096) == 1 {
				sum += a
			}
		}
		return sum
	}
	var wires [3][]float64
	sum := make([]float64, len(y))
	for j, v := range f {
		isolated := make([][]float64, 3)
		isolated[j] = v
		wires[j] = slices.Clone(b.full.render(isolated, len(y)))
		for l, x := range wires[j] {
			sum[l] += x
		}
	}
	if !(kit.Norm(kit.Sub(y, sum)) < 1e-8*kit.Norm(y)) {
		panic("wire sum")
	}
	spectra := decaySpectra(y)
	for j, q := range spectra {
		var separate float64
		for _, w := range wires {
			separate += power(w, j)
		}
		level := c6BandPower(k, q)
		fmt.Fprintf(output, "%s,%d,%g,%g,%g,%g,%g\n", stage, j, kit.DB10(level/c6BandPower(k, target.Mono[j])), kit.DB10(level/c6BandPower(k, target.Power[j])), kit.DB10(power(y, j)/separate), kit.DB10(separate), kit.DB10(level))
	}
}
