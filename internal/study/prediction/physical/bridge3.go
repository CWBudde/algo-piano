package physical

import "math"

// bridgePort scatters the common component of the endpoint signals.
// The orthogonal (relative) motion is unchanged. For normalized input u,
// the allpass (a*u-b*z, b*u+a*z) preserves energy since a²+b²=1.
// Mixing the first output with u by r gives a passive load (storage
// r*z²), with maximum absorption near DC. Port normalization below folds
// the number of coordinates into r. The 1.2 kHz corner and loss scale
// are hypotheses. This is a reduced bridge, not a measured impedance.
type bridgePort struct{ a, b, z, loss float64 }

func newPort(hz, strength float64, wave bool, fs float64) bridgePort {
	return portAtCorner(hz, strength, wave, fs, 1200)
}

func portAtCorner(hz, strength float64, wave bool, fs, corner float64) bridgePort {
	a := math.Exp(-2 * math.Pi * corner / fs)
	// Target about 1.5/s additional low-frequency amplitude decay in
	// common motion. Modal velocity holds half the energy on average and gets
	// updated per sample; DWG returns to the load once per period.
	loss := 1.5 * strength / fs
	if wave {
		loss = .75 * strength / hz
	}
	return bridgePort{a: a, b: math.Sqrt(1 - a*a), loss: loss}
}

func (p *bridgePort) feedback(sum float64, dim int) float64 {
	// Unnormalized sum in, correction per coordinate out.
	delta := (p.a-1)*sum - p.b*p.z
	p.z = p.b*sum + p.a*p.z
	return min(p.loss, 1/float64(dim)) * delta
}

type portWire struct {
	dim     int
	advance func(force float64) (wire, out float64)
	reflect func(delta float64) float64 // increment at contact
	// Work velocity = free + mobility*force. Reading this relation
	// must not advance any oscillator, delay or footprint.
	velocity func() (free, mobility float64)
	// Read-only state for the optional fixed-support reaction trace.
	modes  []mode
	travel float64 // guide samples from the patch edge to the bridge
}

func (s stringFit) modalPort(mass, width float64, shapeLoss lossShape, fs float64) portWire {
	return s.meteredModalPort(mass, width, shapeLoss, fs, nil)
}

func (s stringFit) meteredModalPort(mass, width float64, shapeLoss lossShape, fs float64, meter *wireMeter) portWire {
	var m []mode
	for n := 1.; n <= 128; n++ {
		f := s.partial(n)
		if f > 18000 {
			break
		}
		w := 2 * math.Pi * f
		sn, cs := math.Sincos(w / fs)
		shape := math.Sin(math.Pi * s.position * n)
		// Average both force and observation over a rectangular footprint.
		if x := math.Pi * n * width / 2; x > 0 {
			shape *= math.Sin(x) / x
		}
		// x is angular frequency times displacement. With a constant
		// force the oscillator rotates about x = 2*shape*F/(mass*w).
		// Apply the amplitude decay twice to velocity only. The determinant
		// and hence envelope decay stay the same without moving the wire.
		r := math.Exp(-2 * (s.loss + s.slope*f*f/1e6 + shapeLoss.loss(f, s.hz)) / fs)
		m = append(m, mode{read: shape / w, c: cs, s: sn, r: r, drive: 2 * shape / (mass * w)})
	}
	var mobility float64
	for _, z := range m {
		mobility += fs * z.read * (1 - z.c) * z.drive
	}
	if meter != nil {
		meter.scale = mass / 4
		meter.stored = func() float64 { return modalStorage(m) }
	}
	var position float64
	return portWire{len(m), func(force float64) (wire, out float64) {
		var loss float64
		for i := range m {
			z := &m[i]
			center := z.drive * force
			v := z.c*z.v - z.s*(z.x-center)
			z.x = z.c*z.x + z.s*z.v + (1-z.c)*center
			z.v = z.r * v
			if meter != nil && meter.on {
				loss += (1 - z.r*z.r) * v * v
			}
			wire += z.read * z.x
			if i%2 == 0 {
				out += z.v
			} else {
				out -= z.v
			}
		}
		if meter != nil && meter.on {
			meter.loss += meter.scale * loss
			meter.applied, meter.speed = force, (wire-position)*fs
		}
		position = wire
		return
	}, func(delta float64) float64 {
		// Bridge scattering and damping act on the same velocity
		// quadrature. Neither can jump the displacement under the felt.
		for i := range m {
			m[i].v += float64(1-2*(i%2)) * delta
		}
		return 0
	}, func() (float64, float64) {
		var free float64
		for i := range m {
			z := &m[i]
			free += z.read * ((z.c-1)*z.x + z.s*z.v)
		}
		return free * fs, mobility
	}, m, 0}
}

