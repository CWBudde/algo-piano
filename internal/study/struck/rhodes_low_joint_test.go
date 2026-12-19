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

func TestJointSearch(t *testing.T) {
	target := jointLog{.25, -.375, .5, -1}
	for _, n := range []int{2, 4} {
		cost := func(x jointLog) float64 {
			var sum float64
			for i, v := range x {
				sum += math.Pow(v-target[i], 2)
			}
			return sum
		}
		got := jointSearch(jointLog{}, n, cost)
		for i, v := range got {
			want := target[i]
			if i >= n {
				want = 0
			}
			if math.Abs(v-want) > .02 {
				t.Errorf("%d parameters, index %d got %g want %g", n, i, v, want)
			}
		}
	}
}

// Log2 scale factors for linear tine loss, quadratic coefficient,
// launch speed and effective hammer mass. Keep the two rates independent.
type jointLog [4]float64

func (x jointLog) apply(s lowStrike) lowStrike {
	s.Loss.Tine110 *= math.Exp2(x[0])
	s.Loss.Energy *= math.Exp2(x[1] - x[0])
	return s
}

func jointSearch(x jointLog, n int, cost func(jointLog) float64) jointLog {
	bounds := jointLog{2, 3, 1, 1}
	best := cost(x)
	for step := 1.; step >= 1./64; step /= 2 {
		for range 4 {
			prev := x
			for i := range n {
				center := x
				for _, sign := range []float64{-1, 1} {
					y := center
					y[i] += sign * step
					if math.Abs(y[i]) > bounds[i] {
						continue
					}
					if v := cost(y); v < best {
						best, x = v, y
					}
				}
			}
			if x == prev {
				break
			}
		}
	}
	return x
}

type jointRow struct {
	s      lowStrike
	target identDecay
}

func (x jointLog) motion(s lowStrike) func(float64) float64 {
	return preparedMotion(transferStrike(x.apply(s), math.Exp2(x[2]), math.Exp2(x[3])))
}

func preparedMotion(s lowStrike) func(float64) float64 {
	tr, o := lowMechanical(s, 0)
	kit.Assert(tr.Handoff.TimeMS < 100, "contact failed to separate")
	scale := s.Voice.v.primary[0] / (.5 * forkParticipation(0, .18) * o.Fork.Gap)
	return func(sec float64) float64 { return math.Log(scale * math.Sqrt(phaseEnergy(tr.Handoff, 1, sec))) }
}

// Separate opening excursion and subsequent relative loss. The latter
// cancels any constant multiplicative displacement calibration error.
func lowJointCost(train []jointRow) func(jointLog) float64 {
	scores := map[jointLog]float64{}
	return func(x jointLog) float64 {
		if score, ok := scores[x]; ok {
			return score
		}
		errors := make([]float64, len(train))
		kit.Parallel(len(train), 6, func(i int) {
			a := train[i]
			logA := x.motion(a.s)
			start := logA(.3)
			errors[i] = math.Pow(start-a.target.logStart, 2)
			for j := 1; j < identEarly; j++ {
				t := .3 + .2*float64(j)
				errors[i] += math.Pow(logA(t)-start+a.target.loss*(t-.3), 2) / (identEarly - 1)
			}
		})
		score := math.Sqrt(kit.Sum(errors) / float64(len(train)))
		kit.Assert(!math.IsNaN(score) && !math.IsInf(score, 0), "invalid motion")
		scores[x] = score
		return score
	}
}

func TestLowJointMotion(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	root := filepath.Join(parent, "joint-motion")
	panel, takes, g, train := jointPanel(t, parent)
	cost := lowJointCost(train)
	base := jointLog{}
	damp := jointSearch(base, 2, cost)
	fmt.Println("baseline", cost(base), "damping", damp, cost(damp))
	fit := jointSearch(damp, 4, cost)
	fmt.Println("joint", fit, cost(fit))
	params := [][]string{strings.Fields("method linear quadratic speed mass cost")}
	rows := [][]string{strings.Fields("key rank split method amp loss harmonic broadband attack late")}
	for _, m := range []struct {
		name string
		x    jointLog
	}{{"physical", base}, {"damping", damp}, {"joint", fit}} {
		x := m.x
		speed, mass := math.Exp2(x[2]), math.Exp2(x[3])
		params = append(params, []string{m.name, fmt.Sprint(math.Exp2(x[0])), fmt.Sprint(math.Exp2(x[1])), fmt.Sprint(speed), fmt.Sprint(mass), fmt.Sprint(cost(x))})
		batch := jointScores(panel, takes, g, m.name, func(s lowStrike) lowStrike { return transferStrike(x.apply(s), speed, mass) })
		rows = append(rows, batch...)
		fmt.Println("scored", m.name)
	}
	kit.Check(os.Mkdir(root, 0700))
	writeGapCSV(filepath.Join(root, "parameters.csv"), params)
	writeGapCSV(filepath.Join(root, "scores.csv"), rows)
}

func jointPanel(t *testing.T, parent string) ([]lowStrike, []identTake, *identLibrary, []jointRow) {
	t.Helper()
	p, law := circuitParams(parent)
	g := identBuild(identField{1, p.Offset})
	takes, panel := identPanel(parent), lowPanel()
	var train []jointRow
	var u stagedVoice
	for i, a := range takes {
		s := &panel[i]
		if i == 0 || panel[i-1].Key != s.Key {
			u.v, u.m, u.q, _ = p.voice(s.Key, 48)
		}
		s.Voice, s.Loss = u, law
		if s.Key != a.key || s.Rank != a.rank {
			t.Fatal("panel mismatch")
		}
		if identTraining(a) {
			d, _ := g.infer(a.frames)
			train = append(train, jointRow{*s, d})
		}
	}
	if len(train) != 144 {
		t.Fatal(len(train))
	}
	return panel, takes, g, train
}

func jointScores(panel []lowStrike, takes []identTake, g *identLibrary, name string, prepare func(lowStrike) lowStrike) [][]string {
	batch := make([][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s, a := panel[i], takes[i]
		b := prepare(s)
		logA := preparedMotion(b)
		var sum float64
		for j, f := range a.frames {
			v := logA(f.sec)
			if name == "physical" {
				kit.Assert(math.Abs(v-math.Log(f.physical)) < 1e-8, "baseline mismatch")
			}
			if j >= identEarly {
				sum += identDiff(g.full[identIndex(v)], f.spectrum, 12)
			}
		}
		harmonic := math.NaN()
		if n := len(a.frames) - identEarly; n > 0 {
			harmonic = 100 * math.Sqrt(sum/float64(n))
		}
		v := b.Voice
		y, _ := v.v.renderLoss(v.m, b.Rank, decayLength, v.q, nil, &b.Loss)
		analyze := panelAnalyzer(decayStarts...)
		score := decayMetric(analyze(kit.ReadF32(s.path())), analyze(y))
		r := phaseRow(s.Key, s.Rank, s.Split, math.Exp(logA(.3)), (logA(.3)-logA(2.1))/1.8, harmonic, stageSpectral(score), score.Attack, score.Late)
		batch[i] = append(append(r[:3:3], name), r[3:]...)
	})
	return batch
}
