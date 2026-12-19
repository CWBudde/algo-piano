package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func contactTone(hz float64) []float64 {
	x := make([]float64, frames)
	for i := range x {
		sec := float64(i) / frames
		x[i] = math.Sin(2*math.Pi*hz*sec) * math.Exp(-3*sec)
	}
	return x
}

func TestStereoContactMatchingChannels(t *testing.T) {
	x, y := contactTone(466), contactTone(473)
	mono := [][][]float64{globalfit.FrameSpectra(normalized(x))}
	power := [][][]float64{stereoPower(x, x)}
	for _, balance := range []bool{false, true} {
		loss := stereoContactLoss(mono, power, balance)
		got, attack := loss(0, y)
		want, start := objective(mono, balance)(0, y)
		if !(math.Abs(got-want) < 1e-12 && math.Abs(attack-start) < 1e-12) {
			t.Fatalf("balance=%v: got (%g,%g), want (%g,%g)", balance, got, attack, want, start)
		}
		if e, a := loss(0, make([]float64, frames)); !math.IsInf(e, 1) || !math.IsInf(a, 1) {
			t.Fatal("silent prediction accepted")
		}
	}
}

func TestContactValidationKeys(t *testing.T) {
	if len(contactValidationKeys) != len(panel) {
		t.Fatal("board sizes differ")
	}
	for i, k := range contactValidationKeys {
		if excludeGrand(k) || slices.Contains(panel, k) || slices.Contains(contactValidationKeys[:i], k) {
			t.Fatalf("invalid validation key %d", k)
		}
	}
}

func TestStereoContactFold(t *testing.T) {
	t.Run("original", func(t *testing.T) { testStereoContactFold(t, panel) })
	t.Run("validation", func(t *testing.T) { testStereoContactFold(t, contactValidationKeys) })
}

func testStereoContactFold(t *testing.T, selected []int) {
	a := kit.Array{Shape: []int{88, len(grandGrid), frames}, Data: make([]float64, 88*len(grandGrid)*frames)}
	y := contactTone(460)
	for held := range grandGrid {
		spectra := make(map[int][][][]float64)
		for _, k := range selected {
			spectra[k] = make([][][]float64, len(grandGrid))
			for layer, x := range a.At(k - 21).Rows() {
				if layer == held {
					x[0] = math.NaN() // Poison mono and leave the held power spectrum nil.
					continue
				}
				hz := float64(390 + k + layer*7)
				copy(x, contactTone(hz))
				spectra[k][layer] = stereoPower(x, contactTone(2*hz))
			}
		}

		keys, balanced := stereoContactFold(a, held, spectra, selected)
		if len(keys) != len(selected) || len(balanced) != len(selected) {
			t.Fatal("incomplete panel")
		}
		for i, k := range selected {
			key := keys[i]
			vel, train := splitGrid(a.At(k-21).Rows(), held, grandGrid)
			if key.Key != k || !slices.Equal(key.Vel, vel) || len(key.Train) != len(train) {
				t.Fatalf("unexpected split for key %d, held layer %d", k, held)
			}
			for j, v := range vel {
				if !slices.Equal(key.Train[j], train[j]) {
					t.Fatalf("misaligned mono key %d velocity %d", k, v)
				}
				layer := slices.Index(grandGrid, v)
				mono := [][][]float64{globalfit.FrameSpectra(normalized(train[j]))}
				power := [][][]float64{spectra[k][layer]}
				spectra[k][layer] = nil // The loss must already have selected its training views.
				for stage, loss := range []physical.Objective{key.Loss, balanced[i]} {
					m, ma := objective(mono, stage == 1)(0, y)
					p, pa := objective(power, stage == 1)(0, y)
					got, attack := loss(j, y)
					if !(math.Abs(got-.5*(m+p)) < 1e-12 && math.Abs(attack-.5*(ma+pa)) < 1e-12) {
						t.Fatalf("misaligned loss for key %d velocity %d stage %d", k, v, stage)
					}
				}
			}
		}
	}
}
