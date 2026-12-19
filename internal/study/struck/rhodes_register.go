package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	cma "github.com/CWBudde/go-cma-es"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Breakpoints are 1-based positions on a 73-note instrument, converted
// here from MIDI. Construction groups do not depend on observed spectra.
func registerZones(key int) (hammer, spring, bar int) {
	index := key - 27
	for _, end := range []int{18, 32, 51, 53} {
		if index > end {
			hammer++
		}
	}
	for _, end := range []int{5, 18, 55} {
		if index > end {
			spring++
		}
	}
	for _, end := range []int{25, 53} {
		if index > end {
			bar++
		}
	}
	return
}

type registerParams struct {
	Hardness                                                       [5]float64
	SpringGrams, SpringLocation                                    [4]float64
	BarScale                                                       [3]float64
	Width, Strike, Clearance, GapSlope, Offset, Decay, Mount, Loss float64
}

const registerDim = 24

// Optimize positive increments and ratios so harder tips and smaller
// springs stay ordered. These are effective contact coefficients.
func registerDecode(x []float64, base pilotParams) registerParams {
	var p registerParams
	p.Hardness[0] = base.Hardness * .65 * math.Exp2(1.3*x[0])
	for i := 1; i < 5; i++ {
		p.Hardness[i] = p.Hardness[i-1] * (1 + .17*(1+x[i]))
	}
	p.SpringGrams[0] = base.SpringGrams * math.Exp2(x[5])
	for i := 1; i < 4; i++ {
		p.SpringGrams[i] = p.SpringGrams[i-1] * (.72 + .25*x[5+i])
	}
	for i := range 4 {
		p.SpringLocation[i] = .87 + .09*x[9+i]
	}
	for i := range 3 {
		p.BarScale[i] = 1 + .12*x[13+i]
	}
	p.Width = base.Width * math.Exp2(x[16])
	p.Strike = .30 + .10*x[17]
	p.Clearance = base.Clearance * math.Exp2(x[18])
	p.GapSlope = base.GapSlope + .35*x[19]
	p.Offset = base.Offset * math.Exp2(x[20])
	p.Decay = base.Decay * math.Exp2(x[21])
	p.Mount = base.Mount * math.Pow(3, x[22])
	p.Loss = base.Loss * math.Exp2(x[23])
	return p
}

func (p registerParams) frame(k int, d forkDimensions) (pilotParams, forkAssembly) {
	h, s, b := registerZones(k)
	d.Bar *= p.BarScale[b]
	local := pilotParams{SpringLocation: p.SpringLocation[s], Hardness: p.Hardness[h], Width: p.Width, Strike: p.Strike, Clearance: p.Clearance, GapSlope: p.GapSlope, Offset: p.Offset, Decay: p.Decay, Mount: p.Mount, Loss: p.Loss}
	a := pilotFrame(k, local, d)
	a.SpringMass = .001 * p.SpringGrams[s]
	return local, a
}

func (p registerParams) voice(elements int) panelVoice {
	return func(k int) (geometryContact, impactPatch, mountReadout) {
		local, a := p.frame(k, pilotDimensions(k))
		return pilotVoiceFrom(k, local, elements, a)
	}
}

func rawCents(s pilotScore) float64 { return 1200 * math.Log2(s.RawHz/kit.PitchHz(s.Key)) }

type registerCost struct{ Spectrum, PitchMAE, Total float64 }

func registerLoss(scores []pilotScore) registerCost {
	var c registerCost
	for _, s := range scores {
		c.Spectrum += s.Error
		c.PitchMAE += math.Abs(rawCents(s))
	}
	c.Spectrum /= float64(len(scores))
	c.PitchMAE /= float64(len(scores))
	// One semitone of natural tuning error costs 12 spectral points.
	c.Total = c.Spectrum + .12*c.PitchMAE
	return c
}

func rhodesRegisterFit(args []string) {
	kit.Args(args, 3, 3, "rhodes-register-fit TARGETS.json PILOT_SUMMARY.json NEWDIR")
	rows := pilotTargets(args[0])
	var pilot pilotSummary
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &pilot))
	kit.Assert(pilot.Best.SpringGrams > 0 && pilot.Best.Hardness > 0, "invalid pilot summary")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(json.Marshal(v)), 0600))
	}
	workers := min(10, runtime.GOMAXPROCS(0))
	seed := int64(7324)
	c := cma.NewDefaultConfig(registerDim)
	c.LowerBound, c.UpperBound = -1, 1
	c.InitialSigma = .28
	c.BoundaryMethod = cma.BoundaryReflect
	c.Seed = &seed
	c.EnableParallel = false
	c.MaxIterations = 40
	start := time.Now()
	best := registerCost{Total: math.Inf(1)}
	var fit registerParams
	var history []registerCost
	evaluate := func(x []float64) float64 {
		p := registerDecode(x, pilot.Best)
		scores, _ := panelEvaluate(rows, false, workers, p.voice(12))
		cost := registerLoss(scores)
		kit.Assert(!math.IsNaN(cost.Total) && !math.IsInf(cost.Total, 0), "invalid objective")
		if cost.Total < best.Total {
			best, fit = cost, p
		}
		history = append(history, cost)
		if (len(history)-1)%(5*c.Lambda) == 0 {
			fmt.Println("evaluations", len(history)-1, "best", best, time.Since(start))
		}
		return cost.Total
	}
	evaluate(c.InitialMean)
	c.ObjectiveFunc = evaluate
	kit.Must(cma.Optimize(c))
	elapsed := time.Since(start).Seconds()
	// Freeze selection before test calls. The fine mesh is a validation
	// of the same physical parameters, never an optimization stage.
	save("fit", fit)
	save("training", history)
	data := [][]string{{"midi", "rank", "held", "elements", "pilot_error", "fit_error", "pilot_cents", "fit_cents", "pilot_attack", "fit_attack", "pilot_body", "fit_body", "pilot_tail", "fit_tail"}}
	type check struct {
		Held       bool
		Elements   int
		Pilot, Fit registerCost
	}
	var checks []check
	for _, elements := range []int{12, 48} {
		for _, held := range []bool{false, true} {
			before, _ := pilotEvaluate(rows, pilot.Best, held, elements)
			after, _ := panelEvaluate(rows, held, workers, fit.voice(elements))
			r := check{held, elements, registerLoss(before), registerLoss(after)}
			checks = append(checks, r)
			fmt.Println(r)
			for i, b := range before {
				a := after[i]
				kit.Assert(b.Key == a.Key && b.Rank == a.Rank, "misaligned comparison")
				row := []string{fmt.Sprint(a.Key), fmt.Sprint(a.Rank), fmt.Sprint(held), fmt.Sprint(elements)}
				for _, x := range []float64{b.Error, a.Error, rawCents(b), rawCents(a), b.Attack, a.Attack, b.Body, a.Body, b.Tail, a.Tail} {
					row = append(row, fmt.Sprintf("%.6f", x))
				}
				data = append(data, row)
			}
		}
	}
	save("summary", struct {
		Seed                 int64
		Evaluations, Workers int
		FitSeconds           float64
		Checks               []check
	}{seed, len(history) - 1, workers, elapsed, checks})
	writeGapCSV(filepath.Join(root, "comparison.csv"), data)
}
