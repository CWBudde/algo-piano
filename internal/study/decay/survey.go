// Package decay studies how long held notes ring in the waveguide model, and
// fits slower decays and a second polarization. See
// scripts/steinway-physical/decay-study.
package decay

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/mx100a"
	"gonum.org/v1/gonum/mat"
)

const (
	rate  = kit.SampleRate
	c3    = "yamaha-c3"
	kawai = "kawai-grand"
)

// strikes are the velocities of the three recorded layers.
var strikes = []int{32, 80, 127}

func here(name ...string) string {
	return kit.Root(append([]string{"scripts/steinway-physical/decay-study"}, name...)...)
}

// at finds the index of a survey time.
func at(seconds float64) int {
	for i, t := range mx100a.TrackTimes {
		if t == seconds {
			return i
		}
	}
	panic(kit.Failure{Err: fmt.Errorf("no survey time %v", seconds)})
}

func times(seconds ...float64) []bool {
	out := make([]bool, len(mx100a.TrackTimes))
	for _, s := range seconds {
		out[at(s)] = true
	}
	return out
}

var (
	// testTimes are withheld from all fits.
	testTimes  = times(2.4, 3, 4, 4.9)
	trainTimes = times(2, 2.8, 3.5, 4.5)
	earlyTimes = times(.35, .75, 1.5)
)

// readStrike reads the first five seconds of a prepared recording.
func readStrike(path string) []float64 {
	x := make([]float64, 5*rate)
	copy(x, kit.ReadPCM(path))
	return x
}

func recording(dir, sound string, n, layer int) string {
	return filepath.Join(dir, sound, fmt.Sprintf("I%d-%d.wav", n, layer))
}

// initialPower is the mean power of the first 100 ms, the reference of all
// decay levels.
func initialPower(x []float64) float64 { return kit.Power(x[:4800]) }

// surveyLevels follows 100 ms levels relative to the start.
func surveyLevels(x []float64) []float64 {
	start := initialPower(x)
	return kit.Map(mx100a.TrackTimes, func(t float64) float64 {
		return mx100a.PowerDB(kit.Power(mx100a.Around(x, t, 2400)) / start)
	})
}

// bandSpectrum is the power per 5 Hz bin of a 200 ms Hann window, scaled so
// that the bins of a sinusoid add up to its mean square.
func bandSpectrum(x []float64) []float64 {
	w := kit.Hann(9600)
	return kit.Scaled(kit.Spectrum(x, w), 2/(9600*kit.Energy(w)))
}

// surveyBands follows the power around each partial h relative to the start.
func surveyBands(x, h []float64) [][]float64 {
	start := initialPower(x)
	return kit.Map(mx100a.TrackTimes, func(t float64) []float64 {
		power := kit.Cumulative(bandSpectrum(mx100a.Around(x, t, 4800)))
		bin := func(hz float64) int { return min(4801, max(0, kit.Round(hz/5))) }
		return kit.Map(h, func(f float64) float64 {
			width := min(.29*h[0], max(9, f*.009))
			return mx100a.PowerDB((power[bin(f+width)] - power[bin(f-width)]) / start)
		})
	})
}

// partialsOf estimates the stretched partials of a key from its layers.
func partialsOf(x [][]float64, n int) []float64 {
	t := mx100a.EstimateTuning(kit.Map(x, func(s []float64) []float64 { return s[:rate] }), n)
	if math.IsNaN(t[0]) {
		t[0] = 0
	}
	if math.IsNaN(t[1]) {
		t[1] = -9
	}
	return mx100a.PartialHz(n, t[0], t[1])
}

// priorBank reads a shipped waveguide bank from the repository history.
func priorBank(revision, sound string) *kit.Object {
	name := kit.Must(filepath.Rel(kit.Root(), globalfit.BankPath("dwg", sound)))
	data := kit.Output(nil, "git", "-C", kit.Root(), "show", revision+":"+filepath.ToSlash(name))
	return kit.Decode(globalfit.Decompress(data)).(*kit.Object)
}

// strike holds the survey of one key and layer.
type strike struct {
	key, vel, root        int
	error, rms            []float64 // per time
	reference, simulation [][]float64
	hz                    []float64
}

