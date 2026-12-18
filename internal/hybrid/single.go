package hybrid

import (
	"fmt"
	"io"
)

// SingleBank holds one measured strike per key. A single layer needs no
// velocity interpolation, phase alignment or duplicate attack buffers.
type SingleBank [128]*layer

// DecodeSingle prepares the I<key>-0 records outside the audio callback.
func DecodeSingle(src io.Reader, first, last int) (*SingleBank, error) {
	return DecodeSingleSustain(src, nil, first, last)
}

// DecodeSingleSustain optionally replaces the ringing portion of individual
// strikes. Sustain records start at time zero in units of the original
// strike's opening RMS. Missing keys retain the original response.
func DecodeSingleSustain(src, sustain io.Reader, first, last int) (*SingleBank, error) {
	if first < 0 || last >= 128 || last < first {
		return nil, fmt.Errorf("invalid single-layer range")
	}
	rows, err := recordsFrom(src)
	if err != nil {
		return nil, err
	}
	var tails map[string]record
	if sustain != nil {
		tails, err = recordsFrom(sustain)
		if err != nil {
			return nil, err
		}
		if len(tails) == 0 {
			return nil, fmt.Errorf("empty sustain bank")
		}
	}
	phases := noisePhases()
	b := new(SingleBank)
	for key := first; key <= last; key++ {
		id := fmt.Sprintf("I%d-0", key)
		l := new(layer)
		_, signal, err := l.load(rows[id], phases)
		if err != nil {
			return nil, fmt.Errorf("hybrid %s: %w", id, err)
		}
		if r, ok := tails[id]; ok {
			poles, err := r.decodePoles()
			if err != nil {
				return nil, fmt.Errorf("sustain %s: %w", id, err)
			}
			// Fold the crossfade into the existing attack residual at load time.
			// Playback uses just one loop and the usual 32 corrections per note.
			l = &layer{delay: r.D, scale: 1}
			l.prepare(poles, r.Count)
			var s stream
			s.start(l, 1)
			var body [attackSize]float64
			for i := 0; i < len(body); i += quantum {
				s.add(body[i : i+quantum])
			}
			for i, x := range body {
				l.attack[i] = float32(taper(i) * (signal[i] - x))
			}
		}
		l.poles = nil
		b[key] = l
	}
	return b, nil
}

// StartSingle starts a measured strike at the requested opening RMS.
// The caller applies velocity once when calculating rms.
func (v *Voice) StartSingle(b *SingleBank, key, rate int, rms float64) bool {
	if key < 0 || key >= len(b) || b == nil || b[key] == nil || rate <= 0 {
		return false
	}
	l := b[key]
	v.blend = nil
	v.tail.groups = nil
	v.layers[1].gain = 0
	v.layers[0].start(l, rms*l.scale)
	v.prime(rate)
	return true
}
