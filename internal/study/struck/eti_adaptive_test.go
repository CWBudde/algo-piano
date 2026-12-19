package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestAdaptiveChoice(t *testing.T) {
	a := []etiDecision{{Modes: 144, Spectrum: .12}, {Modes: 288, Spectrum: .1}, {Modes: 576, Spectrum: .08}, {Modes: 1152, Spectrum: .06}}
	if etiChooseD(a) != 144 {
		t.Fatal("failed smallest qualifying choice")
	}
	a[0].Middle = etiCoverage{Total: 100, Weak: 3}
	a[1].Opening = 9
	if etiChooseD(a) != 576 {
		t.Fatal("failed local peak or onset check")
	}
	for i := range a {
		a[i].Rank = 41
	}
	if etiChooseD(a) != 1152 {
		t.Fatal("rank 41 must retain the reference")
	}
}
func TestAdaptiveCoverage(t *testing.T) {
	x := make([]float64, sr)
	y := make([]float64, sr)
	for i := range x {
		x[i] = math.Sin(2 * math.Pi * 836 * float64(i) / sr)
		y[i] = -x[i]
	}
	all, _ := etiCompareTones(x, y)
	if all.Total == 0 || all.Weak != 0 || all.Extra != 0 {
		t.Fatalf("phase-only difference %+v", all)
	}
	for i := range y {
		y[i] = .25*x[i] + math.Sin(2*math.Pi*1150*float64(i)/sr)
	}
	all, _ = etiCompareTones(x, y)
	if all.Weak != all.Total || all.Extra != all.Total || all.Total == 0 {
		t.Fatalf("missing or excess tone %+v", all)
	}
}

func BenchmarkETIAdaptive(b *testing.B) {
	path := os.Getenv("ETI_ADAPTIVE_CHOICES")
	if path == "" {
		b.Skip("set ETI_ADAPTIVE_CHOICES to choices.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	var choices map[string]int
	if err = json.Unmarshal(data, &choices); err != nil {
		b.Fatal(err)
	}
	var mixed, full []int
	for _, key := range etiDiagnosisKeys {
		for _, rank := range etiCapacityRanks {
			n := choices[fmt.Sprintf("%d-%d", key, rank)]
			if n != 144 && n != 288 && n != 576 && n != 1152 {
				b.Fatal("bad mode count")
			}
			mixed = append(mixed, n)
			full = append(full, 1152)
		}
	}
	for _, phase := range []string{"attack", "sustain"} {
		b.Run("adaptive/"+phase, func(b *testing.B) { etiBenchmarkMix(b, phase, mixed) })
		b.Run("full/"+phase, func(b *testing.B) { etiBenchmarkMix(b, phase, full) })
	}
}
