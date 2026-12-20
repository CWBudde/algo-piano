package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Recompute all motions independently of the short contact kernels.
// Changing the acoustic readout never changes the motion.
func TestCombinedScores(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	var searches []combinedSearch
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, "contacts.json"))), &searches))
	var scores []string
	for _, stage := range []string{"old", "guard", "contact"} {
		x := combinedSettings(dir, r, stage != "old")
		var views []combinedReadout
		add := func(name string, s fieldState) { views = append(views, combinedReadout{name, s}) }
		switch stage {
		case "old":
			add("base", r)
			for _, name := range []string{"control", "geometry"} {
				add(name, combinedBanks(dir, r, name, false))
			}
		case "guard":
			add("guard", r)
			for _, name := range []string{"hammer", "combined"} {
				add(name, combinedBanks(dir, r, name, false))
				add(name+"-omit", combinedBanks(dir, r, name, true))
			}
		case "contact":
			x = combinedContacts(dir, r)
			add("contact", combinedBanks(dir, r, "combined", false))
			add("joint", combinedBanks(dir, r, "joint", false))
		}
		compare := "combined"
		if stage == "contact" {
			compare = "contact"
		}
		rows, train := scoreReadouts(r, d, x, views, compare)
		if stage != "old" {
			for i, z := range searches {
				cost := train[3*i] + train[3*i+1] + train[3*i+2]
				want := z.Before
				if stage == "contact" {
					want = z.After
				}
				if !(math.Abs(cost-want) < 1e-7) {
					t.Fatal(stage, i, cost, want)
				}
			}
		}
		scores = append(scores, rows...)
		t.Log(stage, "replayed")
	}
	feltWrite(dir, "predictions", "Arm,Key,Held,Velocity,Fold,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual", scores)
	writeSearch(dir, "search", searches)
}

func writeSearch(dir, label string, searches []combinedSearch) {
	rows := make([]string, len(searches))
	for i, z := range searches {
		rows[i] = fmt.Sprintf("%d,%d,%g,%g,%g,%g,%g,%d,%d,%d\n", z.X.K.Key, z.X.K.Held, z.Before, z.After, z.Peak, z.StartRise, z.Rise, z.Scored, z.Screened, z.Accepted)
	}
	feltWrite(dir, label, "Key,Held,Before,After,Peak,StartRise,Rise,Scored,Screened,Accepted", rows)
}

// Use integer steps on the whole nominal range and quarter steps at
// nominal regulation below 32. Six other quiet gaps never entered the fit.
func TestCombinedTouch(t *testing.T) {
	combinedTouch(t, []string{"hammer", "combined", "joint"})
}

func TestCombinedContactTouch(t *testing.T) {
	combinedTouch(t, []string{"contact"})
}

func combinedTouch(t *testing.T, arms []string) {
	dir, r := launchState(t)
	for _, name := range arms {
		x := combinedSettings(dir, r, true)
		if name == "joint" || name == "contact" {
			x = combinedContacts(dir, r)
		}
		field := name
		if name == "contact" {
			field = "combined"
		}
		s := combinedBanks(dir, r, field, false)
		sweepReadout(t, dir, name, s, x)
	}
}

func sweepReadout(t *testing.T, dir, name string, s fieldState, x []feltSetting) {
	rows := make([]string, len(x))
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
		k := x[i].K
		p, n := feltPanel(s, s.Keys[i], x[i])
		b := p.prepare(n)
		defer b.close()
		rows[i] = b.sweepKey(name, p, n, k, x[i].S, coupling.WireLoss{})
	})
	feltWrite(dir, "touch-"+name, "Key,Held,Gap,Velocity,PitchBand,Wide,ReplayResidual", rows)
	t.Log(name, "swept")
}

type combinedReadout struct {
	name  string
	field fieldState
}

func scoreReadouts(r fieldState, d actionInput, x []feltSetting, views []combinedReadout, compare string) ([]string, []float64) {
	rows := make([]string, len(x)*3)
	train := make([]float64, len(rows))
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
		i, v := j/3, grandGrid[j%3]
		k := x[i].K
		tr := combinedMotion(r, i, x[i], v)
		ref := d.Data.Targets[k.Key][j%3]
		var out strings.Builder
		for _, a := range views {
			if strings.HasSuffix(a.name, "-omit") && v != k.Held {
				continue
			}
			y := a.field.Bodies[i].mix(k, tr.force, tr.impact)
			spectra := decaySpectra(y)
			m, attack, ring := distance(ref.Mono, spectra)
			power, _, _ := distance(ref.Power, spectra)
			var cents, decay float64
			score := .5 * (m + power)
			if v == k.Held {
				cents = math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch)
				decay = math.Abs(campaignDecay(y) - d.Held[i].Decay)
			} else if a.name == compare {
				train[j] = score * .5
			}
			fmt.Fprintf(&out, "%s,%d,%d,%d,%d,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g,%.16g\n", a.name, k.Key, k.Held, v, fieldOmit(k.Key), score, m, power, attack, ring, cents, decay, tr.audit.MaxResidual)
		}
		rows[j] = out.String()
	})

	return rows, train
}

func (b *feltBench) sweepKey(name string, p speedPanel, n int, k calibration, surface coupling.Surface, loss coupling.WireLoss) string {
	var out strings.Builder
	for g := range 9 {
		gap := combinedGap(g)
		end := 32
		if g == 4 {
			end = 127
		}
		for v := 1.; v <= float64(end); {
			speed := combinedSpeed(k, v, gap)
			f := b.mech.Forces(k, surface, speed, launchG, gap)
			if f == nil {
				panic("force horizon")
			}
			y := b.attack.render(f, 4800)
			pitch, wide := reactionH1(k, y, 1), kit.DB20(kit.RMS(y))
			var residual float64
			// Direct replay at both endpoints of the gap range, at all
			// three anchors and at the softest command at nominal travel.
			if (g == 0 || g == 8) && v == 1 || g == 4 && (v == 1 || v == 32 || v == 80 || v == 127) {
				h, z, a := loss.Impact(surface, p.keys, n, speed, launchG, gap, p.b.Modes, p.shape, 120, p.mass, true)
				residual = a.MaxResidual
				bank := p.banks[n]
				bank.Impact.apply(k, 127, h, z)
				direct := bank.mix(k, z, h)
				if !(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltStored == 0 && a.FeltLoss >= 0 && kit.Norm(kit.Sub(y, direct)) < 1e-8*kit.Norm(direct)) {
					panic(fmt.Sprintf("attack replay %s %d %d %d %g", name, k.Key, k.Held, g, v))
				}
			}
			fmt.Fprintf(&out, "%d,%d,%d,%g,%.12g,%.12g,%g\n", k.Key, k.Held, g, v, pitch, wide, residual)
			if g == 4 && v < 32 {
				v += .25
			} else {
				v++
			}
		}
	}
	return out.String()
}
