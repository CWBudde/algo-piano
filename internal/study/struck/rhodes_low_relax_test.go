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

type relaxTrial struct {
	factor float64
	law    relaxTip
}

func (x relaxTrial) apply(s lowStrike, p tunedParams, mass float64) lowStrike {
	s = contactSetting{x.factor, 1.5, 0}.trial(s, p, mass).apply(s)
	s.Voice.v.relax = &x.law
	return s
}

func TestLowRelaxFit(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(parent)
	var train []lowStrike
	var ref []pilotFeatures
	var energy []float64
	analyze := panelAnalyzer()
	for _, s := range panel {
		if s.Split == "train" && s.Rank >= 30 {
			train = append(train, s)
			ref = append(ref, analyze(kit.ReadF32(s.path())))
			tr, _ := lowMechanical(s, 0)
			energy = append(energy, kit.Sum(tr.Handoff.Modes))
		}
	}
	if len(train) != 144 {
		t.Fatal(len(train))
	}
	var trials []relaxTrial
	for _, factor := range []float64{.25, .354, .5, .707, 1, 1.414} {
		for _, ratio := range []float64{.25, .5, .75, .9} {
			for _, ms := range []float64{.1, .3, 1, 3, 10} {
				trials = append(trials, relaxTrial{factor, relaxTip{ratio, ms * .001}})
			}
		}
	}
	batch := make([][]string, len(trials))
	kit.Parallel(len(trials), 6, func(i int) {
		x := trials[i]
		analyze := panelAnalyzer()
		var low, next []float64
		var score, maxOut float64
		for j, s := range train {
			b := x.apply(s, p, mass)
			tr, o := lowMechanical(b, 14400+4096)
			e := kit.Sum(tr.Handoff.Modes)
			maxOut = max(maxOut, e+tr.Handoff.Hammer)
			if s.Key < 40 {
				low = append(low, e/energy[j])
			} else {
				next = append(next, e/energy[j])
			}
			field := o.Fields["both"]
			field.pickup(tr.x, tr.x, tr.z, o.Fork.Gap, 4)
			score += pilotMetric(ref[j], analyze(tr.x)).Attack / float64(len(train))
		}
		batch[i] = []string{fmt.Sprint(x.factor), fmt.Sprint(x.law.ratio), fmt.Sprint(x.law.tau), fmt.Sprint(score), fmt.Sprint(kit.Median(low)), fmt.Sprint(kit.Median(next)), fmt.Sprint(maxOut)}
	})
	rows := [][]string{strings.Fields("instantaneous relaxed_ratio tau_s attack low_transfer_ratio next_transfer_ratio max_recovered")}
	writeGapCSV(filepath.Join(parent, "relax-fit.csv"), append(rows, batch...))
	t.Log("selected", relaxBest(parent))
}
func relaxBest(parent string) relaxTrial {
	best := math.Inf(1)
	var x relaxTrial
	for _, r := range lowReadCSV(parent, "relax-fit.csv") {
		a, b := lowFloat(r[4]), lowFloat(r[5])
		if min(a, b) < .5 || max(a, b) > 2 || lowFloat(r[6]) > 1 {
			continue
		}
		if cost := lowFloat(r[3]); cost < best {
			best = cost
			x = relaxTrial{lowFloat(r[0]), relaxTip{lowFloat(r[1]), lowFloat(r[2])}}
		}
	}
	kit.Assert(x.factor > 0, "no passive trial within transfer limits")
	return x
}

