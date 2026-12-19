package struck

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIClock(t *testing.T) {
	x := make([]float64, 6*sr)
	for i := range x {
		sec := float64(i) / sr
		phase := 2 * math.Pi * (43.25*sec + .06*sec*sec)
		x[i] = math.Exp(-.6*sec) * (math.Sin(phase) + .35*math.Sin(9*phase))
	}
	model := etiFitClock(x, 29)
	y, p, u := model.render()
	data, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	var copyModel etiClockModel
	if err = json.Unmarshal(data, &copyModel); err != nil {
		t.Fatal(err)
	}
	got, _, _ := copyModel.render()
	if !slices.Equal(y, got) {
		t.Fatal("clock patch failed round trip")
	}
	d := etiResidualDB(x, kit.Sub(x, y))
	t.Log(d, p, u)
	if !kit.Finite(y) || d > -35 || p > 7500 || u <= 0 {
		t.Fatal("clock fit")
	}
}

func TestETIRepair(t *testing.T) {
	x := make([]float64, 6*sr)
	base := make([]float64, len(x))
	for i := range x {
		sec := float64(i) / sr
		phase := 2 * math.Pi * kit.PitchHz(29) * sec
		base[i] = math.Sin(phase)
		x[i] = base[i] + .13*math.Sin(11*phase+.3*sec)*math.Exp(-math.Pow((sec-3)*2, 2))
	}
	m := etiFitRepair(x, base, 29)
	y, p, _ := m.render(base)
	if p > 6121 || !kit.Finite(y) || etiResidualDB(x, kit.Sub(x, y)) > -50 {
		t.Fatalf("bad correction %d", p)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var restored etiRepair
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	z, _, _ := restored.render(base)
	if !slices.Equal(z, y) {
		t.Fatal("harmonic patch failed round trip")
	}
}
func TestNovelPages(t *testing.T) {
	for _, novel := range []bool{false, true} {
		page := string(etiDynamicPage(novel))
		if strings.Contains(page, "{{") || strings.Contains(page, "Clock + harmonics") != novel || strings.Contains(page, "Independent attacks") == novel {
			t.Fatal("incorrect player variant")
		}
	}
}
