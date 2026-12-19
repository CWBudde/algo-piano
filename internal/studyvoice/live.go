// Package studyvoice plays worker-synthesized strikes through the web demo's
// shared tone and output stages. Only the current fitted bank is retained.
package studyvoice

import (
	"math"
	"sort"
	"strings"

	"github.com/cwbudde/algo-piano/dynamics"
)

type Strike struct {
	Key, Velocity int
	Samples       []float32
}

type Bank struct {
	Sound, Model string
	Strikes      []Strike
	Actions      [128][]float32
}

type layer struct {
	data            []float32
	step, pos, gain float64
}

func (l *layer) sample() float64 {
	i := int(l.pos)
	if i+1 >= len(l.data) {
		return 0
	}
	t := l.pos - float64(i)
	l.pos += l.step
	return (float64(l.data[i])*(1-t) + float64(l.data[i+1])*t) * l.gain
}

type voice struct {
	key         int
	held        bool
	a, b        layer
	gain, decay float64
	age         int
}

type pair struct {
	a, b   layer
	lo, hi int
	corr   float64
}

type Live struct {
	response    dynamics.Response
	bank        *Bank
	rate        float64
	harp        bool
	pedal       float64
	first, last int
	keys        [128][]pair
	voices      [48]voice
	keyGain     [128]float64 // A long hold can outlast the synthesized strike.
}

func (l *Live) DynamicsResponse() *dynamics.Response { return &l.response }

func (b *Bank) NewLive(rate int) *Live {
	return b.newLive(rate, 48, 83)
}

// NewNative extends the nearest fitted strike in each velocity layer
// across the piano keyboard. Web players keep their original range.
func (b *Bank) NewNative(rate int) *Live {
	return b.newLive(rate, 21, 108)
}

func (b *Bank) newLive(rate, first, last int) *Live {
	// All three electric fits share the EP203W calibration (v/127)^1.05.
	l := &Live{first: first, last: last, bank: b, rate: float64(rate), harp: strings.HasPrefix(b.Sound, "harpsi-"), response: dynamics.New("wurlitzer", "modal")}
	layers := map[int][]Strike{}
	var vs []int
	for _, s := range b.Strikes {
		if layers[s.Velocity] == nil {
			vs = append(vs, s.Velocity)
		}
		layers[s.Velocity] = append(layers[s.Velocity], s)
	}
	sort.Ints(vs)
	for key := first; key <= last; key++ {
		var prev layer
		for i, v := range vs {
			roots := layers[v]
			best := roots[0]
			for _, s := range roots[1:] {
				if math.Abs(float64(key-s.Key)) < math.Abs(float64(key-best.Key)) {
					best = s
				}
			}
			next := layer{data: best.Samples, step: 48000 / l.rate * math.Exp2(float64(key-best.Key)/12), gain: 1}
			if i == 0 {
				prev = next
			}
			a, b := prev, next
			var aa, ab, bb float64
			n := int(.2 * l.rate)
			for range n {
				x, y := a.sample(), b.sample()
				aa += x * x
				ab += x * y
				bb += y * y
			}
			a.pos, b.pos = 0, 0
			a.gain = math.Sqrt(float64(n) / max(1e-12, aa))
			b.gain = math.Copysign(math.Sqrt(float64(n)/max(1e-12, bb)), ab)
			if i > 0 || len(vs) == 1 {
				l.keys[key] = append(l.keys[key], pair{a, b, vs[max(0, i-1)], v, math.Abs(ab) / math.Sqrt(max(1e-12, aa*bb))})
			}
			prev = next
		}
	}
	return l
}

func (l *Live) alloc() *voice {
	best := &l.voices[0]
	for i := range l.voices {
		p := &l.voices[i]
		if p.key == 0 {
			return p
		}
		if !p.held && best.held || p.held == best.held && p.age > best.age {
			best = p
		}
	}
	return best
}

