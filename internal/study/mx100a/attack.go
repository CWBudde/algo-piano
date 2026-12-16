package mx100a

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sort"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/pnc"
	"gonum.org/v1/gonum/mat"
)

// Features of an attack: the amplitude shape over ten order bands, the level
// above 2.2 kHz, and the change in level between 0-30 and 30-100 ms.
const (
	shapeBands = 10
	brightness = shapeBands
	rise       = brightness + 1
)

var attackCuts = []float64{1.5, 2.5, 3.5, 4.5, 6.5, 9.5, 13.5, 19.5, 29.5}

// describe measures proxies for the hammer excitation of each layer.
func describe(x [][]float64, k int) [][]float64 {
	return kit.Map(x, func(s []float64) []float64 {
		power := kit.Spectrum(s[:4800], kit.Hann(4800))[:1200]
		total := kit.Sum(power)
		out := make([]float64, rise+1)
		bright := 1e-8
		for i, p := range power {
			out[sort.SearchFloat64s(attackCuts, float64(10*i)/kit.PitchHz(k))] += p / total
			if 10*i >= 2200 {
				bright += p / total
			}
		}
		for b := range shapeBands {
			out[b] = math.Sqrt(out[b])
		}
		out[brightness] = kit.DB10(bright)
		out[rise] = kit.DB10(kit.Power(s[:1440]) / kit.Power(s[1440:4800]))
		return out
	})
}

// keyed holds features per key, layer and feature.
type keyed [][][]float64

func newKeyed(keys, layers, features int) keyed {
	out := make(keyed, keys)
	for i := range out {
		out[i] = kit.Matrix(layers, features)
	}
	return out
}

// predictAttacks estimates all 88 keys from the training pianos and the
// observations at some keys: the smoothed population mean, the same with one
// common offset, and a curve conditioned on the local differences.
func predictAttacks(training []keyed, indices []int, observations keyed) (pooled, offset, conditioned keyed) {
	nv, nf := len(observations[0]), len(observations[0][0])
	pooled = newKeyed(keyCount, nv, nf)
	for i := range keyCount {
		w := make([]float64, keyCount)
		for j := range w {
			d := float64(i-j) / 2.5
			w[j] = math.Exp(-.5 * d * d)
		}
		total := kit.Sum(w) * float64(len(training))
		for j := range w {
			for _, t := range training {
				for v := range nv {
					for f := range nf {
						pooled[i][v][f] += w[j] / total * t[j][v][f]
					}
				}
			}
		}
	}
	// A shared one-octave kernel plus a global term. Unit observation noise
	// guards against mistaking a single key for an instrument-wide shift.
	kernel := func(i, j int) float64 { d := float64(i-j) / 12; return .5 + .5*math.Exp(-.5*d*d) }
	n := len(indices)
	system, cross := mat.NewDense(n, n, nil), mat.NewDense(n, keyCount, nil)
	for a, i := range indices {
		for b, j := range indices {
			system.Set(a, b, kernel(i, j))
		}
		system.Set(a, a, system.At(a, a)+1)
		for j := range keyCount {
			cross.Set(a, j, kernel(i, j))
		}
	}
	weights := kit.Solve(system, cross)
	offset, conditioned = newKeyed(keyCount, nv, nf), newKeyed(keyCount, nv, nf)
	for v := range nv {
		for f := range nf {
			delta := make([]float64, n)
			for a, i := range indices {
				delta[a] = observations[a][v][f] - pooled[i][v][f]
			}
			common := kit.Median(delta)
			for i := range keyCount {
				offset[i][v][f] = pooled[i][v][f] + common
				conditioned[i][v][f] = pooled[i][v][f]
				for a := range indices {
					conditioned[i][v][f] += weights.At(a, i) * delta[a]
				}
			}
		}
	}
	for _, result := range []keyed{pooled, offset, conditioned} {
		for _, key := range result {
			for _, x := range key {
				shape := x[:shapeBands]
				for b := range shape {
					shape[b] = max(0, shape[b])
				}
				copy(shape, kit.Scaled(shape, 1/kit.Norm(shape)))
			}
		}
	}
	return pooled, offset, conditioned
}

