package struck

import (
	"math"
	"slices"
	"testing"
)

func TestJointHoldout(t *testing.T) {
	if !slices.IsSorted(jointDense) || len(jointDense) != 21 || len(etiHeldRanks(etiJob{ranks: jointDense})) != 21 {
		t.Fatal("invalid training split")
	}
	for _, r := range etiTrain[2] {
		if !slices.Contains(jointDense, r) {
			t.Fatal("old anchor in validation", r)
		}
	}
	for _, r := range etiCapacityRanks {
		if slices.Contains(jointDense, r) {
			t.Fatal("listening strike in training", r)
		}
	}
}

func TestJointPath(t *testing.T) {
	f := forkPatch{Anchors: []forkAnchor{{1, 44, .1}, {11, 44, 1}, {21, 44, 1}}}
	grid := []jointControl{{1, 1, 1}, {2, 1, 1}, {2, 2, 1}}
	cost := map[int][]float64{1: {0, 30, 30}, 11: {1, 0, 9}, 21: {30, 20, 0}}
	for _, hammer := range []bool{false, true} {
		p := jointPath([]int{1, 11, 21}, f, grid, cost, hammer)
		want := grid[2]
		if hammer {
			want = grid[1]
		}
		if p[0].Control != grid[0] || p[1].Control != want || p[2].Control != want {
			t.Fatal(p)
		}
		m := jointPatch{Curves: map[string][]jointPoint{"test": p}}
		if math.Abs(m.at(6, "test").Stiffness-math.Sqrt2) > 1e-10 {
			t.Fatal("bad interpolation")
		}
	}
}

func TestJointUnitParticipation(t *testing.T) {
	m := jointPatch{Base: impactFixture()}
	for _, width := range []float64{0, .1} {
		law := impactLaw{1.25, 1.4, width}
		m.Base.Models = map[string]impactLaw{"both": law}
		want, _ := m.Base.render(8, law, tineLength)
		edited, _ := m.render(8, jointControl{law.Stiffness, 1.5, .8}, tineLength)
		got, _ := m.render(8, jointControl{law.Stiffness, 1, 1}, tineLength)
		if !slices.Equal(got, want) || slices.Equal(got, edited) {
			t.Fatal("contact feedback or patch isolation", width)
		}
		analyze := jointAnalyzer(292)
		scaled := slices.Clone(got)
		for i := range scaled {
			scaled[i] *= .25
		}
		if jointCost(analyze(got), analyze(scaled)) > 1e-7 {
			t.Fatal("score changed with playback gain")
		}
	}
}
