package coupling

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// StrikeLoaded uses the Strike interface with an extra passive common
// velocity load on each unison. It reuses the fitted strength, corner
// frequency and coupling gradient. Audit includes the load memory and
// dissipation. This can double-count loss resolved by body resonances.
func StrikeLoaded(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64) (body [][]float64, force, reaction []float64, audit Audit) {
	return runStrike(keys, source, velocity, modes, shape, receiverLoss, renderOptions{loaded: true})
}

type load struct {
	start, count           int
	a, b, mix, scale, step float64
	weights, endpoint      [6]float64 // up to three wires in two directions
	memory, lost           float64
}

func (s *System) connectLoad(k physical.CampaignKey, start, count int) {
	if k.Strength == 0 {
		return
	}
	corner := k.Corner
	if corner == 0 {
		corner = 1200
	}
	if !(corner > 0 && k.Strength > 0) {
		panic("invalid bridge load")
	}
	a := math.Exp(-4 * math.Pi * corner * s.h)
	p := load{start: start, count: count, a: a, b: math.Sqrt(1 - a*a)}
	mass := s.wires[start].modes[0].mass
	var dimension, norm float64
	for i := range count {
		w := &s.wires[start+i]
		weight := 1.
		if count > 1 {
			weight = math.Exp(k.CouplingTilt * (2*float64(i)/float64(count-1) - 1))
		}
		p.weights[i] = weight
		dimension += float64(len(w.modes))
		norm += weight * weight * float64(len(w.modes))
		for j := range w.modes {
			m := &w.modes[j]
			if m.mass != mass {
				panic("inconsistent unison masses")
			}
			p.endpoint[i] += float64(1-2*(j%2)) * m.cross / mass
		}
	}
	if !(norm > 0 && norm < math.Inf(1)) {
		panic("invalid bridge projection")
	}
	for i := range count {
		p.weights[i] *= math.Sqrt(dimension / norm)
	}
	p.step = min(3*s.h*k.Strength/float64(count), 1/dimension)
	p.mix = p.step * dimension
	p.scale = .5 * mass * p.step
	s.loads = append(s.loads, p)
}

// For endpoint velocity u, complete the square in the kinetic energy.
// The sine coordinates V_j = v_j + (cross_j/mass_j)*u have diagonal
// kinetic energy and the remainder depends on u alone. Hold u fixed,
// applying the original projection in V. An increment there is the
// same increment in v. This leaves every contact position continuous.
func (s *System) applyLoads() {
	for i := range s.loads {
		p := &s.loads[i]
		var drive float64
		for j := range p.count {
			w := &s.wires[p.start+j]
			var u, v float64
			if w.port != nil {
				u = w.port.v + 2*w.port.dv
			} else {
				for k, x := range w.shape {
					u += x * s.body[k].v
				}
			}
			for k := range w.modes {
				v += float64(1-2*(k%2)) * w.modes[k].v
			}
			drive += p.weights[j] * (v + p.endpoint[j]*u)
		}
		delta := (p.a-1)*drive - p.b*p.memory
		p.memory = p.b*drive + p.a*p.memory
		p.lost += p.scale * (1 - p.mix) * delta * delta
		for j := range p.count {
			w := &s.wires[p.start+j]
			correction := p.step * delta * p.weights[j]
			for k := range w.modes {
				w.modes[k].v += float64(1-2*(k%2)) * correction
			}
		}
	}
}