// survey measures dry held notes against prepared recordings. Only numerical
// features are kept.
func survey(dir, sound string, prior, middle bool) []strike {
	var bank *kit.Object
	if prior {
		bank = priorBank("8f7b69f", sound)
	} else {
		bank = kit.ReadObject(globalfit.BankPath("dwg", sound))
	}
	roots := mx100a.Roots(sound)
	lo, hi := 21, 109
	if middle {
		lo, hi = 60, 84
	}
	var out []strike
	for start := lo; start < hi; start += 8 {
		var jobs []kit.Job
		for k := start; k < start+8; k++ {
			jobs = append(jobs, kit.Job{Key: bank.Object(strconv.Itoa(k)), Model: "dwg", Note: k, Rate: rate, Vel: strikes, Samples: 5 * rate})
		}
		sounds := kit.Render(filepath.Join(dir, "render"), jobs)
		batch := make([][]strike, 8)
		kit.Parallel(8, 4, func(i int) {
			k := start + i
			refs := kit.Map(kit.Range(0, 3), func(j int) []float64 { return readStrike(recording(dir, sound, k, j)) })
			h := partialsOf(refs, k)
			for j, x := range refs {
				target, gate, _ := mx100a.AnalyzeTail(recording(dir, sound, k, j), h)
				s := strike{key: k, vel: j, root: roots[k][j], rms: surveyLevels(x), reference: target, simulation: surveyBands(sounds[i][j], h), hz: h}
				s.error = kit.Sub(surveyLevels(sounds[i][j]), s.rms)
				for t, g := range gate {
					if math.IsNaN(g) {
						s.error[t] = g
					}
				}
				batch[i] = append(batch[i], s)
			}
		})
		for _, b := range batch {
			out = append(out, b...)
		}
	}
	tag := surveyTag(sound, prior)
	if !middle {
		saveSurvey(filepath.Join(dir, tag+".npz"), out)
	}
	fmt.Println(tag)
	for _, r := range [][2]int{{21, 47}, {48, 59}, {60, 83}, {84, 108}} {
		for _, t := range []float64{2, 3, 4, 4.9} {
			var e []float64
			low, high := 0., 0.
			for _, s := range out {
				if v := s.error[at(t)]; s.key >= r[0] && s.key <= r[1] && !math.IsNaN(v) {
					e = append(e, v)
					low += kit.Number(v < -3)
					high += kit.Number(v > 3)
				}
			}
			if n := float64(len(e)); n > 0 {
				fmt.Printf("%d %v %d [%.2f %.2f %.2f %.2f]\n", r[0], t, len(e), kit.Mean(kit.Abs(e)), kit.Median(e), low/n, high/n)
			}
		}
	}
	return out
}

func surveyTag(sound string, prior bool) string {
	if prior {
		return sound + "-prior"
	}
	return sound
}

func saveSurvey(path string, data []strike) {
	number := func(f func(s strike) int) kit.Array {
		return kit.Array{Shape: []int{len(data)}, Data: kit.Map(data, func(s strike) float64 { return float64(f(s)) }), Type: "<i8"}
	}
	rows := func(f func(s strike) []float64) kit.Array { return kit.NewArray(kit.Map(data, f)) }
	cube := func(f func(s strike) [][]float64) kit.Array { return newCube(kit.Map(data, f)) }
	kit.SaveNPZ(path, []string{"key", "vel", "root", "error", "ref", "sim", "hz", "rms"},
		number(func(s strike) int { return s.key }), number(func(s strike) int { return s.vel }),
		number(func(s strike) int { return s.root }), rows(func(s strike) []float64 { return s.error }),
		cube(func(s strike) [][]float64 { return s.reference }), cube(func(s strike) [][]float64 { return s.simulation }),
		rows(func(s strike) []float64 { return s.hz }), rows(func(s strike) []float64 { return s.rms }))
}

func loadSurvey(path string) []strike {
	z := kit.LoadNPZ(path)
	out := make([]strike, z["key"].Len())
	for i := range out {
		out[i] = strike{
			int(z["key"].Data[i]), int(z["vel"].Data[i]), int(z["root"].Data[i]), z["error"].At(i).Data, z["rms"].At(i).Data,
			z["ref"].At(i).Rows(), z["sim"].At(i).Rows(), z["hz"].At(i).Data,
		}
	}
	return out
}

