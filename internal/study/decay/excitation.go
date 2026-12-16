package decay

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

const tenth = rate / 10

// renderForces plays one velocity with different strikes.
func renderForces(exe string, key *kit.Object, n, velocity, frames int, forces [][]float64) [][]float64 {
	jobs := kit.Map(forces, func(x []float64) kit.Job {
		return kit.Job{
			Note: n, Rate: rate, Samples: frames * tenth, Model: "dwg", Vel: []int{velocity},
			Key: key.With("Force", [][]float64{x, x, x}),
		}
	})
	return kit.Map(kit.Render(exe, jobs), func(y [][]float64) []float64 { return y[0] })
}

// tenths reads up to five seconds in whole tenths.
func tenths(dir string, n, layer int) []float64 {
	x := kit.ReadPCM(filepath.Join(dir, fmt.Sprintf("I%d-%d.wav", n, layer)))
	return x[:min(50, len(x)/tenth)*tenth]
}

func units(n int) [][]float64 {
	x := kit.Matrix(n, n)
	for i := range x {
		x[i][i] = 1
	}
	return x
}

// gram returns the mean products of all pairs of signals.
func gram(x [][]float64) *mat.SymDense {
	data := kit.Dense(x)
	var g mat.SymDense
	g.SymOuterK(1/float64(len(x[0])), data)
	return &g
}

// whitening returns W with W'·a·W = 1 for a positive definite matrix a.
func whitening(a *mat.SymDense) *mat.Dense {
	var chol mat.Cholesky
	kit.Assert(chol.Factorize(a), "matrix is not positive definite")
	var upper mat.TriDense
	chol.UTo(&upper)
	var w mat.TriDense
	kit.Check(w.InverseTri(&upper))
	return mat.DenseCopyOf(&w)
}

func product(m mat.Matrix, x []float64) []float64 {
	var y mat.VecDense
	y.MulVec(m, mat.NewVecDense(len(x), x))
	return y.RawVector().Data
}

// excitation finds out how well changed strikes with fixed loops can match the
// decay of a recording, in two steps: measure the responses, then fit.
func excitation(args []string) {
	kit.Args(args, 5, -1, "decay excitation measure|fit RENDERER YAMAHA_DIR KAWAI_DIR KEY...")
	mode, exe := args[0], args[1]
	kit.Assert(mode == "measure" || mode == "fit", "use measure or fit")
	for _, a := range args[4:] {
		n := kit.Must(strconv.Atoi(a))
		for i, sound := range []string{c3, kawai} {
			key := kit.ReadObject(globalfit.BankPath("dwg", sound)).Object(a)
			kit.Assert(!key.Has("ExtraHz") || len(key.List("ExtraHz")) == 0, "expected 12 orders")
			for layer, v := range strikes {
				ref := tenths(args[2+i], n, layer)
				x := key.Rows("Force")[layer]
				path := filepath.Join(filepath.Dir(exe), fmt.Sprintf("excitation-%s-%d-%d.npy", sound, n, v))
				if mode == "measure" {
					fmt.Println(sound, n, v, len(ref)/tenth)
					measureResponses(exe, key, n, v, len(ref)/tenth, x, path)
					continue
				}
				for _, row := range fitExcitation(exe, key, n, v, ref, x, path) {
					fmt.Println(slices.Insert(row, 0, any(sound), any(n), any(v))...)
				}
			}
		}
	}
}

// measureResponses stores the products of the responses to all force
// coefficients, and to the shipped strike to check linearity.
func measureResponses(exe string, key *kit.Object, n, v, frames int, x []float64, path string) {
	y := renderForces(exe, key, n, v, frames, append(units(len(x)), x))
	size := len(y)
	out := kit.Array{Shape: []int{frames, size * (size + 1) / 2}}
	for i := range frames {
		g := gram(kit.Map(y, func(s []float64) []float64 { return s[i*tenth : (i+1)*tenth] }))
		for a := range size {
			for b := range a + 1 {
				out.Data = append(out.Data, g.At(a, b))
			}
		}
	}
	kit.SaveNPY(path, out)
}

