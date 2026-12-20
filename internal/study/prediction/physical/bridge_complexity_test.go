package physical

import (
	"math"
	"testing"
)

// Reference from the original Python study using baseband, stack and a direct NumPy SVD.
// Include different per-strike gains so normalization is exercised too.
func TestComplexityNumPy(t *testing.T) {
	var bands [][]complex128
	for j := range 6 {
		x := make([]float64, rate)
		for i := range x {
			time := float64(i) / rate
			for k, hz := range []float64{2358, 2367, 2371, 2379, 2386, 2391} {
				x[i] += float64(j+1) * math.Cos(2*math.Pi*hz*time+float64(k*j)) * math.Exp(-float64(k+1)*time)
			}
		}
		bands = append(bands, tailBand(x))
	}
	if got := tailThree(bands); math.Abs(got-.325091694667554) > 1e-10 {
		t.Fatal(got)
	}
}

func TestComplexityExclusions(t *testing.T) {
	s := jointBridgeStudy{receiver: 1, targets: make([]bridgeTarget, 7)}
	for i := range s.targets {
		// Any access to the direct D7 strike or soft neighbor would fail.
		x := make([]float64, rate)
		for j := range x {
			x[j] = math.Cos(2 * math.Pi * 2375 * float64(j) / rate)
		}
		if i == s.receiver {
			x = nil
		}
		k := &s.targets[i].key
		k.Vel = []int{32, 127}
		k.Train = [][]float64{nil, x}
	}
	got := s.tailTargets()
	if v, ok := got[127]; !ok || len(got) != 1 || !(v >= 0 && v < 1e-6) {
		t.Fatal(got)
	}
}

func TestComplexitySelection(t *testing.T) {
	grid := directionGrid(.35)
	if len(grid) != 66 {
		t.Fatal(len(grid))
	}
	seen := make(map[DirectionProbe]bool)
	base, full := make([]float64, len(grid)), make([]float64, len(grid))
	for i, d := range grid {
		if seen[d] {
			t.Fatal("duplicate setting", d)
		}
		seen[d] = true
		base[i] = .01 * (math.Abs(d.BridgeRatio-.35) + math.Abs(d.RadiationRatio-.35))
		full[i] = base[i] + tailWeight*math.Abs(d.BridgeRatio-.6)
	}
	old, next := selectDirections(grid, base), selectDirections(grid, full)
	if old[2] != grid[0] || next[1] != grid[0] || next[0] != (DirectionProbe{.6, .35}) || next[0] != next[2] {
		t.Fatal(old, next)
	}
}
