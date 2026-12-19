package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestModeStrainPartition(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	for _, k := range []int{28, 45, 64, 80, 81, 100} {
		v, _, q := base.voice(48)(k)
		for i, m := range v.modes {
			s := m.strain
			support := s.Translation + s.Rotation
			if math.Abs(s.Tine+s.Bar+support-1) > 1e-10 || math.Abs(support-q.strain[i]) > 1e-10 {
				t.Fatal(k, i, s, q.strain[i])
			}
		}
	}
}

func TestModeLossPartition(t *testing.T) {
	p := modeLoss{Tine110: .3, Slope: 1, Bar: 2, Translation: .1, Rotation: .2, Energy: 2}
	const w = 2 * math.Pi * 220
	for _, c := range []struct {
		s             modeStrain
		linear, extra float64
	}{
		{modeStrain{Tine: 1}, .6, 1.2},
		{modeStrain{Bar: 1}, 2, 0},
		{modeStrain{Translation: 1}, .05 * w, 0},
		{modeStrain{Rotation: 1}, .1 * w, 0},
		{modeStrain{Tine: .5, Bar: .5}, 1.3, .3},
	} {
		a, b := p.rates(w, c.s)
		if math.Abs(a-c.linear) > 1e-12 || math.Abs(b-c.extra) > 1e-12 {
			t.Fatal(c, a, b)
		}
	}
}

func TestRingEnergyLoss(t *testing.T) {
	for _, d := range []float64{0, .23, 5} {
		for _, amp := range []float64{.01, 1} {
			const w = 2 * math.Pi * 200
			m := forkCoordinate{omega: w, decay: d, q: amp / w, v: -d * amp / w, energyLoss: 3}
			out := make([]float64, sr+7)
			ringEnergyLoss(out, m, 1)
			if !kit.Finite(out) {
				t.Fatal(d, amp)
			}
			for i := 0; i < len(out); i += sr / 200 {
				sec := float64(i) / sr
				factor := 2 * sec
				if d > 0 {
					factor = (1 - math.Exp(-2*d*sec)) / d
				}
				want := m.q * math.Exp(-d*sec) / math.Sqrt(1+3*amp*amp*factor)
				if math.Abs(out[i]-want) > 1e-11 {
					t.Fatal(d, amp, i, out[i], want)
				}
			}
		}
	}
}

func TestModeLossContact(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	v, m, q := base.voice(24)(76)
	p := modeLoss{.2, .75, 2, .3, .3, 0}
	a, sa := v.renderLoss(m, 42, sr, q, nil, &p)
	p.Energy = 16
	b, sb := v.renderLoss(m, 42, sr, q, nil, &p)
	if sa != sb || !kit.Finite(b) || kit.RMS(a) == kit.RMS(b) {
		t.Fatal(sa, sb)
	}
	for i := 0; i < int(sa.DurationMS*sr/1000); i++ {
		if a[i] != b[i] {
			t.Fatal(i)
		}
	}
}
