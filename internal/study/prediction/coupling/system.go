// Package coupling models a set of stiff strings with one moving support
// each. All supports ride the same vibrating body. No waveforms are stored.
package coupling

import (
	"math"
	"slices"

	"gonum.org/v1/gonum/mat"
)

// Partial is one successive sine mode with its fixed-end tuning in Hz
// and amplitude decay in inverse seconds. Start at the fundamental.
type Partial struct{ Hz, Loss float64 }

// Wire describes one speaking segment. Its mass is in kg, B is stiffness
// inharmonicity, Position and Width describe the rectangular force patch
// as fractions of speaking length from the fixed end. Shape holds the
// signed displacement of the moving end per unit body modal displacement.
type Wire struct {
	Mass, B, Position, Width float64
	Shape                    []float64
	Partials                 []Partial
}

// Mode describes a body resonance with frequency in Hz, effective mass
// in kg and amplitude decay in inverse seconds.
type Mode struct{ Hz, Mass, Loss float64 }

type oscillator struct {
	mass, stiffness, damping, diagonal float64
	x, v, dv                           float64 // position, velocity, increment to midpoint velocity
}

func makeOscillator(m Mode, rate, h float64) oscillator {
	if !(m.Hz > 0 && m.Hz < rate/2 && m.Mass > 0 && m.Loss >= 0) {
		panic("invalid oscillator")
	}
	// Prewarp to exact uncoupled lossless frequencies and compensate the
	// decay rate to first order in loss under the bilinear transform.
	t := math.Tan(math.Pi * m.Hz / rate)
	k := m.Mass * (t / h) * (t / h)
	d := 2 * m.Mass * m.Loss * (1 + t*t)
	a := m.Mass + h*(d+h*k)
	if !(a > 0 && a < math.Inf(1)) {
		panic("invalid modal mass")
	}
	return oscillator{mass: m.Mass, stiffness: k, damping: d, diagonal: a}
}

// The increment to the midpoint velocity is solved for before updating
// any position. h is half a time step throughout.
func (o *oscillator) rhs(h, force float64) float64 {
	return h * (force - o.damping*o.v - o.stiffness*(o.x+h*o.v))
}

func (o *oscillator) advance(h float64) float64 {
	mid := o.v + o.dv
	o.x += 2 * h * mid
	o.v += 2 * o.dv
	return 2 * h * o.damping * mid * mid
}

func (o *oscillator) energy() float64 {
	return .5 * (o.mass*o.v*o.v + o.stiffness*o.x*o.x)
}

type stringMode struct {
	oscillator
	patch, cross, ratio float64
}

type segment struct {
	port                            *endpoint
	load                            float64
	modes                           []stringMode
	shape                           []float64
	position, mass, stiffness, lost float64
}

// System includes the coupled mechanical state and reusable solve buffers.
type System struct {
	h        float64
	wires    []segment
	body     []oscillator
	lower    []float64
	rhs      []float64
	bodyLost float64
	loads    []load
	ports    []endpoint
	gram     []float64
	push     []float64 // external generalized force on the body times h, or nil
}

// New assembles and factors the constant midpoint matrix. No modes gives
// a rigid bridge. Changing the loss, mode shapes or tuning requires a
// new system. All wires and modes start at rest.
func New(rate float64, wires []Wire, modes []Mode) *System {
	return newSystem(rate, wires, modes, true)
}

func newSystem(rate float64, wires []Wire, modes []Mode, reduce bool) *System {
	if !(rate > 0 && rate < math.Inf(1)) || len(wires) == 0 {
		panic("invalid system")
	}
	h := .5 / rate
	n := len(modes)
	s := &System{h: h, wires: make([]segment, len(wires)), body: make([]oscillator, n), rhs: make([]float64, n)}
	for i, m := range modes {
		s.body[i] = makeOscillator(m, rate, h)
	}
	for i, w := range wires {
		if len(w.Shape) != n || len(w.Partials) == 0 || !(w.B >= 0 && w.B < math.Inf(1) && w.Width >= 0 && w.Position > w.Width/2 && w.Position < 1-w.Width/2) {
			panic("invalid wire")
		}
		f := w.Partials[0].Hz
		// y(s) = s*u + sum q_n*sin(n*pi*s). u is the endpoint position.
		// T/L = 4 M f1²/(1+B). The linear term adds M/3 to the
		// endpoint mass and the integral of each s*sin to its cross mass.
		z := segment{modes: make([]stringMode, len(w.Partials)), shape: slices.Clone(w.Shape), position: w.Position, mass: w.Mass / 3, stiffness: 4 * w.Mass * f * f / (1 + w.B)}
		load := z.mass + h*h*z.stiffness
		for j, p := range w.Partials {
			k := math.Pi * float64(j+1)
			patch := math.Sin(k * w.Position)
			if x := k * w.Width / 2; x > 0 {
				patch *= math.Sin(x) / x
			}
			o := makeOscillator(Mode{p.Hz, w.Mass / 2, p.Loss}, rate, h)
			cross := float64(1-2*(j%2)) * w.Mass / k
			ratio := cross / o.diagonal
			z.modes[j] = stringMode{o, patch, cross, ratio}
			load -= cross * ratio
		}
		z.load = load
		s.wires[i] = z
	}
	if n == 0 || reduce && n >= 32 && s.factorEndpoints() {
		return s
	}
	a := mat.NewSymDense(n, nil)
	for i := range s.body {
		a.SetSym(i, i, s.body[i].diagonal)
	}
	for i := range s.wires {
		z := &s.wires[i]
		load := z.load
		// Eliminate diagonal string blocks. The body Schur complement gets
		// a positive rank-one term from each string's effective endpoint mass.
		for j, x := range z.shape {
			for k, y := range z.shape[:j+1] {
				a.SetSym(j, k, a.At(j, k)+load*x*y)
			}
		}
	}
	s.lower = factorLower(a)
	return s
}

