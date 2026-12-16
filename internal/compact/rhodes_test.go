package compact

import (
	"math"
	"testing"
)

func TestExpandHalf(t *testing.T) {
	for h, want := range map[uint16]float32{
		0: 0, 0x8000: math.Float32frombits(1 << 31), 1: 0x1p-24, 0x83ff: -1023 * 0x1p-24,
		0x0400: 0x1p-14, 0xbe00: -1.5, 0x7bff: 65504, 0x7c00: float32(math.Inf(1)),
	} {
		if got := expandHalf(h); math.Float32bits(got) != math.Float32bits(want) {
			t.Errorf("%04x: got %g, want %g", h, got, want)
		}
	}
}

func TestRhodesBinary(t *testing.T) {
	b := rhodes()
	// Reference from the quantized joint32_half experiment, before packing.
	v := b[0][0]
	if v.Modes[0].Controls[0] != [2]float32{-.10741098, .3447143} ||
		v.Noise[0][0] != float32(1.479824) || v.Scale != .17852523980203336 {
		t.Fatal("decoded Rhodes strike differs from the calibrated fit")
	}
	if &v.Modes[0] != &b[1][0].Modes[0] || v.Scale == b[1][0].Scale {
		t.Fatal("transposed keys should share coefficients with independent scales")
	}
	if _, err := decodeBinary(rhodesData[:len(rhodesData)-1]); err == nil {
		t.Fatal("accepted a truncated bank")
	}
}
