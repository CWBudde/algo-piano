//go:build !js && !wasip1

package piano

import (
	"fmt"
	"math"
	"os"
	"testing"
)

func TestReceiverStress(t *testing.T) {
	if os.Getenv("PIANO_RESONANCE_STRESS") != "1" {
		t.Skip("set PIANO_RESONANCE_STRESS=1 to run the full 88-key stress matrix")
	}
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
			for _, sr := range []int{44100, 48000} {
				t.Run(fmt.Sprintf("%s/%s/%d", model, sound, sr), func(t *testing.T) {
					t.Parallel()
					p := fullRangePiano(t, model, sound, sr)
					if sound == "steinway" {
						p.resonance.injectionGain = maxResonanceGain
					}
					p.SetSustainPedal(true)
					var buf [256]float32
					var peak float64
					rms := func(seconds int) float64 {
						var pow float64
						for left := sr * seconds; left > 0; left -= 128 {
							n := min(left, 128)
							p.ProcessInto(buf[:n*2])
							for j := 0; j < n; j++ {
								x := float64(buf[2*j])
								pow += x * x
								peak = max(peak, math.Abs(x))
							}
						}
						return 10 * math.Log10(pow/float64(sr*seconds))
					}
					for _, keys := range [][]int{{24, 36, 43, 48, 55, 60, 64, 67, 72, 76}, {21, 33, 45, 57, 69, 81, 93, 105}, {38, 50, 53, 57, 62, 65, 69, 74}} {
						for _, k := range keys {
							p.NoteOn(k, 105)
						}
						rms(1)
						for _, k := range keys {
							p.NoteOff(k)
						}
					}
					start := rms(1)
					wait := 3
					if sound == "steinway" {
						wait = 16
					}
					rms(wait)
					end := rms(1)
					p.SetSustainPedal(false)
					rms(1)
					off := rms(1)
					t.Logf("peak %.3f, free %.2f -> %.2f dBFS, damped %.2f", peak, start, end, off)
					if !(end < start-3 && off < -100 && peak < 2) {
						t.Fatal("excessive peak, growing tail or failed damping")
					}
				})
			}
		}
	}
}
