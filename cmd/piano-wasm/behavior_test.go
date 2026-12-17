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
	for _, model := range []string{"dwg", "modal", "compact", "steinway", "salamander"} {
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

func TestWebCompactControls(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 44100)
	render := func() float64 {
		var peak float64
		for range 24 {
			host.Call("wasmProcessBlock", 128)
			for _, x := range outputBuffer {
				peak = max(peak, math.Abs(float64(x)))
			}
		}
		return peak
	}
	for _, note := range []int{60, 64, 67, 83} {
		host.Call("wasmNoteOn", note, 96)
	}
	if p := render(); !(p > 0 && p < 2) {
		t.Fatalf("compact chord peak %g", p)
	}
	for _, name := range []string{"noise", "partial1", "partials"} {
		if !host.Call("wasmSetCompactParameter", name, 0).Bool() {
			t.Fatal(name)
		}
	}
	render()
	if render() != 0 {
		t.Fatal("muted spectrum still audible")
	}
	host.Call("wasmSetStringModel", "dwg")
	host.Call("wasmNoteOn", 60, 118)
	if render() == 0 {
		t.Fatal("DWG silent")
	}
	host.Call("wasmSetStringModel", "compact")
	if render() != 0 {
		t.Fatal("compact strike survived switch")
	}
	host.Call("wasmSetStringModel", "dwg")
	if render() != 0 {
		t.Fatal("frozen DWG tail")
	}
}

func TestWebModelEdits(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 48000)
	host.Call("wasmSetLimiterEnabled", true)
	defer host.Call("wasmSetLimiterEnabled", false)
	for _, model := range []string{"dwg", "modal"} {
		if !host.Call("wasmSetStringModel", model, `{"output_gain":5}`).Bool() {
			t.Fatal("valid override rejected")
		}
		if host.Call("wasmSetStringModel", model, `{"modal_partials":0}`).Bool() {
			t.Fatal("invalid override accepted")
		}
		for _, note := range []int{60, 64, 67, 72, 76, 79, 83} {
			host.Call("wasmNoteOn", note, 127)
		}
		var peak float64
		for range 64 {
			host.Call("wasmProcessBlock", 128)
			for _, x := range outputBuffer {
				peak = max(peak, math.Abs(float64(x)))
			}
		}
		if !(peak > 0 && peak <= limiterPeak+1e-6) {
			t.Fatal(model, peak)
		}
	}
}

func TestWebModelAndSound(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 48000)
	for _, model := range []string{"compact", "dwg", "modal"} {
		var previous float64
		for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
			if !host.Call("wasmSetStringModel", model, "{}", sound).Bool() {
				t.Fatalf("cannot select %s %s", model, sound)
			}
			if host.Call("wasmSetStringModel", model, "{}", "compact").Bool() {
				t.Fatal("invalid sound accepted")
			}
			host.Call("wasmNoteOn", 60, 80)
			var energy float64
			for range 24 {
				host.Call("wasmProcessBlock", 128)
				for _, x := range outputBuffer {
					energy += float64(x * x)
				}
			}
			if !(energy > 0 && energy < 1e5) || energy == previous {
				t.Fatalf("%s %s invalid or identical attack energy %g", model, sound, energy)
			}
			previous = energy
		}
	}
}

func TestWebReverb(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 48000)
	defer host.Call("wasmSetReverbEnabled", false)
	check := func(wet, size float64) {
		t.Helper()
		for channel, room := range reverbs {
			if room.Wet() != wet || room.RoomSize() != size || room.Dry() != 1 {
				t.Fatalf("channel %d: wet %g, size %g, dry %g", channel, room.Wet(), room.RoomSize(), room.Dry())
			}
		}
	}
	check(.2, .72)
	host.Call("wasmSetReverbEnabled", true)
	host.Call("wasmSetReverbAmount", .4)
	check(.4, .72)
	host.Call("wasmSetReverbRoomSize", -1)
	check(.4, 0)
	host.Call("wasmSetReverbRoomSize", 1)
	check(.4, .98)

	// Compare late impulse energy at constant wet gain.
	tail := func(size float64) float64 {
		host.Call("wasmSetReverbRoomSize", size)
		room := reverbs[0]
		room.Reset()
		room.ProcessSample(1)
		var energy float64
		for i := range 24000 {
			x := room.ProcessSample(0)
			if i >= 12000 {
				energy += x * x
			}
		}
		return energy
	}
	small, large := tail(.3), tail(.9)
	if !(large > small && large > 0) {
		t.Fatalf("expected more late energy in larger room: small %g, large %g", small, large)
	}
	for _, model := range []string{"dwg", "modal", "compact"} {
		if !host.Call("wasmSetStringModel", model).Bool() {
			t.Fatal(model)
		}
		check(.4, .9)
	}
	host.Call("wasmSetReverbEnabled", false)
	host.Call("wasmSetReverbEnabled", true)
	check(.4, .9)
	for range 4096 {
		if reverbs[0].ProcessSample(0) != 0 {
			t.Fatal("reverb tail survived bypass")
		}
	}
}

