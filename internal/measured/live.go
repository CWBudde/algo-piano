package measured

import (
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/rhodes"
)

// Live plays a measured bank in bounded stereo blocks. A strike owns its
// modes until it decays, even when the same key is struck under the pedal.
type Live struct {
	dynamics.Response
	bank    *Bank
	rate    int
	attack  float64
	pedal   float64
	voices  [24]liveNote
	scratch [800]float64
}

type oscillator struct{ value, step complex128 }
type liveNote struct {
	modes                  []oscillator
	key, age               int
	held                   bool
	gain, release, damping float64
}

// NewLive allocates all voice storage before the first audio callback.
func NewLive(bank *Bank, rate int) *Live {
	return newLive(bank, rate, .016)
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
	z, err := l.bank.ZoneFor(key)
	if err != nil {
		return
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
	*n = liveNote{key: key, held: true, modes: n.modes[:0], release: z.Release, damping: 1}
	velocity, gain := l.Strike(key, velocity)
	v := float64(min(127, velocity))
	// Estimate the study's first-200-ms normalization on a 4 kHz grid.
	// This avoids synthesizing 9600 extra frames in the note-on callback.
	clear(l.scratch[:])
	l.bank.eachMode(z, key, v, l.rate, func(hz, loss float64, c complex128) {
		step := func(rate float64) complex128 { return cmplx.Rect(math.Exp(-loss/rate), 2*math.Pi*hz/rate) }
		n.modes = append(n.modes, oscillator{c, step(float64(l.rate))})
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
	n.gain = gain * .08 * math.Pow(v/127, 1.5) / math.Sqrt(max(power/800, 1e-12))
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

// Render overwrites interleaved stereo. Advancing one mode across the
// block keeps the complex state in registers for the inner loop.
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
			clear(mix[:size])
			for j := range n.modes {
				o := &n.modes[j]
				c, w := o.value, o.step
				for k := range size {
					mix[k] += real(c)
					c *= w
				}
				o.value = c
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
			if n.gain < 1e-7 || n.age > 40*l.rate {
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
