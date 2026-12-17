package performance

import (
	"bytes"
	"os"
	"testing"
)

// Small fixtures use 100 ticks per quarter.
func smf(tracks ...[]byte) []byte {
	data := []byte("MThd\x00\x00\x00\x06\x00\x00\x00\x01\x00\x64")
	if len(tracks) > 1 {
		data[9] = 1
		data[11] = byte(len(tracks))
	}
	for _, track := range tracks {
		data = append(data, []byte("MTrk\x00\x00\x00")...)
		data = append(data, byte(len(track)))
		data = append(data, track...)
	}
	return data
}

func TestWebMIDI(t *testing.T) {
	for _, tc := range []struct {
		name          string
		notes, length int
	}{{"prelude.mid", 186, 1881600}, {"prelude-bass.mid", 23, 1852320},
		{"groove.mid", 502, 1893000}, {"groove-bass.mid", 111, 1875000}} {
		name := tc.name
		data, err := os.ReadFile("../../../web/" + name)
		if err != nil {
			t.Fatal(err)
		}
		seq, duration, err := readMIDI(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(seq.notes) != tc.notes || duration != tc.length {
			t.Fatalf("%s: %d notes, %d frames", name, len(seq.notes), duration)
		}

	}
}

func TestMultiTrackMIDI(t *testing.T) {
	// Start at 120 BPM. After one beat, change to 60 BPM.
	tempo := []byte{100, 0xff, 0x51, 3, 15, 66, 64, 0, 0xff, 0x2f, 0}
	notes := []byte{
		0, 0xc0, 5,
		0, 0xb0, 64, 64,
		0, 0x90, 60, 101,
		100, 60, 0,
		0, 62, 90,
		50, 0xb0, 64, 63,
		50, 0x80, 62, 64,
		0, 0xff, 0x2f, 0}
	data := smf(tempo, notes)
	seq, length, err := readMIDI(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if length != sr*7/2 || len(seq.notes) != 2 || seq.notes[0] != (note{0, 60, 101, sr}) || seq.notes[1] != (note{sr / 2, 62, 90, sr * 3 / 2}) {
		t.Fatalf("%+v at %d", seq, length)
	}
	bank, err := os.ReadFile("../../../scripts/struck-study/rhodes.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	inst, err := New("rhodes", "measured", bank)
	if err != nil {
		t.Fatal(err)
	}
	audio, err := inst.MIDI(bytes.NewReader(data))
	if err != nil || len(audio) != length*2 {
		t.Fatalf("render: %d samples %v", len(audio), err)
	}
}

func TestInvalidMIDI(t *testing.T) {
	valid := smf([]byte{0, 0x90, 64, 100, 100, 64, 0, 0, 0xff, 0x2f, 0})
	for i := range valid {
		if _, _, err := readMIDI(bytes.NewReader(valid[:i])); err == nil {
			t.Fatalf("accepted truncation at %d", i)
		}
	}
	for _, track := range [][]byte{
		{0, 64, 100, 0, 0xff, 0x2f, 0},
		{0, 0x90, 60, 255},
		{0, 0xff, 0x51, 3, 0, 0, 0},
		{0, 0x90, 60, 90, 0, 0xff, 0x2f, 0},
		{0x80, 0x80, 0x80, 0x80, 0},
		{0, 0x90, 44, 90, 0xff, 0xff, 0xff, 0x7f, 44, 0, 0, 0xff, 0x2f, 0},
	} {
		if _, _, err := readMIDI(bytes.NewReader(smf(track))); err == nil {
			t.Fatalf("accepted malformed track %x", track)
		}
	}
}