func relaxPrepare(name string, x relaxTrial, p tunedParams, mass float64) func(lowStrike) lowStrike {
	return func(s lowStrike) lowStrike {
		switch name {
		case "physical":
			return s
		case "elastic":
			b := x
			b.law.ratio = 1
			return b.apply(s, p, mass)
		case "relax":
			return x.apply(s, p, mass)
		}
		panic(name)
	}
}
func TestLowRelaxPanel(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	x := relaxBest(parent)
	panel, p, mass := contactPanel(parent)
	takes := identPanel(parent)
	g := identBuild(identField{1, p.Offset})
	rows := [][]string{strings.Fields("key rank split method amp loss harmonic broadband attack late")}
	audit := [][]string{strings.Fields("key rank split method duration_ms depth_um peak_N launch_uJ rebound_ratio hammer fundamental higher_tine other modal_loss contact_loss fine_contact_loss duration_delta_ms modes_delta")}
	for _, name := range []string{"physical", "elastic", "relax"} {
		prepare := relaxPrepare(name, x, p, mass)
		batch := make([][]string, len(panel))
		kit.Parallel(len(panel), 6, func(i int) {
			s := prepare(panel[i])
			a, b := auditContact(s, 4), auditContact(s, 16)
			kit.Assert(a[4] < 0 && a[10] > -1e-4 && b[10] > -1e-5, "energy or rebound failure")
			if name == "elastic" {
				kit.Assert(math.Abs(b[10]) < 1e-5, "elastic drift")
			}
			if name == "relax" {
				kit.Assert(b[10] > 0, "nonpositive dissipation")
			}
			values := append(a[:11:11], b[10], math.Abs(a[0]-b[0]), math.Abs(kit.Sum(a[6:9])-kit.Sum(b[6:9])))
			r := phaseRow(s.Key, s.Rank, s.Split, values...)
			batch[i] = append(append(r[:3:3], name), r[3:]...)
		})
		audit = append(audit, batch...)
		rows = append(rows, jointScores(panel, takes, g, name, prepare)...)
		t.Log(name)
	}
	writeGapCSV(filepath.Join(parent, "relax-scores.csv"), rows)
	writeGapCSV(filepath.Join(parent, "relax-audit.csv"), audit)
}

func TestLowRelaxReport(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	rows := lowReadCSV(parent, "relax-scores.csv")
	audit := lowReadCSV(parent, "relax-audit.csv")
	panel := lowPanel()
	n := len(panel)
	if len(rows) != 3*n || len(audit) != len(rows) {
		t.Fatal("panel size")
	}
	for i, r := range rows {
		s := panel[i%n]
		if strings.Join(r[:4], ",") != strings.Join(audit[i][:4], ",") || r[3] != []string{"physical", "elastic", "relax"}[i/n] || int(lowFloat(r[0])) != s.Key || int(lowFloat(r[1])) != s.Rank || r[2] != s.Split {
			t.Fatal("unpaired", i)
		}
	}
	for _, g := range []struct {
		name                     string
		lo, hi, minRank, maxRank int
	}{
		{"hard", 28, 51, 30, 42}, {"both", 28, 51, 30, 42}, {"low", 28, 39, 30, 42}, {"loud", 28, 39, 39, 42}, {"next", 40, 51, 30, 42}, {"soft", 28, 51, 6, 24}, {"upper", 52, 100, 30, 42}, {"quiet", 52, 100, 6, 24},
	} {
		for j := 0; j < len(rows); j += n {
			var broad, attack, late []float64
			var wins, elastic int
			for i, s := range panel {
				if s.Split == "train" || s.Key < g.lo || s.Key > g.hi || s.Rank < g.minRank || s.Rank > g.maxRank || g.name == "both" && s.Split != "both" {
					continue
				}
				r := rows[i+j]
				b := lowFloat(r[7])
				if b < lowFloat(rows[i][7]) {
					wins++
				}
				if b < lowFloat(rows[i+n][7]) {
					elastic++
				}
				broad = append(broad, b)
				attack = append(attack, lowFloat(r[8]))
				late = append(late, lowFloat(r[9]))
			}
			t.Logf("%s %s n=%d broadband %.2f attack %.2f late %.2f wins vs original %d vs elastic %d", g.name, rows[j][3], len(broad), kit.Median(broad), kit.Median(attack), kit.Median(late), wins, elastic)
		}
	}
	for _, rank := range []int{6, 18, 30, 36, 42} {
		var duration, depth, rebound, loss []float64
		for i, s := range panel {
			if s.Key > 51 || s.Rank != rank {
				continue
			}
			a := audit[2*n+i]
			duration = append(duration, lowFloat(a[4]))
			depth = append(depth, lowFloat(a[5]))
			rebound = append(rebound, -lowFloat(a[8]))
			loss = append(loss, lowFloat(a[14]))
		}
		t.Logf("rank %d duration %.3f ms depth %.1f um rebound %.3f contact loss %.2f%%", rank, kit.Median(duration), kit.Median(depth), kit.Median(rebound), 100*kit.Median(loss))
	}
}
