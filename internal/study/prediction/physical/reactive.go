package physical

import "math"

// ReactiveProbe describes a shared bridge with an optional second mode. Mass is in kg, Frequency
// in Hz, Q and shape coefficients dimensionless. Energy is in joules. Trial zero
// is the unchanged disconnected control.
type ReactiveProbe struct {
	Shape                                                 SpatialProbe `json:"-"`
	Second                                                bridgeMode   `json:"-"`
	SecondLoss, SecondStorage                             float64      `json:"-"`
	Trial                                                 int
	Mass, Frequency, Q                                    float64
	Sent, Returned, PeakStorage, FinalStorage, Dissipated float64
}

func reactiveGrid() []ReactiveProbe {
	grid := []ReactiveProbe{{}}
	for _, hz := range []float64{1800, 2200, 2400, 2600, 3000} {
		for _, mass := range []float64{.04, .16, .64, 2.56} {
			for _, q := range []float64{12, 120, 600} {
				grid = append(grid, ReactiveProbe{Trial: len(grid), Frequency: hz, Mass: mass, Q: q})
			}
		}
	}
	return grid
}

type bridgeMode struct{ Mass, Frequency, Q float64 }

// Energy-normalized velocity and displacement. Each independent
// oscillator stores p²+q² joules. Only the port reaction is shared.
type bridgeOscillator struct {
	p, q, t, d, g, denom float64
}

func (b *sympatheticBridge) oscillator(m bridgeMode) bridgeOscillator {
	if !(m.Mass > 0 && m.Mass < math.Inf(1) && m.Frequency > 0 && m.Frequency < rate/2 && m.Q > 0) {
		panic("invalid reactive bridge")
	}
	const f0 = 2400
	z0 := 2 * f0 * group{s: stringFit{hz: f0}}.wireGroupMass()
	var o bridgeOscillator
	o.g = math.Sqrt(2 * z0 * f0 * b.norm2 / (m.Mass * rate))
	o.t = 2 * math.Tan(math.Pi*m.Frequency/rate)
	o.d = o.t / m.Q
	o.denom = 2 + o.d + .5*o.t*o.t
	return o
}

func (o *bridgeOscillator) advance(mid float64) (loss, stored float64) {
	o.p = 2*mid - o.p
	o.q += o.t * mid
	return 2 * o.d * mid * mid, o.p*o.p + o.q*o.q
}

type reactivePort struct {
	*ReactiveProbe
	bridgeOscillator
	second             *bridgeOscillator
	spatial            []portCoupling
	cross, det, effort float64
}

func (b *sympatheticBridge) connect(r *ReactiveProbe) {
	o := &reactivePort{ReactiveProbe: r, bridgeOscillator: b.oscillator(bridgeMode{r.Mass, r.Frequency, r.Q})}
	if r.Second != (bridgeMode{}) {
		second := b.oscillator(r.Second)
		o.second = &second
	}
	if r.Shape != (SpatialProbe{}) {
		if o.second == nil {
			panic("spatial bridge requires two modes")
		}
		o.spatial = b.spatialWeights(r.Shape, o.g, o.second.g)
	}
	for i := range b.keys {
		k := &b.keys[i]
		a := k.port.port.a
		k.mid = 1 + .5*k.localMix()*(a-1)
		if o.spatial != nil {
			c := o.spatial[i]
			o.denom += .5 * c.first * c.first * k.mid
			o.second.denom += .5 * c.second * c.second * k.mid
			o.cross += .5 * c.first * c.second * k.mid
			continue
		}
		o.denom += .5 * o.g * o.g * k.weight * k.weight * k.mid
		if z := o.second; z != nil {
			z.denom += .5 * z.g * z.g * k.weight * k.weight * k.mid
			o.cross += .5 * o.g * z.g * k.weight * k.weight * k.mid
		}
	}
	if z := o.second; z != nil {
		o.det = o.denom*z.denom - o.cross*o.cross
		if !(o.det > 0 && o.det < math.Inf(1)) {
			panic("singular bridge midpoint")
		}
	}
	b.osc = o
}

// Each port adds mid/2 times the outer product of its two couplings
// to the midpoint matrix. Use the same couplings for drive and reaction.
// Keep the original factored arithmetic for the uniform controls.
func (o *reactivePort) scatter(keys []sympatheticKey) float64 {
	var drive, drive2 float64
	for i := range keys {
		k := &keys[i]
		port := &k.port.port
		u := k.mid*k.incident - .5*k.localMix()*port.b*port.z
		if o.spatial != nil {
			drive += o.spatial[i].first * u
			drive2 += o.spatial[i].second * u
		} else {
			drive += k.weight * u
		}
	}
	if o.spatial == nil {
		if o.second != nil {
			drive2 = o.second.g * drive
		}
		drive *= o.g
	}
	rhs := 2*o.p - o.t*o.q + drive
	var mid, secondMid, secondLoss float64
	if z := o.second; z != nil {
		rhs2 := 2*z.p - z.t*z.q + drive2
		mid = (z.denom*rhs - o.cross*rhs2) / o.det
		secondMid = (o.denom*rhs2 - o.cross*rhs) / o.det
		secondLoss, o.SecondStorage = z.advance(secondMid)
		o.SecondLoss += secondLoss
		if o.spatial == nil {
			o.effort = o.g*mid + z.g*secondMid
		}
	} else {
		mid = rhs / o.denom
		o.effort = o.g * mid
	}
	damping, storage := o.advance(mid)
	damping += secondLoss
	loss := damping
	var exchange float64
	for i := range keys {
		k := &keys[i]
		// Preserve the single-mode multiplication order for archived controls.
		half := .5 * k.weight * o.g * mid
		if o.spatial != nil {
			c := &o.spatial[i]
			c.effort = c.first*mid + c.second*secondMid
			half = .5 * c.effort
		} else if o.second != nil {
			half = .5 * k.weight * o.effort
		}
		k.outgoing = k.incident - half
		k.loadLoss = k.local()
		loss += k.loadLoss
		k.outgoing -= half
		exchange += 2 * half * (k.incident + k.outgoing)
	}
	o.Sent += max(exchange, 0)
	o.Returned += max(-exchange, 0)
	o.Dissipated += damping
	o.FinalStorage = storage + o.SecondStorage
	o.PeakStorage = max(o.PeakStorage, o.FinalStorage)
	return loss
}
