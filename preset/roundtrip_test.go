package preset

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMatchedSetAndZeroRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.json")
	data := `{"body_ir_wav_path":"old-body.wav","room_ir_wav_path":"old-room.wav","ir_set":"stage","ir_sets":{"stage":{"body_ir_wav_path":"body.wav","room_ir_wav_path":"room.wav"}},
 "key_off_noise_level":0.03,"pedal_noise_level":0.01,
 "limiter":{"enabled":true,"ceiling":0.8},"min_note":0,
 "ir_wet_mix":0,"ir_dry_mix":0,"body_dry_mix":0,"room_wet_mix":0,
 "resonance_gain":0,"resonance_per_note_filter":false,"high_freq_damping":0,
 "unison_detune_scale":0,"unison_crossfeed":0,"bridge_coupling":0,
 "coupling_enabled":false,"coupling_amount":0,"coupling_octave_gain":0,"coupling_fifth_gain":0,
 "coupling_distance_exponent":0,"soft_pedal_strike_offset":0,"attack_noise_color":0,"attack_noise_level":0,
 "per_note":{"60":{"detune_cents":[0,3],"string_gains":[0,1],"inharmonicity":0}}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.KeyOffNoiseLevel != 0.03 || p.PedalNoiseLevel != 0.01 {
		t.Fatalf("unexpected mechanical noise levels: %g %g", p.KeyOffNoiseLevel, p.PedalNoiseLevel)
	}
	if p.BodyIRWavPath != filepath.Join(dir, "body.wav") || p.RoomIRWavPath != filepath.Join(dir, "room.wav") || !p.Limiter.Enabled || p.Limiter.Ceiling != .8 || p.HighFreqDamping != 0 || p.PerNote[60].StringGains[0] != 0 {
		t.Fatalf("bad preset: %+v", p)
	}
	path = filepath.Join(dir, "sub", "output.json")
	if err := WriteJSON(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Fatalf("round trip: %+v vs %+v", got, p)
	}
}

func TestRejectInvalidSetLimiterOrUnison(t *testing.T) {
	for _, raw := range []string{`{"key_off_noise_level":-1}`, `{"pedal_noise_level":-1}`, `{"ir_set":"unknown"}`, `{"limiter":{"enabled":true,"ceiling":0}}`, `{"per_note":{"60":{"detune_cents":[1]}}}`, `{"per_note":{"60":{"string_gains":[0.9,0.9]}}}`} {
		path := filepath.Join(t.TempDir(), "bad.json")
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadJSON(path); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
