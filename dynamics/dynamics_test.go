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

func TestPlaybackDefaults(t *testing.T) {
	if Defaults().Mode != "balanced" {
		t.Fatal("expected Balanced")
	}
	for _, model := range []string{"compact", "modal", "dwg"} {
		for sound := range measured {
			r := New(sound, model)
			if r.settings.Mode != "balanced" {
				t.Fatal(sound, model)
			}
		}
		r := New("rhodes", model)
		if _, gain := r.Strike(60, 56); gain != 1 {
			t.Fatal("Rhodes default changed", model)
		}
	}
}

func TestOriginalAndExceptions(t *testing.T) {
	for _, model := range []string{"compact", "dwg", "modal"} {
		for _, sound := range []string{"steinway", "meta-upright", "rhodes"} {
			r := New(sound, model)
			if err := r.SetDynamics(Settings{Mode: "original"}); err != nil {
				t.Fatal(err)
			}
			original := r.DynamicsDB(60, 56)
			if v, g := r.Strike(60, 56); v != 56 || g != 1 {
				t.Fatal("legacy calibration changed")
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

func TestBalancedSteinway(t *testing.T) {
	r := New("steinway", "modal")
	if err := r.SetDynamics(Settings{Mode: "balanced"}); err != nil {
		t.Fatal(err)
	}
	// Two diagnostic pairs in the stereo analysis, at the same velocity.
	for _, pair := range []struct {
		lo, hi int
		gap    float64
	}{{56, 61, 4.43}, {70, 71, 2.52}} {
		gap := r.DynamicsDB(pair.hi, 38) - r.DynamicsDB(pair.lo, 38)
		if math.Abs(gap-pair.gap) > .02 {
			t.Fatalf("%v: gap %.3f dB", pair, gap)
		}
	}
}

func TestBalancedKeyboard(t *testing.T) {
	for sound := range measured {
		r := New(sound, "compact")
		if err := r.SetDynamics(Settings{Mode: "balanced"}); err != nil {
			t.Fatal(sound, err)
		}
		var largest float64
		for n := 21; n <= 108; n++ {
			prev := math.Inf(-1)
			for v := 1; v <= 127; v++ {
				timbre, gain := r.Strike(n, v)
				level := r.DynamicsDB(n, v)
				if !(level > prev && level <= 0 && timbre == v && math.Abs(standard(float64(v))+db(gain)-level) < 1e-8) {
					t.Fatalf("note %d velocity %d: %g", n, v, level)
				}
				if n > 21 {
					largest = max(largest, math.Abs(level-r.DynamicsDB(n-1, v)))
				}
				prev = level
			}
		}
		t.Logf("%s largest adjacent gap %.3f dB", sound, largest)
		if largest >= 6 {
			t.Fatal("excessive level jump")
		}
	}
	other := New("rhodes", "dwg")
	if other.SetDynamics(Settings{Mode: "balanced"}) == nil {
		t.Fatal("Rhodes has no calibrated stereo layers")
	}
}
