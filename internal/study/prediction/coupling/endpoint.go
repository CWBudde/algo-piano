package coupling

import (
	"math"
	"slices"

	"gonum.org/v1/gonum/mat"
)

// Wires sharing a shape have one moving endpoint. Only their total load
// and projected force enter the body solve. They keep separate states.
type endpoint struct {
	first, last        int
	shape              []float64
	root               float64 // sqrt(total effective endpoint mass)
	v, dv, drive, free float64
}

// Factor A = D + U L Uᵀ in endpoint coordinates. D is the diagonal
// midpoint matrix of the bare body, U holds one shape per endpoint,
// L the positive diagonal of summed wire loads. G = Uᵀ D⁻¹ U.
// P = I + sqrt(L) G sqrt(L) remains positive definite even for linearly
// dependent shapes. No rank or frequency truncation is involved.
func (s *System) factorEndpoints() bool {
	var ports []endpoint
	for i := range s.wires {
		w := &s.wires[i]
		if len(ports) == 0 || !slices.Equal(ports[len(ports)-1].shape, w.shape) {
			if len(ports)+1 >= len(s.body) {
				return false
			}
			ports = append(ports, endpoint{first: i, shape: w.shape})
		}
		p := &ports[len(ports)-1]
		p.last = i + 1
		p.root += w.load
	}
	for j := range ports {
		p := &ports[j]
		if !(p.root > 0 && p.root < math.Inf(1)) {
			return false
		}
		p.root = math.Sqrt(p.root)
	}
	n := len(ports)
	a := mat.NewSymDense(n, nil)
	s.gram = make([]float64, n*n)
	for i := range ports {
		p := &ports[i]
		for k := p.first; k < p.last; k++ {
			s.wires[k].port = p
		}
		for j := 0; j <= i; j++ {
			q := &ports[j]
			var g float64
			for k, x := range p.shape {
				g += x * q.shape[k] / s.body[k].diagonal
			}
			s.gram[i*n+j], s.gram[j*n+i] = g, g
			v := p.root * g * q.root
			if i == j {
				v++
			}
			a.SetSym(i, j, v)
		}
	}
	s.ports = ports
	s.lower = factorLower(a)
	return true
}

// Let d be the uncoupled body increment, f the endpoint drive and u
// the projected increment. Solve P sqrt(L) u = sqrt(L) (Uᵀd + G f).
// Then the full increment is d + D⁻¹ U (f - L u).
func (s *System) predictEndpoints(force []float64) {
	h := s.h
	for j := range s.body {
		o := &s.body[j]
		o.dv = o.rhs(h, 0) / o.diagonal
	}
	for j, x := range s.push {
		s.body[j].dv += x / s.body[j].diagonal
	}
	for i := range s.ports {
		p := &s.ports[i]
		var x, v, d float64
		for j, a := range p.shape {
			o := &s.body[j]
			x += a * o.x
			v += a * o.v
			d += a * o.dv
		}
		p.v, p.free, p.drive = v, d, 0
		for j := p.first; j < p.last; j++ {
			p.drive += s.wires[j].drive(h, force[j], x+h*v)
		}
	}
	n := len(s.ports)
	for i := range s.ports {
		p := &s.ports[i]
		v := p.free
		for j, g := range s.gram[i*n : (i+1)*n] {
			v += g * s.ports[j].drive
		}
		s.rhs[i] = p.root * v
	}
	solveFactored(s.lower, s.rhs[:n])
	for i, v := range s.rhs[:n] {
		p := &s.ports[i]
		p.dv = v / p.root
		p.drive -= p.root * v
	}
	clear(s.rhs)
	for i := range s.ports {
		p := &s.ports[i]
		for j, x := range p.shape {
			s.rhs[j] += x * p.drive
		}
	}
	for i := range s.body {
		s.body[i].dv += s.rhs[i] / s.body[i].diagonal
	}
}
