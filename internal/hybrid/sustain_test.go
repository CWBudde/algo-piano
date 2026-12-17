package hybrid

import (
	"math"
	"testing"

	"gonum.org/v1/gonum/dsp/fourier"
)

// Frequencies separated by half a Hz would cancel after one second
// when mixed equally. The sustain must track the interpolated frequency.
func TestSustainMorph(t *testing.T) {
	var k Key
	var signals [4][]float64
	for i := range signals {
		signals[i] = make([]float64, probeSamples)
		for j := range signals[i] {
			signals[i][j] = math.Cos(2 * math.Pi * 250 * float64(j) / Rate)
		}
	}
	for i := range 2 {
		l := &k.layers[i]
		l.delay = 192
		l.scale = 1
		l.prepare([]Pole{{250, 1, 1, 0}}, 1)
	}
	b := &k.blends[0]
	b.linear = true
	for i := range b.power {
		for j := range b.power[i] {
			b.power[i][j] = 1
		}
	}
	old := k
	b.groups = prepareGroups(fourier.NewFFT(phaseFFT), 250, []Pole{{249.75, 1, 1, 0}}, []Pole{{250.25, 1, 1, 0}}, signals)
	var v, reference Voice
	for _, vel := range []int{32, 47, 80, 47} {
		v.Start(&k, vel, Rate, 1)
		reference.Start(&old, vel, Rate, 1)
		a := float64(80-vel) / 48 * .26
		c := float64(vel-32) / 48 * .55
		hz := 249.75 + .5*c/(a+c)
		for i := range 2 * Rate {
			x := v.Sample()
			if i < fadeStart && x != reference.Sample() {
				t.Fatalf("attack changed at %d", i)
			}
			if i >= fadeEnd {
				sec := float64(i) / Rate
				want := math.Cos(2*math.Pi*hz*(sec-.2)) * math.Exp(-sec) * (a + c) * 3000 / 32768
				if !(math.Abs(float64(x)-want) < 1e-6) {
					t.Fatalf("velocity %d at %d: %g want %g", vel, i, x, want)
				}
			}
		}
	}
	if n := testing.AllocsPerRun(5, func() {
		v.Start(&k, 47, 44100, 1)
		for range Rate {
			v.Sample()
		}
	}); n != 0 {
		t.Fatalf("allocated %g times", n)
	}
}
