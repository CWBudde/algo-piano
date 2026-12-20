package reports

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"strings"
	"testing"
)

func TestDenseMechanics(t *testing.T) {
	rs := read(root("dense"), "scores")
	denseTable(rs)
	rs[0].Set("lag", "999")
	if kit.Run(func() { denseTable(rs) }) == nil {
		t.Fatal("accepted inconsistent mechanics")
	}
}
func TestCampaignMean(t *testing.T) {
	if exactMean([]float64{1e16, 1, -1e16}) != 1.0/3 {
		t.Fatal("lost low-order term")
	}
}
func TestIdentification(t *testing.T) { identification(nil) }
func TestCampaignArchives(t *testing.T) {
	t.Run("fit-gap", func(t *testing.T) { fitGap(nil) })
	for _, dir := range []string{"multistart", "multistart/fixed", "multistart/regularized"} {
		t.Run(dir, func(t *testing.T) { multistart([]string{root(dir)}) })
	}
	t.Run("soft-treble", func(t *testing.T) { softTreble(nil) })
}
func TestRanksWithTies(t *testing.T) {
	for i, v := range ranks([]float64{2, 1, 1, 3}) {
		if v != []float64{.625, .25, .25, .875}[i] {
			t.Fatalf("rank %d = %g", i, v)
		}
	}
}
func TestBoardGrid(t *testing.T) {
	if len(interior(0)) != 1059 || len(interior(2)) != 1013 {
		t.Fatal("unexpected board coverage")
	}
}
func TestPlathMeasurements(t *testing.T) {
	if err := kit.Run(func() { measurePlath(strings.NewReader("header\n0;1;2;3;4\n"), 81) }); err == nil {
		t.Fatal("accepted truncated strike")
	}
}
