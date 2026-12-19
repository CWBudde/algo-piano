package struck

import "math"

// SI contact for one-axis modes with a common effective mass. x, v and
// the mode coordinates are metres and metres per second. force is the
// instantaneous force in N at impactReference, before relaxation.
type siHammer struct {
	tip                                      impactContact
	history                                  relaxState
	mass, modalMass, force                   float64
	x, v                                     float64
	depth, peak, active, elapsed, last, work float64
	episodes                                 int
	loaded                                   bool
}

// Advance the free hammer by two half drifts around the contact impulse.
// A heavier hammer can still be moving up at first unloading. Allow
// further contact until it retreats below the initial strike plane.
func (h *siHammer) hit(m []forkCoordinate, q, jac, dt float64) bool {
	h.elapsed += dt
	h.x += .5 * dt * h.v
	u := m[0].q
	m[0].q = q
	d, gain := h.tip.gradient(m, h.x)
	m[0].q = u
	gain *= h.history.step(*h.tip.relax, d, dt)
	if d > 0 && gain > 0 {
		if !h.loaded {
			h.episodes++
		}
		h.loaded = true
		h.last = h.elapsed
		h.active += dt
		h.depth = max(h.depth, d)
		z := d / impactReference
		f := h.force * z * math.Sqrt(z) * gain
		h.peak = max(h.peak, f)
		j := f * dt
		h.v -= j / h.mass
		m[0].shape *= jac
		for i := range m {
			dv := j * m[i].shape / h.modalMass
			h.work += h.modalMass * dv * (m[i].v + .5*dv)
			m[i].v += dv
		}
	} else {
		h.loaded = false
	}
	h.x += .5 * dt * h.v
	return h.loaded || h.v >= 0 || h.x > 0
}
