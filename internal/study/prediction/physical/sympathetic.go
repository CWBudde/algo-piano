package physical

import (
	"fmt"
	"math"
)

// One bridge coordinate per unison, normalized so its square is in joules.
// For wire j the port reports a signed sum of dim_j velocities (one for
// the guide). Project the concatenated, energy-scaled coordinates onto
// the unit vector with entries +/-1/sqrt(sum dim_j). Scatter back with
// the transpose, undoing the wire-specific energy scale.
type sympatheticKey struct {
	raw                             [3]float64
	loadLoss                        float64
	port                            *bridgeGroup
	meter                           energyMeter
	read, write                     [3]float64
	position                        [3]float64
	incident, outgoing, weight, mid float64
}

func (k *sympatheticKey) init(m keyMechanics, wave bool) {
	if m.axis.exchange != 0 || m.moderator != 0 || m.wires != (wireFit{tension: m.wires.tension}) || m.resonance.mix != 0 || m.localLoad.strength != 0 {
		panic("unsupported sympathetic unison")
	}
	b := m.meteredPorts(wave, m.strength, m.hammer.width, rate, &k.meter.wires)
	k.port = b
	for j := range b.count {
		w := &k.meter.wires[j]
		w.on = true
		k.read[j] = math.Sqrt(w.scale / float64(b.dim))
		k.write[j] = 1 / math.Sqrt(w.scale*float64(b.dim))
	}
	// A guide wave reaches the bridge once per round trip. Modal
	// damping acts on one quadrature and one collective projection.
	dt := 2 * float64(b.dim) / (rate * float64(b.count))
	if wave {
		dt = 1 / m.s.hz
	}
	k.weight = math.Sqrt(dt)
}

func (k *sympatheticKey) advance(force [3]float64) float64 {
	var signal float64
	k.incident = 0
	for j := range k.port.count {
		x, out := k.port.wires[j].advance(force[j])
		k.raw[j] = out
		k.position[j] = x
		signal += out
		k.incident += out * k.read[j]
	}
	k.outgoing = k.incident
	return signal / float64(k.port.count)
}

func (k *sympatheticKey) localMix() float64 {
	return min(1., k.port.port.loss*float64(k.port.dim))
}

func (k *sympatheticKey) local() float64 {
	// Apply the fitted one-pole load to the unit coordinate. Its storage
	// is r*z². The existing bridgePort takes an unnormalized sum.
	b := k.port
	r := k.localMix()
	delta := (b.port.a-1)*k.outgoing - b.port.b*b.port.z
	b.port.z = b.port.b*k.outgoing + b.port.a*b.port.z
	k.outgoing += r * delta
	return r * (1 - r) * delta * delta
}

func (k *sympatheticKey) reflect() {
	for j := range k.port.count {
		k.port.wires[j].reflect((k.outgoing - k.incident) * k.write[j])
	}
}

func (k *sympatheticKey) energy() (stored, lost float64) {
	b := k.port
	stored = k.localMix() * b.port.z * b.port.z
	for j := range b.count {
		w := &k.meter.wires[j]
		stored += w.scale * w.stored()
		if w.extra != nil {
			stored += w.scale * w.extra()
		}
		lost += w.loss
	}
	return
}

type sympatheticBridge struct {
	keys               []sympatheticKey
	half, norm2        float64
	osc                *reactivePort
	primary, secondary float64
	dual               bool
}

func newSympatheticBridge(panel []keyMechanics, wave bool, coupling float64) sympatheticBridge {
	return makeStringBridge(panel, wave, coupling, nil)
}

func makeStringBridge(panel []keyMechanics, wave bool, coupling float64, axis *DualAxisProbe) sympatheticBridge {
	if !(coupling >= 0) || len(panel) == 0 {
		panic("invalid sympathetic bridge")
	}
	n := len(panel)
	if axis != nil {
		n *= 2
	}
	b := sympatheticBridge{keys: make([]sympatheticKey, n), primary: 1}
	var norm2 float64
	for i, m := range panel {
		k := &b.keys[i]
		k.init(m, wave)
		norm2 += k.weight * k.weight
	}
	if axis != nil {
		b.addPolarization(panel, wave, axis)
	}
	for i := range b.keys {
		b.keys[i].weight /= math.Sqrt(norm2)
	}
	b.norm2 = norm2
	b.half = -math.Expm1(-.5 * coupling * norm2)
	return b
}

