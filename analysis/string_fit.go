package analysis

import (
	"errors"
	"math"
)

// DecayFit reports the extrapolated decay time and corresponding amplitude
// retention per DWG round trip and per modal sample.
type DecayFit struct {
	T60       float64 `json:"t60_seconds"`
	Loss      float64 `json:"loss_per_cycle"`
	PerSample float64 `json:"loss_per_sample"`
}

// DispersionFit relates the measured stiff-string coefficient B to the
// inharmonicity setting used by the piano's modal partial frequency law.
type DispersionFit struct {
	B             float64 `json:"b"`
	Inharmonicity float64 `json:"inharmonicity"`
	Partials      int     `json:"partials"`
}

func fitSignal(x []float64, rate, note int) ([]float64, error) {
	if rate < 8000 || note < 0 || note > 127 || MIDIToHz(note) >= float64(rate)/2 {
		return nil, errors.New("invalid sample rate or MIDI pitch")
	}
	var peak float64
	for _, s := range x {
		if !isFinite(s) {
			return nil, errors.New("non-finite sample")
		}
		peak = max(peak, math.Abs(s))
	}
	if peak == 0 {
		return nil, errors.New("empty or silent recording")
	}
	return trimLeadingSilence(x, peak*1e-4), nil
}

// FitDecay fits a straight line in dB to the post-peak RMS envelope. The
// waveguide recirculates once per pitch period, the modal core once per sample.
func FitDecay(x []float64, rate, note int) (DecayFit, error) {
	x, err := fitSignal(x, rate, note)
	if err != nil {
		return DecayFit{}, err
	}
	hop := rate / 100
	slope := decaySlopeDBPerS(rmsEnvelope(x, 4*hop, hop), float64(hop)/float64(rate))
	if !isFinite(slope) || slope >= 0 {
		return DecayFit{}, errors.New("no measurable decaying envelope")
	}
	return DecayFit{-60 / slope, math.Pow(10, slope/(20*MIDIToHz(note))), math.Pow(10, slope/(20*float64(rate)))}, nil
}

// FitDispersion regresses (frequency/order)^2 against order^2. The intercept
// estimates the unstretched pitch squared so tuning offset cannot mimic stretch.
func FitDispersion(x []float64, rate, note int) (DispersionFit, error) {
	x, err := fitSignal(x, rate, note)
	if err != nil {
		return DispersionFit{}, err
	}
	p, ok := analyzePartialsHint(x, rate, MIDIToHz(note))
	if !ok {
		return DispersionFit{}, errors.New("no measurable partial series")
	}
	peak := 0.
	for _, a := range p.amp {
		peak = max(peak, a)
	}
	var sx, sy, sxx, sxy, n float64
	for k := 1; k <= p.count; k++ {
		// Ignore peaks below -40 dB and searches pinned to an edge.
		if !p.found[k] || p.amp[k] < peak*.01 {
			continue
		}
		f := p.freq[k] / float64(k)
		if math.Abs(f/p.f0-1) >= partialSearchFrac {
			continue
		}
		u, v := float64(k*k), f*f
		sx += u
		sy += v
		sxx += u * u
		sxy += u * v
		n++
	}
	if n < 3 {
		return DispersionFit{}, errors.New("need at least three usable partials")
	}
	b := (n*sxy - sx*sy) / (sxx*sy - sx*sxy)
	if !isFinite(b) || b > .12 {
		return DispersionFit{}, errors.New("invalid partial stretch")
	}
	b = max(b, 0)
	return DispersionFit{b, b / .12, int(n)}, nil
}
