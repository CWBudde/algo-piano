package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpRetunePole(t *testing.T) {
	// Generate a known ringing pitch, then recover the position with
	// the fixed weight. A solution based on the elastic pitch will miss.
	const k, n = 53, 12
	p := tunedParams{registerParams: registerParams{
		Mount: 395000, BarScale: [3]float64{1.03, 1.03, .94},
		SpringGrams: [4]float64{.3, .2, .16, .12},
	}}
	_, a := p.tuneFrame(k)
	a = photoBar(p, k, a)
	law := modeLoss{Translation: 1, Rotation: .39, Tine110: .11, Bar: 1}
	const want = .851
	a.SpringPosition = want
	target := lengthPredict(a, k, n, true, law).frequency
	a.SpringPosition = .9
	sol := retunePhotoBar(a, k, n, law, target)
	if !(math.Abs(sol.position-want) < .00001 && math.Abs(sol.cents) <= .001) {
		t.Fatal(sol)
	}
	a.SpringPosition = sol.position
	got := lengthPredict(a, k, n, true, law).frequency
	if !(math.Abs(1200*math.Log2(got/target)-sol.cents) < 1e-8) {
		t.Fatal("pole replay mismatch", sol, got)
	}
	// A target above the travel range must retain its signed error.
	stop := retunePhotoBar(a, k, n, law, 2*target)
	if stop.position != springMin || !(stop.cents < 0) {
		t.Fatal(stop)
	}
}

// Use the real part of the unscaled two-plane pole. No observed decay
// or recording amplitude enters the tuning objective.
func retunePhotoBar(a forkAssembly, k, n int, law modeLoss, target float64) springSolution {
	return solveSpring(func(x float64) float64 {
		a.SpringPosition = x
		return 1200 * math.Log2(lengthPredict(a, k, n, true, law).frequency/target)
	})
}

type retuneKey struct {
	before, after forkAssembly
	sol           springSolution
	// Original, longer bar with original weight position, then retuned.
	pred [2][3]lengthPrediction
}

func (b *retuneKey) evaluate(k, n int, law modeLoss) {
	tuned := b.after
	tuned.SpringPosition = b.sol.position
	for j := range b.pred {
		p := &b.pred[j]
		p[0] = lengthPredict(b.before, k, n, j == 1, law)
		p[1], p[2] = p[0], p[0]
		if b.before.Bar.Length != b.after.Bar.Length {
			p[1] = lengthPredict(b.after, k, n, j == 1, law)
			p[2] = lengthPredict(tuned, k, n, j == 1, law)
		}
	}
}

func reportRetunePitch(t *testing.T, keys []retuneKey, n int) {
	t.Helper()
	var moves []float64
	for j := range 2 {
		var abs [3][]float64
		var worst, recovered float64
		var within, stops int
		overlap := 1.
		for i := 22; i < len(keys); i++ {
			b := keys[i]
			if b.before.Bar.Length == b.after.Bar.Length {
				continue
			}
			k := 28 + i
			var cents, db [3]float64
			for c, v := range b.pred[j] {
				cents[c] = 1200 * math.Log2(v.frequency/(turn*kit.PitchHz(k)))
				abs[c] = append(abs[c], math.Abs(cents[c]))
				db[c] = 1.6 * 20 / math.Ln10 * (v.support + v.intrinsic)
			}
			if j == 1 {
				overlap = min(overlap, b.pred[j][2].overlap)
				if n == 48 && !(math.Abs(cents[2]-b.sol.cents) < 1e-7) {
					t.Fatalf("MIDI %d failed pitch replay", k)
				}
				mm := (b.sol.position - b.before.SpringPosition) * b.before.Tine.Length * 1000
				moves = append(moves, mm)
				t.Logf("mesh %d MIDI %d weight %.4f g x %.6f to %.6f mm %+.4f cents %+.5f attenuation %.4f", n, k, b.before.SpringMass*1000, b.before.SpringPosition, b.sol.position, mm, cents, db)
			}
			if b.sol.position == springMin || b.sol.position == springMax {
				stops++
			}
			if math.Abs(cents[2]) <= .001 {
				within++
			}
			worst = max(worst, math.Abs(cents[2]))
			recovered = max(recovered, math.Abs(cents[2]-cents[0]))
		}
		t.Logf("mesh %d planes %d changed %d stops %d within .001 cent %d median absolute cents %.5f worst tuned %.5f max change from original %.5f", n, j+1, len(abs[0]), stops, within, [3]float64{kit.Median(abs[0]), kit.Median(abs[1]), kit.Median(abs[2])}, worst, recovered)
		if j == 1 {
			if len(moves) != 13 || !(overlap > 0) {
				t.Fatal("invalid panel", len(moves), overlap)
			}
			t.Logf("mesh %d two-plane minimum tuned overlap %.4f median signed move %.4f mm", n, overlap, kit.Median(moves))
		}
	}
}

