package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Stream the two unnormalized signals to the measurement script. Keep
// recordings in the caller, outside the coupled string simulation.
func runD7Bridge(a kit.Array, spectra map[int][][][]float64, selected []int) {
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		keys, balanced := foldPanel(a, held, grandGrid, selected)
		cfg := jointReference()
		cfg.Loss = balanced
		cfg.Scale = kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		cfg.TraceSympathetic = func(p physical.SympatheticProbe) {
			var m, s float64
			if p.Velocity == v {
				pred := globalfit.FrameSpectra(normalized(p.Total))
				mono := globalfit.FrameSpectra(normalized(a.At(p.Key - 21).Rows()[held]))
				m, _, _ = distance(mono, pred)
				s, _, _ = distance(spectra[p.Key][held], pred)
			}
			data := make([]byte, 0, 16*frames)
			data = kit.Must(binary.Append(data, binary.LittleEndian, p.Total))
			data = kit.Must(binary.Append(data, binary.LittleEndian, p.Receiver))
			mu.Lock()
			defer mu.Unlock()
			kit.Check(enc.Encode(struct {
				physical.SympatheticProbe
				Mono, Power float64
				Data        []byte
			}{p, m, s, data}))
		}
		_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
		kit.Check(err)
		fmt.Fprintln(os.Stderr, v, selected, reports[0])
	})
}
