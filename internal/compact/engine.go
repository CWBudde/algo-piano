// Package compact plays fitted modal voices on web and native keyboards.
package compact

import (
	_ "embed"
	"encoding/json"
	"math"
	"math/cmplx"
	"strconv"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/modalnoise"
)

const (
	MinNote = 48
	MaxNote = 83
	count   = 12
)

//go:embed c4.json
var data []byte

type mode struct {
	Hz       float64
	Index    []int
	Controls [][2]float32
}

type voice struct {
	Rate, Hop, Samples, Note int
	Modes                    []mode
	Noise                    [][]float32
	Knots                    []int
	Seed                     uint64
	Gain, Scale, Correlation float64
	residual, onset          []float64
}

// Synthesize the seed once outside audio processing. The short second
// buffer isolates the low-frequency strike for independent gain control.
var fitted = sync.OnceValue(func() *voice { return prepare(nil) })

func prepare(seed *uint64) *voice {
	var v voice
	if err := json.Unmarshal(data, &v); err != nil {
		panic(err)
	}
	if seed != nil {
		v.Seed = *seed
	}
	v.residual = make([]float64, v.Samples+1)
	if err := modalnoise.Add(v.residual[:v.Samples], v.Knots, v.Noise, v.Gain, v.Seed); err != nil {
		panic(err)
	}
	v.onset = make([]float64, v.Rate/5+1)
	for _, row := range v.Noise {
		for b := range row {
			if (float64(b)+.5)*float64(v.Rate)/float64(2*len(row)) >= 2000 {
				row[b] = 1e-30
			}
		}
	}
	if err := modalnoise.Add(v.onset, v.Knots, v.Noise, v.Gain, v.Seed); err != nil {
		panic(err)
	}
	for i := range v.onset {
		v.onset[i] *= min(1., max(0., (.18-float64(i)/float64(v.Rate))/.1))
	}
	v.Noise = nil
	return &v
}

type oscillator struct {
	phase, step complex128
	segment     int
	gain        float64
}
type strike struct {
	note            int
	released        bool
	position, level float64
	osc             []oscillator
	v               *voice
	target          []float64
	scale           float64
}

type Engine struct {
	dynamics.Response
	seedOverride                                bool
	first                                       int
	v                                           *voice
	rate                                        float64
	keys                                        []strike
	bank                                        [][3]voice
	synth                                       *modalnoise.Synth
	streams                                     []stream
	full, low                                   [size]float64
	sustain, release, decay, tuning, brightness float64
	noise, onset                                float64
	partials                                    int
	gains                                       []float64
	oscillators                                 []oscillator
	targets                                     []float64
}

func New(rate int) *Engine {
	return newEngine(rate, MinNote, MaxNote)
}

func newEngine(rate, first, last int) *Engine {
	n := 2 * (last - first + 1)
	e := &Engine{first: first, keys: make([]strike, n), streams: make([]stream, n), v: fitted(), rate: float64(rate), release: 220, decay: 1, noise: 1, onset: 1, partials: count}
	e.reserve(count)
	return e
}

// Allocate per-key oscillator storage at selection time, never at note-on.
func (e *Engine) reserve(n int) {
	if n <= len(e.gains) {
		return
	}
	if e.partials == len(e.gains) {
		e.partials = n
	}
	for len(e.gains) < n {
		e.gains = append(e.gains, 1)
	}
	e.oscillators = make([]oscillator, n*len(e.keys))
	e.targets = make([]float64, n*len(e.keys))
}

func (e *Engine) Reset() { clear(e.keys[:]) }

func (e *Engine) Sustain(amount float64) { e.sustain = min(1., max(0., amount)) }

func (e *Engine) NoteOn(note, velocity int) {
	if note < e.first || note >= e.first+len(e.keys)/2 || velocity <= 0 {
		return
	}
	i := 2 * (note - e.first)
	velocity = min(127, velocity)
	if e.bank == nil {
		e.start(i, note, e.v, float64(velocity)/127, 1)
		return
	}
	velocity, gain := e.Strike(note, velocity)
	row := &e.bank[note-e.first]
	k, a, b := layers(row, velocity)
	// References to the same decoded strike share modes, timing and noise seed.
	// Mix their gains once, keeping the louder layer's damper cutoff.
	left, right := &row[k], &row[k+1]
	if a > 0 && b > 0 && len(left.Modes) > 0 && len(right.Modes) > 0 && &left.Modes[0] == &right.Modes[0] {
		level := max(a, b)
		e.start(i, note, left, level, gain*(a*left.Scale+b*right.Scale)/level)
		e.keys[i+1] = strike{}
		return
	}
	e.start(i, note, &row[k], a, gain*row[k].Scale)
	e.start(i+1, note, &row[k+1], b, gain*row[k+1].Scale)
}

func (e *Engine) start(i, note int, v *voice, level, scale float64) {
	s := &e.keys[i]
	*s = strike{}
	if level == 0 {
		return
	}
	lo := i * len(e.gains)
	hi := lo + len(v.Modes)
	*s = strike{note: note, v: v, level: level, scale: scale, osc: e.oscillators[lo:hi], target: e.targets[lo:hi]}
	clear(s.osc)
	if e.bank != nil {
		seed := v.Seed
		if e.seedOverride {
			seed = e.v.Seed
		}
		e.streams[i].reset(seed)
	}
	e.tune(s)
	for j := range s.osc {
		s.osc[j].phase = 1
		s.osc[j].gain = s.target[j]
	}
}

