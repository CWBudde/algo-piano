package keyboard

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/piano"
)

// Match web/study-render.js at 48 kHz. Only prepared strikes reach the mixer.
func addMode(y []float64, hz, loss, x, z float64) {
	w := 2 * math.Pi * hz / 48000
	r := math.Exp(-loss / 48000)
	s, c := math.Sincos(w)
	a, b := 2*r*c, r*r
	next := r * (x*c - z*s)
	if length := math.Ceil(18 * 48000 / loss); length >= 0 && length < float64(len(y)) {
		y = y[:int(length)]
	}
	for i := range y {
		y[i] += x
		x, next = next, a*next-b*x
	}
}
func rise(y []float64, n int) {
	for i := range n {
		t := float64(i+1) / float64(n)
		y[i] *= t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
	}
}

func (r row) electric(y []float64) error {
	if r.Loop != nil {
		p := piano.NewStudyString(r.Key, r.Loop)
		p.NoteOn(r.Key, 80)
		var buf [256]float32
		for i := 0; i < len(y); i += 128 {
			p.ProcessInto(buf[:])
			for j := range min(128, len(y)-i) {
				y[i+j] = float64(buf[2*j])
			}
		}
	} else {
		for _, p := range r.Poles {
			addMode(y, p[0], p[1], p[2], p[3])
		}
		rise(y, 768)
	}
	var sum float64
	for _, v := range y[:9600] {
		sum += v * v
	}
	if !(sum > 0) {
		return fmt.Errorf("silent electric strike")
	}
	scale := math.Sqrt(9600 / sum)
	for i := range y {
		y[i] *= scale
	}
	return nil
}

// MOD2 stores a main pole set, extra decays at shared frequencies and
// sparse inverse MDCT coefficients for the pluck.
func renderModal(y []float64, b []byte) error {
	le := binary.LittleEndian
	bad := fmt.Errorf("invalid MOD2 strike")
	if len(b) < 16 || string(b[:4]) != "MOD2" || int(le.Uint32(b[4:])) != len(y) {
		return bad
	}
	m, d, n := int(le.Uint16(b[8:])), int(le.Uint16(b[10:])), int(le.Uint32(b[12:]))
	if m > 512 || d > 512 || n > 8192 || len(b) != 16+16*m+14*d+4*n {
		return bad
	}
	b = b[16:]
	f := func(i int) float64 { return float64(math.Float32frombits(le.Uint32(b[i*4:]))) }
	for i := range m {
		addMode(y, f(i), f(m+i), f(2*m+i), f(3*m+i))
	}
	dual := b[16*m:]
	q := dual[2*d:]
	g := func(i int) float64 { return float64(math.Float32frombits(le.Uint32(q[4*i:]))) }
	for i := range d {
		j := int(le.Uint16(dual[2*i:]))
		if j >= m {
			return bad
		}
		addMode(y, f(j), g(i), g(d+i), g(2*d+i))
	}
	rise(y, 144)
	const l = 2048
	var window [2 * l]float64
	for i := range window {
		window[i] = math.Sin(math.Pi * (float64(i) + .5) / (2 * l))
	}
	indices := q[12*d:]
	values := indices[n*2:]
	for i := range n {
		index := int(le.Uint16(indices[2*i:]))
		start := (index/l - 1) * l
		w := math.Pi * (float64(index%l) + .5) / l
		h := le.Uint16(values[2*i:])
		e, v := int(h>>10&31), float64(h&1023)
		if e == 31 {
			return bad
		}
		if e == 0 {
			v = math.Ldexp(v, -24)
		} else {
			v = math.Ldexp(1024+v, e-25)
		}
		if h&32768 != 0 {
			v = -v
		}
		gain := v * math.Sqrt(2./l)
		a := 2 * math.Cos(w)
		x, next := gain*math.Cos(w*(l/2+.5)), gain*math.Cos(w*(l/2+1.5))
		for j, weight := range window[:] {
			if k := start + j; k >= 0 && k < len(y) {
				y[k] += weight * x
			}
			x, next = next, a*next-x
		}
	}
	return nil
}
