package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func runFeedback(a kit.Array, spectra map[int][][][]float64) {
	var rows [3]strings.Builder
	kit.Parallel(len(grandGrid), 3, func(held int) {
		v := grandGrid[held]
		scale := kit.Must(physical.StiffnessScale(scaleGrid(a, held, grandGrid, excludeGrand), v))
		observe := func(p physical.ContactProbe) {
			ref := a.At(p.Key - 21).Rows()[held][:frames]
			mono, y := decaySpectra(ref), decaySpectra(p.Signal)
			e, attack, sustain := distance(mono, y)
			power, _, _ := distance(spectra[p.Key][held], y)
			swell, src := 0., 0.
			if p.Key == 91 {
				swell, src = radiationSwell(p.Signal, p.Hz), radiationSwell(ref, p.Hz)
			}
			fmt.Fprintf(&rows[held], "%d,%d,%s,%s,%d,%d,%g,%g,%g,%.9g,%.9g,%.9g,%.9g,%.9g,%.9g,%.9g,%d,%.9g,%.9g,%.9f,%.9f,%.9f,%.9f,%.7f,%.7f,%.7f\n",
				p.Key, v, p.Solver, p.Stage, p.Wires, p.Steps, p.Loss, p.Memory, p.Width, p.Mass, p.Launch, p.Exit, p.Impulse, p.Peak, p.ActiveMS, p.LastMS, p.Episodes, p.MaxMotion, p.MaxVelocity,
				e, attack, sustain, power, highShare(y)-highShare(mono), swell, src)
		}
		// Keep the two original board calibrations independent.
		for _, mode := range []string{"", "g6-feedback"} {
			keys, balanced := foldPanel(a, held, grandGrid, traceKeys(mode))
			cfg := physical.Refinement{Name: "combined", Loss: balanced, Scale: scale, TraceContact: observe, WireStudy: mode}
			if mode != "" {
				cfg.WireLoss = wireTargets(keys, spectra, held)
			}
			_, reports, err := physical.Independent(keys, v, []physical.Refinement{cfg})
			kit.Check(err)
			fmt.Fprintln(os.Stderr, v, traceKeys(mode), reports[0])
		}
	})
	fmt.Println("midi,velocity,model,stage,wires,steps,loss,memory,width,mass_kg,launch_mps,exit_mps,impulse_ns,peak_n,active_ms,last_ms,episodes,motion_m,wire_mps,spectrum,attack,sustain,stereo_error,brightness_db,g6_swell_db,g6_ref_db")
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}
