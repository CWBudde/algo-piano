// Package hybrid streams measured spectral feedback and residual modes.
package hybrid

import "math"

const (
	Rate        = 48000
	attackSize  = 6144
	quantum     = 64
	maxBins     = 48
	corrections = 32
)

type Pole struct{ Hz, Loss, X, Y float64 }
type bin struct {
	start, step complex128
	basis       []complex64
}
type mode struct{ a, b, x, next float64 }
type layer struct {
	poles  []Pole
	delay  int
	bins   []bin
	modes  [corrections]mode
	attack [attackSize]float32
	scale  float64
}

func modeStart(p Pole, z complex128) (float64, float64) {
	s, c := math.Sincos(2 * math.Pi * p.Hz / Rate)
	return real(z), math.Exp(-p.Loss/Rate) * (real(z)*c - imag(z)*s)
}

// The two overlapping Hann windows always carry consecutive states z and
// z*step. Fold the second window into the basis once. The only feedback
// update left at run time is a complex multiply per bin per round trip.
func (l *layer) prepare(p []Pole, count int) {
	l.poles = p
	l.bins = make([]bin, count)
	table := make([]complex64, count*l.delay)
	for j, v := range p {
		w := 2 * math.Pi * v.Hz / Rate
		if j >= count {
			r := math.Exp(-v.Loss / Rate)
			x, next := modeStart(v, complex(v.X, v.Y))
			l.modes[j-count] = mode{2 * r * math.Cos(w), r * r, x, next}
			continue
		}
		d := float64(l.delay)
		s, c := math.Sincos(w * d)
		step := complex(c, s) * complex(math.Exp(-v.Loss*d/Rate), 0)
		k := math.Round(4 * d * v.Hz / Rate)
		b := &l.bins[j]
		b.start, b.step, b.basis = complex(v.X, v.Y), step, table[:l.delay]
		table = table[l.delay:]
		s, c = math.Sincos(-math.Pi * k / 2)
		shifted := step * complex(c, s)
		for i := range b.basis {
			t := math.Pi * float64(i) / d
			weight := .5 - .5*math.Cos(t)
			s, c = math.Sincos(t * k / 2)
			b.basis[i] = complex64(complex(c, s) * (complex(1-weight, 0) + complex(weight, 0)*shifted))
		}
	}
}

type stream struct {
	l                *layer
	bins             [maxBins]complex128
	modes            [corrections]mode
	pos, phase       int
	gain, attackGain float64
}

func (s *stream) start(l *layer, gain float64) {
	s.l, s.gain, s.pos, s.phase = l, gain, 0, 0
	s.attackGain = 1
	s.modes = l.modes
	for i, b := range l.bins {
		s.bins[i] = b.start
	}
}

func (s *stream) add(dst []float64) {
	l := s.l
	var y [quantum]float64
	out := y[:len(dst)]
	for offset := 0; offset < len(out); {
		n := min(l.delay-s.phase, len(out)-offset)
		part := out[offset : offset+n]
		for j, b := range l.bins {
			z := s.bins[j]
			basis := b.basis[s.phase : s.phase+n]
			for i, v := range basis {
				part[i] += real(z)*float64(real(v)) - imag(z)*float64(imag(v))
			}
			if s.phase+n == l.delay {
				s.bins[j] = z * b.step
			}
		}
		s.phase += n
		if s.phase == l.delay {
			s.phase = 0
		}
		offset += n
	}
	for j := range s.modes {
		m := &s.modes[j]
		x, next := m.x, m.next
		for i := range out {
			out[i] += x
			x, next = next, m.a*next-m.b*x
		}
		m.x, m.next = x, next
	}
	if s.pos < attackSize {
		for i, v := range l.attack[s.pos:min(attackSize, s.pos+len(out))] {
			out[i] += s.attackGain * float64(v)
		}
	}
	for i, v := range out {
		dst[i] += s.gain * v
	}
	s.pos += len(out)
}

// Voice keeps a bounded lookahead at the bank rate. Separate streams
// preserve the velocity layers' distinct frequencies and delay lengths.
type Voice struct {
	tail       sustain
	layers     [2]stream
	blend      *blend
	mid        [2]float64
	buf        [quantum]float64
	pos        int
	history    [4]float64
	frac, step float64
}

func (v *Voice) Start(k *Key, velocity, rate int, gain float64) {
	velocity = max(1, min(127, velocity))
	j, t := 0, max(0., float64(velocity-32)/48)
	if velocity > 80 {
		j, t = 1, float64(velocity-80)/47
	}
	levels := [3]float64{.26, .55, 1}
	a, b := (1-t)*levels[j], t*levels[j+1]
	gain *= 3000. / 32768 * min(1., float64(velocity)/32)
	v.tail.start(&k.blends[j], b/(a+b), gain*(a+b))
	v.blend = nil
	if a == 0 || b == 0 || k.blends[j].linear {
		if a*b != 0 {
			gain *= (a + b) / k.blends[j].rms([4]float64{a, 0, 0, b})
		}
		v.layers[0].start(&k.layers[j], a*gain*k.layers[j].scale)
		v.layers[1].start(&k.layers[j+1], b*gain*k.layers[j+1].scale)
	} else {
		v.blend = &k.blends[j]
		w := weights(b / (a + b))
		gain *= (a + b) / v.blend.rms(w)
		for i := range v.layers {
			l := &k.layers[j+i]
			v.layers[i].start(l, gain*l.scale)
			v.layers[i].interpolate(i, v.blend, w)
		}
		v.mid = [2]float64{w[1] * gain, w[2] * gain}
	}
	v.prime(rate)
}

func (v *Voice) prime(rate int) {
	v.pos, v.frac, v.step = quantum, 0, float64(Rate)/float64(rate)
	if rate != Rate {
		x := v.next()
		v.history = [4]float64{x, x, v.next(), v.next()}
	}
}

func (v *Voice) next() float64 {
	if v.pos == quantum {
		clear(v.buf[:])
		if v.tail.groups == nil || v.tail.pos < fadeEnd {
			for i := range v.layers {
				if v.layers[i].gain != 0 {
					v.layers[i].add(v.buf[:])
				}
			}
			if offset := v.layers[0].pos - quantum; v.blend != nil && offset < attackSize {
				for i := range v.buf {
					v.buf[i] += v.mid[0]*float64(v.blend.middle[0].attack[offset+i]) + v.mid[1]*float64(v.blend.middle[1].attack[offset+i])
				}
			}
		}
		if v.tail.groups != nil {
			v.tail.mix(&v.buf)
		}
		v.pos = 0
	}
	x := v.buf[v.pos]
	v.pos++
	return x
}

func (v *Voice) Sample() float32 {
	if v.step == 1 {
		return float32(v.next())
	}
	a, b, c, d := v.history[0], v.history[1], v.history[2], v.history[3]
	t := v.frac
	y := b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
	v.frac += v.step
	for v.frac >= 1 {
		v.history = [4]float64{v.history[1], v.history[2], v.history[3], v.next()}
		v.frac--
	}
	return float32(y)
}
