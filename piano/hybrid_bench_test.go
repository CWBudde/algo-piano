package piano

import (
	"fmt"
	"os"
	"testing"
)

// BenchmarkSteinwayStreaming uses the common web range on native and WASM.
// Set PIANO_HYBRID_BANK to the private gzip file to include the third core.
func BenchmarkSteinwayStreaming(b *testing.B) {
	benchmarkSteinway(b, BridgeParallel)
}

// BenchmarkSteinwayUncoupled removes sympathetic and cross-string paths.
func BenchmarkSteinwayUncoupled(b *testing.B) { benchmarkSteinway(b, BridgeUncoupled) }

func benchmarkSteinway(b *testing.B, bridge BridgeMode) {
	models := []StringModel{StringModelDWG, StringModelModal}
	var bank *HybridBank
	if path := os.Getenv("PIANO_HYBRID_BANK"); path != "" {
		f, err := os.Open(path)
		if err != nil {
			b.Fatal(err)
		}
		defer f.Close()
		if refit := os.Getenv("PIANO_HYBRID_REFIT"); refit != "" {
			r, e := os.Open(refit)
			if e != nil {
				b.Fatal(e)
			}
			defer r.Close()
			bank, err = LoadHybridSustainBank(f, r, 48, 83)
		} else {
			bank, err = LoadHybridBank(f, 48, 83)
		}
		if err != nil {
			b.Fatal(err)
		}
		models = append(models, StringModelHybrid)
	}
	for _, n := range []int{1, 8, 16} {
		for _, model := range models {
			b.Run(fmt.Sprintf("%s/%d", model, n), func(b *testing.B) {
				p := NewDefaultParams()
				p.StringModel = model
				p.BridgeMode = bridge
				p.MinNote, p.MaxNote = 48, 83
				p.RoomWetMix = 0
				p.ResonanceEnabled, p.ResonanceGain = true, .00003
				p.UnisonCrossfeed, p.BridgeCoupling = .0001, .004
				if model == StringModelModal {
					p.UnisonCrossfeed, p.BridgeCoupling = .000002, .000002
				}
				p.ModalGainExponent = .5
				for k := 48; k <= 83; k++ {
					p.PerNote[k] = &NoteParams{StrikePosition: .119}
				}
				var inst *Piano
				var err error
				if model == StringModelHybrid {
					inst, err = NewHybridPiano(48000, 16, p, bank)
				} else {
					inst, err = NewFittedPiano(48000, 16, p, 144)
				}
				if err != nil {
					b.Fatal(err)
				}
				var out [256]float32
				render := func() {
					inst.Reset()
					for j := 0; j < n; j++ {
						inst.NoteOn(48+(12+7*j)%36, 96)
					}
					var power float32
					for range 375 {
						inst.ProcessInto(out[:])
						power += out[0] * out[0]
					}
					if !(power > 0 && power < 1e6) {
						b.Fatal("invalid render", power)
					}
				}
				render()
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					render()
				}
			})
		}
	}
}
