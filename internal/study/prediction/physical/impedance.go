package physical

import (
	"fmt"
	"math"
)

// The common port's normalized mobility is a one-pole low-pass.
// Interpolate its nonnegative gain over the bridge, with a common pole.
// In the bilinear variable s = (1-z^-1)/(1+z^-1), the port correction
// is proportional to gain/(1+s*(1+a)/(1-a)), a mass and damper load.
type bridgeProfile struct {
	corner float64
	gain   [3]float64 // MIDI 85, 88, 92
}

func (p bridgeProfile) strength(key int) float64 {
	if key <= 88 {
		t := float64(max(0, key-85))
		return ((3-t)*p.gain[0] + t*p.gain[1]) / 3
	}
	t := float64(min(4, key-88))
	return ((4-t)*p.gain[1] + t*p.gain[2]) / 4
}

// Each strike depends on its local gain and the shared pole. Cache these
// evaluations so the entire Cartesian grid can be searched exactly.
func searchProfile(keys []int, loss func(int, float64, float64) float64) bridgeProfile {
	type point struct {
		i                int
		corner, strength float64
	}
	cache := map[point]float64{}
	var best bridgeProfile
	cost := math.Inf(1)
	grid := []float64{0, .5, 1, 2, 3, 4}
	for _, corner := range []float64{1200, 600, 2400} {
		for _, a := range grid {
			for _, b := range grid {
				for _, c := range grid {
					p := bridgeProfile{corner, [3]float64{a, b, c}}
					total := 0.
					for i, key := range keys {
						x := point{i, corner, p.strength(key)}
						e, ok := cache[x]
						if !ok {
							e = loss(i, corner, x.strength)
							cache[x] = e
						}
						total += e
					}
					if total < cost {
						best, cost = p, total
					}
				}
			}
		}
	}
	if best.corner == 0 {
		panic("no finite bridge profile")
	}
	return best
}

func WireTraceStudy(mode string) bool {
	return mode == "g6-joint" || mode == "g6-wires" || mode == "g6-gap-wires" || mode == "g6-mechanics"
}

func G6Study(mode string) bool {
	return mode == "g6-feedback" || mode == "g6-radiation" || WireTraceStudy(mode) || mode == "g6-contact" || mode == "g6-speed" || mode == "g6-felt" || mode == "g6-mass" || mode == "g6-axis"
}

func micStudy(mode string) bool { return mode == "mic-fir" || mode == "mic-radiation" }

func BridgeStudy(mode string) bool {
	return micStudy(mode) || mode == "impedance" || mode == "bridge-resonance" || mode == "joint-loss" || G6Study(mode) || BeatStudy(mode)
}

