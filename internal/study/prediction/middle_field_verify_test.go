package main

import (
	"fmt"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The only step that reads an omitted strike of this field.
func TestMiddleFieldVerify(t *testing.T) {
	in, d := lawData(t)
	var cases []boardCase
	var search, fields []string
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			old := boardLoad(in, d, held, stream)
			b := middleLoad(old, in.dir)
			b.check("new")
			for round := range boardRounds {
				moved := kit.Norm(kit.Sub(b.Nodes[round], b.old)) / kit.Norm(b.old)
				fields = append(fields, fmt.Sprintf("%d,%d,%d,%.6g\n", held, stream, round+1, moved))
				for i, r := range b.runs {
					for j, c := range b.chains("new", round+1, i) {
						search = append(search, r.ledger("middle", round+1, j, &c))
					}
				}
			}
			for i := range b.runs {
				for _, c := range []struct {
					name, arm string
					b         *boardFit
				}{{"old", "old", old}, {"middle", "new", b}} {
					w := c.b.winner(c.arm, boardRounds, i)
					cases = append(cases, boardCase{c.name, c.b, i, c.b.field(c.arm, boardRounds), w.Keys[0], w.Cost[0], w.Violation[0]})
				}
			}
		}
	}
	scores, sets := boardMeasure(in, d, cases)
	feltWrite(in.dir, "search", "Arm,Key,Held,Stream,Round,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Passes,Bounds", search)
	feltWrite(in.dir, "fields", "Held,Stream,Round,Moved", fields)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Exponent,Objective,Violation,Level32,Level80,Level127,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,Upper,Tail,Below,Around,Above,SourceBelow,SourceLateDB,ModelLateDB,Speed,Samples,Residual,Error", scores)
}
