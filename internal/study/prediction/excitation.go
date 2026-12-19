package main

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Fraction of attack spectral energy above 2 kHz in the scored band.
func attackBrightness(x []float64) float64 {
	return highShare(globalfit.FrameSpectra(x[:6144]))
}

func runExcitation(a kit.Array) {
	var wg sync.WaitGroup
	rows := make([]strings.Builder, len(grid))
	for held, v := range grid {
		var keys []physical.TrainingKey
		for _, key := range panel {
			vel, x := split(a.At(key-21).Rows(), held)
			keys = append(keys, physical.TrainingKey{Key: key, Vel: vel, Train: x, Loss: trainingLoss(x)})
		}
		wg.Go(func() {
			out := kit.Must(physical.ExcitationStudy(keys, v))
			for i, key := range panel {
				ref := a.At(key - 21).Rows()[held]
				bright := attackBrightness(ref)
				refLoss := physical.PartialDecay(key, ref)
				for step, name := range []string{"joint", "coupled", "felt", "geometry"} {
					r := out[i][step]
					for j, model := range []string{"modal", "dwg"} {
						y := r.Audio[j]
						all, start, tail := score(ref, y)
						ripple := kit.RMS(kit.Sub(envelope(ref), envelope(y)))
						loss := physical.PartialDecay(key, y)
						fmt.Fprintf(&rows[held], "%d,%d,%s,%s,%.8f,%.8f,%.8f,%.6f,%.4f,%.4f,%.4f,%.4f,%.5f,%.6f,%.3f,%.2f,%.8f\n", key, v, model, name, all, start, tail, ripple, loss[0]-refLoss[0], loss[1]-refLoss[1], loss[2]-refLoss[2], loss[3]-refLoss[3], attackBrightness(y)-bright, r.MassGrams, r.Width, r.Relax, r.TrainingAttack)
					}
				}
			}
			fmt.Fprintln(os.Stderr, "finished velocity", v)
		})
	}
	wg.Wait()
	fmt.Println("midi,velocity,model,stage,spectrum,attack,sustain,envelope_db,h1_delta,h2_delta,h3_delta,h4_delta,brightness_delta_db,mass_g,width,relax,training_attack")
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
