package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// contrastCase is one frozen setting. Id refers to its own population.
type contrastCase struct {
	set             string
	key, stream, id int
	i               int // row in the 72 split settings
	objective       float64
	point           jointPoint
}

// Rebuild every parent choice and string proposal from training rows alone.
func loadContrast(dir, name string, key, stream int) *contrastRun {
	want := contrastRun{Name: name, Key: key, Stream: stream}
	r := new(contrastRun)
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(want.path(dir))), r))
	kit.Assert(r.Name == name && r.Key == key && r.Stream == stream, "contrast identity")
	transfer := name == "transfer"
	n := 3 + 3*dualBatch*contrastRounds
	if transfer {
		kit.Assert(r.StageTwo == 3+3*transferBatch*transferRounds, "contrast stage")
		n = r.StageTwo + 3 + 3*dualBatch*transferRounds
	} else {
		kit.Assert(r.StageTwo == 0, "contrast stage")
	}
	kit.Assert(len(r.Rows) == n, "contrast coverage")
	all, final := r.Rows, r.StageTwo
	replay := func(start, end, batch int, first bool) {
		r.StageTwo = start
		for lo := start + 3; lo < end; lo += 3 * batch {
			round := (lo - start - 3) / (3 * batch)
			r.Rows = all[:lo]
			for j, q := range all[lo : lo+3*batch] {
				ids := r.parents(j % 3)
				parent := ids[min(max(0, j/3-3), len(ids)-1)]
				kit.Assert(q.Parent == parent && q.Round == round && q.Point.X.K.Held == grandGrid[j%3] && q.Point.X.K.Key == key, "contrast parent")
				rng := r.rng(round, j)
				var p jointPoint
				if first {
					p = jointStrings(all[parent].Point, round, rng)
				} else {
					p, _ = dualMove(all[parent].Point, round, j, rand.New(rand.NewPCG(rng.Uint64(), 1)))
				}
				kit.Assert(q.Point.Loss == p.Loss && inverseFrozen(p.X, q.Point.X), "contrast string mismatch")
			}
		}
	}
	if transfer {
		replay(0, final, transferBatch, true)
		r.Rows = all[:final]
		r.StageTwo = 0
		for l := range 3 {
			kit.Assert(all[final+l].Point == all[r.parents(l)[0]].Point, "contrast handover")
		}
	}
	replay(final, n, dualBatch, false)
	r.Rows, r.StageTwo = all, final
	return r
}

func (r *contrastRun) search() string {
	var out strings.Builder
	for id, q := range r.Rows {
		stage := 1
		if r.StageTwo > 0 && id >= r.StageTwo {
			stage = 2
		}
		fmt.Fprintf(&out, "%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%t,%g,%g,%g\n", r.Name, r.Key, r.Stream, stage, id, grandGrid[id%3], q.Round, q.Parent, q.Tried, q.Passed, q.Screened, q.OK, q.Objective, q.Peak, q.Rise)
	}
	return out.String()
}

// Largest change in H1 or broadband level per velocity step over all gaps.
func (b *feltBench) contrastTouch(x feltSetting) (peak float64) {
	for g := range 9 {
		end := 32
		if g == 4 {
			end = 127
		}
		var last [2]float64
		for v := 1; v <= end; v++ {
			f := b.mech.Forces(x.K, x.S, combinedSpeed(x.K, float64(v), combinedGap(g)), launchG, combinedGap(g))
			kit.Assert(f != nil, "touch excursion")
			y := b.attack.render(f, 4800)
			now := [2]float64{reactionH1(x.K, y, 1), kit.DB20(kit.RMS(y))}
			if v > 1 {
				peak = max(peak, math.Abs(now[0]-last[0]), math.Abs(now[1]-last[1]))
			}
			last = now
		}
	}
	return
}

func contrastRatios(k calibration, frames [][]float64) (first, late float64) {
	for i, r := range frames {
		q := kit.DB10(partialBand(k, 1, r) / partialBand(k, 0, r))
		if i == 0 {
			first = q
		}
		if i >= 5 {
			late += q / float64(len(frames)-5)
		}
	}
	return
}

