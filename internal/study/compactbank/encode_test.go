package compactbank

import (
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"io"
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHalf(t *testing.T) {
	for v, want := range map[float64]uint16{
		0: 0, 1: 0x3c00, -2: 0xc000, 65504: 0x7bff, 65519: 0x7bff, 65520: 0x7c00,
		0x1p-14: 0x0400, 0x1p-24: 1, 0x1p-25: 0, 0x1.8p-24: 2,
		1 + 0x1p-11: 0x3c00, 1 + 0x3p-11: 0x3c02, 2 - 0x1p-12: 0x4000, 32768: 0x7800, 0x1p-14 - 0x1p-26: 0x0400,
	} {
		if got := half(v); got != want {
			t.Errorf("half(%v) = %#04x, want %#04x", v, got, want)
		}
	}
}

func testVoice() *kit.Object {
	return kit.NewObject("Note", 60, "Rate", 48000, "Hop", 64, "Samples", 2000, "Gain", .5, "Seed", int64(7),
		"Knots", []float64{0, 1, 2}, "Noise", [][]float64{{1, .5}, {.1, 0}, {.01, 1e-9}},
		"Modes", []any{kit.NewObject("Hz", 440., "Index", []float64{0, 1, 32}, "Controls", [][]float64{{1, 0}, {-.5, .25}, {0, 0}})})
}

func TestEncodeVoice(t *testing.T) {
	v := testVoice()
	got := hex.EncodeToString(encodeVoice(v, v.Rows("Noise")))
	const want = "3c" + "80bb0000" + "d0070000" + "4000" + "0100" + "0300" + "0200" + "000000000000e03f" + "0700000000000000" +
		"000000000100000002000000" + // knots
		"0000000000807b40" + "0300" + "01" + "1f" + "00000038" + "0078000000f400700000" + "0000" + // trajectory
		"00000000" + "fff7e400ca0f" // noise
	if got != want {
		t.Errorf("voice\n%s, want\n%s", got, want)
	}
	if err := kit.Run(func() { encodeVoice(v.With("Samples", 5000), v.Rows("Noise")) }); err == nil {
		t.Error("accepted knots that do not span the samples")
	}
}

func TestEncodeBankSharesVoices(t *testing.T) {
	row := []reference{{0, 1, .5}, {1, .9, .5}, {1, .8, .5}}
	data := encodeBank([][]byte{{1, 2}, {3}}, map[int][]reference{61: row, 60: row})
	z := kit.Must(gzip.NewReader(bytes.NewReader(data)))
	raw := kit.Must(io.ReadAll(z))
	if len(raw) != 8+2*(1+3*18)+3 || string(raw[:4]) != "CPB1" || raw[8] != 60 || raw[8+55] != 61 || !bytes.HasSuffix(raw, []byte{1, 2, 3}) {
		t.Errorf("unexpected bank % x", raw)
	}
	if err := kit.Run(func() { encodeBank([][]byte{{1}}, map[int][]reference{60: row}) }); err == nil {
		t.Error("accepted a missing voice")
	}
}

func TestChoose(t *testing.T) {
	options := map[string][]float64{"binary": {20, 20, 1, 1}, "128": {20, 20, 1, 1}, "64": {20.4, 20, 1, 1}, "32": {10, 10, 1, 1.2}}
	// 32 bands are best by far, but their decay is too inaccurate.
	if got := choose(options); got != "128" {
		t.Errorf("chose %s", got)
	}
	options["32"][3] = 1.1
	if got := choose(options); got != "32" {
		t.Errorf("chose %s", got)
	}
}

func TestLeastSquaresIsMinimumNorm(t *testing.T) {
	x := leastSquares([][]float64{{1, 0, 0}, {0, 2, 0}, {1, 2, 0}}, [][]float64{{1}, {4}, {5}})
	for i, want := range []float64{1, 2, 0} {
		if math.Abs(x[i][0]-want) > 1e-12 {
			t.Errorf("x = %v", x)
		}
	}
}
