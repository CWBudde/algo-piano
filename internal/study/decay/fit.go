package decay

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/mx100a"
	"gonum.org/v1/gonum/mat"
)

// A fit moves three loop frequencies, scalar losses and one-pole dampings, and
// low complex orders of the strike forces per velocity.
const loopParams = 9

// A player renders one note at some velocities. With rms it returns the mean
// power and peak per velocity.
type player func(vel []int, sampleRate int, seconds float64, rms bool) [][]float64

// renderNotes plays variants of one note with the renderer in dir.
func renderNotes(dir string, n int, keys []*kit.Object, vel []int, sampleRate int, seconds float64, rms bool) [][][]float64 {
	return globalfit.Render(dir, kit.Map(keys, func(k *kit.Object) kit.Job {
		return kit.Job{Key: k, Note: n, Rate: sampleRate, Samples: kit.Round(seconds * float64(sampleRate)), Vel: vel, Model: "dwg", RMS: rms}
	}))
}

func noteSound(dir string, n int, key *kit.Object, seconds float64) [][]float64 {
	return renderNotes(dir, n, []*kit.Object{key}, strikes, rate, seconds, false)[0]
}

// originalBank is the historical starting point, also after the joint fit
// has shipped.
func originalBank(sound string) *kit.Object {
	if sound == c3 {
		return priorBank("dfc1900", sound)
	}
	return kit.ReadObject(globalfit.BankPath("dwg", sound))
}

// moved applies fit parameters to a note: nine for the loops, then the lowest
// complex orders on three strings for each velocity layer.
func moved(key *kit.Object, x []float64, orders int) *kit.Object {
	loops := key.Rows("Loops")
	for s, l := range loops {
		l[0] += x[s] * .08
		l[1] *= math.Exp(.5 * x[3+2*s])
		l[2] *= math.Exp(.5 * x[4+2*s])
	}
	force := key.Rows("Force")
	width := 6 * orders
	for v, f := range force {
		f := f
		stride := len(f) / 3
		change := x[loopParams+v*width:]
		for o := range orders {
			energy := 0.
			for s := range 3 {
				energy += kit.Energy(f[s*stride+2*o : s*stride+2*o+2])
			}
			scale := .15 * math.Sqrt(energy)
			for s := range 3 {
				for c := range 2 {
					f[s*stride+2*o+c] += scale * change[2*(s*orders+o)+c]
				}
			}
		}
	}
	return key.With("Loops", loops, "Force", force, "Rotate", globalfit.Rotation(force))
}

// average is the mean of the observed values, or zero without any.
func average(x []float64) float64 {
	x = kit.Present(x)
	return kit.Sum(x) / max(1, float64(len(x)))
}

// Columns of the fit measures. Test columns never influence a selection.
const (
	gain = iota
	attack
	spectrum
	middle
	trainLevel
	trainPartials
	testLevel
	testPartials
	threeSeconds
	measureCount
)

// target holds the features of the three recordings of one note.
type target struct {
	h        []float64
	harmonic [][][]float64 // strike, time, partial
	gate     [][]float64   // strike, time
	levels   [][]float64
	features []features
	near     []bool // bins close to a partial
}

func newTarget(dir, sound string, n int) *target {
	t := &target{}
	refs := kit.Map(kit.Range(0, 3), func(i int) []float64 { return readStrike(recording(dir, sound, n, i)) })
	t.h = partialsOf(refs, n)
	for i, x := range refs {
		values, gate, _ := mx100a.AnalyzeTail(recording(dir, sound, n, i), t.h)
		t.harmonic, t.gate = append(t.harmonic, values), append(t.gate, gate)
		t.levels = append(t.levels, surveyLevels(x))
		t.features = append(t.features, describe(x))
	}
	// Keep bins near partials in the Jacobian. Guards use every bin.
	for i := range 1024 {
		hz := float64(i) * rate / 4096
		t.near = append(t.near, slices.ContainsFunc(t.h[:10], func(h float64) bool { return math.Abs(hz-h) < 32 }))
	}
	return t
}

