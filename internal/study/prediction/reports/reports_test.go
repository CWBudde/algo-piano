package reports

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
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