func reportRetuneDecay(t *testing.T, keys []retuneKey, data *restoringPanel, n, j, lo, hi, end int, power float64) {
	t.Helper()
	var errors [3][]float64
	var change []float64
	var wins, losses, tooFast int
	f := .2 * float64(end) * 20 / math.Ln10
	for k := lo; k <= hi; k++ {
		i := k - 28
		w, s := data[i][32].points, data[i][41].points
		step, ok := rootTransition(w[0].excursion, w[end].excursion, s[0].excursion, s[end].excursion, power)
		if !ok {
			continue
		}
		var err [3]float64
		for c, m := range keys[i].pred[j] {
			diff := f*(m.support+m.intrinsic) - step.linearDB()
			err[c] = math.Abs(diff)
			errors[c] = append(errors[c], err[c])
			if c == 2 && diff > 0 {
				tooFast++
			}
		}
		change = append(change, err[2]-err[1])
		if err[2] < err[0] {
			wins++
		} else if err[2] > err[0] {
			losses++
		}
		if n == 48 && j == 1 && lo == 50 && hi == 63 && end == 8 {
			t.Logf("MIDI %d p %.0f inferred %.4f abs errors %.4f", k, power, step.linearDB(), err)
		}
	}
	if len(change) == 0 {
		t.Fatal("empty retune comparison", lo, hi, end)
	}
	t.Logf("mesh %d planes %d MIDI %d-%d end %.2f p %.0f n %d median abs err %.5f better/worse %d/%d too fast %d median paired retuning change %+.5f", n, j+1, lo, hi, .55+.2*float64(end), power, len(change), [3]float64{kit.Median(errors[0]), kit.Median(errors[1]), kit.Median(errors[2])}, wins, losses, tooFast, kit.Median(change))
}

func TestLowHarpRetune(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_RETUNE") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	var keys [36]retuneKey
	var shapes [36]restoringShape
	kit.Parallel(len(keys), 4, func(i int) {
		k := i + 28
		v, _, _, pos := p.voice(k, 48)
		_, a := p.tuneFrame(k)
		a.SpringPosition = pos
		shapes[i] = restoringBeam(a, v.modes[0].assemblyMode)
		b := &keys[i]
		b.before, b.after = a, photoBar(p, k, a)
		b.sol.position = pos
		if b.after.Bar.Length != a.Bar.Length {
			b.sol = retunePhotoBar(b.after, k, 48, law, turn*kit.PitchHz(k))
		}
		b.evaluate(k, 48, law)
	})
	reportRetunePitch(t, keys[:], 48)
	// Keep the same observed excursions across all comparisons.
	frames := correctCyclePanel(readCyclePanel(t), cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}})
	data, _ := restoringData(frames, shapes[:], .0625)
	for _, n := range []int{48, 96} {
		if n == 96 {
			// Replay the same positions, including any travel limits.
			kit.Parallel(14, 4, func(i int) { keys[22+i].evaluate(50+i, n, law) })
			reportRetunePitch(t, keys[:], n)
		}
		for j := range 2 {
			for _, power := range []float64{1, 2} {
				for _, g := range [][2]int{{28, 49}, {50, 56}, {57, 63}, {52, 63}, {53, 63}, {50, 63}} {
					if n == 96 && g[0] < 50 {
						continue
					}
					reportRetuneDecay(t, keys[:], data, n, j, g[0], g[1], 8, power)
				}
				reportRetuneDecay(t, keys[:], data, n, j, 50, 63, 17, power)
			}
		}
	}
}
