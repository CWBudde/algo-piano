package struck

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestReductionGain(t *testing.T) {
	x := []float64{0, .007, -.4, 1.2, -2.5}
	gain := etiReductionGain(x, etiFloatWAV(x, .21))
	if math.Abs(gain-.21) > 1e-8 {
		t.Fatalf("scale %g", gain)
	}
}

func TestReductionPages(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		dir := t.TempDir()
		player := etiCapacityPage(reduced)
		etiDynamicWrite(dir, dir, []etiDynamicRow{{Key: 28, Rank: 8, Model: "1152"}}, reduced, player)
		report, err := os.ReadFile(filepath.Join(dir, "results.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, page := range [][]byte{player, report} {
			if bytes.Contains(page, []byte("{{")) || bytes.Contains(page, []byte("Model D · Base mode comparison")) != reduced {
				t.Fatalf("wrong page variant %v", reduced)
			}
		}
		if bytes.Contains(report, []byte("rows[4].Q")) == reduced || !bytes.Contains(report, []byte(`"Key":28`)) {
			t.Fatalf("wrong report data %v", reduced)
		}
	}
}
