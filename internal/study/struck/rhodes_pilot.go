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

type pilotParams struct {
	SpringGrams, SpringLocation, Mount, Loss                    float64
	Hardness, Width, Strike, Clearance, GapSlope, Offset, Decay float64
}

func pilotParameters(x []float64) pilotParams {
	return pilotParams{
		.17 * math.Exp2(x[0]), .88 + .08*x[1], 300000 * math.Pow(3, x[2]), .16 * math.Exp2(x[3]),
		1.4 * math.Exp2(2*x[4]), .08 + .07*x[5], .27 + .09*x[6], .55 * math.Exp2(x[7]), .55 + .45*x[8], .5 + .45*x[9], .25 * math.Exp2(x[10]),
	}
}

// Nominal geometry only. Interpolate the exposed length geometrically
// between E1, A2 and E7. The bar is an approximate working length.
// US3644656A: delayed twist and slot on 1–25, early twist on 26–53,
// narrower flat stock on 54–73.
func nominalTine(k int) float64 {
	t := .1564 * math.Pow(.0992/.1564, float64(k-28)/17)
	if k > 45 {
		t = .0992 * math.Pow(.0226/.0992, float64(k-45)/55)
	}
	return t
}

func pilotDimensions(k int) forkDimensions {
	t := nominalTine(k)
	d := forkDimensions{t, 1.53 * t}
	if exact, ok := bassDimensions[k]; ok {
		d = exact
	}
	return d
}
func pilotAssembly(k int, p pilotParams) forkAssembly {
	return pilotFrame(k, p, pilotDimensions(k))
}
func pilotFrame(k int, p pilotParams, d forkDimensions) forkAssembly {
	a := d.assembly(false)
	a.SpringMass = p.SpringGrams * .001 * d.Tine / .1564
	a.SpringPosition = p.SpringLocation
	a.Rotation *= p.Mount / a.Translation
	a.Translation = p.Mount
	if k >= 53 {
		const h = .125 * rhodesInch
		w := .490 * rhodesInch
		if k >= 81 {
			w = .437 * rhodesInch
		}
		a.BarSection = func(u float64) (float64, float64) {
			weak, strong := w*h*h*h/12, h*w*w*w/12
			theta := 0.
			if k < 81 {
				theta = math.Pi / 2 * min(1., u*d.Bar/(.5*rhodesInch))
			}
			s, c := math.Sincos(theta)
			return rhodesYoung / (c*c/weak + s*s/strong), rhodesDensity * w * h
		}
	}
	return a
}

func pilotVoice(k int, p pilotParams, elements int) (geometryContact, impactPatch, mountReadout) {
	return pilotVoiceFrom(k, p, elements, pilotAssembly(k, p))
}
func pilotVoiceFrom(k int, p pilotParams, elements int, a forkAssembly) (geometryContact, impactPatch, mountReadout) {
	modes := pilotModes(a, elements, p.Strike)
	v := geometryBasis{Vertical: modes}.contact(0, p.Strike)
	strain := make([]float64, len(v.modes))
	for j, m := range v.modes {
		u := m.Root + a.SupportOffset*m.Slope
		strain[j] = (a.Translation*u*u + a.Rotation*m.Slope*m.Slope) / math.Pow(2*math.Pi*m.Hz, 2)
	}
	hz := kit.PitchHz(k)
	ratio := hz / 110
	// Rank controls a common log-speed ramp, independent of recording gain.
	fork := forkPatch{Position: p.Strike, Gap: p.Clearance * math.Pow(ratio, p.GapSlope), Damping: p.Decay * math.Pow(ratio, .75), Hardness: p.Hardness * math.Sqrt(ratio),
		Anchors: []forkAnchor{{1, hz, .01}, {42, hz, 1}}}
	model := impactPatch{Models: map[string]impactLaw{"both": {1, 1.6, p.Width}}}
	model.Tine.Base = resonatorPatch{Orbit: orbitPatch{Fork: fork, Fields: map[string]orbitField{"both": {Gap: 1, Offset: p.Offset}}}, Slopes: []float64{0, 0}, Models: map[string]resonatorParams{"both": {BarLoss: 2, TipLoss: .2}}}
	return v, model, mountReadout{strain, p.Loss, false}
}

type pilotScore struct {
	Key, Rank                        int
	Held                             bool
	RawHz, Attack, Body, Tail, Error float64
}

func pilotMetric(ref, y pilotFeatures) pilotScore {
	// Normalize each segment by the reference body norm with correction
	// for frame count. A quiet tail should not dominate the objective.
	norm := kit.Norm(ref.Body) / math.Sqrt(3)
	diff := func(a, b []float64, n int) float64 {
		var sum float64
		for i, v := range a {
			sum += math.Pow(v-b[i], 2)
		}
		return 100 * math.Sqrt(sum/float64(n)) / max(.25, norm)
	}
	a, b, t := diff(ref.Attack, y.Attack, 5), diff(ref.Body, y.Body, 3), diff(ref.Tail, y.Tail, 3)
	return pilotScore{Attack: a, Body: b, Tail: t, Error: (a + b + t) / 3}
}

func pilotEvaluate(rows []pilotTarget, p pilotParams, held bool, elements int) ([]pilotScore, float64) {
	return panelEvaluate(rows, held, 5, func(k int) (geometryContact, impactPatch, mountReadout) { return pilotVoice(k, p, elements) })
}

type panelVoice func(int) (geometryContact, impactPatch, mountReadout)

