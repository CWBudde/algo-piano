package measured

import (
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/hybrid"
	"github.com/cwbudde/algo-piano/internal/rhodes"
)

// Live plays a measured bank in bounded stereo blocks. A strike owns its
// modes until it decays, even when the same key is struck under the pedal.
type Live struct {
	dynamics.Response
	bank    *Bank
	single  *hybrid.SingleBank
	wurli   *[128][4]preparedLayer
	rate    int
	attack  float64
	pedal   float64
	voices  [24]liveNote
	scratch [800]float64
}

// The real part of c*w^k satisfies x[k+2] = 2 Re(w) x[k+1] - |w|² x[k].
// Keep two successive samples so the audio loop needs only two multiplies.
type oscillator struct{ x, y, c1, c2 float64 }

func newOscillator(c, w complex128) oscillator {
	return oscillator{real(c), real(c * w), 2 * real(w), real(w)*real(w) + imag(w)*imag(w)}
}

func (o *oscillator) add(mix []float64) {
	x, y, a, b := o.x, o.y, o.c1, o.c2
	for len(mix) >= 2 {
		mix[0] += x
		mix[1] += y
		x = a*y - b*x
		y = a*x - b*y
		mix = mix[2:]
	}
	if len(mix) != 0 {
		mix[0] += x
		x, y = y, a*y-b*x
	}
	o.x, o.y = x, y
}

// Interleave four independent recurrences to hide the dependency between
// successive samples and touch the mix buffer only once per group.
func addModes(modes []oscillator, mix []float64) {
	for len(modes) >= 4 {
		a, b, c, d := modes[0], modes[1], modes[2], modes[3]
		for i := range mix {
			mix[i] += a.x + b.x + c.x + d.x
			a.x, a.y = a.y, a.c1*a.y-a.c2*a.x
			b.x, b.y = b.y, b.c1*b.y-b.c2*b.x
			c.x, c.y = c.y, c.c1*c.y-c.c2*c.x
			d.x, d.y = d.y, d.c1*d.y-d.c2*d.x
		}
		modes[0], modes[1], modes[2], modes[3] = a, b, c, d
		modes = modes[4:]
	}
	for i := range modes {
		modes[i].add(mix)
	}
}

type liveNote struct {
	modes                  []oscillator
	loop                   *hybrid.Voice
	key, age               int
	held                   bool
	gain, release, damping float64
}

// NewLive allocates all voice storage before the first audio callback.
func NewLive(bank *Bank, rate int) *Live {
	return newLive(bank, rate, .016)
}

// NewMarkIIHybrid shares the single-strike Modal velocity curve and damper.
// The hybrid already contains its attack, so it needs no additional rise.
func NewMarkIIHybrid(bank *hybrid.SingleBank, rate int) *Live {
	l := &Live{Response: dynamics.New("rhodes", "modal"), single: bank, rate: rate}
	for i := range l.voices {
		l.voices[i].loop = new(hybrid.Voice)
	}
	return l
}

// NewRhodes applies edits once at voice construction, leaving the measured
// bank and the per-sample oscillator loop independent of the controls.
func NewRhodes(bank *Bank, rate int, raw string) (*Live, error) {
	s, err := rhodes.ParseModal(raw, bank.Bark)
	if err != nil {
		return nil, err
	}
	return NewConfiguredRhodes(bank, rate, s)
}

// NewConfiguredRhodes accepts the native controls without a JSON round trip.
func NewConfiguredRhodes(bank *Bank, rate int, s rhodes.Modal) (*Live, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	b := *bank
	b.Bark = s.Curve
	b.Zones = slices.Clone(bank.Zones)
	gain := math.Pow(10, s.BarkDB/20)
	for i := range b.Zones {
		z := &b.Zones[i]
		z.Release *= s.Release
		z.Poles = slices.Clone(z.Poles[:min(s.Modes, len(z.Poles))])
		fundamental := 440 * math.Exp2(float64(z.Root-69)/12)
		for j := range z.Poles {
			p := &z.Poles[j]
			p.Rate /= s.Decay
			if p.Hz > 1.5*fundamental {
				p.Rate *= s.Treble
				if gain != 1 {
					p.X, p.Y = slices.Clone(p.X), slices.Clone(p.Y)
					p.X[len(p.X)-1] *= gain
					p.Y[len(p.Y)-1] *= gain
				}
			}
		}
	}
	return newLive(&b, rate, .016*s.Attack), nil
}

func newLive(bank *Bank, rate int, attack float64) *Live {
	l := &Live{Response: dynamics.New("rhodes", "modal"), bank: bank, rate: rate, attack: attack}
	count := 0
	for _, z := range bank.Zones {
		count = max(count, len(z.Poles))
	}
	for i := range l.voices {
		l.voices[i].modes = make([]oscillator, 0, count)
	}
	return l
}

