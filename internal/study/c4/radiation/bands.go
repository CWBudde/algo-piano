//go:build offline

package radiation

import "math"

// Nine parallel constant-Q resonators color a dry feed. The lowest four
// follow the struck key. The upper five describe a fixed radiation path.
// A zero curve gives a bit-identical bypass.
const bands = 9

type curve struct {
	Q  float64
	DB [3][bands]float64
}
type resonator struct {
	b, a1, a2, z1, z2 float64
}

func (r *resonator) tick(x float64) float64 {
	y := x*r.b + r.z1
	r.z1 = r.z2 - r.a1*y
	r.z2 = -r.b*x - r.a2*y
	return y
}

type bank struct {
	filters     [2][bands]resonator
	gain, delta [bands]float64
}

func (c curve) start(note int) bank {
	var b bank
	f0 := 440 * math.Exp2(float64(note-69)/12)
	for i, f := range [bands]float64{f0, f0 * 2, f0 * 3, f0 * 4, 1600, 3200, 6400, 12000, 18000} {
		if f >= .47*rate {
			continue
		}
		s, co := math.Sincos(2 * math.Pi * f / rate)
		a := s / (2 * c.Q)
		r := resonator{b: a / (1 + a), a1: -2 * co / (1 + a), a2: (1 - a) / (1 + a)}
		b.filters[0][i], b.filters[1][i] = r, r
	}
	return b
}

func (b *bank) ramp(c curve, frame int) {
	j, n := 0, rate/8
	switch frame {
	case 0:
	case rate / 8:
		j, n = 1, rate*7/2-rate/8
	case rate * 7 / 2:
		j, n = 2, 1
	default:
		return
	}
	for i := range bands {
		b.gain[i] = math.Pow(10, c.DB[j][i]/20) - 1
		next := math.Pow(10, c.DB[min(2, j+1)][i]/20) - 1
		b.delta[i] = (next - b.gain[i]) / float64(n)
	}
}

func (b *bank) tick(ch int, x float64) float64 {
	y := x
	for i := range bands {
		y += b.gain[i] * b.filters[ch][i].tick(x)
		if ch == 1 {
			b.gain[i] += b.delta[i]
		}
	}
	return y
}
