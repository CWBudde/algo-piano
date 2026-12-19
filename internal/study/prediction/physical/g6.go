package physical

import (
	"fmt"
	"math"
	"math/cmplx"
)

// Fit only a single hammer geometry. Compression and wire motion determine
// how the force on each wire varies with strike speed.
func contactReport(k fittedKey, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe), study string) string {
	if target != 32 || len(k.Vel) != 2 || k.Vel[0] != 80 || k.Vel[1] != 127 || base.count != 3 {
		panic("expected G6 mf/ff training split")
	}
	if study == "g6-wires" || study == "g6-gap-wires" {
		if study == "g6-gap-wires" {
			base, _ = searchWires(base, "tuned_contact", score)
		}
		emitG6Wires(k, base, b, target, study, observe)
		return fmt.Sprintf(" offsets=[%g %g %g] strength=%g gaps_m=%v", base.offset(0), base.offset(1), base.offset(2), base.strength, base.wires.gap)
	}
	switch study {
	case "g6-axis":
		return axisReport(k.Key, base, b, target, score, observe)
	case "g6-mass":
		return massReport(k.Key, base, b, target, score, observe)
	case "g6-felt":
		return feltReport(k.Key, base, b, target, score, observe)
	case "g6-speed":
		return speedReport(k.Key, base, b, target, score, observe)
	}
	fit, cost := searchWires(base, "tuned_contact", score)
	report := ""
	for _, r := range []wireResult{{base, score(base), "bounded"}, {fit, cost, "contact"}} {
		m := r.m
		gap := m.wires.gap
		for j := range gap {
			gap[j] *= 1e6
		}
		report += fmt.Sprintf("\n%d %d %s train=%.9f offsets=[%.4f %.4f %.4f] gap_um=%.1f participation=%v strength=%g base=%.9g slope=%.9g weight=%.9g", k.Key, target, r.stage, r.cost, m.offset(0), m.offset(1), m.offset(2), gap, m.wires.participation, m.strength, m.s.loss, m.s.slope, m.damping.weight)
		for _, v := range []int{target, k.Vel[0], k.Vel[1]} {
			for j, name := range []string{"modal", "dwg"} {
				var impulse [3]float64
				var drive [3]complex128
				m.traceWires(v, rate, j == 1, m.strength, m.hammer, nil, func(i int, f [3]float64) {
					if f == [3]float64{} {
						return
					}
					ph := cmplx.Rect(1, -2*math.Pi*m.s.hz*float64(i)/rate)
					for n, x := range f {
						impulse[n] += x / rate
						drive[n] += complex(x/rate, 0) * ph
					}
				})
				var mag, phase [3]float64
				for n, x := range drive {
					mag[n] = cmplx.Abs(x)
					phase[n] = cmplx.Phase(x) * 180 / math.Pi
				}
				report += fmt.Sprintf("\n%d %d %s %s strike=%d impulse_Ns=%.7g drive_Ns=%.7g phase_deg=%.2f", k.Key, target, r.stage, name, v, impulse, mag, phase)
			}
		}
		emitDecay(k.Key, m, b, target, r.stage, observe)
	}
	return report
}

// Zero value preserves the calibration used throughout the bridge studies.
type strikeCurve struct{ top, exponent float64 }

func (c strikeCurve) speed(v int) float64 {
	if c == (strikeCurve{}) {
		return 4 * float64(v) / 127
	}
	return c.top * math.Pow(float64(v)/127, c.exponent)
}

// Refit only clearance for each prescribed curve. Compare with zero gap at
// that same speed, and track how much the outermost grid step contributes.
func speedReport(key int, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe)) string {
	report := ""
	for _, top := range []float64{3, 4, 5} {
		for _, power := range []float64{.75, 1, 1.25} {
			c := strikeCurve{top, power}
			base.curve = c
			small, fit := gapProfile(base, score)
			id := fmt.Sprintf("speed_%g_%g", top, power)
			report += fmt.Sprintf("\n%d %d %s mps=[%.6f %.6f %.6f] zero=%.9f below_cap=%.9f train=%.9f gap_um=%.0f", key, target, id, c.speed(target), c.speed(80), c.speed(127), score(base), small.cost, fit.cost, gapMicrons(fit.m))
			emitDecay(key, base, b, target, id+"_zero", observe)
			emitDecay(key, fit.m, b, target, id+"_fit", observe)
		}
	}
	return report
}

