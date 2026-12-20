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

func d7Study(mode string) bool {
	return mode == "d7-bridge" || mode == "d7-reactive" || mode == "d7-refit" ||
		mode == "d7-energy" || mode == "d7-excitation" || mode == "d7-mobility" || physical.UsesBridgeTraining(mode)
}

// Stream the two unnormalized signals to the measurement script. Keep
// recordings in the caller, outside the coupled string simulation.
func runD7Bridge(a kit.Array, spectra map[int][][][]float64, selected []int, trace string, bands *[88][3]physical.BridgeBands, seedPath string) {
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		keys, balanced := foldPanel(a, held, grandGrid, selected)
		cfg := jointReference()
		cfg.Loss = balanced
		cfg.SympatheticMode = trace
		if trace == "d7-energy" || trace == "d7-excitation" || trace == "d7-mobility" || (physical.UsesBridgeTraining(trace) && trace != "d7-joint") {
			cfg.PolarSeed = readD7Seed(seedPath, v, trace)
		}
		if physical.UsesBridgeTraining(trace) {
			cfg.BridgeTraining = make(map[[2]int]physical.BridgeBands)
			for _, k := range keys {
				for l, velocity := range grandGrid {
					if l != held {
						cfg.BridgeTraining[[2]int{k.Key, velocity}] = bands[k.Key-21][l]
					}
				}
			}
		}
		cfg.Scale = kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		cfg.TraceSympathetic = func(p physical.SympatheticProbe) {
			var m, s float64
			if p.Velocity == v {
				pred := globalfit.FrameSpectra(normalized(p.Total))
				mono := globalfit.FrameSpectra(normalized(a.At(p.Key - 21).Rows()[held]))
				m, _, _ = distance(mono, pred)
				s, _, _ = distance(spectra[p.Key][held], pred)
			}
			var extra [][]float64
			if p.TransferProbe != nil {
				extra = p.Streams
			}
			data := make([]byte, 0, (2+len(extra))*8*frames)
			data = kit.Must(binary.Append(data, binary.LittleEndian, p.Total))
			data = kit.Must(binary.Append(data, binary.LittleEndian, p.Receiver))
			for _, x := range extra {
				data = kit.Must(binary.Append(data, binary.LittleEndian, x))
			}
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
