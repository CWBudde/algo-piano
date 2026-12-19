package main

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// stereoContactFold preserves the ordinary split and mono training signals.
// Both objectives capture only the training spectra, in splitGrid order.
func stereoContactFold(a kit.Array, held int, spectra map[int][][][]float64, selected []int) ([]physical.TrainingKey, []physical.Objective) {
	keys := make([]physical.TrainingKey, len(selected))
	balanced := make([]physical.Objective, len(selected))
	for i, k := range selected {
		vel, train := splitGrid(a.At(k-21).Rows(), held, grandGrid)
		mono := kit.Map(train, func(x []float64) [][]float64 { return globalfit.FrameSpectra(normalized(x)) })
		var power [][][]float64
		for layer := range grandGrid {
			if layer != held {
				power = append(power, spectra[k][layer])
			}
		}
		keys[i] = physical.TrainingKey{Key: k, Vel: vel, Train: train, Loss: stereoContactLoss(mono, power, false)}
		balanced[i] = stereoContactLoss(mono, power, true)
	}
	return keys, balanced
}

// Average the two views of objective using one transform of the prediction.
// As in the mono fit, compression applies only to the overall error.
func stereoContactLoss(mono, power [][][]float64, balance bool) physical.Objective {
	return func(i int, x []float64) (float64, float64) {
		if !kit.Finite(x) || kit.RMS(x[:9600]) < 1e-14 {
			return math.Inf(1), math.Inf(1)
		}
		y := globalfit.FrameSpectra(normalized(x))
		m, ma, _ := distance(mono[i], y)
		p, pa, _ := distance(power[i], y)
		if balance {
			m = .5 * (m + compressed(mono[i], y))
			p = .5 * (p + compressed(power[i], y))
		}
		return .5 * (m + p), .5 * (ma + pa)
	}
}
