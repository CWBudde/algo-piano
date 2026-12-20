package main

import (
	"encoding/csv"
	"os"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Reuse only mechanics from training rows of the matching joint fold.
func readD7Seed(path string, held int, mode string) map[int]physical.StringSeed {
	f := kit.Must(os.Open(path))
	defer func() { kit.Check(f.Close()) }()
	rows := kit.Must(csv.NewReader(f).ReadAll())
	kit.Assert(len(rows) > 1, "missing D7 training rows")
	stage, pairStage := 3., 0.
	switch mode {
	case "d7-spatial-joint", "d7-level", "d7-excitation", "d7-mobility", "d7-placement":
		stage, pairStage = 4, 4
	case "d7-spatial":
		pairStage = 5
	case "d7-energy", "d7-pair":
		stage = 5
	case "d7-unison":
		stage = 9
	case "d7-tension":
		stage = 2
	}
	col := map[string]int{}
	for j, k := range rows[0] {
		col[k] = j
	}
	withDirection := mode == "d7-unison" || mode == "d7-energy" || mode == "d7-pair" || pairStage != 0
	withTensions := withDirection || mode == "d7-direction" || mode == "d7-complexity"
	out := map[int]physical.StringSeed{}
	pairs := map[int]physical.ReactiveProbe{}
	previous := map[int]physical.ReactiveProbe{}
	fixed := map[int]physical.ReactiveProbe{}
	withFixed := mode == "d7-excitation" || mode == "d7-mobility" || mode == "d7-placement"
	withPrevious := mode == "d7-level" || withFixed
	// Spatial tables store the earlier single resonance in stage 1.
	// Stage 4 contains both fitted modes and all frozen string settings.
	singles := map[int]physical.ReactiveProbe{}
	for _, row := range rows[1:] {
		field := func(name string) float64 {
			i, ok := col[name]
			kit.Assert(ok, "missing D7 column %s", name)
			return kit.Must(strconv.ParseFloat(row[i], 64))
		}
		if field("Held") != float64(held) || field("Velocity") == float64(held) {
			continue
		}
		k := int(field("Key"))
		rowBridge := func() physical.ReactiveProbe {
			return physical.ReactiveProbe{Trial: int(field("Trial")), Frequency: field("Frequency"), Mass: field("Mass"), Q: field("Q")}
		}
		if pairStage == 4 && field("Stage") == 1 {
			r := rowBridge()
			prev, ok := singles[k]
			kit.Assert(!ok || prev == r, "inconsistent D7 single for key %d", k)
			singles[k] = r
		}
		var dst map[int]physical.ReactiveProbe
		switch {
		case pairStage != 0 && field("Stage") == pairStage:
			dst = pairs
		case withPrevious && field("Stage") == 5:
			dst = previous
		case withFixed && field("Stage") == 6:
			dst = fixed
		}
		if dst != nil {
			r := rowBridge()
			if pairStage == 4 {
				r.Shape = physical.SpatialProbe{Slope1: field("Slope1"), Curve1: field("Curve1"), Slope2: field("Slope2"), Curve2: field("Curve2")}
			}
			r.Second.Mass, r.Second.Frequency, r.Second.Q = field("Mass2"), field("Frequency2"), field("Q2")
			prev, ok := dst[k]
			kit.Assert(!ok || prev == r, "inconsistent D7 pair for key %d", k)
			dst[k] = r
		}
		if field("Stage") != stage {
			continue
		}
		seed := physical.StringSeed{Shift: field("ShiftCents"), Scale: field("DampingScale"), Hz: field("StringHz"),
			Bridge: rowBridge()}
		if withTensions {
			seed.Tensions = [3]float64{field("Tension1"), field("Tension2"), field("Tension3")}
		}
		if withTensions || mode == "d7-tension" {
			seed.Axis = physical.DualAxisProbe{Ratio: field("Ratio"), AxisCents: field("AxisCents")}
		}
		if withDirection {
			seed.Direction = physical.DirectionProbe{BridgeRatio: field("BridgeRatio"), RadiationRatio: field("RadiationRatio")}
		}
		prev, ok := out[k]
		kit.Assert(!ok || prev == seed, "inconsistent D7 training mechanics for key %d", k)
		out[k] = seed
	}
	if pairStage != 0 {
		for k, seed := range out {
			r, ok := pairs[k]
			kit.Assert(ok && r == pairs[98] && r.Second.Mass > 0, "missing or inconsistent shared D7 pair for key %d", k)
			if pairStage == 4 {
				single, ok := singles[k]
				kit.Assert(ok && single == singles[98] && single.Trial > 0, "missing or inconsistent shared D7 single for key %d", k)
				seed.Bridge = single
			}
			if withPrevious {
				old, ok := previous[k]
				kit.Assert(ok && old == previous[98] && old.Q == r.Q && old.Second.Q == r.Second.Q && old.Second.Mass > 0, "missing or inconsistent previous joint pair for key %d", k)
				seed.PreviousPair = old
			}
			if withFixed {
				fit, ok := fixed[k]
				kit.Assert(ok && fit == fixed[98] && fit.Q == r.Q && fit.Second.Q == r.Second.Q && fit.Second.Mass > 0, "missing or inconsistent fixed pair for key %d", k)
				seed.FixedPair = fit
			}
			seed.Pair = r
			out[k] = seed
		}
	}
	return out
}
