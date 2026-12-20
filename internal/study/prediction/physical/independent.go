package physical

import (
	"fmt"
	"math"
	"slices"
)

// Estimate stiffness from the available training strikes on every non-reserved
// key. Keep the whole scale separate from the six-key board optimization.
func StiffnessScale(keys []TrainingKey, target int) (map[int]float64, error) {
	raw := map[int]float64{}
	for _, k := range keys {
		if slices.Contains(k.Vel, target) {
			return nil, fmt.Errorf("held velocity on MIDI %d", k.Key)
		}
		s, err := fitString(k.Key, k.Vel, k.Train, target)
		if err != nil {
			return nil, err
		}
		raw[k.Key] = s.stiffness
	}
	return smoothScale(raw), nil
}

func smoothScale(raw map[int]float64) map[int]float64 {
	out := map[int]float64{}
	for k := range raw {
		var sum, weight float64
		for n := 21; n <= 108; n++ {
			if v, ok := raw[n]; ok {
				d := float64(n-k) / 4
				w := math.Exp(-.5 * d * d)
				sum += w * math.Log2(v/1e9)
				weight += w
			}
		}
		out[k] = 1e9 * math.Exp2(sum/weight)
	}
	return out
}

type Objective func(int, []float64) (float64, float64)

// Refinement configures the calibration and optional physical strip.
type Refinement struct {
	CaptureCampaign  func([]CampaignKey)
	PolarSeed        map[int]StringSeed
	Recheck          bool                                  // revisit joint mechanical choices with the final board fixed
	TraceFit         func(stage string, fit []JointResult) // post-selection only
	TraceGeometry    func(GeometryProbe)
	SympatheticMode  string
	BridgeTraining   map[[2]int]BridgeBands
	TraceSympathetic func(SympatheticProbe)
	Mechanisms       *MechanismStudy
	TraceEnergy      func(EnergyProbe)
	TraceRestrike    func(RestrikeProbe)
	TraceContact     func(ContactProbe)
	TraceDecay       func(DecayProbe)
	EndpointLoss     func(int, *EndpointTrace) float64
	SwellAudit       func(int, float64, []float64) float64 // post-selection error only
	WireLoss         []Objective
	EnvelopeLoss     func([][]float64, float64, Objective) Objective
	BeatLoss         func([][]float64, float64, Objective) Objective
	WireStudy        string
	Spatial          bool
	Moderator        bool
	Name             string
	Loss             []Objective
	Scale            map[int]float64
}

// Independent gives each refinement a copy of the same sequential fit.
func Independent(keys []TrainingKey, target int, arms []Refinement) ([][]JointResult, []string, error) {
	reports := make([]string, len(arms))
	_, start, initial, err := sequential(keys, target)
	if err != nil {
		return nil, reports, err
	}
	out := make([][]JointResult, len(arms))
	for arm, cfg := range arms {
		panel := slices.Clone(start)
		b := initial
		if cfg.Loss != nil && len(cfg.Loss) != len(panel) {
			return nil, reports, fmt.Errorf("%s: wrong objective count", cfg.Name)
		}
		for i, k := range panel {
			if cfg.WireStudy == "bridge-validation" || cfg.WireStudy == "beats-validation" || BridgeStudy(cfg.WireStudy) {
				panel[i] = selectUnison(k, b, 3)
			}
			if cfg.Loss != nil {
				panel[i].Loss = cfg.Loss[i]
			}
			if cfg.Scale != nil {
				if cfg.Scale[k.Key] <= 0 {
					return nil, reports, fmt.Errorf("missing scale MIDI %d", k.Key)
				}
				panel[i].s.stiffness = boundStiffness(k.s.stiffness, cfg.Scale[k.Key])
			}
		}
		var trace string
		if cfg.Scale != nil {
			for _, step := range []float64{1, .5} {
				if cfg.Moderator {
					trace += fitModerator(panel, b)
				}
				for i, k := range panel {
					panel[i] = refineBounded(k, step, cfg.Scale[k.Key], func(t fittedKey) float64 {
						return t.cost(t.strength, t.hammer, b.apply, false)
					})
				}
				b = timeBoard(panel, b)
			}
		} else {
			panel, b = optimizeJoint(panel, b, nil, 0)
		}
		if cfg.Spatial {
			if len(arms) != 1 {
				return nil, nil, fmt.Errorf("spatial study requires one calibration")
			}
			return spatialStudy(panel, b, target)
		}
		if cfg.Recheck {
			if cfg.TraceFit != nil {
				reportFit("control", panel, b, target, cfg.TraceFit)
			}
			for i, k := range panel {
				panel[i] = recheckMechanics(k, b)
			}
		}
		if cfg.TraceFit != nil {
			reportFit(cfg.Name, panel, b, target, cfg.TraceFit)
		}
		if cfg.CaptureCampaign != nil {
			cfg.CaptureCampaign(campaignSnapshot(panel, b, target))
		}
		if cfg.TraceSympathetic != nil {
			traceSympathetic(panel, b, target, cfg)
		}
		if cfg.Mechanisms != nil {
			for _, k := range panel {
				cfg.Mechanisms.trace(k, b, target)
			}
		}
		if cfg.TraceGeometry != nil {
			for _, k := range panel {
				traceGeometry(k, b, target, cfg.TraceGeometry)
			}
		}
		if cfg.TraceEnergy != nil {
			for _, k := range panel {
				traceEnergy(k.Key, k.mechanics(), target, k.Vel, cfg.TraceEnergy)
			}
		} else if cfg.TraceRestrike != nil {
			for _, k := range panel {
				traceRestrike(k.Key, k.mechanics(), b, target, k.Vel, cfg.TraceRestrike)
			}
		} else if cfg.TraceContact != nil {
			if cfg.WireStudy == "g6-feedback" {
				fitImpedance(panel, b, target, cfg)
			} else {
				for _, k := range panel {
					traceFeedback(k.Key, k.mechanics(), b, target, cfg.TraceContact)
				}
			}
		} else if cfg.TraceDecay != nil {
			if cfg.WireLoss != nil {
				if len(cfg.WireLoss) != len(panel) {
					return nil, nil, fmt.Errorf("wrong wire objective count")
				}
				if BeatStudy(cfg.WireStudy) {
					trace = fitBeatProfile(panel, b, target, cfg)
				} else if BridgeStudy(cfg.WireStudy) {
					trace = fitImpedance(panel, b, target, cfg)
				} else {
					trace = fitWires(panel, b, target, cfg)
				}
			} else {
				traceDecay(panel, b, target, cfg.TraceDecay)
			}
		}
		reports[arm] = b.String() + trace
		out[arm] = predictPanel(panel, b, target, ribBoard{})
	}
	return out, reports, nil
}

func boundStiffness(v, center float64) float64 {
	if center > 0 {
		v = max(center/math.Sqrt2, min(center*math.Sqrt2, v))
	}
	return max(1e9, min(64e9, v))
}

// Score both training velocities in each solver with the same loss the
// last search used. The observer receives predictions, never fitted keys.
func reportFit(stage string, panel []fittedKey, b board3, target int, observe func(string, []JointResult)) {
	result := predictPanel(panel, b, target, ribBoard{})
	for i, k := range panel {
		result[i].TrainError = k.cost(k.strength, k.hammer, b.apply, false) / float64(2*len(k.Vel))
	}
	observe(stage, result)
}
