package physical

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
	"math"
)

// PairProbe supplements the aggregate energy ledger. Drive and work
// use the same one-second frequency bins as the D7 energy audit.
type PairProbe struct {
	Mass2, Frequency2, Q2, Loss2, Storage2, BandDrive, BandWork float64
}

func pairProbe(r ReactiveProbe, t *TransferProbe) *PairProbe {
	p := &PairProbe{Mass2: r.Second.Mass, Frequency2: r.Second.Frequency, Q2: r.Second.Q,
		Loss2: r.SecondLoss, Storage2: r.SecondStorage}
	if t != nil {
		fft := fourier.NewFFT(rate)
		for j := len(t.Streams) - 8; j < len(t.Streams); j += 4 {
			effort := fft.Coefficients(nil, t.Streams[j])
			flow := fft.Coefficients(nil, t.Streams[j+1])
			for i := 2351; i <= 2399; i++ {
				e, v := effort[i], flow[i]
				p.BandDrive += 2 * (real(e)*real(e) + imag(e)*imag(e)) / rate
				p.BandWork += 2 * (real(e)*real(v) + imag(e)*imag(v)) / rate
			}
		}
	}
	return p
}

func (r ReactiveProbe) mode() bridgeMode { return bridgeMode{r.Mass, r.Frequency, r.Q} }

func pairSteps(r ReactiveProbe, step float64) []ReactiveProbe {
	options := bridgeSteps(r, step)
	z := r.Second
	if z != (bridgeMode{}) {
		for _, m := range bridgeSteps(ReactiveProbe{Frequency: z.Frequency, Mass: z.Mass, Q: z.Q}, step) {
			next := r
			next.Second = m.mode()
			options = append(options, next)
		}
	}
	return options
}

func chooseBridge(best ReactiveProbe, cost float64, options []ReactiveProbe, score func(ReactiveProbe) float64) (ReactiveProbe, float64) {
	if math.IsNaN(cost) {
		panic("invalid bridge score")
	}
	scores := make([]float64, len(options))
	kit.Parallel(len(options), 3, func(i int) { scores[i] = score(options[i]) })
	for i, s := range scores {
		if math.IsNaN(s) || math.IsInf(s, 0) {
			panic("invalid bridge score")
		}
		if s < cost {
			best, cost = options[i], s
		}
	}
	return best, cost
}

// Keep the archived single mode as an incumbent, refit one mode with
// the current objective, then add a second and refine all six parameters.
// Always evaluate a genuine two-mode bridge, even if it loses to one mode.
func searchPair(seed ReactiveProbe, score func(ReactiveProbe) float64) (ReactiveProbe, ReactiveProbe) {
	choose := func(best ReactiveProbe, cost float64, options []ReactiveProbe) (ReactiveProbe, float64) {
		return chooseBridge(best, cost, options, score)
	}
	refine := func(best ReactiveProbe, cost float64) ReactiveProbe {
		for _, step := range []float64{1, .5, .25} {
			best, cost = choose(best, cost, pairSteps(best, step))
		}
		return best
	}
	single := refine(choose(seed, score(seed), reactiveGrid()[1:]))
	var options []ReactiveProbe
	for _, hz := range []float64{1800, 2100, 2325, 2375, 2425, 2700, 3000} {
		for _, mass := range []float64{.16, .64, 2.56} {
			for _, q := range []float64{30, 300} {
				r := single
				r.Second = bridgeMode{mass, hz, q}
				options = append(options, r)
			}
		}
	}
	pair := refine(choose(single, math.Inf(1), options))
	return single, pair
}

func (s *jointBridgeStudy) fitPair(model bridgeModel, axis DualAxisProbe, mode string, previous ReactiveProbe) ([]bridgeModel, []tailScores) {
	// Keep the reporting study unchanged, including its historical cost.
	selection := *s
	selection.fixedOpening = mode == "d7-level"
	targets := s.tailTargets()
	evaluate := func(r ReactiveProbe) (float64, tailScores) {
		trial := model
		trial.bridge = r
		base, extra, stats := selection.scoreWithTail(trial, axis, targets)
		return base + extra, stats
	}
	score := func(r ReactiveProbe) float64 { cost, _ := evaluate(r); return cost }
	models := []bridgeModel{model, model}
	switch mode {
	case "d7-spatial-joint", "d7-level":
		models = append(models, model)
		models[0].bridge.Shape = SpatialProbe{}
		if mode == "d7-level" {
			models[2].bridge = previous
			models = append(models, model)
		}
		// Both searches start at the same stage-4 fit.
		models[len(models)-1].bridge = searchSpatialJoint(model.bridge, score)
	case "d7-spatial":
		models[1].bridge = searchSpatial(model.bridge, score)
	default:
		models = append(models, model)
		models[1].bridge, models[2].bridge = searchPair(model.bridge, score)
	}
	pooled := make([]tailScores, len(models))
	for i, m := range models {
		_, pooled[i] = evaluate(m.bridge)
	}
	return models, pooled
}
