// Package fitteddwg implements the budgeted fitted waveguide prediction baseline.
// It never loads an instrument bank. Three strings share estimated pitch, stretch
// and decay trends, with fixed small detuning and decay offsets instead of CMA.
// Each training strike fits 72 force coefficients through the actual study engine.
package fitteddwg

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/piano"
	"gonum.org/v1/gonum/dsp/fourier"
)

const rate = 48000

func rms(x []float64) float64 {
	var e float64
	for _, a := range x {
		e += a * a
	}
	return math.Sqrt(e / float64(len(x)))
}

// Joint harmonic comb search over the first second, with sub-cent refinement.
// Estimate loss from the drop in broadband RMS across the first 0.6 seconds.
func estimate(key int, train [][]float64) physicalfit.Note {
	const n = 65536
	fft := fourier.NewFFT(n)
	x := make([]float64, n)
	spectrum := make([]float64, n/2+1)
	for _, y := range train {
		gain := 1 / rms(y[:9600])
		for i, a := range y[:rate] {
			x[i] = gain * a * math.Sin(math.Pi*float64(i)/rate)
		}
		for i, z := range fft.Coefficients(nil, x) {
			spectrum[i] += cmplx.Abs(z)
		}
	}
	nominal := 440 * math.Exp2(float64(key-69)/12)
	f, b, best := nominal, .0002, -1.
	peak := func(hz float64) float64 {
		j := hz * n / rate
		i := int(j)
		if i+1 >= len(spectrum) {
			return 0
		}
		return spectrum[i] + (j-float64(i))*(spectrum[i+1]-spectrum[i])
	}
	for cents := -60.; cents <= 60; cents += .25 {
		pitch := nominal * math.Exp2(cents/1200)
		for k := 0; k <= 90; k++ {
			stretch := .00001 * math.Exp2(float64(k)/9)
			score := 0.
			for h := 1.; h <= 12; h++ {
				hz := pitch * h * math.Sqrt(1+stretch*(h*h-1))
				score += math.Sqrt(peak(hz))
			}
			if score > best {
				best, f, b = score, pitch, stretch
			}
		}
	}
	note := physicalfit.Note{Dispersive: true}
	for i := range note.Hz {
		h := float64(i + 1)
		note.Hz[i] = f * h * math.Sqrt(1+b*(h*h-1))
	}
	var loss float64
	for _, y := range train {
		loss += math.Log(rms(y[2400:9600])/max(1e-20, rms(y[21600:28800]))) / .4
	}
	loss = min(12., max(.35, loss/3))
	for i, offset := range []float64{-1, 0, 1} {
		freq := f * math.Exp2(offset*1.1/1200)
		note.Loops[i] = [4]float64{freq, loss * (1 + .45*offset), min(.18, 0.12*math.Pow(200/f, 2)), b}
	}
	return note
}

// Populate every slot with the same force vector so that the study renderer
// can use the actual MIDI velocity for the hammer pulse on irregular grids.
func render(key, v int, n physicalfit.Note, a [72]float64, size int) []float64 {
	for i := range n.Force {
		n.Force[i] = a
	}
	p := piano.NewStudyString(key, &n)
	p.NoteOn(key, v)
	y := make([]float64, size)
	var buf [256]float32
	for i := 0; i < size; i += 128 {
		p.ProcessInto(buf[:])
		for j := range min(128, size-i) {
			y[i+j] = float64(buf[2*j])
		}
	}
	return y
}

const frames = 24576

// Use non-overlapping Hann frames and retain bins within 2.5 bins of
// each partial. Give the onset extra weight.
func bins(x []float64, n physicalfit.Note) []complex128 {
	const size = 2048
	fft := fourier.NewFFT(size)
	var frame [size]float64
	var idx []int
	for j := 0; j < size/4; j++ {
		for _, hz := range n.Hz {
			if math.Abs(hz*size/rate-float64(j)) < 2.5 {
				idx = append(idx, j)
				break
			}
		}
	}
	var out []complex128
	for i := 0; i < frames; i += size {
		for j := range frame {
			frame[j] = x[i+j] * (1 - math.Cos(2*math.Pi*float64(j)/size)) / size
		}
		z := fft.Coefficients(nil, frame[:])
		for _, j := range idx {
			a := z[j]
			if i == 0 {
				a *= 2
			}
			out = append(out, a)
		}
	}
	return out
}

type coeff = [72]float64

