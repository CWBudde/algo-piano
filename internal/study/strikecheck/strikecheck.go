// Package strikecheck diagnoses existing Meta Upright comparison clips.
package strikecheck

import (
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	rate        = 48000
	fundamental = 261.625565
)

type (
	bands  [7]float64
	report struct{ delta, ref, before, after bands }
)

// Difference of squares divided by the sum of norms gives additive
// contributions to the original (unsquared) frame distance change.
func compare(r, a, b [][]float64) report {
	var p report
	for i, x := range r {
		u, v := kit.Sub(a[i], x), kit.Sub(b[i], x)
		denom := max(1, kit.Norm(x)) * (kit.Norm(u) + kit.Norm(v))
		for k, y := range x {
			h := int(math.Round(float64(k) * rate / 4096 / fundamental))
			if h > 6 {
				h = 0
			}
			if denom > 0 {
				p.delta[h] += (v[k]*v[k] - u[k]*u[k]) / denom / float64(len(r))
			}
			p.ref[h] += y * y
			p.before[h] += a[i][k] * a[i][k]
			p.after[h] += b[i][k] * b[i][k]
		}
	}
	return p
}

// Complex partial amplitude every 50 ms, centers at 200..1900 ms.
func track(x []float64, hz float64) []complex128 {
	var z []complex128
	w := kit.Hann(rate / 5)
	for start := rate / 10; start+len(w) <= len(x); start += rate / 20 {
		var s complex128
		for i, g := range w {
			s += cmplx.Rect(x[start+i]*g, -2*math.Pi*hz*float64(start+i)/rate)
		}
		z = append(z, s)
	}
	return z
}

type pole struct{ hz, loss float64 }

func power(x complex128) float64 { return real(x * cmplx.Conj(x)) }

// Solve z[n+4] = u*z[n] + v*z[n+2] by complex least squares.
// Roots are relative to the demodulation frequency.
func pair(z []complex128) (pole, pole, bool) {
	var aa, bb float64
	var ab, ac, bc complex128
	for i, c := range z[4:] {
		a, b := z[i], z[i+2]
		aa += power(a)
		bb += power(b)
		ab += cmplx.Conj(a) * b
		ac += cmplx.Conj(a) * c
		bc += cmplx.Conj(b) * c
	}
	det := aa*bb - power(ab)
	if det <= 1e-5*aa*bb {
		return pole{}, pole{}, false
	}
	u := (complex(bb, 0)*ac - ab*bc) / complex(det, 0)
	v := (complex(aa, 0)*bc - cmplx.Conj(ab)*ac) / complex(det, 0)
	root := cmplx.Sqrt(v*v + 4*u)
	decode := func(x complex128) pole { return pole{cmplx.Phase(x) * 5 / math.Pi, -200 * math.Log10(cmplx.Abs(x))} }
	a, b := decode((v-root)/2), decode((v+root)/2)
	if a.hz > b.hz {
		a, b = b, a
	}
	return a, b, a.loss > 0 && b.loss > 0 && a.loss < 50 && b.loss < 50 && b.hz-a.hz >= .6 && b.hz-a.hz <= 5
}

func stablePair(z []complex128) (pole, pole, bool) {
	a, b, ok := pair(z)
	for _, part := range [][]complex128{z[:len(z)-6], z[6:]} {
		c, d, valid := pair(part)
		ok = ok && valid && math.Abs(a.hz-c.hz) < .12 && math.Abs(b.hz-d.hz) < .12 && math.Abs(a.loss-c.loss) < 3 && math.Abs(b.loss-d.loss) < 3
	}
	return a, b, ok
}

func read(dir string, key, v int, name string) []float64 {
	x := kit.ReadPCM(filepath.Join(dir, fmt.Sprintf("%d-%d-%s.wav", key, v, name)))
	kit.Assert(len(x) == 2*rate && kit.RMS(x[:9600]) > 0, "invalid clip")
	return kit.Scaled(x, 1/kit.RMS(x[:9600]))
}

// Steps are the commands of the study.
var Steps = map[string]func(args []string){"compare": compareClips}

func compareClips(args []string) {
	kit.Args(args, 1, 1, "strikecheck compare LISTEN_DIR")
	dir := args[0]
	for _, v := range []int{32, 56, 80, 127} {
		spectra := func(name string) [][]float64 { return globalfit.FrameSpectra(read(dir, 60, v, name)[:rate]) }
		r := spectra("source")
		for _, model := range []string{"modal", "dwg"} {
			a, b := spectra("bridge-"+model), spectra("board-"+model)
			for _, span := range [][2]int{{0, len(r)}, {0, 2}, {2, 5}, {5, 12}, {12, len(r)}} {
				i, j := span[0], span[1]
				p := compare(r[i:j], a[i:j], b[i:j])
				fmt.Printf("C4 %d %s frames [%d,%d) delta %.5f bands %.5f\n", v, model, i, j, kit.Mean(p.delta[:])*7, p.delta)
				if i == 5 || i == 12 {
					for h := 1; h <= 6; h++ {
						fmt.Printf(" H%d %+.2f -> %+.2f dB", h, kit.DB10(p.before[h]/p.ref[h]), kit.DB10(p.after[h]/p.ref[h]))
					}
					fmt.Println()
				}
			}
		}
	}
	for _, key := range []int{33, 39, 40, 60, 70, 88} {
		for _, v := range []int{32, 56, 80, 127} {
			for _, name := range []string{"source", "hammer-modal", "hammer-dwg"} {
				x := read(dir, key, v, name)
				for h := 1; h <= 4; h++ {
					hz := 440 * math.Exp2(float64(key-69)/12) * float64(h)
					z := track(x, hz)
					if key == 60 && v == 80 {
						loss, ripple := decay(z[:17])
						fmt.Printf("track %s H%d %.2f dB/s %.2f dB ripple\n", name, h, loss, ripple)
					}
					a, b, ok := stablePair(z)
					if ok {
						fmt.Printf("pair %d %d %s H%d %.3f %.3f Hz split %.3f Hz losses %.2f %.2f dB/s\n", key, v, name, h, hz+a.hz, hz+b.hz, b.hz-a.hz, a.loss, b.loss)
					}
				}
			}
		}
	}
}

// Fit a line to the log amplitude. Ripple is the residual RMS.
func decay(z []complex128) (float64, float64) {
	var xy, xx, yy, sum float64
	for i, v := range z {
		x := (float64(i) - float64(len(z)-1)/2) / 20
		y := kit.DB20(cmplx.Abs(v))
		xy += x * y
		xx += x * x
		yy += y * y
		sum += y
	}
	n := float64(len(z))
	return -xy / xx, math.Sqrt(max(0, (yy-xy*xy/xx-sum*sum/n)/n))
}
