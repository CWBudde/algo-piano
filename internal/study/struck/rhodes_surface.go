package struck

import "math"

// US4040321A, Figs. 11–14, pole 38d. All dimensions in inches.
// Use the 0.060 spacing illustrated in Fig. 7, not a measured setup.
const surfaceGap = .060
const grooveEdge = .100

// For uniform axial magnetization the projected charge density is
// constant. Integrate g/r³ along a chord [-b,b] analytically, then
// integrate across the circular head using x=R sin(theta). Split at
// the slope discontinuities so no panel crosses a groove corner.
func surfaceIntegral(tip float64, panels int) float64 {
	return surfaceAtGap(tip, surfaceGap, panels)
}

func surfaceAtGap(tip, clearance float64, panels int) float64 {
	const radius = .125
	const depth = .150 - .030
	slope := math.Sqrt(3)
	floor := grooveEdge - depth/slope
	edges := []float64{-radius, -grooveEdge, -floor, floor, grooveEdge, radius}
	var sum float64
	for i, x := range edges[1:] {
		lo := math.Asin(edges[i] / radius)
		step := (math.Asin(x/radius) - lo) / float64(panels)
		for j := 0; j < panels; j++ {
			s, c := math.Sincos(lo + (float64(j)+.5)*step)
			u, b := radius*s, radius*c
			gap := clearance + max(0., min(depth, (grooveEdge-math.Abs(u))*slope))
			a := gap*gap + (tip-u)*(tip-u)
			sum += step * b * 2 * gap * b / (a * math.Sqrt(a+b*b))
		}
	}
	return sum
}

// A one-axis trace crosses the center of the face. The offset is
// measured outward from the groove edge in units of axial clearance.
// Interpolate flux cubically to keep its derivative continuous.
func surfaceField() orbitFlux {
	const scale = 256
	var table [16*scale + 4]float64
	for i := range table {
		table[i] = surfaceIntegral(float64(i-1)*surfaceGap/scale, 128)
	}
	return func(p orbitField, x, y float64) float64 {
		if y != 0 || p.Side != 0 {
			panic("surfaceField requires centered one-axis motion")
		}
		tip := math.Abs(grooveEdge + surfaceGap*(p.Offset+x))
		u := tip * scale / surfaceGap
		if u >= 16*scale {
			return surfaceIntegral(tip, 128)
		}
		i := int(u)
		t := u - float64(i)
		a, b, c, d := table[i], table[i+1], table[i+2], table[i+3]
		return b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
	}
}
func inwardOffset(u float64) float64 { return -u * grooveEdge / (2 * surfaceGap) }