func (e *Engine) NoteOff(note int) {
	if note >= e.first && note < e.first+len(e.keys)/2 {
		i := 2 * (note - e.first)
		e.keys[i].released = true
		e.keys[i+1].released = true
	}
}

func (e *Engine) tune(s *strike) {
	ratio := math.Exp2((float64(s.note-s.v.Note) + e.tuning/100) / 12)
	for i, m := range s.v.Modes {
		s.osc[i].step = cmplx.Rect(1, 2*math.Pi*m.Hz*ratio/e.rate)
		s.target[i] = 0
		if i < e.partials && m.Hz*ratio < e.rate/2 {
			oct := math.Log2(m.Hz / s.v.Modes[0].Hz)
			s.target[i] = e.gains[i] * math.Pow(10, min(18., e.brightness*oct)/20)
		}
	}
}

func (e *Engine) update() {
	for i := range e.keys {
		if e.keys[i].note != 0 {
			if e.bank == nil {
				e.keys[i].v = e.v
			}
			e.tune(&e.keys[i])
		}
	}
}

// Set changes live performance controls. Release is the time to -60 dB
// with full damper contact. Decay scales time after the first 80 ms.
func (e *Engine) Set(name string, value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	switch name {
	case "tuning":
		e.tuning = max(-100., min(100., value))
	case "partials":
		e.partials = int(max(1., min(float64(len(e.gains)), value)))
	case "brightness":
		e.brightness = max(-12., min(12., value))
	case "seed":
		if value < 0 || value > 4294967295 || math.Trunc(value) != value {
			return false
		}
		e.seedOverride = true
		seed := uint64(value)
		if seed != e.v.Seed {
			if seed == fitted().Seed {
				e.v = fitted()
			} else {
				e.v = prepare(&seed)
			}
		}
	case "noise":
		e.noise = max(0., min(2., value))
	case "onset":
		e.onset = max(0., min(2., value))
	case "decay":
		e.decay = max(.5, min(2., value))
	case "release":
		e.release = max(20., min(2000., value))
	default:
		suffix, ok := strings.CutPrefix(name, "partial")
		n, err := strconv.Atoi(suffix)
		if !ok || err != nil || n < 1 || n > len(e.gains) {
			return false
		}
		e.gains[n-1] = max(0., min(2., value))
	}
	e.update()
	return true
}

func sample(x []float64, t float64) float64 {
	i := int(t)
	if i+1 >= len(x) {
		return 0
	}
	return x[i] + (x[i+1]-x[i])*(t-float64(i))
}

// Render clears and fills interleaved stereo. Each carrier advances at
// the played pitch while its complex amplitude follows the original clock.
func (e *Engine) Render(out []float32) {
	clear(out)
	damper := math.Exp(-math.Log(1000) * (1 - e.sustain) * 1000 / (e.rate * e.release))
	for i := range e.keys {
		s := &e.keys[i]
		if s.note == 0 {
			continue
		}
		v := s.v
		for offset := 0; offset+1 < len(out); {
			var buf [128]float64
			n := min(len(buf), (len(out)-offset)/2)
			dt := float64(v.Rate) / e.rate
			attack := float64(v.Rate) * .08
			if s.position < attack {
				n = min(n, int(math.Ceil((attack-s.position)/dt)))
			} else {
				dt /= e.decay
			}
			n = min(n, int(math.Ceil((float64(v.Samples)-s.position)/dt)))
			if n <= 0 || s.level < 1e-5 {
				s.note = 0
				break
			}
			for j, m := range v.Modes {
				s.osc[j].add(buf[:n], m, s.position, dt, v.Hop, s.target[j])
			}
			if e.bank != nil {
				e.streams[i].fill(e, v, int(s.position+float64(n-1)*dt)+1)
			}
			for j, y := range buf[:n] {
				t := s.position + float64(j)*dt
				if e.bank != nil {
					y += e.noise * e.streams[i].sample(t, e.onset, float64(v.Rate))
				} else {
					y += e.noise * (sample(v.residual, t) + (e.onset-1)*sample(v.onset, t))
				}
				fade := min(1., (float64(v.Samples)-t)/(.01*float64(v.Rate)))
				out[offset] += float32(y * s.level * s.scale * fade)
				out[offset+1] = out[offset]
				if s.released {
					s.level *= damper
				}
				offset += 2
			}
			s.position += float64(n) * dt
		}
	}
}

func (o *oscillator) add(dst []float64, m mode, t, dt float64, hop int, target float64) {
	z := o.phase
	gain := o.gain
	dg := (target - gain) / float64(len(dst))
	for len(dst) > 0 {
		for o.segment+2 < len(m.Index) && t >= float64(m.Index[o.segment+1]*hop) {
			o.segment++
		}
		k := o.segment
		left, right := float64(m.Index[k]*hop), float64(m.Index[k+1]*hop)
		a, b := m.Controls[k], m.Controls[k+1]
		u := complex(float64(a[0]), float64(a[1]))
		slope := (complex(float64(b[0]), float64(b[1])) - u) / complex(right-left, 0)
		u += slope * complex(t-left, 0)
		du := slope * complex(dt, 0)
		n := min(len(dst), max(1, int(math.Ceil((right-t)/dt))))
		for i := range n {
			dst[i] += (real(z)*real(u) - imag(z)*imag(u)) * gain
			z *= o.step
			u += du
			gain += dg
		}
		dst = dst[n:]
		t += dt * float64(n)
	}
	o.phase = z
	o.gain = target
}