func gapMicrons(m keyMechanics) [3]float64 {
	gap := m.wires.gap
	for j := range gap {
		gap[j] = math.Round(gap[j] * 1e6)
	}
	return gap
}

func gapProfile(base keyMechanics, score func(keyMechanics) float64) (small, fit wireResult) {
	small.cost = math.Inf(1)
	fit.m, fit.cost = searchWires(base, "tuned_contact", func(m keyMechanics) float64 {
		e := score(m)
		g := gapMicrons(m)
		if max(g[0], g[1], g[2]) <= 80 && e < small.cost {
			small.m, small.cost = m, e
		}
		return e
	})
	return
}

// Cross the existing contact terms independently. Width, substeps and
// stiffness at referenceDepth stay fixed, including for the memory ablation.
func feltReport(key int, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe)) string {
	report := fmt.Sprintf("\n%d %d original exponent=%g loss=%g mix=%g stiffness=%.10g width=%g steps=%d", key, target, 2.5+.5*float64(base.law.halfSteps), base.law.loss, base.hammer.mix, base.s.stiffness, base.hammer.width, max(1, base.hammer.steps))
	for _, step := range []int{-1, 0, 1} {
		for _, loss := range []float64{0, .25, .5} {
			for _, mix := range []float64{0, .35} {
				m := base
				m.law = felt{halfSteps: step, loss: loss}
				m.hammer.mix = mix
				id := fmt.Sprintf("felt_%g_%g_%g", 2.5+.5*float64(step), loss, mix)
				report += contactProfile(key, m, b, target, id, score, observe, false)
			}
		}
	}
	return report
}

func massReport(key int, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe)) string {
	mass := base.hammer.massAt(base.s.hz)
	report := fmt.Sprintf("\n%d %d original mass_g=%.8f stiffness=%.10g exponent=%g loss=%g mix=%g", key, target, mass*1000, base.s.stiffness, 2.5+.5*float64(base.law.halfSteps), base.law.loss, base.hammer.mix)
	for _, a := range []float64{.75, 1, 1.25} {
		for _, k := range []float64{.5, .75, 1, 1.5, 2} {
			m := base
			m.hammer.massKg = mass * a
			m.s.stiffness *= k
			report += contactProfile(key, m, b, target, fmt.Sprintf("mass_%g_%g", a, k), score, observe, true)
		}
	}
	return report
}

func contactProfile(key int, m keyMechanics, b board3, target int, id string, score func(keyMechanics) float64, observe func(DecayProbe), trace bool) string {
	small, fit := gapProfile(m, score)
	return emitProfile(key, m, b, target, id, score(m), small, fit, observe, trace)
}

func emitProfile(key int, m keyMechanics, b board3, target int, id string, zero float64, small, fit wireResult, observe func(DecayProbe), trace bool) string {
	report := fmt.Sprintf("\n%d %d %s zero=%.9f small=%.9f fit=%.9f small_um=%.0f fit_um=%.0f", key, target, id, zero, small.cost, fit.cost, gapMicrons(small.m), gapMicrons(fit.m))
	for i, x := range []keyMechanics{m, small.m, fit.m} {
		stage := id + []string{"_zero", "_small", "_fit"}[i]
		emitDecay(key, x, b, target, stage, observe)
		if trace {
			for j, solver := range []string{"modal", "dwg"} {
				active := 0
				impulse := 0.
				x.traceWires(target, rate, j == 1, x.strength, x.hammer, nil, func(_ int, f [3]float64) {
					total := f[0] + f[1] + f[2]
					if total > 0 {
						active++
						impulse += total / rate
					}
				})
				report += fmt.Sprintf("\n%d %d %s %s active_ms=%.6f impulse_Ns=%.9g", key, target, stage, solver, float64(active)*1000/rate, impulse)
			}
		}
	}
	return report
}
