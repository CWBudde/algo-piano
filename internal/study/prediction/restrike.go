package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// A separate six-key board, fixed before scoring any validation strikes.
var contactValidationKeys = []int{28, 43, 57, 67, 81, 98}

func runRestrike(a kit.Array, spectra map[int][][][]float64, trace string, selected []int) {
	energy := trace != "restrike"
	var rows [3]strings.Builder
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		observe := func(p physical.RestrikeProbe) {
			fmt.Fprintf(&rows[held], "%d,%d,%d,%s,%.9g,%d,%d,%d,%d,%d,%d,%.9g,%.9g,%.9g,%.9g,%.8g,%.8g,%.8g,%.8g\n",
				p.Key, p.First, p.Second, p.Solver, p.Hz, p.BaseMS, p.Phase, p.Delay, p.Shift, p.Episodes, p.SoloEpisodes,
				p.Impulse, p.SoloImpulse, p.Peak, p.SoloPeak, p.MixDB, p.AddedDB, p.Difference, p.Aligned)
		}
		cfg := physical.Refinement{Name: "combined"}
		if trace == "contact-joint" {
			cfg = jointReference()
		}
		cfg.TraceRestrike = observe
		if energy {
			cfg.TraceRestrike = nil
			cfg.TraceEnergy = func(p physical.EnergyProbe) {
				fmt.Fprintf(&rows[held], "%d,%d,%d,%s,%d,%d,%d,%d,%g,%g,%g,%d,%.9g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n",
					p.Key, p.First, p.Second, p.Solver, p.BaseMS, p.Phase, p.Delay, p.Rate, p.Width, p.Loss, p.Memory, p.Steps, p.Impulse,
					p.In, p.Out, p.Start, p.End, p.Work, p.WireLoss, p.BridgeLoss, p.Mismatch, p.Elastic, p.Felt, p.Smooth)
			}
		}
		// Held recordings are used only for scoring, never in the fit.
		score := func(key int, signal []float64) string {
			ref := a.At(key - 21).Rows()[held][:frames]
			y := decaySpectra(signal)
			e, attack, sustain := distance(decaySpectra(ref), y)
			power, _, _ := distance(spectra[key][held], y)
			return fmt.Sprintf("%.9f,%.9f,%.9f,%.9f", e, attack, sustain, power)
		}
		if trace == "contact-audit" {
			train := []int{grandGrid[(held+1)%3], grandGrid[(held+2)%3]}
			physical.ContactAudit(v, train, cfg.TraceEnergy, func(p physical.ContactProbe) {
				fmt.Fprintf(os.Stderr, "strike,%d,%d,%s,%s,%.9g\n", p.Key, v, p.Solver, score(p.Key, p.Signal), p.Impulse)
			})
			return
		}
		var keys []physical.TrainingKey
		var balanced []physical.Objective
		stereo := trace == "contact-stereo" || trace == "contact-both"
		if stereo {
			keys, balanced = stereoContactFold(a, held, spectra, selected)
		} else {
			keys, balanced = foldPanel(a, held, grandGrid, selected)
		}
		if trace == "contact-joint" || stereo {
			if stereo {
				cfg.Name, cfg.Recheck = trace, trace == "contact-both"
			}
			cfg.TraceFit = func(stage string, fit []physical.JointResult) {
				if stage == "control" && stereo {
					stage = "contact-stereo"
				}
				for i, p := range fit {
					key := keys[i].Key
					fmt.Fprintf(os.Stderr, "fit,%s,%d,%d,%d,%g,%g,%g,%d,%g,%g,%g,%.10f\n",
						stage, key, v, p.Count, p.Cents, p.Strength, p.Base, p.Lag, p.Weight, p.Stiffness, p.Position, p.TrainError)
					for j, solver := range []string{"modal", "dwg"} {
						fmt.Fprintf(os.Stderr, "%s,%d,%d,%s,%s\n", stage, key, v, solver, score(key, p.Audio[j]))
						if key == 70 && v == 127 {
							y := decaySpectra(p.Audio[j])
							var line strings.Builder
							fmt.Fprintf(&line, "bb4,%s,%s", stage, solver)
							for _, frame := range y {
								fmt.Fprintf(&line, ",%.9g", decayBand(frame, 467.2420737434373))
							}
							fmt.Fprintln(os.Stderr, line.String())
						}
					}
				}
			}
		}
		cfg.Loss = balanced
		cfg.Scale = kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		predictions, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
		kit.Check(err)
		if energy && cfg.TraceFit == nil {
			for i, k := range keys {
				for j, solver := range []string{"modal", "dwg"} {
					fmt.Fprintf(os.Stderr, "refit,%d,%d,%s,%s\n", k.Key, v, solver, score(k.Key, predictions[0][i].Audio[j]))
				}
			}
		}
		fmt.Fprintln(os.Stderr, v, selected, reports[0])
	})
	if energy {
		fmt.Println("midi,first,second,model,base_ms,phase,delay_samples,rate,width,loss,memory,steps,impulse_ns,in_j,out_j,start_j,end_j,work_j,wire_loss_j,bridge_loss_j,mismatch_j,elastic_j,felt_j,smooth_j")
	} else {
		fmt.Println("midi,first,second,model,hz,base_ms,phase,delay_samples,shift_samples,episodes,solo_episodes,impulse_ns,solo_ns,peak_n,solo_n,mix_db,added_db,relative_rms,aligned_rms")
	}
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
