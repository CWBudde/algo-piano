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

// check confirms that only strings and hammer law differ from the seed and
// that only the last supports of the field moved.
func (b *boardFit) check(arms ...string) {
	kit.Assert(len(b.Nodes) == boardRounds, "board rounds")
	for _, w := range b.Nodes {
		n := boardFirst * len(w) / 12
		kit.Assert(len(w) == len(b.old) && kit.Finite(w) && kit.Peak(w) <= 3 && slices.Equal(w[:n], b.old[:n]), "board nodes")
	}
	for _, arm := range arms {
		kit.Assert(len(b.Chains[arm]) == boardRounds, "board rounds")
		for round := range boardRounds + 1 {
			for i, r := range b.runs {
				chains := b.chains(arm, round, i)
				kit.Assert(len(chains) == refitFinal, "board chains")
				for _, c := range chains {
					kit.Assert(len(c.Keys) == 1, "board chain")
					p, y := c.Keys[0], r.seed.X
					y.K.Cents, y.K.Skew, y.K.Strength, y.K.Corner, y.K.CouplingTilt, y.K.Slope = p.X.K.Cents, p.X.K.Skew, p.X.K.Strength, p.X.K.Corner, p.X.K.CouplingTilt, p.X.K.Slope
					kit.Assert(r.apply(c.Law, y) == p.X && p.X == omitPlain(p.X), "board setting")
				}
			}
		}
	}
}

// boardShares splits the squared attack error of both views into the parts
// below, around and above the fundamental. The last value is the share of
// the recorded energy below it. The limits are half an octave away.
func boardShares(k calibration, y []float64, ref view) (part [3]float64, source float64) {
	z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
	var total float64
	for i := range 2 {
		for j, a := range z[i] {
			band, hz := 1, float64(j)*48000/4096
			if hz < k.Hz/math.Sqrt2 {
				band = 0
			} else if hz >= k.Hz*math.Sqrt2 {
				band = 2
			}
			for _, r := range []float64{ref.mono[i][j], ref.power[i][j]} {
				part[band] += (a - r) * (a - r)
				total += r * r
				if band == 0 {
					source += r * r
				}
			}
		}
	}
	sum := kit.Sum(part[:])
	for i := range part {
		part[i] /= sum
	}
	return part, source / total
}

type boardCase struct {
	set             string
	fit             *boardFit
	key             int
	nodes           []float64
	point           jointPoint
	cost, violation float64 // as recorded, negative for the existing fits
}

func (r *refitRun) ledger(arm string, round, chain int, c *lawChain) string {
	return fmt.Sprintf("%s,%d,%d,%d,%d,%d,%d,%g,%d,%d,%.12g,%.12g,%d,%s\n", arm, r.Key, r.Held, r.Stream, round, chain, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(c)), c.Law.limits())
}

