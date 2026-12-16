package modal

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestFitJoint(t *testing.T) {
	// Low pitch exercises the bass extension. Use different amplitudes and
	// phases to catch unintended cross-layer mixing or shared excitation.
	const hz, rate = 43.25, 1.35
	layers := make([][]float64, 5)
	for l := range layers {
		layer := make([]float64, sr/2)
		for i := range layer {
			sec := float64(i) / sr
			u := min(1., float64(i+1)/(sr*.016))
			rise := u * u * u * (4 - 3*u + 14*u*u*(1-u)*(1-u))
			layer[i] = rise * float64(l+1) * math.Exp(-rate*sec) * math.Cos(2*math.Pi*hz*sec+float64(l))
		}
		layers[l] = layer
	}
	poles, err := Fit(layers, Options{Modes: 1, Passes: 12, Duration: .5, MinHz: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(poles) != 1 {
		t.Fatalf("got %d modes", len(poles))
	}
	p := poles[0]
	// Allow one cent in tuning and 1% in decay and excitation.
	if math.Abs(1200*math.Log2(p.Hz/hz)) > 1 || math.Abs(p.Rate-rate) > .01*rate {
		t.Fatalf("fit = %+v", p)
	}
	if len(p.X) != len(layers) || len(p.Y) != len(layers) {
		t.Fatalf("bad excitation dimensions: %+v", p)
	}
	for l, layer := range layers {
		var power float64
		for _, x := range layer[:sr/5] {
			power += x * x
		}
		want := cmplx.Rect(float64(l+1)*math.Sqrt(float64(sr/5)/power), float64(l))
		if d := cmplx.Abs(complex(p.X[l], p.Y[l]) - want); !(d < .01*cmplx.Abs(want)) {
			t.Errorf("layer %d excitation differs by %g", l, d)
		}
	}
}

func TestLayerPreparation(t *testing.T) {
	s := solver{layers: 2}
	if err := s.initialize([][]float64{{1}, append(make([]float64, sr/5-1), -2, math.NaN())}, sr/5); err != nil {
		t.Fatal(err)
	}
	if len(s.residual) != 2*sr/5 {
		t.Fatal("unexpected duration")
	}
	for i, x := range s.residual {
		want := 0.
		switch i {
		case 0:
			want = math.Sqrt(sr / 5)
		case len(s.residual) - 1:
			want = -(1 + float64(sr/5-1)/sr) * math.Sqrt(sr/5)
		}
		if x != want {
			t.Fatalf("residual %d: got %g, want %g", i, x, want)
		}
	}
}

func TestFitRejectsInvalidInput(t *testing.T) {
	opts := Options{Modes: 1, Duration: .2}
	for _, layers := range [][][]float64{nil, {{}}, {{0}}, {{1}, {math.NaN()}}, {{math.Inf(1)}}} {
		if _, err := Fit(layers, opts); err == nil {
			t.Errorf("accepted layers %v", layers)
		}
	}
	for _, bad := range []Options{
		{Modes: 1, Duration: .1}, {Modes: 1, Duration: .2, MinHz: 15000},
		{Modes: 1, Duration: math.NaN()}, {Modes: 1, Duration: .2, Passes: -1}, {Duration: .2},
	} {
		if _, err := Fit([][]float64{{1}}, bad); err == nil {
			t.Errorf("accepted options %+v", bad)
		}
	}
}
