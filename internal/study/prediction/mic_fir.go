package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func runBridgeObservations(a kit.Array, dir, central string, spectra map[int][][][]float64, mode string) {
	// Only the pp holdout is needed to diagnose the soft G6 reference.
	var frozen [3][]physical.DecayProbe
	folds := len(grandGrid)
	if physical.WireTraceStudy(mode) && mode != "g6-joint" {
		kit.Assert(grandGrid[0] == 32, "expected pp first")
		folds = 1
	}
	var refs [3]g6ProfileRef
	var profileRows [3]strings.Builder
	if mode == "g6-radiation" {
		fmt.Println("held,stage,velocity,solver,strength,mono,power,objective,env_rmse_db,board_swell_db,ref_swell_db,target_relative_db,peak_hz,ref_target_relative_db,ref_peak_hz")
	} else if mode == "g6-mechanics" || mode == "g6-joint" {
		if mode == "g6-joint" {
			fmt.Print("held,gap1_um,gap2_um,gap3_um,mid_hz,high_hz,")
		}
		fmt.Println(g6ProfileHeader)
		for l := range refs {
			refs[l] = newProfileRef(iowaPath(dir, central, 91, l), l, spectra[91][l])
		}
	}
	kit.Parallel(folds, 3, func(held int) {
		v := grandGrid[held]
		keys, balanced := foldPanel(a, held, grandGrid, traceKeys(mode))
		scale := kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		cfg := physical.Refinement{
			Name: "combined", Loss: balanced, Scale: scale, WireStudy: mode,
			WireLoss: wireTargets(keys, spectra, held),
			TraceDecay: func(p physical.DecayProbe) {
				if mode == "g6-radiation" {
					l := slices.Index(grandGrid, p.Velocity)
					g6RadiationRow(&profileRows[held], v, p, a.At(91 - 21).Rows()[l][:frames], spectra[91][l])
					return
				}
				if mode == "g6-mechanics" {
					g6ProfileRow(os.Stdout, p, refs)
					return
				}
				if mode == "g6-joint" {
					t := p.Endpoints
					fmt.Fprintf(&profileRows[held], "%d,%.0f,%.0f,%.0f,%.7f,%.7f,", v, t.Gap[0]*1e6, t.Gap[1]*1e6, t.Gap[2]*1e6, t.NominalHz[1], t.NominalHz[2])
					g6ProfileRow(&profileRows[held], p, refs)
					return
				}
				if p.Endpoints == nil {
					p.Signal = p.Signal[: frames+micDelay : frames+micDelay]
				}
				if p.Moment != nil {
					p.Moment = p.Moment[: frames+micDelay : frames+micDelay]
				}
				frozen[held] = append(frozen[held], p)
			},
		}
		if mode == "g6-joint" {
			cfg.EndpointLoss = trainingMicLoss(refs, held)
		}
		if mode == "g6-radiation" {
			cfg.SwellAudit = func(v int, hz float64, x []float64) float64 {
				src := a.At(91 - 21).Rows()[slices.Index(grandGrid, v)]
				return radiationSwell(x, hz) - radiationSwell(src, hz)
			}
		}
		_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
		kit.Check(err)
		fmt.Fprintln(os.Stderr, v, reports[0])
	})
	if mode == "g6-joint" || mode == "g6-radiation" {
		for i := range profileRows {
			fmt.Print(profileRows[i].String())
		}
		return
	}
	if mode == "g6-mechanics" {
		return
	}
	if physical.WireTraceStudy(mode) {
		evaluateG6Wires(a.At(91-21).Rows(), frozen[0])
		return
	}
	evaluateMics(dir, central, frozen, mode == "mic-radiation")
}

type micView struct {
	stereo      micSpectrum
	mono, power [][]float64
}

func observeMics(x micPair) micView {
	mono := make([]float64, frames)
	for i := range mono {
		mono[i] = (x[0][i] + x[1][i]) / math.Sqrt2
	}
	return micView{micFrames(x), decaySpectra(mono), stereoPower(x[0], x[1])}
}

func micReference(path string, k, l int) micView {
	raw, _, start := iowaStrike(path, k, l)
	var pair micPair
	for c := range pair {
		pair[c] = make([]float64, frames)
		for i := range pair[c] {
			pair[c][i] = raw[2*(start+i)+c]
		}
	}
	return observeMics(pair)
}

func micRow(split string, ms int, training float64, p physical.DecayProbe, ref, y micView) string {
	mono, attack, sustain := distance(ref.mono, y.mono)
	power, pa, ps := distance(ref.power, y.power)
	a, b := fundamentalDB(ref.mono, p.Hz), fundamentalDB(y.mono, p.Hz)
	ar, br := detrend(a), detrend(b)
	env := kit.RMS(kit.Sub(ar[:], br[:]))
	swell := func(s [][]float64) float64 { return kit.DB20(decayBand(s[9], p.Hz) / decayBand(s[6], p.Hz)) }
	return fmt.Sprintf("%d,%d,%s,%s,%d,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f,%.8f\n", p.Key, p.Velocity, p.Solver, split, ms, training, micError(ref.stereo, y.stereo), mono, attack, sustain, power, pa, ps, env, swell(ref.mono), swell(y.mono), swell(ref.power), swell(y.power))
}

type micTrial struct{ ms, inputs int }

func evaluateMics(dir, central string, frozen [3][]physical.DecayProbe, radiation bool) {
	trials := []micTrial{{0, 1}, {2, 1}, {5, 1}, {10, 1}, {20, 1}}
	if radiation {
		trials = []micTrial{{10, 1}, {10, 2}}
		fmt.Print("inputs,")
	}
	fmt.Println("midi,velocity,solver,split,ms,train_proxy,stereo,mono,attack,sustain,power,power_attack,power_sustain,envelope_db,ref_swell_db,swell_db,ref_power_swell_db,power_swell_db")
	keys := traceKeys("mic-fir")
	refs := map[[2]int]micView{}
	for _, k := range keys {
		for l, v := range grandGrid {
			refs[[2]int{k, v}] = micReference(iowaPath(dir, central, k, l), k, l)
		}
	}
	var rows [3]strings.Builder
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		var examples []micTraining
		for _, p := range frozen[held] {
			if p.Velocity != v {
				x := scaleSpectra(micPair{p.Signal, p.Moment}, true)
				examples = append(examples, micTraining{p.Key, p.Velocity, x, refs[[2]int{p.Key, p.Velocity}].stereo})
			}
		}
		for _, skip := range append([]int{0}, keys...) {
			train := micSplit(examples, v, skip)
			split, count := "velocity", len(keys)
			if skip != 0 {
				split, count = "key_velocity", len(keys)-1
			}
			kit.Assert(len(train) == 4*count, "invalid microphone training split")
			for _, trial := range trials {
				ms := trial.ms
				h, cost := fitMicMatrix(train, ms, trial.inputs)
				for _, p := range frozen[held] {
					if p.Velocity != v || (skip != 0 && p.Key != skip) {
						continue
					}
					pair := micPair{p.Signal[:frames], p.Signal[:frames]}
					if ms > 0 {
						pair = h.predict(p.Signal, p.Moment)
					}
					if radiation {
						fmt.Fprintf(&rows[held], "%d,", trial.inputs)
					}
					rows[held].WriteString(micRow(split, ms, cost, p, refs[[2]int{p.Key, v}], observeMics(pair)))
				}
			}
		}
	})
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