func TestWebPhysicalParameters(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 48000)
	set := func(name string, value float64) {
		t.Helper()
		if !host.Call("wasmSetPhysicalParameter", name, value).Bool() {
			t.Fatal(name)
		}
	}
	for _, model := range []string{"dwg", "modal"} {
		t.Run(model, func(t *testing.T) {
			render := func(hardness float64) (held, attack [256]float32) {
				if !host.Call("wasmSetStringModel", model).Bool() {
					t.Fatal(model)
				}
				voice := globalPiano
				host.Call("wasmNoteOn", 60, 96)
				for range 20 {
					host.Call("wasmProcessBlock", 128)
				}
				set("hammer_stiffness_scale", hardness)
				host.Call("wasmProcessBlock", 128)
				copy(held[:], outputBuffer)
				host.Call("wasmNoteOn", 67, 96)
				for range 4 {
					host.Call("wasmProcessBlock", 128)
				}
				copy(attack[:], outputBuffer)
				set("voice_gain", .5)
				for _, db := range []float64{-12, 12} {
					set("brightness", db)
					for range 5 {
						host.Call("wasmProcessBlock", 128)
					}
					if voice != globalPiano || tone.gain != .5 || math.Abs(20*math.Log10(1+tone.shelf)-db) > 1e-6 {
						t.Fatalf("live edit rebuilt voice or failed to reach %g dB", db)
					}
				}
				return
			}
			a, b := render(1)
			c, d := render(1.8)
			if a != c || a == [256]float32{} || b == d {
				t.Fatal("hardness must affect only subsequent strikes")
			}
		})
	}
}

func TestRhodesSwitch(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 44100)
	selectVoice := func(model, sound string) bool { return host.Call("wasmSetStringModel", model, "{}", sound).Bool() }
	if !selectVoice("modal", "rhodes") || selectVoice("unknown", "rhodes") {
		t.Fatal("unexpected Rhodes model selection")
	}
	host.Call("wasmKeyDown", 60)
	host.Call("wasmSetSustainAmount", 1)
	host.Call("wasmNoteOn", 60, 96)
	host.Call("wasmNoteOff", 60)
	render := func() float64 {
		var energy float64
		for range 20 {
			host.Call("wasmProcessBlock", 128)
			for _, x := range outputBuffer {
				energy += float64(x * x)
			}
		}
		return energy
	}
	if !(render() > 0) {
		t.Fatal("silent Rhodes with pedal down")
	}
	host.Call("wasmSetSustain", false)
	for range 10 {
		render()
	}
	if render() != 0 {
		t.Fatal("Rhodes did not release")
	}
	if !selectVoice("dwg", "rhodes") || electric != nil || globalPiano == nil || compactActive {
		t.Fatal("switch from modal to DWG Rhodes")
	}
	host.Call("wasmNoteOn", 60, 96)
	if !(render() > 0) {
		t.Fatal("silent DWG Rhodes")
	}
	if !selectVoice("compact", "rhodes") || !compactActive || globalPiano != nil || electric != nil {
		t.Fatal("switch from DWG to Compact Rhodes")
	}
	host.Call("wasmNoteOn", 60, 96)
	if !(render() > 0) {
		t.Fatal("silent Compact Rhodes")
	}
	for _, model := range []string{"compact", "modal", "dwg"} {
		if !selectVoice("modal", "rhodes") || !selectVoice(model, "steinway") || electric != nil {
			t.Fatal("switch to", model)
		}
		host.Call("wasmNoteOn", 60, 96)
		if !(render() > 0) {
			t.Fatal("silent", model)
		}
	}
}

func TestWebDynamics(t *testing.T) {
	registerExports()
	host := js.Global()
	host.Call("wasmInit", 48000)
	for _, model := range []string{"modal", "dwg", "compact"} {
		if !host.Call("wasmSetStringModel", model, "{}", "steinway").Bool() {
			t.Fatal(model)
		}
		if math.Abs(host.Call("wasmDynamicsCurve", 60).Index(55).Float()+21.766) > .01 {
			t.Fatal("expected Balanced on startup", model)
		}
		if !host.Call("wasmSetDynamics", "measured", 1, 1, 1, 1, 0).Bool() {
			t.Fatal("settings", model)
		}
		curve := host.Call("wasmDynamicsCurve", 60)
		if curve.Length() != 127 || math.Abs(curve.Index(55).Float()+25.97) > .01 {
			t.Fatal("curve", model)
		}
		if host.Call("wasmSetDynamics", "custom", 1, 1, 1, "bad", 0).Bool() {
			t.Fatal("accepted invalid settings")
		}
	}
}
