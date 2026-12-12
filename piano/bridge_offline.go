//go:build offline

package piano

import "math"

// BridgeProbe is a three-note laboratory. All groups must remain active
// throughout the run. Energy integrates the outgoing waves before scattering.
type BridgeProbe struct {
	Energy [3]float64
	ports  []bridgePort
	axes   []axisPair
	modes  []boardMode
	age    int
	rate   int
}

type axisPair struct{ main, transverse *StringWaveguide }

// SetAxisLoss sets intrinsic amplitude loss in dB/s before the first sample.
// A nonzero second loss adds an initially silent orthogonal string to each
// member of the struck unison only. All other groups stay one-dimensional.
func (b *BridgeProbe) SetAxisLoss(first, second float64) {
	if b.age != 0 || len(b.axes) != 0 || !(first > 0 && second >= 0) || len(b.modes) == 0 {
		panic("invalid axis experiment")
	}
	for _, p := range b.ports {
		if p.group != 0 {
			continue
		}
		s := p.string
		set := func(w *StringWaveguide, loss float64) {
			w.SetLoopLoss(float32(math.Pow(10, -loss/(20*float64(w.f0)))), s.lowpassCoeff)
		}
		set(s, first)
		if second > 0 {
			other := NewStringWaveguide(b.rate, s.f0*1.0003)
			other.dispersionCoeff = s.dispersionCoeff
			set(other, second)
			b.axes = append(b.axes, axisPair{s, other})
		}
	}
}

func reflected(s *StringWaveguide) *float32 {
	i := s.writePos - 1
	if i < 0 {
		i = len(s.delayLine) - 1
	}
	return &s.delayLine[i]
}

type offlineBridge struct{ probe *BridgeProbe }

type bridgePort struct {
	string *StringWaveguide
	weight float64
	group  int
}

type boardMode struct {
	state, pole complex128
	coupling    float64
}

// ObserveBridge monitors three held DWG groups. Positive strength replaces
// the forward body response with a passive shared termination. Zero is the
// unmodified one-way IR control. Room processing always follows the bridge.
func (p *Piano) ObserveBridge(notes [3]int, strength float64) *BridgeProbe {
	b := &BridgeProbe{rate: p.sampleRate}
	bank := p.ringing.bank
	if bank.stringModel != StringModelDWG || !(strength >= 0 && strength <= 1) {
		panic("expected DWG and normalized bridge strength")
	}
	if notes[0] == notes[1] || notes[1] == notes[2] || notes[0] == notes[2] {
		panic("bridge ports must be distinct")
	}
	var norm float64
	for i, n := range notes {
		g := bank.Group(n)
		if g == nil || !g.isActive() {
			panic("bridge probe needs three active notes")
		}
		for j, s := range g.strings {
			w := float64(g.stringGain(j))
			b.ports = append(b.ports, bridgePort{s, w, i})
			norm += w * w
		}
	}
	for i := range b.ports {
		b.ports[i].weight /= math.Sqrt(norm)
	}
	if strength > 0 {
		bank.bridgeCoupling = 0
		p.SetBodyIR([]float32{1})
		// Provisional board modes in Hz, amplitude T60 in seconds.
		for _, m := range [][2]float64{{91, .75}, {149, .64}, {263, .55}, {387, .42}, {529, .39}, {796, .32}, {1054, .24}, {1589, .18}} {
			a := 2 * math.Pi * m[0] / float64(p.sampleRate)
			r := math.Exp(-math.Log(1000) / (m[1] * float64(p.sampleRate)))
			b.modes = append(b.modes, boardMode{pole: complex(r*math.Cos(a), r*math.Sin(a)), coupling: strength * math.Sqrt(48000/float64(p.sampleRate))})
		}
	}
	bank.probe = b
	return b
}

// Scatter the common incident wave u into the board velocity coordinates q.
// For returned wave v, F=u+v, q'=q+kF and u-v=k·(q+q'). The midpoint
// exchange conserves u²+|q|² exactly before modal rotation and damping.
func (b *BridgeProbe) scatter(u float64) float64 {
	var velocity, norm float64
	for i := range b.modes {
		m := &b.modes[i]
		m.state *= m.pole
		velocity += m.coupling * real(m.state)
		norm += m.coupling * m.coupling
	}
	force := 2 * (u - velocity) / (1 + norm)
	for i := range b.modes {
		m := &b.modes[i]
		m.state += complex(m.coupling*force, 0)
	}
	return force - u
}

// The cell just written by StringWaveguide.Process contains this sample's
// reflected wave after propagation losses. Correct it before its next trip.
func (b *BridgeProbe) radiate(x float32) float32 {
	// Rotate the two reflected waves at the bridge. This orthogonal
	// junction transfers energy in either direction without creating it.
	for _, pair := range b.axes {
		pair.transverse.Process()
		a, c := reflected(pair.main), reflected(pair.transverse)
		const angle = .004
		cos, sin := float32(math.Cos(angle)), float32(math.Sin(angle))
		*a, *c = cos*(*a)-sin*(*c), sin*(*a)+cos*(*c)
	}
	var u float64
	for _, p := range b.ports {
		y := float64(*reflected(p.string))
		b.Energy[p.group] += y * y
		u += p.weight * y
	}
	if len(b.modes) == 0 {
		return x
	}
	motion := u - b.scatter(u)
	for _, p := range b.ports {
		*reflected(p.string) -= float32(p.weight * motion)
	}
	b.age++
	t := min(1, float64(b.age)/(.049*float64(b.rate)))
	return x + float32(motion*t*t*t*(4-3*t+14*t*t*(1-t)*(1-t)))
}

func (o *offlineBridge) radiateBridge(x float32) float32 {
	if o.probe == nil {
		return x
	}
	return o.probe.radiate(x)
}
