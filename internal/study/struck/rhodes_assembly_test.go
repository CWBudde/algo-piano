package struck

import (
	"math"
	"testing"
)

func TestAssemblyClamped(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{.18, .06, .015}, Bar: assemblyBeam{.1, 10, .1}, BlockMass: .05, Inertia: 1e-5, Translation: 1e11, Rotation: 1e10}
	m := a.modes(16, .275)[0]
	b := a.Tine
	want := math.Pow(1.875104068711961/b.Length, 2) * math.Sqrt(b.EI/b.MassPerLength) / (2 * math.Pi)
	if math.Abs(m.Hz/want-1) > 1e-6 || math.Abs(m.Tip*math.Sqrt(b.Length*b.MassPerLength)-2) > 1e-5 {
		t.Fatal(m.Hz, m.Tip, want)
	}
	if math.Abs(m.Contact/m.Tip-forkParticipation(0, .275)) > 1e-6 {
		t.Fatal(m.Contact / m.Tip)
	}
	a.SpringMass = .0002
	a.SpringPosition = .45
	mid := a.modes(16, .275)[0].Hz
	a.SpringPosition = 1
	end := a.modes(16, .275)[0].Hz
	if !(end < mid && mid < m.Hz) {
		t.Fatal(m.Hz, mid, end)
	}
}

// Static compliance reconstructed from the entire mass-normalized basis
// must match the exact beam and support deflection under unit tip force.
func TestAssemblyCompliance(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{.18, .06, .015}, Bar: assemblyBeam{Length: .21}, BlockMass: .07, Inertia: .00001, Translation: 56000, Rotation: 12, SpringMass: .0004, SpringPosition: .83}
	a.BarSection = func(x float64) (float64, float64) {
		if x < .5 {
			return 2, .08
		}
		return 4, .2
	}
	modes := a.modes(12, .27)
	var tip, bar, cross, contact, root, slope float64
	for _, m := range modes {
		k := math.Pow(2*math.Pi*m.Hz, 2)
		tip += m.Tip * m.Tip / k
		cross += m.BarTip * m.Tip / k
		bar += m.BarTip * m.BarTip / k
		contact += m.Contact * m.Tip / k
		root += m.at(0) * m.Tip / k
		slope += m.Slope * m.Tip / k
	}
	L, B := a.Tine.Length, a.Bar.Length
	x := .27 * L
	check := func(got, want float64) {
		t.Helper()
		if math.Abs(got/want-1) > 1e-9 {
			t.Fatal(got, want)
		}
	}
	check(root, 1/a.Translation)
	check(slope, L/a.Rotation)
	check(tip, root+L*slope+L*L*L/(3*a.Tine.EI))
	check(contact, root+x*slope+x*x*(3*L-x)/(6*a.Tine.EI))
	check(cross, root+B*slope)
	check(bar, root+B*B/a.Rotation+B*B*B/3*(7./8/2+1./8/4))
}

func TestAssemblyElasticCenter(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{Length: .2}, Bar: assemblyBeam{.15, 5, .3}, BlockMass: .07, Inertia: .00005, BlockFirstMoment: -.001, Translation: 65000, Rotation: 14, SupportOffset: -.025}
	a.TineSection = func(x float64) (float64, float64) {
		if x < .5 {
			return .4, .03
		}
		return .1, .015
	}
	modes := a.modes(12, .25)
	var tip, root, slope float64
	for _, m := range modes {
		w := 2 * math.Pi * m.Hz
		tip += m.Tip * m.Tip / (w * w)
		root += m.Root * m.Tip / (w * w)
		slope += m.Slope * m.Tip / (w * w)
	}
	L := a.Tine.Length
	arm := L - a.SupportOffset
	want := 1/a.Translation + arm*arm/a.Rotation + L*L*L/3*(7./8/.4+1./8/.1)
	if math.Abs(tip/want-1) > 1e-9 || math.Abs(root+a.SupportOffset*slope-1/a.Translation) > 1e-12 || math.Abs(slope-arm/a.Rotation) > 1e-12 {
		t.Fatal(tip, root, slope)
	}
	// A mass attached at the root is equivalent to increasing block mass
	// while preserving its first and second moments about that root.
	a.SpringMass = .005
	one := a.modes(12, .25)
	a.SpringMass = 0
	a.BlockMass += .005
	two := a.modes(12, .25)
	for i := range 5 {
		if math.Abs(one[i].Hz/two[i].Hz-1) > 1e-10 {
			t.Fatal(one[i].Hz, two[i].Hz)
		}
	}
}