// The only step that reads an omitted recording. Everything is frozen.
func TestC6ContrastVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	var cases []contrastCase
	var search []string
	add := func(set string, r *contrastRun, start, end int, index []int) {
		q := *r
		q.Rows, q.StageTwo = r.Rows[:end], start
		for l := range 3 {
			id := q.parents(l)[0]
			cases = append(cases, contrastCase{set, r.Key, r.Stream, id, index[l], r.Rows[id].Objective, r.Rows[id].Point})
		}
	}
	joint := dualSeeds(dir, x, idx)
	dual, _ := dualHistory(dir, x, idx)
	add("joint", &contrastRun{Key: 84, Rows: joint}, 0, 3, idx)
	add("dual", &contrastRun{Key: 84, Rows: dual}, 0, len(dual), idx)
	for _, name := range []string{"margin", "contrast"} {
		for stream := range contrastStreams {
			r := loadContrast(dir, name, 84, stream)
			for l := range 3 {
				kit.Assert(r.Rows[l].Point == joint[l].Point && r.Limits[l] == joint[l].Objective+contrastMargin, "contrast seed")
			}
			search = append(search, r.search())
			add(name, r, 0, len(r.Rows), idx)
		}
	}
	for _, key := range []int{81, 84, 88} {
		r := loadContrast(dir, "transfer", key, 0)
		index := keyIndices(s, key)
		search = append(search, r.search())
		add("contact", r, 0, 3, index)
		add("fundamental", r, 0, r.StageTwo, index)
		add("transfer", r, r.StageTwo, len(r.Rows), index)
	}
	scores, curves, sweeps := make([]string, len(cases)), make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		z := c.point.X
		k := z.K
		p, n := feltPanel(s, s.Keys[c.i], z)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		touch := b.contrastTouch(z)
		var score, curve, sweep strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, z.S, speed, launchG, letOff)
			h, r, a := c.point.Loss.Impact(z.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "contrast energy")
			bank := s.Bodies[c.i]
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "contrast waveform")
			ref := d.Data.Targets[c.key][l]
			q := m.measure(y, view{ref.Mono, ref.Power})
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			first, source := contrastRatios(k, ref.Power)
			tag := fmt.Sprintf("%s,%d,%d,%d,%d", c.set, c.key, c.stream, k.Held, v)
			fmt.Fprintf(&score, "%s,%d,%g,%g,%g,%g,%g,%d,%g,%g,%g,%g,%g,%g\n", tag, c.id, q.Level, q.Score, q.Attack, q.Upper, speed, len(f[0]), first, source, late, touch, a.MaxResidual, diff)
			for i := range q.Curve {
				fmt.Fprintf(&curve, "%s,%d,%g,%g\n", tag, i, q.Curve[i], q.Second[i])
			}
		}
		if c.key == 84 && c.set != "contact" && c.set != "fundamental" {
			for v := 1; v <= 127; v++ {
				f := b.mech.Forces(k, z.S, combinedSpeed(k, float64(v), letOff), launchG, letOff)
				first, late := contrastRatios(k, globalfit.FrameSpectra(b.full.render(f, 48000)))
				fmt.Fprintf(&sweep, "%s,%d,%d,%d,%d,%d,%g,%g\n", c.set, c.key, c.stream, k.Held, v, len(f[0]), first, late)
			}
		}
		scores[j], curves[j], sweeps[j] = score.String(), curve.String(), sweep.String()
	})
	feltWrite(dir, "search", "Set,Key,Stream,Stage,Id,Held,Round,Parent,Tried,Passed,Screened,Feasible,Objective,Peak,Rise", search)
	feltWrite(dir, "scores", "Set,Key,Stream,Held,Velocity,Id,Level,Score,Attack,Upper,Speed,Samples,SourceFirstDB,SourceLateDB,ModelLateDB,Touch,Residual,Error", scores)
	feltWrite(dir, "curves", "Set,Key,Stream,Held,Velocity,Frame,H1,H2", curves)
	feltWrite(dir, "sweep", "Set,Key,Stream,Held,Velocity,Samples,FirstDB,LateDB", sweeps)
}

// Stereo recording ratios on development keys. The band is asymmetric
// because the second partial of a high note can lie 1.5% above twice the
// fundamental. Below 60 it would reach the neighbouring partial.
// No simulation or fitted tuning is involved.
func TestC6ContrastSource(t *testing.T) {
	dir, d, _ := fieldInput(t)
	var source strings.Builder
	for _, key := range slices.Sorted(maps.Keys(d.Data.Targets)) {
		if key < 60 {
			continue
		}
		kit.Assert(!campaignExclude(key), "reserved key")
		hz := 440 * math.Exp2(float64(key-69)/12)
		band := func(n float64, frame []float64) (p float64) {
			for j, a := range frame {
				if x := float64(j)*48000/4096 - n*hz; x >= -max(40, .015*n*hz) && x <= max(45, .03*n*hz) {
					p += a * a
				}
			}
			return
		}
		for l, v := range grandGrid {
			var first, late float64
			for i, frame := range d.Data.Targets[key][l].Power {
				q := kit.DB10(band(2, frame) / band(1, frame))
				if i == 0 {
					first = q
				} else if i >= 5 {
					late += q / 17
				}
			}
			fmt.Fprintf(&source, "%d,%d,%g,%g\n", key, v, first, late)
		}
	}
	feltWrite(dir, "source", "Key,Velocity,FirstDB,LateDB", []string{source.String()})
}
