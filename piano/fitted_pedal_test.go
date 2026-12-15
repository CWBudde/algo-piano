//go:build amd64 && !purego

package piano

import (
	"math"
	"testing"
)

// Compare the full sympathetic loop against the previous arena path. The
// vector kernel changes the order of summation within each string.
func TestFittedModalPedalParity(t *testing.T) {
	if !vectorAvailable(48) {
		t.Skip("requires AVX2")
	}
	for _, sound := range []string{"steinway", "salamander"} {
		t.Run(sound, func(t *testing.T) {
			fast := fullRangePiano(t, StringModelModal, sound, 48000)
			ref := fullRangePiano(t, StringModelModal, sound, 48000)
			sb := ref.ringing.bank
			for n := 21; n <= 108; n++ {
				if !fast.ringing.bank.modalGroups[n].vectorFit {
					t.Fatalf("missing vector path for %d", n)
				}
				g := sb.modalGroups[n]
				g.vectorFit = false
				clear(g.acc)
			}
			sb.modalArena = newModalArena(sb.modalGroups[:], 88)
			var a, b [256]float32
			var signal, residual float64
			for block := range 64 {
				for _, p := range []*Piano{fast, ref} {
					switch block {
					case 0:
						p.SetSustainPedal(true)
						for _, n := range []int{32, 52, 60, 67, 79, 96} {
							p.NoteOn(n, 92)
						}
					case 9:
						for _, n := range []int{32, 52, 60, 67, 79, 96} {
							p.NoteOff(n)
						}
					case 24:
						p.NoteOn(60, 73)
					case 31:
						p.NoteOff(60)
					case 37:
						p.SetSustainPedalAmount(.43)
					case 45:
						p.SetSustainPedal(false)
					}
				}
				fast.ProcessInto(a[:])
				ref.ProcessInto(b[:])
				for i, x := range a {
					diff := float64(x) - float64(b[i])
					signal += float64(b[i]) * float64(b[i])
					residual += diff * diff
				}
			}
			db := 10 * math.Log10(residual/signal)
			t.Logf("relative render error %.1f dB", db)
			if !(signal > 0 && db < -80) {
				t.Fatalf("unexpected render difference %.1f dB", db)
			}
		})
	}
}
