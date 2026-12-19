package struck

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIPredictPair(t *testing.T) {
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.5, harmonic: 1}}
	hi := slices.Clone(lo)
	hi[0].z, hi[1].z = 0, 1i
	for _, upper := range [][]gapMode{lo, hi} {
		c := etiAlign(lo, upper, 60).coherence()
		predict := etiPredictPair(c, opening)
		trajectory, attack := c.renderer(opening, true), c.attackRenderer(opening)
		for _, v := range []float64{0, .2, .5, .8, 1} {
			a, b := predict(v)
			if !slices.Equal(a, trajectory(v)) || !slices.Equal(b, attack(v)) {
				t.Fatalf("changed prediction at %g", v)
			}
			if &a[0] == &b[0] {
				t.Fatal("predictions share storage")
			}
		}
	}
}

func TestETIReconstruct(t *testing.T) {
	if testing.Short() {
		t.Skip("six-second 144-pole projections")
	}
	dir := t.TempDir()
	j := etiFullJob(45)
	// The target contains two components. Only the independent basis
	// represents both. Its original stored excitation omits the second.
	write := func(path string, layers int, independent bool) {
		poles := make([]modal.Pole, 144)
		for i := range poles {
			poles[i] = modal.Pole{Hz: 110 + 50*float64(i), Rate: .2, X: make([]float64, layers), Y: make([]float64, layers)}
		}
		for i := range layers {
			poles[0].X[i] = 2
		}
		if independent {
			poles[1].Hz = 135
		}
		if err := os.WriteFile(path, kit.Must(json.Marshal(poles)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(j.path(dir), len(j.ranks), false)
	write(filepath.Join(dir, "k45-r1.json"), 1, true)
	write(filepath.Join(dir, "k45-r2.json"), 1, true)
	x := gapRender([]gapMode{{hz: 110, rate: .2, z: 1}, {hz: 135, rate: .2, z: .5i}}, 6*sr, false)
	before := slices.Clone(x)
	render := etiReconstruct(j.key, dir, dir)
	for _, rank := range []int{1, 2} {
		out := render(rank, x)
		for _, method := range []string{"direct", "native", "shared", "trajectory", "attack"} {
			y, ok := out[method]
			want := rank == 2 || method != "trajectory" && method != "attack"
			if ok != want || ok && len(y) != len(x) {
				t.Fatalf("rank %d method %s got %d samples", rank, method, len(y))
			}
		}
		target := kit.Scaled(x, 1/kit.RMS(x[:opening]))
		if !(gapRelative(target, out["direct"]) < .001 && gapRelative(target, out["shared"]) > 20) {
			t.Fatal("incorrect reconstruction basis")
		}
		if math.Abs(out["native"][sr]-2*math.Exp(-.2)) > 1e-8 {
			t.Fatal("changed native excitation")
		}
		if !slices.Equal(x, before) {
			t.Fatal("mutated target recording")
		}
	}
}
