package piano

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

// The fitted strings already model their own radiated sound. Resolve the
// much quieter response to other strings separately so it can be heard
// without multiplying the hammer strike or raising the bridge loop gain.
// Parallel damped resonators follow Zambon et al., DAFx 2008.
type fittedReceiver struct {
	partials      [8]receivingPartial
	count         int
	lift, damping float32
}

type receivingPartial struct {
	c, s, weight float32
	x, y         float32
}

func (r *fittedReceiver) tune(v *physicalfit.Note, model StringModel, sr, fundamental float64) {
	for i := range r.partials {
		order := float64(i + 1)
		var hz, loss float64
		if model == StringModelDWG {
			hz = v.Hz[i]
			// Approximate the three loops by their mean attenuation per second.
			w := 2 * math.Pi * hz / 48000
			for _, loop := range v.Loops {
				loss += (loop[1] + .5*loop[0]*math.Log1p(2*loop[2]*(1-math.Cos(w)))) / 3
			}
		} else {
			// Fits include transient and residual poles. Prefer the strongest
			// sustained component close to each harmonic.
			best := 0.
			for _, p := range v.Poles {
				if math.Abs(p.Hz/fundamental-order) > .08 {
					continue
				}
				power := 0.
				for j := range p.X {
					power += p.X[j]*p.X[j] + p.Y[j]*p.Y[j]
				}
				// Compare remaining power after 200 ms.
				score := power * math.Exp(-.4*p.Rate)
				if score > best {
					best, hz, loss = score, p.Hz, p.Rate
				}
			}
		}
		if hz <= 0 || hz > 8000 {
			continue
		}
		// Limit buildup on very slow fitted poles. Very fast attack poles
		// are a poor estimate of the decay of a freely ringing string.
		loss = max(.9, min(loss, 6))
		radius := math.Exp(-loss / sr)
		sin, cos := math.Sincos(2 * math.Pi * hz / sr)
		// Normalize the drive per second and roll off upper partials.
		r.partials[r.count] = receivingPartial{
			c: float32(radius * cos), s: float32(radius * sin),
			weight: float32(1 / (sr * math.Sqrt(order))),
		}
		r.count++
	}
}

func (r *fittedReceiver) clear() {
	for i := range r.partials {
		r.partials[i].x, r.partials[i].y = 0, 0
	}
}

func (r *fittedReceiver) sample(drive float32) float32 {
	var sum float32
	drive *= r.lift
	for i := 0; i < r.count; i++ {
		p := &r.partials[i]
		x, y := p.x, p.y
		p.x = (p.c*x-p.s*y)*r.damping + drive*p.weight
		p.y = (p.s*x + p.c*y) * r.damping
		sum += p.y
	}
	return sum
}

// Retain the receiver through damper contact even if its direct string
// has already gone quiet. Check once per block, outside the audio loop.
func (r *fittedReceiver) ringing() bool {
	active := false
	for i := 0; i < r.count; i++ {
		p := &r.partials[i]
		if p.x*p.x+p.y*p.y > 1e-20 {
			active = true
		} else {
			p.x, p.y = 0, 0
		}
	}
	return active
}

func (sb *StringBank) prepareReceivers() ([]int, float32) {
	if sb.receivers == nil || sb.resonance == nil || !sb.resonance.perNoteFilter || sb.resonance.injectionGain <= 0 {
		return nil, 0
	}
	notes := sb.receiving[:0]
	for n := sb.minNote; n <= sb.maxNote; n++ {
		r := &sb.receivers[n]
		damping := sb.activeGroup(n).damperAmount()
		if !r.ringing() && (damping == 1 || len(sb.activeNotes) == 0) {
			continue
		}
		if r.damping == 0 || r.lift != 1-damping {
			r.lift = 1 - damping
			r.damping = float32(math.Exp(-33 * float64(damping) / float64(sb.sampleRate)))
		}
		notes = append(notes, n)
	}
	// At the fitted default, a 100 ms C4 tap leaves roughly -40 dB
	// relative to the attack on held C3 after a second. Compress the
	// upper end of the gain control for dense pedal chords.
	return notes, .65 * math32sqrt(sb.resonance.injectionGain/.00003)
}
