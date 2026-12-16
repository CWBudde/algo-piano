//go:build !js && !wasip1

package piano

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func boardPiano(t testing.TB, m StringModel, sound string, rate int, mode BridgeMode, f bridgeFit) *Piano {
	t.Helper()
	p := NewDefaultParams()
	p.StringModel = m
	p.MinNote, p.MaxNote = 21, 108
	p.BridgeMode = mode
	p.boardFit = f
	p.UnisonCrossfeed, p.BridgeCoupling = .0001, .004
	if m == StringModelModal {
		p.UnisonCrossfeed, p.BridgeCoupling = .000002, .000002
	}
	p.ModalGainExponent = .5
	p.ResonanceGain = .00003
	p.ResonanceEnabled = true
	p.RoomWetMix = 0
	for n := 21; n <= 108; n++ {
		p.PerNote[n] = &NoteParams{StrikePosition: .119}
	}
	a, err := NewFittedPianoWithSound(rate, 16, p, 144, sound)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func boardRender(p *Piano, count int) []float32 {
	y := make([]float32, count)
	var buf [256]float32
	for i := 0; i < count; i += 128 {
		k := min(128, count-i)
		p.ProcessInto(buf[:k*2])
		for j := range k {
			y[i+j] = buf[2*j]
		}
	}
	return y
}

func level(y []float32) float64 {
	var e float64
	for _, x := range y {
		e += float64(x) * float64(x)
	}
	return 10 * math.Log10(e/float64(len(y)))
}

func TestBridgeStudy(t *testing.T) {
	dir := os.Getenv("PIANO_BOARD_DIR")
	if dir == "" {
		t.Skip("offline calibration")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
			t.Run(string(m)+"-"+sound, func(t *testing.T) {
				t.Parallel()
				for _, k := range []float64{0, .0006, .0012, .0024, .0048} {
					for _, loss := range []float64{1, .8, .6, 1.2, 1.5, 2} {
						if k == 0 && loss != 1 {
							continue
						}
						mode := BridgePassive
						if k == 0 {
							mode = BridgeParallel
						}
						a := boardPiano(t, m, sound, 48000, mode, bridgeFit{k, loss, loss})
						prefix := fmt.Sprintf("%s-%s-%g-%g", m, sound, k, loss)
						for _, n := range []int{52, 64, 76} {
							a.Reset()
							a.NoteOn(n, 80)
							saveBoard(t, dir, prefix+fmt.Sprint("-", n), boardRender(a, 96000))
						}
						a.Reset()
						a.KeyDown(48)
						a.NoteOn(60, 96)
						boardRender(a, 4800)
						a.NoteOff(60)
						y := boardRender(a, 60000)
						t.Logf("%s %.2f", prefix, level(y[48000:]))
						saveBoard(t, dir, prefix+"-tail", y[48000:])
					}
				}
			})
		}
	}
}
func saveBoard(t *testing.T, dir, name string, y []float32) {
	f, e := os.Create(filepath.Join(dir, name+".f32"))
	if e != nil {
		t.Fatal(e)
	}
	if e = binary.Write(f, binary.LittleEndian, y); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestBoardPedal(t *testing.T) {
	if os.Getenv("PIANO_BOARD_STRESS") == "" {
		t.Skip("long tail")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, rate := range []int{44100, 48000} {
			t.Run(fmt.Sprint(m, rate), func(t *testing.T) {
				t.Parallel()
				a := boardPiano(t, m, "steinway", rate, BridgePassive, bridgeFit{})
				a.SetSustainPedal(true)
				keys := []int{28, 36, 43, 48, 55, 60, 64, 67, 72, 84}
				for _, n := range keys {
					a.NoteOn(n, 100)
				}
				first := level(boardRender(a, rate))
				if len(a.ringing.bank.activeNotes) != 88 {
					t.Fatal("missing strings")
				}
				for _, n := range keys {
					a.NoteOff(n)
				}
				var last float64
				for i := 1; i < 60; i++ {
					last = level(boardRender(a, rate))
					if !(last < first+2) {
						t.Fatal(i, last)
					}
				}
				t.Log(first, last)
				if last > first-30 {
					t.Fatal("tail did not decay")
				}
			})
		}
	}
}

func TestBoardExamples(t *testing.T) {
	dir := os.Getenv("PIANO_BOARD_LISTEN")
	if dir == "" {
		t.Skip("offline listening comparison")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, mode := range []BridgeMode{BridgeParallel, BridgePassive, BridgeUncoupled} {
			t.Run(string(m)+"-"+string(mode), func(t *testing.T) {
				t.Parallel()
				a := boardPiano(t, m, "steinway", 48000, mode, bridgeFit{})
				prefix := fmt.Sprintf("%s-%s-", m, mode)
				var y []float32
				play := func(n int) { y = append(y, boardRender(a, n)...) }
				for _, keys := range [][]int{{60}, {48, 55, 60, 64, 67}} {
					a.Reset()
					for _, k := range keys {
						a.NoteOn(k, 90)
					}
					play(96000)
					for _, k := range keys {
						a.NoteOff(k)
					}
					play(24000)
				}
				saveBoard(t, dir, prefix+"notes", y)
				a.Reset()
				y = nil
				a.KeyDown(48)
				a.NoteOn(60, 96)
				play(4800)
				a.NoteOff(60)
				play(144000)
				a.NoteOff(48)
				play(24000)
				saveBoard(t, dir, prefix+"octave", y)
				a.Reset()
				y = nil
				f, e := os.Open("../scripts/kawai-dwg/listen/prelude.txt")
				if e != nil {
					t.Fatal(e)
				}
				defer func() { _ = f.Close() }()
				var frame, n, v int
				for {
					_, err := fmt.Fscan(f, &frame, &n, &v)
					if err != nil {
						if err != io.EOF {
							t.Fatal(err)
						}
						break
					}
					play(frame - len(y))
					switch {
					case n < 0:
						a.SetSustainPedal(v >= 64)
					case v == 0:
						a.NoteOff(n)
					default:
						a.NoteOn(n, v)
					}
				}
				play(96000)
				saveBoard(t, dir, prefix+"prelude", y)
			})
		}
	}
}

func TestBoardValidation(t *testing.T) {
	dir := os.Getenv("PIANO_BOARD_VALIDATE")
	if dir == "" {
		t.Skip("offline validation")
	}
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
			t.Run(string(m)+"-"+sound, func(t *testing.T) {
				t.Parallel()
				for _, mode := range []BridgeMode{BridgeParallel, BridgePassive} {
					a := boardPiano(t, m, sound, 48000, mode, bridgeFit{})
					for _, n := range []int{48, 55, 60, 67, 72, 81} {
						for _, v := range []int{0, 2} {
							a.Reset()
							a.NoteOn(n, []int{32, 80, 127}[v])
							saveBoard(t, dir, fmt.Sprintf("%s-%s-%s-%d-%d", m, sound, mode, n, v), boardRender(a, 96000))
						}
					}
				}
			})
		}
	}
}

