package physical

import (
	"fmt"
	"math"
	"sync"
)

// The hammer acts only in the primary direction. Each wire exchanges
// motion with its orthogonal partner at the bridge. Radiation is a readout,
// independent of the mechanical feedback.
type polarization struct {
	exchange, cents, lossScale, radiation float64
}

// The common component is unchanged. The difference is multiplied by
// exp(-2*exchange*dt), so the junction cannot add energy. In the modal
// solver reflect applies the correction to each signed coordinate. Its
// projection thus has squared norm dim. Only one quadrature is updated,
// hence twice the rate for a weakly damped mode.
func (p polarization) fraction(wave bool, hz float64, dim int) float64 {
	dt := 1 / hz
	if !wave {
		dt = 2 * float64(dim) / rate
	}
	return -.5 * math.Expm1(-2*p.exchange*dt) / float64(dim)
}

func (g group) polarizedStep(primary *bridgeGroup, wave bool, strength, width float64) func([3]float64, *[3]float64) float64 {
	if primary.local != nil || primary.resonance != nil {
		panic("unsupported additional bridge load")
	}
	p := g.axis
	other := g
	other.s.hz *= math.Exp2(p.cents / 1200)
	other.s.loss *= p.lossScale
	other.s.slope *= p.lossScale
	other.damping.weight *= p.lossScale
	side := other.ports(wave, 0, width)
	var amount [3]float64
	for j := range primary.count {
		d := primary.wires[j].dim
		if d != side.wires[j].dim {
			panic("unequal port dimensions")
		}
		amount[j] = p.fraction(wave, g.s.hz*math.Exp2(g.offset(j)/1200), d)
	}
	i := 0
	return func(forces [3]float64, wire *[3]float64) float64 {
		var sum, transverse, drive float64
		var exchange [3]float64
		for j := range primary.count {
			a, b := &primary.wires[j], &side.wires[j]
			x, u := a.advance(forces[j])
			_, v := b.advance(0)
			wire[j] = x
			exchange[j] = amount[j] * (u - v)
			b.reflect(exchange[j])
			// Cascade two contractions. The common port sees the
			// primary projection AFTER axis exchange, including one
			// correction per signed modal coordinate.
			drive += primary.weights[j] * (u - float64(a.dim)*exchange[j])
			sum += u + p.radiation*v
			transverse += v
		}
		var delta float64
		if strength != 0 {
			delta = primary.port.feedback(drive, primary.dim)
		}
		for j := range primary.count {
			wire[j] += primary.wires[j].reflect(delta*primary.weights[j] - exchange[j])
		}
		if primary.transverse != nil {
			primary.transverse[i] = transverse / float64(primary.count)
			i++
		}
		return sum / float64(primary.count)
	}
}

func axisReport(key int, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe)) string {
	type trial struct {
		id         string
		m          keyMechanics
		zero       float64
		small, fit wireResult
	}
	trials := []trial{{id: "axis_off", m: base}}
	for _, r := range []float64{.45, 2, 6} {
		for _, c := range []float64{-2, 0, 2} {
			for _, l := range []float64{.35, 1} {
				for _, a := range []float64{0, .5, 1} {
					m := base
					m.axis = polarization{r, c, l, a}
					trials = append(trials, trial{id: fmt.Sprintf("axis_%g_%g_%g_%g", r, c, l, a), m: m})
				}
			}
		}
	}
	// Score only on training audio. Emit withheld diagnostics in a fixed
	// order after the searches, keeping the observer single-threaded.
	jobs := make(chan *trial)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for t := range jobs {
				t.zero = score(t.m)
				t.small, t.fit = gapProfile(t.m, score)
			}
		})
	}
	for i := range trials {
		jobs <- &trials[i]
	}
	close(jobs)
	wg.Wait()
	report := ""
	for _, t := range trials {
		report += emitProfile(key, t.m, b, target, t.id, t.zero, t.small, t.fit, observe, false)
	}
	return report
}
