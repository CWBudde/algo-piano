package physical

import "math"

// SpatialProbe describes two smooth, signed mode shapes across the panel.
// The two polarizations of a unison share a position.
type SpatialProbe struct {
	Slope1, Curve1, Slope2, Curve2 float64
}

type portCoupling struct{ first, second, effort float64 }

func (b *sympatheticBridge) spatialWeights(s SpatialProbe, g1, g2 float64) []portCoupling {
	n := len(b.keys)
	if b.dual {
		n /= 2
	}
	if n < 3 {
		panic("spatial bridge needs at least three positions")
	}
	// Center the quadratic on the discrete grid [-1,1].
	meanSquare := float64(n+1) / (3 * float64(n-1))
	c := make([]portCoupling, len(b.keys))
	var a, z float64
	for i := range c {
		x := 2*float64(i%n)/float64(n-1) - 1
		y := x*x - meanSquare
		w := b.keys[i].weight
		c[i] = portCoupling{first: w * (1 + s.Slope1*x + s.Curve1*y), second: w * (1 + s.Slope2*x + s.Curve2*y)}
		a += c[i].first * c[i].first
		z += c[i].second * c[i].second
	}
	// Redistribute each mode's coupling while retaining its fitted mass.
	for i := range c {
		c[i].first *= g1 / math.Sqrt(a)
		c[i].second *= g2 / math.Sqrt(z)
	}
	return c
}

// Search all coarse shape pairs before refining one coefficient at a time.
// Retain the uniform bridge on a tie.
func searchSpatial(seed ReactiveProbe, score func(ReactiveProbe) float64) ReactiveProbe {
	if seed.Second == (bridgeMode{}) || seed.Shape != (SpatialProbe{}) {
		panic("expected flat bridge pair")
	}
	var options []ReactiveProbe
	for i := 1; i < 81; i++ {
		r := seed
		for j, p := 0, i; j < 4; j, p = j+1, p/3 {
			*r.Shape.coefficient(j) = [...]float64{0, -1, 1}[p%3]
		}
		options = append(options, r)
	}
	best, cost := chooseBridge(seed, score(seed), options, score)
	for _, step := range []float64{.5, .25, .125} {
		options = options[:0]
		for j := range 4 {
			for _, delta := range []float64{-step, step} {
				r := best
				*r.Shape.coefficient(j) += delta
				options = append(options, r)
			}
		}
		best, cost = chooseBridge(best, cost, options, score)
	}
	return best
}

func (s *SpatialProbe) coefficient(i int) *float64 {
	return [...]*float64{&s.Slope1, &s.Curve1, &s.Slope2, &s.Curve2}[i]
}
