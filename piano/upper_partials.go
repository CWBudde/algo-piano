package piano

import "math"

// upperPartials represents the weak, slowly decaying polarization of the
// struck string above 3 kHz. These modes radiate independently of the bridge
// feedback path. The main polarization loses these harmonics very quickly
// through the waveguide loop filter or omits them at low modal budgets.
type upperPartials struct {
	modes                   [6]upperMode
	n                       int
	release                 float32
	running                 bool
	rng                     uint32
	diffuse, scatter, decay float32
	low, pole               float32
}

type upperMode struct {
	state, pole complex64
	gain        float32
}

func newUpperPartials(rate, note int) upperPartials {
	var u upperPartials
	sr := float64(rate)
	f0 := float64(midiNoteToFreq(note))
	u.release = float32(math.Exp(-30 / sr))
	u.rng = uint32(note)*2654435761 + 1
	u.scatter = float32(1.0 / sr)
	u.decay = float32(math.Exp(-0.45 / sr))
	u.pole = float32(math.Exp(-2 * math.Pi * 4500 / sr))
	// Sample the series sparsely in the bass. Never repeat an order or
	// fold an out-of-band partial back into the audible range.
	first := max(2, int(math.Ceil(3000/f0)))
	step := max(1, int(math.Round(500/f0)))
	for i := range u.modes {
		f := float64(first+i*step) * f0
		if f >= 0.45*sr || f > 12000 {
			break
		}
		s, c := math.Sincos(2 * math.Pi * f / sr)
		// About 20 dB/s around 4 kHz, with progressively shorter
		// lifetimes higher in the series.
		r := math.Exp(-(1.85 + f/6000) / sr)
		u.modes[i] = upperMode{
			pole: complex(float32(c*r), float32(s*r)),
			gain: float32(0.0019 * math.Pow(3500/f, 3)), //nolint:staticcheck // Keep the existing floating-point evaluation for baseline audio.
		}
		u.n++
	}
	return u
}

func (u *upperPartials) strike(force float32) {
	if force == 0 {
		return
	}
	for i := range u.n {
		m := &u.modes[i]
		m.state += complex(force*m.gain, 0)
	}
	u.diffuse += float32(math.Abs(float64(force))) * u.scatter
	u.running = true
}

func (u *upperPartials) sample(damper float32) float32 {
	d := 1 - damper*(1-u.release)
	var sum float32
	for i := range u.n {
		m := &u.modes[i]
		z := m.state * m.pole * complex(d, 0)
		// The diffuse tail can outlive a pitched mode by many seconds.
		if real(z)*real(z)+imag(z)*imag(z) < 1e-30 {
			z = 0
		}
		m.state = z
		sum += imag(z)
	}
	// Approximate the unresolved dense modes above the explicit series
	// with a diffuse tail. Only a hammer strike supplies energy, and
	// the damper removes it along with the pitched modes.
	u.diffuse *= d * u.decay
	noise := float32(int32(xorshift32(&u.rng))) / (1 << 31)
	high := noise - u.low
	u.low += (1 - u.pole) * high
	sum += u.diffuse * high
	if u.diffuse < 1e-12 {
		u.stop()
	}
	return sum
}

func (u *upperPartials) stop() {
	for i := range u.n {
		u.modes[i].state = 0
	}
	u.diffuse = 0
	u.low = 0
	u.running = false
}
