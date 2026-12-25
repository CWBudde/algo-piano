package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// secondFall is how far the fundamental falls between the frames centred at
// 85 and 853 ms, in dB.
func secondFall(k calibration, z [][]float64) float64 {
	var e [2]float64
	for s, i := range []int{1, 19} {
		for j, a := range z[i] {
			if limitsBand(k, j) == 1 {
				e[s] += a * a
			}
		}
	}
	return kit.DB10(e[0] / e[1])
}

// check confirms that a chain changed only what its arm may change.
func (f *secondFit) check(c *lawChain) {
	kit.Assert(len(c.Keys) == 1, "second chain")
	p, y := c.Keys[0], f.run.seed.X
	y.K.Cents, y.K.Skew, y.K.Strength, y.K.Corner, y.K.CouplingTilt, y.K.Slope, y.K.Hz = p.X.K.Cents, p.X.K.Skew, p.X.K.Strength, p.X.K.Corner, p.X.K.CouplingTilt, p.X.K.Slope, p.X.K.Hz
	if f.arm == "uneven" {
		y = heightsCopy(y, p.X)
	}
	kit.Assert(f.run.apply(c.Law, y) == p.X, "second setting")
	kit.Assert((f.arm == "uneven" || p.X == omitPlain(p.X)) && (f.arm == "two") == (p.Second.Decay != 0), "second arm")
	used, v := f.axes(), f.values(&p)
	for i, x := range v {
		if a := f.axis(i); slices.Contains(used, i) {
			kit.Assert(x >= a.lo-1e-9 && x <= a.hi+1e-9, "second range")
		} else {
			kit.Assert(x == 0, "second unused")
		}
	}
}

func TestSecondDirectionVerify(t *testing.T) { secondVerify(t, secondKeys, secondArms) }

// secondVerify is the only step that reads an omitted strike. All fits are
// frozen.
func secondVerify(t *testing.T, keys []int, arms []string) {
	in, d := lawData(t)
	var fits []*secondFit
	for _, f := range secondLoad(in, d, keys, arms, func(int) bool { return true }) {
		if f.arm == "one" { // the existing fit of the same key
			old := *f
			old.arm = "old"
			fits = append(fits, &old)
		}
		fits = append(fits, f)
	}
	var ledger []string
	best := make([]*lawChain, len(fits))
	for n, f := range fits {
		if f.arm == "old" {
			best[n] = f.start()
			continue
		}
		state := limitsRead[secondState](f.path(in.dir))
		chains := state.Chains
		kit.Assert(state.Stage == len(secondStages) && len(chains) == secondStages[state.Stage-1].chains, "second chains")
		for j := range chains {
			c := &chains[j]
			f.check(c)
			p := c.Keys[0]
			k, s := p.X.K, p.Second
			ledger = append(ledger, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%d,%d,%.12g,%.12g,%d,%.4g,%.4g,%.4g,%.4g,%.4g,%.4g,%.4g,%.4g,%.4g,%.4g\n", f.arm, f.run.Key, f.run.Held, f.run.Stream, j, c.Start, c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(c)), 2*k.Cents, s.Cents, s.Tilt, s.Decay, s.Bridge*180/math.Pi, s.Strike*180/math.Pi, 1e6*k.GapLeft, 1e6*k.GapRight, p.X.S.Face[0], p.X.S.Face[1]))
		}
		best[n] = &chains[omitBest(chains)[0]]
	}
	scores, sets := make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f, c := fits[n], best[n]
		r, p := &f.run, c.Keys[0]
		k := p.X.K
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		w := f.worker(p)
		defer w.close()
		tag := fmt.Sprintf("%s,%d,%d,%d", f.arm, r.Key, r.Held, r.Stream)
		i := keyIndices(in.s, r.Key)[slices.Index(grandGrid, r.Held)]
		panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
		var row strings.Builder
		var level [3]float64
		var heard float64
		for l, v := range grandGrid {
			// Solve all strings and the body at once instead of the kernels.
			h, z, a := p.Loss.Impact(p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
			if f.arm == "two" {
				h, z, a = p.Second.Impact(p.Loss, p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
			}
			kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "second energy")
			bank := in.s.Bodies[i]
			bank.Impact.apply(k, v, h, z)
			y := bank.mix(k, z, h)
			diff := kit.Norm(kit.Sub(w.bench.render(p.X, v), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "second waveform")
			level[l] = refitLevel(y) - r.target.level[l] - r.target.shift(p.X, v)
			take := d.Targets[r.Key][l]
			ref := view{take.Mono, take.Power}
			s := m.measure(y, ref)
			if v != r.Held {
				heard += s.Score / 2
			}
			parts := limitsParts(k, y, ref)
			kit.Assert(math.Abs(kit.Sum(parts[:])-s.Score) < 1e-9, "second parts")
			x := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
			around, _ := tonesDistance(view{x, x}, ref, in.tonesHz(r.Key))
			fmt.Fprintf(&row, "%s,%d,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.6g,%.6g,%.3g,%.3g\n", tag, v, s.Score, s.Attack, parts[0], parts[1], parts[2], parts[3], parts[4], parts[5], around, secondFall(k, x), secondFall(k, ref.power), a.MaxResidual, diff)
		}
		scores[n] = row.String()
		kit.Assert(math.Abs(heard-c.objective()) < 1e-7, "second objective")
		peak, drop := w.bench.refitSweep(p.X, true)
		sets[n] = fmt.Sprintf("%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.9g,%.9g\n", tag, c.objective(), c.excess(), level[0], level[1], level[2], peak, drop)
	})
	feltWrite(in.dir, "chains", "Arm,Key,Held,Stream,Chain,Start,Tried,Accepted,Objective,Violation,Passes,Span,Cents,Tilt,Decay,Bridge,Strike,GapLeft,GapRight,FaceLeft,FaceMiddle", ledger)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Objective,Violation,Level32,Level80,Level127,Peak,Drop", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove,Around,Fall,Recorded,Residual,Error", scores)
}