func orZero(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

// score returns the measures and the residuals per strike of five seconds.
func (t *target) score(wave [][]float64) (measures, residual [][]float64) {
	for i, y := range wave {
		f, ref := describe(y), t.features[i]
		var r []float64
		distance := make([]float64, len(f.spectrum))
		for pass, weight := range []float64{5, 12} {
			frames := f.spectrum
			if pass == 1 {
				frames = frames[:2]
			}
			for j, s := range frames {
				norm, sum := kit.Norm(ref.spectrum[j]), 0.
				for b, v := range s {
					d := (v - ref.spectrum[j][b]) / norm
					sum += d * d
					if t.near[b] {
						r = append(r, d*weight)
					}
				}
				distance[j] = math.Sqrt(sum)
			}
		}
		levels := kit.Sub(surveyLevels(y), t.levels[i])
		bands := surveyBands(y, t.h[:6])
		mid := kit.Sub(f.blocks[4:8], ref.blocks[4:8])
		for _, v := range mid {
			r = append(r, v*1.35)
		}
		var level, partials [2][]float64 // train and test
		for k := range levels {
			if math.IsNaN(t.gate[i][k]) {
				levels[k] = math.NaN()
			}
			part := kit.Sub(bands[k], t.harmonic[i][k][:6])
			for p := range part {
				if t.harmonic[i][k][p] < -58 {
					part[p] = math.NaN()
				}
			}
			for set, use := range [][]bool{trainTimes, testTimes} {
				if use[k] {
					level[set], partials[set] = append(level[set], math.Abs(levels[k])), append(partials[set], kit.Abs(part)...)
				}
			}
			if trainTimes[k] {
				r = append(r, orZero(levels[k])*.35)
				for _, v := range part {
					// Soft saturation limits the influence of a near-zero
					// harmonic at a beat null.
					r = append(r, math.Tanh(orZero(v)/24)*2.8)
				}
			}
		}
		measures = append(measures, []float64{
			f.gain, kit.Mean(distance[:2]), kit.Mean(distance), meanAbs(mid),
			average(level[0]), average(partials[0]), average(level[1]), average(partials[1]), levels[at(3)],
		})
		residual = append(residual, r)
	}
	return measures, residual
}

// quality reports whether no strike got worse than the limits, and the cost of
// the measures.
func quality(m, base [][]float64) (valid bool, cost float64) {
	valid = true
	for i, v := range m {
		b := base[i]
		for _, g := range []float64{
			max(0, math.Abs(v[gain]-b[gain])-.28),
			(v[attack] - b[attack] - .010) * 25, (v[spectrum] - b[spectrum] - .025) * 15, v[middle] - b[middle] - .5,
			v[trainLevel] - b[trainLevel] - .35, v[trainPartials] - b[trainPartials] - .7,
		} {
			valid = valid && g <= 0
		}
		cost += (v[trainLevel] + .3*v[trainPartials] + .5*v[middle] + 8*v[spectrum]) / float64(len(m))
	}
	return valid, cost
}

// trial is one rendered candidate.
type trial struct {
	key      *kit.Object
	measures [][]float64
	cost     float64
	residual [][]float64 // per strike
}

// search runs a damped Gauss-Newton search from zero and reports every
// candidate that was rendered as a possible solution.
func search(x []float64, width int, evaluate func(points [][]float64) []trial, steps int, report func(step int, t trial)) {
	damping := .3
	squares := func(t trial) float64 { return kit.Sum(kit.Map(t.residual, kit.Energy)) }
	for step := range steps {
		const eps = .012
		center := evaluate([][]float64{x})[0]
		// The velocity layers are independent. Change all three together.
		var points [][]float64
		for i := range loopParams + width {
			p := slices.Clone(x)
			p[i] += eps
			if i >= loopParams {
				p[i+width] += eps
				p[i+2*width] += eps
			}
			points = append(points, p)
		}
		offset, total := []int{0}, 0
		for _, r := range center.residual {
			total += len(r)
			offset = append(offset, total)
		}
		jac := mat.NewDense(len(x), total, nil)
		for i, t := range evaluate(points) {
			for v, r := range t.residual {
				row := i
				if i >= loopParams {
					row += v * width
				}
				for j, y := range r {
					jac.Set(row, offset[v]+j, (y-center.residual[v][j])/eps)
				}
			}
		}
		var lhs, rhs mat.Dense
		lhs.Mul(jac, jac.T())
		rhs.Mul(jac, mat.NewDense(total, 1, slices.Concat(center.residual...)))
		var trials [][]float64
		for _, d := range []float64{damping, 10 * damping} {
			a := mat.DenseCopyOf(&lhs)
			for i := range x {
				a.Set(i, i, a.At(i, i)+d*(1+.015*lhs.At(i, i)))
			}
			dx := kit.Solve(a, &rhs)
			for _, factor := range []float64{1, .45, .16} {
				p := make([]float64, len(x))
				for i, v := range x {
					p[i] = kit.Clip(v-factor*dx.At(i, 0), -2.5, 2.5)
				}
				trials = append(trials, p)
			}
		}
		low, improved := squares(center), false
		for i, t := range evaluate(trials) {
			report(step, t)
			if v := squares(t); v < low {
				x, low, improved = trials[i], v, true
			}
		}
		if improved {
			damping = max(.025, damping*.6)
		} else {
			damping *= 8
		}
		if damping > 100 {
			break
		}
	}
}

// batches renders points in groups and scores them concurrently.
func batches(dir string, n, size int, seconds float64, points [][]float64, move func(x []float64) *kit.Object, score func(key *kit.Object, wave [][]float64) trial) []trial {
	out := make([]trial, len(points))
	for i := 0; i < len(points); i += size {
		keys := kit.Map(points[i:min(len(points), i+size)], move)
		y := renderNotes(dir, n, keys, strikes, rate, seconds, false)
		kit.Parallel(len(keys), 3, func(j int) { out[i+j] = score(keys[j], y[j]) })
	}
	return out
}

// jointFit searches loops and the two lowest orders of the strikes together.
// The baseline renderer supplies the limits, and the note of the original bank
// is the default starting point.
func jointFit(dir, sound string, n, steps int, baseline string, initial *kit.Object) {
	const orders = 2
	if initial == nil {
		initial = originalBank(sound).Object(strconv.Itoa(n))
	}
	t := newTarget(dir, sound, n)
	base, _ := t.score(noteSound(baseline, n, initial, 5))
	choice, result := initial, base
	_, best := quality(base, base)
	evaluate := func(points [][]float64) []trial {
		return batches(dir, n, 6, 5, points,
			func(x []float64) *kit.Object { return moved(initial, x, orders) },
			func(key *kit.Object, wave [][]float64) trial {
				m, r := t.score(wave)
				addPenalty(r, m, base, [3]float64{.004, .012, .22}, [3]float64{220, 165, 5}, 3)
				return trial{key: key, measures: m, residual: r}
			})
	}
	last := 0
	search(make([]float64, loopParams+3*6*orders), 6*orders, evaluate, steps, func(step int, c trial) {
		last = step
		if valid, cost := quality(c.measures, base); valid && cost < best {
			choice, result, best = c.key, c.measures, cost
		}
	})

	// Missing bands carry no weight in the search. Keep them out of the
	// published averages too, particularly the quiet Kawai E5 layer.
	counts := make([][]int, 3)
	for i := range counts {
		for _, use := range [][]bool{trainTimes, testTimes} {
			level, partials := 0, 0
			for k := range use {
				if !use[k] {
					continue
				}
				level += int(kit.Number(!math.IsNaN(t.gate[i][k])))
				for _, v := range t.harmonic[i][k][:6] {
					partials += int(kit.Number(v >= -58))
				}
			}
			counts[i] = append(counts[i], level, partials)
		}
	}
	summary := func(m [][]float64) []float64 {
		return kit.Map(kit.Range(0, 4), func(c int) float64 {
			var x []float64
			for i := range m {
				if counts[i][c] > 0 {
					x = append(x, m[i][trainLevel+c])
				}
			}
			return kit.Decimals(average(x), 2)
		})
	}
	table := func(m [][]float64) any {
		return kit.Map(m, func(row []float64) any { return kit.Map(row, func(v float64) any { return v }) })
	}
	blank := func(v any) any {
		for i, row := range v.([]any) {
			cells := row.([]any)
			for c, n := range counts[i] {
				if n == 0 {
					cells[trainLevel+c] = nil
				}
			}
			if math.IsNaN(cells[threeSeconds].(float64)) {
				cells[threeSeconds] = nil
			}
		}
		return v
	}
	kit.WriteJSON(filepath.Join(dir, fmt.Sprintf("%s-%d.json", sound, n)), kit.NewObject(
		"observations", kit.Map(counts, func(c []int) any { return c }), "key", choice,
		"base", blank(table(base)), "fit", blank(table(result)), "steps", last+1))
	fmt.Println(sound, n, last+1, summary(base), summary(result))
}

// addPenalty appends residuals for measures that deteriorate, before the hard
// selection limits apply, and for a changed level.
func addPenalty(r, m, base [][]float64, limit, weight [3]float64, level float64) {
	for i := range r {
		for c := range 3 {
			r[i] = append(r[i], max(0, m[i][attack+c]-base[i][attack+c]-limit[c])*weight[c])
		}
		r[i] = append(r[i], level*(m[i][gain]-base[i][gain]))
	}
}

func fitStep(args []string) {
	kit.Args(args, 4, 4, "decay fit DIR SOUND KEY STEPS")
	jointFit(args[0], args[1], kit.Must(strconv.Atoi(args[2])), kit.Must(strconv.Atoi(args[3])), args[0], nil)
}

// velocityGoal is the RMS level of the first 200 ms for velocities 1..127.
var velocityGoal = kit.Map(kit.Range(1, 128), func(v int) float64 {
	return kit.Interp(float64(v), []float64{0, 32, 80, 127}, []float64{0, .26, .55, 1}) * globalfit.Headroom
})

var (
	allVelocities = kit.Range(1, 128)
	// tailVelocities include the layer boundaries and two velocities between
	// the recorded ones.
	tailVelocities = []int{1, 32, 56, 79, 80, 81, 103, 127}
	corrections    = []struct {
		rate  int
		field string
	}{{48000, "Adjust"}, {44100, "Adjust44"}}
)

// calibrated rescales the velocity corrections in a field of key to the goal.
func calibrated(key *kit.Object, field string, play player, sampleRate int) []float64 {
	old := key.Floats(field)
	out := []float64{0}
	for i, m := range play(allVelocities, sampleRate, .2, true) {
		out = append(out, velocityGoal[i]*old[i+1]/math.Sqrt(m[0]))
	}
	return out
}

// checkLevels returns the largest deviation from the goal and the smallest
// velocity step in dB, and the peak.
func checkLevels(play player, sampleRate int) (deviation, step, peak float64) {
	step = math.Inf(1)
	last := math.Inf(-1)
	for i, m := range play(allVelocities, sampleRate, .2, true) {
		db := kit.DB10(m[0])
		deviation = max(deviation, math.Abs(kit.DB10(m[0]/(velocityGoal[i]*velocityGoal[i]))))
		step, last = min(step, db-last), db
		peak = max(peak, m[1])
	}
	return deviation, step, peak
}

// ringing is the highest power of the last second relative to the goal for
// tailVelocities.
func ringing(tails [][]float64, sampleRate int) float64 {
	worst := 0.
	for i, x := range tails {
		goal := velocityGoal[tailVelocities[i]-1]
		worst = max(worst, kit.Power(x[len(x)-sampleRate:])/(goal*goal))
	}
	return worst
}

func peakOf(x [][]float64) float64 { return slices.Max(kit.Map(x, kit.Peak)) }

// playNote renders a note that may change between calls.
func playNote(dir string, n int, key *kit.Object) player {
	return func(vel []int, sampleRate int, seconds float64, rms bool) [][]float64 {
		return renderNotes(dir, n, []*kit.Object{key}, vel, sampleRate, seconds, rms)[0]
	}
}

func readNote(path string) *kit.Object { return kit.ReadObject(path).Object("key") }

// matrix reads nested numbers, with NaN for null.
func matrix(o *kit.Object, name string) [][]float64 {
	return kit.Map(o.List(name), func(row any) []float64 {
		return kit.Map(row.([]any), func(v any) float64 {
			if v == nil {
				return math.NaN()
			}
			return kit.Number(v)
		})
	})
}

func close(a, b, tolerance float64) bool { return math.Abs(a-b) <= tolerance+1e-5*math.Abs(b) }

// verifyFit recalibrates the velocity curve of the given notes and checks the
// actual Go output. Without notes it packs the verified ones.
func verifyFit(args []string) {
	kit.Args(args, 1, -1, "decay verify DIR [KEY...]")
	if len(args) == 1 {
		packFit(args[0])
	}
	for _, a := range args[1:] {
		verifyNote(args[0], kit.Must(strconv.Atoi(a)))
	}
}

func verifyNote(dir string, n int) {
	stock := originalBank(c3).Object(strconv.Itoa(n))
	row := kit.ReadObject(filepath.Join(dir, fmt.Sprintf("%s-%d.json", c3, n)))
	key := row.Object("key")
	changed := !kit.Equal(key, stock)
	play := playNote(dir, n, key)
	var checks [][]float64
	for _, c := range corrections {
		if changed {
			key.Set(c.field, calibrated(key, c.field, play, c.rate))
		}
		deviation, step, peak := checkLevels(play, c.rate)
		kit.Assert(deviation < .01 && step > 0 && peak < 1, "%d at %d Hz: deviation %g, step %g, peak %g", n, c.rate, deviation, step, peak)
		tails := play(tailVelocities, c.rate, 8, false)
		kit.Assert(peakOf(tails) < 1 && ringing(tails, c.rate) <= .1, "peak or sustained ringing of %d at %d Hz", n, c.rate)
		checks = append(checks, []float64{deviation, step, peak, peakOf(tails)})
	}
	t := newTarget(dir, c3, n)
	var scores [][][]float64
	for _, y := range renderNotes(dir, n, []*kit.Object{stock, key}, strikes, rate, 5, false) {
		m, _ := t.score(y)
		scores = append(scores, m)
	}
	base, fit := matrix(row, "base"), matrix(row, "fit")
	for i := range 3 {
		for c := range measureCount {
			kit.Assert(close(scores[0][i][c], base[i][c], .001) && (c == gain || close(scores[1][i][c], fit[i][c], .02)), "replay mismatch of %d", n)
		}
	}
	valid, _ := quality(scores[1], scores[0])
	kit.Assert(valid, "%d violates a guard", n)
	kit.WriteJSON(filepath.Join(dir, fmt.Sprintf("check-%d.json", n)), kit.NewObject(
		"key", key, "scores", kit.Map(scores, func(m [][]float64) any { return m }), "checks", checks, "changed", changed))
	fmt.Println(n, changed)
}

func packFit(dir string) {
	header := []string{"gain", "attack", "spectrum", "mid", "fit_level", "fit_partials", "test_level", "test_partials", "signed_3s"}
	bank := originalBank(c3)
	var table [][]any
	var checks [][]float64
	var all [2][][]float64 // stock and joint, per strike
	for n := 60; n < 84; n++ {
		row := kit.ReadObject(filepath.Join(dir, fmt.Sprintf("check-%d.json", n)))
		bank.Set(strconv.Itoa(n), row.Get("key"))
		checks = append(checks, row.Rows("checks")...)
		for v, tag := range []string{"stock", "joint"} {
			for i, m := range row.List("scores")[v].([]any) {
				cells := []any{n, strikes[i], int(kit.Number(row.Get("changed"))), tag}
				for _, x := range kit.Numbers(m) {
					cells = append(cells, kit.Decimals(x, 6))
				}
				table, all[v] = append(table, cells), append(all[v], kit.Numbers(m))
			}
		}
	}
	kit.WriteTable(filepath.Join(dir, "measures.csv"), append([]string{"note", "velocity", "changed", "version"}, header...), table)
	for c, name := range header {
		a, b := kit.Abs(kit.Column(all[0], c)), kit.Abs(kit.Column(all[1], c))
		improved := 0
		for i := range a {
			if b[i] < a[i] {
				improved++
			}
		}
		fmt.Printf("%s: mean absolute %.4f -> %.4f, improved %d, worst change %v\n", name, kit.Mean(a), kit.Mean(b), improved, slices.Max(kit.Sub(b, a)))
	}
	limits := func(f func([]float64) float64) []float64 { return kit.Map(kit.Transpose(checks), f) }
	fmt.Println("checks", limits(slices.Min[[]float64]), limits(slices.Max[[]float64]))
	kit.WriteJSON(filepath.Join(dir, "dwg-study.json.gz"), bank)
}

// table writes CSV rows to a stream as they are measured.
type table struct{ w *csv.Writer }

func newTable(w io.Writer, header ...string) table {
	t := table{csv.NewWriter(w)}
	t.write(kit.Map(header, func(s string) any { return s })...)
	return t
}

func (t table) write(cells ...any) {
	kit.Check(t.w.Write(kit.Map(cells, kit.Text)))
	t.w.Flush()
	kit.Check(t.w.Error())
}

// rounded converts values to table cells with a number of decimals.
func rounded(decimals int, x ...float64) []any {
	return kit.Map(x, func(v float64) any { return kit.Decimals(v, decimals) })
}
