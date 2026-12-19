package physical

import (
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const oversample = 4
const fastRate = oversample * rate

// Linear phase Blackman-windowed sinc. Keep the 0–12 kHz scoring band
// well inside the passband and compensate the group delay offline.
var lowpass = func() (h [161]float64) {
	mid := len(h) / 2
	var sum float64
	for i := range h {
		x := math.Pi * float64(i-mid)
		a := x / float64(mid)
		h[i] = 2 * 18000. / fastRate
		if x != 0 {
			h[i] = math.Sin(x*h[i]) / x
		}
		h[i] *= .42 + .5*math.Cos(a) + .08*math.Cos(2*a)
		sum += h[i]
	}
	for i := range h {
		h[i] /= sum
	}
	return
}()

func downsample(x []float64, frames int) []float64 {
	y := make([]float64, frames)
	for i := range y {
		start := i*oversample - len(lowpass)/2
		for j := max(0, -start); j < len(lowpass); j++ {
			y[i] += lowpass[j] * x[start+j]
		}
	}
	return y
}

type excitation struct {
	mass, width, mix, relax float64
}

func (k fittedKey) excitation() excitation {
	h := hammers3()[k.hammer]
	return excitation{mass: .008 * math.Pow(260/k.s.hz, .15), width: h.width, mix: h.mix}
}

// Two delayed copies of elastic force approximate stress relaxation.
// A rising force loads the branches and a falling one releases them.
// Clip tensile stress at separation. Each wire has independent memory.
type feltHistory struct{ fast, slow float64 }

func (m *feltHistory) stress(elastic float64) float64 {
	residual := elastic - .5*(m.fast+m.slow)
	m.fast += (elastic - m.fast) / (1 + .00008*fastRate)
	m.slow += (elastic - m.slow) / (1 + .0008*fastRate)
	return residual
}

func (k fittedKey) strike(v, frames int, wave bool, e excitation) []float64 {
	b := k.portsAt(wave, k.strength, e.width, fastRate)
	speed := 4 * float64(v) / 127
	var hammer float64
	var wire, prev, forces, memory [3]float64
	var histories [3]feltHistory
	stiffness := k.s.stiffness / float64(b.count)
	elastic := k.law
	elastic.loss = 0
	raw := make([]float64, frames*oversample+len(lowpass)/2)
	for i := range raw {
		var load float64
		for j := range b.count {
			depth := max(0., hammer-wire[j])
			f := k.law.forceAt(stiffness, depth, prev[j], fastRate)
			if e.mix > 0 {
				if depth > 0 {
					f *= 1 + e.mix*(depth-memory[j])/(depth+memory[j])
				}
				memory[j] += (depth - memory[j]) / (1 + .0003*fastRate)
			}
			if e.relax > 0 {
				f = max(0., f+e.relax*histories[j].stress(elastic.forceAt(stiffness, depth, 0, fastRate)))
			}
			forces[j] = f
			load += f
			prev[j] = depth
		}
		speed -= load / (e.mass * fastRate)
		hammer += speed / fastRate
		raw[i] = b.step(forces, &wire)
	}
	return downsample(raw, frames)
}

type ExcitationResult struct {
	Audio                                   [2][]float64
	MassGrams, Width, Relax, TrainingAttack float64
}

// The first 200 ms suffice for both attack frames and the RMS reference.
// Padding is outside these windows. Radiation is causal and kept fixed.
func (k fittedKey) attackCost(e excitation, b board3) float64 {
	var total float64
	for i, v := range k.Vel {
		for j := range 2 {
			x := k.strike(v, 9600, j == 1, e)
			y := make([]float64, rate)
			copy(y, b.apply(x))
			_, attack := k.Loss(i, y)
			total += attack
		}
	}
	return total / float64(len(k.Vel)*2)
}

// ExcitationStudy estimates one setting per key, common to three training
// velocities and both solvers. Each search can retain its starting point.
func ExcitationStudy(keys []TrainingKey, target int) ([][4]ExcitationResult, error) {
	_, start, initial, err := sequential(keys, target)
	if err != nil {
		return nil, err
	}
	panel, b := optimizeJoint(start, initial, nil, 0)
	out := make([][4]ExcitationResult, len(panel))
	for i, k := range panel {
		base := k.excitation()
		ref := &out[i][0]
		ref.Audio = k.predict(target, b).Audio
		ref.MassGrams, ref.Width = 1000*base.mass, base.width
		for l, v := range k.Vel {
			for j := range 2 {
				x := k.coupled(v, rate, j == 1, k.strength, hammers3()[k.hammer])
				_, a := k.Loss(l, b.apply(x))
				ref.TrainingAttack += a / float64(2*len(k.Vel))
			}
		}
		current := base
		best := k.attackCost(current, b)
		try := func(t excitation) {
			if t != current {
				if cost := k.attackCost(t, b); cost < best {
					best, current = cost, t
				}
			}
		}
		for stage := 1; stage <= 3; stage++ {
			switch stage {
			case 2:
				for _, strength := range []float64{.25, .5, 1} {
					t := base
					t.relax = strength
					try(t)
				}
			case 3:
				for _, mass := range []float64{.75, 1, 1.25} {
					for _, width := range []float64{0, .008, .024, .04} {
						t := current
						t.mass = base.mass * mass
						t.width = width
						try(t)
					}
				}
			}
			if !finiteCost(best) {
				return nil, fmt.Errorf("unstable excitation at MIDI %d", k.Key)
			}
			r := &out[i][stage]
			r.MassGrams, r.Width, r.Relax, r.TrainingAttack = 1000*current.mass, current.width, current.relax, best
			for j := range 2 {
				x := b.apply(k.strike(target, rate, j == 1, current))
				if !kit.Finite(x) {
					return nil, fmt.Errorf("nonfinite prediction for MIDI %d", k.Key)
				}
				r.Audio[j] = x
			}
		}
	}
	return out, nil
}
