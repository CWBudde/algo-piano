//go:build !js && !wasip1

package piano

import (
	"fmt"
	"math"
	"os"
	"testing"
)

// Set PIANO_BOARD_AUDIT to a directory to record fresh validation notes,
// 88-key attack deviations and direct receiver measurements. Keep the
// recordings separate from the original calibration/validation grid.
func TestBoardAudit(t *testing.T) {
	dir := os.Getenv("PIANO_BOARD_AUDIT")
	if dir == "" {
		t.Skip("offline board audit")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
			t.Run(string(m)+"-"+sound, func(t *testing.T) {
				t.Parallel()
				for _, sr := range []int{48000, 44100} {
					a := boardPiano(t, m, sound, sr, BridgePassive, bridgeFit{})
					p := boardPiano(t, m, sound, sr, BridgeParallel, bridgeFit{})
					for n := 21; n <= 108; n++ {
						for i, v := range []int{32, 80, 127} {
							frames := sr / 5
							validate := false
							switch n {
							case 49, 54, 58, 62, 69, 74, 79, 82:
								validate = sr == 48000
							}
							if validate {
								frames = sr * 2
							}
							var db [2]float64
							for j, engine := range []*Piano{p, a} {
								engine.Reset()
								engine.NoteOn(n, v)
								y := boardRender(engine, frames)
								db[j] = level(y[:sr/5])
								if validate {
									mode := []BridgeMode{BridgeParallel, BridgePassive}[j]
									saveBoard(t, dir, fmt.Sprintf("%s-%s-%s-%d-%d", m, sound, mode, n, i), y)
								}
							}
							if math.IsNaN(db[1]-db[0]) || math.IsInf(db[1]-db[0], 0) {
								t.Fatal(n, v, db)
							} else if math.Abs(db[1]-db[0]) > 0.25 {
								t.Errorf("attack outside tolerance at %d Hz, key %d velocity %d: %v", sr, n, v, db)
							}
							t.Logf("attack %s %s %d %d %d %.5f", m, sound, sr, n, v, db[1]-db[0])
						}
					}
				}
			})
		}
	}
}

func TestBoardOctaves(t *testing.T) {
	if os.Getenv("PIANO_BOARD_OCTAVES") == "" {
		t.Skip("offline octave sweep")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		a := boardPiano(t, m, "steinway", 48000, BridgePassive, bridgeFit{})
		for n := 36; n <= 72; n++ {
			a.Reset()
			a.KeyDown(n)
			a.NoteOn(n+12, 96)
			attack := level(boardRender(a, 4800))
			a.NoteOff(n + 12)
			boardRender(a, 12000)
			var e float64
			for range 130 {
				boardRender(a, 127)
				v := float64(a.ringing.bank.sampleOut[n])
				e += v * v
			}
			transfer := 10*math.Log10(e/130) - attack
			if math.IsNaN(transfer) || math.IsInf(transfer, 0) || transfer < -60 {
				t.Errorf("%s key %d transfer %.2f dB", m, n, transfer)
			}
			t.Logf("transfer %s %d %.2f", m, n, transfer)
		}
	}
}

// Compare the same gesture away from the original C3/C4 example.
func TestBoardOctaveClips(t *testing.T) {
	dir := os.Getenv("PIANO_BOARD_LISTEN")
	if dir == "" {
		t.Skip("offline octave comparison")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, mode := range []BridgeMode{BridgeParallel, BridgePassive, BridgeUncoupled} {
			a := boardPiano(t, m, "steinway", 48000, mode, bridgeFit{})
			var y []float32
			for _, n := range []int{36, 45, 50, 57, 64, 69} {
				a.Reset()
				a.KeyDown(n)
				a.NoteOn(n+12, 96)
				y = append(y, boardRender(a, 4800)...)
				a.NoteOff(n + 12)
				y = append(y, boardRender(a, 86400)...)
				a.NoteOff(n)
				y = append(y, boardRender(a, 14400)...)
			}
			saveBoard(t, dir, fmt.Sprintf("%s-%s-registers", m, mode), y)
		}
	}
}
