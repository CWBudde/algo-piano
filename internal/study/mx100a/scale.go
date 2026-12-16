package mx100a

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-dsp/dsp/interp"
	"github.com/cwbudde/algo-dsp/dsp/window"
	"github.com/cwbudde/algo-dsp/measure/partials"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

const topMeasured = 76

// tuning holds cents and log2 of the inharmonicity per key, NaN if unknown.
type tuning [][]float64

// EstimateTuning measures the mean spectrum of three normalized strikes.
func EstimateTuning(x [][]float64, k int) []float64 {
	const points = 4 * kit.SampleRate // 0.25 Hz spacing
	taper := kit.Must(window.Tukey(kit.SampleRate, .1))
	mean := make([]float64, points/2+1)
	for _, s := range x {
		m := kit.Map(kit.PaddedSpectrum(s, taper, points), math.Sqrt)
		mean = kit.Added(mean, kit.Scaled(m, 1/(slices.Max(m)*float64(len(x)))))
	}
	if k > topMeasured {
		// Sparse upper spectra support a fundamental estimate only.
		return []float64{kit.Must(partials.EstimatePitch(mean, .25, kit.PitchHz(k), 75)), math.NaN()}
	}
	t, err := partials.EstimateTuning(mean, .25, kit.PitchHz(k))
	if err != nil {
		return []float64{math.NaN(), math.NaN()}
	}
	return []float64{t.Cents, math.Log2(t.Inharmonicity)}
}

func measureTunings(folder string, sources map[string]source) map[string]tuning {
	out := map[string]tuning{}
	for _, name := range append(slices.Clone(libraries), target) {
		data := make(tuning, keyCount)
		for i := range data {
			data[i] = []float64{math.NaN(), math.NaN()}
		}
		keys := keysOf(name)
		kit.Parallel(len(keys), 8, func(i int) {
			k := keys[i]
			data[k-low] = EstimateTuning(layers(sources[name].folder(folder, k), k), k)
		})
		out[name] = data
	}
	return out
}

// tunings caches the measurement in scale.npz.
func tunings(folder string) map[string]tuning {
	cache := folder + "/scale.npz"
	out := map[string]tuning{}
	if !kit.Exists(cache) {
		out = measureTunings(folder, readSources(here("sources.json")))
		names := append(slices.Clone(libraries), target)
		kit.SaveNPZ(cache, names, kit.Map(names, func(n string) kit.Array { return kit.NewArray(out[n]) })...)
		return out
	}
	for n, a := range kit.LoadNPZ(cache) {
		out[n] = a.Rows()
	}
	return out
}

// pitchCurve fits a robust natural spline with a knot every nine keys to
// several references for keys 21, 22, ...
func pitchCurve(refs [][]float64) []float64 {
	n := len(refs[0])
	var knots []float64
	for k := low; k < low+n-1; k += 9 {
		knots = append(knots, float64(k))
	}
	knots = append(knots, float64(low+n-1))
	basis := mat.NewDense(n, len(knots), nil)
	for j := range knots {
		unit := make([]float64, len(knots))
		unit[j] = 1
		c := kit.Must(interp.NewNaturalSpline(knots, unit))
		for i := range n {
			basis.Set(i, j, c.At(float64(low+i)))
		}
	}
	scale := .1
	if n == keyCount {
		scale = 1
	}
	// Iteratively reweighted least squares for the convex loss
	// 2(sqrt(1+(r/scale)²)-1).
	fit := make([]float64, n)
	var c mat.Dense
	for range 2000 {
		weighted := mat.NewDense(n, len(knots), nil)
		rhs := mat.NewDense(n, 1, nil)
		for i := range n {
			w, b := 0.0, 0.0
			for _, r := range refs {
				z := (fit[i] - r[i]) / scale
				v := 1 / math.Sqrt(1+z*z)
				w += v
				b += v * r[i]
			}
			rhs.Set(i, 0, b)
			for j := range knots {
				weighted.Set(i, j, w*basis.At(i, j))
			}
		}
		var gram, right mat.Dense
		gram.Mul(basis.T(), weighted)
		right.Mul(basis.T(), rhs)
		c.CloneFrom(kit.Solve(&gram, &right))
		var next mat.Dense
		next.Mul(basis, &c)
		moved := 0.0
		for i := range fit {
			moved = max(moved, math.Abs(fit[i]-next.At(i, 0)))
			fit[i] = next.At(i, 0)
		}
		if moved < 1e-10 {
			return fit
		}
	}
	kit.Assert(false, "pitch curve did not converge")
	return nil
}

