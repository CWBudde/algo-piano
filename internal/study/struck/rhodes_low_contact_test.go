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

// Preserve the existing five hammer zones. The shared force is specified
// in newtons at impactReference under the U=1 m/s convention.
type contactTrial struct {
	hammerKG, referenceN, exponent, loss float64
}

func (c contactTrial) apply(s lowStrike) lowStrike {
	s = sharedUnits{hammerKG: c.hammerKG}.apply(s)
	m := &s.Voice.m
	f := &m.Tine.Base.Orbit.Fork
	if c.referenceN > 0 {
		tip := s.Voice.v.modes[0].Tip
		f.Hardness = c.referenceN * tip * tip / (.25 * 5.5e7 * math.Pow(impactReference, 1.5))
	}
	law := m.Models["both"]
	law.Exponent = c.exponent
	m.Models = map[string]impactLaw{"both": law}
	p := m.Tine.Base.Models["both"]
	p.TipLoss = c.loss
	m.Tine.Base.Models = map[string]resonatorParams{"both": p}
	return s
}

func contactPanel(parent string) ([]lowStrike, tunedParams, float64) {
	return contactStrikes(parent, lowPanel())
}

func contactStrikes(parent string, panel []lowStrike) ([]lowStrike, tunedParams, float64) {
	p, law := circuitParams(parent)
	var u stagedVoice
	var mass float64
	for i, s := range panel {
		if i == 0 || panel[i-1].Key != s.Key {
			u.v, u.m, u.q, _ = p.voice(s.Key, 48)
		}
		panel[i].Voice, panel[i].Loss = u, law
		if s.Key == 45 {
			mass = 1 / math.Pow(u.v.modes[0].Tip, 2)
		}
	}
	return panel, p, mass
}

type contactSetting struct{ factor, exponent, loss float64 }

func (x contactSetting) trial(s lowStrike, p tunedParams, mass float64) contactTrial {
	zone, _, _ := registerZones(s.Key)
	force := mass * .25 * 5.5e7 * p.Hardness[zone] * math.Pow(impactReference, 1.5)
	return contactTrial{.25 * mass, force * x.factor, x.exponent, x.loss}
}

func TestLowContactFit(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(parent)
	var train []lowStrike
	var ref []pilotFeatures
	analyze := panelAnalyzer()
	for _, s := range panel {
		if s.Split == "train" && s.Rank >= 30 {
			train = append(train, s)
			ref = append(ref, analyze(kit.ReadF32(s.path())))
		}
	}
	if len(train) != 144 {
		t.Fatal(len(train))
	}
	var trials []contactSetting
	for _, factor := range []float64{.5, math.Sqrt(.5), 1, math.Sqrt2, 2} {
		for _, exponent := range []float64{1.25, 1.5, 1.6, 1.75, 2} {
			for _, loss := range []float64{0, .1, .2, .4, .8} {
				trials = append(trials, contactSetting{factor, exponent, loss})
			}
		}
	}
	scores := make([]float64, len(trials))
	kit.Parallel(len(trials), 6, func(i int) {
		analyze := panelAnalyzer()
		for j, s := range train {
			b := trials[i].trial(s, p, mass).apply(s)
			v := b.Voice
			y, _ := v.v.renderLoss(v.m, b.Rank, 14400+4096, v.q, nil, &b.Loss)
			scores[i] += pilotMetric(ref[j], analyze(y)).Attack / float64(len(train))
		}
	})
	rows := [][]string{strings.Fields("force_factor exponent loss mean_attack")}
	best := 0
	for i, x := range trials {
		if scores[i] < scores[best] {
			best = i
		}
		if !kit.Finite(scores[i : i+1]) {
			t.Fatal(x)
		}
		rows = append(rows, []string{fmt.Sprint(x.factor), fmt.Sprint(x.exponent), fmt.Sprint(x.loss), fmt.Sprint(scores[i])})
	}
	t.Log("best", trials[best], scores[best])
	writeGapCSV(filepath.Join(parent, "contact-training.csv"), rows)
}

func contactBest(parent string) contactSetting {
	var best contactSetting
	cost := math.Inf(1)
	for _, r := range lowReadCSV(parent, "contact-training.csv") {
		if x := lowFloat(r[3]); x < cost {
			best = contactSetting{lowFloat(r[0]), lowFloat(r[1]), lowFloat(r[2])}
			cost = x
		}
	}
	kit.Assert(best.factor > 0, "missing training scores")
	return best
}

