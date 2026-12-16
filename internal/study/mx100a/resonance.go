package mx100a

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/pnc"
)

// cell is one harmonic band of one key and layer.
type cell struct{ key, layer, order int }

func (c cell) hz() float64 { return kit.PitchHz(c.key) * float64(c.order) }

// bandFeatures holds level and the losses after 200 and 600 ms per band.
type bandFeatures map[cell][3]float64

// measureBands covers twelve orders in the given keys.
func measureBands(outer, middle string, keys []int) bandFeatures {
	out := bandFeatures{}
	for _, k := range keys {
		folder := outer
		if k >= 48 && k <= 83 {
			folder = middle
		}
		for v, x := range layers(folder, k) {
			var level [3][12]float64
			first := 0.0
			for w, at := range []int{0, 1, 3} {
				power := kit.Cumulative(kit.Spectrum(x[9600*at:9600*(at+1)], kit.Hann(9600)))
				if w == 0 {
					first = power[2400]
				}
				edge := func(o int) int {
					return min(len(power)-1, int(math.Ceil((float64(o)+.5)*kit.PitchHz(k)/5)))
				}
				for o := range 12 {
					level[w][o] = kit.DB10((power[edge(o+1)]-power[edge(o)])/first + 1e-6)
				}
			}
			for o := range 12 {
				out[cell{k, v, o + 1}] = [3]float64{max(-40, level[0][o]), level[0][o] - level[1][o], level[0][o] - level[2][o]}
			}
		}
	}
	return out
}

// transferBands predicts the test cells from a prior and the residuals at the
// training cells, with one curve over frequency per layer and feature: the
// prior alone, a common offset, local smoothing, and both.
func transferBands(observed, prior bandFeatures, train, test []cell) [4][][3]float64 {
	var out [4][][3]float64
	for m := range out {
		out[m] = kit.Map(test, func(c cell) [3]float64 { return prior[c] })
	}
	for f := range 3 {
		for v := range 3 {
			floor := -25.
			if f == 0 {
				floor = -40
			}
			var hz, delta []float64
			for _, c := range train {
				if c.layer == v && observed[c][0] > floor {
					hz = append(hz, c.hz())
					delta = append(delta, observed[c][f]-prior[c][f])
				}
			}
			center := kit.Median(delta)
			for i, c := range test {
				if c.layer != v {
					continue
				}
				total, sum, centered := 2., 0., 0. // two pseudo-observations at zero
				for j := range hz {
					d := math.Log2(c.hz()/hz[j]) / .33
					w := math.Exp(-.5 * d * d)
					total += w
					sum += w * delta[j]
					centered += w * (delta[j] - center)
				}
				out[1][i][f] += center
				out[2][i][f] += sum / total
				out[3][i][f] += center + centered/total
			}
		}
	}
	return out
}

// bandErrors holds the absolute errors of eight methods per feature. NaN
// marks losses of weak bands.
type bandErrors [8][3]float64

func scoreBands(observed, donor, ensemble bandFeatures, train, test []cell) []bandErrors {
	out := make([]bandErrors, len(test))
	for b, prior := range []bandFeatures{donor, ensemble} {
		for m, pred := range transferBands(observed, prior, train, test) {
			for i, c := range test {
				p := pred[i]
				p[0] = kit.Clip(p[0], -40, 0)
				for f := range p {
					out[i][4*b+m][f] = math.Abs(p[f] - observed[c][f])
					if f > 0 && observed[c][0] <= -25 {
						out[i][4*b+m][f] = math.NaN()
					}
				}
			}
		}
	}
	return out
}

func reportBands(label any, errors []bandErrors) {
	if len(errors) == 0 {
		return
	}
	strong := 0
	for _, e := range errors {
		strong += int(kit.Number(!math.IsNaN(e[0][1])))
	}
	fmt.Println(label, len(errors), strong)
	for f, name := range []string{"level", "loss200", "loss600"} {
		fmt.Print(name)
		for m := range 8 {
			fmt.Printf(" %.3f", kit.NaNMean(kit.Map(errors, func(e bandErrors) float64 { return e[m][f] })))
		}
		fmt.Println()
	}
}

