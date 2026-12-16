package decay

import (
	"math"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestQualityIgnoresWithheldMeasures(t *testing.T) {
	ones := func() [][]float64 {
		return [][]float64{kit.Fill(measureCount, 1), kit.Fill(measureCount, 1), kit.Fill(measureCount, 1)}
	}
	base := ones()
	valid, cost := quality(base, base)
	if !valid {
		t.Fatal("an unchanged fit must be valid")
	}
	m := ones()
	for _, row := range m {
		for _, c := range []int{testLevel, testPartials, threeSeconds} {
			row[c] = 1e6
		}
	}
	if v, c := quality(m, base); v != valid || c != cost {
		t.Errorf("withheld measures changed the selection: %v %v, want %v %v", v, c, valid, cost)
	}
	for column, limit := range map[int]float64{gain: .28, attack: .010, spectrum: .025, middle: .5, trainLevel: .35, trainPartials: .7} {
		m := ones()
		m[1][column] += limit + .0001
		if v, _ := quality(m, base); v {
			t.Errorf("measure %d above its limit was accepted", column)
		}
	}
}

func TestMovedChangesOneVelocityAndOrder(t *testing.T) {
	const orders = 2
	key := originalBank(c3).Object("69")
	x := make([]float64, loopParams+3*6*orders)
	still := moved(key, x, orders)
	for _, field := range []string{"Loops", "Force"} {
		if !kit.Equal(still.Get(field), key.Get(field)) {
			t.Errorf("zero parameters changed %s", field)
		}
	}
	for i := range 6 * orders {
		x[loopParams+i] = .2
	}
	before, after := key.Rows("Force"), moved(key, x, orders).Rows("Force")
	for v := range before {
		stride := len(before[v]) / 3
		for i := range before[v] {
			want := v == 0 && i%stride < 2*orders
			if changed := before[v][i] != after[v][i]; changed != want {
				t.Fatalf("velocity %d coefficient %d: changed %v, want %v", v, i, changed, want)
			}
		}
	}
}

// DWG_TEST_DIR names a directory with the renderer of globalfit/build.sh.
func TestVelocitiesRenderIndependently(t *testing.T) {
	dir := os.Getenv("DWG_TEST_DIR")
	if dir == "" {
		t.Skip("requires the study renderer")
	}
	const orders = 2
	key := originalBank(c3).Object("69")
	all := make([]float64, loopParams+3*6*orders)
	keys := []*kit.Object{nil}
	for v := range 3 {
		i := loopParams + v*6*orders
		single := make([]float64, len(all))
		all[i], single[i] = .012, .012
		keys = append(keys, moved(key, single, orders))
	}
	keys[0] = moved(key, all, orders)
	waves := renderNotes(dir, 69, keys, strikes, rate, .5, false)
	for v := range 3 {
		if !slices.Equal(waves[0][v], waves[v+1][v]) {
			t.Errorf("velocity %d depends on the others", strikes[v])
		}
	}
}

func TestMinimizeInBall(t *testing.T) {
	// The distance to a point is least on the line towards it.
	at := func(p []float64) func(z []float64) (float64, []float64) {
		return func(z []float64) (float64, []float64) {
			d := kit.Sub(z, p)
			return kit.Energy(d), kit.Scaled(d, 2)
		}
	}
	for _, c := range []struct{ point, want []float64 }{
		{[]float64{3, 4}, []float64{.3, .4}},
		{[]float64{.1, -.2}, []float64{.1, -.2}},
	} {
		z, ok := minimizeInBall(at(c.point), 2, .25, 100, 1e-10)
		if !ok || kit.Norm(kit.Sub(z, c.want)) > 1e-5 {
			t.Errorf("nearest to %v: %v %v, want %v", c.point, z, ok, c.want)
		}
	}
	// An ill-conditioned curved valley with its minimum outside the ball.
	valley := func(z []float64) (float64, []float64) {
		a, b := 1-z[0], z[1]-z[0]*z[0]
		return a*a + 100*b*b, []float64{-2*a - 400*z[0]*b, 200 * b}
	}
	z, ok := minimizeInBall(valley, 2, 1, 500, 1e-10)
	if !ok || kit.Norm(kit.Sub(z, []float64{.786415, .617698})) > 1e-4 || kit.Energy(z) > 1+1e-6 {
		t.Errorf("valley: %v %v", z, ok)
	}
	if v, _ := valley(z); math.Abs(v-.0456748) > 1e-5 {
		t.Errorf("valley: value %v", v)
	}
}
