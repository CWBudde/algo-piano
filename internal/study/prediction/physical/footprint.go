package physical

import "math"

// A finite strike spans a short section of both travelling-wave rails.
// Each rail is indexed from its incoming edge. Symmetry gives both the
// same tap weights. The outer round trips each give up len(weights)-1
// samples to this section, leaving the full propagation time unchanged.
type footprint struct {
	weights, forward, backward []float64
	norm2                      float64
}

func strikeFootprint(span, left, right float64) footprint {
	// Interpolate adjacent centered boxes by variance. A discrete box of
	// radius r has variance r(r+1)/3. A continuous one has span²/12.
	// Keep at least one sample for each external round trip.
	limit := int((min(left, right) - 1) / 2)
	r := min(limit, int(math.Ceil((math.Sqrt(1+span*span)-1)/2)))
	if r <= 0 {
		return footprint{norm2: 1}
	}
	f := footprint{weights: make([]float64, 2*r+1), forward: make([]float64, 2*r), backward: make([]float64, 2*r)}
	blend := min(1., (span*span/4-float64(r*(r-1)))/float64(2*r))
	for i := range f.weights {
		w := blend / float64(2*r+1)
		if i > 0 && i < 2*r {
			w += (1 - blend) / float64(2*r-1)
		}
		f.weights[i] = w
		f.norm2 += w * w
	}
	return f
}

func (f footprint) incoming(u, v float64) float64 {
	if len(f.weights) == 0 {
		return u + v
	}
	sum := f.weights[0] * (u + v)
	for i := range f.forward {
		sum += f.weights[i+1] * (f.forward[i] + f.backward[i])
	}
	return sum
}

// For kick k, changing each incident wave a to a + weight*k adds
// 2*k*(incoming + norm2*k) to the summed squares on both rails.
// Thus the exact work velocity uses the same weights as injection.
func (f footprint) scatter(u, v, k float64) (right, left, speed float64) {
	if len(f.weights) == 0 {
		return u + k, v + k, u + v + k
	}
	speed = f.incoming(u, v) + f.norm2*k
	for i := range f.forward {
		d := f.weights[i] * k
		u, f.forward[i] = f.forward[i], u+d
		v, f.backward[i] = f.backward[i], v+d
	}
	d := f.weights[len(f.forward)] * k
	return u + d, v + d, speed
}

func (f footprint) stored() float64 {
	var e float64
	for i, x := range f.forward {
		e += x*x + f.backward[i]*f.backward[i]
	}
	return e
}
