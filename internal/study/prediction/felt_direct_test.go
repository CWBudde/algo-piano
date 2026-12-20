package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Alter only the hammer currently in flight. All unstruck hammers
// remain at rest. The connected instrument never reads their settings.
func feltPanel(r fieldState, k calibration, x feltSetting) (speedPanel, int) {
	p := launchPanel(r, k.Held)
	n := slices.Index(p.keys, k)
	p.keys[n] = x.K
	p.surface = x.S
	return p, n
}

func feltWrite(dir, name string, header string, rows []string) {
	path := filepath.Join(dir, name+".csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(header+"\n"+strings.Join(rows, "")), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Full solves from rest, with no reuse of simulated kernels. Score only
// after the fit is frozen. Verify both training predictions independently.
func TestFeltDirect(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	base := loadTrials(dir, "base")
	for _, arm := range strings.Split(os.Getenv("FELT_ARMS"), ",") {
		if arm == "" {
			t.Skip("specify FELT_ARMS")
		}
		trials := loadTrials(dir, arm)
		scores := make([]string, 72*3)
		train := make([]float64, len(scores))
		kit.Parallel(len(scores), runtime.GOMAXPROCS(0), func(j int) {
			i, v := j/3, grandGrid[j%3]
			k := r.Keys[i]
			x := feltSetting{K: k}
			if k.Key >= 73 {
				row := slices.IndexFunc(base, func(z feltTrial) bool { return z.X.K == k })
				x = trials[row].X
				if x.K.Key != k.Key || x.K.Held != k.Held {
					panic("bad trial order")
				}
			} else if arm != "base" {
				return
			}
			p, n := feltPanel(r, k, x)
			h, z, a := x.S.Impact(p.keys, n, oldSpeed(k, v), launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			if !(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0) {
				panic("bad audit")
			}
			bank := p.banks[n]
			bank.Impact.apply(x.K, v, h, z)
			y := bank.mix(x.K, z, h)
			ref := d.Data.Targets[k.Key][j%3]
			spectra := decaySpectra(y)
			m, start, ring := distance(ref.Mono, spectra)
			power, _, _ := distance(ref.Power, spectra)
			train[j] = .5 * (m + power)
			var cents, decay float64
			if v == k.Held {
				cents = math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch)
				decay = math.Abs(campaignDecay(y) - d.Held[i].Decay)
			}
			scores[j] = fmt.Sprintf("%d,%d,%d,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g\n", k.Key, k.Held, v, train[j], m, power, start, ring, cents, decay, a.MaxResidual)
		})
		for j, trial := range trials {
			i := slices.Index(r.Keys, base[j].X.K)
			var cost float64
			for l, v := range grandGrid {
				if v != trial.X.K.Held {
					cost += .5 * train[3*i+l]
				}
			}
			if math.Abs(cost-trial.Cost) > 1e-7 {
				t.Fatalf("training replay %s %d %.12g %.12g", arm, j, cost, trial.Cost)
			}
		}
		feltWrite(dir, "score-"+arm, "Key,Held,Velocity,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual", scores)
		t.Log(arm, "predictions")
		rows := make([]string, len(trials)*127)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			i, v := j/127, j%127+1
			x := trials[i].X
			p, n := feltPanel(r, base[i].X.K, x)
			rows[j] = fmt.Sprintf("%d,%s", v, p.probe(n, wideLaunch(x.K, v), launchG, letOff))
		})
		feltWrite(dir, "direct-"+arm, "Index,Key,Held,Pulses,Speed,Input,Transfer,LastMS,ForceDB,Normalized,PitchBand,Wide,Residual", rows)
		t.Log(arm, "attacks")
	}
}

// Hold the release commands fixed across static regulation. These
// interpolated controller positions are fresh contact solves. Only
// integer commands at the center and two endpoint gaps enter the guard fit.
func TestFeltRobust(t *testing.T) {
	dir, r := launchState(t)
	arm, name, minimum := "final", "stress", .22
	if os.Getenv("FELT_GUARD") != "" {
		arm, name, minimum = "guard", "regulation", .25
	}
	switch os.Getenv("FELT_GUARD") {
	case "refine":
		arm, name = "refine", "refined"
	case "base":
		arm, name = "base", "untuned"
	case "final":
		arm, name = "final", "retuned"
	}
	base, fit := loadTrials(dir, "base"), loadTrials(dir, arm)
	rows := make([]string, len(r.Keys))
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
		k := r.Keys[i]
		x := feltSetting{K: k}
		if k.Key >= 73 {
			j := slices.IndexFunc(base, func(row feltTrial) bool { return row.X.K == k })
			x = fit[j].X
		}
		p, n := feltPanel(r, k, x)
		b := p.prepare(n)
		defer b.close()
		var out strings.Builder
		for g := range 9 {
			gap := .0254 / 32 * (1 + float64(g)/8)
			if g == 4 {
				gap = letOff
			}
			div := 1
			if g == 4 {
				div = 4
			}
			for step := 0; step <= 31*div; step++ {
				v := 1 + float64(step)/float64(div)
				impact := fractionalImpact(k, v, minimum, .6)
				if v == 32 {
					impact = oldSpeed(k, 32)
				}
				speed := coupling.Flight(coupling.ReleaseSpeed(impact, letOff, launchG), gap, launchG).Speed
				f := b.mech.Forces(x.K, x.S, speed, launchG, gap)
				if f == nil {
					panic(fmt.Sprintf("force horizon %d %d %g", k.Key, k.Held, v))
				}
				y := b.attack.render(f, 4800)
				fmt.Fprintf(&out, "%d,%d,%d,%g,%.12g,%.12g\n", k.Key, k.Held, g, v, reactionH1(k, y, 1), kit.DB20(kit.RMS(y)))
			}
		}
		rows[i] = out.String()
	})
	feltWrite(dir, name, "Key,Held,Gap,Velocity,PitchBand,Wide", rows)
}

// An independent full-panel check of the accelerated pressure readout.
// Compare the whole low range at the longest travel, including all keys
// below the treble fitting subset.
func TestFeltTravel(t *testing.T) {
	dir, r := launchState(t)
	base, fit := loadTrials(dir, "base"), loadTrials(dir, "guard")
	gap := .0254 / 16
	rows := make([]string, 72*32)
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
		k, v := r.Keys[j/32], 1+j%32
		x := feltSetting{K: k}
		if k.Key >= 73 {
			i := slices.IndexFunc(base, func(row feltTrial) bool { return row.X.K == k })
			x = fit[i].X
		}
		p, n := feltPanel(r, k, x)
		speed := launchCurve(k, v, .25, .6)
		u := coupling.ReleaseSpeed(speed, letOff, launchG)
		rows[j] = fmt.Sprintf("%d,%s", v, p.probe(n, coupling.Flight(u, gap, launchG).Speed, launchG, gap))
	})
	feltWrite(dir, "travel", "Index,Key,Held,Pulses,Speed,Input,Transfer,LastMS,ForceDB,Normalized,PitchBand,Wide,Residual", rows)
}
