package piano

import "math"

// StringScale interpolates the uncalibrated keyboard in semitones. Wound
// bass and short treble strings have higher stiffness than the midrange.
// Loss is the retained amplitude, with extra attenuation at the top.
// These anchors are model defaults. A fit can override either field locally.
func StringScale(note int) (loss, dispersion float32) {
	if note <= 60 {
		t := clampf(float32(60-note)/39, 0, 1)
		return .9998 - .0002*t, .001 + .003*t
	}
	t := clampf(float32(note-60)/48, 0, 1)
	return .9998 - .0008*t, .001 + .019*t*t
}

func stringSettings(note int, params *Params) (loss, dispersion float32) {
	loss, dispersion = StringScale(note)
	if params != nil {
		if np := params.PerNote[note]; np != nil {
			if np.Loss > 0 && np.Loss <= 1 {
				loss = np.Loss
			}
			dispersion = np.Inharmonicity
		}
	}
	return
}

// Configure the two allpasses before the first sample. Subtract their
// phase delay at the fundamental so enabling dispersion doesn't flatten
// every note. Keep the tap offsets relative to the write pointer intact.
func (s *StringWaveguide) initDispersion(amount float32) {
	s.SetDispersion(amount)
	if s.dispersionCoeff == 0 || s.delayLength < minIntDelay+2 {
		return
	}
	w := 2 * math.Pi * float64(s.f0) / float64(s.sampleRate)
	a := float64(s.dispersionCoeff)
	delay := 4 * math.Atan((1+a)/(1-a)*math.Tan(w/2)) / w
	s.delayLength -= float32(delay)
	s.delayLine = s.delayLine[:int(s.delayLength)+delayHeadroom]
}
