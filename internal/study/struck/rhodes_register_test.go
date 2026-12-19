package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestRegisterZones(t *testing.T) {
	var h [5]int
	var s [4]int
	var b [3]int
	var train, hold [5]int
	for k := 28; k <= 100; k++ {
		i, j, l := registerZones(k)
		h[i]++
		s[j]++
		b[l]++
		if rhodesPanelHold(k) {
			hold[i]++
		} else {
			train[i]++
		}
	}
	if h != [5]int{18, 14, 19, 2, 20} || s != [4]int{5, 13, 37, 18} || b != [3]int{25, 28, 20} {
		t.Fatal(h, s, b)
	}
	for j := range h {
		if train[j] == 0 || hold[j] == 0 {
			t.Fatal(train, hold)
		}
	}
}

func TestRegisterVoice(t *testing.T) {
	base := pilotParameters(make([]float64, 11))
	for _, bound := range []float64{-1, 0, 1} {
		x := make([]float64, registerDim)
		for i := range x {
			x[i] = bound
		}
		p := registerDecode(x, base)
		for i := 1; i < len(p.Hardness); i++ {
			if p.Hardness[i] < p.Hardness[i-1] {
				t.Fatal(p)
			}
		}
		for i := 1; i < len(p.SpringGrams); i++ {
			if p.SpringGrams[i] >= p.SpringGrams[i-1] {
				t.Fatal(p)
			}
		}
		for _, k := range []int{28, 32, 33, 45, 46, 52, 53, 59, 60, 78, 79, 80, 81, 82, 83, 100} {
			v, m, q := p.voice(12)(k)
			if !(v.baseHz > 0 && v.baseHz < 6000) {
				t.Fatal(k, v.baseHz)
			}
			y, s := v.renderMount(m, 42, opening, q, nil)
			if s.DurationMS <= 0 || kit.Peak(y) == 0 || !kit.Finite(y) {
				t.Fatal(k, bound, s)
			}
		}
	}
}

func TestRegisterObjective(t *testing.T) {
	var rows []pilotScore
	for _, cents := range []float64{-100, 100} {
		rows = append(rows, pilotScore{Key: 69, RawHz: 440 * math.Exp2(cents/1200), Error: 20})
	}
	cost := registerLoss(rows)
	if math.Abs(cost.PitchMAE-100) > 1e-8 || math.Abs(cost.Total-32) > 1e-8 {
		t.Fatal(cost)
	}
}
