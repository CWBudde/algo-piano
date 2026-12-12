//go:build js && wasm

package main

import (
	"math"
	"syscall/js"
	"testing"
)

// Exercise the actual JS globals, including conversion of note numbers,
// boolean pedal state, fractional depth and the audio buffer pointer.
func TestWebNoteAndPedal(t *testing.T) {
	registerExports()
	jsHost := js.Global()
	render := func(t *testing.T, blocks int) float64 {
		var energy float64
		for range blocks {
			if jsHost.Call("wasmProcessBlock", 128).Int() == 0 {
				t.Fatal("missing audio pointer")
			}
			for _, sample := range outputBuffer {
				energy += float64(sample) * float64(sample)
			}
		}
		return math.Sqrt(energy / float64(blocks*256))
	}
	for _, model := range []string{"dwg", "modal"} {
		t.Run(model, func(t *testing.T) {
			tail := func(depth any) float64 {
				jsHost.Call("wasmInit", 48000)
				if !jsHost.Call("wasmSetStringModel", model).Bool() {
					t.Fatal("model selection failed")
				}
				jsHost.Call("wasmKeyDown", 60)
				if render(t, 4) != 0 {
					t.Fatal("silent key generated audio")
				}
				jsHost.Call("wasmNoteOff", 60)
				jsHost.Call("wasmNoteOn", 60, 96)
				if !(render(t, 30) > 0) {
					t.Fatal("note did not sound")
				}
				if _, ok := depth.(bool); ok {
					jsHost.Call("wasmSetSustain", depth)
				} else {
					jsHost.Call("wasmSetSustainAmount", depth)
				}
				jsHost.Call("wasmNoteOff", 60)
				render(t, 50)
				rms := render(t, 20)
				jsHost.Call("wasmSetSustain", false)
				render(t, 140)
				if after := render(t, 20); depth == true && !(after < rms*0.25) {
					t.Errorf("pedal up did not damp released key: %g to %g", rms, after)
				}
				return rms
			}
			off, half, full := tail(false), tail(0.5), tail(true)
			t.Logf("released RMS pedal up/half/down %g %g %g", off, half, full)
			if !(off < half && half < full) || tail(0) != off || tail(1) != full {
				t.Fatal("continuous damper response or boolean endpoints changed")
			}
		})
	}
}
