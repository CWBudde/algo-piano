package struck

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestAdaptiveDamping(t *testing.T) {
	a := harmonicPeak{1, 1, 1}
	b := harmonicPeak{3, 1, 2}
	for distance, want := range map[int]float64{1: 0, 6: 0, 12: .25, 18: .5, 21: .5} {
		if got := adaptiveWeight(distance, a, b); got != want {
			t.Errorf("%d: weight %g, want %g", distance, got, want)
		}
	}
	lo := gapRoot{48, 130, 1, []gapMode{{130, 1, 1, 1, 1}}}
	hi := gapRoot{72, 520, 1, []gapMode{{520, 3, 3, 1, 1}}}
	mix := gapMix(lo, hi, 66, true)
	if mix[0].sustain != 2.5 || mix[1].sustain != 3 {
		t.Fatalf("unexpected sustain rates %+v", mix)
	}
	if gapMix(lo, hi, 54, true)[0].sustain != 1 {
		t.Fatal("near root was damped")
	}
}

func TestGapFeatures(t *testing.T) {
	x := make([]float64, sr)
	for i := range x {
		x[i] = math.Cos(2 * math.Pi * 451 * float64(i) / sr)
	}
	if f := gapPitch(x, 69); math.Abs(f-451) > .001 {
		t.Fatalf("pitch %g", f)
	}
	ref := gapMeasure(x)
	for i := opening; i < len(x); i++ {
		x[i] *= .001
	}
	y := gapMeasure(x)
	e := ref.compare(y)
	if y.duration != .2 || e.attack != 0 || math.Abs(e.envelope-48) > .01 || e.spectral <= 0 {
		t.Fatalf("duration %g, errors %+v", y.duration, e)
	}
}

func TestGapCSV(t *testing.T) {
	dir := t.TempDir()
	root := func(k int) []string {
		f := kit.PitchHz(k)
		base := filepath.Join(dir, strconv.Itoa(k))
		poles := fmt.Sprintf(`[{"Hz":%g,"Rate":1,"X":[0,1],"Y":[0,0]}]`, f)
		if err := os.WriteFile(base+".json", []byte(poles), 0600); err != nil {
			t.Fatal(err)
		}
		x := gapRender([]gapMode{{f, 1, 1, 1, 1}}, opening*2, false)
		if err := os.WriteFile(base, kit.EncodeF32(x), 0600); err != nil {
			t.Fatal(err)
		}
		return []string{strconv.Itoa(k), base, "1", base + ".json"}
	}
	lo, hi, target := root(60), root(64), root(62)
	cases := filepath.Join(dir, "cases.csv")
	out := filepath.Join(dir, "results.csv")
	writeGapCSV(cases, [][]string{strings.Split(caseHeader, ","), slices.Concat([]string{"test"}, lo, hi, []string{"62", target[1]})})
	checkGap([]string{cases, out})
	rows, err := csv.NewReader(strings.NewReader(string(kit.Must(os.ReadFile(out))))).ReadAll()
	if err != nil || len(rows) != 4 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	for _, row := range rows[1:] {
		if v := kit.Must(strconv.ParseFloat(row[7], 64)); v > .01 {
			t.Errorf("spectral error %g", v)
		}
	}
	if kit.Run(func() { writeGapCSV(out, rows) }) == nil {
		t.Fatal("overwrote output")
	}
}

func TestGapCases(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "input.csv"), filepath.Join(dir, "cases.csv")
	rows := [][]string{strings.Split(catalogHeader, ",")}
	for _, policy := range []string{"neighbors", "bounds"} {
		for i, key := range []string{"64", "62", "60", "62", "63"} {
			rows = append(rows, []string{"test", policy, policy, key, "root", "0", "poles", strconv.Itoa(i)})
		}
	}
	writeGapCSV(input, rows)
	gapCases([]string{input, output})
	cases := gapRows(output, caseHeader)
	if len(cases) != 6 || cases[0][5] != "63" || cases[1][10] != "3" || cases[2][1] != "62" {
		t.Fatal(cases)
	}
	for _, row := range cases[3:] {
		if row[1] != "60" || row[5] != "64" {
			t.Fatal(row)
		}
	}
}
