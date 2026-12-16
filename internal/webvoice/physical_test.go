package webvoice

import (
	"encoding/json"
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/compact"
)

func TestPhysicalCalibration(t *testing.T) {
	for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
		t.Run(sound, func(t *testing.T) { checkCalibration(t, sound) })
	}
}

func checkCalibration(t *testing.T, sound string) {
	for _, model := range []string{"dwg", "modal"} {
		t.Run(model, func(t *testing.T) {
			raw, err := Defaults(model)
			if err != nil {
				t.Fatal(err)
			}
			var ui controls
			if err = json.Unmarshal([]byte(raw), &ui); err != nil {
				t.Fatal(err)
			}
			if *ui.RoomWetMix != 0 || *ui.BodyDryMix != 1 || *ui.OutputGain != 1 || ui.Modes != 144 {
				t.Fatal(raw)
			}
			for _, rate := range []int{44100, 48000} {
				for _, n := range []int{48, 60, 83} {
					for i, v := range []int{32, 80, 127} {
						live, err := New(rate, model, sound, "{}")
						if err != nil {
							t.Fatal(err)
						}
						if err := live.SetDynamics(dynamics.Settings{Mode: "original"}); err != nil {
							t.Fatal(err)
						}
						live.SetIRMix(*ui.BodyDryMix, *ui.BodyIRGain, *ui.RoomWetMix, *ui.RoomGain)
						live.NoteOn(n, v)
						var power float64
						for frames := rate / 5; frames > 0; frames -= 128 {
							y := live.Process(128)
							for k := range min(128, frames) {
								x := float64(y[2*k])
								power += x * x
							}
						}
						want := []float64{.26, .55, 1}[i] * 3000 / 32768
						if sound == "meta-upright" {
							// Independent reference from the shared + local attack-level fit.
							want = map[int][3]float64{
								48: {.01151155, .04814751, .07733949},
								60: {.00460141, .02703864, .04621583},
								83: {.00145697, .0147922, .02797822},
							}[n][i]
						}
						if rms := math.Sqrt(power / float64(rate/5)); !(math.Abs(rms/want-1) < .01) {
							t.Errorf("%d Hz note %d velocity %d RMS %g want %g", rate, n, v, rms, want)
						}
					}
				}
			}
		})
	}
}

func TestPhysicalEdits(t *testing.T) {
	for _, model := range []string{"dwg", "modal"} {
		render := func(params string) float64 {
			engine, err := New(48000, model, "steinway", params)
			if err != nil {
				t.Fatal(err)
			}
			engine.NoteOn(60, 80)
			var power float64
			for range 24 {
				for _, x := range engine.Process(128) {
					power += float64(x * x)
				}
			}
			if !(power > 0 && power < 1e5) {
				t.Fatalf("invalid %s energy %g", model, power)
			}
			return power
		}
		base := render("{}")
		for _, edit := range []string{`{"hammer_contact_time_scale":1.3}`, `{"attack_noise_level":0.001,"attack_noise_duration_ms":20}`, `{"unison_detune_scale":1.3}`} {
			if render(edit) == base {
				t.Fatal(model, edit)
			}
		}
		if model == "modal" {
			if render(`{"modal_modes":24}`) == base || render(`{"modal_excitation":0.5}`) == base {
				t.Fatal("modal edits ignored")
			}
			if _, err := New(48000, model, "steinway", `{"modal_modes":145}`); err == nil {
				t.Fatal("excess modes accepted")
			}
		}
		if render("{}") != base {
			t.Fatal("shared bank mutated", model)
		}
	}
}

func TestPhysicalRange(t *testing.T) {
	for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
		t.Run(sound, func(t *testing.T) { checkRange(t, sound) })
	}
}

func checkRange(t *testing.T, sound string) {
	for _, model := range []string{"dwg", "modal"} {
		minPeak, maxPeak := math.Inf(1), 0.
		for note := compact.MinNote; note <= compact.MaxNote; note++ {
			live, err := New(48000, model, sound, "{}")
			if err != nil {
				t.Fatal(err)
			}
			live.NoteOn(note, 127)
			peak := 0.
			for range 48 {
				for _, x := range live.Process(128) {
					peak = max(peak, math.Abs(float64(x)))
				}
			}
			if !(peak > 1e-5 && peak < math.Inf(1)) {
				t.Fatal(model, note, peak)
			}
			minPeak = min(minPeak, peak)
			maxPeak = max(maxPeak, peak)
		}
		t.Log(model, minPeak, maxPeak)
	}
}

func TestRhodesDWGLevels(t *testing.T) {
	for _, rate := range []int{44100, 48000} {
		live, err := New(rate, "dwg", "rhodes", "{}")
		if err != nil {
			t.Fatal(err)
		}
		for key := compact.MinNote; key <= compact.MaxNote; key++ {
			for i, velocity := range []int{32, 56, 80, 127} {
				live.Reset()
				live.NoteOn(key, velocity)
				var power float64
				for remaining := rate / 5; remaining > 0; remaining -= 128 {
					block := live.Process(128)
					for j := range min(128, remaining) {
						x := float64(block[2*j])
						power += x * x
					}
				}
				want := []float64{.26, .405, .55, 1}[i] * 3000 / 32768
				if rms := math.Sqrt(power / float64(rate/5)); !(math.Abs(rms/want-1) < .01) {
					t.Fatalf("%d Hz key %d velocity %d RMS %g want %g", rate, key, velocity, rms, want)
				}
			}
		}
	}
}

func TestRhodesDWGControls(t *testing.T) {
	render := func(raw string) []float32 {
		t.Helper()
		p, err := New(48000, "dwg", "rhodes", raw)
		if err != nil {
			t.Fatal(err)
		}
		p.NoteOn(55, 110)
		out := make([]float32, 2*128*120)
		for i := 0; i < len(out); i += 256 {
			if i == 256*75 {
				p.NoteOff(55)
			}
			copy(out[i:], p.Process(128))
		}
		return out
	}
	base := render("{}")
	for _, raw := range []string{
		`{"tine_attack":2}`, `{"tine_decay":2}`, `{"tine_release":2}`, `{"bark_db":6}`,
		`{"hammer_stiffness_scale":1.5}`, `{"hammer_exponent_scale":1.1}`,
		`{"hammer_damping_scale":1.4}`, `{"hammer_initial_velocity_scale":1.3}`,
		`{"hammer_contact_time_scale":1.4}`, `{"high_freq_damping":0.2}`,
	} {
		var diff float64
		for i, x := range render(raw) {
			diff += math.Abs(float64(x - base[i]))
		}
		if !(diff > 0) {
			t.Errorf("no valid change for %s", raw)
		}
	}
	if !slices.Equal(base, render("{}")) {
		t.Fatal("edits changed the shared DWG bank")
	}
}
