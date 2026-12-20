package main

import "math"

const regularizedProtocol multiSearch = "steinway-multistart-regularized-1"

// A quarter of the 1% promotion threshold, relative to the raw minimum.
// The parent is also eligible (index multiStarts). All choices are local
// to a key and fold, before the unchanged shared launch and board searches.
const nearTie = .0025

type localPaths [multiStarts]multiChoice

// RMS in coarse proposal units. Mass zero requests the solver's default.
// The contact preset is categorical. Its index is not a physical length.
func mechanicalMove(a, b calibration) float64 {
	mass := func(c calibration) float64 {
		if c.Mass == 0 {
			return .008 * math.Pow(260/c.Hz, .15)
		}
		return c.Mass
	}
	preset := 0.
	if a.Hammer != b.Hammer {
		preset = 1
	}
	d := [...]float64{
		math.Log2(b.Stiffness / a.Stiffness),
		math.Log(mass(b)/mass(a)) / math.Log(1.15),
		(b.Position - a.Position) / .012,
		(b.Base - a.Base) / .55,
		(b.Slope - a.Slope) / .1,
		(b.Strength - a.Strength) / .55,
		(b.Weight - a.Weight) / .6,
		(b.Cents - a.Cents) / .6,
		preset,
		float64(b.HalfSteps - a.HalfSteps),
		(b.RateLoss - a.RateLoss) / .25,
		float64(b.Count - a.Count),
	}
	var sum float64
	for _, x := range d {
		sum += x * x
	}
	return math.Sqrt(sum / float64(len(d)))
}

func (paths localPaths) minimum() int {
	best := 0
	for j, c := range paths {
		if c.Cost < paths[best].Cost {
			best = j
		}
	}
	return best
}

func (paths localPaths) closest(parent multiChoice) (multiChoice, int) {
	best := paths.minimum()
	limit := (1 + nearTie) * paths[best].Cost
	if parent.Cost <= limit {
		return parent, multiStarts
	}
	move := mechanicalMove(parent.Key, paths[best].Key)
	for j, c := range paths {
		if c.Cost > limit {
			continue
		}
		d := mechanicalMove(parent.Key, c.Key)
		if d < move || (d == move && c.Cost < paths[best].Cost) {
			best, move = j, d
		}
	}
	return paths[best], best
}