// newCube stores equally sized matrices.
func newCube(x [][][]float64) kit.Array {
	a := kit.Array{Shape: []int{len(x), len(x[0]), len(x[0][0])}}
	for _, m := range x {
		a.Data = append(a.Data, kit.NewArray(m).Data...)
	}
	return a
}

func surveyStep(args []string) {
	kit.Args(args, 1, 1, "decay survey DIR")
	survey(args[0], c3, false, false)
	survey(args[0], kawai, false, false)
	survey(args[0], kawai, true, false)
}

// leastSquares returns the minimum-norm solution, ignoring directions below a
// relative singular value.
func leastSquares(a [][]float64, b []float64, cutoff float64) []float64 {
	var svd mat.SVD
	kit.Assert(svd.Factorize(kit.Dense(a), mat.SVDThin), "singular value decomposition failed")
	values := svd.Values(nil)
	var u, v mat.Dense
	svd.UTo(&u)
	svd.VTo(&v)
	x := make([]float64, len(a[0]))
	for j, s := range values {
		if s <= cutoff*values[0] {
			continue
		}
		c := 0.
		for i, y := range b {
			c += u.At(i, j) * y
		}
		for k := range x {
			x[k] += v.At(k, j) * c / s
		}
	}
	return x
}

// corrected removes the best combination of the design columns from y, fitted
// to the frames up to a time limit that are neither withheld nor early. The
// design returns its columns for a row of y and a time index.
func corrected(y [][]float64, design func(row, t int) []float64, limit float64) [][]float64 {
	var a [][]float64
	var b []float64
	for i, row := range y {
		for t, v := range row {
			if mx100a.TrackTimes[t] <= limit && !testTimes[t] && !earlyTimes[t] && !math.IsNaN(v) {
				a, b = append(a, design(i, t)), append(b, v)
			}
		}
	}
	x := make([]float64, len(design(0, 0)))
	if len(b) > 0 {
		x = leastSquares(a, b, 1e-8)
	}
	out := make([][]float64, len(y))
	for i, row := range y {
		out[i] = make([]float64, len(row))
		for t, v := range row {
			out[i][t] = v - kit.Dot(design(i, t), x)
		}
	}
	return out
}

// meanError is the mean magnitude of the observed cells at some times.
func meanError(rows [][]float64, use []bool) float64 {
	var e []float64
	for _, row := range rows {
		for t, v := range row {
			if use[t] {
				e = append(e, math.Abs(v))
			}
		}
	}
	return kit.NaNMean(e)
}

// capacity compares descriptive decay corrections on withheld time slices,
// without refitting banks.
func capacity(args []string) {
	kit.Args(args, 1, -1, "decay capacity DIR [SOUND...]")
	for _, name := range []string{c3, kawai, kawai + "-prior"} {
		studyCapacity(name, loadSurvey(filepath.Join(args[0], name+".npz")))
	}
	for _, name := range args[1:] {
		studyCapacity(name, survey(args[0], name, false, true))
	}
}

