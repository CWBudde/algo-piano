package piano

import "testing"

func TestKeyboardStringScale(t *testing.T) {
	p := NewDefaultParams()
	for note := 21; note <= 108; note++ {
		loss, b := StringScale(note)
		dwg := newRingingStringGroup(48000, note, p).strings[0]
		modal := newModalStringGroup(48000, note, p)
		detunes, _ := defaultUnisonForNote(note)
		f := modalPartialFrequency(midiNoteToFreq(note)*centsToRatio(detunes[0]), 1, b)
		if dwg.baseReflection != loss || dwg.dispersionCoeff != -.85*b || modal.decayUndamped[0] != modalDecay(loss, f, 1, false, 1, .05) {
			t.Fatalf("note %d scale not applied", note)
		}
		if note != 60 && (loss >= .9998 || b <= .001) {
			t.Fatalf("missing register tilt at %d", note)
		}
	}
}

func TestUnisonAndDampingOverridesBothCores(t *testing.T) {
	p := NewDefaultParams()
	p.HighFreqDamping = 0
	p.PerNote[60] = &NoteParams{Loss: .999, DetuneCents: []float32{0, 7}, StringGains: []float32{0, 1}}
	d := newRingingStringGroup(48000, 60, p)
	m := newModalStringGroup(48000, 60, p)
	if d.gains[0] != 0 || m.gains[0] != 0 || d.strings[0].f0 != midiNoteToFreq(60) || d.strings[0].lowpassCoeff != 0 || d.strings[0].dispersionCoeff != 0 || m.decayUndamped[1] != .999 {
		t.Fatalf("unison or zero damping ignored, modal decay %v", m.decayUndamped[1])
	}
}

func TestShippingProfiles(t *testing.T) {
	p := NewDefaultParams()
	if p.StringModel != StringModelDWG {
		t.Fatal("v1 primary core changed")
	}
	p.ModalPartials = 2
	if p.SetProfile("low-cpu") != nil || p.StringModel != StringModelModal || p.ModalPartials != 8 {
		t.Fatal("expected eight-partial modal profile")
	}
	if p.SetProfile("high-accuracy") != nil || p.StringModel != StringModelDWG {
		t.Fatal("expected DWG reference")
	}
	if p.SetProfile("invalid") == nil {
		t.Fatal("accepted invalid profile")
	}
}
