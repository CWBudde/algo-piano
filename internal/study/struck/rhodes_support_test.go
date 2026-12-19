package struck

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestSharedRootEnergy(t *testing.T) {
	// Unit tine impulse, no damping. Recover both physical coordinates
	// and the massless support, then check force balance and total energy.
	const mass, stiffness = 10., 30.
	r := sharedRoot(44, 33, stiffness, mass, 1.5)
	s, c := math.Sincos(r.Mix * math.Pi / 180)
	hi, lo := 44/(44+r.Split), r.BarHz/(44+r.Split)
	b := math.Pow(33./44, 2)
	peak := 0.
	for j := 0; j < 1000; j++ {
		tau := float64(j) * .1
		sh, ch := math.Sincos(hi * tau)
		sl, cl := math.Sincos(lo * tau)
		x, v := c*c*sh/hi+s*s*sl/lo, c*c*ch+s*s*cl
		z, w := s*c*(sl/lo-sh/hi)/math.Sqrt(mass), s*c*(cl-ch)/math.Sqrt(mass)
		u := (x + mass*b*z) / (1 + mass*b + stiffness)
		bar := mass * (w*w + b*(z-u)*(z-u))
		peak = max(peak, bar)
		twice := v*v + (x-u)*(x-u) + bar + stiffness*u*u
		if math.Abs(twice-1) > 1e-12 {
			t.Fatalf("energy %g", twice)
		}
	}
	if peak < .001 || r.Split <= 0 || r.BarHz >= 33 {
		t.Fatal(peak, r)
	}
	rigid := sharedRoot(44, 33, 1e12, mass, 1.5)
	if rigid.Split > 1e-8 || rigid.Mix > 1e-8 || math.Abs(rigid.BarHz-33) > 1e-8 {
		t.Fatal(rigid)
	}
}

func TestSupportContact(t *testing.T) {
	m := impactFixture()
	m.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	original := impactFixture()
	r := sharedRoot(44, 33, 100, 10, 1.5)
	y, stats := m.supportRender(8, r, sr)
	if !kit.Finite(y) || kit.Peak(y) == 0 || stats.DurationMS <= 0 || !reflect.DeepEqual(original.Shapes, m.Shapes) {
		t.Fatal(stats)
	}
	// In the aligned limit the same modal parameters must produce the
	// ordinary one-axis contact, including the pressure quadrature.
	r.Angle = 0
	got, stats := m.supportRender(8, r, sr)
	p := m.Tine.Base.Models["both"]
	p.Coupling, p.BarHz = r.Mix, r.BarHz
	m.Tine.Base.Models["both"] = p
	field := m.Tine.Base.Orbit.Fields["both"]
	field.Angle = 0
	m.Tine.Base.Orbit.Fields["both"] = field
	m.prepare()
	want, ref := m.render(8, m.Models["both"], sr)
	if stats.DurationMS != ref.DurationMS || slices.Equal(y, got) {
		t.Fatal(stats, ref)
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatal(i, got[i], want[i])
		}
	}
}

func TestSupportRipple(t *testing.T) {
	x := make([]float64, 5*sr)
	for i := range x {
		x[i] = math.Exp(-.4 * float64(i) / sr)
	}
	if kit.RMS(supportRipple(x)) > 1e-10 {
		t.Fatal("exponential decay has ripple")
	}
	for i := range x {
		x[i] *= 1 + .1*math.Sin(2*math.Pi*float64(i)/sr)
	}
	r := kit.RMS(supportRipple(x))
	if r < .5 || r > .7 {
		t.Fatal(r)
	}
}
