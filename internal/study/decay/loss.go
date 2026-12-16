package decay

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	block      = rate / 4
	fitBlocks  = 14
	lossBlocks = 20
)

// features describe one strike: its attack level, short-time spectra of the
// first two seconds and quarter-second levels, both after normalization.
type features struct {
	gain     float64
	spectrum [][]float64
	blocks   []float64
}

func levelDB(x []float64) float64 { return kit.DB10(max(kit.Power(x), 1e-20)) }

func describe(x []float64) features {
	f := features{gain: levelDB(x[:9600])}
	x = kit.Scaled(x, 1/kit.FromDB(f.gain))
	f.spectrum = globalfit.FrameSpectra(x[:min(len(x), 2*rate)])
	for i := 0; i+block <= len(x); i += block {
		f.blocks = append(f.blocks, levelDB(x[i:i+block]))
	}
	return f
}

// lossErrors compares a render with a reference strike.
type lossErrors struct {
	gain, attack, spectrum float64
	blocks                 []float64
}

func compareStrikes(ref, y features) lossErrors {
	e := lossErrors{gain: y.gain, blocks: kit.Sub(y.blocks, ref.blocks)}
	distance := make([]float64, len(ref.spectrum))
	for i, s := range ref.spectrum {
		distance[i] = kit.Norm(kit.Sub(y.spectrum[i], s)) / kit.Norm(s)
	}
	e.attack, e.spectrum = kit.Mean(distance[:2]), kit.Mean(distance)
	return e
}

func meanAbs(x []float64) float64 { return kit.Mean(kit.Abs(x)) }

func lossReference(folder string, n int) []features {
	return kit.Map(kit.Range(0, 3), func(i int) features {
		x := kit.ReadPCM(filepath.Join(folder, fmt.Sprintf("I%d-%d.wav", n, i)))
		kit.Assert(len(x) >= block*lossBlocks, "short reference %d layer %d", n, i)
		x = x[:block*lossBlocks]
		kit.Assert(kit.Peak(x[len(x)-block:]) > 0, "short reference %d layer %d", n, i)
		return describe(x)
	})
}

// lossParams are three scalar losses, three one-pole dampings and three
// shelves of the strings.
func lossParams(key *kit.Object) []float64 {
	loops := key.Rows("Loops")
	p := append(kit.Column(loops, 1), kit.Column(loops, 2)...)
	if key.Has("Spread") && key.Get("Spread") != nil {
		return append(p, key.Floats("Spread")...)
	}
	return append(p, 0, 0, 0)
}

// renderLosses compares notes with changed losses to the references at some
// layers.
func renderLosses(exe string, n int, key *kit.Object, params [][]float64, refs []features, layers []int, blocks int) [][]lossErrors {
	vel := kit.Map(layers, func(i int) int { return strikes[i] })
	jobs := kit.Map(params, func(p []float64) kit.Job {
		loops := key.Rows("Loops")
		for s := range loops {
			loops[s][1], loops[s][2] = p[s], p[3+s]
		}
		return kit.Job{Model: "dwg", Note: n, Rate: rate, Samples: blocks * block, Key: key.With("Loops", loops, "Spread", p[6:]), Vel: vel}
	})
	y := kit.Render(exe, jobs)
	out := make([][]lossErrors, len(y))
	kit.Parallel(len(y), 4, func(i int) {
		for j, x := range y[i] {
			kit.Assert(kit.Peak(x) > 0, "silent render")
			ref := refs[layers[j]]
			ref.blocks = ref.blocks[:blocks]
			out[i] = append(out[i], compareStrikes(ref, describe(x)))
		}
	})
	return out
}

// lossVariants lists neighbors of p, starting with p itself.
func lossVariants(p []float64, stage string, step float64) [][]float64 {
	out := [][]float64{p}
	add := func(f func(q []float64)) {
		q := slices.Clone(p)
		f(q)
		out = append(out, q)
	}
	signs := []float64{-1, 1}
	if stage == "common" {
		for _, sign := range signs {
			add(func(q []float64) {
				for i := range 3 {
					q[i] *= math.Exp(sign * step)
				}
			})
			add(func(q []float64) {
				for i := range 3 {
					q[i] = max(.005, q[i]+sign*step*.45)
				}
			})
		}
		return out
	}
	for i := range map[string]int{"rates": 3, "pole": 6, "shelf": 9}[stage] {
		for _, sign := range signs {
			switch {
			case i < 6:
				least := .005
				if i >= 3 {
					least = .00001
				}
				add(func(q []float64) { q[i] = max(least, p[i]*math.Exp(sign*step)) })
			case max(0, p[i]+2*sign*step) != p[i]:
				add(func(q []float64) { q[i] = max(0, p[i]+2*sign*step) })
			}
		}
	}
	return out
}

