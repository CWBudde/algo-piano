package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Columns are responses to a full strike's impulse on one wire at one
// sample. Admissible weights are nonnegative and sum to at most one.
// For the relaxation allow either sign and a Euclidean norm up to one.
type portFit struct {
	weights               []float64
	error, lower, support float64
}

// The residual direction gives an independent lower bound on distance to
// either convex set. Its support is max(0,max(A' r)) or ||A' r||.
func portCertificate(a *mat.Dense, y, x []float64, signed bool) (portFit, int) {
	var r, g mat.VecDense
	r.MulVec(a, mat.NewVecDense(len(x), x))
	b := mat.NewVecDense(len(y), y)
	r.SubVec(b, &r)
	g.MulVec(a.T(), &r)
	grad := g.RawVector().Data
	j := slices.Index(grad, slices.Max(grad))
	support := max(0., grad[j])
	if signed {
		support = mat.Norm(&g, 2)
	} else if support == 0 {
		j = len(x)
	}
	den, n := mat.Norm(b, 2), mat.Norm(&r, 2)
	f := portFit{weights: x, error: n / den}
	if n > 1e-12*den {
		f.support = support / (den * n)
		f.lower = max(0., mat.Dot(b, &r)/(den*n)-f.support)
	}
	return f, j
}

// Project onto the convex hull of all columns plus the origin. Add the
// most helpful vertex, then solve on the active affine hull. If that
// solution leaves the simplex, step to its boundary and drop a vertex.
func pushFit(a *mat.Dense, y []float64) portFit {
	m, n := a.Dims()
	active := []int{n}
	x := make([]float64, n+1)
	x[n] = 1
	at := func(i, j int) float64 {
		if j == n {
			return 0
		}
		return a.At(i, j)
	}
	for range 500 {
		fit, j := portCertificate(a, y, x[:n], false)
		if fit.error-fit.lower < 1e-9 {
			return fit
		}
		if slices.Contains(active, j) {
			panic("stalled impulse fit")
		}
		active = append(active, j)
		for {
			last := len(active) - 1
			z := make([]float64, n+1)
			z[active[last]] = 1
			if last > 0 {
				d, b := mat.NewDense(m, last, nil), mat.NewVecDense(m, nil)
				for i, v := range y {
					origin := at(i, active[last])
					b.SetVec(i, v-origin)
					for l, k := range active[:last] {
						d.Set(i, l, at(i, k)-origin)
					}
				}
				var svd mat.SVD
				var co mat.VecDense
				if !svd.Factorize(d, mat.SVDThin) {
					panic("impulse projection")
				}
				svd.SolveVecTo(&co, b, svd.Rank(1e-12))
				for l, k := range active[:last] {
					z[k] = co.AtVec(l)
					z[active[last]] -= z[k]
				}
			}
			alpha, drop := 1., -1
			for l, k := range active {
				if z[k] < 0 {
					if t := x[k] / (x[k] - z[k]); t <= alpha {
						alpha, drop = t, l
					}
				}
			}
			if drop < 0 {
				x = z
				break
			}
			for _, k := range active {
				x[k] = max(0, x[k]+alpha*(z[k]-x[k]))
			}
			x[active[drop]] = 0
			active = slices.Delete(active, drop, drop+1)
		}
	}
	panic("impulse fit did not converge")
}

// Singular coordinates solve the signed relaxation without inverting
// nearly dependent delayed responses. Find the multiplier by bisection.
func signedFit(a *mat.Dense, y []float64) portFit {
	var svd mat.SVD
	if !svd.Factorize(a, mat.SVDThin) {
		panic("response factorization")
	}
	var u, v mat.Dense
	svd.UTo(&u)
	svd.VTo(&v)
	var rhs mat.VecDense
	rhs.MulVec(u.T(), mat.NewVecDense(len(y), y))
	s := svd.Values(nil)
	c := mat.NewVecDense(len(s), nil)
	norm := func(lambda float64) float64 {
		for i, q := range s {
			if q == 0 {
				c.SetVec(i, 0)
				continue
			}
			c.SetVec(i, rhs.AtVec(i)*q/(q*q+lambda))
		}
		return mat.Norm(c, 2)
	}
	if norm(0) > 1 {
		lo, hi := 0., s[0]*mat.Norm(&rhs, 2)
		for range 100 {
			mid := (lo + hi) / 2
			if norm(mid) > 1 {
				lo = mid
			} else {
				hi = mid
			}
		}
		norm(hi)
	}
	var x mat.VecDense
	x.MulVec(&v, c)
	fit, _ := portCertificate(a, y, x.RawVector().Data, true)
	return fit
}

func TestC6PortFit(t *testing.T) {
	a := mat.NewDense(2, 3, []float64{1, 0, 1, 0, 1, 0})
	for _, y := range [][]float64{{.2, .3}, {1, 1}, {-.3, .4}, {-1, -1}} {
		pos, relaxed := pushFit(a, y), signedFit(a, y)
		for _, f := range []portFit{pos, relaxed} {
			if !(f.error-f.lower < 1e-8 && kit.Norm(f.weights) <= 1+1e-10) {
				t.Fatal(f)
			}
		}
		if !(slices.Min(pos.weights) >= 0 && kit.Sum(pos.weights) <= 1+1e-10 && relaxed.error <= pos.error+1e-9) {
			t.Fatal(pos, relaxed)
		}
		if y[0] == 1 && math.Abs(pos.error-.5) > 1e-9 {
			t.Fatal(pos)
		}
		if y[0] == -.3 && (relaxed.error > 1e-9 || math.Abs(pos.error-.6) > 1e-9) {
			t.Fatal(pos, relaxed)
		}
	}
}