func studyCapacity(name string, all []strike) {
	var data []strike
	for _, s := range all {
		if s.key >= 60 && s.key <= 83 {
			data = append(data, s)
		}
	}
	fmt.Println(name)
	three := at(3)
	for _, use := range []func(s strike) bool{
		func(s strike) bool { return s.key == s.root },
		func(s strike) bool { return s.key != s.root },
		func(s strike) bool { return s.vel == 0 },
		func(s strike) bool { return s.vel == 1 },
		func(s strike) bool { return s.vel == 2 },
		func(s strike) bool { return s.rms[three] >= -40 },
	} {
		var e []float64
		for _, s := range data {
			if use(s) && !math.IsNaN(s.error[three]) {
				e = append(e, s.error[three])
			}
		}
		if len(e) == 0 {
			fmt.Println("no observations")
			continue
		}
		fmt.Printf("%d %.2f %.2f\n", len(e), kit.Mean(kit.Abs(e)), kit.Median(e))
	}
	low, high := 0, 0
	for _, s := range data {
		if s.error[three] < -3 {
			low++
		}
		if s.error[three] > 3 {
			high++
		}
	}
	fmt.Println("3s low/high", low, high)
	for _, model := range []bool{false, true} {
		// Paired comparisons only, with the same four reliable frames.
		var early, late, change []float64
		for _, s := range data {
			a, b, c, d := at(.5), at(1.5), at(2.4), at(4)
			if math.IsNaN(s.error[a] + s.error[b] + s.error[c] + s.error[d]) {
				continue
			}
			x := s.rms
			if model {
				x = kit.Added(s.rms, s.error)
			}
			early, late = append(early, x[a]-x[b]), append(late, (x[c]-x[d])/1.6)
			change = append(change, early[len(early)-1]-late[len(late)-1])
		}
		fmt.Printf("dB/s %d [%.2f %.2f %.2f]\n", len(early), kit.Median(early), kit.Median(late), kit.Median(change))
	}

	// A time hinge tests whether the slope needs to change after the first
	// second.
	since := func(start float64, t int) float64 { return max(mx100a.TrackTimes[t]-start, 0) }
	errors := kit.Map(data, func(s strike) []float64 { return s.error })
	for _, d := range []struct {
		columns func(row, t int) []float64
		limit   float64
		group   int
	}{
		{func(_, t int) []float64 { return []float64{0} }, 2, 3},
		{func(_, t int) []float64 { return []float64{since(.15, t)} }, 2, 3},
		{func(_, t int) []float64 { return []float64{since(.15, t)} }, 5, 3},
		{func(_, t int) []float64 { return []float64{since(.15, t), since(1, t)} }, 5, 3},
		{func(_, t int) []float64 { return []float64{since(.15, t), since(1, t)} }, 5, 1},
	} {
		var r [][]float64
		for i := 0; i < len(errors); i += d.group {
			r = append(r, corrected(errors[i:i+d.group], d.columns, d.limit)...)
		}
		fmt.Printf("broad %d %v %d %.2f %.2f %.2f\n", len(d.columns(0, 0)), d.limit, d.group,
			meanError(r, earlyTimes), meanError(r, testTimes), meanError(r, times(3)))
	}

	// Evaluate strong partial shapes relative to their own 350 ms values.
	const orders = 6
	anchor, strong := at(.35), 0
	shapes := make([][]float64, 0, len(data)*orders) // strike and partial, then time
	for _, s := range data {
		for o := range orders {
			a, b := kit.Column(s.reference, o), kit.Column(s.simulation, o)
			row := kit.Fill(len(a), math.NaN())
			if a[anchor] > -35 && b[anchor] > -45 && !math.IsNaN(a[at(2)]+a[at(2.8)]+a[at(3.5)]) {
				strong++
				for t := range row {
					row[t] = (b[t] - a[t]) - (b[anchor] - a[anchor])
				}
			}
			shapes = append(shapes, row)
		}
	}
	// The design row counts partials of the three strikes of one key.
	for _, columns := range []func(key, row, t int) []float64{
		func(_, _, t int) []float64 { return []float64{0} },
		func(_, _, t int) []float64 { return []float64{since(.35, t)} },
		func(key, row, t int) []float64 {
			f := data[3*key+row/orders].hz[row%orders] / 1000
			return []float64{since(.35, t), since(.35, t) * f * f / (1 + f*f)}
		},
		func(_, row, t int) []float64 {
			x := make([]float64, orders)
			x[row%orders] = since(.35, t)
			return x
		},
		func(_, _, t int) []float64 { return []float64{since(.35, t), since(1, t)} },
		func(_, row, t int) []float64 {
			x := make([]float64, 2*orders)
			x[row%orders*2], x[row%orders*2+1] = since(.35, t), since(1, t)
			return x
		},
	} {
		var r [][]float64
		for key := range len(data) / 3 {
			rows := shapes[3*orders*key : 3*orders*(key+1)]
			r = append(r, corrected(rows, func(row, t int) []float64 { return columns(key, row, t) }, 5)...)
		}
		usable := 0
		for _, row := range r {
			for t, v := range row {
				if testTimes[t] && !math.IsNaN(v) {
					usable++
				}
			}
		}
		fmt.Printf("partials %d %d %d %.2f %.2f\n", len(columns(0, 0, 0)), strong, usable, meanError(r, earlyTimes), meanError(r, testTimes))
	}
}

func readText(path string) string { return string(kit.Must(os.ReadFile(path))) }

// keyboardTimes are the centers of successive 200 ms frames of the keyboard
// study.
var keyboardTimes = kit.Map(kit.Range(0, 60), func(i int) float64 { return float64(2*i+1) / 10 })
