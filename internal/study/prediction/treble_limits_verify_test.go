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

func limitsBand(k calibration, bin int) int {
	if hz := float64(bin) * 48000 / 4096; hz < k.Hz/math.Sqrt2 {
		return 0
	} else if hz < k.Hz*math.Sqrt2 {
		return 1
	}
	return 2
}

// limitsParts splits the distance into the first two frames and the rest,
// each below, around and above the fundamental. The six parts add up to it.
func limitsParts(k calibration, y []float64, ref view) (part [6]float64) {
	z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
	for i := range z {
		for _, r := range [][]float64{ref.mono[i], ref.power[i]} {
			var sum [3]float64
			for j, a := range z[i] {
				sum[limitsBand(k, j)] += (a - r[j]) * (a - r[j])
			}
			total := kit.Sum(sum[:])
			for b, v := range sum {
				part[3*b2i(i > 1)+b] += v / total * math.Sqrt(total) / max(1, kit.Norm(r)) / 44
			}
		}
	}
	return
}

// limitsFloor describes the recordings alone. No single signal can get
// closer to the mono and the power view of a strike than half of their
// distance. Other is the distance from the recording of another command of
// the same key, each view from its own.
func limitsFloor(k calibration, ref, other view) (views, other2 [2]float64, level [4]float64) {
	for i := range ref.mono {
		m, p := ref.mono[i], ref.power[i]
		nm, np := max(1, kit.Norm(m)), max(1, kit.Norm(p))
		a := kit.Norm(kit.Sub(m, p)) / max(nm, np) / 2
		b := kit.Norm(kit.Sub(other.mono[i], m))/nm/2 + kit.Norm(kit.Sub(other.power[i], p))/np/2
		views[0], other2[0] = views[0]+a/22, other2[0]+b/22
		if i < 2 {
			views[1], other2[1] = views[1]+a/2, other2[1]+b/2
		}
		// Power below and around the fundamental, 341-512 and 811-981 ms.
		for s, first := range []int{8, 19} {
			if i >= first && i < first+3 {
				for j, v := range p {
					if q := limitsBand(k, j); q < 2 {
						level[2*q+s] += v * v / 3
					}
				}
			}
		}
	}
	for i, v := range level {
		level[i] = kit.DB10(v)
	}
	return
}

type limitsCase struct {
	arm   string
	fit   *limitsFit
	chain *lawChain   // nil for a changed soundboard
	body  *limitsBody // nil for changed strings
}