// anchorShift is the median deviation at the measured keys.
func anchorShift(y, prior []float64) float64 {
	return kit.Median(kit.Map(observedKeys, func(k int) float64 { return y[k-low] - prior[k-low] }))
}

func shifted(x []float64, by float64) []float64 {
	return kit.Map(x, func(v float64) float64 { return v + by })
}

// studyScale compares ways to predict tuning and stretch between measured
// keys, leaving out one library at a time.
func studyScale(args []string) {
	kit.Args(args, 1, 1, "mx100a scale SCRATCH")
	sources := readSources(here("sources.json"))
	profiles := measureTunings(args[0], sources)
	meta := profiles[upright]
	fmt.Println("key, cents, B x 1e6, MX minus Meta cents, B ratio")
	for _, k := range observedKeys {
		row, donor := profiles[target][k-low], meta[k-low]
		fmt.Println(k, row[0], 1e6*kit.Exp2(row[1]), row[0]-donor[0], kit.Exp2(row[1]-donor[1]))
	}
	splice := slices.Clone(meta)
	for _, k := range observedKeys {
		splice[k-low] = profiles[target][k-low]
	}
	for _, d := range []tuning{meta, splice} {
		var steps []float64
		for i := range keyCount - 1 {
			if measuredKey(low+i) || measuredKey(low+i+1) {
				steps = append(steps, math.Abs(d[i+1][0]-d[i][0]))
			}
		}
		fmt.Println("median and max seam", kit.Median(steps), slices.Max(steps))
	}
	for col, n := range []int{keyCount, topMeasured - low + 1} {
		var pooled [][]float64 // key and four errors
		mean := func(rows [][]float64) []float64 {
			return kit.Map([]int{1, 2, 3, 4}, func(j int) float64 { return kit.Mean(kit.Column(rows, j)) })
		}
		for _, name := range libraries {
			column := func(m string) []float64 { return kit.Column(profiles[m][:n], col) }
			refs := kit.Map(without(libraries, name), column)
			y := column(name)
			for _, r := range append(slices.Clone(refs), y) {
				kit.Assert(kit.Finite(r), "%s: incomplete tuning", name)
			}
			prior := pitchCurve(refs)
			// Compare with copying one entire nearest reference.
			close := refs[kit.ArgMin(kit.Map(refs, func(r []float64) float64 {
				return kit.Sum(kit.Map(observedKeys, func(k int) float64 { return math.Abs(r[k-low] - y[k-low]) }))
			}))]
			predictions := [][]float64{close, shifted(close, anchorShift(y, close)), prior, shifted(prior, anchorShift(y, prior))}
			var errors [][]float64
			for i := range n {
				if sources[name].unseen(low + i) {
					row := []float64{float64(low + i)}
					for _, p := range predictions {
						row = append(row, math.Abs(p[i]-y[i]))
					}
					errors = append(errors, row)
				}
			}
			fmt.Println(col, name, len(errors), mean(errors))
			pooled = append(pooled, errors...)
		}
		fmt.Println("pooled", len(pooled), mean(pooled))
		for _, r := range [][2]float64{{21, 47}, {48, 56}, {57, 76}, {77, 108}} {
			region := slices.DeleteFunc(slices.Clone(pooled), func(e []float64) bool { return e[0] < r[0] || e[0] > r[1] })
			if len(region) > 0 {
				fmt.Println(r[0], r[1], len(region), mean(region))
			}
		}
	}
}