func TestPassiveExchange(t *testing.T) {
	for _, tc := range [][2]float64{{1, 0}, {.999, 0}, {1, 1500}, {.999, 5000}} {
		radius := tc[0]
		var b soundboard
		b.mobility = tc[1]
		for i := range b.pole {
			a := float64(i+1) * .12
			b.pole[i] = complex(radius*math.Cos(a), radius*math.Sin(a))
		}
		energy := func(x, y float64) float64 {
			e := x*x + y*y
			for _, z := range b.state {
				e += real(z)*real(z) + imag(z)*imag(z)
			}
			return e
		}
		for i := range 10000 {
			x, y := math.Sin(float64(i)*.07), math.Cos(float64(i)*.11)
			before := energy(x, y)
			v := b.scatter(.02*x+.03*y, .0013)
			force := 2*(.02*x+.03*y) - .0013*v
			d := energy(x-.02*v, y-.03*v) - before + b.mobility*force*force
			if d > 1e-11 || radius == 1 && math.Abs(d) > 1e-11 {
				t.Fatalf("step %d energy change %g", i, d)
			}
		}
	}
}

func TestPassiveTransfer(t *testing.T) {
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		t.Run(string(m), func(t *testing.T) {
			a := boardPiano(t, m, "steinway", 48000, BridgePassive, bridgeFit{})
			if a.resonance != nil || a.ringing.bank.couplingEnabled || a.SetCouplingMode(CouplingModeStatic) {
				t.Fatal("other resonance path active")
			}
			take := func(held, source int, hit bool, pedal float32) []float32 {
				a.Reset()
				if held != 0 {
					if hit {
						a.NoteOn(held, 96)
					} else {
						a.KeyDown(held)
					}
				}
				boardRender(a, 48000)
				if source < 0 {
					a.KeyDown(60)
				} else if source != 0 {
					a.NoteOn(source, 96)
				}
				boardRender(a, 4800)
				if source < 0 {
					a.NoteOff(60)
				} else if source != 0 {
					a.NoteOff(source)
				}
				boardRender(a, 24000)
				y := boardRender(a, 48000)
				if held != 0 {
					a.SetSustainPedalAmount(pedal)
					a.NoteOff(held)
				}
				boardRender(a, 7200)
				return append(y, boardRender(a, 4800)...)
			}
			diff := func(held, src int, hit bool) float64 {
				y := take(held, src, hit, 0)
				solo := take(0, src, false, 0)
				base := take(held, 0, hit, 0)
				for i := range y {
					y[i] -= base[i] + solo[i]
				}
				return level(y[:48000])
			}
			octave := diff(48, 60, false)
			// When the second port opens, the original ringing C3 also excites C4.
			// Compare strike histories with the same C4 key motion in the silent arm.
			y := take(48, 60, true, 0)
			base := take(48, -1, true, 0)
			solo := take(0, 60, false, 0)
			for i := range y {
				y[i] -= base[i] + solo[i]
			}
			hit := level(y[:48000])
			near := diff(48, 61, false)
			reverse := diff(60, 48, false)
			fifth := diff(48, 55, false)
			far := diff(48, 58, false)
			t.Log("octave, struck, adjacent, reverse, fifth, unrelated", octave, hit, near, reverse, fifth, far)
			if !(octave > -86 && octave > near+6 && math.Abs(octave-hit) < 1 && reverse > -105 && fifth > far) {
				t.Error("transfer")
			}
			var prev float64
			for _, d := range []float32{0, .5, 1} {
				y := take(48, 60, false, d)
				db := level(y[48000:])
				t.Log(d, db)
				if d > 0 && db <= prev {
					t.Error("damper order")
				}
				prev = db
			}
		})
	}
}

