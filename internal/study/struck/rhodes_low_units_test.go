package struck

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestSharedUnits(t *testing.T) {
	for _, hz := range []float64{41, 110, 990} {
		for _, tip := range []float64{30, -60} {
			ref := sharedUnits{hammerKG: .00012, widthM: .00003}
			ratio, gap := ref.solver(tip, hz)
			scale := turn * hz / (.5 * forkParticipation(0, .18))
			if math.Abs(ratio/(tip*tip)-ref.hammerKG) > 1e-14 || math.Abs(gap/scale-ref.widthM) > 1e-14 {
				t.Fatal(hz, tip, ratio, gap)
			}
		}
	}
}
func TestTineLossRates(t *testing.T) {
	law := modeLoss{Tine110: .1, Slope: .8, Energy: 5, Bar: .6}
	d := tineDissipation{viscous: .15, structural110: .1}
	m := geometryMode{assemblyMode: assemblyMode{strain: modeStrain{Tine: .8, Bar: .2}}, TineFraction: .9}
	for _, hz := range []float64{55, 110, 220} {
		w := turn * hz
		_, b := law.rates(w, m.strain)
		got, extra := d.rates(law, m, w)
		want := .15*.9 + .1*.8*hz/110 + .6*.2
		if math.Abs(got-want) > 1e-12 || extra != b {
			t.Fatal(hz, got, want, extra, b)
		}
	}
}

// One solver speed unit represents 1 m/s by convention. The solver
// normalizes forces to the effective tip mass and reports scaled motion.
type sharedUnits struct{ hammerKG, widthM float64 }

func (u sharedUnits) solver(tip, hz float64) (float64, float64) {
	return u.hammerKG * tip * tip, u.widthM * turn * hz / (.5 * forkParticipation(0, .18))
}

func (u sharedUnits) apply(s lowStrike) lowStrike {
	v := &s.Voice.v
	f := &s.Voice.m.Tine.Base.Orbit.Fork
	ratio, gap := u.solver(v.modes[0].Tip, f.at(s.Rank).Hz)
	if u.hammerKG > 0 {
		v.hammerMass = ratio
	}
	if u.widthM > 0 {
		f.Gap = gap
	}
	return s
}

// Fit only within-strike log differences. An opening amplitude mismatch
// cannot be reduced directly by changing the fitted damping.
func unitLoss(train []jointRow, u sharedUnits, d *tineDissipation) float64 {
	errors := make([]float64, len(train))
	kit.Parallel(len(train), 6, func(i int) {
		a := train[i]
		s := u.apply(a.s)
		s.Voice.v.dissipation = d
		logA := preparedMotion(s)
		start := logA(.3)
		for j := 1; j < identEarly; j++ {
			dt := .2 * float64(j)
			e := logA(.3+dt) - start + a.target.loss*dt
			errors[i] += e * e / (identEarly - 1)
		}
	})
	return math.Sqrt(kit.Sum(errors) / float64(len(train)))
}

func fitUnitLoss(train []jointRow, u sharedUnits) tineDissipation {
	best := tineDissipation{}
	minErr := math.Inf(1)
	for step := .1; step >= .00039; step /= 4 {
		center := best
		for i := -4; i <= 4; i++ {
			for j := -4; j <= 4; j++ {
				d := tineDissipation{center.viscous + float64(i)*step, center.structural110 + float64(j)*step}
				if d.viscous < 0 || d.structural110 < 0 || d.viscous > .4 || d.structural110 > .4 {
					continue
				}
				if e := unitLoss(train, u, &d); e < minErr {
					best, minErr = d, e
				}
			}
		}
	}
	return best
}