// reportTiming compares losses of raw and filtered takes of the six keys.
func reportTiming(disk2 string) {
	type take struct {
		key    int
		anchor bool
		losses [2][]float64
	}
	losses := func(x []float64) []float64 {
		power := blockPower(x[:48000], 2400)
		return kit.Map(power, func(p float64) float64 { return kit.DB10(power[1] / p) })
	}
	var rows []take
	for _, n := range []string{"A2", "C3", "E3", "A3", "C4", "E4"} {
		k := observedKeys[len(rows)/7]
		z := kit.LoadNPZ(filepath.Join(disk2, n+".npz"))
		for i, v := range z["v"].Ints() {
			raw := z["x"].At(i).Data
			filtered := pnc.Clean(raw)
			start := max(0, pnc.Onset(filtered)-384)
			layer := slices.Index([]int{30, 60, 90}, v)
			r := take{k, layer >= 0, [2][]float64{losses(raw[start:]), losses(filtered[start:])}}
			rows = append(rows, r)
			if layer >= 0 {
				pcm := losses(wav(filepath.Join(disk2, "I/src"), k, layer))
				kit.Assert(kit.Peak(kit.Sub(pcm[:7], r.losses[1][:7])) < .1, "key %d: prepared recording differs", k)
			}
		}
	}
	kit.Assert(len(rows) == 42, "expected 42 takes, got %d", len(rows))
	report := func(label any, keep func(take) bool) {
		for j, name := range []string{"raw", "filtered"} {
			var group [][]float64
			var crossing []float64
			for _, r := range rows {
				if !keep(r) {
					continue
				}
				group = append(group, r.losses[j])
				at := math.Inf(1)
				for i := len(r.losses[j]) - 1; i >= 2; i-- {
					if r.losses[j][i] >= 15 {
						at = float64(50 * i)
					}
				}
				crossing = append(crossing, at)
			}
			fmt.Println(label, name, "loss", kit.Map(kit.Range(2, 7), func(i int) float64 {
				return kit.Decimals(kit.Median(kit.Column(group, i)), 2)
			}), "first 15dB", percentiles(crossing, 0, 50, 100))
		}
	}
	report("all", func(take) bool { return true })
	report("anchors", func(r take) bool { return r.anchor })
	report("withheld", func(r take) bool { return !r.anchor })
	for _, k := range observedKeys {
		report(k, func(r take) bool { return r.key == k })
	}
}

// studyResonance scores the transfer of band levels and losses across pianos.
func studyResonance(args []string) {
	kit.Args(args, 7, 7, "mx100a resonance OUTER STEINWAY C5 C3 KAWAI META MX")
	middle := args[1:]
	reportTiming(filepath.Dir(filepath.Dir(middle[5])))
	outer := []string{filepath.Join(args[0], "I/src"), filepath.Join(args[0], "S/src"), middle[2], middle[3], middle[4], middle[5]}
	names := append(slices.Clone(libraries), target)
	data := map[string]bandFeatures{}
	for i, n := range names {
		data[n] = measureBands(outer[i], middle[i], keysOf(n))
	}
	var cells []cell // in the order key, layer, harmonic
	for k := low; k <= high; k++ {
		for v := range 3 {
			for o := 1; o <= 12; o++ {
				if c := (cell{k, v, o}); c.hz() <= 7000 {
					cells = append(cells, c)
				}
			}
		}
	}
	where := func(keep func(c cell) bool) []cell {
		return slices.DeleteFunc(slices.Clone(cells), func(c cell) bool { return !keep(c) })
	}
	ensemble := func(names []string) bandFeatures {
		out := bandFeatures{}
		for _, c := range cells {
			var m [3]float64
			for f := range m {
				m[f] = kit.Median(kit.Map(names, func(n string) float64 { return data[n][c][f] }))
			}
			out[c] = m
		}
		return out
	}
	fmt.Println("counts: level, loss. MAE: donor +bias +smooth +both | median +bias +smooth +both")
	seen := func(c cell) bool { return measuredKey(c.key) }
	rows := kit.ReadCSV(here("validation.csv"))
	var tests []cell
	var errors []bandErrors
	for _, n := range libraries {
		donor := ""
		keys := map[int]bool{}
		for _, r := range rows {
			if r.Text("target") == n {
				kit.Assert(donor == "" || donor == r.Text("donor"), "%s: several donors", n)
				donor = r.Text("donor")
				keys[r.Int("key")] = true
				kit.Assert(!measuredKey(r.Int("key")), "measured key in the test set")
			}
		}
		test := where(func(c cell) bool { return keys[c.key] })
		e := scoreBands(data[n], data[donor], ensemble(without(libraries, n)), where(seen), test)
		reportBands(n, e)
		tests, errors = append(tests, test...), append(errors, e...)
	}
	var own []bandErrors
	others := ensemble(libraries)
	for _, k := range observedKeys {
		test := where(func(c cell) bool { return c.key == k })
		train := where(func(c cell) bool { return measuredKey(c.key) && c.key != k })
		own = append(own, scoreBands(data[target], data[upright], others, train, test)...)
		var a, b []float64
		for _, c := range test {
			if x := data[target][c]; x[0] > -25 {
				a, b = append(a, x[1]), append(b, x[2])
			}
		}
		fmt.Println(k, len(a), kit.Decimals(kit.Median(a), 2), kit.Decimals(kit.Median(b), 2))
	}
	reportBands(target, own)
	reportBands("all", errors)
	for _, r := range [][2]int{{21, 47}, {48, 83}, {84, 108}} {
		var region []bandErrors
		for i, c := range tests {
			if c.key >= r[0] && c.key <= r[1] {
				region = append(region, errors[i])
			}
		}
		reportBands(r[0], region)
	}
}

// Steps maps the step names of "studies mx100a" to their implementations.
var Steps = map[string]func(args []string){
	"fit":              fit,
	"scale":            studyScale,
	"attack":           studyAttack,
	"score":            studyScore,
	"playback":         studyPlayback,
	"resonance":        studyResonance,
	"continuous":       fitContinuous,
	"check-continuous": checkContinuous,
	"long-decay":       fitDecay,
	"decay-check":      checkDecay,
	"compare":          comparePage,
}
