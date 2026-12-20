package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func multiBounds(c, s calibration) bool {
	mass := .008 * math.Pow(260/s.Hz, .15)
	return c.Key == s.Key && c.Held == s.Held && c.Lag == s.Lag &&
		c.Count >= 1 && c.Count <= 3 && ((c.Count == 1 && c.Cents == 0) || (c.Count > 1 && c.Cents >= .1 && c.Cents <= 4)) &&
		c.Hammer >= 0 && c.Hammer < 5 && c.HalfSteps >= -1 && c.HalfSteps <= 1 &&
		c.RateLoss >= 0 && c.RateLoss <= .5 && c.Stiffness >= 1e9 && c.Stiffness <= 64e9 &&
		(c.Mass == 0 || c.Mass >= .8*mass && c.Mass <= 1.25*mass) &&
		c.Position >= .09 && c.Position <= .165 && c.Strength >= 0 && c.Strength <= 2 &&
		c.Weight >= -4 && c.Weight <= 4 && c.Base >= .15 && c.Base <= 12 && c.Slope >= 0 && c.Slope <= 2 &&
		math.Abs(1200*math.Log2(c.Hz/s.Hz)) <= 2+1e-10 && math.Abs(math.Log2(c.B/s.B)) <= .25+1e-10 &&
		c.B >= 1e-5 && c.B <= .01 && c.Low >= 20 && c.Low <= 400 && c.High >= 900 && c.High <= 20000 &&
		c.Decay >= .25 && c.Decay <= 1.5 && slices.Min(c.Weights[:]) >= 0 && slices.Max(c.Weights[:]) <= 4 &&
		(c.Top == 0 && c.Exponent == 0 || (c.Top == 3 || c.Top == 4 || c.Top == 5) &&
			(c.Exponent == .75 || c.Exponent == 1 || c.Exponent == 1.25))
}

func multiCheck(t *testing.T, seed []calibration, fit multiFit) {
	t.Helper()
	curves := map[int][2]float64{}
	limit := multiStarts
	if fit.Protocol == string(regularizedProtocol) && fit.Family != "baseline" {
		limit++
		if len(fit.Paths) != len(seed) {
			t.Fatal("missing training paths")
		}
	}
	for i, x := range fit.Best {
		c := x.Key
		if multiSearch(fit.Protocol).locked() && (c.Hz != seed[i].Hz || c.B != seed[i].B) {
			t.Fatal("tuning changed", fit.Family, i)
		}
		if !multiBounds(c, seed[i]) || fit.Winners[i] < 0 || fit.Winners[i] >= limit || fit.Family == "baseline" && c != seed[i] {
			t.Fatal("invalid calibration", fit.Family, i)
		}
		board := fit.Best[i-i%6].Key
		if c.Held != board.Held || c.Low != board.Low || c.High != board.High || c.Weights != board.Weights || c.Decay != board.Decay {
			t.Fatal("board split", fit.Family, i)
		}
		curve := [2]float64{c.Top, c.Exponent}
		if prev, ok := curves[c.Held]; ok && prev != curve {
			t.Fatal("launch split", fit.Family, i)
		}
		curves[c.Held] = curve
	}
}

// Keep each in-sample observation so that training and withheld errors
// can be paired on the identical key, actual dynamic and solver.
func multiReplay(c calibration, train []trainingPair, family string, winner int, rows *strings.Builder) float64 {
	var cost float64
	for _, take := range train {
		for j, solver := range []string{"modal", "dwg"} {
			y := decaySpectra(c.Render(take.velocity, j == 1))
			m, attack, sustain := distance(take.ref.mono, y)
			p, _, _ := distance(take.ref.power, y)
			cost += m + p
			fmt.Fprintf(rows, "%s,%d,%d,%d,%s,%d,%.15g,%.15g,%.15g,%.15g\n", family, c.Key, c.Held, take.velocity, solver, winner, m, p, attack, sustain)
		}
	}
	return cost / 8
}