func panelEvaluate(rows []pilotTarget, held bool, workers int, voice panelVoice) ([]pilotScore, float64) {
	out := make([]pilotScore, len(rows))
	ranks := etiTrain[2]
	kit.Parallel(73, workers, func(i int) {
		k := 28 + i
		if rhodesPanelHold(k) != held {
			return
		}
		analyze := pilotAnalyzer()
		v, m, mount := voice(k)
		for j, r := range ranks {
			idx := i*len(ranks) + j
			y, _ := v.renderMount(m, r, pilotLength, mount, nil)
			s := pilotMetric(rows[idx].Target, analyze(y))
			s.Key, s.Rank, s.Held, s.RawHz = k, r, held, v.baseHz
			out[idx] = s
		}
	})
	valid := out[:0]
	var total float64
	for _, s := range out {
		if s.Key != 0 {
			valid = append(valid, s)
			total += s.Error
		}
	}
	return valid, total / float64(len(valid))
}

type pilotSummary struct {
	Initial, Best pilotParams
	Seed          int64
	Losses        []float64
	Seconds       float64
}

func pilotTargets(path string) []pilotTarget { return readPanelTargets(path, 114) }
func readPanelTargets(path string, tail int) []pilotTarget {
	var rows []pilotTarget
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), &rows))
	ranks := etiTrain[2]
	kit.Assert(len(rows) == 73*len(ranks), "wrong pilot target count")
	for i, r := range rows {
		kit.Assert(r.Key == 28+i/len(ranks) && r.Rank == ranks[i%len(ranks)], "invalid pilot row %d", i)
		kit.Assert(len(r.Target.Attack) == 190 && len(r.Target.Body) == 114 && len(r.Target.Tail) == tail, "wrong feature dimensions")
	}
	return rows
}

func rhodesPilotCheck(args []string) {
	kit.Args(args, 3, 3, "rhodes-pilot-check TARGETS.json SUMMARY.json NEW.csv")
	rows := pilotTargets(args[0])
	var result pilotSummary
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &result))
	data := [][]string{{"midi", "rank", "elements", "before", "after", "attack_before", "attack_after", "body_before", "body_after", "tail_before", "tail_after", "raw_cents_after"}}
	for _, elements := range []int{12, 48} {
		before, b := pilotEvaluate(rows, result.Initial, true, elements)
		after, a := pilotEvaluate(rows, result.Best, true, elements)
		fmt.Println(elements, b, a)
		for j, r := range after {
			old := before[j]
			row := []string{fmt.Sprint(r.Key), fmt.Sprint(r.Rank), fmt.Sprint(elements)}
			for _, x := range []float64{old.Error, r.Error, old.Attack, r.Attack, old.Body, r.Body, old.Tail, r.Tail, 1200 * math.Log2(r.RawHz/kit.PitchHz(r.Key))} {
				row = append(row, fmt.Sprintf("%.6f", x))
			}
			data = append(data, row)
		}
	}
	writeGapCSV(args[2], data)
}

func rhodesPilot(args []string) {
	kit.Args(args, 2, 2, "rhodes-pilot TARGETS.json NEWDIR")
	rows := pilotTargets(args[0])
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.Marshal(v)), 0600))
	}
	start := time.Now()
	seed := int64(7311)
	c := cma.NewDefaultConfig(11)
	c.LowerBound, c.UpperBound = -1, 1
	c.InitialMean = make([]float64, 11)
	c.InitialSigma = .28
	c.BoundaryMethod = cma.BoundaryReflect
	c.Seed = &seed
	c.EnableParallel = false
	c.MaxIterations = 6
	initial := pilotParameters(c.InitialMean)
	train, best := pilotEvaluate(rows, initial, false, 12)
	incumbent := initial
	chosen := train
	fmt.Println("start", best, time.Since(start))
	var history []float64
	c.ObjectiveFunc = func(x []float64) float64 {
		p := pilotParameters(x)
		scores, loss := pilotEvaluate(rows, p, false, 12)
		if loss < best {
			best, chosen, incumbent = loss, scores, p
		}
		history = append(history, loss)
		if len(history)%c.Lambda == 0 {
			fmt.Println("evaluations", len(history), "best", best, time.Since(start))
		}
		return loss
	}
	kit.Must(cma.Optimize(c))
	// Test keys are first synthesized after the incumbent is frozen.
	base, baseLoss := pilotEvaluate(rows, initial, true, 12)
	test, testLoss := pilotEvaluate(rows, incumbent, true, 12)
	save("before", append(train, base...))
	save("after", append(chosen, test...))
	save("summary", pilotSummary{initial, incumbent, seed, history, time.Since(start).Seconds()})
	fmt.Println("test", baseLoss, testLoss, time.Since(start))
}

func pilotModes(a forkAssembly, elements int, strike float64) []geometryMode {
	modes := a.geometryModes(elements, strike)

	// Track the tine-like shape through mixed modes by the mass-weighted
	// overlap with the clamped fundamental. This uses no recorded pitches.
	best, peak := 0, 0.
	for j, m := range modes {
		dot := a.SpringMass * m.at(a.SpringPosition) * forkParticipation(0, a.SpringPosition)
		if a.SpringInertia > 0 {
			const dx = 1e-5
			slope := (forkParticipation(0, a.SpringPosition+dx) - forkParticipation(0, a.SpringPosition-dx)) / (2 * dx * a.Tine.Length)
			dot += a.SpringInertia * m.slopeAt(a.SpringPosition) * slope
		}
		for i := range 24 {
			u := (float64(i) + .5) / 24
			_, rho := a.TineSection(u)
			dot += rho * a.Tine.Length / 24 * m.at(u) * forkParticipation(0, u)
		}
		if math.Abs(dot) > peak {
			best, peak = j, math.Abs(dot)
		}
	}
	order := 0
	for j := range modes {
		if j == best {
			modes[j].Order = 0
		} else if j > best && modes[j].TineFraction > .5 {
			order++
			modes[j].Order = order
		} else {
			modes[j].Order = -1
		}
	}
	return modes
}