func fitImpedance(panel []fittedKey, b board3, target int, cfg Refinement) string {
	keys := make([]int, len(panel))
	ref := make([]keyMechanics, len(panel))
	score := func(i int, m keyMechanics) float64 { return wireLoss(m, panel[i], b, cfg.WireLoss[i], rate) }
	for i, k := range panel {
		if G6Study(cfg.WireStudy) && k.Key != 91 {
			continue
		}
		keys[i] = k.Key
		lowest := math.Inf(1)
		loss := func(m keyMechanics) float64 {
			if cfg.WireStudy == "g6-mechanics" {
				lowest = min(lowest, m.s.hz*math.Exp2(m.offset(0)/1200))
			}
			return score(i, m)
		}
		r := wireSearches(k.mechanics(), "tuned-bridge", loss)
		ref[i], _ = searchWires(r[len(r)-1].m, "bounded", loss)
		if cfg.WireStudy == "g6-feedback" {
			gaps, _ := searchWires(ref[i], "tuned_contact", loss)
			traceFeedback(k.Key, gaps, b, target, cfg.TraceContact)
			return ""
		}
		if cfg.WireStudy == "g6-radiation" {
			gaps, _ := searchWires(ref[i], "tuned_contact", loss)
			return radiationG6(k, gaps, b, target, cfg.WireLoss[i], cfg.TraceDecay, cfg.SwellAudit)
		}
		if cfg.WireStudy == "g6-joint" {
			return jointG6(k, ref[i], b, target, cfg.WireLoss[i], cfg.EndpointLoss, cfg.TraceDecay)
		}
		if cfg.WireStudy == "g6-mechanics" {
			return profileG6(k, ref[i], b, target, loss, cfg.TraceDecay, lowest)
		}
		// Freeze the bounded reference before rendering any FIR inputs.
		if micStudy(cfg.WireStudy) {
			stage := "bounded"
			if cfg.WireStudy == "mic-radiation" {
				stage = cfg.WireStudy
			}
			for _, v := range k.Vel {
				emitDecay(k.Key, ref[i], b, v, stage, cfg.TraceDecay)
			}
			emitDecay(k.Key, ref[i], b, target, stage, cfg.TraceDecay)
		}
		if G6Study(cfg.WireStudy) {
			return contactReport(k, ref[i], b, target, loss, cfg.TraceDecay, cfg.WireStudy)
		}
	}
	if micStudy(cfg.WireStudy) {
		return ""
	}
	if G6Study(cfg.WireStudy) {
		panic("missing G6")
	}
	withLoad := func(i int, corner, strength float64) keyMechanics {
		m := ref[i]
		m.bridgeCorner, m.strength = corner, strength
		return m
	}
	p := searchProfile(keys, func(i int, corner, strength float64) float64 { return score(i, withLoad(i, corner, strength)) })
	report := fmt.Sprintf("\n%d profile corner=%g gain=%v", target, p.corner, p.gain)
	stages := []string{"bounded", "impedance"}
	var mode sharedMode
	if cfg.WireStudy == "bridge-resonance" || cfg.WireStudy == "joint-loss" {
		mode = searchMode(keys, func(i int, l modeLoad) float64 {
			m := withLoad(i, p.corner, p.strength(keys[i]))
			m.resonance = l
			return score(i, m)
		})
		report += fmt.Sprintf("\n%d resonance hz=%.6f Q=%g node=%d spacing=%d mix=%g", target, mode.hz, mode.q, mode.node, mode.spacing, mode.mix)
		stages = append(stages, "resonant")
	}
	var fixed, joint lossFit
	if cfg.WireStudy == "joint-loss" {
		initial := lossFit{p, mode, ref}
		fixed = initial.refine(keys, score, false)
		joint = initial.refine(keys, score, true)
		report += fmt.Sprintf("\n%d joint corner=%g gain=%v hz=%.6f Q=%g node=%d spacing=%d mix=%g", target, joint.profile.corner, joint.profile.gain, joint.mode.hz, joint.mode.q, joint.mode.node, joint.mode.spacing, joint.mode.mix)
		stages = append(stages, "fixed_loss", "joint_loss")
	}
	for i, key := range keys {
		for _, stage := range stages {
			m := ref[i]
			if stage != "bounded" {
				m = withLoad(i, p.corner, p.strength(key))
			}
			if stage == "resonant" {
				m.resonance = mode.load(key)
			}
			switch stage {
			case "fixed_loss":
				m = fixed.at(i, key)
			case "joint_loss":
				m = joint.at(i, key)
			}
			report += fmt.Sprintf("\n%d %d %s train=%.9f offsets=[%.4f %.4f %.4f] participation=%v strength=%g", key, target, stage, score(i, m), m.offset(0), m.offset(1), m.offset(2), m.wires.participation, m.strength)
			if cfg.WireStudy == "joint-loss" {
				report += fmt.Sprintf(" base=%.9g slope=%.9g weight=%.9g", m.s.loss, m.s.slope, m.damping.weight)
			}
			emitDecay(key, m, b, target, stage, cfg.TraceDecay)
		}
	}
	return report
}