// S = I - half*w*wᵀ is reciprocal. Only the common component changes.
// Two identical half steps surrounding the local loads keep the complete
// scattering operator symmetric even when the loads differ.
func (b sympatheticBridge) scatter() float64 {
	var drive float64
	for i := range b.keys {
		k := &b.keys[i]
		drive += k.weight * k.outgoing
	}
	for i := range b.keys {
		k := &b.keys[i]
		k.outgoing -= b.half * k.weight * drive
	}
	return b.half * (2 - b.half) * drive * drive
}

func (b sympatheticBridge) step(active, receiver int, force [3]float64) (sum, remote, loss float64) {
	for i := range b.keys {
		var f [3]float64
		if i == active {
			f = force
		}
		y := b.keys[i].advance(f)
		if b.dual {
			if i < len(b.keys)/2 {
				y *= b.primary
			} else {
				y *= b.secondary
			}
		}
		if i == receiver || (b.dual && i == receiver+len(b.keys)/2) {
			remote += y
		}
		sum += y
	}
	if b.osc != nil {
		loss = b.osc.scatter(b.keys)
	} else {
		loss = b.scatter()
		for i := range b.keys {
			loss += b.keys[i].local()
		}
		loss += b.scatter()
	}
	for i := range b.keys {
		b.keys[i].reflect()
	}
	return
}

// SympatheticProbe reports the complete energy ledger in joules and
// two observations before normalization. Receiver is the D7 contribution.
type SympatheticProbe struct {
	*TransferProbe
	*DualAxisProbe
	*ReactiveProbe
	*BridgeFitProbe
	Held, Key, Velocity, Wires                                         int
	Solver                                                             string
	Coupling, Hz, Cents, Strength, Loss                                float64
	Input, Rebound, Work, WireLoss, BridgeLoss, Stored, ReceiverEnergy float64
	Total, Receiver                                                    []float64 `json:"-"`
}

func sympatheticStrike(panel []keyMechanics, active, receiver, velocity int, wave bool, coupling float64) SympatheticProbe {
	return bridgeStrike(panel, active, receiver, velocity, wave, coupling, nil)
}

func bridgeStrike(panel []keyMechanics, active, receiver, velocity int, wave bool, coupling float64, reactive *ReactiveProbe) SympatheticProbe {
	return axisStrike(panel, active, receiver, velocity, wave, coupling, reactive, nil)
}

func axisStrike(panel []keyMechanics, active, receiver, velocity int, wave bool, coupling float64, reactive *ReactiveProbe, axis *DualAxisProbe) SympatheticProbe {
	return observedStrike(panel, active, receiver, velocity, wave, coupling, reactive, axis, nil)
}

