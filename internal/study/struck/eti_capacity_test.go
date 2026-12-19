package struck

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestCapacityAudio(t *testing.T) {
	x := make([]float64, 16384)
	for i := range x {
		x[i] = math.Cos(2 * math.Pi * 256 * float64(i) / float64(len(x)))
	}
	b := etiFloatWAV(x, .25)
	le := binary.LittleEndian
	if len(b) != 56+4*len(x) || le.Uint16(b[20:]) != 3 || le.Uint32(b[24:]) != sr || math.Float32frombits(le.Uint32(b[56:])) != .25 {
		t.Fatal("unexpected WAV encoding or gain")
	}
	s := etiSpectrogram(x)
	if len(s) != 16*5121 || s[8*5121+256] < 110 || s[8*5121+260] > 40 {
		t.Fatal("unexpected spectrogram size or bin levels")
	}
	if math.Abs(etiResidualDB([]float64{1}, []float64{.1})+20) > 1e-6 {
		t.Fatal("residual level")
	}
}
