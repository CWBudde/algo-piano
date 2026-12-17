package hybrid

import (
	"math"
	"math/cmplx"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

const (
	fadeStart = Rate / 5
	fadeEnd   = fadeStart + Rate/10
	hop       = 2 * quantum
	maxPoles  = 2 * (maxBins + corrections)
)

type component struct {
	side        int
	start, step complex128
}

type group struct {
	parts   []component
	phase   [4]complex128
	carrier [hop]complex64
	advance complex128
}

// Group neighboring unison poles before interpolating. Each layer retains
// its own beating. Only the envelope and phase increments cross layers.
func prepareGroups(fft *fourier.FFT, f0 float64, lo, hi []Pole, signals [4][]float64) []group {
	// Center the Hann probe on the handoff so FFT phases refer to fadeStart.
	var spectra [4][]complex128
	for i, x := range signals {
		buf := make([]float64, phaseFFT)
		const radius = Rate / 20
		for j := -radius; j < radius; j++ {
			buf[(phaseFFT+j)%phaseFFT] = x[fadeStart+j] * (1 + math.Cos(math.Pi*float64(j)/radius))
		}
		spectra[i] = fft.Coefficients(nil, buf)
	}
	type entry struct {
		Pole
		side int
	}
	var entries []entry
	for side, poles := range [][]Pole{lo, hi} {
		for _, p := range poles {
			if math.Hypot(p.X, p.Y)*math.Exp(-p.Loss*.2) > 1e-7 {
				entries = append(entries, entry{p, side})
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Hz < entries[j].Hz })
	var out []group
	for len(entries) > 0 {
		n := 1
		for n < len(entries) && entries[n].Hz-entries[n-1].Hz <= min(16, .35*f0) && entries[n].Hz-entries[0].Hz <= 32 {
			n++
		}
		fc := (entries[0].Hz + entries[n-1].Hz) / 2
		g := group{}
		for i := range g.phase {
			g.phase[i] = spectra[i][int(math.Round(fc*phaseFFT/Rate))]
		}
		w := 2 * math.Pi * fc / Rate
		for j := range g.carrier {
			g.carrier[j] = complex64(cmplx.Rect(1, w*float64(j)))
		}
		g.advance = cmplx.Rect(1, w*hop)
		for _, p := range entries[:n] {
			start := complex(p.X, p.Y) * cmplx.Rect(math.Exp(-p.Loss*.2), 2*math.Pi*p.Hz*.2)
			step := cmplx.Rect(math.Exp(-p.Loss*hop/Rate), 2*math.Pi*(p.Hz-fc)*hop/Rate)
			g.parts = append(g.parts, component{p.side, start, step})
		}
		out = append(out, g)
		entries = entries[n:]
	}
	return out
}

type trajectory struct {
	last     [2]complex128
	rotation complex128
	value    complex128
}

type sustain struct {
	groups  []group
	states  [maxPoles]trajectory
	poles   [maxPoles]complex128
	buf     [hop]float64
	u, gain float64
	pos     int
}

func (s *sustain) start(b *blend, u, gain float64) {
	s.groups = b.groups
	if s.groups == nil {
		return
	}
	s.u, s.gain, s.pos = u, gain, 0
	w := weights(u)
	if b.linear {
		w = [4]float64{1 - u, 0, 0, u}
	}
	k := 0
	for i, g := range s.groups {
		var z complex128
		for j, v := range w {
			z += complex(v, 0) * g.phase[j]
		}
		t := &s.states[i]
		*t = trajectory{rotation: cmplx.Rect(1, cmplx.Phase(z))}
		for _, p := range g.parts {
			s.poles[k] = p.start
			t.last[p.side] += p.start
			k++
		}
		t.value = t.rotation * complex(s.magnitude(t.last), 0)
	}
}

func (s *sustain) magnitude(a [2]complex128) float64 {
	return s.gain * ((1-s.u)*cmplx.Abs(a[0]) + s.u*cmplx.Abs(a[1]))
}

// Advance slow complex envelopes at the hop rate. A shared carrier per
// group converts their linear interpolation back to audio samples.
func (s *sustain) render() {
	clear(s.buf[:])
	k := 0
	for i := range s.groups {
		g := &s.groups[i]
		t := &s.states[i]
		var next [2]complex128
		for _, p := range g.parts {
			s.poles[k] *= p.step
			next[p.side] += s.poles[k]
			k++
		}
		mag := s.magnitude(next)
		if mag < 1e-12 && cmplx.Abs(t.value) < 1e-12 {
			t.last = next
			continue
		}
		angle := (1-s.u)*cmplx.Phase(next[0]*cmplx.Conj(t.last[0])) + s.u*cmplx.Phase(next[1]*cmplx.Conj(t.last[1]))
		t.last = next
		r := t.rotation * cmplx.Rect(1, angle)
		end := r * complex(mag, 0)
		z := t.value
		delta := (end - z) / hop
		for j, c := range &g.carrier {
			s.buf[j] += real(z)*float64(real(c)) - imag(z)*float64(imag(c))
			z += delta
		}
		t.rotation = r * g.advance
		t.value = end * g.advance
	}
}

func (s *sustain) mix(dst *[quantum]float64) {
	defer func() { s.pos += quantum }()
	if s.pos < fadeStart {
		return
	}
	offset := (s.pos - fadeStart) % hop
	if offset == 0 {
		s.render()
	}
	if s.pos >= fadeEnd {
		copy(dst[:], s.buf[offset:])
		return
	}
	for i, x := range dst {
		w := .5 - .5*math.Cos(math.Pi*float64(s.pos+i-fadeStart)/(fadeEnd-fadeStart))
		dst[i] = x + w*(s.buf[offset+i]-x)
	}
}
