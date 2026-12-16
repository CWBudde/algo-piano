package piano

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

func TestFittedDWGAttackAndReset(t *testing.T) {
	bank, err := physicalfit.Bank("dwg", "kawai-grand", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	v := *bank[60]
	v.Attack = [3]float64{.005, .015, .025}
	v.Spread = [3]float64{1, 5, 12}
	params := NewDefaultParams()
	params.MinNote, params.MaxNote = 60, 60
	params.StringModel = StringModelDWG
	params.fit = map[int]*physicalfit.Note{60: &v}
	p := NewPiano(48000, 1, params)
	play := func() []float32 {
		p.NoteOn(60, 56)
		return slices.Clone(p.Process(1024))
	}
	a := play()
	sb := p.ringing.bank
	if sb.fittedAttack[60] != 480 || sb.attackAge[60] != -1 {
		t.Fatalf("attack duration %d age %d", sb.fittedAttack[60], sb.attackAge[60])
	}
	p.NoteOn(60, 127)
	p.Process(128)
	if sb.fittedAttack[60] != 1200 || !sb.fittedTails[60].active {
		t.Fatal("restrike did not take new attack length")
	}
	p.Reset()
	if b := play(); !slices.Equal(a, b) || slices.Max(b) <= 0 {
		t.Fatal("reset failed to reproduce nonzero strike")
	}
}

func TestFittedDWGSpatialOrders(t *testing.T) {
	var v physicalfit.Note
	for i := range v.Hz {
		v.Hz[i] = 50 * float64(i+1)
	}
	for i := range physicalfit.MaxExtraOrders {
		v.ExtraHz = append(v.ExtraHz, 50*float64(i+13))
	}
	for l := range 2 {
		v.ExtraForce[l] = make([]float64, 6*len(v.ExtraHz))
		// Only the last order on the third string. Opposite phases should
		// rotate into alignment at the velocity midpoint.
		v.ExtraForce[l][6*len(v.ExtraHz)-2] = 1 - 2*float64(l)
	}
	var ev hammerStrike
	ev.prepareSpatial(&v, 56, 48000, []float32{1})
	for i, x := range ev.spatial {
		var z complex128
		for j, y := range x {
			z += complex(float64(y), 0) * cmplx.Rect(1, -2*math.Pi*2400*float64(j)/48000)
		}
		got := cmplx.Abs(z) * 2 / float64(len(x))
		want := 0.
		if i == 2 {
			want = 1
		}
		if !(math.Abs(got-want) < 1e-5) {
			t.Fatalf("string %d magnitude %v want %v", i, got, want)
		}
	}
}

func TestFittedDWGDispersionFallback(t *testing.T) {
	// B5 has too little curvature for the six-section solution.
	const freq, b = 989., .00015
	for _, sr := range []float64{44100, 48000} {
		errorAt := func(enabled bool, k float64) float64 {
			s := NewStringWaveguide(int(sr), freq)
			s.SetLoopLoss(1, .03)
			s.fitDispersion(freq, sr, b, enabled)
			w := 2 * math.Pi * k * freq * math.Sqrt(1+b*(k*k-1)) / sr
			z := cmplx.Rect(1, -w)
			h := func(a float32) complex128 { x := complex(float64(a), 0); return (x + z) / (1 + x*z) }
			y := cmplx.Rect(1, -float64(s.delayLength)*w) * h(s.phaseA) * (1 - z) / ((1 - z*complex(float64(s.dcBlockPole), 0)) * (1 - z*complex(float64(s.lowpassCoeff), 0)))
			if s.dispersionCoeff != 0 {
				q := h(-s.dispersionCoeff)
				y *= q * q
			}
			return math.Abs(cmplx.Phase(y))
		}
		if e := errorAt(true, 1); !(e < 1e-6) {
			t.Fatalf("fundamental phase error at %.0f Hz: %v", sr, e)
		}
		if a, b := errorAt(false, 8), errorAt(true, 8); !(b < a) {
			t.Fatalf("order 8 phase error at %.0f Hz: %v -> %v", sr, a, b)
		}
	}
}

func TestFittedDWGSpread(t *testing.T) {
	const freq, spread = 100., 20.
	for _, sr := range []int{44100, 48000} {
		for _, tc := range []struct {
			sign float32
			want float64
		}{{1, 1}, {-1, math.Exp(-spread / freq)}} {
			s := NewStringWaveguide(sr, freq)
			s.SetLoopLoss(1, 0)
			s.fitShelf(freq, float64(sr), spread)
			var got float32
			x := float32(1)
			for range 1024 {
				got = s.processLoopLoss(x) * x
				x *= tc.sign
			}
			if !(math.Abs(float64(got)-tc.want) < 1e-5) {
				t.Fatalf("rate %d sign %v gain %v want %v", sr, tc.sign, got, tc.want)
			}
		}
	}
}

func TestFittedDWGLegacyAttack(t *testing.T) {
	bank, err := physicalfit.Bank("dwg", "steinway", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	render := func(attack float64) []float32 {
		v := *bank[60]
		v.Attack = [3]float64{attack, attack, attack}
		params := NewDefaultParams()
		params.MinNote, params.MaxNote = 60, 60
		params.StringModel = StringModelDWG
		params.fit = map[int]*physicalfit.Note{60: &v}
		p := NewPiano(48000, 1, params)
		p.NoteOn(60, 80)
		return p.Process(2048)
	}
	if !slices.Equal(render(0), render(.021)) {
		t.Fatal("missing calibration changed the legacy 21 ms attack")
	}
}
