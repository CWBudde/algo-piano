//go:build !js && !wasip1

package piano

import (
	"math"
	"testing"
)

// The 263 Hz board mode loads C4 strongly. Check that projecting the
// compensating strike preserves its original level across touch layers.
func TestModalBoardStrikeCalibration(t *testing.T) {
	const rate = 48000
	for _, sound := range []string{"steinway", "yamaha-c3"} {
		reference := boardPiano(t, StringModelModal, sound, rate, BridgeParallel, bridgeFit{})
		physical := boardPiano(t, StringModelModal, sound, rate, BridgePassive, bridgeFit{})
		for _, velocity := range []int{32, 80, 127} {
			strike := func(p *Piano) float64 {
				p.Reset()
				p.NoteOn(60, velocity)
				return level(boardRender(p, rate/5))
			}
			delta := strike(physical) - strike(reference)
			if !(math.Abs(delta) <= .25) {
				t.Errorf("%s C4 velocity %d: attack level shifted by %.3f dB", sound, velocity, delta)
			}
		}
	}
}
