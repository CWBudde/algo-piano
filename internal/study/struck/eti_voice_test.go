package struck

import (
	"math"
	"testing"
)

func TestVoiceHarmonicControls(t *testing.T) {
	m := etiVoicePatch{Hz: 55}
	for range 6 * sr / etiClockHop {
		m.Clock.Speeds = append(m.Clock.Speeds, 1.01)
	}
	for h := range 3 {
		for j := range voiceCount {
			m.Knots = append(m.Knots, voiceKnot{h*voiceCount + j, float64(h + 1), .2})
		}
	}
	stems, _ := m.harmonics()
	for i := 12; i < len(stems[0]); i += 1031 {
		for h := range 3 {
			phase := 2 * math.Pi * 55 * 1.01 * float64(i*(h+1)) / sr
			want := float64(h+1)*math.Cos(phase) - .2*math.Sin(phase)
			if math.Abs(stems[h][i]-want) > 1e-6 {
				t.Fatalf("harmonic %d at sample %d got %g want %g", h+1, i, stems[h][i], want)
			}
		}
	}
}