var contactCases = strings.Fields("physical mass normalized zoned fitted")

func contactPrepare(name string, p tunedParams, mass float64, best contactSetting) func(lowStrike) lowStrike {
	return func(s lowStrike) lowStrike {
		switch name {
		case "physical":
			return s
		case "mass":
			return sharedUnits{hammerKG: .25 * mass}.apply(s)
		case "normalized", "zoned":
			x := contactSetting{1, 1.6, .2}
			if name == "normalized" {
				x.factor = math.Sqrt(kit.PitchHz(s.Key) / 110)
			}
			return x.trial(s, p, mass).apply(s)
		case "fitted":
			return best.trial(s, p, mass).apply(s)
		}
		panic(name)
	}
}

func TestLowContactScores(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	panel, p, mass := contactPanel(parent)
	best := contactBest(parent)
	takes := identPanel(parent)
	g := identBuild(identField{1, p.Offset})
	rows := [][]string{strings.Fields("key rank split method amp loss harmonic broadband attack late")}
	for _, name := range contactCases {
		rows = append(rows, jointScores(panel, takes, g, name, contactPrepare(name, p, mass, best))...)
		t.Log(name)
	}
	writeGapCSV(filepath.Join(parent, "contact-scores.csv"), rows)
}

func TestLowContactReport(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	rows := lowReadCSV(parent, "contact-scores.csv")
	audit := lowReadCSV(parent, "contact-audit.csv")
	panel := lowPanel()
	n := len(panel)
	if len(rows) != n*len(contactCases) || len(audit) != len(rows) {
		t.Fatal("incomplete panel")
	}
	var maxima [6]float64
	for i, r := range rows {
		s := panel[i%n]
		a := audit[i]
		if strings.Join(r[:4], ",") != strings.Join(a[:4], ",") || r[3] != contactCases[i/n] || int(lowFloat(r[0])) != s.Key || int(lowFloat(r[1])) != s.Rank || r[2] != s.Split {
			t.Fatal("unpaired", i)
		}
		for j := range maxima {
			maxima[j] = max(maxima[j], math.Abs(lowFloat(a[19+j])))
		}
	}
	t.Log("max state error, duration and energy deltas, fine residual", maxima)
	for _, g := range []struct {
		name                     string
		lo, hi, minRank, maxRank int
	}{
		{"hard", 28, 51, 30, 42}, {"both", 28, 51, 30, 42}, {"low", 28, 39, 30, 42}, {"loud", 28, 39, 39, 42}, {"next", 40, 51, 30, 42}, {"soft", 28, 51, 6, 24}, {"upper", 52, 100, 30, 42}, {"quiet", 52, 100, 6, 24},
	} {
		for idx, name := range contactCases {
			var broad, attack, late, duration, higher, hammer, loss []float64
			var wins, attacks int
			byKey := map[int][]float64{}
			for i, s := range panel {
				if s.Split == "train" || s.Key < g.lo || s.Key > g.hi || s.Rank < g.minRank || s.Rank > g.maxRank || g.name == "both" && s.Split != "both" {
					continue
				}
				r, a := rows[idx*n+i], audit[idx*n+i]
				delta := lowFloat(r[7]) - lowFloat(rows[i][7])
				byKey[s.Key] = append(byKey[s.Key], delta)
				if delta < 0 {
					wins++
				}
				if lowFloat(r[8]) < lowFloat(rows[i][8]) {
					attacks++
				}
				broad = append(broad, lowFloat(r[7]))
				attack = append(attack, lowFloat(r[8]))
				late = append(late, lowFloat(r[9]))
				duration = append(duration, lowFloat(a[4]))
				hammer = append(hammer, lowFloat(a[9]))
				higher = append(higher, lowFloat(a[11]))
				loss = append(loss, lowFloat(a[14]))
			}
			keys := 0
			for _, d := range byKey {
				if kit.Median(d) < 0 {
					keys++
				}
			}
			t.Logf("%s %s broadband %.2f (%d/%d, keys %d/%d) attack %.2f (%d) late %.2f duration %.3f hammer %.4f higher %.4f loss %.5f", g.name, name, kit.Median(broad), wins, len(broad), keys, len(byKey), kit.Median(attack), attacks, kit.Median(late), kit.Median(duration), kit.Median(hammer), kit.Median(higher), kit.Median(loss))
		}
	}
}
