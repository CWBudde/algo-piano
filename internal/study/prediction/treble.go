package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func decaySpectra(x []float64) [][]float64 {
	return globalfit.FrameSpectra(kit.Scaled(x, 1/kit.RMS(x[:9600])))
}

func decayBand(x []float64, hz float64) float64 {
	var p float64
	for i, a := range x {
		if math.Abs(float64(i)*frames/4096-hz) <= 45 {
			p += a * a
		}
	}
	return math.Sqrt(p)
}

func decayRows(rows *strings.Builder, p physical.DecayProbe, v int, refs, stereo [][]float64) {
	for i, x := range decaySpectra(p.Signal) {
		a := refs[i]
		norm, level := kit.Norm(a), kit.Norm(x)
		e := kit.Norm(kit.Sub(a, x)) / math.Max(1, norm)
		shape := kit.Norm(kit.Sub(kit.Scaled(a, 1/math.Max(norm, 1e-20)), kit.Scaled(x, 1/math.Max(level, 1e-20))))
		fmt.Fprintf(rows, "%d,%d,%s,%s,%d,%.9g,%.9g,%.9g,%.9g", p.Key, v, p.Solver, p.Stage, i, norm, level, e, shape)
		for n := 1.; n <= 4; n++ {
			f := p.Hz * n * math.Sqrt((1+p.B*n*n)/(1+p.B))
			fmt.Fprintf(rows, ",%.9g", decayBand(x, f))
		}
		fmt.Fprintf(rows, ",%.9g,%.9g,%.9g\n", kit.Norm(stereo[i]), kit.Norm(kit.Sub(stereo[i], x))/math.Max(1, kit.Norm(stereo[i])), decayBand(stereo[i], p.Hz))
	}
}

func runTreble(a kit.Array, dir, central string, spectra map[int][][][]float64, mode string) {
	var wg sync.WaitGroup
	rows := make([]strings.Builder, len(grandGrid))
	for held, v := range grandGrid {
		if physical.G6Study(mode) && v != 32 {
			continue
		}
		wg.Go(func() {
			keys, balanced := foldPanel(a, held, grandGrid, traceKeys(mode))
			scale := kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
			refs := map[int][][]float64{}
			stereo := map[int][][]float64{}
			trace := func(p physical.DecayProbe) {
				k := p.Key
				if refs[k] == nil {
					raw, mid, start := iowaStrike(iowaPath(dir, central, k, held), k, held)
					src := a.At(k - 21).Rows()[held]
					refs[k] = decaySpectra(src)
					var channels [2][]float64
					for j := range channels {
						channels[j] = make([]float64, len(src))
						for i := range channels[j] {
							channels[j][i] = raw[2*(start+i)+j]
						}
					}
					stereo[k] = channelSpectra(channels[0], channels[1])
					ratio := kit.RMS(src[:9600]) / math.Sqrt(kit.Power(channels[0][:9600])+kit.Power(channels[1][:9600]))

					pre := mid[:max(0, start-1440)]
					floor := 0.
					if len(pre) >= 4096 {
						noise := globalfit.FrameSpectra(kit.Scaled(pre, 1/kit.RMS(src[:9600])))
						floor = kit.Median(kit.Map(noise, kit.Norm))
					} else {
						kit.Assert(mode == "bridge-validation" || mode == "beats-validation" || physical.BridgeStudy(mode), "short pre-roll %d v%d %d", k, v, len(pre))
					}
					fmt.Fprintf(os.Stderr, "%d %d hz=%.6f B=%.8g base=%.6g slope=%.6g lag=%d weight=%g wires=%d cents=%g strength=%g pre=%d floor=%.9g mono_ratio=%.9g\n", k, v, p.Hz, p.B, p.Base, p.Slope, p.Lag, p.Weight, p.Wires, p.Cents, p.Strength, len(pre), floor, ratio)
					q := p
					q.Solver = "recording"
					q.Stage, q.Signal = "mono", src
					decayRows(&rows[held], q, v, refs[k], stereo[k])
					for j, name := range []string{"left", "right"} {
						q.Stage, q.Signal = name, channels[j]
						decayRows(&rows[held], q, v, refs[k], stereo[k])
					}
				}
				if physical.BeatStudy(mode) {
					for _, s := range []struct {
						name   string
						frames [][]float64
					}{{"mono", refs[k]}, {"model", decaySpectra(p.Signal)}} {
						z := measureBeat(s.frames, p.Hz)
						fmt.Fprintf(os.Stderr, "feature %d %d %s %s %s %.9g %.9g %.9g\n", k, v, p.Solver, p.Stage, s.name, z.hz, z.depth, z.phase)
					}
				}
				decayRows(&rows[held], p, v, refs[k], stereo[k])
			}
			cfg := physical.Refinement{Name: "combined", Loss: balanced, Scale: scale, TraceDecay: trace, WireStudy: mode}
			if physical.BeatStudy(mode) {
				cfg.BeatLoss = profileObjective
				if mode == "beat-envelope" {
					cfg.EnvelopeLoss = envelopeObjective
				}
			}
			if mode == "beats" || mode == "beats-validation" {
				cfg.BeatLoss = beatObjective
			}
			if mode != "treble" {
				cfg.WireLoss = wireTargets(keys, spectra, held)
			}
			_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
			kit.Check(err)
			if mode != "treble" {
				fmt.Fprintln(os.Stderr, v, reports[0])
			}
		})
	}
	wg.Wait()
	fmt.Println("midi,velocity,solver,stage,frame,reference,level,error,shape,h1,h2,h3,h4,stereo,stereo_error,stereo_h1")
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}

// Fit to the same strikes through two views of the microphones.
func wireObjective(train [][]float64, stereo [][][]float64) physical.Objective {
	mono := kit.Map(train, func(x []float64) [][]float64 { return globalfit.FrameSpectra(normalized(x)) })
	return func(i int, x []float64) (float64, float64) {
		if !kit.Finite(x) || kit.RMS(x[:9600]) < 1e-14 {
			return math.Inf(1), math.Inf(1)
		}
		y := globalfit.FrameSpectra(normalized(x))
		a, _, _ := distance(mono[i], y)
		b, _, _ := distance(stereo[i], y)
		return .5 * (a + b), 0
	}
}

func wireTargets(keys []physical.TrainingKey, spectra map[int][][][]float64, held int) (loss []physical.Objective) {
	for _, key := range keys {
		var sr [][][]float64
		for i, x := range spectra[key.Key] {
			if i != held {
				sr = append(sr, x)
			}
		}
		loss = append(loss, wireObjective(key.Train, sr))
	}
	return loss
}
