package physical

import (
	"fmt"
	"sync"
)

func BeatStudy(mode string) bool {
	return mode == "beat-profile" || mode == "beat-envelope"
}

// Hold a shared hammer fixed while identifying bounded string mechanics.
// Without an envelope trial, freeze each solution and choose a gap geometry
// across both training dynamics, independently under each objective.
func beatTrials(k fittedKey, b board3, spectral, profile, envelope Objective) []wireResult {
	score := func(loss Objective) func(keyMechanics) float64 {
		return func(m keyMechanics) float64 { return wireLoss(m, k, b, loss, rate) }
	}
	plain, beats := score(spectral), score(profile)
	r := wireSearches(k.mechanics(), "tuned-bridge", plain)
	seed := r[len(r)-1].m
	out := compareBeats(seed, plain, beats)
	if envelope != nil {
		m, cost := searchWires(seed, "bounded", score(envelope))
		return append(out, wireResult{m, cost, "envelope"})
	}
	for _, ref := range out {
		for _, obj := range []struct {
			name string
			cost func(keyMechanics) float64
		}{{"_spectral", plain}, {"_profile", beats}} {
			m, cost := searchWires(ref.m, "tuned_contact", obj.cost)
			out = append(out, wireResult{m, cost, ref.stage + obj.name})
		}
	}
	return out
}

func fitBeatProfile(panel []fittedKey, b board3, target int, cfg Refinement) string {
	results := make([][]wireResult, len(panel))
	// Report the same added penalty for every arm within a study.
	diagnostic := make([]Objective, len(panel))
	var wg sync.WaitGroup
	// Three folds already run concurrently. Split each into two key sets.
	for worker := range 2 {
		wg.Go(func() {
			for i := worker; i < len(panel); i += 2 {
				k := panel[i]
				loss := cfg.WireLoss[i]
				profile := cfg.BeatLoss(k.Train, k.s.hz, loss)
				diagnostic[i] = profile
				var envelope Objective
				if cfg.EnvelopeLoss != nil {
					envelope = cfg.EnvelopeLoss(k.Train, k.s.hz, loss)
					diagnostic[i] = envelope
				}
				results[i] = beatTrials(k, b, loss, profile, envelope)
			}
		})
	}
	wg.Wait()
	report := ""
	for i, k := range panel {
		loss := cfg.WireLoss[i]
		for _, r := range results[i] {
			m := r.m
			e := wireLoss(m, k, b, loss, rate)
			a := wireLoss(m, k, b, diagnostic[i], rate)
			report += fmt.Sprintf("\n%d %d %s spectral=%.9f penalty=%.9f offsets=[%.4f %.4f %.4f] strength=%g participation=%v gap_um=%.0f", k.Key, target, r.stage, e, a-e, m.offset(0), m.offset(1), m.offset(2), m.strength, m.wires.participation, gapMicrons(m))
			emitDecay(k.Key, m, b, target, r.stage, cfg.TraceDecay)
		}
	}
	return report
}
