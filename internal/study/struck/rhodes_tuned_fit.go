package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	cma "github.com/CWBudde/go-cma-es"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type tunedParams struct {
	registerParams
	Exponent, PoleWidth, Focus, DecaySlope float64
}

const tunedDim = 20

// Start at the spring-tuned control. Maintain ordered hammer hardness by
// scaling positive differences. The four spring masses stay fixed.
func tunedDecode(base registerParams, x []float64) tunedParams {
	p := tunedParams{registerParams: base}
	p.Hardness[0] *= math.Exp2(x[0])
	for i := 1; i < 5; i++ {
		p.Hardness[i] = p.Hardness[i-1] + (base.Hardness[i]-base.Hardness[i-1])*math.Exp2(2*x[i])
	}
	p.Width *= math.Exp2(x[5])
	p.Strike += .07 * x[6]
	p.Exponent = 1.6 + .3*x[7]
	for i := range p.BarScale {
		p.BarScale[i] *= 1 + .05*x[8+i]
	}
	p.Mount *= math.Exp2(x[11])
	p.Loss *= math.Exp2(x[12])
	p.Clearance *= math.Exp2(x[13])
	p.GapSlope += .3 * x[14]
	p.Offset *= math.Exp2(x[15])
	p.PoleWidth = .5 * math.Abs(x[16])
	p.Focus = .8 * math.Abs(x[17])
	p.Decay *= math.Exp2(2 * x[18])
	p.DecaySlope = .75 + .5*x[19]
	return p
}

func (p tunedParams) voice(k, n int) (geometryContact, impactPatch, mountReadout, float64) {
	local, a := p.tuneFrame(k)
	hz := kit.PitchHz(k)
	sol := solveSpring(func(x float64) float64 {
		a.SpringPosition = x
		f := geometryFund(pilotModes(a, n, local.Strike))
		return 1200 * math.Log2(f.Hz/hz)
	})
	a.SpringPosition = sol.position
	v, m, q := pilotVoiceFrom(k, local, n, a)
	law := m.Models["both"]
	law.Exponent = p.Exponent
	m.Models["both"] = law
	orbit := &m.Tine.Base.Orbit
	field := orbit.Fields["both"]
	field.Width, field.Focus = p.PoleWidth, p.Focus
	orbit.Fields["both"] = field
	orbit.Fork.Damping = p.Decay * math.Pow(hz/110, p.DecaySlope)
	return v, m, q, sol.position
}

type decayScore struct {
	pilotScore
	Late, Position float64
}

func decayMetric(ref, y pilotFeatures) decayScore {
	r, z := ref, y
	r.Tail, z.Tail = ref.Tail[:114], y.Tail[:114]
	early := pilotMetric(r, z)
	r.Tail, z.Tail = ref.Tail[114:], y.Tail[114:]
	return decayScore{pilotScore: early, Late: pilotMetric(r, z).Tail}
}

type decayCost struct{ Early, Late, PitchMAE, Total float64 }

func tunedEvaluate(rows []pilotTarget, p tunedParams, n int, held, subset bool) (decayCost, []decayScore) {
	var keys [73][]decayScore
	ranks := etiTrain[2]
	kit.Parallel(73, 10, func(i int) {
		k := 28 + i
		if rhodesPanelHold(k) != held {
			return
		}
		v, m, q, pos := p.voice(k, n)
		analyze := panelAnalyzer(decayStarts...)
		for j, rank := range ranks {
			if subset && rank != 1 && rank != 21 && rank != 42 {
				continue
			}
			y, _ := v.renderMount(m, rank, decayLength, q, nil)
			s := decayMetric(rows[i*len(ranks)+j].Target, analyze(y))
			s.Key, s.Rank, s.Held, s.RawHz, s.Position = k, rank, held, v.baseHz, pos
			keys[i] = append(keys[i], s)
		}
	})
	var c decayCost
	var scores []decayScore
	for _, group := range keys {
		for _, s := range group {
			scores = append(scores, s)
			c.Early += s.Error
			c.Late += s.Late
			c.PitchMAE += math.Abs(rawCents(s.pilotScore))
		}
	}
	count := float64(len(scores))
	c.Early /= count
	c.Late /= count
	c.PitchMAE /= count
	c.Total = (3*c.Early+c.Late)/4 + .12*c.PitchMAE
	kit.Assert(!math.IsNaN(c.Total) && !math.IsInf(c.Total, 0), "invalid tuned score")
	return c, scores
}

