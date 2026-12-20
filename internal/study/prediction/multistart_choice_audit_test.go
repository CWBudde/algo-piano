package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// After the search, compare the two pre-board choices on the same held
// recording. Neither prediction, nor even the recording, enters closest.
func choiceScore(c calibration, ref multiTarget) float64 {
	var cost float64
	for _, wave := range []bool{false, true} {
		y := decaySpectra(c.Render(c.Held, wave))
		m, _, _ := distance(ref.Mono, y)
		p, _, _ := distance(ref.Power, y)
		cost += .25 * (m + p)
	}
	return cost
}

// Normalize away only the parameters that the two shared passes may change.
func localMechanics(c calibration) calibration {
	c.Top, c.Exponent, c.Low, c.High, c.Decay = 0, 0, 0, 0, 0
	c.Weights = [8]float64{}
	return c
}

func auditChoices(t *testing.T, data multiInput, train [][]trainingPair, previous []multiChoice, fit multiFit, out *strings.Builder) {
	t.Helper()
	costs := make([][multiStarts]float64, len(previous))
	kit.Parallel(len(previous)*multiStarts, 8, func(j int) {
		i, p := j/multiStarts, j%multiStarts
		costs[i][p] = campaignCost(fit.Paths[i][p].Key, train[i])
	})
	lines := make([]strings.Builder, len(previous))
	kit.Parallel(len(previous), 8, func(i int) {
		parent := previous[i]
		c := parent.Key
		paths := fit.Paths[i]
		for p, x := range paths {
			if !(math.Abs(x.Cost-costs[i][p]) < 1e-9) || !multiBounds(x.Key, data.Seed[i]) ||
				x.Key.Hz != c.Hz || x.Key.B != c.B ||
				x.Key.Low != c.Low || x.Key.High != c.High || x.Key.Decay != c.Decay ||
				x.Key.Weights != c.Weights || x.Key.Top != c.Top || x.Key.Exponent != c.Exponent {
				t.Errorf("inconsistent path %s %d/%d", fit.Family, i, p)
				return
			}
		}
		id := paths.minimum()
		raw := paths[id]
		pick, index := paths.closest(parent)
		if index != fit.Winners[i] || localMechanics(pick.Key) != localMechanics(fit.Best[i].Key) || pick.Cost > parent.Cost ||
			pick.Cost > raw.Cost*(1+nearTie) || mechanicalMove(c, pick.Key) > mechanicalMove(c, raw.Key) {
			t.Errorf("inconsistent choice %s %d", fit.Family, i)
			return
		}
		ref := data.Targets[c.Key][slices.Index(grandGrid, c.Held)]
		before := choiceScore(raw.Key, ref)
		after := before
		if pick.Key != raw.Key {
			after = choiceScore(pick.Key, ref)
		}
		fmt.Fprintf(&lines[i], "%s,%d,%d,%d,%d,%.15g,%.15g,%.15g,%.15g,%.15g,%.15g,%.15g\n", fit.Family, c.Key, c.Held, id, index, parent.Cost, raw.Cost, pick.Cost, mechanicalMove(c, raw.Key), mechanicalMove(c, pick.Key), before, after)
	})
	for i := range lines {
		out.WriteString(lines[i].String())
	}
}
