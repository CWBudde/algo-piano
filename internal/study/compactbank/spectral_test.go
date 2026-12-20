package compactbank

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"testing"
)

func TestSweepControls(t *testing.T) {
	v := testVoice()
	data := encodeBank([][]byte{encodeVoice(v, v.Rows("Noise"))}, map[int][]reference{60: {{0, 1, 1}, {0, 1, 1}, {0, 1, 1}}})
	s := unpackSweep(data).strikes[0]
	if len(s.codes) != 6 || s.codes[0] != 1022 || s.codes[1] != 511 || s.codes[2] != 255 || len(s.times) != 2 {
		t.Fatalf("codes %v times %v", s.codes, s.times)
	}
	if kit.Run(func() { unpackSweep(data[:len(data)-1]) }) == nil {
		t.Fatal("accepted truncated bank")
	}
}
