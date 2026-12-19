//go:build offline

package radiation

import (
	"math"
	"path/filepath"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
)

type anchor struct {
	note int
	ref  []float64
}

func loadAnchors(dir string) []anchor {
	if dir == "" {
		return nil
	}
	var result []anchor
	for i, name := range []string{"C2v14.wav", "C3v14.wav", "C5v14.wav"} {
		x, sr, err := fitcommon.ReadWAVMono(filepath.Join(dir, name))
		kit.Check(err)
		if sr != rate || len(x) != rate*7/2 {
			panic("anchors must be 3.5 s at 48 kHz")
		}
		result = append(result, anchor{[]int{36, 48, 72}[i], x})
	}
	return result
}

// A logarithmic penalty gives slow bass attacks a useful gradient without
// letting one late peak dominate all three distances.
func (a anchor) loss(p piano.Params, m *model) float64 {
	y := synth(p, m, a.note, 108, len(a.ref), false)
	metrics := analysis.CompareWithOptions(a.ref, y, rate, analysis.Options{MIDINote: a.note})
	penalty := .3
	if metrics.AttackAvailable {
		penalty = .08 * math.Log1p(metrics.AttackRiseDiffMS/10)
	}
	return metrics.Score + penalty
}
