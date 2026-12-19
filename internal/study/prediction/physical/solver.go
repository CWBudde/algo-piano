package physical

// render uses SI displacement and velocity. Effective masses and launch
// speed are fixed hypotheses, not measurements of the Meta instrument.
func (s stringFit) render(v, frames int, wave bool) []float64 {
	return group{s: s}.render(v, frames, wave)
}

type mode struct{ x, v, c, s, r, read, drive float64 }

// One round trip from the hammer to a fixed end and back.
type segment struct {
	buf       []float64
	index     int
	a, memory float64
}

func delay(d float64) *segment {
	d = max(1., d)
	whole := int(d)
	fraction := d - float64(whole)
	return &segment{buf: make([]float64, whole), a: (1 - fraction) / (1 + fraction)}
}
func (l *segment) push(x float64) {
	y := l.a*x + l.memory
	l.memory = x - l.a*y
	l.buf[l.index] = y
	l.index = (l.index + 1) % len(l.buf)
}
