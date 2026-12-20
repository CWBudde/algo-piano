package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestImpactModes(t *testing.T) {
	for _, name := range impactVariants {
		p := impactBank(name)
		if len(p) != 32 {
			t.Fatal(name)
		}
		for i, q := range p {
			if !q.Action || q.Hz < 160 || q.Hz >= 800 || q.T60 < .37 || q.T60 > 2 {
				t.Fatal(name, q)
			}
			if i%2 == 0 && q != impactModes(false)[i/2] {
				t.Fatal("short control changed")
			}
		}
	}
	if !slices.Equal(impactBank("dual"), impactModes(true)) {
		t.Fatal("reference mismatch")
	}
}

func TestFieldGuards(t *testing.T) {
	if !safeField([]string{"gain below 1%", "fewer than 13 keys"}) ||
		safeField([]string{"gain below 1%", "pitch or decay"}) || safeField([]string{"key 76"}) || safeField([]string{"energy"}) {
		t.Fatal("unsafe branch")
	}
}

func TestFieldReplay(t *testing.T) {
	dir, d, b := fieldInput(t)
	if os.Getenv("FIELD_CHECK") == "" {
		t.Skip("supply FIELD_CHECK filename pattern")
	}
	files := kit.Must(filepath.Glob(filepath.Join(dir, "field-"+os.Getenv("FIELD_CHECK")+".json")))
	if len(files) == 0 {
		t.Fatal("empty replay")
	}
	train := d.Data.training()
	for _, file := range files {
		name := filepath.Base(file)
		r := loadField(dir, name[6:len(name)-5])
		if r.Input != b.Input || r.Summary != summarize(r.Rows) {
			t.Fatal(name)
		}
		checkIdentificationSplit(r.Keys, train)
		actionCompare(t, r.Rows, r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] }))
		if !slices.Equal(r.Training, r.costs(train)) {
			t.Fatal("training drift", name)
		}
		t.Log("verified", name)
	}
}

func TestMovingBounds(t *testing.T) {
	k := calibration{Hz: 262, B: .0001}
	for _, shift := range []float64{-12, 0, 12} {
		x := fundamentalShift(k, shift)
		x.Mass = 2
		x = nominalMass(x, k)
		if math.Abs(x.Mass-1.25*.008*math.Pow(260/k.Hz, .15)) > 1e-16 {
			t.Fatal("mass drift", x.Mass)
		}
	}
}
