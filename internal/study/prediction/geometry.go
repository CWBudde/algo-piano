package main

import (
	"encoding/json"
	"fmt"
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
func runGeometry(a kit.Array, spectra map[int][][][]float64, selected []int) {
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		keys, balanced := foldPanel(a, held, grandGrid, selected)
		cfg := jointReference()
		cfg.Loss = balanced
		cfg.Scale = kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		cfg.TraceGeometry = func(p physical.GeometryProbe) {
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
				Mono, Power, Prediction [][]float64
			}{p, mono, power, pred}))
		}
		_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
		kit.Check(err)
		fmt.Fprintln(os.Stderr, v, selected, reports[0])
	})
}