// Independently replay the workers' training scores and measure withheld
// predictions and repeat energy locally. No decisions return to the search.
func TestMultiAudit(t *testing.T) {
	dir := os.Getenv("MULTI_AUDIT")
	if dir == "" {
		t.Skip("offline validation")
	}
	d, a, refs := multiData(t)
	train := d.training()
	parent := campaignHash(d)
	var incumbent campaignRound
	var original []observation
	var log strings.Builder
	fmt.Fprintln(&log, "family,key,fold,velocity,solver,winning_path,mono,power,attack,sustain")
	var last [3]float64
	mode := multiMode()
	var previous []multiChoice
	var reference []observation
	var choices strings.Builder
	if mode == regularizedProtocol {
		reference = checkLedger(t, "multistart/fixed/", fixedStages).incumbent
		fmt.Fprintln(&choices, "family,key,fold,minimum_path,chosen_path,previous_train,minimum_train,chosen_train,minimum_move,chosen_move,minimum_held,chosen_held")
	}
	for n, name := range mode.available(t, dir) {
		fit := mode.load(dir, n, parent)
		multiCheck(t, d.Seed, fit)
		if mode == regularizedProtocol && n > 0 {
			auditChoices(t, d, train, previous, fit, &choices)
		}
		previous = fit.Best
		parent = campaignHash(fit)
		keys := kit.Map(fit.Best, func(x multiChoice) calibration { return x.Key })
		costs := make([]float64, len(keys))
		lines := make([]strings.Builder, len(keys))
		kit.Parallel(len(keys), runtime.GOMAXPROCS(0), func(i int) {
			costs[i] = multiReplay(keys[i], train[i], name, fit.Winners[i], &lines[i])
		})
		var totals [3]float64
		for i, c := range keys {
			if !(math.Abs(fit.Best[i].Cost-costs[i]) < 1e-9) {
				t.Fatal("training mismatch", n, i, costs[i], fit.Best[i].Cost)
			}
			totals[slices.Index(grandGrid, c.Held)] += costs[i]
			log.WriteString(lines[i].String())
		}
		for l, v := range totals {
			if n > 0 && v > last[l]+1e-9 {
				t.Fatal("training regression", name, l)
			}
		}
		last = totals
		r := campaignRound{Protocol: fit.Protocol, Input: firstCampaignInput, Parent: parent, Family: name,
			TrainingRenders: fit.Renders, Seconds: fit.Seconds, Keys: keys, Rows: measureCampaign(keys, a, refs)}
		r.Summary = summarize(r.Rows)
		if reference != nil {
			wins, guards := decision(reference, r.Rows)
			t.Logf("%s vs fixed reference: %d keys improved, guards %v", name, wins, guards)
		}
		if n > 0 {
			r.ImprovedKeys, r.GuardFailures = decision(incumbent.Rows, r.Rows)
			wins, guards := decision(original, r.Rows)
			t.Logf("%s vs original: %d keys improved, guards %v", name, wins, guards)
		} else {
			original = r.Rows
		}
		if n == 0 && r.Summary.MaxExcess > 1e-10 {
			t.Fatal("baseline energy violation")
		}
		if len(r.GuardFailures) == 0 {
			incumbent = r
		}
		checkpoint(filepath.Join(dir, fmt.Sprintf("round-%02d.json", n)), r)
		t.Logf("%s train %.7f held %.7f pitch %.3f decay %.3f max energy %.2g wins %d guards %v incumbent %s", name, kit.Mean(costs), r.Summary.Score, r.Summary.Cents, r.Summary.Decay, r.Summary.MaxExcess, r.ImprovedKeys, r.GuardFailures, incumbent.Family)
	}
	if mode == regularizedProtocol {
		kit.Check(os.WriteFile(filepath.Join(dir, "choices.csv"), []byte(choices.String()), 0600))
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "training.csv"), []byte(log.String()), 0600))
}
