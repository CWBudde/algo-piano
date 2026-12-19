package struck

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpJointRates(t *testing.T) {
	for _, r := range []float64{.4, 1, 5} {
		m := fluxMotion{linear: .14, tine: .11, quadratic: .04, logPitch: math.Log(r)}
		law := fluxLoad{linearLog: math.Log(1.7), energyLog: math.Log(.6), linearTilt: -.2, energyTilt: .3}
		// The linear coefficient must not also multiply the quadratic one.
		d := .03 + .11*1.7*math.Pow(r, -.2)
		b := .04 * .6 * math.Pow(r, .3)
		for _, a := range []float64{.01, 2, 6} {
			x := math.Exp(-1.3 * d)
			want := a * x / math.Sqrt(1+b*a*a*(1-x*x)/d)
			if got := m.advance(a, 1.3, law); !(math.Abs(got-want) < 1e-12) {
				t.Fatalf("ratio %g amplitude %g got %g want %g", r, a, got, want)
			}
		}
	}
}

func TestHarpJointRecovery(t *testing.T) {
	want := fluxLoad{linearLog: .38, energyLog: -.65, linearTilt: -.23, energyTilt: .28}
	train := syntheticHarpTargets(want)
	got := fitHarpJoint(train, fluxLoad{})
	if math.Abs(got.linearLog-want.linearLog) > .002 || math.Abs(got.energyLog-want.energyLog) > .002 ||
		math.Abs(got.linearTilt-want.linearTilt) > .002 || math.Abs(got.energyTilt-want.energyTilt) > .002 ||
		!(fluxObjective(train, got) < 1e-5) {
		t.Fatalf("got %+v want %+v RMS %g", got, want, fluxObjective(train, got))
	}
}

// Start with a complete 5^4 grid and refine all directions together.
// Compare with a second refinement from the previous two-exponent fit.
// Only training data enter either search.
func fitHarpJoint(train []fluxTarget, previous fluxLoad) fluxLoad {
	type point [4]float64
	limits := point{2 * math.Ln2, 3 * math.Ln2, 1.5, 1.5}
	law := func(x point) fluxLoad {
		return fluxLoad{linearLog: x[0], energyLog: x[1], linearTilt: x[2], energyTilt: x[3]}
	}
	grid := func(center point, radius int, step float64) point {
		var candidates []point
		side := 2*radius + 1
		for i := range side * side * side * side {
			x, n := center, i
			valid := true
			for k, bound := range limits {
				x[k] += float64(n%side-radius) * step * bound
				n /= side
				if math.Abs(x[k]) > bound {
					valid = false
					break
				}
			}
			if valid {
				candidates = append(candidates, x)
			}
		}
		scores := make([]float64, len(candidates))
		kit.Parallel(len(scores), 5, func(i int) { scores[i] = fluxObjective(train, law(candidates[i])) })
		best, err := center, fluxObjective(train, law(center))
		for i, s := range scores {
			if s < err {
				best, err = candidates[i], s
			}
		}
		return best
	}
	refine := func(x point) fluxLoad {
		for step := .25; step >= 1./65536; step *= .5 {
			for range 32 {
				y := grid(x, 1, step)
				if y == x {
					break
				}
				x = y
			}
		}
		return law(x)
	}
	a := refine(grid(point{}, 2, .5))
	b := refine(point{0, 0, previous.linearTilt, previous.energyTilt})
	if fluxObjective(train, b) < fluxObjective(train, a) {
		return b
	}
	return a
}

func TestLowHarpJoint(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_JOINT") != "1" {
		t.Skip()
	}
	train, held, loss, read := harpSlopeData(t, root)
	if len(train) != 588 || len(held) != 653 {
		t.Fatal("unexpected split")
	}
	prior := lowReadCSV(root, "harp-slopes-fit.csv")
	if len(prior) != 3 || prior[2][2] != "separate" {
		t.Fatal("missing separate slope fit")
	}
	prev := fluxLoad{linearTilt: lowFloat(prior[2][3]) - loss.Slope, energyTilt: lowFloat(prior[2][4]) - loss.Slope}
	old := fluxObjective(train, prev)
	if !(math.Abs(old-lowFloat(prior[2][5])) < 1e-8) {
		t.Fatalf("prior objective drift %g", old)
	}
	t.Logf("training on %d strikes, prior RMS %.9f", len(train), old)
	fit := fitHarpJoint(train, prev)
	err := fluxObjective(train, fit)
	if !(err <= old) {
		t.Fatal("search lost previous fit", fit, err)
	}
	linear := loss.Tine110 * math.Exp(fit.linearLog)
	quadratic := loss.Tine110 * loss.Energy * math.Exp(fit.energyLog)
	params := phaseRow(0, 0, "joint", loss.Slope+fit.linearTilt, loss.Slope+fit.energyTilt, err, linear, quadratic)
	t.Log(params)
	fits := [][]string{strings.Fields("key rank method linear_exponent energy_exponent train_rms linear_110 quadratic_110"), params}
	// Verify every reference score, recording and band against the earlier
	// pass. Only the new method's summary rows are persisted.
	rows := scoreHarpSlopes(root, held, read, []string{"wired", "joint"}, []fluxLoad{{}, fit})
	reference := lowReadCSV(root, "harp-slopes.csv")
	if len(reference) != 3*len(held) {
		t.Fatal("incomplete slope reference")
	}
	result := [][]string{rows[0]}
	for i, s := range held {
		if !slices.Equal(reference[3*i], rows[1+2*i]) {
			t.Fatalf("reference mismatch %d/%d", s.Key, s.Rank)
		}
		result = append(result, rows[2+2*i])
	}
	writeGapCSV(filepath.Join(root, "harp-joint.csv"), result)
	writeGapCSV(filepath.Join(root, "harp-joint-fit.csv"), fits)
}

func TestLowHarpJointReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_JOINT") != "1" {
		t.Skip()
	}
	reportHarpSlopes(t, root, true)
}

// A good change score can hide a band that is weak from the outset.
// Compare levels relative to the opening RMS and split the late tail
// on a common subset to avoid confusing attrition with recovery.
func jointBandLevels(t *testing.T, loud []slopeResult) {
	for band, label := range []string{"H1–5", "H6–12", "H13–24"} {
		for j, method := range []string{"wired", "shared", "separate", "joint"} {
			var start, body, end, tail []float64
			for _, s := range loud {
				if _, ok := s.changes(band, 1); !ok {
					continue
				}
				r := s.rows[j]
				bias := func(w int) float64 {
					k := band + 3*w
					return lowFloat(r[17+k]) - lowFloat(r[8+k])
				}
				start = append(start, bias(0))
				body = append(body, bias(1))
				if _, ok := s.changes(band, 2); !ok {
					continue
				}
				end = append(end, bias(2))
				tail = append(tail, bias(2)-bias(1))
			}
			t.Logf("%s %s median level bias at 0.5/3.9 s %.3f %.3f (n %d), at 5.5 s %.3f and paired 3.9–5.5 s excess %.3f (n %d)", label, method, kit.Median(start), kit.Median(body), len(start), kit.Median(end), kit.Median(tail), len(tail))
		}
	}
}
