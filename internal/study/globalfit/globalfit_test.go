package globalfit

import (
	"math"
	"reflect"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func near(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if !(math.Abs(got-want) <= tolerance) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMissingRowsHaveNoInfluence(t *testing.T) {
	y, keep := make([]float64, 88), make([]bool, 88)
	for i := range y {
		y[i], keep[i] = float64(i), i%7 != 2
		if !keep[i] {
			y[i] = math.NaN()
		}
	}
	for i, v := range curve(y, 1, keep) {
		near(t, v, float64(i), 1e-8)
	}
}

func TestRegisterBreak(t *testing.T) {
	y := make([]float64, 88)
	for i := 75; i < 88; i++ {
		y[i] = 12
	}
	for i, v := range curve(y, 1, nil, 75) {
		near(t, v, y[i], 1e-8)
	}
}

func TestMiddleVelocityIsWithheld(t *testing.T) {
	x := make([][][]float64, 88)
	for i := range x {
		for _, a := range []float64{.1, .2, .4, 1} {
			x[i] = append(x[i], kit.Fill(50, a))
		}
	}
	before := velocityLaws(x)
	for i := range x {
		x[i][1] = kit.Fill(50, math.NaN())
	}
	after := velocityLaws(x)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("the withheld layer changed the law")
	}
	for _, l := range after {
		for _, row := range l.goal {
			for v := 1; v < len(row); v++ {
				if !(row[v] > row[v-1]) {
					t.Fatalf("%s: level falls at velocity %d", l.name, v+1)
				}
			}
		}
	}
}

func TestWarpToSameTuning(t *testing.T) {
	dwg := kit.Map(Bank("dwg", "meta-upright"), refreshed)
	same := tunings(dwg)
	for i, n := range warp("dwg", dwg, same, same) {
		for j, hz := range n.Floats("Hz") {
			near(t, hz/dwg[i].Floats("Hz")[j], 1, 1e-10)
		}
		for j, loop := range n.Rows("Loops") {
			for k, v := range loop {
				near(t, v, dwg[i].Rows("Loops")[j][k], 1e-7*math.Abs(v))
			}
		}
	}
	modal := Bank("modal", "meta-upright")
	if a, b := kit.Encode(PackNotes(modal), true), kit.Encode(PackNotes(warp("modal", modal, same, same)), true); string(a) != string(b) {
		t.Fatal("modal bank changed")
	}
}

func TestRotationAlignsPartials(t *testing.T) {
	force := kit.Matrix(2, 72)
	for s := range 3 {
		for o := range 12 {
			at := 2 * (12*s + o)
			sin, cos := math.Sincos(.1 * float64(o+1))
			force[0][at], force[1][at], force[1][at+1] = 1, cos, sin
		}
	}
	r := Rotation(force)
	if len(r) != 1 || len(r[0]) != 12 {
		t.Fatalf("shape %d x %d", len(r), len(r[0]))
	}
	for o, v := range r[0] {
		near(t, v, .1*float64(o+1), 1e-12)
	}
}

func TestOnset(t *testing.T) {
	x := make([]float64, 9600)
	x[96*10] = .3 // a single loud block is no onset
	for i := 96 * 40; i < len(x); i++ {
		x[i] = .1
	}
	if i := Onset(x); i != 40 {
		t.Fatalf("got block %d", i)
	}
}