func BenchmarkPassiveSustain(b *testing.B) {
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		b.Run(string(m), func(b *testing.B) {
			a := boardPiano(b, m, "steinway", 48000, BridgePassive, bridgeFit{})
			a.SetSustainPedal(true)
			var out [256]float32
			for _, n := range []int{48, 55, 60, 64, 67, 72} {
				a.NoteOn(n, 92)
			}
			for range 24 {
				a.ProcessInto(out[:])
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				a.ProcessInto(out[:])
				a.ProcessInto(out[:])
			}
		})
	}
}

func TestPassiveRegisters(t *testing.T) {
	for _, m := range []StringModel{StringModelDWG, StringModelModal} {
		a := boardPiano(t, m, "steinway", 44100, BridgePassive, bridgeFit{})
		for _, held := range []int{24, 48, 72, 93} {
			for _, interval := range []int{7, 10, 12} {
				a.Reset()
				a.KeyDown(held)
				for range 2 {
					a.NoteOn(held+interval, 100)
					boardRender(a, 4410)
					a.NoteOff(held + interval)
					boardRender(a, 2205)
				}
				// Probe the receiver itself before the body, even if the source
				// hasn't finished damping yet.
				var energy float64
				for range 80 {
					boardRender(a, 125)
					x := float64(a.ringing.bank.sampleOut[held])
					energy += x * x
				}
				if !(energy > 0 && energy < 80) {
					t.Errorf("%s key %d interval %d: energy %g", m, held, interval, energy)
				}
				a.Reset()
				for _, x := range boardRender(a, 256) {
					if x != 0 {
						t.Fatal("board leaked through reset")
					}
				}
			}
		}
	}
}

func TestFittedSwitchRejectsIncompatibleBank(t *testing.T) {
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		a := boardPiano(t, model, "steinway", 48000, BridgePassive, bridgeFit{})
		other := StringModelDWG
		if model == other {
			other = StringModelModal
		}
		if !a.SetStringModel(model) || a.SetStringModel(other) {
			t.Fatal("unexpected fitted switch", model)
		}
		a.NoteOn(60, 96)
		if !(level(boardRender(a, 4800)) > -50) {
			t.Fatal("lost fitted voice", model)
		}
	}
}
