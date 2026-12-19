package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Use the mono joint fit as the mechanical reference. The existing
// -contact-both comparison retains its stereo objective.
func jointReference() physical.Refinement {
	return physical.Refinement{Name: "contact-joint", Recheck: true}
}

// Emit numerical frame spectra, never samples. The two reference views
// are included once per note. The stream can be reduced one row at a time.
func runGeometry(a kit.Array, spectra map[int][][][]float64, selected []int, mechanisms bool) {
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		keys, balanced := foldPanel(a, held, grandGrid, selected)
		cfg := jointReference()
		cfg.Loss = balanced
		cfg.Scale = kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		emit := func(p physical.GeometryProbe, metrics *physical.MechanismMetrics) {
			pred := decaySpectra(p.Signal)
			p.Signal = nil
			var mono, power [][]float64
			if p.Stage == "joint" && p.Solver == "modal" {
				mono = decaySpectra(a.At(p.Key - 21).Rows()[held][:frames])
				power = spectra[p.Key][held]
			}
			mu.Lock()
			defer mu.Unlock()
			kit.Check(enc.Encode(struct {
				physical.GeometryProbe
				*physical.MechanismMetrics
				Mono, Power, Prediction [][]float64
			}{p, metrics, mono, power, pred}))
		}
		if mechanisms {
			cfg.Mechanisms = &physical.MechanismStudy{
				Emit: emit,
				TrebleLoss: func(key, velocity int, hz float64, signal []float64) (float64, float64) {
					for i, dynamic := range grandGrid {
						if velocity == dynamic && i != held {
							return trebleLoss(spectra[key][i], decaySpectra(signal), hz)
						}
					}
					panic("invalid training dynamic")
				},
			}
		} else {
			cfg.TraceGeometry = func(p physical.GeometryProbe) { emit(p, nil) }
		}
		_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
		kit.Check(err)
		fmt.Fprintln(os.Stderr, v, selected, reports[0])
	})
}

// Compare the entire attack and, separately, the fundamental amplitude
// trajectory. Normalize H1 to itself to isolate beating from low energy.
func trebleLoss(ref, y [][]float64, hz float64) (attack, beat float64) {
	_, attack, _ = distance(ref, y)
	envelope := func(frames [][]float64) []float64 {
		a := make([]float64, 10)
		for i, frame := range frames[:10] {
			for j, x := range frame {
				if math.Abs(float64(j)*48000/4096-hz) <= 60 {
					a[i] += x * x
				}
			}
			a[i] = math.Sqrt(a[i])
		}
		return kit.Scaled(a, 1/kit.Norm(a[:2]))
	}
	a, b := envelope(ref), envelope(y)
	return attack, kit.Norm(kit.Sub(a, b)) / kit.Norm(a)
}