// attackErrors returns shape, brightness, velocity contrast of the brightness
// and rise errors per key.
func attackErrors(pred, ref keyed) [][]float64 {
	out := kit.Matrix(len(pred), 4)
	for i := range pred {
		n := float64(len(pred[i]))
		for v := range pred[i] {
			d := kit.Sub(pred[i][v], ref[i][v])
			out[i][0] += kit.Norm(d[:shapeBands]) / n
			out[i][1] += math.Abs(d[brightness]) / n
			out[i][3] += math.Abs(d[rise]) / n
		}
		contrast := func(x [][]float64) float64 { return x[2][brightness] - x[0][brightness] }
		out[i][2] = math.Abs(contrast(pred[i]) - contrast(ref[i]))
	}
	return out
}

func columnMeans(x [][]float64) []float64 {
	return kit.Map(kit.Transpose(x), func(c []float64) float64 { return kit.Decimals(kit.Mean(c), 4) })
}

func reportRegisters(labels []string, scores [][][]float64, keys []int) {
	for _, r := range []struct {
		name   string
		lo, hi int
	}{{"all", low, high}, {"bass", low, 47}, {"middle", 48, 83}, {"treble", 84, high}} {
		n := 0
		for _, k := range keys {
			if k >= r.lo && k <= r.hi {
				n++
			}
		}
		if n == 0 {
			continue
		}
		fmt.Println(r.name, n)
		for i, label := range labels {
			var rows [][]float64
			for j, k := range keys {
				if k >= r.lo && k <= r.hi {
					rows = append(rows, scores[i][j])
				}
			}
			fmt.Println(label, columnMeans(rows))
		}
	}
}

// reportHeldout compares strikes at velocities that no fit has seen. Disk2
// holds the recordings of the pnc study.
func reportHeldout(exe string, b bank, disk2 string) {
	names := []string{"A2", "C3", "E3", "A3", "C4", "E4"}
	jobs := kit.Map(observedKeys, func(k int) kit.Job {
		return kit.Job{Key: b[k], Model: "modal", Note: k, Vel: []int{48, 64, 96, 111}, Samples: 4800, Rate: kit.SampleRate}
	})
	output := kit.Render(exe, jobs)
	var shape, bright, change []float64
	for i, k := range observedKeys {
		z := kit.LoadNPZ(filepath.Join(disk2, names[i]+".npz"))
		kit.Assert(slices.Equal(z["v"].Ints(), []int{30, 40, 50, 60, 70, 80, 90}), "unexpected velocities %v", z["v"].Data)
		takes := kit.Map([]int{1, 2, 4, 5}, func(j int) []float64 {
			x := pnc.Clean(z["x"].At(j).Data)
			return x[max(0, pnc.Onset(x)-384):][:4800]
		})
		ref := describe(takes, k)
		for j, row := range describe(output[i], k) {
			d := kit.Sub(row, ref[j])
			shape = append(shape, kit.Norm(d[:shapeBands]))
			bright = append(bright, math.Abs(d[brightness]))
			change = append(change, math.Abs(d[rise]))
		}
	}
	fmt.Println("24 unseen velocities: shape, high, rise MAE", kit.Mean(shape), kit.Mean(bright), kit.Mean(change))
}

func describeAll(output [][][]float64, keys []int) keyed {
	out := make(keyed, len(keys))
	kit.Parallel(len(keys), 8, func(i int) { out[i] = describe(output[i], keys[i]) })
	return out
}

func pick(x keyed, indices []int) keyed {
	return kit.Map(indices, func(i int) [][]float64 { return x[i] })
}

func observedIndices() []int { return kit.Map(observedKeys, func(k int) int { return k - low }) }

