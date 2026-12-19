package main

import (
	"fmt"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Compare the original first-second score with the training objective.
// Report frame norms and fundamental magnitudes for the two reference
// views and the prediction, all relative to the same early RMS convention.
func runBB4Contact(dir, central string) {
	fmt.Println("stage,mask,velocity,solver,wires,cents,bridge,loss,stiffness,mono,power,attack,sustain,balanced,frame,mono_error,power_error,mono_level,power_level,model_level,mono_h1,power_h1,model_h1,mono_h1_error,power_h1_error")
	for layer, v := range grandGrid {
		x := make([]float64, frames)
		power := iowaTake(iowaPath(dir, central, 70, layer), 70, layer, x, []int{70})
		mono := decaySpectra(x)
		physical.BB4Contact(v, func(mask int, stiffness float64, p physical.DecayProbe) {
			y := decaySpectra(p.Signal[:frames])
			e, attack, sustain := distance(mono, y)
			stereo, _, _ := distance(power, y)
			balanced := .5 * (e + compressed(mono, y))
			for i, frame := range y {
				errAt := func(a []float64) (float64, float64) {
					residual := kit.Sub(a, frame)
					norm := max(1, kit.Norm(a))
					return kit.Norm(residual) / norm, decayBand(residual, p.Hz) / norm
				}
				monoErr, monoH1 := errAt(mono[i])
				powerErr, powerH1 := errAt(power[i])
				fmt.Printf("%s,%d,%d,%s,%d,%g,%g,%g,%g,%.9f,%.9f,%.9f,%.9f,%.9f,%d,%.9f,%.9f,%.9g,%.9g,%.9g,%.9g,%.9g,%.9g,%.9g,%.9g\n",
					p.Stage, mask, v, p.Solver, p.Wires, p.Cents, p.Strength, p.Base, stiffness,
					e, stereo, attack, sustain, balanced, i, monoErr, powerErr,
					kit.Norm(mono[i]), kit.Norm(power[i]), kit.Norm(frame),
					decayBand(mono[i], p.Hz), decayBand(power[i], p.Hz), decayBand(frame, p.Hz), monoH1, powerH1)
			}
		})
	}
}
