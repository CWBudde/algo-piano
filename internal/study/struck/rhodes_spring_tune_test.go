package struck

import (
	"math"
	"testing"
)

func TestSpringTravel(t *testing.T) {
	for _, target := range []float64{.72, .78, .847, .96, .99} {
		q := solveSpring(func(x float64) float64 { return 1000 * (target - x) })
		want := max(springMin, min(springMax, target))
		if math.Abs(q.position-want) > 1.1e-6 || math.Abs(q.cents-1000*(target-q.position)) > 1e-9 {
			t.Fatal(target, q)
		}
	}
	// A mode switch across zero is not necessarily a reachable pitch.
	q := solveSpring(func(x float64) float64 {
		if x < .85 {
			return 5
		}
		return -7
	})
	if q.cents != 5 {
		t.Fatal(q)
	}
}

func TestSpringGeometry(t *testing.T) {
	p := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	for k := 28; k <= 100; k++ {
		_, a := p.tuneFrame(k)
		_, s, _ := registerZones(k)
		if a.SpringMass != .001*p.SpringGrams[s] || a.Tine.Length != nominalTine(k) || a.Tine.Length*springMin <= .5*rhodesInch {
			t.Fatal(k)
		}
		if k > 28 && a.Tine.Length >= nominalTine(k-1) {
			t.Fatal(k)
		}
		if k != 29 && math.Abs(a.Tine.Length-pilotDimensions(k).Tine) > 1e-12 {
			t.Fatal(k)
		}
	}
}
