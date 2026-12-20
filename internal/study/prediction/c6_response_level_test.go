package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Optimize the measured H1 envelope directly as well. A single set of
// three push histories produces one sound, compared with stereo power.
// Each output uses its own 200 ms attack RMS just as in the original fit.
type portEnvelope struct {
	attack mat.Dense    // Gram matrix for broadband attack power
	bins   []*mat.Dense // real and imaginary rows of each frame's H1 bins
	target []float64
}

func (q portResponse) envelope(power [][]float64) *portEnvelope {
	e := &portEnvelope{}
	n := 3 * q.count
	var bins []int
	for j := range power[0] {
		if c6Bin(q.k, float64(j)*frames/4096) == 1 {
			bins = append(bins, j)
		}
	}
	for _, row := range power[5:] {
		e.target = append(e.target, c6BandPower(q.k, row))
		e.bins = append(e.bins, mat.NewDense(2*len(bins), n, nil))
	}
	attack := mat.NewDense(n, poleCut, nil)
	win := kit.Hann(4096)
	for j := range 3 {
		unit := make([][]float64, 3)
		unit[j] = []float64{q.scale}
		ir := q.bench.full.render(unit, frames)
		for l := range q.count {
			col := j*q.count + l
			copy(attack.RawRowView(col)[l:], ir)
			for i, m := range e.bins {
				start := (i+5)*2048 - l
				spec := kit.RFFT(kit.Windowed(ir[start:start+4096], win), 4096)
				for r, k := range bins {
					m.Set(2*r, col, real(spec[k]))
					m.Set(2*r+1, col, imag(spec[k]))
				}
			}
		}
	}
	e.attack.Mul(attack, attack.T())
	e.attack.Scale(1./poleCut, &e.attack)
	return e
}

// Square the variables to keep the simulated pushes nonnegative. The
// level ratios are scale-invariant, so normalize the total impulse at replay.
func (e *portEnvelope) residual(z []float64, jac *mat.Dense) []float64 {
	x := mat.NewVecDense(len(z), nil)
	for i, a := range z {
		x.SetVec(i, a*a)
	}
	var ax, px, g mat.VecDense
	ax.MulVec(&e.attack, x)
	power := mat.Dot(x, &ax)
	r := make([]float64, len(e.bins))
	for j, p := range e.bins {
		px.MulVec(p, x)
		band := mat.Dot(&px, &px)
		r[j] = kit.DB10(band / (power * e.target[j]))
		if jac != nil {
			g.MulVec(p.T(), &px)
			for i, a := range z {
				jac.Set(j, i, 40/math.Ln10*a*(g.AtVec(i)/band-ax.AtVec(i)/power))
			}
		}
	}
	return r
}

// Solve the damped linearization in observation space (17 time windows).
func (e *portEnvelope) search(z []float64) ([]float64, float64) {
	m := len(e.bins)
	jac := mat.NewDense(m, len(z), nil)
	damping := 1.
	for range 160 {
		residual := e.residual(z, jac)
		loss := kit.Energy(residual)
		var gram mat.Dense
		gram.Mul(jac, jac.T())
		for i := range m {
			gram.Set(i, i, gram.At(i, i)+damping)
		}
		var step, dual mat.VecDense
		kit.Check(dual.SolveVec(&gram, mat.NewVecDense(m, residual)))
		step.MulVec(jac.T(), &dual)
		trial := kit.Sub(z, step.RawVector().Data)
		trial = kit.Scaled(trial, 1/kit.Norm(trial))
		next := kit.Energy(e.residual(trial, nil))
		if next < loss {
			z = trial
			if loss-next < 1e-12 {
				break
			}
			damping = max(1e-7, damping*.4)
		} else {
			damping *= 5
			if damping > 1e12 {
				break
			}
		}
	}
	return z, kit.RMS(e.residual(z, nil))
}

func (q portResponse) fitLevel(out *strings.Builder, original []float64, targets [][]float64) []float64 {
	power := stereoPower(targets[1], targets[2])
	e := q.envelope(power)
	rng := rand.New(rand.NewPCG(84, uint64(q.k.Held)))
	z := kit.Map(original, math.Sqrt)
	best := kit.RMS(e.residual(z, nil))
	weights := original
	const starts = 12
	for i := range starts {
		if i > 0 {
			z = make([]float64, len(original))
			for j := range z {
				z[j] = rng.NormFloat64()
			}
			z = kit.Scaled(z, 1/kit.Norm(z))
		}
		sol, cost := e.search(z)
		if cost < best {
			best = cost
			weights = kit.Map(sol, func(x float64) float64 { return x * x })
		}
	}
	weights = kit.Scaled(weights, 1/kit.Sum(weights))
	y, replay := q.replay(weights)
	spec := decaySpectra(y)
	mono, _, _ := distance(decaySpectra(targets[0]), spec)
	stereo, _, _ := distance(power, spec)
	var peak float64
	for i := range q.count {
		peak = max(peak, weights[i]+weights[q.count+i]+weights[2*q.count+i])
	}
	residual := e.residual(kit.Map(weights, math.Sqrt), nil)
	if !(math.Abs(kit.RMS(residual)-best) < 1e-7) {
		panic("level objective")
	}
	for j, r := range residual {
		v := kit.DB10(c6BandPower(q.k, spec[j+5]) / e.target[j])
		if !(math.Abs(r-v) < 1e-7) {
			panic("level replay")
		}
		fmt.Fprintf(out, "%d,%d,%g,%g,%g,%g,%g,%g,%g\n", q.k.Held, j+5, v, best, .5*(mono+stereo), kit.DB20(kit.RMS(y[:poleCut])), peak, kit.Sum(weights), replay)
	}
	return weights
}

func TestC6EnvelopeGradient(t *testing.T) {
	e := portEnvelope{bins: []*mat.Dense{mat.NewDense(2, 3, []float64{1, 2, -1, .3, 1, 1})}, target: []float64{2}}
	e.attack.CloneFrom(mat.NewDiagDense(3, []float64{2, 1, 3}))
	z := []float64{.7, -.4, .9}
	jac := mat.NewDense(1, len(z), nil)
	e.residual(z, jac)
	for i := range z {
		a, b := slices.Clone(z), slices.Clone(z)
		a[i] += 1e-6
		b[i] -= 1e-6
		if math.Abs((e.residual(a, nil)[0]-e.residual(b, nil)[0])/2e-6-jac.At(0, i)) > 1e-6 {
			t.Fatal(i)
		}
	}
	if _, r := e.search(z); r > 1e-6 {
		t.Fatal(r)
	}
}
