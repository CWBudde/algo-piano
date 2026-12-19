package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Same normalized travel as the register fit. These are point-mass
// bounds, not measurements of coil width or of a particular Rhodes.
const springMin, springMax = .78, .96

type springSolution struct {
	position, cents float64
}

// Scan for brackets before bisection because the tracked tine mode
// can change identity. Keep only the best actually evaluated residual.
func solveSpring(cents func(float64) float64) springSolution {
	best := springSolution{cents: math.Inf(1)}
	sample := func(x float64) springSolution {
		q := springSolution{x, cents(x)}
		kit.Assert(!math.IsNaN(q.cents) && !math.IsInf(q.cents, 0), "invalid spring pitch")
		if math.Abs(q.cents) < math.Abs(best.cents) {
			best = q
		}
		return q
	}
	left := sample(springMin)
	for i := 1; i <= 8; i++ {
		right := sample(springMin + (springMax-springMin)*float64(i)/8)
		a, b := left, right
		for j := 0; j < 20 && a.cents*b.cents < 0 && math.Abs(best.cents) > .001; j++ {
			mid := sample((a.position + b.position) / 2)
			if mid.cents*a.cents > 0 {
				a = mid
			} else {
				b = mid
			}
		}
		left = right
	}
	return best
}

func (p registerParams) tuneFrame(k int) (pilotParams, forkAssembly) {
	d := pilotDimensions(k)
	d.Tine = nominalTine(k)
	return p.frame(k, d)
}

func rhodesSpringTune(args []string) {
	kit.Args(args, 3, 3, "rhodes-spring-tune TARGETS.json FIT.json NEW.csv")
	targets := pilotTargets(args[0])
	var p registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &p))
	kit.Assert(p.Mount > 0 && p.Strike > 0, "invalid register fit")
	for _, m := range p.SpringGrams {
		kit.Assert(m > 0, "invalid spring mass")
	}
	var solutions [73]springSolution
	var fine [73]float64
	kit.Parallel(73, 6, func(i int) {
		k := i + 28
		local, a := p.tuneFrame(k)
		pitch := func(x float64, n int) float64 {
			a.SpringPosition = x
			v, _, _ := pilotVoiceFrom(k, local, n, a)
			return 1200 * math.Log2(v.baseHz/kit.PitchHz(k))
		}
		solutions[i] = solveSpring(func(x float64) float64 { return pitch(x, 48) })
		fine[i] = pitch(solutions[i].position, 96)
	})
	tuned := func(k int) (geometryContact, impactPatch, mountReadout) {
		local, a := p.tuneFrame(k)
		a.SpringPosition = solutions[k-28].position
		return pilotVoiceFrom(k, local, 48, a)
	}
	data := [][]string{{"midi", "rank", "held", "length_mm", "spring_g", "old_position", "position", "old_cents", "cents", "check96_cents", "old_error", "error", "old_attack", "attack", "old_body", "body", "old_tail", "tail"}}
	for _, held := range []bool{false, true} {
		old, _ := panelEvaluate(targets, held, 6, p.voice(48))
		next, _ := panelEvaluate(targets, held, 6, tuned)
		fmt.Println("held", held, "before", registerLoss(old), "after", registerLoss(next))
		for i, b := range old {
			a := next[i]
			k := a.Key
			_, s, _ := registerZones(k)
			sol := solutions[k-28]
			kit.Assert(k == b.Key && a.Rank == b.Rank && math.Abs(rawCents(a)-sol.cents) < 1e-6, "spring replay mismatch")
			row := []string{fmt.Sprint(k), fmt.Sprint(a.Rank), fmt.Sprint(held)}
			for _, x := range []float64{1000 * nominalTine(k), p.SpringGrams[s], p.SpringLocation[s], sol.position, rawCents(b), sol.cents, fine[k-28], b.Error, a.Error, b.Attack, a.Attack, b.Body, a.Body, b.Tail, a.Tail} {
				row = append(row, fmt.Sprintf("%.9f", x))
			}
			data = append(data, row)
		}
	}
	writeGapCSV(workspace(args[2]), data)
}
