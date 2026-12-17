package hybrid

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"

	"gonum.org/v1/gonum/dsp/fourier"
)

// Binary16 is used only for the two quadratures of a transient atom.
func half(u uint16) float64 {
	e, m := int(u>>10&31), int(u&1023)
	if e == 31 {
		return math.NaN()
	}
	if e == 0 {
		e = 1
	} else {
		m += 1024
	}
	if u>>15 != 0 {
		m = -m
	}
	return math.Ldexp(float64(m), e-25)
}

func taper(i int) float64 {
	if i < 4800 {
		return 1
	}
	return .5 + .5*math.Cos(math.Pi*float64(i-4800)/(attackSize-4801))
}

// PCG64 XSL-RR, initialized to the fitter's NumPy default_rng(39) state.
// Every strike uses the same phase sequence. Only band powers are stored.
func noisePhases() []complex128 {
	hi, lo := uint64(0xc72b8df6fab56691), uint64(0x85a5617666104546)
	phases := make([]complex128, 49*213)
	for i := range phases {
		const mul = 0x4385df649fccf645
		h, l := bits.Mul64(lo, mul)
		h += hi*mul + lo*0x2360ed051fc65da4
		l, carry := bits.Add64(l, 0x0be154d023e0372d, 0)
		hi, lo = h+0x74b5c586da803a9e+carry, l
		r := bits.RotateLeft64(hi^lo, -int(hi>>58))
		s, c := math.Sincos(2 * math.Pi * float64(r>>11) * 0x1p-53)
		phases[i] = complex(c, s)
	}
	return phases
}

// Expand only the short residual at load time. The tonal component keeps
// running continuously through the attack and beyond it.
func (l *layer) transient(atoms, colors []byte, phases []complex128, signal []float64) error {
	var attack [attackSize]float64
	for len(atoms) > 0 {
		u := binary.LittleEndian.Uint16
		pos, n, k := int(u(atoms)), int(u(atoms[2:])), int(u(atoms[4:]))
		x, y := half(u(atoms[6:])), half(u(atoms[8:]))
		if pos > attackSize || n < 128 || n > 4096 || n&(n-1) != 0 || k >= n || math.IsNaN(x+y) {
			return fmt.Errorf("invalid transient atom")
		}
		for i := max(-pos, -n/2); i < min(n/2, attackSize-pos); i++ {
			s, c := math.Sincos(math.Pi * float64(k*i) / float64(n))
			window := .5 - .5*math.Cos(2*math.Pi*float64(i+n/2+1)/float64(n+1))
			attack[pos+i] += window * (x*c - y*s)
		}
		atoms = atoms[10:]
	}
	for i := range attack {
		attack[i] *= taper(i)
		signal[i] += attack[i]
	}
	// Match the six high-frequency bands using overlapping square-root Hann
	// windows. Preserve measured phase where the tonal model has energy.
	fft := fourier.NewFFT(512)
	var frame, win [512]float64
	var spec [257]complex128
	for i := range win {
		win[i] = math.Sqrt((1 - math.Cos(2*math.Pi*float64(i)/512)) / 4)
	}
	edges := [...]int{44, 64, 85, 106, 128, 180, 257}
	for offset := -256; offset <= attackSize-256; offset += 128 {
		clear(frame[:])
		lo, hi := max(0, -offset), min(512, attackSize-offset)
		for i := lo; i < hi; i++ {
			frame[i] = signal[offset+i] * win[i]
		}
		fft.Coefficients(spec[:], frame[:])
		clear(spec[:44])
		for j, start := range edges[:6] {
			end := edges[j+1]
			var power, target float64
			for _, z := range spec[start:end] {
				power += real(z)*real(z) + imag(z)*imag(z)
			}
			rms := math.Sqrt(power / float64(end-start))
			if colors[j] != 0 {
				target = math.Pow(10, (float64(colors[j])-160)/40)
			}
			gain := min(1.5, target/(rms+1e-15))
			noise := math.Sqrt(max(0, target*target-2.25*rms*rms))
			for k := start; k < end; k++ {
				spec[k] = spec[k]*complex(gain-1, 0) + phases[k-44]*complex(noise, 0)
			}
		}
		colors, phases = colors[6:], phases[213:]
		for k := 0; k < 8; k++ {
			spec[k+44] *= complex(float64(k)/7, 0)
		}
		fft.Sequence(frame[:], spec[:])
		for i := lo; i < hi; i++ {
			attack[offset+i] += frame[i] * win[i] * taper(offset+i) / 512
		}
	}
	for i, v := range attack {
		l.attack[i] = float32(v)
	}
	return nil
}
