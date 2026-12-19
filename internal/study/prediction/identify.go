package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func reserved(key int) bool { return slices.Contains([]int{36, 59, 69, 86}, key) }

func neighborKeys() []int {
	var list []int
	for _, k := range panel {
		for _, n := range []int{k - 1, k + 1} {
			if reserved(n) {
				continue
			}
			if !slices.Contains(list, n) {
				list = append(list, n)
			}
		}
	}
	return list
}

func runIdentification(a kit.Array, joint, compare bool) {
	weightDigits := 2
	if joint || compare {
		weightDigits = 6
	}
	var wg sync.WaitGroup
	rows := make([]strings.Builder, len(grid))
	for held, v := range grid {
		var keys []physical.TrainingKey
		for _, key := range panel {
			vel, x := split(a.At(key-21).Rows(), held)
			keys = append(keys, physical.TrainingKey{Key: key, Vel: vel, Train: x, Loss: trainingLoss(x)})
		}
		wg.Go(func() {
			var out [][4]physical.Estimate
			var fitted [][3]physical.JointResult
			names := []string{"control", "loss", "board", "unison"}
			if joint || compare {
				var boards [3]string
				var err error
				if compare {
					fitted, boards, err = physical.CompareObjectives(keys, v)
					names = []string{"joint", "decay", "radiation"}
				} else {
					var neighbors []physical.TrainingKey
					for _, n := range neighborKeys() {
						vel, x := split(a.At(n-21).Rows(), held)
						neighbors = append(neighbors, physical.TrainingKey{Key: n, Vel: vel, Train: x})
					}
					fitted, boards, err = physical.Joint(keys, neighbors, v)
					names = []string{"sequential", "joint", "regularized"}
				}
				kit.Check(err)
				for i, b := range boards {
					fmt.Fprintln(os.Stderr, v, names[i], b)
				}
			} else {
				var board string
				var err error
				out, board, err = physical.Identify(keys, v)
				kit.Check(err)
				fmt.Fprintln(os.Stderr, v, board)
			}
			for i, key := range panel {
				ref := a.At(key - 21).Rows()[held]
				refLoss := physical.PartialDecay(key, ref)
				for step, name := range names {
					var e physical.Estimate
					extra := ""
					if joint || compare {
						r := fitted[i][step]
						e = r.Estimate
						extra = fmt.Sprintf(",%.9g,%.6f,%.8f", r.Stiffness, r.Position, r.TrainError)
						if joint {
							extra += fmt.Sprintf(",%.8f", r.Contrast)
						}
					} else {
						e = out[i][step]
					}
					for j, model := range []string{"modal", "dwg"} {
						y := e.Audio[j]
						all, start, tail := score(ref, y)
						ripple := kit.RMS(kit.Sub(envelope(ref), envelope(y)))
						loss := physical.PartialDecay(key, y)
						fmt.Fprintf(&rows[held], "%d,%d,%s,%s,%.6f,%d,%.*f,%d,%.2f,%.2f,%.8f,%.8f,%.8f,%.6f,%.4f,%.4f,%.4f,%.4f%s\n", key, v, model, name, e.Base, e.Lag, weightDigits, e.Weight, e.Count, e.Cents, e.Strength, all, start, tail, ripple, loss[0]-refLoss[0], loss[1]-refLoss[1], loss[2]-refLoss[2], loss[3]-refLoss[3], extra)
					}
				}
			}
		})
	}
	wg.Wait()
	header := "midi,velocity,model,stage,base,lag,weight,strings,cents,strength,spectrum,attack,sustain,envelope_db,h1_delta,h2_delta,h3_delta,h4_delta"
	if joint || compare {
		header += ",stiffness,position,training_error"
		if joint {
			header += ",neighbor_contrast"
		}
	}
	fmt.Println(header)
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
