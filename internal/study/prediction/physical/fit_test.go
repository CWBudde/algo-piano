package physical

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestPanel(t *testing.T) {
	s := stringFit{260, .0003, 1, .04, 4e9, .115}
	v := []int{32, 80, 127}
	var x [][]float64
	for _, a := range v {
		x = append(x, s.render(a, 2*rate, false))
	}
	m, d, train, err := FitPanel(60, v, x, 56)
	if err != nil || len(train) != 3 {
		t.Fatal(err)
	}
	for _, y := range append(train, m, d) {
		if len(y) != rate || !kit.Finite(y) || kit.RMS(y) == 0 {
			t.Fatal("bad render")
		}
		p := kit.PaddedSpectrum(y, kit.Hann(rate), 65536)
		if math.Abs(float64(kit.ArgMax(p[330:375])+330)*rate/65536-260) > 2 {
			t.Fatal("mistuned")
		}
	}
	if _, _, _, err := FitPanel(60, v, x[:2], 56); err == nil {
		t.Fatal("accepted incomplete panel")
	}
}
func TestRange(t *testing.T) {
	for _, key := range []int{21, 40, 60, 90, 108} {
		s := stringFit{kit.PitchHz(key), .002, .7, .04, 64e9, .115}
		for _, wave := range []bool{false, true} {
			y := s.render(127, rate, wave)
			if !kit.Finite(y) || kit.RMS(y) == 0 || kit.Peak(y) > 100 {
				t.Fatalf("bad render %d %v", key, wave)
			}
		}
	}
}
