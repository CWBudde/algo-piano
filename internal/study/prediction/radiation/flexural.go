package radiation

import (
	"math"
	"runtime"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// blur stores a row-normalized spatial kernel per resonance. Every physical
// gain remains in the convex hull of latent gains on its own bridge.
type blur struct {
	n, modes int
	rows     [][]float64
}

func newBlur(grid []float64, split int, hz []float64, length float64) blur {
	n := len(grid)
	if n == 0 || !kit.Finite(grid) || split < 0 || split >= n || len(hz) == 0 || !kit.Finite(hz) || !(length >= 0 && length < math.Inf(1)) {
		panic("invalid spatial control")
	}
	b := blur{n, len(hz), make([][]float64, n*len(hz))}
	for i, x := range grid {
		if i > 0 && i != split && !(x > grid[i-1]) {
			panic("unordered support points")
		}
		for j, f := range hz {
			if !(f > 0) {
				panic("invalid resonance")
			}
			row := make([]float64, n)
			row[i] = 1
			// The bending-wave length of an ideal thin plate scales as f^(-1/2).
			// The chosen smoothing width is a hypothesis, not a measured wavelength.
			width := length * math.Sqrt(400/f)
			sum := 1.
			if width > 0 {
				for k, y := range grid {
					if i == k || (i < split) != (k < split) {
						continue
					}
					d := (x - y) / width
					row[k] = math.Exp(-.5 * d * d)
					sum += row[k]
				}
			}
			for k := range row {
				row[k] /= sum
			}
			b.rows[i*len(hz)+j] = row
		}
	}
	return b
}

func (b blur) apply(w []float64, transpose bool) []float64 {
	if len(w) != b.n*b.modes {
		panic("wrong spatial dimension")
	}
	out := make([]float64, len(w))
	for i, r := range b.rows {
		for k, a := range r {
			j := k*b.modes + i%b.modes
			if transpose {
				out[j] += a * w[i]
			} else {
				out[i] += a * w[j]
			}
		}
	}
	return out
}

func (b blur) objective(p panel, shapes [][]float64, w, g []float64, penalty float64) float64 {
	score := p.field(shapes, b.apply(w, false), g, 0)
	copy(g, b.apply(g, true))
	scale := penalty / float64(b.n)
	for j := range g {
		g[j] += 2 * scale * w[j]
	}
	return score + scale*kit.Energy(w)
}

// FitFlexural returns the smoothed node gains for use by FieldMix. Grid and
// the Gaussian width at 400 Hz share a unit. Split is the first point on
// the second bridge or zero for one continuous field. Use equal frequencies
// for a frequency-independent control. Latent gains start at zero.
func FitFlexural(shapes [][]float64, strike func(int) Strike, grid []float64, split int, hz []float64, length, limit, penalty float64, steps int) []float64 {
	b := newBlur(grid, split, hz, length)
	if len(shapes) == 0 || steps < 0 || !(limit > 0 && limit < math.Inf(1) && penalty >= 0 && penalty < math.Inf(1)) {
		panic("invalid fit")
	}
	for _, s := range shapes {
		if len(s) != b.n {
			panic("wrong field shape")
		}
		var sum float64
		for _, v := range s {
			if !(v >= 0) {
				panic("invalid field weight")
			}
			sum += v
		}
		if math.Abs(sum-1) > 1e-12 {
			panic("field weights must sum to one")
		}
	}
	p := make(panel, len(shapes))
	kit.Parallel(len(p), runtime.GOMAXPROCS(0), func(i int) {
		p[i] = prepare([]Strike{strike(i)}, b.modes)[0]
	})
	w := minimize(make([]float64, b.n*b.modes), limit, steps, func(w, g []float64) float64 {
		return b.objective(p, shapes, w, g, penalty)
	})
	return b.apply(w, false)
}