func fitExcitation(exe string, key *kit.Object, n, v int, ref, x []float64, path string) [][]any {
	tri := kit.LoadNPY(path)
	frames, size := len(ref)/tenth, len(x)
	kit.Assert(tri.Len() == frames, "%s does not match the recording", path)
	g := make([]*mat.SymDense, frames)
	early, opening := mat.NewSymDense(size, nil), 0.
	for i := range g {
		row := tri.At(i).Data
		g[i] = mat.NewSymDense(size, nil)
		for a := range size {
			for b := range a + 1 {
				g[i].SetSym(a, b, row[a*(a+1)/2+b])
			}
		}
		if i < 2 {
			early.AddSym(early, g[i])
			opening += row[len(row)-1]
		}
	}
	early.ScaleSym(1/opening, early)
	w := whitening(early)

	goal, valid := make([]float64, frames), make([]bool, frames)
	for i := range goal {
		goal[i] = kit.DB10(max(kit.Power(ref[i*tenth:(i+1)*tenth])/kit.Power(ref[:tenth]), 1e-14))
		valid[i] = goal[i] > -48 && (i == 0 || valid[i-1])
	}
	within := func(lo, hi int) []int {
		return slices.DeleteFunc(kit.Range(lo, min(hi, frames)), func(i int) bool { return !valid[i] })
	}
	train := within(2, 35)
	loss := func(z []float64) (float64, []float64) {
		u := kit.Added(x, product(w, z))
		value, slope := 0., make([]float64, size)
		first := product(g[0], u)
		power := kit.Dot(first, u)
		for _, i := range train {
			p := product(g[i], u)
			q := kit.Dot(p, u)
			e := kit.DB10(q/power) - goal[i]
			value += e * e / float64(len(train))
			for j := range slope {
				slope[j] += 2 * e / float64(len(train)) * 20 / math.Ln10 * (p[j]/q - first[j]/power)
			}
		}
		return value, product(w.T(), slope)
	}
	forces := [][]float64{x}
	radii := []float64{0, .05, .5}
	for _, r := range radii[1:] {
		z, ok := minimizeInBall(loss, size, r*r, 500, 1e-8)
		if !ok {
			fmt.Fprintln(os.Stderr, n, v, "search stopped early")
		}
		kit.Assert(kit.Norm(z) < r+1e-4, "left the allowed range")
		forces = append(forces, kit.Added(x, product(w, z)))
	}
	ys := renderForces(exe, key, n, v, frames, forces)
	var out [][]any
	for k, y := range ys {
		deviation := kit.Norm(kit.Sub(y[:2*tenth], ys[0][:2*tenth])) / kit.Norm(ys[0][:2*tenth])
		disagreement := math.Inf(-1)
		e := make([]float64, frames)
		for i := range e {
			p := kit.Power(y[i*tenth : (i+1)*tenth])
			e[i] = math.Abs(kit.DB10(p/kit.Power(y[:tenth])) - goal[i])
			if valid[i] {
				disagreement = max(disagreement, math.Abs(kit.DB10(p/kit.Dot(product(g[i], forces[k]), forces[k]))))
			}
		}
		pick := func(idx []int) float64 { return kit.Mean(kit.Map(idx, func(i int) float64 { return e[i] })) }
		late := within(35, frames)
		out = append(out, []any{radii[k], deviation, disagreement, pick(within(2, 20)), pick(within(20, 35)), pick(late), len(late)})
	}
	return out
}

// probeJoint slows one loop at a time and redistributes the strike at velocity
// 80. No coefficients are saved.
func probeJoint(args []string) {
	kit.Args(args, 1, 1, "decay joint DIR")
	for _, n := range []int{69, 65, 76} {
		for _, sound := range []string{c3, kawai} {
			probe(args[0], sound, n)
		}
	}
}

func probe(dir, sound string, n int) {
	key := kit.ReadObject(globalfit.BankPath("dwg", sound)).Object(strconv.Itoa(n))
	x := key.Rows("Force")[1]
	kit.Assert(!key.Has("ExtraHz") || len(key.List("ExtraHz")) == 0, "expected 12 orders")
	t := newTarget(dir, sound, n)
	kit.Assert(kit.Finite(t.gate[1]), "%s %d is not reliable throughout", sound, n)
	ref := describe(tenths(filepath.Join(dir, sound), n, 1))
	goal := ref.blocks
	exe := filepath.Join(dir, "render")
	stock := renderForces(exe, key, n, 80, 50, [][]float64{x})[0]
	measure := func(y []float64) []float64 {
		e := compareStrikes(ref, describe(y))
		return rounded3(kit.Norm(kit.Sub(y[:9600], stock[:9600]))/kit.Norm(stock[:9600]), e.attack, e.spectrum,
			meanAbs(e.blocks[4:8]), meanAbs(e.blocks[8:14]), meanAbs(e.blocks[14:]))
	}
	fmt.Println(sound, n, "stock", measure(stock))
	// Probe one loop at a time. Leave any already slow string intact.
	for s, loop := range key.Rows("Loops") {
		if loop[1] <= .3 {
			continue
		}
		loops := key.Rows("Loops")
		loops[s][1] = .15
		slow := key.With("Loops", loops)
		waves := renderForces(exe, slow, n, 80, 50, units(len(x)))
		part := func(lo, hi int) [][]float64 {
			return kit.Map(waves, func(y []float64) []float64 { return y[lo:hi] })
		}
		g := kit.Map(kit.Range(0, 14), func(i int) *mat.SymDense { return gram(part(i*block, (i+1)*block)) })
		early := part(0, 9600)
		a := gram(early)
		norm := kit.Power(stock[:9600])
		mixed := kit.Map(early, func(y []float64) float64 { return kit.Dot(y, stock[:9600]) / 9600 })
		center := kit.Solve(a, mat.NewDense(len(x), 1, mixed)).RawMatrix().Data
		rest := kit.Scaled(stock[:9600], -1)
		for i, c := range center {
			for j, v := range early[i] {
				rest[j] += c * v
			}
		}
		floor := kit.Power(rest) / norm
		if floor >= .05*.05 {
			fmt.Println(s, "infeasible", kit.Decimals(math.Sqrt(floor), 4))
			continue
		}
		scaled := mat.NewSymDense(len(x), nil)
		scaled.ScaleSym(1/norm, a)
		w := whitening(scaled)
		objective := func(z []float64) (float64, []float64) {
			u := kit.Added(center, product(w, z))
			first := product(a, u)
			power := kit.Dot(first, u)
			value, slope := 0., make([]float64, len(x))
			for i := range g {
				p := product(g[i], u)
				q := kit.Dot(p, u)
				weight := 1.
				if i < 8 {
					weight = 6
				}
				e := kit.DB10(q/power) - goal[i]
				value += weight * e * e
				for j := range slope {
					slope[j] += 2 * weight * e * 20 / math.Ln10 * (p[j]/q - first[j]/power)
				}
			}
			return value, product(w.T(), slope)
		}
		z, ok := minimizeInBall(objective, len(x), .05*.05-floor, 600, 1e-7)
		y := renderForces(exe, slow, n, 80, 50, [][]float64{x, kit.Added(center, product(w, z))})
		fmt.Println(s, ok, measure(y[0]), measure(y[1]))
	}
}

func rounded3(x ...float64) []float64 {
	return kit.Map(x, func(v float64) float64 { return kit.Decimals(v, 3) })
}