func factorLower(a *mat.SymDense) []float64 {
	var factor mat.Cholesky
	var lower mat.TriDense
	if !factor.Factorize(a) {
		panic("invalid body mass matrix")
	}
	factor.LTo(&lower)
	return lower.RawTriangular().Data
}

// Step applies the given constant forces in N at the rectangular strike
// patches for one sample. It writes the collocated mean velocities in m/s.
// The work done is dot(force,velocity)/rate. Each slice has one entry per
// wire. Set the force to zero on all freely ringing wires.
func (s *System) Step(force, velocity []float64) {
	if len(force) != len(s.wires) || len(velocity) != len(s.wires) {
		panic("wrong wire count")
	}
	s.predict(force)
	s.advance(velocity)
}

// Predict increments without advancing mechanical state. This lets the
// hammer use the complete collocated unison mobility, including the body.
func (s *System) predict(force []float64) {
	if s.ports != nil {
		s.predictEndpoints(force)
		return
	}
	h := s.h
	for j := range s.body {
		s.rhs[j] = s.body[j].rhs(h, 0)
	}
	for i := range s.wires {
		z := &s.wires[i]
		var free float64
		for j, p := range z.shape {
			free += p * (s.body[j].x + h*s.body[j].v)
		}
		drive := z.drive(h, force[i], free)
		for j, p := range z.shape {
			s.rhs[j] += p * drive
		}
	}
	solveFactored(s.lower, s.rhs)
	for j, v := range s.rhs {
		s.body[j].dv = v
	}
}

func (s *System) predictedVelocity(i int) float64 {
	z := &s.wires[i]
	dv, vmid := s.motion(z)
	v := z.position * vmid
	for j := range z.modes {
		m := &z.modes[j]
		v += m.patch * (m.v + m.dv - m.ratio*dv)
	}
	return v
}

func (s *System) advance(velocity []float64) {
	h := s.h
	for i := range s.wires {
		z := &s.wires[i]
		dv, vmid := s.motion(z)
		v := z.position * vmid
		for j := range z.modes {
			m := &z.modes[j]
			m.dv -= m.ratio * dv
			v += m.patch * (m.v + m.dv)
			z.lost += m.advance(h)
		}
		velocity[i] = v
	}
	for j := range s.body {
		s.bodyLost += s.body[j].advance(h)
	}
	s.applyLoads()
}

// In-place triangular solves using the precomputed Cholesky factor.
func solveFactored(lower, rhs []float64) {
	n := len(rhs)
	for i := range n {
		v := rhs[i]
		for j, x := range lower[i*n : i*n+i] {
			v -= x * rhs[j]
		}
		rhs[i] = v / lower[i*n+i]
	}
	for i := n - 1; i >= 0; i-- {
		v := rhs[i] / lower[i*n+i]
		rhs[i] = v
		for j, x := range lower[i*n : i*n+i] {
			rhs[j] -= x * v
		}
	}
}

// BodyVelocity returns modal velocity in m/s at the end of the last step.
func (s *System) BodyVelocity(j int) float64 { return s.body[j].v }

// WireEnergy returns stored and cumulative dissipated energy in joules.
// Include the kinetic cross term from the moving endpoint on this wire.
func (s *System) WireEnergy(i int) (stored, lost float64) {
	z := &s.wires[i]
	var u, v float64
	for j, p := range z.shape {
		u += p * s.body[j].x
		v += p * s.body[j].v
	}
	stored = .5 * (z.mass*v*v + z.stiffness*u*u)
	for j := range z.modes {
		m := &z.modes[j]
		stored += m.energy() + m.cross*v*m.v
	}
	return stored, z.lost
}

// Energy returns the total stored and cumulative dissipated energy in joules.
func (s *System) Energy() (stored, lost float64) {
	lost = s.bodyLost
	for _, p := range s.loads {
		stored += p.scale * p.memory * p.memory
		lost += p.lost
	}
	for j := range s.body {
		stored += s.body[j].energy()
	}
	for i := range s.wires {
		a, b := s.WireEnergy(i)
		stored += a
		lost += b
	}
	return
}

// Reaction estimates the transverse tension force in N on the body's
// support from wire i. Include the slope from the moving endpoint but
// omit bending shear, matching the isolated reaction observer.
func (s *System) Reaction(i int) float64 {
	z := &s.wires[i]
	var slope float64
	for j, p := range z.shape {
		slope += p * s.body[j].x
	}
	for n := range z.modes {
		slope -= math.Pi * float64((n+1)*(1-2*(n%2))) * z.modes[n].x
	}
	return -z.stiffness * slope
}

func (z *segment) drive(h, force, free float64) float64 {
	drive := h * (force*z.position - z.stiffness*free)
	for j := range z.modes {
		m := &z.modes[j]
		m.dv = m.rhs(h, m.patch*force) / m.diagonal
		drive -= m.cross * m.dv
	}
	return drive
}

func (s *System) motion(z *segment) (float64, float64) {
	if z.port != nil {
		return z.port.dv, z.port.v + z.port.dv
	}
	var dv, vmid float64
	for j, p := range z.shape {
		dv += p * s.body[j].dv
		vmid += p * (s.body[j].v + s.body[j].dv)
	}
	return dv, vmid
}