// NoteOn starts a new strike, preferring idle or already released voices.
func (l *Live) NoteOn(key, velocity int) {
	if velocity <= 0 {
		l.NoteOff(key)
		return
	}
	if key < 21 || key > 108 {
		return
	}
	var z Zone
	if l.single != nil {
		if l.single[key] == nil {
			return
		}
		z.Release = .36
	} else if l.wurli == nil {
		var err error
		// Use the last zone above the measured range. eachMode tunes it
		// to the requested key, just as it does below the first root.
		zones := l.bank.Zones
		if len(zones) == 0 {
			return
		}
		z, err = l.bank.ZoneFor(min(key, zones[len(zones)-1].High))
		if err != nil {
			return
		}
	}
	n := &l.voices[0]
	for i := range l.voices {
		p := &l.voices[i]
		if p.key == 0 {
			n = p
			break
		}
		if (!p.held && n.held) || p.held == n.held && p.age > n.age {
			n = p
		}
	}
	*n = liveNote{key: key, held: true, loop: n.loop, modes: n.modes[:0], release: z.Release, damping: 1}
	velocity, gain := l.Strike(key, velocity)
	if l.wurli != nil {
		l.startWurlitzer(n, key, min(velocity, 127), gain)
		return
	}
	v := float64(min(127, velocity))
	n.gain = gain * .08 * math.Pow(v/127, 1.5)
	if n.loop != nil {
		n.loop.StartSingle(l.single, key, l.rate, 1)
		return
	}
	// Estimate the study's first-200-ms normalization on a 4 kHz grid.
	// This avoids synthesizing 9600 extra frames in the note-on callback.
	clear(l.scratch[:])
	l.bank.eachMode(z, key, v, l.rate, func(hz, loss float64, c complex128) {
		step := func(rate float64) complex128 { return cmplx.Rect(math.Exp(-loss/rate), 2*math.Pi*hz/rate) }
		n.modes = append(n.modes, newOscillator(c, step(float64(l.rate))))
		w := step(4000)
		for i := range l.scratch {
			l.scratch[i] += real(c)
			c *= w
		}
	})
	var power float64
	riseFrames := 4000 * l.attack
	for i, x := range l.scratch {
		if float64(i+1) < riseFrames {
			x *= rise(float64(i+1) / riseFrames)
		}
		power += x * x
	}
	n.gain /= math.Sqrt(max(power/800, 1e-12))
}

// NoteOff releases every held strike on this key.
func (l *Live) NoteOff(key int) {
	for i := range l.voices {
		n := &l.voices[i]
		if n.key == key && n.held {
			n.held = false
			l.damp(n)
		}
	}
}

func (l *Live) damp(n *liveNote) {
	n.damping = math.Exp(-10 * (1 - l.pedal) / (n.release * float64(l.rate)))
}

// Sustain controls the decay of released notes without restarting their envelopes.
func (l *Live) Sustain(depth float64) {
	l.pedal = max(0, min(1, depth))
	for i := range l.voices {
		n := &l.voices[i]
		if n.key != 0 && !n.held {
			l.damp(n)
		}
	}
}

// Render overwrites interleaved stereo. Oscillators retain their state across blocks.
func (l *Live) Render(out []float32) {
	clear(out)
	riseFrames := float64(l.rate) * l.attack
	for len(out) >= 2 {
		var mix [128]float64
		size := min(len(out)/2, len(mix))
		for i := range l.voices {
			n := &l.voices[i]
			if n.key == 0 {
				continue
			}
			if n.loop != nil {
				for j := range mix[:size] {
					mix[j] = float64(n.loop.Sample())
				}
			} else {
				clear(mix[:size])
				// Retire vanishing tails before subnormal arithmetic can stall a block.
				active := 0
				for j := range n.modes {
					o := &n.modes[j]
					if math.Abs(o.x)+math.Abs(o.y) < 1e-16 {
						continue
					}
					if active != j {
						n.modes[active] = *o
					}
					active++
				}
				n.modes = n.modes[:active]
				addModes(n.modes, mix[:size])
			}
			for k, x := range mix[:size] {
				n.age++
				if float64(n.age) < riseFrames {
					x *= rise(float64(n.age) / riseFrames)
				}
				y := float32(x * n.gain)
				out[2*k] += y
				out[2*k+1] += y
				n.gain *= n.damping
			}
			if (n.loop == nil && len(n.modes) == 0) || n.gain < 1e-7 || n.age > 40*l.rate {
				n.key = 0
			}
		}
		out = out[size*2:]
	}
}

// Reset stops held and sustained notes without discarding oscillator storage.
func (l *Live) Reset() {
	for i := range l.voices {
		l.voices[i].key = 0
	}
	l.pedal = 0
}

// DynamicsResponse exposes the selected voice's live controls to the web player.
func (l *Live) DynamicsResponse() *dynamics.Response { return &l.Response }
