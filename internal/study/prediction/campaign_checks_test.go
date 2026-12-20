package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestCampaignProtocol(t *testing.T) {
	keys := slices.Concat(campaignPanels...)
	seen := map[int]bool{}
	for _, k := range keys {
		if campaignExclude(k) || seen[k] {
			t.Fatal("panel conflict", k)
		}
		seen[k] = true
	}
	if len(seen) != 24 {
		t.Fatal(len(seen))
	}
	for _, k := range []int{30, 36, 52, 59, 69, 78, 86, 94} {
		if !campaignExclude(k) {
			t.Fatal(k)
		}
	}
	var tried []string
	for i := range maxRounds {
		m := metrics{Attack: .5, Sustain: .4}
		if i%2 == 0 {
			m.Cents = 4
			m.Decay = 4
		}
		f := queue(m, tried)
		if f == "" || slices.Contains(tried, f) {
			t.Fatal(f, tried)
		}
		tried = append(tried, f)
		for _, k := range []int{28, 88} {
			c := calibration{Key: k, Hz: kit.PitchHz(k), Held: 32, Count: 3, Low: 55, High: 6000, Decay: 1, Stiffness: 1e9, B: .001, Position: .12, Lag: 3, Base: 1}
			if v := variants(c, f); v[0] != c {
				t.Fatal("lost incumbent", f)
			}
		}
	}
	m := metrics{Score: .4}
	if queue(m, tried) != "" || campaignStop(m, 4, 17) != "" || campaignStop(m, 5, 8) == "" || campaignStop(m, 0, 18) == "" {
		t.Fatal("stop rules")
	}
}

func TestCampaignGuard(t *testing.T) {
	var rows []observation
	for _, panel := range campaignPanels {
		for _, v := range grandGrid {
			for _, k := range panel {
				for _, name := range []string{"modal", "dwg"} {
					rows = append(rows, observation{Key: k, Held: v, Solver: name, Score: .5, Attack: .5, Sustain: .5, Mono: .5, Power: .5})
				}
			}
		}
	}
	next := slices.Clone(rows)
	for i := range next {
		next[i].Score = .48
		next[i].Power = .46
	}
	if wins, g := decision(rows, next); wins != 24 || len(g) != 0 {
		t.Fatal(wins, g)
	}
	next[0].Excess = 1e-9
	if _, g := decision(rows, next); !slices.Contains(g, "energy") {
		t.Fatal(g)
	}
	next[0].Excess = 0
	for i := range next {
		if next[i].Key == 33 {
			next[i].Score = .66
		}
	}
	if _, g := decision(rows, next); !slices.Contains(g, "key 33") {
		t.Fatal(g)
	}
	if wins, g := decision(rows, rows); wins != 0 || len(g) == 0 {
		t.Fatal(wins, g)
	}
}

func TestCampaignTone(t *testing.T) {
	x := make([]float64, frames)
	for i := range x {
		s := float64(i) / frames
		x[i] = math.Sin(2*math.Pi*440*math.Exp2(5./1200)*s) * math.Exp(-s)
	}
	if p := campaignPitch(x, 69); math.Abs(p-5) > .02 {
		t.Fatal(p)
	}
	if d := campaignDecay(x); math.Abs(d+10/math.Ln10) > .03 {
		t.Fatal(d)
	}
}

func TestCampaignLeak(t *testing.T) {
	defer func() {
		if recover() != "campaign holdout leakage" {
			t.Error("expected refusal before rendering")
		}
	}()
	campaignCost(calibration{Held: 32}, []trainingPair{{velocity: 32}, {velocity: 127}})
}
