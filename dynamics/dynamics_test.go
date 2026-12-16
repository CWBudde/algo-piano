package dynamics

import (
	"math"
	"testing"
)

func TestMeasuredKeyboard(t *testing.T) {
	for sound, rows := range measured {
		r := New(sound, "compact")
		if err := r.SetDynamics(Settings{Mode: "measured"}); err != nil {
			t.Fatal(err)
		}
		for i, a := range rows {
			n := 21 + i
			for j, v := range []int{32, 80, 127} {
				if math.Abs(r.DynamicsDB(n, v)-float64(a[j])/100) > 1e-8 {
					t.Fatalf("%s %d anchor %d", sound, n, v)
				}
			}
			prev := math.Inf(-1)
			for v := 1; v <= 127; v++ {
				x, gain := r.Strike(n, v)
				level := r.DynamicsDB(n, v)
				if !(level > prev && level <= 1e-8 && x == v && math.Abs(standard(float64(v))+db(gain)-level) < 1e-8) {
					t.Fatalf("%s %d v%d level %.8f after %.8f", sound, n, v, level, prev)
				}
				prev = level
			}
		}
	}
}

func TestOriginalAndExceptions(t *testing.T) {
	for _, model := range []string{"compact", "dwg", "modal"} {
		for _, sound := range []string{"steinway", "meta-upright", "rhodes"} {
			r := New(sound, model)
			original := r.DynamicsDB(60, 56)
			if v, g := r.Strike(60, 56); v != 56 || g != 1 {
				t.Fatal("default changed")
			}
			if err := r.SetDynamics(Settings{Mode: "measured"}); err != nil {
				t.Fatal(err)
			}
			if sound == "rhodes" || sound == "meta-upright" && model != "compact" {
				if _, g := r.Strike(60, 56); g != 1 {
					t.Fatal("double correction", sound, model)
				}
			}
			if err := r.SetDynamics(Settings{Mode: "normalized"}); err != nil {
				t.Fatal(err)
			}
			_, g := r.Strike(60, 56)
			if math.Abs(original+db(g)-db(.405)) > 1e-8 {
				t.Fatal(sound, model)
			}
		}
	}
}

func TestCustom(t *testing.T) {
	r := New("steinway", "modal")
	s := Defaults()
	s.Mode = "custom"
	s.Individuality = 0
	s.Tilt = 2
	s.Timbre = 2
	if err := r.SetDynamics(s); err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.DynamicsDB(72, 64)-r.DynamicsDB(60, 64)-2) > 1e-8 {
		t.Fatal("unexpected keyboard slope")
	}
	v, g := r.Strike(60, 64)
	if v != 32 || math.Abs(db(g)+standard(32)-r.DynamicsDB(60, 64)) > 1e-8 {
		t.Fatal("wrong timbre compensation", v, g)
	}
	s.Range = math.NaN()
	if r.SetDynamics(s) == nil {
		t.Fatal("accepted NaN")
	}
	if _, after := r.Strike(60, 64); after != g {
		t.Fatal("failed edit changed settings")
	}
}
