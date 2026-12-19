package compact

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"math"
	"testing"
)

func TestPackedControls(t *testing.T) {
	p := packedControls{low: []byte{0, 255, 0, 254, 255, 0}, high: []byte{0xe4, 3}}
	dst := make([][2]float32, 2)
	if err := p.decode(dst, .5); err != nil {
		t.Fatal(err)
	}
	if dst[0] != [2]float32{-255.5, 0} || dst[1] != [2]float32{.5, 255.5} {
		t.Fatal(dst)
	}
	if p.decode(dst[:1], 1) == nil {
		t.Fatal("accepted reserved code")
	}
	if p.decode(dst, 1) == nil {
		t.Fatal("accepted truncated plane")
	}
}

func TestPackedBank(t *testing.T) {
	var data bytes.Buffer
	z := gzip.NewWriter(&data)
	write := func(args ...any) {
		for _, x := range args {
			if err := binary.Write(z, binary.LittleEndian, x); err != nil {
				t.Fatal(err)
			}
		}
	}
	write([]byte("CPB2"), uint16(1), uint16(1), uint8(60))
	for _, scale := range []float64{.6, .8, 1} {
		write(uint16(0), scale, 1.)
	}
	write(uint32(1), uint32(4), []byte{16, 0, 255, 0, 254, 0xe4})
	write(uint8(60), uint32(48000), uint32(2048), uint16(128), uint16(1), uint16(2), uint16(1), .85, uint64(1), []uint32{0, 2})
	write(220., uint16(2), float32(.001), float32(-60), []byte{255, 240})
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	bank, err := decodeBinary(data.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	row := bank[60]
	if row[0].Modes[0].Index[1] != 16 || row[0].Modes[0].Controls[1][0] != .001 {
		t.Fatal("wrong CPB2 trajectory")
	}
	e := (&NativeBank{"rhodes-mk2", 60, [][3]voice{row}}).New(48000)
	out := make([]float32, 4096)
	refRow := row

	for j := range refRow {
		refRow[j].Modes = append([]mode(nil), refRow[j].Modes...)
	}
	ref := (&NativeBank{"rhodes-mk2", 60, [][3]voice{refRow}}).New(48000)
	want := make([]float32, len(out))
	for _, v := range []int{127, 33, 64, 79, 81, 96, 126} {
		e.NoteOn(60, v)
		if (e.keys[0].note == 0) == (e.keys[1].note == 0) {
			t.Fatal("expected one active layer", v)
		}
		ref.NoteOn(60, v)
		if v != 127 && (ref.keys[0].note == 0 || ref.keys[1].note == 0) {
			t.Fatal("merged distinct layers")
		}
		e.Render(out)
		ref.Render(want)
		for j, x := range out {
			if math.Abs(float64(x-want[j])) > 1e-6 {
				t.Fatal(v, j, x, want[j])
			}
		}
	}
}
