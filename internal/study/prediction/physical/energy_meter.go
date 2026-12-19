package physical

import (
	"fmt"
	"math"
)

// Energy at the hammer port, before audio radiation. scale converts each
// wire's squared coordinates to joules. common is the nominal bridge scale.
type wireMeter struct {
	on                             bool
	scale, common                  float64
	stored, extra                  func() float64
	speed, applied, loss, mismatch float64
}

func modalStorage(m []mode) float64 {
	var e float64
	for _, z := range m {
		e += z.x*z.x + z.v*z.v
	}
	return e
}

func allpassStorage(state []float64, a float64) float64 {
	if a == 1 { // integer delay, memory remains zero
		return 0
	}
	var sum float64
	for _, v := range state {
		sum += v * v
	}
	return sum / (1 - a*a)
}

func delayStorage(d *segment) float64 {
	e := allpassStorage([]float64{d.memory}, d.a)
	for _, x := range d.buf {
		e += x * x
	}
	return e
}

// For symmetric taps with magnitudes t,1-2t,t, the oldest half of the
// ring still owes t of each squared input and the newest half owes 1-t.
// Weighted input power minus squared output is nonnegative by convexity.
func firStorage(buf []float64, oldest int, t float64) float64 {
	var e float64
	for j := range buf {
		w := t
		if j >= len(buf)/2 {
			w = 1 - t
		}
		v := buf[(oldest+j)%len(buf)]
		e += w * v * v
	}
	return e
}

func firLoss(x, mid, old, y, t float64) float64 {
	return t*(x*x+old*old) + (1-2*t)*mid*mid - y*y
}

type energyMeter struct {
	wires                                   [3]wireMeter
	work, smooth, elastic, felt, bridgeLoss float64
}

func (e *energyMeter) stored(b *bridgeGroup) float64 {
	var sum float64
	for j := range b.count {
		w := &e.wires[j]
		sum += w.scale * w.stored()
		if w.extra != nil {
			sum += w.scale * w.extra()
		}
	}
	r := min(b.port.loss, 1/float64(b.dim))
	return sum + e.wires[0].common*r*b.port.z*b.port.z
}

// Reconstruct the unnormalized incident sum from the allpass state
// update. The bridge absorbs r*(1-r*dim) times the squared correction
// before mixing. Track unequal DWG wire impedances as a separate term.
func (e *energyMeter) step(b *bridgeGroup, force, elastic [3]float64, wire *[3]float64, hammerSpeed, fs float64) {
	old := b.port.z
	b.step(force, wire)
	p := b.port
	drive := (p.z - p.a*old) / p.b
	delta := (p.a-1)*drive - p.b*old
	r := min(p.loss, 1/float64(b.dim))
	e.bridgeLoss += e.wires[0].common * r * (1 - r*float64(b.dim)) * delta * delta
	for j := range b.count {
		w := &e.wires[j]
		dx := (hammerSpeed - w.speed) / fs
		e.work += w.applied * w.speed / fs
		e.smooth += (w.applied - force[j]) * w.speed / fs
		e.elastic -= elastic[j] * dx
		e.felt += (force[j] - elastic[j]) * dx
	}
}

// EnergyProbe uses joules. Positive work enters the wires. Positive
// elastic and smooth terms add energy, positive felt work removes it.
type EnergyProbe struct {
	Key, First, Second, BaseMS, Phase, Delay, Rate, Steps                            int
	Solver                                                                           string
	Width, Loss, Memory, Impulse                                                     float64
	In, Out, Start, End, Work, WireLoss, BridgeLoss, Mismatch, Elastic, Felt, Smooth float64
}

func (e *energyMeter) begin(b *bridgeGroup, p *EnergyProbe, speed, mass float64) {
	if b.local != nil || b.resonance != nil {
		panic("unmetered bridge load")
	}
	p.Start = e.stored(b)
	p.In = .5 * mass * speed * speed
	for j := range b.count {
		e.wires[j].on = true
	}
}

func (e *energyMeter) finish(b *bridgeGroup, p *EnergyProbe, speed, mass, impulse float64) {
	p.End = e.stored(b)
	p.Out = .5 * mass * speed * speed
	p.Impulse = impulse
	p.Work, p.BridgeLoss, p.Elastic, p.Felt, p.Smooth = e.work, e.bridgeLoss, e.elastic, e.felt, e.smooth
	for j := range b.count {
		p.WireLoss += e.wires[j].loss
		p.Mismatch += e.wires[j].mismatch
	}
	// Check the port independently against stored states and losses,
	// then check the split of hammer and port work.
	a := p.End - p.Start - p.Work + p.WireLoss + p.BridgeLoss - p.Mismatch
	c := p.Out - p.In + p.Work - p.Elastic + p.Felt - p.Smooth
	if !(math.Abs(a) < 1e-10 && math.Abs(c) < 1e-10 && p.WireLoss >= -1e-12 && p.BridgeLoss >= 0) {
		panic(fmt.Sprintf("energy accounting failed %g %g %+v", a, c, p))
	}
}

func traceEnergy(key int, m keyMechanics, target int, train []int, observe func(EnergyProbe)) {
	for j, name := range []string{"modal", "dwg"} {
		for _, first := range []int{train[0], train[1], target} {
			repeatTimings(m.s.hz, func(ms, phase, delay int) {
				for _, factor := range []int{1, 2, 4} {
					p := EnergyProbe{Key: key, First: first, Second: target, Solver: name, BaseMS: ms, Phase: phase, Delay: delay, Rate: rate * factor,
						Width: m.hammer.width, Loss: m.law.loss, Memory: m.hammer.mix, Steps: max(1, m.hammer.steps)}
					m.repeatAt(j == 1, first, target, delay, factor, nil, &p)
					observe(p)
				}
			})
		}
	}
}