func (l *Live) NoteOn(key, v int) {
	if key < l.first || key > l.last || v <= 0 {
		return
	}
	gain := .045
	if !l.harp {
		var factor float64
		v, factor = l.response.Strike(key, min(v, 127))
		gain = .08 * math.Pow(float64(v)/127, 1.05) * factor
	}
	l.Hold(key, gain)
	pairs := l.keys[key]
	for _, p := range pairs {
		if v > p.hi && p.hi != pairs[len(pairs)-1].hi {
			continue
		}
		t := float64(max(0, min(v, p.hi)-p.lo)) / float64(max(1, p.hi-p.lo))
		p.a.gain *= 1 - t
		p.b.gain *= t
		if t == 0 {
			p.b = layer{}
		} else if t == 1 {
			p.a = layer{}
		}
		*l.alloc() = voice{key: key, held: true, a: p.a, b: p.b, gain: gain / math.Sqrt(1-2*t*(1-t)*(1-p.corr)), decay: 1}
		return
	}
}

// Hold retains key-up amplitude even if the strike ends first.
func (l *Live) Hold(key int, gain float64) {
	if key >= l.first && key <= l.last {
		l.keyGain[key] = gain
	}
}

func (l *Live) action(index int, gain float64) {
	step := 48000 / l.rate
	decay := 1.0
	// Slots 0 and 1 are unpitched pedal sounds. Key releases are fitted
	// from C3 to B5 and follow the played pitch beyond both endpoints.
	if index > 1 {
		root := max(48, min(index, 83))
		if index != root {
			ratio := math.Exp2(float64(index-root) / 12)
			step *= ratio
			if ratio < 1 {
				// Slowing the C3 action stretches its tail. Compensate in
				// proportion to the slowdown, using each stop's C3 decay.
				var dbPerSecond float64
				switch l.bank.Sound {
				case "harpsi-italian-stop1":
					dbPerSecond = 48
				case "harpsi-english-normal":
					dbPerSecond = 90
				case "harpsi-english-lute":
					dbPerSecond = 72
				}
				if dbPerSecond > 0 {
					decay = math.Exp(-dbPerSecond * math.Ln10 / 20 * (1 - ratio) / l.rate)
				}
			}
			index = root
		}
	}
	if data := l.bank.Actions[index]; len(data) > 0 {
		*l.alloc() = voice{key: -1, a: layer{data: data, step: step, gain: 1}, gain: gain, decay: decay}
	}
}

func (l *Live) damping() float64 {
	if l.harp {
		return math.Exp(-48000 / (750 * l.rate))
	}
	return math.Exp(-48000 * (1 - l.pedal) / (1750 * l.rate))
}

func (l *Live) NoteOff(key int) {
	if key < l.first || key > l.last {
		return
	}
	gain := l.keyGain[key]
	l.keyGain[key] = 0
	for i := range l.voices {
		p := &l.voices[i]
		if p.key == key && p.held {
			p.held = false
			p.decay = l.damping()
		}
	}
	if gain > 0 {
		l.action(key, gain)
	}
}

func (l *Live) Sustain(depth float64) {
	if l.harp || l.bank.Sound == "pianet" {
		return
	}
	depth = max(0, min(1, depth))
	if depth >= .5 && l.pedal < .5 {
		l.action(1, .08)
	}
	if depth < .5 && l.pedal >= .5 {
		l.action(0, .08)
	}
	l.pedal = depth
	for i := range l.voices {
		p := &l.voices[i]
		if p.key > 0 && !p.held {
			p.decay = l.damping()
		}
	}
}

func (l *Live) Render(out []float32) {
	clear(out)
	l.Mix(out)
}

// Mix adds active voices to interleaved stereo, including independent actions.
func (l *Live) Mix(out []float32) {
	for j := range l.voices {
		p := &l.voices[j]
		if p.key == 0 {
			continue
		}
		for i := 0; i+1 < len(out); i += 2 {
			x := float32((p.a.sample() + p.b.sample()) * p.gain)
			out[i] += x
			out[i+1] += x
			p.gain *= p.decay
			p.age++
			if p.gain < 1e-8 || int(p.a.pos)+1 >= len(p.a.data) && int(p.b.pos)+1 >= len(p.b.data) {
				p.key = 0
				break
			}
		}
	}
}

// Reset silences active strikes and releases without rebuilding the bank.
func (l *Live) Reset() { clear(l.voices[:]); clear(l.keyGain[:]); l.pedal = 0 }
