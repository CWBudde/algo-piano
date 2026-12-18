package hybrid

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestSingleStrike(t *testing.T) {
	// Reuse a real layer without depending on private recordings.
	data, err := os.ReadFile("steinway.bank")
	if err != nil {
		t.Fatal(err)
	}
	strike := data[8 : 8+binary.LittleEndian.Uint32(data[4:8])]
	b, err := DecodeSingle(bytes.NewReader(strike), 60, 60)
	if err != nil {
		t.Fatal(err)
	}
	var v Voice
	if v.StartSingle(b, 59, Rate, .08) {
		t.Fatal("unloaded key")
	}
	for _, rate := range []int{Rate, 44100, 96000} {
		var first [Rate / 5]float32
		for pass, gain := range []float64{.08, .04} {
			if !v.StartSingle(b, 60, rate, gain) {
				t.Fatal("missing strike")
			}
			var power float64
			for i := range first {
				x := v.Sample()
				if pass == 0 {
					first[i] = x
				} else if x != first[i]*.5 {
					t.Fatalf("rate %d: retrigger at frame %d", rate, i)
				}
				power += float64(x) * float64(x)
			}
			if rate == Rate && !(math.Abs(math.Sqrt(power/float64(len(first)))-gain) < 1e-6) {
				t.Fatal("incorrect opening RMS")
			}
		}
	}
}

func TestSingleSustain(t *testing.T) {
	data, err := os.ReadFile("steinway.bank")
	if err != nil {
		t.Fatal(err)
	}
	strike := data[8 : 8+binary.LittleEndian.Uint32(data[4:8])]
	original, err := DecodeSingle(bytes.NewReader(strike), 60, 61)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := recordsFrom(bytes.NewReader(strike))
	if err != nil {
		t.Fatal(err)
	}
	// Use a different velocity layer so a missing crossfade is detectable.
	r := rows["I60-1"]
	r.Atoms, r.Treble = "", ""
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if err := json.NewEncoder(gz).Encode(map[string]record{"I60-0": r}); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	combined, err := DecodeSingleSustain(bytes.NewReader(strike), &buf, 60, 61)
	if err != nil {
		t.Fatal(err)
	}
	poles, err := r.decodePoles()
	if err != nil {
		t.Fatal(err)
	}
	body := make([]float64, Rate/2)
	if err := Render(body, r.D, r.Count, poles); err != nil {
		t.Fatal(err)
	}
	for _, key := range []int{60, 61} {
		var old, got Voice
		old.StartSingle(original, key, Rate, 1)
		got.StartSingle(combined, key, Rate, 1)
		for i, x := range body {
			want := float64(old.Sample())
			if key == 60 {
				w := 0.
				if i < 4800 {
					w = 1
				} else if i < 6144 {
					w = .5 + .5*math.Cos(math.Pi*float64(i-4800)/1343)
				}
				want = w*want + (1-w)*x
			}
			if !(math.Abs(float64(got.Sample())-want) < 2e-6) {
				t.Fatalf("key %d sample %d", key, i)
			}
		}
	}
}
