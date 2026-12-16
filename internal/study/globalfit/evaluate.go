package globalfit

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// reference reads the first second of the recordings. Above C7 the second
// layer stands in for the quiet one.
func reference(dir string) [][][]float64 {
	a := kit.LoadNPY(filepath.Join(dir, "raw.npy"))
	out := make([][][]float64, a.Len())
	for i := range out {
		for _, x := range a.At(i).Rows() {
			out[i] = append(out[i], x[:48000])
		}
		if i >= held {
			out[i][0] = out[i][1]
		}
	}
	return out
}

// attackRMS is the level of the first 200 ms.
func attackRMS(x []float64) float64 { return kit.RMS(x[:9600]) }

// FrameSpectra returns the lower 1024 magnitudes of 4096-sample Hann frames
// with half overlap.
func FrameSpectra(x []float64) [][]float64 {
	var out [][]float64
	for i := 0; i+4096 <= len(x); i += 2048 {
		out = append(out, kit.Map(kit.Spectrum(x[i:i+4096], kit.Hann(4096))[:1024], math.Sqrt))
	}
	return out
}

// spectralErrors compares frames after matching the level of each strike.
func spectralErrors(ref, y []float64) []float64 {
	a := FrameSpectra(kit.Scaled(ref, 1/attackRMS(ref)))
	b := FrameSpectra(kit.Scaled(y, 1/attackRMS(y)))
	out := make([]float64, len(a))
	for i := range a {
		out[i] = kit.Norm(kit.Sub(a[i], b[i])) / max(1, kit.Norm(a[i]))
	}
	return out
}

// compare returns the errors per key, layer and frame.
func compare(ref, y [][][]float64) [][][]float64 {
	out := make([][][]float64, len(y))
	kit.Parallel(len(y), 4, func(i int) {
		for j := range y[i] {
			out[i] = append(out[i], spectralErrors(ref[i][j], y[i][j]))
		}
	})
	return out
}

// evaluate compares global retuning with independent fits.
func evaluate(args []string) {
	kit.Args(args, 1, 1, "global evaluate DIR")
	dir := args[0]
	ref := reference(dir)
	load := func(name string) [][][]float64 { return nested(kit.LoadNPY(filepath.Join(dir, name+".npy"))) }
	report := func(model, name string, y [][][]float64) [][][]float64 {
		e := compare(ref, y)
		a := flat(e)
		a.Type = "<f8"
		kit.SaveNPY(filepath.Join(dir, model+"-"+name+"-errors.npy"), a)
		var anchors, layer, attack []float64
		for i, k := range e {
			anchors = append(append(append(anchors, k[0]...), k[2]...), k[3]...)
			if i < held {
				layer, attack = append(layer, k[1]...), append(attack, k[1][:2]...)
			}
		}
		fmt.Printf("%s %s anchor/held/held attack %.5f %.5f %.5f\n", model, name, kit.Mean(anchors), kit.Mean(layer), kit.Mean(attack))
		return e
	}

	origin := tunings(Bank("dwg", "meta-upright"))
	shared := smoothTunings(origin, nil)
	// Regularize only 10% toward the trend, and cap the displacement.
	local := make([]tuning, len(origin))
	for i, o := range origin {
		for c, limit := range []float64{.5, .05} {
			local[i][c] = o[c] + kit.Clip(.1*(shared[i][c]-o[c]), -limit, limit)
		}
	}
	for _, m := range models {
		base := report(m, "original", load(m+"-original"))
		if m == "dwg" {
			rotated := report(m, "rotated", load("rotated"))
			fallback := report(m, "fallback", load("fallback"))
			countWins("rotate", rotated, base)
			countWins("fallback", fallback, rotated)
		}
		notes := Bank(m, "meta-upright")
		for _, v := range []struct {
			name string
			goal []tuning
		}{{"shared", shared}, {"local", local}} {
			y := strikes(dir, m, warp(m, notes, origin, v.goal), 48000, recorded, false)
			kit.SaveNPY(filepath.Join(dir, m+"-"+v.name+".npy"), flat(y))
			report(m, v.name, y)
		}
	}
}

func countWins(name string, a, b [][][]float64) {
	wins, losses, largest := 0, 0, 0.
	for i := range held {
		d := kit.Mean(kit.Sub(a[i][1], b[i][1]))
		if d < -1e-6 {
			wins++
		}
		if d > 1e-6 {
			losses++
		}
		largest = max(largest, math.Abs(d))
	}
	fmt.Println(name, "wins losses largest abs", wins, losses, largest)
}

