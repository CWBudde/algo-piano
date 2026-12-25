package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Do the top keys share one low knock? At ff the recordings of 98 and 101
// hold nearly the same low sound, and the model misses it.
//
// Take the later low band of 88, 93, 98 and 101, without mechanics. For each
// dynamic fit one pattern over time and frequency to three keys, with one
// level per key, and predict the fourth. Its own recording sets one level
// and nothing else. The rest of the sound comes from the model. Bins that
// none of the three keys covers keep the model too.
//
// The keys share a knock if all points hold.
//
//  1. On every key at mf and ff the pattern is closer than the low sound of
//     the model with the best level of its own.
//  2. On 98 and 101 at mf and ff the later low part of the distance falls by
//     at least a third against the model as it is.
//  3. There the pattern is also closer than its own smoothed version.
//
// The model is worse than chance there, so any sound with about the right
// envelope could meet the first two. The third asks for the detail that
// makes it one knock. Smoothing is a strong rival, since the mean magnitude
// is the best guess for a random one.
//
// At pp the background limits what can be seen, so it decides nothing. The
// rule was fixed before any score here, but the comparison of neighbours in
// the background study was known. The model is scored on heard strikes only,
// which favours it.
const (
	knockFall = 1. / 3
	knockBlur = 8 // bins to each side, 94 Hz
)

// knockLow is one recording's low band in the later frames, the mean of both
// views. Weight is that of each frame in the distance.
type knockLow struct {
	k      calibration
	z      [][]float64
	weight []float64
}

func newKnockLow(k calibration, ref view) knockLow {
	kit.Assert(!campaignExclude(k.Key), "reserved key")
	x := knockLow{k: k}
	for i := 2; i < len(ref.mono); i++ {
		var row []float64
		for j, a := range ref.mono[i] {
			if limitsBand(k, j) == 0 {
				row = append(row, (a+ref.power[i][j])/2)
			}
		}
		x.z = append(x.z, row)
		x.weight = append(x.weight, 1/math.Pow(max(1, kit.Norm(ref.mono[i])), 2))
	}
	return x
}

// knockFit alternates between the pattern and the levels. Each bin uses the
// keys whose band reaches it.
func knockFit(x []knockLow) (pattern [][]float64) {
	level, weight := make([]float64, len(x)), make([]float64, len(x))
	for n, a := range x {
		var e float64
		for i := range a.z {
			// Compare levels where all keys have a low band, on the scale of
			// the frames, so that no key dominates through its gain.
			e += kit.Power(a.z[i][:len(x[0].z[i])])
		}
		level[n] = math.Sqrt(e)
		for i := range a.z {
			weight[n] += a.weight[i] * kit.Power(a.z[i])
		}
	}
	for range 200 {
		pattern = nil
		for i := range x[0].z {
			bins := 0
			for _, a := range x {
				bins = max(bins, len(a.z[i]))
			}
			row := make([]float64, bins)
			for j := range row {
				var up, down float64
				for n, a := range x {
					if j < len(a.z[i]) {
						w := a.weight[i] / weight[n]
						up, down = up+w*level[n]*a.z[i][j], down+w*level[n]*level[n]
					}
				}
				row[j] = up / down
			}
			pattern = append(pattern, row)
		}
		for n, a := range x {
			var up, down float64
			for i, r := range a.z {
				for j, v := range r {
					up, down = up+a.weight[i]*v*pattern[i][j], down+a.weight[i]*pattern[i][j]*pattern[i][j]
				}
			}
			level[n] = up / down
		}
	}
	return
}

func knockSmooth(z [][]float64) (out [][]float64) {
	for _, r := range z {
		row := make([]float64, len(r))
		for j := range row {
			row[j] = kit.Mean(r[max(0, j-knockBlur):min(len(r), j+knockBlur+1)])
		}
		out = append(out, row)
	}
	return
}