func rhodesTunedFit(args []string) {
	kit.Args(args, 3, 3, "rhodes-tuned-fit DECAY.json REGISTER.json NEWDIR")
	rows := readPanelTargets(args[0], 228)
	var base registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &base))
	kit.Assert(base.Mount > 0 && base.Hardness[0] > 0 && base.SpringGrams[3] > 0, "invalid register parameters")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.MarshalIndent(v, "", "  ")), 0600))
	}
	seed := int64(7325)
	cfg := cma.NewDefaultConfig(tunedDim)
	cfg.Seed = &seed
	cfg.EnableParallel = false
	cfg.LowerBound, cfg.UpperBound = -1, 1
	cfg.BoundaryMethod = cma.BoundaryReflect
	cfg.InitialSigma = .22
	cfg.MaxIterations = 20
	control := tunedDecode(base, cfg.InitialMean)
	var winner tunedParams
	var history []decayCost
	best := decayCost{Total: math.Inf(1)}
	start := time.Now()
	cfg.ObjectiveFunc = func(x []float64) float64 {
		p := tunedDecode(base, x)
		c, _ := tunedEvaluate(rows, p, 12, false, true)
		if c.Total < best.Total {
			winner, best = p, c
		}
		history = append(history, c)
		if (len(history)-1)%(2*cfg.Lambda) == 0 {
			fmt.Println(len(history)-1, best, time.Since(start))
		}
		return c.Total
	}
	cfg.ObjectiveFunc(cfg.InitialMean)
	kit.Must(cma.Optimize(cfg))
	save("fit", winner)
	save("training", history)
	tunedCheck(rows, control, winner, save, root)
}

func tunedCheck(rows []pilotTarget, control, winner tunedParams, save func(string, any), root string) {
	type check struct {
		Held         bool
		Control, Fit decayCost
	}
	var checks []check
	data := [][]string{{"midi", "rank", "held", "old_position", "position", "old_cents", "cents", "old_error", "error", "old_attack", "attack", "old_body", "body", "old_tail", "tail", "old_late", "late", "check96_cents"}}
	var fine [73]float64
	for _, held := range []bool{false, true} {
		a, old := tunedEvaluate(rows, control, 48, held, false)
		b, next := tunedEvaluate(rows, winner, 48, held, false)
		checks = append(checks, check{held, a, b})
		fmt.Println("held", held, a, b)
		for i, s := range next {
			o := old[i]
			kit.Assert(s.Key == o.Key && s.Rank == o.Rank, "misaligned decay scores")
			if s.Rank == 1 {
				local, f := winner.tuneFrame(s.Key)
				f.SpringPosition = s.Position
				fine[s.Key-28] = 1200 * math.Log2(geometryFund(pilotModes(f, 96, local.Strike)).Hz/kit.PitchHz(s.Key))
			}
			row := []string{fmt.Sprint(s.Key), fmt.Sprint(s.Rank), fmt.Sprint(held)}
			for _, x := range []float64{o.Position, s.Position, rawCents(o.pilotScore), rawCents(s.pilotScore), o.Error, s.Error, o.Attack, s.Attack, o.Body, s.Body, o.Tail, s.Tail, o.Late, s.Late, fine[s.Key-28]} {
				row = append(row, fmt.Sprintf("%.9f", x))
			}
			data = append(data, row)
		}
	}
	save("summary", checks)
	writeGapCSV(filepath.Join(root, "comparison.csv"), data)
}
