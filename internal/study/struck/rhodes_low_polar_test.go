package struck

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One sample of the demodulated fundamental every 100 ms. Training
// centers 0.4...3.2 s, prediction centers 3.4...5.9 s. Hann windows
// (160 ms) on opposite sides of the split do not overlap.
const polarN = 29

func polarH1(x []float64, k int) []complex128 {
	if len(x) < 4*sr {
		return nil
	}
	hz := gapPitch(x, k)
	w := kit.Hann(2 * phaseHalf)
	step := cmplx.Rect(1, -turn*hz/sr)
	var a []complex128
	for i := 4; i <= 59; i++ {
		start := i*(sr/10) - phaseHalf
		if start+len(w) > len(x) {
			break
		}
		z := cmplx.Rect(1, -turn*hz*float64(start)/sr)
		var v complex128
		for j, y := range w {
			v += complex(y*x[start+j], 0) * z
			z *= step
		}
		a = append(a, v*complex(4/float64(len(w)-1), 0))
	}
	return a
}

func polarPower(c complex128) float64 { return real(c)*real(c) + imag(c)*imag(c) }

type polarModel struct {
	a, b, u, v  complex128
	hz, d, cost float64
}

// Positive delta splits frequencies (Hz), negative separates decay
// rates (/s) at equal frequency, zero uses one pole. Estimate complex
// amplitudes by linear least squares given a common shift and loss.
func polarFit(x []complex128, delta float64) polarModel {
	best := polarModel{cost: math.Inf(1)}
	try := func(hz, d float64) {
		if d < 0 || d > 3 || math.Abs(hz) > 2 || hz+max(0., delta) > 2 {
			return
		}
		u := cmplx.Rect(math.Exp(-d/10), turn*hz/10)
		v := u * cmplx.Rect(math.Exp(min(0., delta)/10), turn*max(delta, 0.)/10)
		p, q := complex(1., 0), complex(1., 0)
		var aa, bb float64
		var ab, ax, bx complex128
		for _, s := range x {
			aa += polarPower(p)
			bb += polarPower(q)
			ab += cmplx.Conj(p) * q
			ax += cmplx.Conj(p) * s
			bx += cmplx.Conj(q) * s
			p *= u
			q *= v
		}
		a, b := ax/complex(aa, 0), complex(0., 0)
		if delta != 0 {
			det := complex(aa*bb-polarPower(ab), 0)
			a = (complex(bb, 0)*ax - ab*bx) / det
			b = (complex(aa, 0)*bx - cmplx.Conj(ab)*ax) / det
		}
		cost := -real(cmplx.Conj(a)*ax + cmplx.Conj(b)*bx)
		if cost < best.cost {
			best = polarModel{a, b, u, v, hz, d, cost}
		}
	}
	for j := -20; j <= 20; j++ {
		for _, d := range []float64{0, .2, .6, 1.2, 2.4} {
			try(float64(j)/10, d)
		}
	}
	for i := 0; i < 10; i++ {
		h := math.Ldexp(1, -i)
		c := best
		for j := -1; j <= 1; j++ {
			for l := -1; l <= 1; l++ {
				try(c.hz+.05*h*float64(j), c.d+.4*h*float64(l))
			}
		}
	}
	return best
}

func polarForecast(x []complex128, delta float64) float64 {
	m := polarFit(x[:polarN], delta)
	var s, e float64
	for i, v := range x {
		if i > polarN {
			s += polarPower(v)
			e += polarPower(v - m.a - m.b)
		}
		m.a *= m.u
		m.b *= m.v
	}
	return math.Sqrt(e / s)
}

func TestLowPolarForecast(t *testing.T) {
	for _, d := range []float64{.4, -1} {
		x := make([]complex128, 56)
		for i := range x {
			sec := float64(i) / 10
			x[i] = cmplx.Rect(math.Exp(-.2*sec), -.2*turn*sec) * (1 + cmplx.Rect(.45*math.Exp(sec*min(0., d)), .43+turn*max(0., d)*sec))
		}
		if a, b := polarForecast(x, d), polarForecast(x, 0); a > .01 || a > .1*b {
			t.Fatal(d, a, b)
		}
	}
}

func TestLowPolarStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip("requires private panel")
	}
	// Test the same split across keys and ranks. Choose one value per
	// hypothesis from training strikes alone by median forecast ratio.
	grid := []float64{0, .1, .2, .3, .4, .6, .8, 1, 1.5, -.1, -.2, -.4, -.6, -.8, -1, -1.5, -2}
	type row struct {
		k, r       int
		split, src string
		level      float64
		errs       []float64
	}
	var all []row
	stats := make([][]float64, len(grid))
	lowEach(func(s lowStrike) {
		for j, x := range [][]float64{s.X, s.Y} {
			a := polarH1(x, s.Key)
			if len(a) <= polarN+1 {
				continue
			}
			var pow float64
			for _, z := range a[polarN+1:] {
				pow += polarPower(z)
			}
			db := 10 * math.Log10(pow/(2*float64(len(a)-polarN-1)))
			r := row{s.Key, s.Rank, s.Split, []string{"recording", "baseline"}[j], db, nil}
			for i, d := range grid {
				e := polarForecast(a, d)
				r.errs = append(r.errs, e)
				if j == 0 && s.Split == "train" && s.Rank >= 30 && db >= -45 {
					stats[i] = append(stats[i], e/r.errs[0])
				}
			}
			all = append(all, r)
		}
	})
	if len(stats[0]) == 0 {
		t.Fatal("empty training subset")
	}
	beat, relax := 1, 9
	for i, d := range grid {
		f := kit.Median(stats[i])
		fmt.Println(d, f)
		if d > 0 && f < kit.Median(stats[beat]) {
			beat = i
		}
		if d < 0 && f < kit.Median(stats[relax]) {
			relax = i
		}
	}
	rows := [][]string{strings.Fields("key rank split source tail_db single beat relax split_hz rate_delta")}
	for _, r := range all {
		v := phaseRow(r.k, r.r, r.split, r.level, r.errs[0], r.errs[beat], r.errs[relax], grid[beat], grid[relax])
		rows = append(rows, append([]string{v[0], v[1], v[2], r.src}, v[3:]...))
	}
	writeGapCSV(filepath.Join(root, "polar.csv"), rows)
}
