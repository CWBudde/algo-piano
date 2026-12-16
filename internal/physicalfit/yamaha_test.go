//go:build !js && !wasip1

package physicalfit

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestYamahaJointFit(t *testing.T) {
	f, err := os.Open("../../scripts/steinway-physical/decay-study/results/dwg-yamaha-c3.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var approved notes
	if err = json.NewDecoder(z).Decode(&approved); err != nil {
		t.Fatal(err)
	}
	for _, span := range []struct {
		full        bool
		first, last int
	}{{true, 21, 108}, {false, 48, 83}} {
		b, err := Bank("dwg", "yamaha-c3", Modes, span.full)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) != span.last-span.first+1 {
			t.Fatalf("unexpected key count %d", len(b))
		}
		for n := span.first; n <= span.last; n++ {
			if approved[n] == nil || !reflect.DeepEqual(b[n], approved[n]) {
				t.Fatalf("Yamaha C3 DWG key %d differs from approved fit (full=%t)", n, span.full)
			}
		}
	}
}