func TestLowUnits(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	root := filepath.Join(parent, "shared-units")
	panel, takes, g, train := jointPanel(t, parent)
	p, _ := circuitParams(parent)
	v, m, _, _ := p.voice(45, 48)
	tip := v.modes[0].Tip
	ref := sharedUnits{.25 / (tip * tip), .5 * forkParticipation(0, .18) * m.Tine.Base.Orbit.Fork.Gap / (turn * 110)}
	d := fitUnitLoss(train, ref)
	t.Logf("A2 reference %+v fitted damping %+v", ref, d)
	rows := [][]string{strings.Fields("key rank split method amp loss harmonic broadband attack late")}
	params := [][]string{strings.Fields("method hammer_kg width_m viscous structural110 train_error")}
	for _, a := range []struct {
		name string
		u    sharedUnits
		loss *tineDissipation
	}{
		{"physical", sharedUnits{}, nil},
		{"mass", sharedUnits{hammerKG: ref.hammerKG}, nil},
		{"distance", sharedUnits{widthM: ref.widthM}, nil},
		{"shared", ref, nil},
		{"dissipation", ref, &d},
	} {
		batch := jointScores(panel, takes, g, a.name, func(s lowStrike) lowStrike {
			b := a.u.apply(s)
			b.Voice.v.dissipation = a.loss
			return b
		})
		rows = append(rows, batch...)
		visc, structural := "", ""
		if a.loss != nil {
			visc, structural = fmt.Sprint(a.loss.viscous), fmt.Sprint(a.loss.structural110)
		}
		score := unitLoss(train, a.u, a.loss)
		params = append(params, []string{a.name, fmt.Sprint(a.u.hammerKG), fmt.Sprint(a.u.widthM), visc, structural, fmt.Sprint(score)})
		t.Log(a.name, score)
	}
	kit.Check(os.Mkdir(root, 0700))
	writeGapCSV(filepath.Join(root, "parameters.csv"), params)
	writeGapCSV(filepath.Join(root, "scores.csv"), rows)
}

// Read-only report. Verify the matched panel and invariants before
// comparing each intervention with the corresponding baseline strike.
func TestLowUnitsReport(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	rows := lowReadCSV(filepath.Join(parent, "shared-units"), "scores.csv")
	panel := lowPanel()
	n := len(panel)
	if len(rows) != 5*n {
		t.Fatal(len(rows))
	}
	for i, r := range rows {
		j := i % n
		s := panel[j]
		if int(lowFloat(r[0])) != s.Key || int(lowFloat(r[1])) != s.Rank || r[2] != s.Split || r[3] != rows[i-j][3] {
			t.Fatal("panel mismatch", i)
		}
		if i >= 2*n && i < 4*n && math.Abs(lowFloat(r[5])-lowFloat(rows[i-2*n][5])) > 1e-8 {
			t.Fatal("distance changed mechanical loss", i)
		}
		if s.Key == 45 && i < 4*n && r[7] != rows[j][7] {
			t.Fatal("A2 anchor mismatch", i)
		}
		if !kit.Finite([]float64{lowFloat(r[7]), lowFloat(r[8]), lowFloat(r[9])}) {
			t.Fatal("invalid render", i)
		}
	}
	for _, g := range []struct {
		name                     string
		lo, hi, minRank, maxRank int
	}{
		{"hard", 28, 51, 30, 42}, {"both", 28, 51, 30, 42}, {"low", 28, 39, 30, 42}, {"loud", 28, 39, 39, 42}, {"next", 40, 51, 30, 42}, {"soft", 28, 51, 6, 24}, {"upper", 52, 100, 30, 42}, {"quiet", 52, 100, 6, 24},
	} {
		for i := 0; i < len(rows); i += n {
			var stats [4][]float64
			wins := 0
			for j, s := range panel {
				if s.Split == "train" || s.Key < g.lo || s.Key > g.hi || s.Rank < g.minRank || s.Rank > g.maxRank || g.name == "both" && s.Split != "both" {
					continue
				}
				r := rows[i+j]
				for k := range stats {
					if x := lowFloat(r[6+k]); !math.IsNaN(x) {
						stats[k] = append(stats[k], x)
					}
				}
				if lowFloat(r[7]) < lowFloat(rows[j][7]) {
					wins++
				}
			}
			t.Logf("%s %s shape %.2f broadband %.2f attack %.2f late %.2f broadband wins %d/%d", g.name, rows[i][3], kit.Median(stats[0]), kit.Median(stats[1]), kit.Median(stats[2]), kit.Median(stats[3]), wins, len(stats[1]))
		}
	}
}
