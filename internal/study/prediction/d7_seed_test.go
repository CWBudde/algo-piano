package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPolarSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "joint.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q\n" +
		"3,80,98,80,99,1,2500,61,2200,1,120\n" +
		"3,32,98,127,99,1,2500,61,2200,1,120\n" +
		"2,80,98,32,99,1,2500,61,2200,1,120\n" +
		"3,80,98,127,2,1,2375,61,2600,1,120\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	seed := readD7Seed(path, 80, "d7-polar")
	if len(seed) != 1 || seed[98].Shift != 2 || seed[98].Bridge.Frequency != 2600 {
		t.Fatal(seed)
	}
}

func TestTensionSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "polar.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q,Ratio,AxisCents\n" +
		"2,80,98,80,99,1,2500,61,2200,1,120,.85,6\n" +
		"1,80,98,32,99,1,2500,61,2200,1,120,.15,1\n" +
		"2,80,98,127,2,1,2375,61,2600,1,120,.35,-3\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	seed := readD7Seed(path, 80, "d7-tension")
	if len(seed) != 1 || seed[98].Axis.Ratio != .35 || seed[98].Axis.AxisCents != -3 {
		t.Fatal(seed)
	}
}

func TestDirectionSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tension.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q,Ratio,AxisCents,Tension1,Tension2,Tension3\n" +
		"3,80,98,80,99,1,2500,61,2200,1,120,.85,6,1,1,1\n" +
		"2,80,98,32,99,1,2500,61,2200,1,120,.15,1,1,1,1\n" +
		"3,80,98,127,2,1,2375,61,2600,1,120,.35,-3,.99,1,1.01\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	seed := readD7Seed(path, 80, "d7-direction")
	if len(seed) != 1 || seed[98].Axis.Ratio != .35 || seed[98].Tensions != [3]float64{.99, 1, 1.01} {
		t.Fatal(seed)
	}
}

func TestJointUnisonSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "complexity.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q,Ratio,AxisCents,Tension1,Tension2,Tension3,BridgeRatio,RadiationRatio\n" +
		"9,80,98,80,99,1,2500,61,2200,1,120,.85,6,1,1,1,2,-1\n" +
		"9,32,98,127,99,1,2500,61,2200,1,120,.15,1,1,1,1,2,-1\n" +
		"8,80,98,32,99,1,2500,61,2200,1,120,.15,1,1,1,1,2,-1\n" +
		"9,80,98,127,2,1,2375,61,2600,1,120,.35,-3,.99,1,1.01,.60,-.35\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	seed := readD7Seed(path, 80, "d7-unison")
	m := seed[98]
	if len(seed) != 1 || m.Direction.BridgeRatio != .6 || m.Direction.RadiationRatio != -.35 || m.Axis.Ratio != .35 || m.Tensions != [3]float64{.99, 1, 1.01} {
		t.Fatal(seed)
	}
}

func TestSpatialSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pair.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q,Ratio,AxisCents,Tension1,Tension2,Tension3,BridgeRatio,RadiationRatio,Mass2,Frequency2,Q2\n" +
		"3,80,98,127,2,1,2375,61,2600,1,120,.35,-3,.99,1,1.01,.60,-.35,0,0,0\n" +
		"5,80,98,80,2,1,2375,61,1800,1,120,.35,-3,.99,1,1.01,.60,-.35,1,2000,12\n" +
		"5,32,98,127,2,1,2375,61,1800,1,120,.35,-3,.99,1,1.01,.60,-.35,1,2000,12\n" +
		"5,80,98,32,2,1,2375,61,2200,1,120,.35,-3,.99,1,1.01,.60,-.35,.64,2850,300\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	m := readD7Seed(path, 80, "d7-spatial")[98]
	if m.Bridge.Frequency != 2600 || m.Pair.Frequency != 2200 || m.Pair.Second.Frequency != 2850 || m.Pair.Second.Q != 300 || m.Pair.Second.Mass != .64 {
		t.Fatal(m)
	}
}

func TestSpatialJointSeedHoldout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spatial.csv")
	const rows = "Stage,Held,Key,Velocity,ShiftCents,DampingScale,StringHz,Trial,Frequency,Mass,Q,Ratio,AxisCents,Tension1,Tension2,Tension3,BridgeRatio,RadiationRatio,Mass2,Frequency2,Q2,Slope1,Curve1,Slope2,Curve2\n" +
		"1,80,98,32,2,1,2375,45,2600,.64,600,0,0,1,1,1,0,0,0,0,0,0,0,0,0\n" +
		"1,80,98,80,2,1,2375,61,2500,.64,600,0,0,1,1,1,0,0,0,0,0,0,0,0,0\n" +
		"4,80,98,80,2,1,2375,61,1800,1,120,.35,-3,.99,1,1.01,.60,-.35,1,2000,12,1,1,1,1\n" +
		"4,32,98,127,2,1,2375,61,1800,1,120,.35,-3,.99,1,1.01,.60,-.35,1,2000,12,1,1,1,1\n" +
		"4,80,98,127,2,1,2375,44,2600,.64,120,.35,-3,.99,1,1.01,.60,-.35,2.1,2850,300,.25,-.5,.75,-1\n"
	if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	m := readD7Seed(path, 80, "d7-spatial-joint")[98]
	s := m.Pair.Shape
	if m.Bridge.Q != 600 || m.Pair.Q != 120 || m.Pair.Second.Frequency != 2850 || s.Slope1 != .25 || s.Curve1 != -.5 || s.Slope2 != .75 || s.Curve2 != -1 {
		t.Fatal(m)
	}
}

func TestLevelSeedHoldout(t *testing.T) {
	// All four control fields would be wrong if the previous result were
	// used as the new search start or read from a different split.
	seed := readD7Seed("d7-spatial-joint.csv", 127, "d7-level")
	if len(seed) != 7 {
		t.Fatal(len(seed))
	}
	for _, m := range seed {
		if m.Pair.Frequency != 2200 || m.Pair.Shape.Slope2 != -.5 ||
			m.PreviousPair.Frequency != 2212.5 || m.PreviousPair.Second.Frequency != 1950 ||
			m.PreviousPair.Shape.Slope2 != 0 || m.Pair.Q != m.PreviousPair.Q {
			t.Fatal(m)
		}
	}
}

func TestMobilitySeed(t *testing.T) {
	for _, h := range []int{32, 80, 127} {
		seed := readD7Seed("d7-level.csv", h, "d7-mobility")
		if len(seed) != 7 {
			t.Fatal(len(seed))
		}
		placement := readD7Seed("d7-level.csv", h, "d7-placement")
		for key, value := range seed {
			if placement[key] != value {
				t.Fatal("placement and mobility seeds differ", h, key)
			}
		}
		m := seed[98]
		if m.FixedPair.Second.Frequency != map[int]float64{32: 2987.5, 80: 2925, 127: 1850}[h] ||
			m.FixedPair == m.PreviousPair || m.FixedPair == m.Pair {
			t.Fatal(h, m)
		}
	}
}