// lossStep measures the decay capacity of the shipped loops. It writes neither
// banks nor audio.
func lossStep(args []string) {
	kit.Args(args, 4, -1, "decay loss RENDERER YAMAHA_DIR KAWAI_DIR KEY... > loss.csv")
	fmt.Println("model,note,vel,stage,gain_delta,attack,spectrum,early,fit,future,bias")
	for _, a := range args[3:] {
		n := kit.Must(strconv.Atoi(a))
		studyLoss(args[0], args[1], c3, n)
		studyLoss(args[0], args[2], kawai, n)
	}
}

func studyLoss(exe, folder, sound string, n int) {
	key := kit.ReadObject(globalfit.BankPath("dwg", sound)).Object(strconv.Itoa(n))
	refs := lossReference(folder, n)
	train := []int{0, 2}
	p := lossParams(key)
	base := renderLosses(exe, n, key, [][]float64{p}, refs, train, fitBlocks)[0]
	names, probes := []string{"stock"}, [][]float64{p}
	for _, stage := range []string{"common", "rates", "pole", "shelf"} {
		for _, step := range []float64{1, .55, .32, .18, .1, .05} {
			choices := lossVariants(p, stage, step)
			cost := make([]float64, len(choices))
			for i, trial := range renderLosses(exe, n, key, choices, refs, train, fitBlocks) {
				// Each training strike must independently clear the guards.
				for j, e := range trial {
					cost[i] += meanAbs(e.blocks[8:]) / float64(len(train))
					if !(math.Abs(e.gain-base[j].gain) <= .3 && e.attack <= base[j].attack+.01 && e.spectrum <= base[j].spectrum+.025 &&
						meanAbs(e.blocks[4:8]) <= meanAbs(base[j].blocks[4:8])+.5) {
						cost[i] = math.Inf(1)
					}
				}
			}
			kit.Assert(!math.IsInf(cost[0], 0), "the starting point violates the guards")
			p = choices[kit.ArgMin(cost)]
		}
		names, probes = append(names, stage), append(probes, p)
	}
	result := renderLosses(exe, n, key, probes, refs, []int{0, 1, 2}, lossBlocks)
	for j, stage := range names {
		for i, v := range strikes {
			e := result[j][i]
			fmt.Printf("%s,%d,%d,%s,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f\n", sound, n, v, stage, e.gain-result[0][i].gain, e.attack, e.spectrum,
				meanAbs(e.blocks[4:8]), meanAbs(e.blocks[8:fitBlocks]), meanAbs(e.blocks[fitBlocks:]), kit.Mean(e.blocks[fitBlocks:]))
		}
	}
}

// lossGrid measures the price of extending sustain with a single loss offset.
func lossGrid(args []string) {
	kit.Args(args, 3, 3, "decay loss-grid RENDERER YAMAHA_DIR KAWAI_DIR")
	fmt.Println("model note selection shift fit future early gain_delta attack spectrum")
	for i, sound := range []string{c3, kawai} {
		for _, n := range []int{60, 69, 76} {
			key := kit.ReadObject(globalfit.BankPath("dwg", sound)).Object(strconv.Itoa(n))
			const zero = 12
			var shifts []float64
			var params [][]float64
			for j := -zero; j <= zero; j++ {
				shift := float64(j) * .05
				p := lossParams(key)
				for s := range 3 {
					p[s] = max(.005, p[s]+shift)
				}
				shifts, params = append(shifts, shift), append(params, p)
			}
			e := renderLosses(args[0], n, key, params, lossReference(args[1+i], n), []int{0, 1, 2}, lossBlocks)
			fitted := kit.Map(e, func(v []lossErrors) float64 {
				return (meanAbs(v[0].blocks[8:fitBlocks]) + meanAbs(v[2].blocks[8:fitBlocks])) / 2
			})
			future := kit.Map(e, func(v []lossErrors) float64 { return meanAbs(v[1].blocks[fitBlocks:]) })
			for _, s := range []struct {
				name string
				i    int
			}{{"stock", zero}, {"train", kit.ArgMin(fitted)}, {"oracle", kit.ArgMin(future)}} {
				v := e[s.i][1]
				fmt.Printf("%s %d %s %.4f %.4f %.4f %.4f %.4f %.4f %.4f\n", sound, n, s.name, shifts[s.i], fitted[s.i], future[s.i],
					meanAbs(v.blocks[4:8]), v.gain-e[zero][1].gain, v.attack, v.spectrum)
			}
		}
	}
}
