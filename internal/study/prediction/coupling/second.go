package coupling

import (
	"math"
	"sync"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Second lets every struck wire also vibrate across the direction that
// couples best to the bridge. Both directions share mass, stiffness and the
// moving endpoint. The bridge moves along one line at the angle Bridge from
// the first direction and the hammer pushes along another at the angle
// Strike. Both are in radians. Projecting forces and motion with the same
// angles keeps the system passive. The zero value has one direction.
type Second struct {
	Cents  float64 // tuning relative to the first direction
	Tilt   float64 // what the last wire adds to it and the first one lacks
	Decay  float64 // factor on the losses of the wire
	Bridge float64
	Strike float64
}

func (d Second) check() {
	if !(math.Abs(d.Cents)+math.Abs(d.Tilt) <= 100 && d.Decay > 0 && d.Decay < math.Inf(1) && math.Abs(d.Bridge) <= math.Pi/4+1e-9 && math.Abs(d.Strike) <= math.Pi/4+1e-9) {
		panic("invalid second direction")
	}
}

// wires returns all first directions of a unison, then all second ones.
func (d Second) wires(k physical.CampaignKey, loss WireLoss, shape []float64, mass float64) []Wire {
	d.check()
	group := Wires(k, nil)
	n := len(group)
	for i := range n {
		w := &group[i]
		w.Mass = mass / float64(n)
		if loss != (WireLoss{}) {
			if !(loss[i] > 0 && loss[i] < math.Inf(1)) {
				panic("invalid wire loss")
			}
			for l := range w.Partials {
				w.Partials[l].Loss *= loss[i]
			}
		}
		q := *w
		q.Partials = nil
		cents := d.Cents
		if n > 1 {
			cents += d.Tilt * (2*float64(i)/float64(n-1) - 1)
		}
		for _, p := range w.Partials {
			q.Partials = append(q.Partials, Partial{p.Hz * math.Exp2(cents/1200), p.Loss * d.Decay})
		}
		group = append(group, q)
	}
	for i := range group {
		a := math.Cos(d.Bridge)
		if i >= n {
			a = math.Sin(d.Bridge)
		}
		group[i].Shape = make([]float64, len(shape))
		for j, x := range shape {
			group[i].Shape[j] = a * x
		}
	}
	return group
}

// connect adds the common load of connectLoad to both directions. It only
// sees the motion along the line of the bridge.
func (d Second) connect(s *System, k physical.CampaignKey, start, count int) {
	if k.Strength == 0 {
		return
	}
	s.connectLoad(k, start, count)
	p := &s.loads[len(s.loads)-1]
	p.count = 2 * count
	var dimension, norm float64
	for i := range p.count {
		w := &s.wires[start+i]
		a := math.Cos(d.Bridge)
		if i >= count {
			a = math.Sin(d.Bridge)
			p.weights[i] = p.weights[i-count] / math.Cos(d.Bridge)
		} else {
			dimension += float64(len(w.modes))
		}
		p.weights[i] *= a
		norm += p.weights[i] * p.weights[i] * float64(len(w.modes))
		p.endpoint[i] = 0
		for j := range w.modes {
			p.endpoint[i] += float64(1-2*(j%2)) * w.modes[j].cross / w.modes[j].mass
		}
	}
	for i := range p.count {
		p.weights[i] *= math.Sqrt(dimension / norm)
	}
}

// NewSecondKernel is NewKernel with a second direction on the struck wires.
func (p *Support) NewSecondKernel(key physical.CampaignKey, wire WireLoss, d Second) *Kernel {
	if d == (Second{}) {
		return p.NewKernel(key, wire)
	}
	if key.Key != p.key.Key {
		panic("wrong support")
	}
	k := &Kernel{key: key}
	conv := p.conv()
	defer conv.close()
	count := wireCount(key.Key)
	bridge := [2]float64{math.Cos(d.Bridge), math.Sin(d.Bridge)}
	strike := [2]float64{math.Cos(d.Strike), math.Sin(d.Strike)}
	for j := range count {
		conv.reset()
		s := newSystem(48000, d.wires(key, wire, nil, p.mass), nil, true)
		k.h = s.h
		d.connect(s, key, 0, count)
		var ports [2]endpoint
		var load, x, vel float64
		for i := range s.wires {
			s.wires[i].port = &ports[i/count]
			load += bridge[i/count] * bridge[i/count] * s.wires[i].load
		}
		v := make([]float64, 2*count)
		f := 1.
		r := make([]float64, supportSamples)
		k.velocity[j] = make([][3]float64, 1152)
		for t := range r {
			var drive float64
			for i := range s.wires {
				a, push := bridge[i/count], 0.
				if i%count == j {
					push = f * strike[i/count]
				}
				drive += a * s.wires[i].drive(s.h, push, a*(x+s.h*vel))
			}
			past := conv.at(t)
			push := (drive - load*past) / (1 + load*p.reply[0])
			conv.push[t] = push
			dv := past + p.reply[0]*push
			for n, a := range bridge {
				ports[n].v, ports[n].dv = a*vel, a*dv
			}
			s.advance(v)
			f = 0
			x += 2 * s.h * (vel + dv)
			vel += 2 * dv
			if t < len(k.velocity[j]) {
				for i := range count {
					k.velocity[j][t][i] = strike[0]*v[i] + strike[1]*v[count+i]
				}
			}
			for i := range s.wires {
				z := &s.wires[i]
				a := bridge[i/count]
				slope := a * x
				for n := range z.modes {
					slope -= math.Pi * float64((n+1)*(1-2*(n%2))) * z.modes[n].x
				}
				r[t] -= a * z.stiffness * slope
			}
		}
		k.Reaction = append(k.Reaction, r)
	}
	return k
}

// FastSupport solves the feedback through the bridge as a division of
// spectra instead of sample by sample. A decaying window keeps everything
// finite. Prepare it once and share it between searches.
type FastSupport struct {
	*Support
	decay  []float64 // the window
	reply  []complex128
	second []complex128 // increments that move the endpoint by one pulse
}

const fastFFT = 1 << 17

func NewFastSupport(p *Support) *FastSupport {
	s := &FastSupport{Support: p, decay: make([]float64, supportSamples)}
	for t := range s.decay {
		s.decay[t] = math.Pow(1e-11, float64(t)/fastFFT)
	}
	plan := fastPlans.Get().(*fastPlan)
	defer fastPlans.Put(plan)
	s.reply = s.spectrum(plan, p.reply)
	s.second = s.spectrum(plan, []float64{.5, -1, .5})
	return s
}

type fastPlan struct {
	plan *algofft.PlanReal[float64, complex128]
	x    []float64
}

// Plans are expensive to build and cannot be shared by goroutines.
var fastPlans = sync.Pool{New: func() any {
	return &fastPlan{supportPlan(fastFFT), make([]float64, fastFFT)}
}}

func (p *FastSupport) spectrum(plan *fastPlan, x []float64) []complex128 {
	clear(plan.x)
	for t, v := range x {
		plan.x[t] = v * p.decay[t]
	}
	z := make([]complex128, fastFFT/2+1)
	if err := plan.plan.Forward(z, plan.x); err != nil {
		panic(err)
	}
	return z
}

// system returns the wires of the source with their common load, the
// projection of each group on the bridge and on the hammer.
func (p *Support) system(key physical.CampaignKey, wire WireLoss, d Second) (s *System, bridge, strike []float64) {
	count := wireCount(key.Key)
	if d == (Second{}) {
		s, _, _ = wire.panel([]physical.CampaignKey{key}, 0, nil, [][]float64{nil}, 0, true, []float64{p.mass})
		s.connectLoad(key, 0, count)
		return s, []float64{1}, []float64{1}
	}
	s = newSystem(48000, d.wires(key, wire, nil, p.mass), nil, true)
	d.connect(s, key, 0, count)
	return s, []float64{math.Cos(d.Bridge), math.Sin(d.Bridge)}, []float64{math.Cos(d.Strike), math.Sin(d.Strike)}
}

// Filter prepares the impulse response of a filter for NewKernel.
func (p *FastSupport) Filter(x []float64) []complex128 {
	plan := fastPlans.Get().(*fastPlan)
	defer fastPlans.Put(plan)
	return p.spectrum(plan, x)
}

// NewKernel gives the same responses as NewSecondKernel up to rounding. The
// reactions pass through the filter unless it is nil.
func (p *FastSupport) NewKernel(key physical.CampaignKey, wire WireLoss, d Second, filter []complex128) *Kernel {
	if key.Key != p.key.Key {
		panic("wrong support")
	}
	k := &Kernel{key: key}
	count := wireCount(key.Key)
	plan := fastPlans.Get().(*fastPlan)
	defer fastPlans.Put(plan)

	// The first run moves the endpoint with all wires at rest. In the others
	// it stays fixed and one wire is struck. Each gives the push on the
	// support and the reaction of the wires.
	var push, reaction [4][]complex128
	s, bridge, strike := p.system(key, wire, d)
	k.h = s.h
	f := newFastWires(s, bridge, strike)
	out, r := make([]float64, supportSamples), make([]float64, supportSamples)
	for run := range count + 1 {
		f.run(run-1, out, r)
		push[run], reaction[run] = p.spectrum(plan, out), p.spectrum(plan, r)
	}
	z, port := make([]complex128, fastFFT/2+1), reaction[0]
	for i := range port {
		port[i] *= p.reply[i] / (p.second[i] - p.reply[i]*push[0][i])
	}
	for j := range count {
		for i := range z {
			z[i] = reaction[j+1][i] + port[i]*push[j+1][i]
		}
		for i, h := range filter {
			z[i] *= h
		}
		if err := plan.plan.Inverse(plan.x, z); err != nil {
			panic(err)
		}
		r := make([]float64, supportSamples)
		for t := range r {
			r[t] = plan.x[t] / p.decay[t]
		}
		k.Reaction = append(k.Reaction, r)
	}
	k.early(p.Support, wire, d)
	return k
}

// fastWires steps all wires of a unison with a known motion of the endpoint.
// It is the arithmetic of drive, advance and applyLoads in one pass. The
// change of speed by the load is added at the start of the next step.
type fastWires struct {
	h, load   float64
	groups    []fastGroup
	total     load
	connected bool
}

type fastGroup struct {
	bridge, strike         float64
	position, stiffness    float64
	weight, endpoint, step float64
	modes                  []fastMode
}

type fastMode struct {
	x, v                       float64
	speed, place, patch, ratio float64 // terms of the increment
	cross, sign, slope         float64 // what the mode adds to the sums
}

func newFastWires(s *System, bridge, strike []float64) *fastWires {
	count := len(s.wires) / len(bridge)
	w := &fastWires{h: s.h, connected: len(s.loads) > 0}
	if w.connected {
		w.total = s.loads[0]
	}
	for i := range s.wires {
		z := &s.wires[i]
		g := fastGroup{bridge: bridge[i/count], strike: strike[i/count], position: z.position, stiffness: z.stiffness}
		if w.connected {
			g.weight, g.endpoint, g.step = w.total.weights[i], w.total.endpoint[i], w.total.step*w.total.weights[i]
		}
		w.load += g.bridge * g.bridge * z.load
		for n := range z.modes {
			m := &z.modes[n]
			sign := float64(1 - 2*(n%2))
			g.modes = append(g.modes, fastMode{
				speed: s.h * (m.damping + s.h*m.stiffness) / m.diagonal, place: s.h * m.stiffness / m.diagonal,
				patch: s.h * m.patch / m.diagonal, ratio: m.ratio, cross: m.cross, sign: sign, slope: math.Pi * float64(n+1) * sign})
		}
		w.groups = append(w.groups, g)
	}
	return w
}

// run strikes one wire, or moves the endpoint by a pulse if struck is -1.
func (w *fastWires) run(struck int, push, reaction []float64) {
	count := 3
	if n := len(w.groups); n < 3 {
		count = n
	} else if n == 4 {
		count = 2
	}
	for i := range w.groups {
		for n := range w.groups[i].modes {
			m := &w.groups[i].modes[n]
			m.x, m.v = 0, 0
		}
	}
	h2 := 2 * w.h
	var x, vel, kick, memory float64
	for t := range push {
		var dv, drive, sum, r float64
		if struck < 0 && t < 3 {
			dv = [3]float64{.5, -1, .5}[t]
		}
		free := x + w.h*vel
		x += h2 * (vel + dv)
		vel += 2 * dv
		for i := range w.groups {
			g := &w.groups[i]
			var f, cross, load, slope float64
			if t == 0 && struck >= 0 && i%count == struck {
				f = g.strike
			}
			bump, move := g.step*kick, g.bridge*dv
			for n := range g.modes {
				m := &g.modes[n]
				v := m.v + m.sign*bump
				d := m.patch*f - m.speed*v - m.place*m.x
				cross += m.cross * d
				d -= m.ratio * move
				m.x += h2 * (v + d)
				m.v = v + 2*d
				load += m.sign * m.v
				slope += m.slope * m.x
			}
			drive += g.bridge * (w.h*(f*g.position-g.stiffness*g.bridge*free) - cross)
			sum += g.weight * (load + g.endpoint*g.bridge*vel)
			r -= g.bridge * g.stiffness * (g.bridge*x - slope)
		}
		push[t], reaction[t] = drive-w.load*dv, r
		if w.connected {
			kick = (w.total.a-1)*sum - w.total.b*memory
			memory = w.total.b*sum + w.total.a*memory
		}
	}
}

// early solves the velocities at the hammer sample by sample. They are only
// needed for as long as it may touch the wires.
func (k *Kernel) early(p *Support, wire WireLoss, d Second) {
	count := wireCount(k.key.Key)
	push := make([]float64, 1152)
	for j := range count {
		s, bridge, strike := p.system(k.key, wire, d)
		ports := make([]endpoint, len(bridge))
		var load, x, vel float64
		for i := range s.wires {
			s.wires[i].port = &ports[i/count]
			load += bridge[i/count] * bridge[i/count] * s.wires[i].load
		}
		v := make([]float64, len(s.wires))
		k.velocity[j] = make([][3]float64, len(push))
		for t := range push {
			var drive, past float64
			for i := range s.wires {
				f := 0.
				if t == 0 && i%count == j {
					f = strike[i/count]
				}
				a := bridge[i/count]
				drive += a * s.wires[i].drive(s.h, f, a*(x+s.h*vel))
			}
			for l, q := range push[:t] {
				past += p.reply[t-l] * q
			}
			push[t] = (drive - load*past) / (1 + load*p.reply[0])
			dv := past + p.reply[0]*push[t]
			for n, a := range bridge {
				ports[n].v, ports[n].dv = a*vel, a*dv
			}
			s.advance(v)
			x += 2 * s.h * (vel + dv)
			vel += 2 * dv
			for i, a := range v {
				k.velocity[j][t][i%count] += strike[i/count] * a
			}
		}
	}
}

// Impact simulates the complete strike directly, with all strings and the
// body in one system, and audits its energy. It shares no step of the
// solution with the kernels, so it checks them.
func (d Second) Impact(wire WireLoss, surface Surface, keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64) (hammer, reaction []float64, audit Audit) {
	if !(impact > 0 && gravity >= 0 && gap >= 0) {
		panic("invalid hammer trajectory")
	}
	var wires []Wire
	start, count := 0, wireCount(keys[source].Key)
	for i, k := range keys {
		if i == source {
			start = len(wires)
			wires = append(wires, d.wires(k, wire, shape[i], mass[i])...)
			continue
		}
		group := Wires(k, shape[i])
		for j := range group {
			group[j].Mass = mass[i] / float64(len(group))
			for l := range group[j].Partials {
				group[j].Partials[l].Loss += loss
			}
		}
		wires = append(wires, group...)
	}
	s := newSystem(48000, wires, modes, true)
	first := 0
	for i, k := range keys {
		n := wireCount(k.Key)
		if i == source {
			d.connect(s, k, first, n)
			n *= 2
		} else {
			s.connectLoad(k, first, n)
		}
		first += n
	}
	bridge := [2]float64{math.Cos(d.Bridge), math.Sin(d.Bridge)}
	strike := [2]float64{math.Cos(d.Strike), math.Sin(d.Strike)}
	f, v := make([]float64, len(wires)), make([]float64, len(wires))
	push := func(j int, x float64) {
		f[start+j], f[start+count+j] = strike[0]*x, strike[1]*x
	}
	predicted := func(j int) float64 {
		return strike[0]*s.predictedVelocity(start+j) + strike[1]*s.predictedVelocity(start+count+j)
	}
	c := bareContact(s.h, keys[source], count, 127, impact)
	c.configure(surface)
	for j := range count {
		push(j, 1)
		s.predict(f)
		for i := range count {
			c.mobility[i][j] = predicted(i) + c.h/c.mass
		}
		push(j, 0)
	}
	hammer, reaction = make([]float64, 48000), make([]float64, 48000)
	audit.Input = .5 * c.mass * c.speed * c.speed
	var height float64
	for t := range hammer {
		s.predict(f)
		var free [3]float64
		for j := range count {
			free[j] = c.speed - c.h*gravity - predicted(j)
		}
		loads, lost := c.solve(free)
		audit.FeltLoss += lost
		total := loads[0] + loads[1] + loads[2]
		if total > 0 {
			for j := range count {
				push(j, loads[j])
			}
			s.predict(f)
			clear(f)
		}
		s.advance(v)
		mid := c.speed - c.h*gravity - c.h*total/c.mass
		c.speed -= 2*c.h*total/c.mass + 2*c.h*gravity
		if gravity > 0 {
			height += 2 * c.h * mid
			audit.Potential = c.mass * gravity * height
			if height <= -gap && c.speed < 0 {
				gravity = 0
			}
		}
		hammer[t] = total
		audit.FeltStored = 0
		for j := range count {
			speed := strike[0]*v[start+j] + strike[1]*v[start+count+j]
			c.depth[j] += 2 * c.h * (mid - speed)
			stored := c.potential(c.depth[j])
			if c.face[j] != 0 {
				stored *= c.face[j]
			}
			audit.FeltStored += stored
			audit.Work += 2 * c.h * loads[j] * speed
			for n, a := range bridge {
				reaction[t] += a * s.Reaction(start+n*count+j)
			}
		}
		audit.Rebound = .5 * c.mass * c.speed * c.speed
		contact := audit.Rebound + audit.Potential + audit.FeltStored + audit.FeltLoss + audit.Work - audit.Input
		audit.MaxResidual = max(audit.MaxResidual, math.Abs(contact))
		if t%480 == 479 {
			audit.Stored, audit.Lost = s.Energy()
			mechanical := audit.Stored + audit.Lost - audit.Work
			audit.MaxResidual = max(audit.MaxResidual, math.Abs(mechanical), math.Abs(contact+mechanical))
		}
	}
	return
}