// The only step that reads an omitted strike. Fields, strings and hammers
// are frozen. Every strike is solved directly.
func TestFieldRefitVerify(t *testing.T) {
	in, d := lawData(t)
	var cases []boardCase
	var search, fields []string
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			b := boardLoad(in, d, held, stream)
			b.check(boardArms...)
			ledger := func(arm string, round int) {
				for i, r := range b.runs {
					for j, c := range b.chains(arm, round, i) {
						name := arm
						if round == 0 {
							name = "base"
						}
						search = append(search, r.ledger(name, round, j, &c))
					}
				}
			}
			ledger("old", 0)
			for _, arm := range boardArms {
				for round := range boardRounds {
					ledger(arm, round+1)
				}
			}
			for round := range boardRounds {
				cost := make([][2]float64, len(b.runs))
				kit.Parallel(len(cost), runtime.GOMAXPROCS(0), func(i int) {
					for s := range 2 {
						c := b.with(b.field("new", round+s), i).rescore(*b.winner("new", round, i))
						cost[i][s] = c.objective()
					}
				})
				var sum [2]float64
				for _, c := range cost {
					sum[0], sum[1] = sum[0]+c[0]/float64(len(cost)), sum[1]+c[1]/float64(len(cost))
				}
				n := boardFirst * len(b.old) / 12
				moved := kit.Norm(kit.Sub(b.Nodes[round][n:], b.old[n:])) / kit.Norm(b.old[n:])
				fields = append(fields, fmt.Sprintf("%d,%d,%d,%.12g,%.12g,%.6g\n", held, stream, round+1, sum[0], sum[1], moved))
			}
			for i, r := range b.runs {
				if stream == 0 {
					// The contact fit of the key with its own wire heights.
					raw := in.seed(keyIndices(in.s, r.Key)[slices.Index(grandGrid, held)])
					cases = append(cases, boardCase{"existing", b, i, b.old, raw, -1, -1})
				}
				for _, set := range []struct {
					name, arm string
					round     int
				}{{"base", "old", 0}, {"old", "old", boardRounds}, {"new", "new", boardRounds}} {
					c := b.winner(set.arm, set.round, i)
					cases = append(cases, boardCase{set.name, b, i, b.field(set.arm, set.round), c.Keys[0], c.Cost[0], c.Violation[0]})
				}
			}
		}
	}
	scores, sets := boardMeasure(in, d, cases)
	feltWrite(in.dir, "search", "Arm,Key,Held,Stream,Round,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Passes,Bounds", search)
	feltWrite(in.dir, "fields", "Held,Stream,Round,Before,After,Moved", fields)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Exponent,Objective,Violation,Level32,Level80,Level127,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,Upper,Tail,Below,Around,Above,SourceBelow,SourceLateDB,ModelLateDB,Speed,Samples,Residual,Error", scores)
}

// boardMeasure solves every strike directly, also the omitted one.
func boardMeasure(in lawInput, d multiInput, cases []boardCase) (scores, sets []string) {
	scores, sets = make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		r, x := c.fit.with(c.nodes, c.key), c.point.X
		k, i := x.K, keyIndices(in.s, r.Key)[slices.Index(grandGrid, r.Held)]
		p, n := feltPanel(in.s, in.s.Keys[i], x)
		p.banks[n].Gains = c.fit.gains(c.nodes, r.Key)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		q := newLawBench(&b).clone()
		defer q.close()
		cost, violation := r.target.score(q, &m, x, nil)
		kit.Assert(cost < 1e4, "board has no rebound")
		kit.Assert(c.cost < 0 || math.Abs(cost-c.cost) < 1e-9*c.cost && math.Abs(violation-c.violation) < 1e-9*(1+violation), "board objective")
		peak, drop := b.refitSweep(x, true)
		tag := fmt.Sprintf("%s,%d,%d,%d", c.set, r.Key, r.Held, r.Stream)
		var level []float64
		var score strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, x.S, speed, launchG, letOff)
			h, z, a := c.point.Loss.Impact(x.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "board energy")
			bank := p.banks[n]
			bank.Impact.apply(k, v, h, z)
			y := bank.mix(k, z, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "board waveform")
			level = append(level, refitLevel(y)-r.target.level[l]-r.target.shift(x, v))
			take := d.Targets[r.Key][l]
			ref := view{take.Mono, take.Power}
			s := m.measure(y, ref)
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			_, source := contrastRatios(k, ref.power)
			part, low := boardShares(k, y, ref)
			fmt.Fprintf(&score, "%s,%d,%.12g,%.12g,%.12g,%.12g,%.6g,%.6g,%.6g,%.6g,%.9g,%.9g,%.12g,%d,%.3g,%.3g\n", tag, v, s.Score, s.Attack, s.Upper, s.Tail, part[0], part[1], part[2], low, source, late, speed, len(f[0]), a.MaxResidual, diff)
		}
		sets[j] = fmt.Sprintf("%s,%g,%.12g,%.12g,%.12g,%.12g,%.12g,%.9g,%.9g,%s\n", tag, 2.5+.5*float64(k.HalfSteps), math.Sqrt(cost), violation, level[0], level[1], level[2], peak, drop, refitBounds(c.point))
		scores[j] = score.String()
	})
	return
}
