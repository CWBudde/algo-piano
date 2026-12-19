package struck

import (
	"math"
	"math/cmplx"
)

// For u = offset + a cos(theta), the inverse field 1/(1+u²) is
// -Im(1/(u+i)). The complex Fourier coefficients of 1/(u+i) are
// c*r^|h|. Choose the root with |r|<1. The pitch factor cancels when
// comparing voltage levels within a strike.
func harpSeries(a, offset float64) (c, r complex128) {
	z := complex(offset, 1)
	d := cmplx.Sqrt(z*z - complex(a*a, 0))
	if imag(d) < 0 {
		d = -d
	}
	return 1 / d, -complex(a, 0) / (z + d)
}

func harpVoltage(a, offset float64) [40]float64 {
	c, r := harpSeries(a, offset)
	var out [40]float64
	for i := range out {
		c *= r
		out[i] = -float64(i+1) * imag(c)
	}
	return out
}

// Average of (dFlux/du)^2 sin²(theta). Sum all harmonic powers by
// Parseval using sum h² z^h = z(1+z)/(1-z)^3. This is the resistive
// limit of electromagnetic loss for slow, sinusoidal motion.
func harpGradient(a, offset float64) float64 {
	if a < 1e-6 {
		g := -2 * offset / math.Pow(1+offset*offset, 2)
		return .5 * g * g
	}
	c, r := harpSeries(a, offset)
	sum := func(z complex128) complex128 { return z * (1 + z) / ((1 - z) * (1 - z) * (1 - z)) }
	return max(0, real(c*cmplx.Conj(c)*sum(r*cmplx.Conj(r))-c*c*sum(r*r))/(a*a))
}

// Fundamental free motion only. Amplitudes are in effective field
// widths. No observed levels, sample-specific offsets or higher-mode
// adjustments enter the force. The coupling scale is uncalibrated.
type fluxMotion struct {
	start, linear, quadratic, offset, scale float64
	tine, logPitch, release                 float64
}

// Tilts are exponent changes about 110 Hz. Equal tilts reproduce the
// original shared power law. Neither tilt affects the bar or mount.
type fluxLoad struct {
	constant, magnetic, linearTilt, energyTilt float64
	// Natural log multipliers for the two independent 110 Hz coefficients.
	// The zero value leaves both unchanged.
	linearLog, energyLog float64
}

func (m fluxMotion) advance(a, dt float64, law fluxLoad) float64 {
	factor := math.Exp(law.linearLog + law.linearTilt*m.logPitch)
	linear := m.linear + (factor-1)*m.tine + law.constant
	quadratic := m.quadratic * math.Exp(law.energyLog+law.energyTilt*m.logPitch)
	if law.magnetic == 0 {
		r := math.Exp(-linear * dt)
		integral := 2 * dt
		if linear > 0 {
			integral = -math.Expm1(-2*linear*dt) / linear
		}
		return a * r / math.Sqrt(1+quadratic*a*a*integral)
	}
	rate := func(x float64) float64 {
		return -linear - quadratic*x*x - law.magnetic*m.scale*harpGradient(x, m.offset)
	}
	// Integrate log amplitude. Positive damping cannot add energy.
	k1 := rate(a)
	k2 := rate(a * math.Exp(k1*dt/2))
	k3 := rate(a * math.Exp(k2*dt/2))
	k4 := rate(a * math.Exp(k3*dt))
	return a * math.Exp(dt*(k1+2*k2+2*k3+k4)/6)
}
