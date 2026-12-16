package performance

import (
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/measured"
)

// Bank and Zone retain the PianoLab API for measured instruments.
type Bank = measured.Bank
type Zone = measured.Zone

// DecodeBank reads a compressed measured instrument.
func DecodeBank(data []byte) (*Bank, error) { return measured.DecodeBank(data) }

// RenderLayer renders one excitation at the study sample rate.
func RenderLayer(poles []modal.Pole, l, length int) []float64 {
	return measured.RenderLayer(poles, l, length)
}

func mix(b *Bank, notes []note, frames int) ([]float32, error) {
	audio := make([]float64, frames)
	for _, n := range notes {
		z, err := b.ZoneFor(n.key)
		if err != nil {
			return nil, err
		}
		release := int(z.Release * sr)
		hold := n.end - n.start
		length := min(frames-n.start, hold+release)
		x := RenderLayer(b.Excite(z, n.key, float64(n.velocity)), 0, max(sr/5, length))
		var power float64
		for _, s := range x[:sr/5] {
			power += s * s
		}
		if !(power > 0) || math.IsInf(power, 0) {
			return nil, fmt.Errorf("invalid output for key %d", n.key)
		}
		gain := math.Pow(float64(n.velocity)/127, 1.5) / math.Sqrt(power/(sr/5))
		for j, s := range x[:length] {
			if j >= hold {
				s *= math.Exp(-10 * float64(j-hold) / float64(max(1, release-1)))
			}
			audio[n.start+j] += s * gain
		}
	}
	stereo := make([]float32, 2*frames)
	for i, x := range audio {
		stereo[2*i], stereo[2*i+1] = float32(x*.08), float32(x*.08)
	}
	return stereo, nil
}
