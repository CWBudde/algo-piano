package physical

import "math"

// TransferWindow splits cumulative work into the D7 unison, the
// struck unison, and the remaining unisons. Both axes of a unison
// are grouped before splitting positive and negative work.
type TransferWindow struct {
	MS                               int
	Hammer, CommonStored, CommonLost float64
	Active, D7, Other                PortBalance
}

type PortBalance struct {
	In, Back, LocalLoss, Stored, WireLoss float64
}

func (p *PortBalance) add(work, loss float64) {
	p.In += max(0., work)
	p.Back += max(0., -work)
	p.LocalLoss += loss
}

// The streams keep only raw observations and power-conjugate signals,
// never an extra excitation or return path. D7 must be unstruck.
type TransferProbe struct {
	*ExcitationProbe
	*MobilityProbe
	Windows       []TransferWindow
	PeakJ, PeakMS float64
	Streams       [][]float64 `json:"-"`
	current       TransferWindow
}

func (t *TransferProbe) init(n int) {
	// Raw sum, individual D7 wires by axis, then for each D7 axis:
	// common effort, port flow, incident and outgoing wave.
	t.Streams = make([][]float64, 1+2*n+8)
	for i := range t.Streams {
		t.Streams[i] = make([]float64, rate)
	}
}

func (t *TransferProbe) record(b *sympatheticBridge, i, active, receiver int, work, total float64) {
	n := len(b.keys) / 2
	if t.ExcitationProbe != nil {
		t.ExcitationProbe.record(b, i, active)
	}
	if t.MobilityProbe != nil {
		t.MobilityProbe.record(b, i, receiver)
	}
	t.Streams[0][i] = total
	w := &t.current
	var recv, other, source, rl, ol, sl float64
	for j := range n {
		for a := range 2 {
			k := &b.keys[j+a*n]
			effort := -k.weight * b.osc.effort
			if b.osc.spatial != nil {
				effort = -b.osc.spatial[j+a*n].effort
			}
			flow := k.incident + k.outgoing
			switch j {
			case receiver:
				recv += effort * flow
				rl += k.loadLoss
				count := k.port.count
				for z := range count {
					t.Streams[1+a*count+z][i] = k.raw[z] / float64(count)
				}
				offset := 1 + 2*count + 4*a
				t.Streams[offset][i] = effort
				t.Streams[offset+1][i] = flow
				t.Streams[offset+2][i] = k.incident
				t.Streams[offset+3][i] = k.outgoing
			case active:
				source += effort * flow
				sl += k.loadLoss
			default:
				other += effort * flow
				ol += k.loadLoss
			}
		}
	}
	w.Active.add(source, sl)
	w.D7.add(recv, rl)
	w.Other.add(other, ol)
	stored := w.D7.In - w.D7.Back - w.D7.LocalLoss
	for _, j := range []int{receiver, receiver + n} {
		k := &b.keys[j]
		for z := range k.port.count {
			stored -= k.meter.wires[z].loss
		}
	}
	if stored > t.PeakJ {
		t.PeakJ, t.PeakMS = stored, 1000*float64(i+1)/rate
	}
	if (i+1)%(rate/1000) != 0 {
		return
	}
	ms := (i + 1) / (rate / 1000)
	switch ms {
	case 5, 20, 100, 200, 400, 800, 1000:
	default:
		return
	}
	x := *w
	x.MS, x.Hammer, x.CommonStored, x.CommonLost = ms, work, b.osc.FinalStorage, b.osc.Dissipated
	for j := range b.keys {
		p := &x.Other
		switch j % n {
		case active:
			p = &x.Active
		case receiver:
			p = &x.D7
		}
		s, l := b.keys[j].energy()
		p.Stored += s
		p.WireLoss += l
	}
	x.check()
	t.Windows = append(t.Windows, x)
}

func (w TransferWindow) check() {
	var common float64
	for i, p := range []PortBalance{w.Active, w.D7, w.Other} {
		input := p.In - p.Back
		common -= input
		if i == 0 {
			input += w.Hammer
		}
		if !(math.Abs(input-p.LocalLoss-p.WireLoss-p.Stored) < 1e-10) {
			panic("port work imbalance")
		}
	}
	if !(math.Abs(common-w.CommonStored-w.CommonLost) < 1e-10) {
		panic("bridge work imbalance")
	}
}

// Restore the joint unison calibration from training rows alone.
// Observe all velocities under each fixed set of mechanics.
func traceBridgeEnergy(keys []fittedKey, board board3, held int, panel []keyMechanics, receiver int, cfg Refinement) {
	seed := cfg.PolarSeed[98]
	for _, k := range cfg.PolarSeed {
		if k.Axis != seed.Axis || k.Tensions != seed.Tensions || k.Direction != seed.Direction {
			panic("inconsistent energy seed")
		}
	}
	model := restoreTensions(restoreJoint(keys, panel, cfg.PolarSeed), receiver, seed.Tensions)
	for i, k := range keys {
		if i == receiver {
			continue
		}
		for _, v := range []int{32, 80, 127} {
			for j, name := range []string{"modal", "dwg"} {
				a, r := seed.Axis, model.bridge
				a.DirectionProbe = &seed.Direction
				t := &TransferProbe{}
				p := observedStrike(model.panel, i, receiver, v, j == 1, 0, &r, &a, t)
				p.Key, p.Held, p.Solver = k.Key, held, name
				p.Total, p.Receiver = board.apply(p.Total), board.apply(p.Receiver)
				p.BridgeFitProbe = &BridgeFitProbe{TensionProbe: wireSettings(model.panel[receiver]), Stage: 5,
					ShiftCents: model.settings[i].cents, DampingScale: model.settings[i].scale, StringHz: model.panel[i].s.hz}
				cfg.TraceSympathetic(p)
			}
		}
	}
}
