package coupling

import (
	"math"
	"math/bits"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Support is the body with every other unison attached, as one unison sees
// it. All wires of a unison share an endpoint, so a single impulse response
// describes the rest of the instrument for any strings on that key. It
// changes only with the body and the other keys.
type Support struct {
	key     physical.CampaignKey
	mass    float64
	reply   []float64            // increment of the endpoint velocity per unit push
	spectra map[int][]complex128 // of the first n samples, by n
}

const (
	supportSamples = 48000
	supportBlock   = 32 // sum shorter lags directly
)

// NewSupport records the response of the instrument without the source.
func NewSupport(keys []physical.CampaignKey, source int, modes []Mode, shape [][]float64, loss float64, mass []float64) *Support {
	var wires []Wire
	var other []physical.CampaignKey
	for i, k := range keys {
		if i == source {
			continue
		}
		group := Wires(k, shape[i])
		for j := range group {
			group[j].Mass = mass[i] / float64(len(group))
			for l := range group[j].Partials {
				group[j].Partials[l].Loss += loss
			}
		}
		wires, other = append(wires, group...), append(other, k)
	}
	s := newSystem(48000, wires, modes, true)
	if s.ports == nil {
		panic("support needs separate endpoints")
	}
	off := 0
	for _, k := range other {
		s.connectLoad(k, off, wireCount(k.Key))
		off += wireCount(k.Key)
	}
	p := &Support{key: keys[source], mass: mass[source], reply: make([]float64, supportSamples), spectra: map[int][]complex128{}}
	f, v := make([]float64, len(s.wires)), make([]float64, len(s.wires))
	s.push = shape[source]
	for t := range p.reply {
		s.predict(f)
		s.push = nil
		for j, x := range shape[source] {
			p.reply[t] += x * s.body[j].dv
		}
		s.advance(v)
	}
	for n := 2 * supportBlock; n < 2*supportSamples; n *= 2 {
		x := make([]float64, n)
		copy(x, p.reply)
		z := make([]complex128, n/2+1)
		if err := supportPlan(n).Forward(z, x); err != nil {
			panic(err)
		}
		p.spectra[n] = z
	}
	return p
}

func supportPlan(n int) *algofft.PlanReal[float64, complex128] {
	p, err := algofft.NewPlanReal64(n)
	if err != nil {
		panic(err)
	}
	return p
}

// supportConv accumulates the reply to all earlier pushes. When t is reached,
// the 2^k pushes before it act on the 2^k samples after it, where 2^k is the
// largest power of two dividing t. This covers every pair of samples once.
type supportConv struct {
	p     *Support
	plans map[int]*algofft.PlanReal[float64, complex128]
	push  []float64
	past  []float64
	x     []float64
	z     []complex128
}

func (p *Support) conv() *supportConv {
	c := &supportConv{p: p, plans: map[int]*algofft.PlanReal[float64, complex128]{}, push: make([]float64, supportSamples), past: make([]float64, supportSamples)}
	size := 0
	for n := range p.spectra {
		c.plans[n] = supportPlan(n)
		size = max(size, n)
	}
	c.x, c.z = make([]float64, size), make([]complex128, size/2+1)
	return c
}

func (c *supportConv) close() {
	for _, p := range c.plans {
		p.Close()
	}
}

func (c *supportConv) reset() {
	clear(c.push)
	clear(c.past)
}

func (c *supportConv) at(t int) float64 {
	if b := 1 << bits.TrailingZeros(uint(t)); t > 0 && b >= supportBlock {
		n := 2 * b
		x, z := c.x[:n], c.z[:n/2+1]
		copy(x, c.push[t-b:t])
		clear(x[b:])
		if err := c.plans[n].Forward(z, x); err != nil {
			panic(err)
		}
		for i, h := range c.p.spectra[n] {
			z[i] *= h
		}
		if err := c.plans[n].Inverse(x, z); err != nil {
			panic(err)
		}
		for i := range min(b, supportSamples-t) {
			c.past[t+i] += x[b+i]
		}
	}
	sum := c.past[t]
	for l := 1; l <= t%supportBlock; l++ {
		sum += c.p.reply[l] * c.push[t-l]
	}
	return sum
}

// NewKernel gives the response of the complete instrument with these strings
// on the source key. It solves the same equations as WireLoss.NewKernel.
func (p *Support) NewKernel(key physical.CampaignKey, wire WireLoss) *Kernel {
	if key.Key != p.key.Key {
		panic("wrong support")
	}
	k := &Kernel{key: key}
	conv := p.conv()
	defer conv.close()
	for j := range wireCount(key.Key) {
		conv.reset()
		s, _, count := wire.panel([]physical.CampaignKey{key}, 0, nil, [][]float64{nil}, 0, true, []float64{p.mass})
		k.h = s.h
		s.connectLoad(key, 0, count)
		var port endpoint
		var load, x float64
		for i := range s.wires {
			s.wires[i].port = &port
			load += s.wires[i].load
		}
		f, v := make([]float64, count), make([]float64, count)
		f[j] = 1
		r := make([]float64, supportSamples)
		k.velocity[j] = make([][3]float64, 1152)
		for t := range r {
			var drive float64
			for i := range s.wires {
				drive += s.wires[i].drive(s.h, f[i], x+s.h*port.v)
			}
			// The increment is past + reply*push and push = drive - load*increment.
			past := conv.at(t)
			push := (drive - load*past) / (1 + load*p.reply[0])
			conv.push[t] = push
			port.dv = past + p.reply[0]*push
			s.advance(v)
			f[j] = 0
			x += 2 * s.h * (port.v + port.dv)
			port.v += 2 * port.dv
			if t < len(k.velocity[j]) {
				copy(k.velocity[j][t][:], v)
			}
			for i := range s.wires {
				z := &s.wires[i]
				slope := x
				for n := range z.modes {
					slope -= math.Pi * float64((n+1)*(1-2*(n%2))) * z.modes[n].x
				}
				r[t] -= z.stiffness * slope
			}
		}
		k.Reaction = append(k.Reaction, r)
	}
	return k
}
