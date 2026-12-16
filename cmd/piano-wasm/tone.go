package main

import "math"

// physicalTone acts on the stereo voice before the shared output effects.
type physicalTone struct {
	gain, shelf, pole                   float64
	targetGain, targetShelf, targetPole float64
	state                               [2]float64
	cutoff                              float64
	ramp, remaining                     int
	started                             bool
}

func newPhysicalTone(rate int) physicalTone {
	t := physicalTone{cutoff: math.Tan(math.Pi * 2000 / float64(rate)), ramp: rate / 100}
	t.setGain(1)
	t.setBrightness(0)
	return t
}

func (t *physicalTone) setGain(gain float64) {
	t.targetGain = gain
	t.smooth()
}

func (t *physicalTone) setBrightness(db float64) {
	// Bilinear first-order shelf. Offset the pole by half the requested
	// dB gain so the midpoint stays at 2 kHz for both boost and cut.
	g := math.Pow(10, db/20)
	t.targetShelf = g - 1
	t.targetPole = t.cutoff * math.Sqrt(g)
	t.smooth()
}

func (t *physicalTone) smooth() {
	// Restore saved settings before the first strike. Ramp live edits over 10 ms.
	if !t.started {
		t.gain, t.shelf, t.pole = t.targetGain, t.targetShelf, t.targetPole
		return
	}
	t.remaining = t.ramp
}

func (t *physicalTone) process(out []float32) {
	t.started = true
	if t.remaining == 0 && t.gain == 1 && t.shelf == 0 {
		return
	}
	for i := 0; i < len(out); i += 2 {
		if t.remaining > 0 {
			k := 1 / float64(t.remaining)
			t.gain += (t.targetGain - t.gain) * k
			t.shelf += (t.targetShelf - t.shelf) * k
			t.pole += (t.targetPole - t.pole) * k
			t.remaining--
			if t.remaining == 0 && t.shelf == 0 {
				t.state = [2]float64{}
			}
		}
		for ch := range t.state {
			x := float64(out[i+ch])
			if t.shelf != 0 {
				high := (x - t.state[ch]) / (1 + t.pole)
				t.state[ch] += 2 * t.pole * high
				x += t.shelf * high
			}
			out[i+ch] = float32(x * t.gain)
		}
	}
}
