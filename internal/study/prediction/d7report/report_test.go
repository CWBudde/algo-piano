package d7report

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func reject(t *testing.T, fn func()) {
	t.Helper()
	if kit.Run(fn) == nil {
		t.Fatal("modified archive passed validation")
	}
}

func TestArchiveReports(t *testing.T) {
	if len(Steps) != 19 {
		t.Fatal(len(Steps))
	}
	for name, step := range Steps {
		if name != "d7-modes" {
			t.Run(name, func(t *testing.T) { step(nil) })
		}
	}
}

func TestTrainingSelection(t *testing.T) {
	d := data{}
	for _, h := range vel {
		for _, k := range keys {
			for _, v := range vel {
				for _, s := range solvers {
					for a := range 3 {
						i := id{h, k, v, s, a}
						level, decay := float64(a), -12.
						if !eligible(i) {
							level = 1000 * float64(2-a)
						}
						if a == 0 {
							decay = -20
						}
						d[i] = row{"Level": level, "SrcLevel": 0, "Decay": decay, "SrcDecay": -12, "MainChange": 0}
					}
				}
			}
		}
		if pick(d, h, 3, false) != 0 || pick(d, h, 3, true) != 1 {
			t.Fatal(h)
		}
		for i, r := range d {
			if i.a == 1 {
				r["MainChange"] = -10
			}
		}
		if pick(d, h, 3, true) != 2 {
			t.Fatal(h)
		}
	}
}

func TestFrozenControls(t *testing.T) {
	for _, test := range []struct {
		name   string
		stage  int
		fields string
	}{
		{"refit", 2, "HammerKg DampingScale Frequency TrainCost"},
		{"joint", 3, "Mass Frequency Q JointCost"},
		{"joint", 1, "Level"},
		{"polar", 2, "Frequency AxisCents StringHz SideEnergy"},
		{"tension", 3, "Wire1 Mass ShapeCost"},
		{"direction", 6, "RadiationRatio BridgeRatio Tension1 AxisCents"},
		{"direction", 5, "SideReceiverEnergy"},
		{"complexity", 9, "TailCost"},
		{"unison", 5, "Wire1 Tension1 BridgeRatio RadiationRatio Frequency TailCost"},
		{"pair", 3, "BandDrive"},
		{"pair", 5, "Frequency2 Q Tension1 BridgeRatio RadiationRatio TailCost Loss2 Storage2"},
		{"spatial", 4, "Curve2 Mass Wire1 Frequency"},
		{"spatial-joint", 3, "BandWork"},
		{"spatial-joint", 4, "Slope2"},
		{"spatial-joint", 5, "Tension1 BridgeRatio Slope1 Frequency2 TailCost"},
		{"level", 6, "TrainingPeakDB C7Stored400 FixedLevelCost"},
	} {
		g := read(root(), test.name)
		i := slices.IndexFunc(g, func(r row) bool { return r.index() == (id{127, 96, 127, 1, test.stage}) })
		for _, field := range strings.Fields(test.fields) {
			t.Run(test.name+"/"+field, func(t *testing.T) {
				rows := slices.Clone(g)
				rows[i] = maps.Clone(g[i])
				rows[i][field] = g[i].field(field) + 1
				reject(t, func() { validate(test.name, rows) })
			})
		}
	}
}

func TestTrainingAndShapeChecks(t *testing.T) {
	g := read(root(), "refit")
	reject(t, func() { validate("refit", g[:len(g)-1]) })
	g = read(root(), "unison")
	for _, r := range g {
		if r["Held"] == 127 && r["Stage"] == 5 {
			r["Tension1"] += .0001
		}
	}
	reject(t, func() { validate("unison", g) })
	for field, x := range (row{"Q": 17, "Q2": 73, "Frequency2": 2561, "Mass": 3, "Curve2": 2}) {
		t.Run(field, func(t *testing.T) {
			g := read(root(), "spatial-joint")
			for _, r := range g {
				if r["Stage"] == 5 {
					r[field] = x
				}
			}
			reject(t, func() { validate("spatial-joint", g) })
		})
	}
	d := panel("complexity", read(root(), "complexity"))
	for _, i := range []id{{80, 95, 80, 0, 9}, {32, 98, 127, 0, 9}, {127, 95, 32, 1, 9}, {32, 95, 127, 0, 7}} {
		for _, f := range []string{"TrainTail3", "TargetTail3", "TailCost"} {
			r := maps.Clone(d[i])
			r[f] += .001
			reject(t, func() { checkTail(d, i, r) })
		}
	}
	d = panel("level", read(root(), "level"))
	for _, i := range []id{{127, 96, 80, 0, 6}, {127, 98, 80, 0, 6}, {127, 96, 32, 1, 6}} {
		for _, f := range []string{"TrainingRatioErrorDB", "FixedLevelCost"} {
			r := maps.Clone(d[i])
			r[f]++
			reject(t, func() { checkLevel(i, r) })
		}
	}
}

func TestEnergyAndMobilityChecks(t *testing.T) {
	w := read(root(), "energy-windows")
	w[0]["D7Back"] += 1e-6
	reject(t, func() { validateEnergy(read(root(), "energy"), w) })
	refs := validate("level", read(root(), "level"))
	for name, fields := range map[string]string{"mobility": "GainDB C95_1 MainImag WorkDB", "excitation": "Impulse FlowDB Work"} {
		rows := read(root(), name)
		reject(t, func() { mechanicsData(name, rows[:len(rows)-1], refs) })
		for _, f := range strings.Fields(fields) {
			g := slices.Clone(rows)
			g[0] = maps.Clone(rows[0])
			g[0][f] = 42
			reject(t, func() { mechanicsData(name, g, refs) })
		}
	}
}

func TestPlacementSearch(t *testing.T) {
	g := group{{"Transfer": 8, "Decay": 3}, {"Transfer": 2, "Decay": 4}, {"Transfer": 5, "Decay": 3}, {"Transfer": 6, "Decay": 2}, {"Transfer": 7, "Decay": 2}, {"Transfer": 5, "Decay": 3}}
	if selectPair(g, 0)["Transfer"] != 5 || selectPair(g[:2], 0)["Transfer"] != 8 || !slices.Equal(kit.Map(frontier(g), func(r row) float64 { return r["Transfer"] }), []float64{6, 5, 2}) {
		t.Fatal(g)
	}
	rows, p := read(root(), "placement"), read(root(), "placement-grid")
	prev := validate("level", read(root(), "level"))
	d, groups := placementData(rows, p, maps.Clone(prev))
	for h, group := range groups {
		if len(group) < 324 || pair(selectPair(group, 0)) != pair(d[id{h, 98, h, 1, 7}]) {
			t.Fatal(h)
		}
		reject(t, func() { checkSearch(group[:len(group)-1], pair(group[0])) })
	}
	for _, f := range strings.Fields("Q2 StringHz Mass Frequency BridgeRatio Slope1") {
		g := slices.Clone(rows)
		g[0] = maps.Clone(rows[0])
		g[0][f] = 42
		reject(t, func() { placementData(g, p, maps.Clone(prev)) })
	}
	p[0]["Transfer"] = 100
	reject(t, func() { placementData(rows, p, maps.Clone(prev)) })
}