func (s stringFit) guidePort(mass, width float64, shapeLoss lossShape, fs float64) portWire {
	return s.meteredGuidePort(mass, width, shapeLoss, fs, nil)
}

func (s stringFit) meteredGuidePort(mass, width float64, shapeLoss lossShape, fs float64, meter *wireMeter) portWire {
	// The two outer round trips meet at the strike footprint. Bridge
	// reflection acts on the outgoing velocity waves
	// before dispersion and loss on their way back to the hammer.
	period := fs / s.hz
	w := 2 * math.Pi / period
	const count = 4
	lo, hi := 1., .55*period/count
	for range 30 {
		d := (lo + hi) / 2
		if count*d*(d*d-1) < 6*s.b*period/(w*w) {
			lo = d
		} else {
			hi = d
		}
	}
	a := (1 - lo) / (1 + lo)
	phase := 2 * math.Atan(lo*math.Tan(w/2))
	// Keep both FIR tap spacings constant in seconds at higher rates.
	stride := int(fs / rate)
	shapeLoss.lag *= stride
	l := period * s.position
	r := period*(1-s.position) - count*phase/w - float64(stride+shapeLoss.lag)
	patch := strikeFootprint(width*period/2, l, r)
	span := float64(len(patch.forward))
	left, right := delay(l-span), delay(r-span)
	filter := shapeLoss.meteredFilter(s.hz, meter)
	var state [count]float64
	var wire, out float64
	history := make([]float64, 2*stride)
	index := 0
	gain := math.Exp(-s.loss / s.hz)
	alpha := min(.249, s.slope/(s.hz*math.Pow(2*math.Pi/48, 2)))
	if meter != nil {
		meter.scale = 2 * mass * s.hz / fs
		meter.stored = func() float64 {
			return patch.stored() + delayStorage(left) + delayStorage(right) + allpassStorage(state[:], a) + firStorage(history, index, alpha)
		}
	}
	return portWire{1, func(force float64) (float64, float64) {
		u, v := left.buf[left.index], right.buf[right.index]
		rightward, leftward, speed := patch.scatter(u, v, force/(4*mass*s.hz))
		if meter != nil && meter.on {
			meter.speed = speed
			meter.applied = force
		}
		wire += speed / fs
		left.push(-leftward)
		out = rightward
		return wire, out
	}, func(delta float64) float64 {
		x := out + delta
		if meter != nil && meter.on {
			meter.mismatch += (meter.scale - meter.common) * (x*x - out*out)
		}
		for j, z := range state {
			y := a*x + z
			state[j] = x - a*y
			x = y
		}
		prev := history[(index+stride)%len(history)]
		y := prev + alpha*(x-2*prev+history[index])
		if meter != nil && meter.on {
			meter.loss += meter.scale * firLoss(x, prev, history[index], y, alpha)
		}
		if filter != nil {
			y = filter(y)
		}
		if meter != nil && meter.on {
			meter.loss += meter.scale * (1 - gain*gain) * y * y
		}
		right.push(-gain * y)
		history[index] = x
		index = (index + 1) % len(history)
		return 0
	}, func() (free, mobility float64) {
		z := 4 * mass * s.hz
		u, v := left.buf[left.index], right.buf[right.index]
		return patch.incoming(u, v), patch.norm2 / z
	}, nil, (period*(1-s.position) - span) / 2}
}

type bridgeGroup struct {
	transverse []float64 // optional mean of the unstruck axis before reflection
	weights    [3]float64
	local      *ribPort
	resonance  *modePort
	port       bridgePort
	wires      [3]portWire
	count, dim int
}

func (g group) ports(wave bool, strength, width float64) *bridgeGroup {
	return g.portsAt(wave, strength, width, rate)
}
func (g group) portsAt(wave bool, strength, width, fs float64) *bridgeGroup {
	return g.meteredPorts(wave, strength, width, fs, nil)
}

func (g group) wireGroupMass() float64 {
	if g.stringMassKg != 0 {
		return g.stringMassKg
	}
	return .012 * math.Pow(260/g.s.hz, .65)
}

func (g group) bridgeWire(j int) stringFit {
	s := g.s
	if g.count > 1 {
		s.hz *= math.Exp2(g.offset(j) / 1200)
	}
	if factor := g.wires.lossScale[j]; factor != 0 {
		s.loss *= factor
	}
	if ratio := g.wires.tension[j]; ratio != 0 {
		s = retension(s, ratio)
	}
	return s
}

