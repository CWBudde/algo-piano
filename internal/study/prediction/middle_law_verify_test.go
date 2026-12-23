package main

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The only step that compares a predicted hammer with a recording.
func TestMiddleLawVerify(t *testing.T) {
	in, d := lawData(t)
	var cases []boardCase
	var search []string
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			f := middleFits(in, d, held, stream)
			nodes := f.b.field(f.arm, boardRounds)
			for fold, omitted := range middleFolds {
				l := f.law(fold)
				l.Stages = limitsRead[middleLaw](l.path(in.dir)).Stages
				for s, n := range []int{lawSteps * middleStarts, lawSteps, middleFinal} {
					kit.Assert(len(l.Stages[s]) == n, "middle law coverage")
					for j, c := range l.Stages[s] {
						search = append(search, fmt.Sprintf("%d,%d,%d,%d,%d,%d,%g,%d,%d,%.12g,%s\n", fold, held, stream, s+1, j, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.value(), c.Law.limits()))
					}
				}
				c := l.Stages[2][middleBest(l.Stages[2])[0]]
				w := l.worker()
				order := []int{0, 1, 2, 3, 4, 5, 6, 7}
				for i, v := range w.score(c.Law, order, math.Inf(1)) {
					kit.Assert(math.Abs(v-c.Value[i]) < 1e-9, "middle law objective")
				}
				w.close()
				for _, key := range omitted {
					i := slices.Index(boardKeys, key)
					p := f.point(i)
					between := omitBetween(f.point(i-1).X, f.point(i+1).X, key)
					for _, q := range []struct {
						name string
						x    feltSetting
					}{{"law", omitApply(c.Law, p.X)}, {"neighbour", omitApply(between, p.X)}, {"own", p.X}} {
						cases = append(cases, boardCase{q.name, f.b, i, nodes, jointPoint{X: q.x, Loss: p.Loss}, -1, -1})
					}
				}
			}
		}
	}
	scores, sets := boardMeasure(in, d, cases)
	feltWrite(in.dir, "search", "Fold,Held,Stream,Stage,Chain,Start,Exponent,Tried,Accepted,Objective,Bounds", search)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Exponent,Objective,Violation,Level32,Level80,Level127,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,Upper,Tail,Below,Around,Above,SourceBelow,SourceLateDB,ModelLateDB,Speed,Samples,Residual,Error", scores)
}
