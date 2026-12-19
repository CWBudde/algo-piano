package main

import (
	"fmt"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// RMS deviation around each signal's own straight dB decay trend.
// This measures modulation including beating, not uniquely unison motion.
func envelope(x []float64) []float64 {
	var log []float64
	for i := 9600; i+2400 <= frames; i += 1200 {
		log = append(log, kit.DB20(max(1e-14, kit.RMS(x[i:i+2400]))))
	}
	mid := float64(len(log)-1) / 2
	mean := kit.Mean(log)
	var xy, xx float64
	for i, y := range log {
		t := float64(i) - mid
		xx += t * t
		xy += t * (y - mean)
	}
	for i := range log {
		log[i] -= mean + xy/xx*(float64(i)-mid)
	}
	return log
}

func runStages(key int, vel []int, train [][]float64, v int, kind string, ref []float64) {
	loss := trainingLoss(train)
	for _, s := range kit.Must(physical.Stages(key, vel, train, v, loss)) {
		for j, y := range [][]float64{s.Modal, s.DWG} {
			all, start, tail := score(ref, y)
			ripple := kit.RMS(kit.Sub(envelope(ref), envelope(y)))
			fmt.Printf("%d,%d,%s,%s,%s,%d,%.2f,%d,%d,%.8f,%.8f,%.8f,%.6f\n", key, v, kind, []string{"modal", "dwg"}[j], s.Name, s.Strings, s.Cents, s.Body, s.Felt, all, start, tail, ripple)
		}
	}
}

func trainingLoss(train [][]float64) func(int, []float64) (float64, float64) {
	refs := kit.Map(train, func(x []float64) [][]float64 { return globalfit.FrameSpectra(normalized(x)) })
	return objective(refs, false)
}