// knockPart is the later low part and the whole distance after the pattern,
// scaled by gain, has replaced the low band of the model z.
func knockPart(k calibration, z [][]float64, ref view, pattern [][]float64, gain float64) (low, all float64) {
	for i := range z {
		for _, r := range [][]float64{ref.mono[i], ref.power[i]} {
			var sum, total float64
			for j, a := range z[i] {
				band := limitsBand(k, j)
				if i > 1 && band == 0 && pattern != nil && j < len(pattern[i-2]) {
					a = gain * pattern[i-2][j]
				}
				d := (a - r[j]) * (a - r[j])
				total += d
				if i > 1 && band == 0 {
					sum += d
				}
			}
			norm := 44 * max(1, kit.Norm(r)) * math.Sqrt(total)
			low, all = low+sum/norm, all+total/norm
		}
	}
	return
}

// knockBest sets the one level that the predicted recording may choose.
func knockBest(k calibration, z [][]float64, ref view, pattern [][]float64) (low, all, gain float64) {
	var a, b float64
	x := newKnockLow(k, ref)
	for i, r := range x.z {
		for j := range min(len(r), len(pattern[i])) {
			a, b = a+x.weight[i]*r[j]*pattern[i][j], b+x.weight[i]*pattern[i][j]*pattern[i][j]
		}
	}
	center, step := kit.DB20(a/b), 1.
	low = math.Inf(1)
	for range 3 {
		best := center
		for n := -20; n <= 20; n++ {
			db := center + float64(n)*step
			g := kit.FromDB(db)
			if l, t := knockPart(k, z, ref, pattern, g); l < low {
				low, all, gain, best = l, t, g, db
			}
		}
		center, step = best, step/10
	}
	return
}

func TestKnockShared(t *testing.T) {
	in, d := lawData(t)
	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true })
	at := func(key, l int) knockLow {
		n := slices.IndexFunc(d.Seed, func(k calibration) bool { return k.Key == key })
		return newKnockLow(calibration{Key: key, Hz: d.Seed[n].Hz}, view{d.Targets[key][l].Mono, d.Targets[key][l].Power})
	}
	rows := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0)/2, func(n int) {
		f := fits[n]
		state := limitsRead[secondState](f.path(in.dir))
		c := &state.Chains[omitBest(state.Chains)[0]]
		f.check(c)
		p := c.Keys[0]
		w := f.worker(p)
		defer w.close()
		k := p.X.K
		var heard float64
		for l, v := range grandGrid {
			if v == f.run.Held {
				continue
			}
			ref := view{d.Targets[k.Key][l].Mono, d.Targets[k.Key][l].Power}
			y := w.bench.render(p.X, v)
			z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
			low, all := knockPart(k, z, ref, nil, 1)
			heard += all / 2
			var others []knockLow
			near, gap := 0, 99
			for _, o := range secondKeys {
				if o == k.Key {
					continue
				}
				others = append(others, at(o, l))
				if g := max(o-k.Key, k.Key-o); g < gap {
					near, gap = o, g
				}
			}
			shared := knockFit(others)
			var mean, own [][]float64
			for i := range shared {
				row := make([]float64, len(shared[i]))
				for j := range row {
					var e, count float64
					for _, o := range others {
						if j < len(o.z[i]) {
							level := o.z[i][j] / math.Sqrt(kit.Power(o.z[0][:len(others[0].z[0])]))
							e, count = e+level*level, count+1
						}
					}
					row[j] = math.Sqrt(e / count)
				}
				mean = append(mean, row)
				own = append(own, z[i+2][:len(shared[i])])
			}
			row := fmt.Sprintf("%d,%d,%d,%d,%.12g,%.12g", k.Key, f.run.Held, f.run.Stream, v, low, all)
			// The model may choose its level in the same bins as the pattern.
			for _, x := range [][][]float64{own, shared, knockSmooth(shared), mean, at(near, l).z} {
				a, b, g := knockBest(k, z, ref, x)
				row += fmt.Sprintf(",%.12g,%.12g,%.9g", a, b, kit.DB20(g))
			}
			rows[n] += row + "\n"
		}
		kit.Assert(math.Abs(heard-c.objective()) < 1e-6, "knock objective")
	})
	feltWrite(in.dir, "knock", "Key,Held,Stream,Velocity,Low,All,LevelLow,LevelAll,LevelGain,SharedLow,SharedAll,SharedGain,SmoothLow,SmoothAll,SmoothGain,MeanLow,MeanAll,MeanGain,NearLow,NearAll,NearGain", rows)
}