func observedStrike(panel []keyMechanics, active, receiver, velocity int, wave bool, coupling float64, reactive *ReactiveProbe, axis *DualAxisProbe, t *TransferProbe) SympatheticProbe {
	b := makeStringBridge(panel, wave, coupling, axis)
	if reactive != nil && reactive.Trial != 0 {
		b.connect(reactive)
	}
	m, k := panel[active], &b.keys[active]
	h := m.hammer
	mass, speed := h.massAt(m.s.hz), m.curve.speed(velocity)
	r := panel[receiver]
	p := SympatheticProbe{DualAxisProbe: axis, ReactiveProbe: reactive, Velocity: velocity, Coupling: coupling, Wires: r.count, Hz: r.s.hz, Cents: r.cents, Strength: r.strength,
		Loss:  r.s.loss + r.s.slope*r.s.hz*r.s.hz/1e6 + r.damping.loss(r.s.hz, r.s.hz),
		Input: .5 * mass * speed * speed, Total: make([]float64, rate), Receiver: make([]float64, rate)}
	if t != nil {
		if !b.dual || b.osc == nil || active == receiver {
			panic("need an unstruck dual-axis receiver on the moving bridge")
		}
		t.init(r.count)
		p.TransferProbe = t
	}
	var hammer float64
	for i := range p.Total {
		var force [3]float64
		speed, hammer, force = h.coupledContact(m.law, m.s.stiffness, mass, speed, hammer, &k.position, k.port, rate, nil)
		var loss float64
		p.Total[i], p.Receiver[i], loss = b.step(active, receiver, force)
		p.BridgeLoss += loss
		for j := range k.port.count {
			p.Work += force[j] * k.meter.wires[j].speed / rate
		}
		if t != nil {
			t.record(&b, i, active, receiver, p.Work, p.Total[i])
		}
	}
	p.Rebound = .5 * mass * speed * speed
	for i := range b.keys {
		stored, lost := b.keys[i].energy()
		p.Stored += stored
		p.WireLoss += lost
		if i >= len(panel) {
			p.SideEnergy += stored + lost
			if i == receiver+len(panel) {
				p.SideReceiverEnergy = stored + lost
			}
		}
		if i == receiver || i == receiver+len(panel) {
			p.ReceiverEnergy += stored + lost
		}
	}
	if reactive != nil {
		p.Stored += p.FinalStorage
		if !(math.Abs(p.Sent-p.Returned-p.Dissipated-p.FinalStorage) < 1e-10) {
			panic("shared bridge energy mismatch")
		}
	}
	err := p.Stored + p.BridgeLoss + p.WireLoss - p.Work
	if !(math.Abs(err) < 1e-10 && p.BridgeLoss >= 0 && p.WireLoss >= -1e-12 && p.Rebound+p.Work <= p.Input+1e-10) {
		panic(fmt.Sprintf("sympathetic energy residual %g, contact gain %g", err, p.Rebound+p.Work-p.Input))
	}
	return p
}

// UsesBridgeTraining identifies D7 fits that need stereo targets for
// the two training dynamics. Energy-only replays do not use targets.
func UsesBridgeTraining(mode string) bool {
	switch mode {
	case "d7-joint", "d7-polar", "d7-tension", "d7-direction", "d7-complexity",
		"d7-unison", "d7-pair", "d7-spatial", "d7-spatial-joint", "d7-level", "d7-placement":
		return true
	}
	return false
}

func traceSympathetic(keys []fittedKey, board board3, held int, cfg Refinement) {
	emit := cfg.TraceSympathetic
	panel := make([]keyMechanics, len(keys))
	receiver := -1
	for i, k := range keys {
		panel[i] = k.mechanics()
		if k.Key == 98 {
			receiver = i
		}
	}
	if receiver < 0 {
		panic("missing D7")
	}
	if cfg.SympatheticMode == "d7-excitation" || cfg.SympatheticMode == "d7-mobility" {
		traceBridgeMobility(keys, board, held, panel, receiver, cfg)
		return
	}
	if cfg.SympatheticMode == "d7-energy" {
		traceBridgeEnergy(keys, board, held, panel, receiver, cfg)
		return
	}
	if cfg.SympatheticMode == "d7-refit" || UsesBridgeTraining(cfg.SympatheticMode) {
		traceBridgeRefit(keys, board, held, panel, receiver, cfg)
		return
	}
	for _, v := range []int{32, 80, 127} {
		if v == 32 && held != 32 {
			continue
		} // pp neighbors approach the recording floor
		for i, k := range keys {
			if v != held && i == receiver {
				continue
			}
			for j, name := range []string{"modal", "dwg"} {
				report := func(p SympatheticProbe) {
					p.Key, p.Solver, p.Held = k.Key, name, held
					p.Total, p.Receiver = board.apply(p.Total), board.apply(p.Receiver)
					emit(p)
				}
				if cfg.SympatheticMode == "d7-reactive" {
					for _, r := range reactiveGrid() {
						report(bridgeStrike(panel, i, receiver, v, j == 1, 0, &r))
					}
				} else {
					for _, c := range []float64{0, .25, .5, 1, 2, 4, 8, 16, 32, 64} {
						report(sympatheticStrike(panel, i, receiver, v, j == 1, c))
					}
				}
			}
		}
	}
}