// The only step that reads an omitted strike. All fits are frozen.
func TestTrebleLimitsVerify(t *testing.T) {
	in, d := lawData(t)
	var cases []limitsCase
	var ledger, bodies, spans []string
	for _, f := range limitsLoad(in, d, limitsKeys) {
		tag := func(arm string) string {
			return fmt.Sprintf("%s,%d,%d,%d", arm, f.run.Key, f.run.Held, f.run.Stream)
		}
		cases = append(cases, limitsCase{"old", f, f.start(), nil})
		if slices.Contains(limitsTop, f.run.Key) {
			for _, arm := range limitsStrings {
				chains := limitsRead[[]lawChain](f.path(in.dir, arm))
				kit.Assert(len(chains) == limitsChains, "limits chains")
				for j, c := range chains {
					p, y := c.Keys[0], f.run.seed.X
					y.K.Cents, y.K.Skew, y.K.Strength, y.K.Corner, y.K.CouplingTilt, y.K.Slope = p.X.K.Cents, p.X.K.Skew, p.X.K.Strength, p.X.K.Corner, p.X.K.CouplingTilt, p.X.K.Slope
					if arm == "wide" {
						y.K.Hz = p.X.K.Hz
						shift := 1200 * math.Log2(p.X.K.Hz/f.start().Keys[0].X.K.Hz)
						kit.Assert(math.Abs(shift) < limitsPitch+1e-9 && p.X.K.Cents <= limitsSpan[1], "limits range")
						spans = append(spans, fmt.Sprintf("%d,%d,%d,%d,%d,%.4g,%.4g,%.4g\n", f.run.Key, f.run.Held, f.run.Stream, j, b2i(j == omitBest(chains)[0]), 2*p.X.K.Cents, p.X.K.Skew/p.X.K.Cents, shift))
					}
					kit.Assert(len(c.Keys) == 1 && f.run.apply(c.Law, y) == p.X && p.X == omitPlain(p.X), "limits setting")
					ledger = append(ledger, fmt.Sprintf("%s,%d,%d,%d,%d,%.12g,%.12g,%d\n", tag(arm), j, c.Start, c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(&c))))
				}
				cases = append(cases, limitsCase{arm, f, &chains[omitBest(chains)[0]], nil})
			}
		}
		for _, arm := range limitsBodies {
			b := limitsRead[limitsBody](f.path(in.dir, arm))
			limit := 30.
			if arm == "own" {
				limit = 3
			}
			kit.Assert(kit.Finite(b.Gains) && kit.Peak(b.Gains) <= limit && len(b.Cross) == len(limitsPenalty), "limits gains")
			bodies = append(bodies, fmt.Sprintf("%s,%d,%g,%.12g,%.12g,%.12g,%.12g,%.12g\n", tag(arm), len(b.Gains), b.Penalty, b.Cross[0], b.Cross[1], b.Cross[2], b.Cross[3], b.Train))
			cases = append(cases, limitsCase{arm, f, nil, &b})
		}
	}
	scores, sets := make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(n int) {
		c := cases[n]
		f := c.fit
		r := f.run
		p := f.start().Keys[0]
		if c.chain != nil {
			p = c.chain.Keys[0]
		}
		k := p.X.K
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		w := r.worker(p)
		defer w.close()
		tag := fmt.Sprintf("%s,%d,%d,%d", c.arm, r.Key, r.Held, r.Stream)
		i := keyIndices(in.s, r.Key)[slices.Index(grandGrid, r.Held)]
		panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
		var row strings.Builder
		var level [3]float64
		var heard float64
		for l, v := range grandGrid {
			var y []float64
			var diff float64
			if c.body != nil {
				s, first := f.strike(in, c.arm, v)
				kit.Assert(len(first) == len(c.body.Gains), "limits gains")
				y = bodyPrediction(s, c.body.Gains)
			} else {
				h, z, a := p.Loss.Impact(p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
				kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "limits energy")
				bank := in.s.Bodies[i]
				bank.Impact.apply(k, v, h, z)
				y = bank.mix(k, z, h)
				diff = kit.Norm(kit.Sub(w.bench.render(p.X, v), y)) / kit.Norm(y)
				kit.Assert(diff < 1e-8, "limits waveform")
				level[l] = refitLevel(y) - r.target.level[l] - r.target.shift(p.X, v)
			}
			take := d.Targets[r.Key][l]
			ref := view{take.Mono, take.Power}
			s := m.measure(y, ref)
			if v != r.Held {
				heard += s.Score / 2
			}
			parts := limitsParts(k, y, ref)
			kit.Assert(math.Abs(kit.Sum(parts[:])-s.Score) < 1e-9, "limits parts")
			fmt.Fprintf(&row, "%s,%d,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.3g\n", tag, v, s.Score, s.Attack, parts[0], parts[1], parts[2], parts[3], parts[4], parts[5], diff)
		}
		scores[n] = row.String()
		if c.body != nil {
			kit.Assert(math.Abs(heard-c.body.Train) < 1e-9, "limits training")
			return
		}
		kit.Assert(math.Abs(heard-c.chain.objective()) < 1e-7, "limits objective")
		peak, drop := w.bench.refitSweep(p.X, true)
		sets[n] = fmt.Sprintf("%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.9g,%.9g\n", tag, c.chain.objective(), c.chain.excess(), level[0], level[1], level[2], peak, drop)
	})
	var floors []string
	for _, key := range limitsKeys {
		k := in.s.Keys[keyIndices(in.s, key)[0]]
		take := func(l int) view { return view{d.Targets[key][l].Mono, d.Targets[key][l].Power} }
		for l, v := range grandGrid {
			// Compare soft and loud with medium, and medium with loud.
			views, other, level := limitsFloor(k, take(l), take([3]int{1, 2, 1}[l]))
			floors = append(floors, fmt.Sprintf("%d,%d,%.12g,%.12g,%.12g,%.12g,%.6g,%.6g,%.6g,%.6g\n", key, v, views[0], views[1], other[0], other[1], level[0], level[1], level[2], level[3]))
		}
	}
	feltWrite(in.dir, "strings", "Arm,Key,Held,Stream,Chain,Start,Tried,Accepted,Objective,Violation,Passes", ledger)
	feltWrite(in.dir, "spans", "Key,Held,Stream,Chain,Winner,Span,Skew,Pitch", spans)
	feltWrite(in.dir, "bodies", "Arm,Key,Held,Stream,Gains,Penalty,Cross0,Cross1,Cross2,Cross3,Train", bodies)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Objective,Violation,Level32,Level80,Level127,Peak,Drop", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove,Error", scores)
	feltWrite(in.dir, "floors", "Key,Velocity,Views,ViewsAttack,Other,OtherAttack,LowMid,LowLate,H1Mid,H1Late", floors)
}

func TestTrebleFloor(t *testing.T) {
	k := calibration{Key: 98, Hz: 2350}
	flat := func(a, b float64) view {
		var v view
		for range 22 {
			m, p := make([]float64, 1024), make([]float64, 1024)
			m[200], p[200], p[20] = a, a, b
			v.mono, v.power = append(v.mono, m), append(v.power, p)
		}
		return v
	}
	views, other, level := limitsFloor(k, flat(30, 0), flat(30, 0))
	if views != [2]float64{} || other != [2]float64{} || math.Abs(level[2]-20*math.Log10(30)) > 1e-9 {
		t.Fatal(views, other, level)
	}
	views, other, _ = limitsFloor(k, flat(3, 4), flat(3, 4))
	if math.Abs(views[0]-.4) > 1e-12 || math.Abs(views[1]-.4) > 1e-12 || other[0] != 0 {
		t.Fatal(views, other)
	}
}