// The keys share a knock. Is it one physical source? The hammer drives the
// knock of the model, so a linear one must keep its pattern when the strike
// gets louder and grow with the hammer. Both points must hold.
//
//  1. One pattern for mf and ff together, from three keys, still meets the
//     first two points of the shared knock.
//  2. From pp to mf and from pp to ff the low sound of the four keys grows
//     like the momentum of the hammer or like its energy, within 3 dB RMS.
//     An amplitude that follows the energy grows twice as many decibels.
//
// The hammer speeds are those of the fits, as real ones are unknown. The
// level is that of the five first later frames, where even pp lies far above
// the background, in the band that all four keys have. The rule was fixed
// after the shared knock had passed and with rough levels known from the
// background study. Cross takes the pattern of the other loud strike alone
// and decides nothing.
const knockGrowth = 3

func TestKnockSource(t *testing.T) {
	in, d := lawData(t)
	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true })
	at := func(key, l int) knockLow {
		n := slices.IndexFunc(d.Seed, func(k calibration) bool { return k.Key == key })
		return newKnockLow(calibration{Key: key, Hz: d.Seed[n].Hz}, view{d.Targets[key][l].Mono, d.Targets[key][l].Power})
	}
	opening := map[[2]int]float64{}
	for _, r := range kit.ReadCSV("background-study/levels.csv") {
		opening[[2]int{r.Int("Key"), r.Int("Velocity")}] = r.Float("Opening")
	}
	bins := len(at(secondKeys[0], 0).z[0])
	var growth []string
	for _, key := range secondKeys {
		for l, v := range grandGrid {
			var e float64
			for _, r := range d.Targets[key][l].Mono[2:7] {
				e += kit.Energy(r[:bins]) / 5
			}
			for _, f := range fits {
				if f.run.Key != key || f.run.Held == v {
					continue
				}
				state := limitsRead[secondState](f.path(in.dir))
				k := state.Chains[omitBest(state.Chains)[0]].Keys[0].X.K
				growth = append(growth, fmt.Sprintf("%d,%d,%d,%d,%.9g,%.9g,%.9g\n", key, f.run.Held, f.run.Stream, v, opening[[2]int{key, v}]+kit.DB10(e), oldSpeed(k, v), k.Mass))
			}
		}
	}
	feltWrite(in.dir, "growth", "Key,Held,Stream,Velocity,Level,Speed,Mass", growth)

	rows := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0)/2, func(n int) {
		f := fits[n]
		state := limitsRead[secondState](f.path(in.dir))
		p := state.Chains[omitBest(state.Chains)[0]].Keys[0]
		w := f.worker(p)
		defer w.close()
		k := p.X.K
		v := 207 - f.run.Held // the heard one of mf and ff
		l := slices.Index(grandGrid, v)
		ref := view{d.Targets[k.Key][l].Mono, d.Targets[k.Key][l].Power}
		y := w.bench.render(p.X, v)
		z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
		low, all := knockPart(k, z, ref, nil, 1)
		var both, cross []knockLow
		for _, o := range secondKeys {
			if o != k.Key {
				both = append(both, at(o, 1), at(o, 2))
				cross = append(cross, at(o, 3-l))
			}
		}
		row := fmt.Sprintf("%d,%d,%d,%d,%.12g,%.12g", k.Key, f.run.Held, f.run.Stream, v, low, all)
		for _, x := range [][][]float64{knockFit(both), knockFit(cross)} {
			a, b, g := knockBest(k, z, ref, x)
			row += fmt.Sprintf(",%.12g,%.12g,%.9g", a, b, kit.DB20(g))
		}
		rows[n] = row + "\n"
	})
	feltWrite(in.dir, "source", "Key,Held,Stream,Velocity,Low,All,OneLow,OneAll,OneGain,CrossLow,CrossAll,CrossGain", rows)
}

