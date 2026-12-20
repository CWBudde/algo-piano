package physical

import "math"

// LevelProbe supplements the historical score. Preserve the old RemoteLevel
// and JointCost on every replay for direct comparisons. Only the new fit
// replaces RemoteLevel with FixedLevelCost during selection.
type LevelProbe struct {
	TrainingPeakDB, TrainingRatioErrorDB, FixedLevelCost float64
	// Energy stored in the struck C7 unison (both axes, including its
	// local load) and cumulative loss in the two common modes, in joules.
	C7Stored100, C7Stored400, C7Stored800       float64
	CommonLost100, CommonLost400, CommonLost800 float64
}

func (p *LevelProbe) recordC7(t *TransferProbe) {
	for _, w := range t.Windows {
		switch w.MS {
		case 100:
			p.C7Stored100, p.CommonLost100 = w.Active.Stored, w.CommonLost
		case 400:
			p.C7Stored400, p.CommonLost400 = w.Active.Stored, w.CommonLost
		case 800:
			p.C7Stored800, p.CommonLost800 = w.Active.Stored, w.CommonLost
		}
	}
}

// Compare simulated D7-band power to a fixed isolated strike at this
// key, velocity and solver. The recording supplies only a within-take
// ratio. A quieter simulated main peak cannot reduce this term.
func (s *jointBridgeStudy) levelProbe(i, l, j int, pred BridgeBands) LevelProbe {
	isolated := s.opening[i][l][j]
	out := LevelProbe{TrainingPeakDB: 10 * math.Log10(max(1e-30, pred.peak)/isolated)}
	if i != s.receiver && s.targets[i].key.Vel[l] != 32 {
		target := s.refs[i][l].level
		out.TrainingRatioErrorDB = pred.level - target
		fixed := 10 * math.Log10(max(1e-30, pred.bandPeak)/isolated)
		out.FixedLevelCost = remoteLevelWeight * s.remoteWeight * math.Abs(fixed-target)
	}
	return out
}