// heldout compares estimates for missing keys without seeing any layer of the
// missing pitch.
func heldout(args []string) {
	kit.Args(args, 1, 1, "global heldout DIR")
	x := reference(args[0])
	level := func(i, j int) float64 { return kit.DB20(attackRMS(x[i][j])) }
	loudest := math.Inf(-1)
	for i := range x {
		loudest = max(loudest, level(i, 3))
	}
	show := func(name string, amplitude func(i int) float64) {
		diff := make([]float64, held)
		for i := range diff {
			diff[i] = kit.DB20(amplitude(i)/Headroom) - (level(i, 1) - loudest)
		}
		middle := kit.Median(diff)
		spread := kit.Map(diff, func(v float64) float64 { return math.Abs(v - middle) })
		fmt.Printf("%s absolute median/p90, centered median [%.3f %.3f] %.3f\n", name,
			kit.Percentile(kit.Abs(diff), 50), kit.Percentile(kit.Abs(diff), 90), kit.Median(spread))
	}
	show("fixed", func(int) float64 { return .405 * Headroom })
	for _, l := range velocityLaws(x) {
		show(l.name, func(i int) float64 { return l.goal[i][55] })
	}

	var levels, decays, centroids, tilts, shares [][]float64
	for i := range held {
		var lv, dc, ce, up []float64
		for _, j := range []int{0, 2, 3} {
			s := x[i][j]
			lv = append(lv, level(i, j))
			dc = append(dc, kit.DB20(kit.RMS(s[9600:19200])/attackRMS(s)))
			power := kit.Spectrum(s[:9600], kit.Hann(9600))
			f0 := kit.PitchHz(Low + i)
			total, moment, high := kit.Sum(power), 0., 0.
			for b, p := range power {
				moment += p * float64(5*b)
				if float64(5*b)/f0 >= 3.5 {
					high += p
				}
			}
			ce = append(ce, math.Log2(moment/total/f0))
			up = append(up, kit.DB10(high/total+1e-5))
		}
		levels, decays, centroids = append(levels, lv), append(decays, dc), append(centroids, ce)
		tilts, shares = append(tilts, []float64{ce[2] - ce[0]}), append(shares, up)
	}
	trend("level dB", levels, 2)
	trend("decay dB", decays, 2)
	trend("centroid octaves", centroids, .15)
	trend("hard-soft octaves", tilts, .15)
	trend("upper partial share dB", shares, 3)
}

func trend(name string, rows [][]float64, scale float64) {
	var errs [3][]float64
	for _, y := range kit.Transpose(rows) {
		for i := 1; i < len(y)-1; i++ {
			for e, v := range estimates(y, i, scale) {
				errs[e] = append(errs[e], math.Abs(v-y[i]))
			}
		}
	}
	fmt.Printf("%s flat/adjacent/trend MAE (median) %.4f %.4f %.4f\n", name, kit.Median(errs[0]), kit.Median(errs[1]), kit.Median(errs[2]))
}

// verify replays the saved study banks and summarizes withheld strikes.
func verify(args []string) {
	kit.Args(args, 1, 1, "global verify DIR")
	dir := args[0]
	ref := reference(dir)
	loudest := 0.
	for i := range ref {
		loudest = max(loudest, attackRMS(ref[i][3]))
	}
	withheld := make([][][]float64, held)
	for i := range withheld {
		withheld[i] = ref[i][1:2]
	}
	var table [][]any
	for _, m := range models {
		notes := notesOf(kit.ReadObject(filepath.Join(dir, m+"-study.json.gz")))[:held]
		fitted := strikes(dir, m, notes, 48000, []int{56}, false)
		original := nested(kit.LoadNPY(filepath.Join(dir, m+"-original.npy")))[:held]
		for i := range original {
			original[i] = original[i][1:2]
		}
		measure := func(y [][][]float64) (level, spectrum []float64) {
			for i, e := range compare(withheld, y) {
				goal := kit.DB20(attackRMS(withheld[i][0]) / loudest)
				level = append(level, math.Abs(kit.DB20(attackRMS(y[i][0])/Headroom)-goal))
				spectrum = append(spectrum, kit.Mean(e[0]))
			}
			return level, spectrum
		}
		level0, spectrum0 := measure(original)
		level1, spectrum1 := measure(fitted)
		wins := 0
		for i := range held {
			if level1[i] < level0[i] {
				wins++
			}
			table = append(table, []any{m, Low + i, level0[i], level1[i], spectrum0[i], spectrum1[i]})
		}
		worst := kit.ArgMax(level1)
		fmt.Println(m, "level median, wins, worst fitted key/dB", kit.Median(level0), kit.Median(level1), wins, Low+worst, level1[worst])
		fmt.Println(m, "mean spectrum", kit.Mean(spectrum0), kit.Mean(spectrum1))
		kit.Assert(kit.Median(level1) < kit.Median(level0) && kit.Mean(spectrum1) <= kit.Mean(spectrum0)+.001, "%s: study regression", m)
	}
	kit.WriteTable(filepath.Join(dir, "withheld.csv"),
		[]string{"model", "midi", "original_db_error", "fitted_db_error", "original_spectrum", "fitted_spectrum"}, table)
}

func noteFile(dir, name string, n int) string {
	return filepath.Join(dir, name, strconv.Itoa(n)+".json")
}