// Where is the knock of the model wrong? Compare its low sound with the
// recording in thirds of an octave, over the first and the last five of the
// later frames. Added after both verdicts. Decides nothing.
func TestKnockShape(t *testing.T) {
	in, d := lawData(t)
	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true })
	rows := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0)/2, func(n int) {
		f := fits[n]
		state := limitsRead[secondState](f.path(in.dir))
		p := state.Chains[omitBest(state.Chains)[0]].Keys[0]
		w := f.worker(p)
		defer w.close()
		for l, v := range grandGrid {
			if v == f.run.Held {
				continue
			}
			y := w.bench.render(p.X, v)
			ref, z := d.Targets[f.run.Key][l].Mono, globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
			for band := 0; ; band++ {
				hz := 160 * math.Exp2(float64(band)/3)
				if hz*math.Cbrt(2) > p.X.K.Hz/math.Sqrt2 {
					break
				}
				level := func(z [][]float64) float64 {
					var e float64
					for _, r := range z {
						for j, a := range r {
							if h := float64(j) * 48000 / 4096; h >= hz && h < hz*math.Cbrt(2) {
								e += a * a / float64(len(z))
							}
						}
					}
					return kit.DB10(e)
				}
				rows[n] += fmt.Sprintf("%d,%d,%d,%d,%d,%.9g,%.9g,%.9g,%.9g\n", f.run.Key, f.run.Held, f.run.Stream, v, band, level(ref[2:7]), level(ref[17:]), level(z[2:7]), level(z[17:]))
			}
		}
	})
	feltWrite(in.dir, "shape", "Key,Held,Stream,Velocity,Band,Early,Late,ModelEarly,ModelLate", rows)
}

// Three keys with one random knock predict a fourth. Three independent
// sounds with the same envelope do no better than their smoothed version.
func TestKnock(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	hz := []float64{1319, 1760, 2349, 2794}
	sound := func(share float64) (x []knockLow, refs []view) {
		common := make([]float64, frames)
		for i := range common {
			common[i] = rng.NormFloat64()
		}
		for n, f := range hz {
			y := make([]float64, frames)
			for i := range y {
				y[i] = float64(n+1) * math.Exp(-float64(i)/12000) * (share*common[i] + math.Sqrt(1-share*share)*rng.NormFloat64())
			}
			z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
			refs = append(refs, view{z, z})
			x = append(x, newKnockLow(calibration{Key: secondKeys[n], Hz: f}, refs[n]))
		}
		return
	}
	for _, share := range []float64{1, 0} {
		x, refs := sound(share)
		k := x[2].k
		model := kit.Map(refs[2].mono, func(r []float64) []float64 { return kit.Scaled(r, .1) })
		plain, all := knockPart(k, model, refs[2], nil, 1)
		quiet := make([]float64, frames)
		for i := range quiet {
			quiet[i] = rng.NormFloat64()
		}
		parts := limitsParts(k, quiet, refs[2])
		low, whole := knockPart(k, globalfit.FrameSpectra(kit.Scaled(quiet, 1/kit.RMS(quiet[:9600]))), refs[2], nil, 1)
		if math.Abs(low-parts[3]) > 1e-9 || math.Abs(whole-kit.Sum(parts[:])) > 1e-9 || plain >= all {
			t.Fatal(low, whole, parts)
		}
		pattern := knockFit([]knockLow{x[0], x[1], x[3]})
		low, _, _ = knockBest(k, model, refs[2], pattern)
		smooth, _, _ := knockBest(k, model, refs[2], knockSmooth(pattern))
		if share == 1 && low > 1e-3*plain || share == 0 && low < smooth {
			t.Fatal(share, plain, low, smooth)
		}
	}
}
