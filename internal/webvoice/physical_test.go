package webvoice

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func TestEmbeddedPresets(t *testing.T) {
	for model, file := range map[string]string{"dwg": "fitted-c4-mayfly", "modal": "modal-prior"} {
		t.Run(model, func(t *testing.T) {
			p, err := preset.LoadJSON("../../assets/presets/" + file + ".json")
			if err != nil {
				t.Fatal(err)
			}
			p.MinNote, p.MaxNote = compact.MinNote, compact.MaxNote
			defaults, err := Defaults(model)
			if err != nil {
				t.Fatal(err)
			}
			var ui preset.File
			if err = json.Unmarshal([]byte(defaults), &ui); err != nil {
				t.Fatal(err)
			}
			for _, rate := range []int{44100, 48000} {
				live, err := New(rate, model, "{}")
				if err != nil {
					t.Fatal(err)
				}
				live.SetIRMix(*ui.BodyDryMix, *ui.BodyIRGain, *ui.RoomWetMix, *ui.RoomGain)
				offline := piano.NewPiano(rate, 16, p)
				for _, note := range []int{48, 59, 60, 72, 83} {
					live.NoteOn(note, 96)
					offline.NoteOn(note, 96)
					for block := range 60 {
						got, want := live.Process(128), offline.Process(128)
						for j, x := range got {
							if x != want[j] {
								t.Fatalf("%d Hz note %d block %d sample %d got %g want %g", rate, note, block, j, x, want[j])
							}
						}
					}
					live.NoteOff(note)
					offline.NoteOff(note)
				}
			}
		})
	}
}

func TestPhysicalRange(t *testing.T) {
	for _, model := range []string{"dwg", "modal"} {
		minPeak, maxPeak := math.Inf(1), 0.
		for note := compact.MinNote; note <= compact.MaxNote; note++ {
			live, err := New(48000, model, "{}")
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
