package piano

import "math"

// HammerModel defines the interface for hammer models.
type HammerModel interface {
	ComputeForce(velocity float32, stringVelocity float32) float32
}

// Hammer is a nonlinear felt-hammer contact model with bounded contact duration.
type Hammer struct {
	sampleRate float32
	mass       float32
	stiffness  float32
	exponent   float32
	damping    float32
	baseDamp   float32
	baseStiff  float32
	baseExp    float32

	contactMaxSamples int
	contactMinSamples int
	baseContactMax    int
	baseContactMin    int
	contactSamples    int
	releaseSamples    int
	inContact         bool

	pos     float32
	vel     float32
	baseVel float32
}

// NewHammer creates a hammer initialized from MIDI velocity.
func NewHammer(sampleRate int, velocity int) *Hammer {
	if velocity < 1 {
		velocity = 1
	}
	if velocity > 127 {
		velocity = 127
	}
	v := float32(velocity) / 127.0
	initialVel := 0.6 + 3.0*v
	stiffness := float32(1.1e6) * (0.5 + 2.5*v)
	exponent := float32(2.3)
	damping := float32(0.10 + 0.20*v)
	contactMax := int(float32(sampleRate) * (0.0040 - 0.0030*v))
	contactMin := int(float32(sampleRate) * 0.00025)

	return &Hammer{
		sampleRate:        float32(sampleRate),
		mass:              0.010,
		stiffness:         stiffness,
		exponent:          exponent,
		damping:           damping,
		baseDamp:          damping,
		baseStiff:         stiffness,
		baseExp:           exponent,
		contactMaxSamples: contactMax,
		contactMinSamples: contactMin,
		baseContactMax:    contactMax,
		baseContactMin:    contactMin,
		inContact:         true,
		pos:               0.00012,
		vel:               initialVel,
		baseVel:           initialVel,
	}
}

// SetHardnessScale scales felt hardness around base values.
func (h *Hammer) SetHardnessScale(scale float32) {
	if scale < 0.5 {
		scale = 0.5
	}
	if scale > 1.2 {
		scale = 1.2
	}
	h.stiffness = h.baseStiff * scale
	// Softer felt unloads gradually near separation. Taper the force
	// over the fraction of the contact interval lost to reduced hardness.
	h.releaseSamples = int(float32(h.contactMaxSamples) * (1 - scale))
	h.exponent = h.baseExp * (0.90 + 0.10*scale)
}

// ApplyInfluenceScales applies global tuning scales to hammer behavior.
func (h *Hammer) ApplyInfluenceScales(stiffScale, expScale, dampScale, velScale, contactScale float32) {
	if stiffScale <= 0 {
		stiffScale = 1.0
	}
	if expScale <= 0 {
		expScale = 1.0
	}
	if dampScale <= 0 {
		dampScale = 1.0
	}
	if velScale <= 0 {
		velScale = 1.0
	}
	if contactScale <= 0 {
		contactScale = 1.0
	}

	h.baseStiff *= stiffScale
	h.baseExp *= expScale
	h.baseDamp *= dampScale
	h.baseVel *= velScale
	h.baseContactMax = maxInt(1, int(float32(h.baseContactMax)*contactScale))
	h.baseContactMin = maxInt(1, int(float32(h.baseContactMin)*contactScale))

	h.stiffness = h.baseStiff
	h.exponent = h.baseExp
	h.damping = h.baseDamp
	h.vel = h.baseVel
	h.contactMaxSamples = h.baseContactMax
	h.contactMinSamples = h.baseContactMin
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

// InContact reports whether the hammer is still in contact with the string.
func (h *Hammer) InContact() bool {
	return h.inContact
}

// Step advances the nonlinear contact model and returns contact force.
func (h *Hammer) Step(stringDisp float32) float32 {
	if !h.inContact {
		return 0
	}

	dt := 1.0 / h.sampleRate
	indentation := h.pos - stringDisp
	relativeVel := h.vel

	force := float32(0.0)
	if indentation > 0 {
		indPow := float32(math.Pow(float64(indentation), float64(h.exponent)))
		dissipation := 1.0 + h.damping*maxf(relativeVel, 0.0)
		force = h.stiffness * indPow * dissipation
	}

	if !isFinite(force) {
		h.inContact = false
		return 0
	}

	if left := h.contactMaxSamples - h.contactSamples; h.releaseSamples > 0 && left <= h.releaseSamples {
		t := float32(left-1) / float32(h.releaseSamples)
		force *= t * t * (3 - 2*t)
	}

	acc := -force / h.mass
	h.vel += acc * dt
	h.pos += h.vel * dt

	h.contactSamples++
	if h.contactSamples >= h.contactMaxSamples {
		h.inContact = false
	}
	if h.contactSamples > h.contactMinSamples && indentation <= 0 && h.vel <= 0 {
		h.inContact = false
	}

	return force
}

// ComputeForce implements HammerModel with a simplified static contact law.
func (h *Hammer) ComputeForce(velocity float32, stringVelocity float32) float32 {
	indentation := maxf(velocity-stringVelocity, 0)
	return h.stiffness * float32(math.Pow(float64(indentation), float64(h.exponent)))
}
