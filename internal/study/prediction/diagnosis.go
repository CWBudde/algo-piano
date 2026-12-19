package main

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func bandFraction(x []float64, lo, hi int) float64 {
	var part, total float64
	for _, frame := range globalfit.FrameSpectra(x[:6144]) {
		for i, m := range frame {
			total += m * m
			if i*frames >= lo*4096 && i*frames < hi*4096 {
				part += m * m
			}
		}
	}
	return 10 * math.Log10(max(1e-16, part/total))
}

func runBass(a kit.Array) {
	var wg sync.WaitGroup
	rows := make([]strings.Builder, len(grid))
	for held, v := range grid {
		var keys []physical.TrainingKey
		for _, key := range panel {
			vel, x := split(a.At(key-21).Rows(), held)
			keys = append(keys, physical.TrainingKey{Key: key, Vel: vel, Train: x, Loss: trainingLoss(x)})
		}
		wg.Go(func() {
			traces := kit.Must(physical.TraceBass(keys, v, attackBrightness))
			for _, key := range []int{39, 40} {
				ref := a.At(key - 21).Rows()[held]
				for j, t := range traces[key] {
					scoreAll, attack, _ := score(ref, t.Wet)
					fmt.Fprintf(&rows[held], "%d,%d,%s,%.4f,%.8f,%.4f,%.2f,%.3f,%.1f,%.2f,%d,%d,%.4f,%.3f,%.8f,%.8f", key, v, []string{"modal", "dwg"}[j], t.Hz, t.B, t.Position, t.Stiffness/1e9, t.Width, 2.5+.5*float64(t.ExponentSteps), t.FeltLoss, t.Wires, t.Contacts, t.ContactMS, t.PeakN, scoreAll, attack)
					for _, x := range [][]float64{ref, t.Dry, t.Wet} {
						for _, lo := range []int{1000, 1500, 2000, 2500, 3000, 4000} {
							fmt.Fprintf(&rows[held], ",%.5f", bandFraction(x, lo, 12000))
						}
					}
					for _, delta := range t.Sensitivity {
						fmt.Fprintf(&rows[held], ",%.5f", delta)
					}
					fmt.Fprintln(&rows[held])
				}
			}
		})
	}
	wg.Wait()
	fmt.Print("midi,velocity,model,hz,B,position,stiffness_G,width,exponent,felt_loss,strings,contacts,ms,peak_N,spectrum,attack")
	for _, name := range []string{"ref", "dry", "wet"} {
		for _, lo := range []int{1000, 1500, 2000, 2500, 3000, 4000} {
			fmt.Printf(",%s_%d", name, lo)
		}
	}
	fmt.Println(",d_stiffness,d_position,d_width,d_contact,d_unison,d_B,d_bridge")
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