// studyAttack measures attack transfer without exporting a new instrument.
func studyAttack(args []string) {
	kit.Args(args, 1, 2, "mx100a attack SCRATCH [DISK2]")
	scratch := args[0]
	exe := filepath.Join(scratch, "render")
	sources := readSources(here("sources.json"))
	banks, profiles, measured := map[string]bank{}, map[string]profile{}, map[string]keyed{}
	for _, name := range append(slices.Clone(libraries), target) {
		if name != target {
			banks[name] = libraryBank(name)
		}
		keys := keysOf(name)
		profiles[name] = profile{}
		measured[name] = make(keyed, len(keys))
		for i, k := range keys {
			x := layers(sources[name].folder(scratch, k), k)
			measured[name][i] = describe(x, k)
			profiles[name][k] = features(x, k)
			kit.Assert(kit.Finite(slices.Concat(measured[name][i]...)), "%s key %d: non-finite features", name, k)
		}
	}
	anchors := observedIndices()
	results := make([][][]float64, 5)
	var pitches []int
	for _, name := range libraries {
		others := without(libraries, name)
		keys := slices.DeleteFunc(kit.Range(low, high+1), func(k int) bool { return !sources[name].unseen(k) })
		index := kit.Map(keys, func(k int) int { return k - low })
		training := kit.Map(others, func(d string) keyed { return measured[d] })
		pooled, offset, conditioned := predictAttacks(training, anchors, pick(measured[name], anchors))
		// Re-evaluate the exact earlier algorithm in memory. Compare its
		// realizable output with statistical targets, not new audio versions.
		donor, adapted := adapt(profiles[name], others, profiles, banks, "")
		predictions := []keyed{
			describeAll(strikes(exe, banks[donor].only(keys)), keys),
			describeAll(strikes(exe, adapted.only(keys)), keys),
			pick(pooled, index), pick(offset, index), pick(conditioned, index),
		}
		fmt.Println(name, donor)
		for i, p := range predictions {
			e := attackErrors(p, pick(measured[name], index))
			fmt.Println(" ", columnMeans(e))
			results[i] = append(results[i], e...)
		}
		pitches = append(pitches, keys...)
	}
	kit.Assert(len(pitches) == 380, "expected 380 comparisons, got %d", len(pitches))
	reportRegisters([]string{"donor", "previous", "pooled", "offset", "conditioned"}, results, pitches)

	observed := measured[target]
	training := kit.Map(libraries, func(d string) keyed { return measured[d] })
	comparisons := make([]keyed, 4)
	for i, k := range anchors {
		// Five observed keys predict the sixth, including its three layers.
		others := slices.Delete(slices.Clone(anchors), i, i+1)
		rest := slices.Delete(slices.Clone(observed), i, i+1)
		a, b, c := predictAttacks(training, others, rest)
		for j, p := range []keyed{measured[upright], a, b, c} {
			comparisons[j] = append(comparisons[j], p[k])
		}
	}
	scores := kit.Map(comparisons, func(p keyed) [][]float64 { return attackErrors(p, observed) })
	reportRegisters([]string{"Meta recording", "pooled", "offset", "conditioned"}, scores, observedKeys)
	fmt.Println("per-key high-band MAE")
	for _, s := range scores {
		fmt.Println(" ", kit.Map(kit.Column(s, 1), func(v float64) float64 { return kit.Decimals(v, 2) }))
	}
	fmt.Println("Disklavier high-band levels")
	for _, key := range observed {
		fmt.Println(" ", kit.Map(kit.Column(key, brightness), func(v float64) float64 { return kit.Decimals(v, 1) }))
	}
	// Compare brightness with the actual coefficients of the listened-to bank.
	current := load(here("modal.json.gz"))
	if len(args) > 1 {
		reportHeldout(exe, current, args[1])
	}
	keys := current.keys()
	realized := describeAll(strikes(exe, current), keys)
	fmt.Println("Measured vs recorded anchors", columnMeans(attackErrors(pick(realized, anchors), observed)))
	fmt.Println("Middle-register relative levels, dB")
	neighbors := slices.DeleteFunc(kit.Range(36, 56), func(i int) bool { return slices.Contains(anchors, i) })
	for _, group := range [][]int{anchors, neighbors} {
		bright := func(x keyed) []float64 {
			return columnMeans(kit.Map(group, func(i int) []float64 { return kit.Column(x[i], brightness) }))
		}
		fmt.Println("keys", kit.Map(group, func(i int) int { return i + low }))
		fmt.Println("MX bank", bright(realized))
		fmt.Println("Meta recordings", bright(measured[upright]))
	}
}