// Adapted from scripts/steinway-physical/dwg/main.go.in. Solve the
// regularized normal equations with twelve phase projection steps.
func amplitudes(cols [][]complex128, t []complex128) coeff {
	// Alternating projections in the weighted STFT magnitude objective.
	// Factor the regularized Gram matrix once and reuse across phase updates.
	var g [72]coeff
	w := make([]float64, len(t))
	for i, z := range t {
		w[i] = 1 / (.007 + cmplx.Abs(z))
	}
	for j, c := range cols {
		for k := 0; k <= j; k++ {
			var sum float64
			for i, z := range c {
				q := cols[k][i]
				sum += w[i] * (real(z)*real(q) + imag(z)*imag(q))
			}
			g[j][k] = sum
		}
		g[j][j] += .012
		for k := 0; k <= j; k++ {
			v := g[j][k]
			for u := 0; u < k; u++ {
				v -= g[j][u] * g[k][u]
			}
			if k == j {
				g[j][k] = math.Sqrt(v)
			} else {
				g[j][k] = v / g[k][k]
			}
		}
	}
	y := make([]complex128, len(t))
	best := math.Inf(1)
	var winner coeff
	{
		var x coeff
		for range 13 {
			clear(y)
			for k, c := range cols {
				a := complex(x[k], 0)
				for i, z := range c {
					y[i] += a * z
				}
			}
			cost := 0.
			for i, z := range y {
				r := cmplx.Abs(t[i])
				a := cmplx.Abs(z)
				cost += w[i] * (a - r) * (a - r)
				if a < 1e-10 {
					y[i] = t[i] * complex(w[i], 0)
				} else {
					y[i] = z * complex(w[i]*r/a, 0)
				}
			}
			for _, u := range x {
				cost += .012 * u * u
			}
			if cost < best {
				best = cost
				winner = x
			}
			var b coeff
			for k, c := range cols {
				var v float64
				for i, z := range c {
					q := y[i]
					v += real(z)*real(q) + imag(z)*imag(q)
				}
				for j := 0; j < k; j++ {
					v -= g[k][j] * b[j]
				}
				b[k] = v / g[k][k]
			}
			for k := 71; k >= 0; k-- {
				v := b[k]
				for j := k + 1; j < 72; j++ {
					v -= g[j][k] * x[j]
				}
				x[k] = v / g[k][k]
			}
		}
	}
	return winner
}

func blend(a, b coeff, t float64) (out coeff) {
	for h := range 12 {
		var z complex128
		for s := range 3 {
			j := 24*s + 2*h
			z += complex(a[j], -a[j+1]) * complex(b[j], b[j+1])
		}
		theta := cmplx.Phase(z)
		for s := range 3 {
			j := 24*s + 2*h
			c := complex(a[j], a[j+1])*cmplx.Rect(1-t, t*theta) + complex(b[j], b[j+1])*cmplx.Rect(t, (t-1)*theta)
			out[j], out[j+1] = real(c), imag(c)
		}
	}
	return
}

// Fit predicts one second of mono audio at 48 kHz. Each of three sorted
// training velocities supplies two seconds of audio. The caller calibrates
// absolute loudness. Clamp timbre and hammer pulse at the outermost examples.
func Fit(key int, velocities []int, train [][]float64, target int) ([]float64, error) {
	if key < 21 || key > 108 || len(train) != 3 || len(velocities) != 3 || target < 1 || target > 127 {
		return nil, fmt.Errorf("invalid DWG fold")
	}
	for i, v := range velocities {
		if v < 1 || v > 127 || i > 0 && v <= velocities[i-1] || len(train[i]) != 2*rate || !(rms(train[i][:9600]) > 0) {
			return nil, fmt.Errorf("invalid training strike %d", i)
		}
	}
	n := estimate(key, train)
	var forces [3]coeff
	for i, v := range velocities {
		cols := make([][]complex128, 72)
		for j := range cols {
			var probe coeff
			probe[j] = 1
			cols[j] = bins(render(key, v, n, probe, frames), n)
		}
		ref := bins(train[i], n)
		level := rms(train[i][:9600])
		for j := range ref {
			ref[j] /= complex(level, 0)
		}
		a := amplitudes(cols, ref)
		gain := rms(render(key, v, n, a, 9600))
		if !(gain > 0) || math.IsInf(gain, 0) {
			return nil, fmt.Errorf("failed to fit DWG strike at %d", v)
		}
		for j := range a {
			forces[i][j] = .08 * a[j] / gain
		}
	}
	v := max(velocities[0], min(velocities[2], target))
	j := 0
	if v > velocities[1] {
		j = 1
	}
	t := float64(v-velocities[j]) / float64(velocities[j+1]-velocities[j])
	return render(key, v, n, blend(forces[j], forces[j+1], t), rate), nil
}
