package struck

import "math"

// A standard linear solid in the energy coordinate e = depth^(5/4).
// Normalizing by the reference indentation keeps e dimensionless.
// Its quadratic elastic storage yields a Hertz force. ratio is the
// relaxed / instantaneous modulus and tau is the relaxation time in s.
type relaxTip struct{ ratio, tau float64 }
type relaxState struct{ previous, memory float64 }

// Return the fraction of instantaneous elastic force. Integrate the
// internal strain exactly for a piecewise linear history of e.
func (s *relaxState) step(law relaxTip, d, dt float64) float64 {
	e := math.Pow(max(0., d)/impactReference, 1.25)
	h := dt / law.tau
	a := -math.Expm1(-h)
	s.memory += a*(s.previous-s.memory) + (1-a/h)*(e-s.previous)
	s.previous = e
	if e == 0 {
		return 0
	}
	return max(0., 1-(1-law.ratio)*s.memory/e)
}

// d = hammer - S(c).q with c = hammer - S(0).q. Differentiate
// the same indentation for both ends of the contact. Return d and
// its hammer derivative. Store the negative modal derivatives divided
// by the hammer derivative so the common impulse remains conjugate.
// Interpolate in squared radius to avoid a singularity at first touch.
func (t *impactContact) gradient(m []forkCoordinate, hammer float64) (float64, float64) {
	center := t.Shapes[0]
	c := hammer
	for j, v := range m {
		c -= v.q * center[j]
	}
	k := math.Pow(t.Law.Width*impactSteps/impactLimit, 2) / impactReference
	u := max(0., c) * k
	if u >= impactSteps*impactSteps {
		u = impactSteps * impactSteps
		k = 0
	}
	i := min(impactSteps-1, int(math.Sqrt(u)))
	width := float64(2*i + 1)
	x := (u - float64(i*i)) / width
	t.HalfWidth = max(t.HalfWidth, math.Sqrt(u)*impactLimit/impactSteps)
	d, b := hammer, 0.
	for j, v := range m {
		l, r := t.Shapes[i][j], t.Shapes[i+1][j]
		// Cubic Hermite with slopes from adjacent squared-radius samples.
		a, z := r-l, r-l
		if i > 0 {
			a = width * (r - t.Shapes[i-1][j]) / float64(4*i)
		}
		if i+1 < impactSteps {
			z = width * (t.Shapes[i+2][j] - l) / float64(4*(i+1))
		}
		p, q := 3*(r-l)-2*a-z, 2*(l-r)+a+z
		m[j].shape = l + x*(a+x*(p+x*q))
		d -= v.q * m[j].shape
		b += v.q * (a + x*(2*p+3*x*q)) * k / width
	}
	if 1-b <= 0 {
		panic("nonmonotone patch indentation")
	}
	for j := range m {
		m[j].shape = (m[j].shape - b*center[j]) / (1 - b)
	}
	return d, 1 - b
}