func (g group) meteredPorts(wave bool, strength, width, fs float64, meters *[3]wireMeter) *bridgeGroup {
	n := max(1, g.count)
	corner := g.bridgeCorner
	if corner == 0 {
		corner = 1200
	}
	b := &bridgeGroup{count: n, port: portAtCorner(g.s.hz, strength/float64(n), wave, fs, corner)}
	if g.resonance.mix > 0 {
		b.resonance = g.resonance.port(g.s.hz, n, wave, fs)
	}
	if g.localLoad.strength > 0 {
		b.local = g.localLoad.port(g.s.hz, n, wave, fs)
	}
	mass := g.wireGroupMass() / float64(n)
	for j := range n {
		var meter *wireMeter
		if meters != nil {
			meter = &meters[j]
			meter.common = mass / 4
			if wave {
				meter.common = 2 * mass * g.s.hz / fs
			}
		}
		s := g.bridgeWire(j)
		if wave {
			b.wires[j] = s.meteredGuidePort(mass, width, g.damping, fs, meter)
		} else {
			b.wires[j] = s.meteredModalPort(mass, width, g.damping, fs, meter)
		}
		b.dim += b.wires[j].dim
	}
	b.weights = g.wires.projection(b)
	return b
}

func (b *bridgeGroup) step(forces [3]float64, wire *[3]float64) float64 {
	var sum, drive float64
	for j := range b.count {
		x, out := b.wires[j].advance(forces[j])
		wire[j] = x
		sum += out
		drive += b.weights[j] * out
	}
	delta := b.port.feedback(drive, b.dim)
	if b.resonance != nil {
		delta = b.resonance.blend(drive, b.dim, delta)
	}
	if b.local != nil {
		// Cascade the local reflection on the common component only.
		delta += b.local.feedback(drive+float64(b.dim)*delta, b.dim)
	}
	for j := range b.count {
		wire[j] += b.wires[j].reflect(delta * b.weights[j])
	}
	return sum / float64(b.count)
}

func (g group) coupled(v, frames int, wave bool, strength float64, h hammer3) []float64 {
	return g.coupledTrace(v, frames, wave, strength, h, nil)
}

func (g group) coupledTrace(v, frames int, wave bool, strength float64, h hammer3, load []float64) []float64 {
	return g.traceWires(v, frames, wave, strength, h, load, nil)
}

func (g group) traceWires(v, frames int, wave bool, strength float64, h hammer3, load []float64, observe func(int, [3]float64)) []float64 {
	return g.traceOutputs(v, frames, wave, strength, h, load, observe, nil)
}

// Observe an antisymmetric bridge drive without changing contact or feedback.
// For equally spaced wires, its weights are proportional to moment arms
// and have the same squared norm as the original three-wire mean.
// String index is a hypothesis about position, not a measured layout.
func (b *bridgeGroup) observeMoment(dst []float64) {
	if b.count != 3 {
		panic("bridge moment requires three wires")
	}
	for _, j := range []int{0, 2} {
		advance := b.wires[j].advance
		weight := float64(j-1) / math.Sqrt(6)
		i := 0
		b.wires[j].advance = func(force float64) (float64, float64) {
			x, out := advance(force)
			dst[i] += weight * out
			i++
			return x, out
		}
	}
}

func (g group) traceOutputs(v, frames int, wave bool, strength float64, h hammer3, load []float64, observe func(int, [3]float64), moment []float64) []float64 {
	var tap func(*bridgeGroup)
	if moment != nil {
		tap = func(b *bridgeGroup) { b.observeMoment(moment) }
	}
	return g.traceBridge(v, frames, wave, strength, h, load, observe, tap)
}

func (g group) traceBridge(v, frames int, wave bool, strength float64, h hammer3, load []float64, observe func(int, [3]float64), tap func(*bridgeGroup)) []float64 {
	h.gap = g.wires.gap
	h.moderator = g.moderator
	b := g.ports(wave, strength, h.width)
	if tap != nil {
		tap(b)
	}
	step := b.step
	if g.axis.exchange > 0 {
		step = g.polarizedStep(b, wave, strength, h.width)
	}
	mass := h.massAt(g.s.hz)
	speed := g.curve.speed(v)
	var hammer float64
	var wire, prev, forces [3]float64
	y := make([]float64, frames)
	for i := range y {
		if h.moderator > 0 {
			speed, hammer, forces = h.contact(g.law, g.s.stiffness, mass, speed, hammer, &wire, &prev, b.count)
		} else {
			speed, hammer, forces = h.coupledContact(g.law, g.s.stiffness, mass, speed, hammer, &wire, b, rate, nil)
		}
		if observe != nil {
			observe(i, forces)
		}
		if load != nil {
			load[i] = forces[0] + forces[1] + forces[2]
		}
		y[i] = step(forces, &wire)
	}
	return y
}
