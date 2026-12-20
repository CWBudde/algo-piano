package main

import (
	"fmt"
	"math"
	"runtime"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Repetitions quantify optimizer sensitivity. Keep only measurements,
// never select settings or feed held scores back into the searches.
func TestMatchedRepeat(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	x := combinedSettings(dir, r, true)
	n := len(x)
	fields := [2]fieldState{combinedBanks(dir, r, "hammer", false), combinedBanks(dir, r, "combined", false)}
	for repetition := 1; repetition <= 2; repetition++ {
		rows := make([]string, n*2)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			i, method := j/2, j%2
			s := fields[method]
			k := r.Keys[i]
			p, index := feltPanel(s, k, x[i])
			b := p.prepare(index)
			defer b.close()
			seed := uint64(712300 + repetition*1000 + i)
			fit := b.adjustContact(x[i], train[i], seed)
			var direct, held, residual float64
			for l, v := range grandGrid {
				tr := combinedMotion(r, i, fit.X, v)
				residual = max(residual, tr.audit.MaxResidual)
				y := s.Bodies[i].mix(fit.X.K, tr.force, tr.impact)
				spectra := decaySpectra(y)
				ref := d.Data.Targets[k.Key][l]
				mono, _, _ := distance(ref.Mono, spectra)
				power, _, _ := distance(ref.Power, spectra)
				if v == k.Held {
					held = .5 * (mono + power)
				} else {
					direct += .25 * (mono + power)
				}
			}
			if !(math.Abs(direct-fit.After) < 1e-7) {
				panic("training mismatch")
			}
			rows[j] = fmt.Sprintf("%d,%d,%d,%d,%d,%g,%g,%g,%g,%g,%g,%d,%d,%d,%g\n", repetition, seed, method, k.Key, k.Held, fit.Before, direct, held, fit.Peak, fit.StartRise, fit.Rise, fit.Scored, fit.Screened, fit.Accepted, residual)
			t.Log(repetition, method, k.Key, k.Held, "complete")
		})
		feltWrite(dir, fmt.Sprintf("repeat-%d", repetition), "Run,Seed,Projected,Key,Held,Before,Train,Score,Peak,StartRise,Rise,Scored,Screened,Accepted,Residual", rows)
	}
}
